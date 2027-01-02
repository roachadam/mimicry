package server

import (
	"bufio"
	"cmp"
	"context"
	"encoding/hex"
	"errors"
	"io"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/quic-go/quic-go"
	"golang.org/x/net/http2/hpack"

	"github.com/roachadam/mimicry/internal/harness/internal/capture"
	"github.com/roachadam/mimicry/internal/harness/internal/quictrace"
	"github.com/roachadam/mimicry/profile"
)

// HTTP/3 error codes the server sends (RFC 9114, section 8.1).
const (
	h3NoError      = 0x100
	h3GeneralError = 0x101
)

// h3GoAwayGrace is how long after a GOAWAY the server closes the
// connection, so the response it follows reaches the client.
const h3GoAwayGrace = time.Second

// h3conn is the server side of one HTTP/3 connection: it answers requests
// as the scenario says and records what the client sends on each stream.
type h3conn struct {
	conn  *quic.Conn
	sc    *Scenario
	log   *pageLog
	start time.Time
	// addr is the client's address, which finds the connection's
	// datagrams; acceptedMillis is when the server accepted it, since the
	// page started.
	addr           string
	acceptedMillis int64

	// mu guards rec, closed and c, the connection's capture (handed over
	// at /done, or when the connection ends), and uni, how far the server
	// has read each of the client's unidirectional streams (settle).
	mu     sync.Mutex
	rec    quictrace.H3
	closed *quictrace.Close
	c      *capture.Capture
	uni    map[uint64]*uniRead
	emit   func()

	// qmu guards the QPACK decoder's table and how many inserts the server
	// has acknowledged to the client's encoder (known); qcond wakes
	// requests blocked on the encoder stream, and qdone ends their wait.
	// decoderOut carries the server's decoder stream instructions to its
	// writer, in the order they were decided.
	qmu        sync.Mutex
	qcond      *sync.Cond
	qdone      bool
	table      *quictrace.Table
	known      uint64
	decoderOut chan []byte

	// wmu serialises writes to the control stream; maxStream is the
	// largest request stream ID seen, for GOAWAY.
	wmu       sync.Mutex
	control   *quic.SendStream
	maxStream uint64

	// early, in a tooEarly scenario, tells which streams started in
	// 0-RTT.
	early *earlyStreams
}

// serveH3 serves one QUIC connection until it ends, or until the server
// stops (serverCtx), which closes it: the server's control stream with the
// scenario's SETTINGS and its QPACK streams, then every stream the client
// opens.
func (s *Server) serveH3(serverCtx context.Context, conn *quic.Conn, sc *Scenario, log *pageLog) error {
	h := &h3conn{
		conn:           conn,
		sc:             sc,
		log:            log,
		start:          log.start,
		addr:           conn.RemoteAddr().String(),
		acceptedMillis: time.Since(log.start).Milliseconds(),
		rec: quictrace.H3{
			Streams:  []quictrace.H3Stream{},
			Requests: []quictrace.H3Request{},
		},
		c: &capture.Capture{
			Scenario: sc.Name,
			Protocol: "h3",
		},
		table:      quictrace.NewTable(sc.h3.setting(quictrace.SettingQPACKMaxTableCapacity)),
		uni:        map[uint64]*uniRead{},
		decoderOut: make(chan []byte, 256),
	}

	h.early = earlyOf(conn)
	h.qcond = sync.NewCond(&h.qmu)

	var once sync.Once

	h.emit = func() {
		once.Do(func() {
			if s.OnCapture != nil {
				s.OnCapture(h.c)
			}
		})
	}

	defer h.emit()

	log.quic.add(h)

	defer log.quic.ended(h)

	// ctx ends with the connection, or when the server stops, which closes
	// the connection.
	ctx, cancel := context.WithCancelCause(serverCtx)
	defer cancel(nil)

	connCtx := conn.Context()
	stopConn := context.AfterFunc(connCtx, func() {
		cancel(context.Cause(connCtx))
	})

	defer stopConn()

	stop := context.AfterFunc(serverCtx, func() {
		_ = conn.CloseWithError(h3NoError, "")
	})

	defer stop()

	var wg sync.WaitGroup

	decoder, err := h.openStreams()
	if err == nil {
		wg.Go(func() {
			h.writeDecoderStream(ctx, decoder)
		})
		wg.Go(func() {
			h.acceptUni(ctx, &wg)
		})
		wg.Go(func() {
			h.acceptRequests(ctx, &wg)
		})
	} else {
		_ = conn.CloseWithError(h3GeneralError, "")
	}

	<-ctx.Done()
	h.recordClose(context.Cause(ctx))
	h.qmu.Lock()

	h.qdone = true
	h.qcond.Broadcast()
	h.qmu.Unlock()
	wg.Wait()

	if isClosed(err) {
		return nil
	}

	return err
}

// openStreams opens the server's control stream, with its SETTINGS, and
// its QPACK encoder and decoder streams; it returns the decoder stream.
func (h *h3conn) openStreams() (*quic.SendStream, error) {
	var settings []byte
	for _, st := range h.sc.h3.settings {
		settings = quictrace.AppendVarint(settings, st[0])
		settings = quictrace.AppendVarint(settings, st[1])
	}

	var decoder *quic.SendStream
	for _, typ := range []uint64{
		quictrace.StreamControl,
		quictrace.StreamQPACKEncoder,
		quictrace.StreamQPACKDecoder,
	} {
		str, err := h.conn.OpenUniStream()
		if err != nil {
			return nil, err
		}

		first := quictrace.AppendVarint(nil, typ)
		switch typ {
		case quictrace.StreamControl:
			first = quictrace.AppendFrame(first, quictrace.FrameH3Settings, settings)
			h.control = str

		case quictrace.StreamQPACKDecoder:
			decoder = str
		}

		if _, err := str.Write(first); err != nil {
			return nil, err
		}
	}

	return decoder, nil
}

// writeDecoderStream writes the server's decoder stream instructions in
// order until the connection ends.
func (h *h3conn) writeDecoderStream(ctx context.Context, str *quic.SendStream) {
	for {
		select {
		case b := <-h.decoderOut:
			if _, err := str.Write(b); err != nil {
				return
			}

		case <-ctx.Done():
			return
		}
	}
}

// toDecoder queues a decoder stream instruction; once the connection has
// ended it is dropped.
func (h *h3conn) toDecoder(b []byte) {
	select {
	case h.decoderOut <- b:
	case <-h.conn.Context().Done():
	}
}

// millis is the time since the page started.
func (h *h3conn) millis() int64 {
	return time.Since(h.start).Milliseconds()
}

// acceptUni reads every unidirectional stream the client opens.
func (h *h3conn) acceptUni(ctx context.Context, wg *sync.WaitGroup) {
	for {
		str, err := h.conn.AcceptUniStream(ctx)
		if err != nil {
			return
		}

		wg.Go(func() {
			h.uniStream(str)
		})
	}
}

// acceptRequests answers every request stream the client opens.
func (h *h3conn) acceptRequests(ctx context.Context, wg *sync.WaitGroup) {
	for {
		str, err := h.conn.AcceptStream(ctx)
		if err != nil {
			return
		}

		h.wmu.Lock()

		h.maxStream = max(h.maxStream, uint64(str.StreamID()))
		h.wmu.Unlock()
		wg.Go(func() {
			h.request(str)
		})
	}
}

// countingReader counts the bytes read through it.
type countingReader struct {
	r io.Reader
	n int
}

func (c *countingReader) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)

	c.n += n

	return n, err
}

// streamEnd describes how a stream read ended: "FIN" at its end, "RESET
// <code>" if the client reset it, "" if the connection went away.
func streamEnd(err error) string {
	var se *quic.StreamError
	switch {
	case errors.Is(err, io.EOF):
		return "FIN"
	case errors.As(err, &se) && se.Remote:
		return "RESET " + strconv.FormatUint(uint64(se.ErrorCode), 10)
	}

	return ""
}

// uniRead is how far the server has read one of the client's
// unidirectional streams: pulled counts the bytes taken from the stream,
// its type included; waiting is set while the reader waits for more,
// having recorded everything it could parse before; ended once it
// stopped reading.
type uniRead struct {
	pulled  int
	waiting bool
	ended   bool
}

// uniReader reads one unidirectional stream, keeping its uniRead.
type uniReader struct {
	h    *h3conn
	str  io.Reader
	read *uniRead
}

func (u *uniReader) Read(p []byte) (int, error) {
	u.h.mu.Lock()

	u.read.waiting = true
	u.h.mu.Unlock()

	n, err := u.str.Read(p)

	u.h.mu.Lock()

	u.read.pulled, u.read.waiting = u.read.pulled+n, false
	u.h.mu.Unlock()

	return n, err
}

// uniStream reads one unidirectional stream: its type, then a control
// stream's frames, a QPACK stream's instructions, or any other type's
// bytes.
func (h *h3conn) uniStream(str *quic.ReceiveStream) {
	read := &uniRead{}

	h.mu.Lock()

	h.uni[uint64(str.StreamID())] = read
	h.mu.Unlock()

	defer func() {
		h.mu.Lock()
		defer h.mu.Unlock()

		read.ended = true
	}()

	r := bufio.NewReader(&uniReader{
		h:    h,
		str:  str,
		read: read,
	})

	typ, err := quictrace.ReadVarint(r)
	if err != nil {
		return
	}

	typeLen := len(quictrace.AppendVarint(nil, typ))
	index := h.addStream(quictrace.H3Stream{
		Millis: h.millis(),
		ID:     uint64(str.StreamID()),
		Type:   typ,
		Name:   quictrace.StreamTypeName(typ),
		Grease: quictrace.IsGreaseH3(typ),
	})
	update := func(f func(*quictrace.H3Stream)) {
		h.mu.Lock()
		defer h.mu.Unlock()

		s := &h.rec.Streams[index]
		f(s)

		s.Bytes = read.pulled - typeLen - r.Buffered()
	}

	switch typ {
	case quictrace.StreamControl:
		err = h.controlStream(r, update)
	case quictrace.StreamQPACKEncoder:
		err = h.encoderStream(r, update)
	case quictrace.StreamQPACKDecoder:
		err = decoderStream(r, update)
	default:
		_, err = io.Copy(io.Discard, r)
		if err == nil {
			err = io.EOF
		}
	}

	update(func(s *quictrace.H3Stream) {
		s.End = streamEnd(err)
		if s.End == "" && err != nil && !isClosed(err) && !isConnClosed(err) {
			s.Error = err.Error()
		}
	})
}

// isConnClosed reports an error that means the QUIC connection ended.
func isConnClosed(err error) bool {
	var (
		app  *quic.ApplicationError
		tr   *quic.TransportError
		idle *quic.IdleTimeoutError
	)

	return errors.As(err, &app) || errors.As(err, &tr) || errors.As(err, &idle) || errors.Is(err, quic.ErrTransportClosed)
}

func (h *h3conn) addStream(s quictrace.H3Stream) int {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.rec.Streams = append(h.rec.Streams, s)

	return len(h.rec.Streams) - 1
}

// controlStream records the client's control stream frames.
func (h *h3conn) controlStream(r *bufio.Reader, update func(func(*quictrace.H3Stream))) error {
	for {
		typ, length, payload, err := quictrace.ReadFrame(r)
		if err != nil {
			return err
		}

		f := quictrace.NewFrame(h.millis(), typ, length)
		perr := quictrace.ParseControlFrame(&f, payload)
		update(func(s *quictrace.H3Stream) {
			s.Frames = append(s.Frames, f)
		})

		if perr != nil {
			return perr
		}
	}
}

// encoderStream applies the client's QPACK encoder stream to the table,
// records its instructions, wakes the requests waiting on them, and
// acknowledges the inserts (Insert Count Increment) so the encoder may
// refer to them.
func (h *h3conn) encoderStream(r *bufio.Reader, update func(func(*quictrace.H3Stream))) error {
	var pending []byte

	buf := make([]byte, 4096)

	for {
		n, err := r.Read(buf)

		pending = append(pending, buf[:n]...)

		h.qmu.Lock()

		ins, used, perr := h.table.ReadEncoderStream(pending)
		if inserted := h.table.Inserted(); inserted > h.known {
			h.toDecoder(quictrace.AppendInsertCountIncrement(nil, inserted-h.known))

			h.known = inserted
		}

		h.qcond.Broadcast()
		h.qmu.Unlock()

		pending = pending[used:]

		if len(ins) > 0 {
			update(func(s *quictrace.H3Stream) {
				s.Encoder = append(s.Encoder, ins...)
			})
		}

		if perr != nil {
			return perr
		}

		if err != nil {
			return err
		}
	}
}

// decoderStream records the client's QPACK decoder stream.
func decoderStream(r *bufio.Reader, update func(func(*quictrace.H3Stream))) error {
	var pending []byte

	buf := make([]byte, 4096)

	for {
		n, err := r.Read(buf)

		pending = append(pending, buf[:n]...)

		ins, used, perr := quictrace.ReadDecoderStream(pending)

		pending = pending[used:]

		if len(ins) > 0 {
			update(func(s *quictrace.H3Stream) {
				s.Decoder = append(s.Decoder, ins...)
			})
		}

		if perr != nil {
			return perr
		}

		if err != nil {
			return err
		}
	}
}

// decodeSection decodes a request's field section, waiting while it is
// blocked on the encoder stream, and acknowledges it (Section
// Acknowledgment) if it referred to the dynamic table. Whether the client
// sent it blocked is read from the wire (Conn.Rederive), not from this
// wait, which depends on the order the server's goroutines ran.
func (h *h3conn) decodeSection(stream uint64, block []byte) (quictrace.Section, error) {
	h.qmu.Lock()
	defer h.qmu.Unlock()

	for {
		s, err := h.table.DecodeSection(block)
		if !errors.Is(err, quictrace.ErrBlocked) || h.qdone {
			if err == nil && s.RequiredInsertCount > 0 {
				h.toDecoder(quictrace.AppendSectionAck(nil, stream))

				h.known = max(h.known, s.RequiredInsertCount)
			}

			return s, err
		}

		h.qcond.Wait()
	}
}

// request reads one request stream's frames to its end, records them,
// and answers the request.
func (h *h3conn) request(str *quic.Stream) {
	id := uint64(str.StreamID())
	index := h.addRequest(quictrace.H3Request{
		Millis: h.millis(),
		Stream: id,
		Frames: []quictrace.H3Frame{},
	})
	update := func(f func(*quictrace.H3Request)) {
		h.mu.Lock()
		defer h.mu.Unlock()

		f(&h.rec.Requests[index])
	}
	r := bufio.NewReader(str)

	var st request

	headers := false

	var err error

	for {
		var (
			typ, length uint64
			payload     []byte
		)

		if typ, length, payload, err = quictrace.ReadFrame(r); err != nil {
			break
		}

		f := quictrace.NewFrame(h.millis(), typ, length)
		update(func(q *quictrace.H3Request) {
			q.Frames = append(q.Frames, f)
		})

		switch typ {
		case quictrace.FrameH3Headers:
			s, derr := h.decodeSection(id, payload)
			if derr != nil {
				err = derr
				break
			}

			if headers {
				update(func(q *quictrace.H3Request) {
					q.Trailers = &s
				})

				continue
			}

			headers = true
			st = requestOf(s.Fields)
			update(func(q *quictrace.H3Request) {
				q.Method, q.Path = st.method, st.path
				q.Block = hex.EncodeToString(payload)
				q.Section = s
			})
			h.firstRequest(s.Fields)

			if d := h.sc.answer(st).holdBody; d > 0 {
				time.Sleep(d)
			}

		case quictrace.FrameH3Data:
			st.uploaded += int(length)
		}

		if err != nil {
			break
		}
	}

	end := streamEnd(err)
	update(func(q *quictrace.H3Request) {
		q.End, q.Uploaded = end, st.uploaded
		if end == "" && err != nil && !isClosed(err) && !isConnClosed(err) {
			q.Error = err.Error()
		}
	})

	if end != "FIN" || !headers {
		str.CancelWrite(h3GeneralError)

		return
	}

	h.respond(str, st)
}

func (h *h3conn) addRequest(q quictrace.H3Request) int {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.rec.Requests = append(h.rec.Requests, q)

	return len(h.rec.Requests) - 1
}

// requestOf is what a scenario needs to know of a request's fields.
func requestOf(fields []quictrace.FieldLine) request {
	var st request
	for _, f := range fields {
		switch f.Name {
		case ":path":
			st.path = f.Value
		case ":method":
			st.method = f.Value
		case ":authority":
			st.host = f.Value
		case "origin":
			st.origin = f.Value
		case "access-control-request-headers":
			st.preflightHeaders = f.Value
		}
	}

	return st
}

// firstRequest records the connection's first request's headers in its
// capture, which name the browser (its user agent).
func (h *h3conn) firstRequest(fields []quictrace.FieldLine) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if len(h.c.Profile.Headers) > 0 || h.c.Finished {
		return
	}

	for _, f := range fields {
		if !strings.HasPrefix(f.Name, ":") {
			h.c.Profile.Headers = append(h.c.Profile.Headers, profile.Header{
				Name:  f.Name,
				Value: f.Value,
			})
		}
	}
}

// respond answers a finished request as the scenario says; /done hands
// the page over first.
func (h *h3conn) respond(str *quic.Stream, st request) {
	h.log.arrived(st.path)

	r := h.sc.answer(st)
	if h.early != nil && h.early.early(int64(str.StreamID())) {
		// Too early (RFC 8470), with the body it would have had: a
		// navigation's page still asks for /done.
		r.status = 425
	}

	if r.silence && h.log.quic.silence(h.addr) {
		// The connection goes dark: no answer, and nothing more either
		// way, as if the path had died.
		return
	}

	if st.path == "/done" {
		// page() snapshots this connection too, so it runs before h.mu is
		// taken.
		page := h.log.page()
		h.mu.Lock()

		h.c.Page = page
		h.c.Finished = true
		h.log.pageProfile(h.c)
		h.mu.Unlock()
		h.emit()
	}

	time.Sleep(r.delay)

	fields := make([][2]string, 0, 4+len(r.headers))

	fields = append(fields,
		[2]string{":status", strconv.Itoa(r.status)},
		[2]string{"content-type", r.contentType},
		[2]string{"content-length", strconv.Itoa(len(r.body))},
		[2]string{"cache-control", "no-store"},
	)

	for _, f := range r.headers {
		fields = append(fields, [2]string{strings.ToLower(f.Name), f.Value})
	}

	if _, err := str.Write(quictrace.AppendFrame(nil, quictrace.FrameH3Headers, quictrace.EncodeSection(fields))); err != nil {
		return
	}

	body := r.body
	for first := true; len(body) > 0; first = false {
		n := len(body)
		if r.dripChunk > 0 {
			n = min(n, r.dripChunk)
			if !first {
				time.Sleep(r.dripEvery)
			}
		}

		if _, err := str.Write(quictrace.AppendFrame(nil, quictrace.FrameH3Data, body[:n])); err != nil {
			return
		}

		body = body[n:]
	}

	if err := str.Close(); err != nil {
		return
	}

	if r.closeAfter && !r.tcpOnly {
		h.goAway(r.blackhole)
	}
}

// goAway sends GOAWAY, so the client makes no more requests here, and
// closes the connection (H3_NO_ERROR) a moment later; with blackhole, no
// QUIC connection started after that is answered.
func (h *h3conn) goAway(blackhole bool) {
	h.wmu.Lock()

	_, err := h.control.Write(quictrace.AppendFrame(nil, quictrace.FrameH3GoAway, quictrace.AppendVarint(nil, h.maxStream+4)))
	h.wmu.Unlock()

	if err != nil {
		return
	}

	time.AfterFunc(h3GoAwayGrace, func() {
		_ = h.conn.CloseWithError(h3NoError, "")
		if blackhole {
			// CloseWithError has queued the CONNECTION_CLOSE; the
			// connection's address is silenced with the rest.
			time.AfterFunc(100*time.Millisecond, func() {
				h.log.quic.blackhole(h.addr)
			})
		}
	})
}

// recordClose records how the connection ended.
func (h *h3conn) recordClose(cause error) {
	c := &quictrace.Close{
		By:     "server",
		Millis: h.millis(),
	}

	var (
		idle *quic.IdleTimeoutError
		app  *quic.ApplicationError
		tr   *quic.TransportError
	)

	switch {
	case errors.As(cause, &idle):
		c.By = "idle"
	case errors.As(cause, &app):
		if app.Remote {
			c.By = "client"
		}

	case errors.As(cause, &tr):
		if tr.Remote {
			c.By = "client"
		}
	}

	if cause != nil {
		c.Error = cause.Error()
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	h.closed = c
}

// h3Settle bounds settle: far longer than a loaded machine takes to run a
// stream's reader once quic-go has its data.
const h3Settle = 2 * time.Second

// settle waits, until deadline at most, until the server has read and
// recorded what c, the connection as the socket received it, carried on
// the client's unidirectional streams. quic-go hands a packet's streams to
// their readers in no particular order, so /done's request may be answered
// (and the page taken) before the control stream's reader has recorded
// the PRIORITY_UPDATE that came with it.
func (h *h3conn) settle(c *quictrace.Conn, deadline time.Time) {
	want := uniReceived(c)
	for !h.settled(want) && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
}

// settled reports that each stream in want was read to its end there,
// with all its complete frames recorded, or that its reader stopped; a
// stream not accepted yet counts only once the connection has ended.
func (h *h3conn) settled(want map[uint64]int) bool {
	h.mu.Lock()
	defer h.mu.Unlock()

	for id, end := range want {
		r, ok := h.uni[id]
		if (!ok && h.closed == nil) || (ok && !r.ended && (!r.waiting || r.pulled < end)) {
			return false
		}
	}

	return true
}

// uniReceived is how far c's datagrams carried each of the client's
// unidirectional streams without a gap: what quic-go can hand its reader.
func uniReceived(c *quictrace.Conn) map[uint64]int {
	spans := map[uint64][][2]uint64{}

	for _, d := range c.Datagrams {
		for _, p := range d.Packets {
			for _, f := range p.Frames {
				// Client-initiated unidirectional streams' IDs end in 0b10
				// (RFC 9000, section 2.1).
				if f.Type == quictrace.FrameStream && f.Stream != nil && *f.Stream&0x3 == 0x2 {
					spans[*f.Stream] = append(spans[*f.Stream], [2]uint64{f.Offset, f.Offset + f.Length})
				}
			}
		}
	}

	out := make(map[uint64]int, len(spans))

	for id, s := range spans {
		slices.SortFunc(s, func(a, b [2]uint64) int {
			return cmp.Compare(a[0], b[0])
		})

		var end uint64

		for _, span := range s {
			if span[0] > end {
				break
			}

			end = max(end, span[1])
		}

		out[id] = int(end)
	}

	return out
}

// snapshot copies what the connection recorded so far.
func (h *h3conn) snapshot() (*quictrace.H3, *quictrace.Close) {
	h.mu.Lock()
	defer h.mu.Unlock()

	rec := &quictrace.H3{
		Streams:  slices.Clone(h.rec.Streams),
		Requests: slices.Clone(h.rec.Requests),
	}
	for i := range rec.Streams {
		s := &rec.Streams[i]

		s.Frames, s.Encoder, s.Decoder = slices.Clone(s.Frames), slices.Clone(s.Encoder), slices.Clone(s.Decoder)
	}

	for i := range rec.Requests {
		rec.Requests[i].Frames = slices.Clone(rec.Requests[i].Frames)
	}

	var closed *quictrace.Close
	if h.closed != nil {
		closed = new(*h.closed)
	}

	return rec, closed
}

// h3Server is how a scenario serves HTTP/3:
//   - settings: the SETTINGS sent, in order.
//   - blackhole: answer nothing; the socket records and drops every datagram.
//   - versions: QUIC versions accepted (nil: quic-go's default, 1 and 2).
//   - aioquic: serve with aioquic (serveAioquic), which upgrades compatibly to v2.
//   - idleTimeout: max_idle_timeout (zero: h3IdleTimeout).
//   - tooEarly: answer requests on 0-RTT streams with 425 (earlyStreams).
//   - maxStreams: concurrent bidirectional streams a client may open
//     (quic-go's MaxIncomingStreams; zero: its 100).
//   - lowered: the limits each connection resumed with 0-RTT lowers, in
//     order (h3-lowered: lowerLimits).
type h3Server struct {
	settings    [][2]uint64
	blackhole   bool
	versions    []quic.Version
	aioquic     bool
	idleTimeout time.Duration
	tooEarly    bool
	maxStreams  int64
	lowered     []LoweredCase
}

// setting is the value of one of the server's settings, 0 if it sends
// none.
func (s *h3Server) setting(id uint64) uint64 {
	for _, st := range s.settings {
		if st[0] == id {
			return st[1]
		}
	}

	return 0
}

// HTTP3 reports a scenario that also serves HTTP/3, on UDP at its TLS
// port (Server.PacketConn).
func (sc *Scenario) HTTP3() bool {
	return sc.h3 != nil
}

// H3Settings are the SETTINGS the scenario's HTTP/3 server sends, in
// order (id, value); none without HTTP/3.
func (sc *Scenario) H3Settings() [][2]uint64 {
	if sc.h3 == nil {
		return nil
	}

	return slices.Clone(sc.h3.settings)
}

// altSvc advertises HTTP/3 on port, for a day.
func altSvc(port string) hpack.HeaderField {
	return hpack.HeaderField{
		Name:  "alt-svc",
		Value: `h3=":` + port + `"; ma=86400`,
	}
}
