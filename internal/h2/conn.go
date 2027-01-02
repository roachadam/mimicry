// Package h2 is mimicry's HTTP/2 client. It opens connections and sends
// requests the way the profile's browser does (preface, priorities, header
// order, flow control) on golang.org/x/net/http2's Framer, with header
// blocks encoded by internal/hpack. See decision 0001.
//
// A fully read response is never reset: the stream waits for the peer's
// END_STREAM. A request the peer cannot have processed fails with
// ErrConnUnusable and its body unread, so the caller can retry it elsewhere.
package h2

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jonboulle/clockwork"
	"golang.org/x/net/http/httpguts"
	"golang.org/x/net/http2"
	xhpack "golang.org/x/net/http2/hpack"

	"github.com/roachadam/mimicry/internal/headerorder"
	"github.com/roachadam/mimicry/internal/hpack"
	"github.com/roachadam/mimicry/internal/weburl"
	"github.com/roachadam/mimicry/profile"
)

// ErrConnUnusable is returned for a request the peer cannot have processed
// (connection closed or going away before its HEADERS went out, or stream
// refused before its body was read). It is safe to retry on another
// connection with the same body, which RoundTrip has neither read nor closed.
var ErrConnUnusable = errors.New("h2: connection unusable")

// ErrStreamRefused is returned for a request whose stream the peer refused
// (REFUSED_STREAM) before its body was read, when the profile resends
// refused requests on the same connection (HTTP2.RefusedStreamSends). The
// connection stays usable, and the body is neither read nor closed.
var ErrStreamRefused = errors.New("h2: stream refused")

// unsent reports whether err leaves the request unprocessed and its body
// untouched, for a retry.
func unsent(err error) bool {
	return errors.Is(err, ErrConnUnusable) || errors.Is(err, ErrStreamRefused)
}

var (
	// errConnLost fails requests in flight when the connection dies. They
	// may have been processed, so they are not retried.
	errConnLost = errors.New("h2: connection lost with the request in flight")
	// errRefusedAfterBody fails a refused request whose body was already
	// read: it cannot be sent again.
	errRefusedAfterBody = errors.New("h2: stream refused after its request body was read")
	errStreamClosed     = errors.New("h2: stream closed")
	errBodyTooLong      = errors.New("h2: request body longer than its ContentLength")
	errBodyTooShort     = errors.New("h2: request body shorter than its ContentLength")
	errHeaderListSize   = errors.New("h2: response header list larger than advertised")
)

const (
	defaultWindow    = 65535
	defaultFrameSize = 16384
	defaultTableSize = 4096
	// headersPrioritySize is a HEADERS frame's priority fields: the stream
	// dependency and weight (RFC 9113, 6.2).
	headersPrioritySize = 5
	// defaultHeaderListSize bounds a response's header list when the
	// profile advertises no SETTINGS_MAX_HEADER_LIST_SIZE.
	defaultHeaderListSize = 1 << 20
	// maxWindow is the largest flow-control window (RFC 9113, 6.9.1).
	maxWindow = 1<<31 - 1
	// uploadChunk is how much of a request body is read at a time. With
	// Chrome's 16375-byte DATA cap, a chunk goes out as 16375×4+35, as
	// Chrome and Safari send theirs.
	uploadChunk = 65535
	// lingerTimeout bounds how long a fully read, closed response waits for
	// the peer's END_STREAM before the stream is reset.
	lingerTimeout = 10 * time.Second
	// goAwayTimeout bounds how long a connection that failed waits to write
	// its GOAWAY before it closes anyway.
	goAwayTimeout = time.Second
	// resetTimeout bounds how long a stream's RST_STREAM waits to be
	// written before the connection closes: a frame write blocked that
	// long means the peer stopped reading.
	resetTimeout = 5 * time.Second
)

// Conn is a client HTTP/2 connection that opens like the profile's browser.
// It is safe for concurrent use.
type Conn struct {
	conn    net.Conn
	fr      *http2.Framer
	w       connWriter
	headers []profile.Header
	h2      *profile.HTTP2
	clock   clockwork.Clock
	// done is closed once the read loop has finished and the connection is
	// closed.
	done chan struct{}
	// onClose holds what OnClose registered, run once done is closed;
	// finished is set then. Both are guarded by mu.
	onClose  []func()
	finished bool

	// wmu serializes frame writes and guards the HPACK encoder. Lock order:
	// wmu may be held while taking mu, never the reverse.
	wmu    sync.Mutex
	henc   *hpack.Encoder
	hblock []byte

	mu   sync.Mutex
	cond *sync.Cond // broadcast when windows, streams or state change
	// streams in flight, by ID; a stream gets its ID when its HEADERS frame is
	// written, because IDs must increase in the order streams open.
	streams map[uint32]*stream
	nextID  uint32
	// active counts started streams, with or without an ID yet, against the
	// peer's MAX_CONCURRENT_STREAMS.
	active uint32
	// idleSince is when active last fell to zero (or the connection
	// opened).
	idleSince time.Time
	// err is set once the connection is dead; no new streams start.
	err error
	// draining: no new stream may start, but those in flight run on. The
	// connection closes when the last one ends.
	draining bool
	// goneAway: c wrote a GOAWAY (GoAway or the profile's reply).
	goneAway bool
	// Peer settings.
	maxFrameSize  uint32
	initialWindow int32
	maxStreams    uint32
	// connectProtocol is the peer's SETTINGS_ENABLE_CONNECT_PROTOCOL:
	// extended CONNECT (RFC 8441) may open WebSockets on c.
	connectProtocol bool
	// sendWindow is the connection-level window for our DATA.
	sendWindow int32
	// Receive flow control. Consumed bytes are returned with WINDOW_UPDATE
	// once they reach the thresholds. recvConnAvail is what the peer may
	// still send on the connection.
	recvStreamWindow uint32
	recvConnWindow   uint32
	recvConnUnacked  uint32
	recvConnAvail    int64
	streamThreshold  uint32
	connThreshold    uint32
	// Chromium's timers: credit is also returned once updateInterval has
	// passed since the last WINDOW_UPDATE. A request that starts after
	// idlePing without reads sends a PING, whose ACK must come back within
	// idlePing or the connection closes.
	updateInterval time.Duration
	connLastUpdate time.Time
	idlePing       time.Duration
	lastRead       time.Time
	pingCount      uint64
	// pingTimer is set while a PING awaits its ACK.
	pingTimer clockwork.Timer

	// canon canonicalizes response header names; only the read loop uses
	// it.
	canon headerorder.Canon

	// onHeadersHook is set by tests only. It runs in the read loop before
	// a response is delivered.
	onHeadersHook func()
	// onPeerEndHook is set by tests only. It runs in the read loop when a
	// response's HEADERS or DATA frame ends the stream, after the frame's
	// content reaches the caller and before the stream ends.
	onPeerEndHook func()
}

type stream struct {
	c          *Conn
	id         uint32 // 0 until the HEADERS frame is written
	sendWindow int32
	// recvWindow is what the peer may still send on the stream; more is a
	// FLOW_CONTROL_ERROR.
	recvWindow int64
	// resp is the response headers, or an error, handed to RoundTrip
	// once (deliver) under body.mu; whoever sets delivered hands it.
	resp      responseOrError
	respReady bool
	body      pipe
	// unacked counts consumed body bytes not yet returned by WINDOW_UPDATE;
	// lastUpdate is when credit was last returned (or the stream opened).
	unacked    uint32
	lastUpdate time.Time
	// delivered is set once resp was sent (headers or the stream's end).
	// Later HEADERS frames are trailers.
	delivered bool
	// bodyStarted is set once the request body is being read: a refusal
	// after that cannot be retried with the same body.
	bodyStarted bool
	// done is set when the stream ended, with err (io.EOF for a normal end).
	done bool
	err  error
	// linger resets the stream if the peer never sends END_STREAM after the
	// caller read the whole body and closed it.
	linger clockwork.Timer
	// stopCtx stops the request context from resetting the stream; nil
	// for a context that never ends.
	stopCtx func() bool
	// weight is the HEADERS priority weight the stream was opened with,
	// its level in Chromium's dependency lists (Conn.parent).
	weight uint8
	// peerEnded is set as soon as a frame with the peer's END_STREAM is
	// read, before the caller sees it: from then on the stream is no new
	// request's parent, though it stays in c.streams until endStream.
	peerEnded bool
	// connect is set on a CONNECT tunnel's stream (Tunnel) before it is
	// sent, and open once the proxy answered it 2xx: the peer's
	// END_STREAM then ends only what it sends (peerEnd), our side staying
	// open until the tunnel closes. Both belong to the read loop.
	connect, open bool
}

type responseOrError struct {
	resp *http.Response
	err  error
}

// deliver hands RoundTrip r. Whoever sets s.delivered calls it, once; c.mu
// may be held, as body.mu is always taken last.
func (s *stream) deliver(r responseOrError) {
	p := &s.body
	p.mu.Lock()

	s.resp, s.respReady = r, true

	p.cond.Broadcast()
	p.mu.Unlock()
}

// response waits for what deliver hands over.
func (s *stream) response() responseOrError {
	p := &s.body
	p.mu.Lock()
	defer p.mu.Unlock()

	for !s.respReady {
		p.cond.Wait()
	}

	return s.resp
}

// ending is how a stream ends: with err, and RST_STREAM code if rst.
type ending struct {
	err  error
	rst  bool
	code http2.ErrCode
}

// New opens an HTTP/2 connection on conn, which must have negotiated "h2",
// and sends the profile's preface. p must have HTTP2; clock drives the
// profile's timers.
func New(conn net.Conn, p *profile.Spec, clock clockwork.Clock) (*Conn, error) {
	h2 := p.HTTP2
	firstID := h2.FirstStreamID

	if firstID == 0 {
		firstID = 1
	}

	now := clock.Now()
	c := &Conn{
		conn:             conn,
		headers:          p.Headers,
		h2:               h2,
		clock:            clock,
		done:             make(chan struct{}),
		henc:             hpack.NewEncoder(h2.HPACK),
		streams:          map[uint32]*stream{},
		nextID:           firstID,
		maxFrameSize:     defaultFrameSize,
		initialWindow:    defaultWindow,
		maxStreams:       100,
		sendWindow:       defaultWindow,
		recvStreamWindow: defaultWindow,
		recvConnWindow:   defaultWindow + h2.WindowUpdate,
		updateInterval:   time.Duration(h2.WindowUpdateIntervalMillis) * time.Millisecond,
		connLastUpdate:   now,
		idlePing:         time.Duration(h2.IdlePingMillis) * time.Millisecond,
		lastRead:         now,
		idleSince:        now,
	}

	c.w.conn = conn
	c.fr = http2.NewFramer(&c.w, conn)
	c.recvConnAvail = int64(c.recvConnWindow)
	c.cond = sync.NewCond(&c.mu)

	tableSize := uint32(defaultTableSize)
	readFrameSize := uint32(defaultFrameSize)
	headerListSize := uint32(defaultHeaderListSize)

	for _, s := range h2.Settings {
		switch http2.SettingID(s.ID) {
		case http2.SettingInitialWindowSize:
			c.recvStreamWindow = s.Value
		case http2.SettingHeaderTableSize:
			tableSize = s.Value
		case http2.SettingMaxFrameSize:
			readFrameSize = s.Value
		case http2.SettingMaxHeaderListSize:
			headerListSize = s.Value
		default:
			// The rest of the profile's SETTINGS change nothing locally.
		}
	}

	c.recvStreamWindow += h2.StreamWindowUpdate

	c.streamThreshold = h2.StreamUpdateThreshold

	if c.streamThreshold == 0 {
		c.streamThreshold = c.recvStreamWindow / 2
	}

	c.connThreshold = h2.ConnectionUpdateThreshold
	if c.connThreshold == 0 {
		c.connThreshold = c.recvConnWindow / 2
	}

	// The peer is held to what we advertise.
	c.fr.SetMaxReadFrameSize(readFrameSize)
	// onData copies a DATA frame's payload before the next frame is read,
	// and nothing else keeps a frame.
	c.fr.SetReuseFrames()

	c.fr.ReadMetaHeaders = xhpack.NewDecoder(tableSize, nil)
	c.fr.MaxHeaderListSize = headerListSize

	if err := writePreface(&c.w, c.fr, h2); err != nil {
		return nil, err
	}

	go c.readLoop()

	return c, nil
}

// Decline sends what New sends on conn, then GOAWAY (NO_ERROR), and closes
// conn without acknowledging the server's SETTINGS. Firefox does this to a
// connection made unnecessary by coalescing; see decision 0023. conn is
// closed on errors too.
func Decline(conn net.Conn, p *profile.Spec) error {
	w := &connWriter{
		conn: conn,
	}
	fr := http2.NewFramer(w, conn)

	err := writePreface(w, fr, p.HTTP2)
	if err == nil {
		err = fr.WriteGoAway(0, http2.ErrCodeNo, nil)
	}

	if err != nil {
		_ = conn.Close()
		return err
	}

	go func() {
		_ = conn.SetReadDeadline(time.Now().Add(declineLinger))
		_, _ = io.Copy(io.Discard, conn)
		_ = conn.Close()
	}()

	return nil
}

// declineLinger bounds how long a declined connection drains what the
// server sent before it closes. Closing with unread data resets the
// connection, and the reset can overtake our frames.
const declineLinger = time.Second

func priorityParam(p profile.PriorityParam) http2.PriorityParam {
	return http2.PriorityParam{
		StreamDep: p.DependsOn,
		Exclusive: p.Exclusive,
		Weight:    p.Weight,
	}
}

// Close closes the connection; in-flight requests fail.
func (c *Conn) Close() error {
	return c.conn.Close()
}

// GoAway sends GOAWAY (NO_ERROR) and takes no more requests. Those in
// flight run to completion and the connection closes after the last, or
// after declineLinger if idle. Firefox does this once the origin's HTTP/3
// connection is up; see concepts/http3.md.
func (c *Conn) GoAway() {
	c.mu.Lock()

	if c.err != nil || c.draining {
		c.mu.Unlock()

		return
	}

	c.draining = true
	c.goneAway = true

	idle := c.active == 0
	// Counted as a stream until the frame is written, so the last stream
	// ending meanwhile does not close the connection under it.
	c.active++
	c.cond.Broadcast()
	c.mu.Unlock()
	c.wmu.Lock()

	_ = c.fr.WriteGoAway(0, http2.ErrCodeNo, nil)
	c.wmu.Unlock()
	c.mu.Lock()

	c.active--

	ended := c.active == 0
	c.mu.Unlock()

	switch {
	case idle:
		c.clock.AfterFunc(declineLinger, func() {
			_ = c.conn.Close()
		})

	case ended:
		// The streams in flight ended while it was written.
		_ = c.conn.Close()
	}
}

// Done is closed once the connection has finished: closed by either side,
// failed, or drained after GOAWAY.
func (c *Conn) Done() <-chan struct{} {
	return c.done
}

// OnClose runs f once c has finished (Done is closed): at once, on the
// caller's goroutine, if it has; otherwise on the read loop as it exits.
// f runs with none of c's locks held.
func (c *Conn) OnClose(f func()) {
	c.mu.Lock()

	if !c.finished {
		c.onClose = append(c.onClose, f)
		c.mu.Unlock()

		return
	}

	c.mu.Unlock()
	f()
}

// finish runs what OnClose registered, once.
func (c *Conn) finish() {
	c.mu.Lock()

	fs := c.onClose

	c.onClose, c.finished = nil, true
	c.mu.Unlock()

	for _, f := range fs {
		f()
	}
}

// CanTakeNewRequest reports whether new requests can start on c.
func (c *Conn) CanTakeNewRequest() bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.err == nil && !c.draining
}

// IdleSince reports when c's last request ended (or c opened), and false
// while it has requests in flight.
func (c *Conn) IdleSince() (time.Time, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.idleSince, c.active == 0
}

// hopByHop are connection-level headers HTTP/2 forbids (RFC 9113, 8.2.2).
var hopByHop = map[string]bool{
	"connection":        true,
	"proxy-connection":  true,
	"keep-alive":        true,
	"transfer-encoding": true,
	"upgrade":           true,
	"host":              true,
}

func skipHeader(name string) bool {
	return hopByHop[name]
}

// RoundTrip sends req on a new stream and returns the response once its
// headers arrive. Closing the body early resets the stream, and the request
// context bounds body reads too. req.Body is closed, except with
// ErrConnUnusable or ErrStreamRefused, which leave it unread for the retry.
func (c *Conn) RoundTrip(req *http.Request) (*http.Response, error) {
	ctx := req.Context()
	hasBody := req.Body != nil && req.Body != http.NoBody
	length := bodyLength(req)

	// Room for the usual header list on the stack: it is encoded, then
	// dropped.
	var fields [40]hpack.Field

	head, err := c.head(fields[:0], req, length, "")
	if err != nil {
		closeBody(req)

		return nil, err
	}

	s, err := c.newStream(ctx)
	if err != nil {
		if !errors.Is(err, ErrConnUnusable) {
			closeBody(req)
		}

		return nil, err
	}

	if err := c.writeHeaders(s, head); err != nil {
		c.endStream(s, ending{
			err: err,
		})

		// The first ending wins: a cancel may have come first.
		r := s.response()
		if !unsent(r.err) {
			closeBody(req)
		}

		return nil, r.err
	}

	if hasBody {
		go c.sendBody(ctx, s, req.Body, length)
	}

	r := s.response()
	if r.err != nil {
		return nil, r.err
	}

	r.resp.Request = req

	return r.resp, nil
}

func closeBody(req *http.Request) {
	if req.Body != nil {
		_ = req.Body.Close()
	}
}

// requestHead is a request's header list, in the order it is sent, and how
// its HEADERS frame goes out.
type requestHead struct {
	fields []hpack.Field
	// weight overrides the profile's HEADERS weight when not zero.
	weight    uint8
	endStream bool
	// emptyData ends the stream with an empty DATA frame after the
	// headers (profile.EmptyBody.Data).
	emptyData bool
}

// bodyLength is the length of req's body as RoundTrip sends it: 0 for
// none, -1 when unknown (as in net/http, a body with ContentLength 0).
func bodyLength(req *http.Request) int64 {
	if req.Body == nil || req.Body == http.NoBody {
		return 0
	}

	if req.ContentLength <= 0 {
		return -1
	}

	return req.ContentLength
}

// Head returns the header list, pseudo-headers first, that a connection
// for p sends for req, or the error RoundTrip would return before sending.
func Head(p *profile.Spec, req *http.Request) ([]hpack.Field, error) {
	head, err := buildHead(nil, p.Headers, p.HTTP2, req, bodyLength(req), "")
	return head.fields, err
}

// head builds req's header list for c, appending it to dst.
func (c *Conn) head(dst []hpack.Field, req *http.Request, length int64, protocol string) (requestHead, error) {
	return buildHead(dst, c.headers, c.h2, req, length, protocol)
}

// buildHead builds req's header list, appending it to dst: pseudo-headers
// in the profile's order, then the headers through headerorder. length is
// 0 for no body and -1 when unknown. A protocol makes an extended CONNECT
// (RFC 8441), with :protocol after the profile's pseudo-headers as
// browsers place it. Fields not valid on the wire are an error, as in
// net/http.
func buildHead(dst []hpack.Field, headers []profile.Header, h2p *profile.HTTP2, req *http.Request, length int64, protocol string) (requestHead, error) {
	method := req.Method
	if method == "" {
		method = http.MethodGet
	}

	if protocol != "" {
		method = http.MethodConnect
	}

	if !httpguts.ValidHeaderFieldName(method) {
		return requestHead{}, fmt.Errorf("h2: invalid method %q", method)
	}

	host := req.Host
	if host == "" {
		host = req.URL.Host
	}

	// "h:" is "h" with the scheme's default port, as browsers write it.
	host = strings.TrimSuffix(host, ":")
	if !httpguts.ValidHostHeader(host) {
		return requestHead{}, fmt.Errorf("h2: invalid host %q", host)
	}

	path := weburl.RequestURI(req.URL)
	if (!strings.HasPrefix(path, "/") && path != "*") || !httpguts.ValidHeaderFieldValue(path) {
		return requestHead{}, fmt.Errorf("h2: invalid path %q", path)
	}

	pseudo := map[string]string{
		":method":    method,
		":authority": host,
		":scheme":    req.URL.Scheme,
		":path":      path,
	}
	plan := headerorder.PlanFrom(req.Context())

	// A body's length is the one declared, never the caller's header:
	// unknown, or not sent by the browser, it is none, not even a profile
	// default. Without a body, the plan says whether the browser sends
	// content-length: 0 (profile.EmptyBody).
	var sets []headerorder.Set

	empty := length == 0 && protocol == "" && plan != nil && plan.ZeroContentLength

	switch {
	case length != 0:
		set := headerorder.Set{
			Name: "content-length",
		}
		if length > 0 && (plan == nil || !plan.NoContentLength) {
			set.Value = strconv.FormatInt(length, 10)
		}

		sets = []headerorder.Set{
			set,
		}

	case empty:
		sets = []headerorder.Set{
			{
				Name:  "content-length",
				Value: "0",
			},
		}
	}

	list := headers
	head := requestHead{
		endStream: length == 0 && protocol == "" && (!empty || !plan.EmptyData),
		emptyData: empty && plan.EmptyData,
	}

	var (
		table  *profile.HeaderTable
		ownRun bool
	)

	if plan != nil {
		list, table, ownRun = plan.Headers, plan.Table, plan.OwnRun
		head.weight = plan.Weight
	}

	// Room for the usual list on the stack; head.fields is the copy kept.
	var buf [32]headerorder.Field

	built := headerorder.Build(buf[:0], list, headerorder.WithoutFraming(req.Header), sets, skipHeader, table, ownRun)
	if empty && plan.ZeroContentLengthLast {
		built = headerorder.ToEnd(built, "content-length")
	}

	ordered, err := headerorder.Place(built, headerorder.PlacementsFrom(req.Context()))
	if err != nil {
		return requestHead{}, err
	}

	head.fields = slices.Grow(dst, len(h2p.PseudoHeaderOrder)+1+len(ordered))
	for _, name := range h2p.PseudoHeaderOrder {
		head.fields = append(head.fields, hpack.Field{
			Name:  name,
			Value: pseudo[name],
		})
	}

	if protocol != "" {
		head.fields = append(head.fields, hpack.Field{
			Name:  ":protocol",
			Value: protocol,
		})
	}

	for _, f := range ordered {
		if !httpguts.ValidHeaderFieldName(f.Name) {
			return requestHead{}, fmt.Errorf("h2: invalid header field name %q", f.Name)
		}

		if !httpguts.ValidHeaderFieldValue(f.Value) {
			// The value is not quoted: it may be a secret.
			return requestHead{}, fmt.Errorf("h2: invalid value for header field %q", f.Name)
		}

		if f.Name == "cookie" {
			crumbs := headerorder.Crumbs(f.Value)
			if h2p.SplitCookie {
				// One field per cookie (RFC 9113, 8.2.3), as browsers send.
				for _, crumb := range crumbs {
					head.fields = append(head.fields, hpack.Field{
						Name:  f.Name,
						Value: crumb,
					})
				}

				continue
			}

			f.Value = strings.Join(crumbs, "; ")
		}

		head.fields = append(head.fields, hpack.Field{
			Name:  f.Name,
			Value: f.Value,
		})
	}

	return head, nil
}

// newStream waits, as long as ctx allows, for room under the peer's
// MAX_CONCURRENT_STREAMS, then starts a stream that ctx resets.
func (c *Conn) newStream(ctx context.Context) (*stream, error) {
	var w wake
	defer w.done()

	c.mu.Lock()
	defer c.mu.Unlock()

	for {
		if c.err != nil || c.draining {
			return nil, ErrConnUnusable
		}

		if err := ctx.Err(); err != nil {
			return nil, err
		}

		if c.active < c.maxStreams {
			break
		}

		w.wait(ctx, c)
	}

	s := &stream{
		c:          c,
		recvWindow: int64(c.recvStreamWindow),
	}

	s.body.init(s)

	if ctx.Done() != nil {
		s.stopCtx = context.AfterFunc(ctx, func() {
			c.reset(s, http2.ErrCodeCancel, ctx.Err())
		})
	}

	c.active++

	return s, nil
}

// stopCancel stops the request context from resetting s. c.mu must be
// held.
func (s *stream) stopCancel() {
	if s.stopCtx != nil {
		s.stopCtx()
	}
}

func (c *Conn) broadcast() {
	c.mu.Lock()
	c.cond.Broadcast()
	c.mu.Unlock()
}

// wake makes ctx's end broadcast c.cond for a wait on it, registered by
// the first wait that blocks: most never do.
type wake struct {
	stop func() bool
}

// wait waits for c.cond's next broadcast, ctx's end included. c.mu must
// be held.
func (w *wake) wait(ctx context.Context, c *Conn) {
	if w.stop == nil {
		// Registered with mu held, so a ctx ending now still finds the
		// wait.
		w.stop = context.AfterFunc(ctx, c.broadcast)
	}

	c.cond.Wait()
}

// done unregisters w once the waiting is over.
func (w *wake) done() {
	if w.stop != nil {
		w.stop()
	}
}

// writeHeaders gives s its stream ID and writes head as HEADERS plus
// CONTINUATION frames, then the profile's per-stream WINDOW_UPDATE. All of
// it happens under one hold of wmu, so HPACK state and stream IDs follow
// the order frames go out.
func (c *Conn) writeHeaders(s *stream, head requestHead) error {
	c.wmu.Lock()
	defer c.wmu.Unlock()

	c.mu.Lock()

	if s.done {
		// Cancelled before it was sent.
		err := s.err
		c.mu.Unlock()

		return err
	}

	if c.err != nil || c.draining {
		c.mu.Unlock()

		return ErrConnUnusable
	}

	id := c.nextID

	c.nextID += 2

	if c.nextID >= 1<<31 {
		// No ID is left for another stream.
		c.draining = true
	}

	// The weight places the stream in Chromium's dependency lists.
	var weight uint8
	if p := c.h2.HeadersPriority; p != nil {
		weight = p.Weight
		if head.weight != 0 {
			weight = head.weight
		}
	}

	var parent uint32
	if c.h2.HeadersPriority != nil && c.h2.ChainPriorities {
		parent = c.parent(weight)
	}

	s.weight = weight
	s.id = id
	s.lastUpdate = c.clock.Now()
	// Take the window in force as the stream joins c.streams; later
	// SETTINGS adjust it with the other open streams.
	s.sendWindow = c.initialWindow
	c.streams[id] = s

	frameSize := int(c.maxFrameSize)
	if m := c.h2.MaxHeaderFrame; m > 0 {
		frameSize = min(frameSize, int(m))
	}

	c.mu.Unlock()

	c.hblock = c.henc.AppendBlock(c.hblock[:0], head.fields)

	block := c.hblock
	first := block

	// The frame size bounds the whole payload (RFC 9113, section 4.2): a
	// HEADERS frame's priority fields take 5 bytes of it, as Firefox and
	// Chromium count them.
	firstSize := frameSize
	if c.h2.HeadersPriority != nil {
		firstSize -= headersPrioritySize
	}

	if len(first) > firstSize {
		first = block[:firstSize]
	}

	param := http2.HeadersFrameParam{
		StreamID:      id,
		BlockFragment: first,
		EndStream:     head.endStream,
		EndHeaders:    len(first) == len(block),
	}
	if p := c.h2.HeadersPriority; p != nil {
		param.Priority = priorityParam(*p)
		// As on the wire, like the profile's (captured from frames).
		param.Priority.Weight = weight
		if c.h2.ChainPriorities {
			param.Priority.StreamDep = parent
			param.Priority.Exclusive = true
		}
	}

	// The request's frames go out in one write, joining the opening when
	// it waits for them.
	batch := c.w.pending || len(block) > len(first) || c.h2.StreamWindowUpdate > 0 || head.emptyData

	c.w.hold = batch

	if err := c.fr.WriteHeaders(param); err != nil {
		return c.headersFailed(id, err)
	}

	for rest := block[len(first):]; len(rest) > 0; {
		chunk := rest
		if len(chunk) > frameSize {
			chunk = rest[:frameSize]
		}

		rest = rest[len(chunk):]
		if err := c.fr.WriteContinuation(id, len(rest) == 0, chunk); err != nil {
			return c.headersFailed(id, err)
		}
	}

	if inc := c.h2.StreamWindowUpdate; inc > 0 {
		if err := c.fr.WriteWindowUpdate(id, inc); err != nil {
			return c.headersFailed(id, err)
		}
	}

	if head.emptyData {
		// After the WINDOW_UPDATE, as Firefox sends it.
		if err := c.fr.WriteData(id, true, nil); err != nil {
			return c.headersFailed(id, err)
		}
	}

	if batch {
		if err := c.w.flush(); err != nil {
			return c.headersFailed(id, err)
		}
	}

	c.maybePing()

	return nil
}

// parent returns the stream a new stream of weight depends on, as Chromium
// chains them (net/spdy/http2_priority_dependencies.cc): the newest open
// stream at the nearest weight level at or above weight's, or 0. A stream
// stops being a candidate once the peer's END_STREAM, a reset or a failure
// ends it, whether or not its body was read. c.mu must be held.
func (c *Conn) parent(weight uint8) uint32 {
	var (
		id    uint32
		level uint8
	)

	for open, s := range c.streams {
		if s.peerEnded || s.weight < weight {
			continue
		}

		if id == 0 || s.weight < level || (s.weight == level && open > id) {
			id, level = open, s.weight
		}
	}

	return id
}

// headersFailed handles a header block that did not go out in full. The
// peer cannot have processed the request (ErrConnUnusable), but the HPACK
// encoder is now out of step with the peer, so the connection closes. The
// stream leaves c.streams first so the read loop does not fail it as lost.
// wmu must be held.
func (c *Conn) headersFailed(id uint32, err error) error {
	c.mu.Lock()
	delete(c.streams, id)

	if c.err == nil {
		c.err = ErrConnUnusable
	}

	c.cond.Broadcast()
	c.mu.Unlock()

	_ = c.conn.Close()

	return fmt.Errorf("%w: %w", ErrConnUnusable, err)
}

// broken closes the connection after a failed write, which may have left
// part of a frame on the wire. It returns err.
func (c *Conn) broken(err error) error {
	if err != nil {
		_ = c.conn.Close()
	}

	return err
}

// maybePing sends Chromium's connection check after a request's HEADERS: a
// counting PING, when nothing was read for idlePing and none is in flight.
// wmu must be held.
func (c *Conn) maybePing() {
	if c.idlePing == 0 {
		return
	}

	c.mu.Lock()

	send := c.pingTimer == nil && c.clock.Since(c.lastRead) >= c.idlePing
	if send {
		c.pingCount++

		c.pingTimer = c.clock.AfterFunc(c.idlePing, c.pingTimedOut)
	}

	count := c.pingCount
	c.mu.Unlock()

	if !send {
		return
	}

	var data [8]byte
	binary.BigEndian.PutUint64(data[:], count)

	_ = c.broken(c.fr.WritePing(false, data))
}

// pingTimedOut closes a connection whose PING went unanswered: it is dead.
func (c *Conn) pingTimedOut() {
	c.mu.Lock()

	hung := c.pingTimer != nil
	c.mu.Unlock()

	if hung {
		_ = c.conn.Close()
	}
}

// sendBody writes the request body on s and closes it when done. If the
// stream already ended unsent (ErrConnUnusable, ErrStreamRefused), the body
// is left untouched for the retry.
func (c *Conn) sendBody(ctx context.Context, s *stream, body io.ReadCloser, length int64) {
	c.mu.Lock()

	if s.done {
		err := s.err
		c.mu.Unlock()

		if !unsent(err) {
			_ = body.Close()
		}

		return
	}

	s.bodyStarted = true
	c.mu.Unlock()

	defer func() {
		_ = body.Close()
	}()

	if err := c.writeBody(ctx, s, body, length); err != nil {
		c.reset(s, http2.ErrCodeCancel, err)
	}
}

// uploadBufs holds writeBody's buffers: a body's chunk, then one byte for
// hasMore's probe.
var uploadBufs = sync.Pool{
	New: func() any {
		return new([uploadChunk + 1]byte)
	},
}

// writeBody sends body as DATA frames within the flow-control windows, one
// read of up to uploadChunk at a time. With a known length, END_STREAM goes
// on the frame that completes it, as browsers send, and a body longer or
// shorter than declared fails without sending past the length. With an
// unknown length, END_STREAM goes on the read that reports EOF.
func (c *Conn) writeBody(ctx context.Context, s *stream, body io.Reader, length int64) error {
	// sendData has written every byte it was given by the time it returns,
	// so nothing holds the buffer once writeBody does.
	pooled := uploadBufs.Get().(*[uploadChunk + 1]byte) //nolint:forcetypeassert // the pool holds only this type
	defer uploadBufs.Put(pooled)

	buf, probe := pooled[:uploadChunk], pooled[uploadChunk:]

	var sent int64

	for {
		b := buf
		if length >= 0 {
			b = buf[:min(int64(len(buf)), length-sent)]
		}

		n, err := body.Read(b)
		eof := errors.Is(err, io.EOF)

		if err != nil && !eof {
			return err
		}

		sent += int64(n)
		if length >= 0 {
			if sent == length && !eof {
				more, err := hasMore(body, probe)
				if err != nil {
					return err
				}

				if more {
					return errBodyTooLong
				}

				eof = true
			}

			if eof && sent != length {
				return errBodyTooShort
			}
		}

		if _, err := c.sendData(ctx, s, b[:n], eof); err != nil {
			return err
		}

		if eof {
			return nil
		}
	}
}

// hasMore reports whether body has bytes left, reading at most one into
// probe.
func hasMore(body io.Reader, probe []byte) (bool, error) {
	for {
		n, err := body.Read(probe)
		if n > 0 {
			return true, nil
		}

		if errors.Is(err, io.EOF) {
			return false, nil
		}

		if err != nil {
			return false, err
		}
	}
}

// sendData writes data as DATA frames within the flow-control windows; end
// sets END_STREAM on the last one, an empty frame if data is empty. It
// returns how many bytes of data went out, all of them unless it fails.
func (c *Conn) sendData(ctx context.Context, s *stream, data []byte, end bool) (int, error) {
	if len(data) == 0 && end {
		c.mu.Lock()

		done := s.done
		c.mu.Unlock()

		if done {
			return 0, errStreamClosed
		}
	}

	sent := 0

	for len(data) > 0 || end {
		var n int
		if len(data) > 0 {
			var err error

			n, err = c.reserveSend(ctx, s, len(data))
			if err != nil {
				return sent, err
			}
		}

		last := end && n == len(data)

		c.wmu.Lock()

		err := c.broken(c.fr.WriteData(s.id, last, data[:n]))
		c.wmu.Unlock()

		if err != nil {
			return sent, err
		}

		data, sent = data[n:], sent+n

		if last {
			return sent, nil
		}
	}

	return sent, nil
}

// reserveSend waits until both windows allow some data and takes up to want
// bytes from them.
func (c *Conn) reserveSend(ctx context.Context, s *stream, want int) (int, error) {
	var w wake
	defer w.done()

	c.mu.Lock()
	defer c.mu.Unlock()

	for {
		if c.err != nil {
			return 0, c.err
		}

		if s.done {
			return 0, errStreamClosed
		}

		if err := ctx.Err(); err != nil {
			return 0, err
		}

		limit := c.maxFrameSize
		if c.h2.MaxDataFrame > 0 {
			limit = min(limit, c.h2.MaxDataFrame)
		}

		n := min(int32(want), s.sendWindow, c.sendWindow, int32(limit))
		if n > 0 {
			s.sendWindow -= n
			c.sendWindow -= n

			return int(n), nil
		}

		w.wait(ctx, c)
	}
}

// consumed returns flow-control credit once a reader has taken n body
// bytes, at the profile's thresholds or update interval. Like Chrome, the
// connection's update goes before the stream's.
func (c *Conn) consumed(s *stream, n int) {
	now := c.clock.Now()
	c.mu.Lock()

	s.unacked += uint32(n)
	c.recvConnUnacked += uint32(n)

	var streamInc, connInc uint32

	if !s.done && c.due(s.unacked, c.streamThreshold, s.lastUpdate, now) {
		streamInc, s.unacked, s.lastUpdate = s.unacked, 0, now

		s.recvWindow += int64(streamInc)
	}

	if c.due(c.recvConnUnacked, c.connThreshold, c.connLastUpdate, now) {
		connInc, c.recvConnUnacked, c.connLastUpdate = c.recvConnUnacked, 0, now

		c.recvConnAvail += int64(connInc)
	}

	c.mu.Unlock()

	if streamInc == 0 && connInc == 0 {
		return
	}

	c.wmu.Lock()
	defer c.wmu.Unlock()

	if connInc > 0 {
		_ = c.broken(c.fr.WriteWindowUpdate(0, connInc))
	}

	if streamInc > 0 {
		_ = c.broken(c.fr.WriteWindowUpdate(s.id, streamInc))
	}
}

// due reports whether unacked bytes should be returned now. c.mu must be
// held.
func (c *Conn) due(unacked, threshold uint32, last, now time.Time) bool {
	return unacked >= threshold || (c.updateInterval > 0 && unacked > 0 && now.Sub(last) >= c.updateInterval)
}

// bodyClosed handles the caller closing a response body: a fully read one
// lingers, one closed early is reset. Buffered bytes go back to the
// connection window after the reset, as Chromium does.
func (c *Conn) bodyClosed(s *stream, complete bool, discarded int) {
	if complete {
		c.linger(s)
	} else {
		c.reset(s, http2.ErrCodeCancel, errBodyClosed)
	}

	if discarded > 0 {
		_ = c.returnConnCredit(uint32(discarded))
	}
}

// linger waits for the peer's END_STREAM on a fully read, closed body
// instead of resetting the stream: browsers never reset a finished
// response, and many servers send END_STREAM in a separate empty DATA
// frame. A peer that never ends it is reset after lingerTimeout.
//
// If the frame that delivered the body's end also ended the stream, the
// read loop is about to end it; ending it here instead means a caller who
// has closed a complete body finds the connection idle. A stream still
// waiting for END_STREAM stays counted: the peer still counts it against
// its MAX_CONCURRENT_STREAMS.
func (c *Conn) linger(s *stream) {
	c.mu.Lock()

	if s.done {
		c.mu.Unlock()

		return
	}

	if s.peerEnded {
		c.mu.Unlock()
		c.endStream(s, ending{
			err: io.EOF,
		})

		return
	}

	s.stopCancel()

	s.linger = c.clock.AfterFunc(lingerTimeout, func() {
		c.reset(s, http2.ErrCodeCancel, errBodyClosed)
	})
	c.mu.Unlock()
}

// reset sends RST_STREAM with code and ends the stream with err.
func (c *Conn) reset(s *stream, code http2.ErrCode, err error) {
	c.endStream(s, ending{
		err:  err,
		rst:  true,
		code: code,
	})
}

// endStream is where every stream ends, once, with io.EOF or an error. It
// removes s, sends RST_STREAM if asked, delivers the error to RoundTrip or
// the body, and closes a draining connection once its last stream is gone.
// An RST_STREAM not written within resetTimeout closes the connection.
func (c *Conn) endStream(s *stream, e ending) {
	err := e.err

	c.mu.Lock()

	if s.done {
		c.mu.Unlock()

		return
	}

	if s.bodyStarted && unsent(err) {
		// Not wrapped: it must no longer match ErrConnUnusable or
		// ErrStreamRefused.
		err = fmt.Errorf("%w: %s", errRefusedAfterBody, err.Error())
	}

	s.done, s.err = true, err

	id := s.id

	if id != 0 {
		delete(c.streams, id)
	}

	if s.linger != nil {
		s.linger.Stop()
	}

	s.stopCancel()

	// Whoever sets delivered owns the one deliver, so it may happen
	// outside mu.
	deliver := !s.delivered

	s.delivered = true

	c.active--
	if c.active == 0 {
		c.idleSince = c.clock.Now()
	}

	idle := c.draining && c.active == 0
	c.cond.Broadcast()
	c.mu.Unlock()

	// The RST_STREAM goes out before the caller learns of the end, so a
	// request it sends next follows the reset on the wire. Not when a frame
	// is being written, though: that write may be blocked by a peer that
	// stopped reading, and the caller must not wait for it.
	rst := e.rst && id != 0

	var (
		timer clockwork.Timer
		wrote bool
	)

	if rst {
		// A write that stays blocked ends with the connection.
		timer = c.clock.AfterFunc(resetTimeout, func() {
			_ = c.conn.Close()
		})

		if wrote = c.wmu.TryLock(); wrote {
			c.writeReset(id, e.code, timer)
		}
	}

	if deliver {
		s.deliver(responseOrError{
			err: err,
		})
	}

	n := s.body.end(err)

	if rst && !wrote {
		c.wmu.Lock()
		c.writeReset(id, e.code, timer)
	}

	if n > 0 {
		_ = c.returnConnCredit(uint32(n))
	}

	if idle {
		_ = c.conn.Close()
	}
}

// writeReset writes RST_STREAM for stream id, releases wmu, which must be
// held, and stops timer, endStream's bound on the whole of it.
func (c *Conn) writeReset(id uint32, code http2.ErrCode, timer clockwork.Timer) {
	_ = c.broken(c.fr.WriteRSTStream(id, code))
	c.wmu.Unlock()
	timer.Stop()
}

func (c *Conn) readLoop() {
	defer c.finish()
	defer close(c.done)

	err := c.read()
	streamErr := err

	if errors.Is(err, io.EOF) || errors.Is(err, net.ErrClosed) {
		// New requests may go elsewhere; requests already sent may have
		// been processed, so they are not retried.
		err, streamErr = ErrConnUnusable, errConnLost
	}

	c.mu.Lock()

	if c.err == nil {
		c.err = err
	}

	c.cond.Broadcast()
	c.mu.Unlock()

	if ce, ok := errors.AsType[http2.ConnectionError](err); ok {
		c.writeGoAway(http2.ErrCode(ce))
	}

	_ = c.conn.Close()
	// A header block being written goes out, or fails and leaves c.streams,
	// before the streams in flight are failed.
	c.wmu.Lock()
	c.mu.Lock()

	streams := make([]*stream, 0, len(c.streams))
	for _, s := range c.streams {
		streams = append(streams, s)
	}

	c.mu.Unlock()
	c.wmu.Unlock()

	for _, s := range streams {
		c.endStream(s, ending{
			err: streamErr,
		})
	}
}

// writeGoAway tells the peer why the connection is failing. The connection
// closes after goAwayTimeout even if the peer stopped reading.
func (c *Conn) writeGoAway(code http2.ErrCode) {
	t := c.clock.AfterFunc(goAwayTimeout, func() {
		_ = c.conn.Close()
	})
	defer t.Stop()

	c.wmu.Lock()
	defer c.wmu.Unlock()

	_ = c.fr.WriteGoAway(0, code, nil)
}

func (c *Conn) read() error {
	for {
		f, err := c.fr.ReadFrame()
		if se, ok := errors.AsType[http2.StreamError](err); ok {
			// One stream's error (RFC 9113, 5.4.2): only it is reset.
			if s := c.stream(se.StreamID); s != nil {
				c.reset(s, se.Code, se)
			}

			continue
		}

		if errors.Is(err, http2.ErrFrameTooLarge) {
			// Larger than our SETTINGS_MAX_FRAME_SIZE (RFC 9113, 4.2).
			return http2.ConnectionError(http2.ErrCodeFrameSize)
		}

		if err != nil {
			return err
		}

		c.mu.Lock()

		c.lastRead = c.clock.Now()
		c.mu.Unlock()

		switch f := f.(type) {
		case *http2.SettingsFrame:
			if f.IsAck() {
				continue
			}

			if err := c.applySettings(f); err != nil {
				return err
			}

		case *http2.WindowUpdateFrame:
			if err := c.onWindowUpdate(f); err != nil {
				return err
			}

		case *http2.MetaHeadersFrame:
			c.onHeaders(f)
		case *http2.DataFrame:
			if err := c.onData(f); err != nil {
				return err
			}

		case *http2.RSTStreamFrame:
			c.onReset(f)
		case *http2.PingFrame:
			if f.IsAck() {
				c.mu.Lock()

				if c.pingTimer != nil {
					c.pingTimer.Stop()

					c.pingTimer = nil
				}

				c.mu.Unlock()

				continue
			}

			c.wmu.Lock()

			err := c.broken(c.fr.WritePing(true, f.Data))
			c.wmu.Unlock()

			if err != nil {
				return err
			}

		case *http2.GoAwayFrame:
			c.onGoAway(f)
		}
	}
}

func (c *Conn) stream(id uint32) *stream {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.streams[id]
}

func (c *Conn) applySettings(f *http2.SettingsFrame) error {
	var tableSize uint32

	haveTableSize := false

	c.mu.Lock()

	err := f.ForeachSetting(func(s http2.Setting) error {
		if err := s.Valid(); err != nil {
			return err
		}

		switch s.ID {
		case http2.SettingMaxFrameSize:
			c.maxFrameSize = s.Val
		case http2.SettingMaxConcurrentStreams:
			c.maxStreams = s.Val
		case http2.SettingInitialWindowSize:
			delta := int64(s.Val) - int64(c.initialWindow)
			for _, st := range c.streams {
				w := int64(st.sendWindow) + delta
				if w > maxWindow {
					return http2.ConnectionError(http2.ErrCodeFlowControl)
				}

				st.sendWindow = int32(w)
			}

			c.initialWindow = int32(s.Val)

		case http2.SettingHeaderTableSize:
			tableSize, haveTableSize = s.Val, true
		case http2.SettingEnableConnectProtocol:
			// RFC 8441, section 3: once 1, it may not go back to 0.
			if s.Val == 0 && c.connectProtocol {
				return http2.ConnectionError(http2.ErrCodeProtocol)
			}

			c.connectProtocol = s.Val == 1

		case http2.SettingEnablePush:
			// RFC 9113, section 6.5.2: a server enabling push is a
			// PROTOCOL_ERROR.
			if s.Val != 0 {
				return http2.ConnectionError(http2.ErrCodeProtocol)
			}

		default:
			// The rest (advisory or informational) change nothing here.
		}

		return nil
	})

	c.cond.Broadcast()
	c.mu.Unlock()

	if err != nil {
		return err
	}

	// Lock order is wmu then mu, so the encoder is updated after mu is
	// released.
	c.wmu.Lock()
	defer c.wmu.Unlock()

	if haveTableSize {
		c.henc.SetPeerTableSize(tableSize)
	}

	return c.broken(c.fr.WriteSettingsAck())
}

// onWindowUpdate adds the peer's credit. A window past 2^31-1 is a
// FLOW_CONTROL_ERROR: for the connection, or for the stream only.
func (c *Conn) onWindowUpdate(f *http2.WindowUpdateFrame) error {
	c.mu.Lock()

	if f.StreamID == 0 {
		w := int64(c.sendWindow) + int64(f.Increment)
		if w > maxWindow {
			c.mu.Unlock()

			return http2.ConnectionError(http2.ErrCodeFlowControl)
		}

		c.sendWindow = int32(w)
		c.cond.Broadcast()
		c.mu.Unlock()

		return nil
	}

	s := c.streams[f.StreamID]
	if s == nil {
		c.mu.Unlock()

		return nil
	}

	w := int64(s.sendWindow) + int64(f.Increment)
	if w > maxWindow {
		c.mu.Unlock()
		c.reset(s, http2.ErrCodeFlowControl, http2.StreamError{
			StreamID: f.StreamID,
			Code:     http2.ErrCodeFlowControl,
		})

		return nil
	}

	s.sendWindow = int32(w)

	c.cond.Broadcast()
	c.mu.Unlock()

	return nil
}

func (c *Conn) onHeaders(f *http2.MetaHeadersFrame) {
	c.mu.Lock()

	s := c.streams[f.StreamID]
	if s != nil && f.StreamEnded() {
		// No longer a parent, before the caller can see the response.
		s.peerEnded = true
	}

	c.mu.Unlock()

	if s == nil {
		return
	}

	if c.onHeadersHook != nil {
		c.onHeadersHook()
	}

	if f.Truncated {
		c.reset(s, http2.ErrCodeProtocol, errHeaderListSize)

		return
	}

	c.mu.Lock()

	trailers := s.delivered
	c.mu.Unlock()

	if trailers {
		// Trailers are not exposed, but may end the stream.
		if f.StreamEnded() {
			c.peerEnd(s)
		}

		return
	}

	status := f.PseudoValue("status")

	code, err := strconv.Atoi(status)
	if err != nil {
		c.reset(s, http2.ErrCodeProtocol, fmt.Errorf("h2: bad :status %q", status))

		return
	}

	if code >= 100 && code < 200 {
		// Informational; the final response follows.
		if f.StreamEnded() {
			c.reset(s, http2.ErrCodeProtocol, fmt.Errorf("h2: stream ended by a %d response", code))
		}

		return
	}

	regular := f.RegularFields()

	rh := headerorder.NewResponseHeader(&c.canon, len(regular))
	for _, field := range regular {
		rh.Add(field.Name, field.Value)
	}

	h := rh.Header()

	resp := &http.Response{
		Status:        headerorder.StatusLine(status, code),
		StatusCode:    code,
		Proto:         "HTTP/2.0",
		ProtoMajor:    2,
		Header:        h,
		ContentLength: -1,
		Body:          &s.body,
	}
	if cl := h.Get("Content-Length"); cl != "" {
		if n, err := strconv.ParseInt(cl, 10, 64); err == nil && n >= 0 {
			resp.ContentLength = n
		}
	}

	s.body.setExpected(resp.ContentLength)
	c.mu.Lock()

	if s.done {
		// Ended meanwhile (a cancel): RoundTrip has its error.
		c.mu.Unlock()

		return
	}

	s.delivered = true
	s.open = s.connect && code/100 == 2
	s.deliver(responseOrError{
		resp: resp,
	})
	c.mu.Unlock()

	if f.StreamEnded() {
		if c.onPeerEndHook != nil {
			c.onPeerEndHook()
		}

		c.peerEnd(s)
	}
}

// onData buffers a DATA frame's payload for the stream's reader. The whole
// frame, padding included, counts against both receive windows.
func (c *Conn) onData(f *http2.DataFrame) error {
	size := f.Length

	c.mu.Lock()

	c.recvConnAvail -= int64(size)
	if c.recvConnAvail < 0 {
		c.mu.Unlock()

		return http2.ConnectionError(http2.ErrCodeFlowControl)
	}

	s := c.streams[f.StreamID]

	var streamErr error

	code := http2.ErrCodeFlowControl

	if s != nil {
		// Before its data reaches the reader (see onHeaders).
		s.peerEnded = s.peerEnded || f.StreamEnded()

		s.recvWindow -= int64(size)

		switch {
		case s.recvWindow < 0:
			streamErr = http2.StreamError{
				StreamID: f.StreamID,
				Code:     code,
			}

		case !s.delivered:
			code = http2.ErrCodeProtocol
			streamErr = errors.New("h2: DATA before the response headers")
		}
	}

	c.mu.Unlock()

	if s == nil {
		// A stream we already closed: still return the connection credit.
		return c.returnConnCredit(size)
	}

	if streamErr != nil {
		c.reset(s, code, streamErr)

		return c.returnConnCredit(size)
	}

	if data := f.Data(); len(data) > 0 && !s.body.write(data) {
		// The body was closed or ended: nobody will read these bytes.
		if err := c.returnConnCredit(size); err != nil {
			return err
		}
	} else if pad := int(size) - len(f.Data()); pad > 0 {
		c.consumed(s, pad)
	}

	if f.StreamEnded() {
		if c.onPeerEndHook != nil {
			c.onPeerEndHook()
		}

		c.peerEnd(s)
	}

	return nil
}

// peerEnd handles the peer's END_STREAM on s, on the read loop: the stream
// ends, but an open tunnel's (Tunnel) ends only what the peer sends, its
// body reading to EOF, and stays counted and writable until the tunnel's
// Close resets it, as a browser keeps its side of a tunnel the proxy ended
// until it closes the socket.
func (c *Conn) peerEnd(s *stream) {
	if s.open {
		s.body.end(io.EOF)

		return
	}

	c.endStream(s, ending{
		err: io.EOF,
	})
}

// returnConnCredit counts size bytes that no reader will consume towards the
// connection's WINDOW_UPDATE.
func (c *Conn) returnConnCredit(size uint32) error {
	now := c.clock.Now()
	c.mu.Lock()

	if c.err != nil {
		c.mu.Unlock()

		return nil
	}

	c.recvConnUnacked += size

	var inc uint32

	if c.due(c.recvConnUnacked, c.connThreshold, c.connLastUpdate, now) {
		inc, c.recvConnUnacked, c.connLastUpdate = c.recvConnUnacked, 0, now

		c.recvConnAvail += int64(inc)
	}

	c.mu.Unlock()

	if inc == 0 {
		return nil
	}

	c.wmu.Lock()
	defer c.wmu.Unlock()

	return c.broken(c.fr.WriteWindowUpdate(0, inc))
}

// onReset ends a stream the peer reset. A refused stream was not processed
// (RFC 9113, 8.7). With the profile's RefusedStreamSends set, it fails with
// ErrStreamRefused and the connection stays usable, for the request to be
// resent on it, as browsers do. Unset (unmeasured), it fails with
// ErrConnUnusable and the connection drains, closing once idle so a pool
// that drops it does not leak it.
func (c *Conn) onReset(f *http2.RSTStreamFrame) {
	s := c.stream(f.StreamID)
	if s == nil {
		return
	}

	var err error = http2.StreamError{
		StreamID: f.StreamID,
		Code:     f.ErrCode,
	}
	if f.ErrCode == http2.ErrCodeRefusedStream {
		if c.h2.RefusedStreamSends > 0 {
			err = fmt.Errorf("%w: %w", ErrStreamRefused, err)
		} else {
			c.mu.Lock()

			c.draining = true
			c.mu.Unlock()

			err = fmt.Errorf("%w: %w", ErrConnUnusable, err)
		}
	}

	c.endStream(s, ending{
		err: err,
	})
}

// onGoAway stops new streams. Streams past LastStreamID fail with
// ErrConnUnusable; the others run to completion, then the connection closes.
func (c *Conn) onGoAway(f *http2.GoAwayFrame) {
	c.mu.Lock()

	// The profile's reply, unless a GOAWAY already went out.
	reply := c.h2.GoAwayReply != "" && !c.goneAway && c.err == nil
	if reply {
		// Counted as a stream until the reply is written, as in GoAway.
		c.active++

		c.goneAway = true
	}

	c.draining = true

	var refused []*stream

	for id, s := range c.streams {
		if id > f.LastStreamID {
			refused = append(refused, s)
		}
	}

	idle := c.active == 0
	c.cond.Broadcast()
	c.mu.Unlock()

	if reply {
		c.wmu.Lock()

		_ = c.fr.WriteGoAway(0, errCode(c.h2.GoAwayReply), nil)
		c.wmu.Unlock()
		c.mu.Lock()

		c.active--

		idle = c.active == 0
		c.mu.Unlock()
	}

	for _, s := range refused {
		c.endStream(s, ending{
			err: fmt.Errorf("%w: GOAWAY after stream %d", ErrConnUnusable, f.LastStreamID),
		})
	}

	if idle {
		_ = c.conn.Close()
	}
}

// errCode is the error code named name (profile.HTTP2.GoAwayReply).
func errCode(name string) http2.ErrCode {
	for code := http2.ErrCodeNo; code <= http2.ErrCodeHTTP11Required; code++ {
		if code.String() == name {
			return code
		}
	}

	return http2.ErrCodeInternal
}
