package server

import (
	"bytes"
	"crypto/tls"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/quic-go/quic-go"
	"github.com/quic-go/quic-go/quicvarint"

	"github.com/roachadam/mimicry/internal/harness/internal/capture"
	"github.com/roachadam/mimicry/internal/harness/internal/quictrace"
	"github.com/roachadam/mimicry/profile"
)

// H3LimitsReduced is the h3-limits-reduced scenario: resumed QUIC
// connections whose 0-RTT the server accepts while its transport
// parameters lower a limit below the one the client remembers from the
// connection that issued its ticket, which RFC 9000 (section 7.4.1)
// forbids a server. Whether the browser closes, keeps to the lowered
// limit, or goes past it, and the server (quic-go, which enforces what it
// advertised) closes for it. See H3LimitsReducedSteps.
var H3LimitsReduced = &Scenario{
	Name: "h3-limits-reduced",
	Doc:  "resumed QUIC connections whose 0-RTT the server accepts while lowering a limit below the remembered one (RFC 9000, 7.4.1 forbids it): two bidirectional streams with one request in 0-RTT and four more after the handshake, a 16 KiB connection window (32 KiB per stream) with a 64 KiB POST after it, and two streams with six requests in 0-RTT: whether the browser closes, keeps to the lowered limits or goes past them",
	multi: h3Page{
		fixedHosts: fixedHosts{
			names: []string{
				h3Host,
			},
			runFor: 40 * time.Second,
		},
		steps: H3LimitsReducedSteps,
	},
	h3: &h3Server{
		idleTimeout:  h3EarlyIdle,
		lowersLimits: true,
	},
}

// Values of H3Step.LowerLimits: the kind of limit lowered.
const (
	// H3LowerStreams lowers initial_max_streams_bidi to
	// h3LoweredStreams.
	H3LowerStreams = "streams"
	// H3LowerData lowers initial_max_data to h3LoweredData and the
	// initial_max_stream_data_* windows to h3LoweredStreamData.
	H3LowerData = "data"
)

// The lowered limits, well below quic-go's defaults (100 streams, 768 KiB
// and 512 KiB windows) and above what a request in 0-RTT needs (one stream,
// under 1 KiB), so only the six requests made together go past them in
// 0-RTT. A stream's window is above the connection's: a request body sent
// on a new stream, which reads the server's stream window when opened,
// meets the connection's first, whose remembered value a client may keep.
const (
	h3LoweredStreams    = 2
	h3LoweredData       = 16 << 10
	h3LoweredStreamData = 32 << 10
)

// H3LimitsReducedSteps lists the h3-limits-reduced page's requests on the
// h3-early schedule (NoWait): a warm-up and a GOAWAY that moves the page to
// HTTP/3, a fresh QUIC connection that leaves a ticket, then, each once the
// last connection idled out, resumed connections:
//   - streams.so with two streams allowed, and 500 ms later four fetches
//     together on the same connection: whether the browser keeps to the
//     lowered limit once the handshake is done;
//   - restore1.so with the full limits, so the next ticket remembers them;
//   - data.so with the lowered windows, and 500 ms later a 64 KiB POST (no
//     browser sends a body in 0-RTT): whether it keeps to the lowered
//     windows;
//   - restore2.so;
//   - six fetches together with two streams allowed, so 0-RTT goes past
//     the lowered limit.
func H3LimitsReducedSteps() []H3Step {
	goAway := h3Fetch(h3Host, "goaway.so", 1000)

	goAway.GoAwayTCP = true

	lowered := func(label string, pause int, kind string) H3Step {
		s := h3Fetch(h3Host, label, pause)

		s.LowerLimits = kind

		return s
	}
	post := lowered("data-late.so", h3ResumeLate, H3LowerData)

	post.Method, post.Body = "POST", strings.Repeat("h3-limits-reduced-", 64<<10/18+1)[:64<<10]

	steps := make([]H3Step, 0, 18)

	steps = append(steps,
		h3Fetch(h3Host, "warm.so", 0),
		goAway,
		h3Fetch(h3Host, "fetch1.so", 1500),
		lowered("streams.so", h3EarlyGap, H3LowerStreams),
		lowered("streams-late-a.so", h3ResumeLate, H3LowerStreams),
	)

	for _, l := range []string{"b", "c", "d"} {
		steps = append(steps, lowered("streams-late-"+l+".so", 0, H3LowerStreams))
	}

	steps = append(steps,
		h3Fetch(h3Host, "restore1.so", h3EarlyGap),
		lowered("data.so", h3EarlyGap, H3LowerData),
		post,
		h3Fetch(h3Host, "restore2.so", h3EarlyGap),
		lowered("burst-a.so", h3EarlyGap, H3LowerStreams),
	)

	for _, l := range []string{"b", "c", "d", "e", "f"} {
		steps = append(steps, lowered("burst-"+l+".so", 0, H3LowerStreams))
	}

	return steps
}

// H3LimitsReducedCaptures is H3ProfileCaptures for h3-limits-reduced, which
// h3gen reads for quic.limitsReduced alone.
func H3LimitsReducedCaptures(dir string, p *profile.Spec) ([]capture.File, error) {
	return existingCaptures(dir, p, H3LimitsReduced)
}

// limitsMode is which limits a lowersLimits scenario's new QUIC connections
// advertise: those of the step the page is due to make next, the one after
// the latest whose request arrived (over any protocol). A connection opens
// before its step's request arrives, so a step's LowerLimits holds for
// every connection opened from its predecessor's request until a later
// step's.
type limitsMode struct {
	mu    sync.Mutex
	steps []H3Step
	next  int
}

// newLimitsMode is sc's limitsMode; nil unless it lowers limits.
func newLimitsMode(sc *Scenario) *limitsMode {
	p, ok := sc.multi.(h3Page)
	if sc.h3 == nil || !sc.h3.lowersLimits || !ok {
		return nil
	}

	return &limitsMode{
		steps: p.steps(),
	}
}

// arrived notes that the request for path arrived.
func (m *limitsMode) arrived(path string) {
	path, _, _ = strings.Cut(path, "?")

	i := slices.IndexFunc(m.steps, func(s H3Step) bool {
		return s.Path() == path
	})
	if i < 0 {
		return
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	m.next = max(m.next, i+1)
}

// config is base with the limits of the step due next.
func (m *limitsMode) config(base *quic.Config) *quic.Config {
	m.mu.Lock()

	kind := ""
	if m.next < len(m.steps) {
		kind = m.steps[m.next].LowerLimits
	}

	m.mu.Unlock()

	c := base.Clone()

	switch kind {
	case H3LowerStreams:
		c.MaxIncomingStreams = h3LoweredStreams
	case H3LowerData:
		c.InitialConnectionReceiveWindow = h3LoweredData
		c.InitialStreamReceiveWindow = h3LoweredStreamData
	}

	return c
}

// quicGoTicketPrefix marks quic-go's entry in a ticket's
// SessionState.Extra: a varint revision, a varint version, then the
// transport parameters it saved for 0-RTT, those of the connection that
// issued the ticket.
const quicGoTicketPrefix = "quic-go1"

// savedLimits are the saved parameters quic-go's ValidFor0RTT holds a
// resumed connection's own to (none may be lower): initial_max_data, the
// three initial_max_stream_data_* windows and the two stream counts.
var savedLimits = []uint64{
	0x04,
	0x05,
	0x06,
	0x07,
	0x08,
	0x09,
}

// forgetLimits zeroes the limits quic-go saved in st, so it accepts 0-RTT
// whatever limits the resuming connection advertises, and returns the
// parameters as saved: what the client remembers.
func forgetLimits(st *tls.SessionState) ([]quictrace.TransportParameter, error) {
	for i, e := range st.Extra {
		body, ok := bytes.CutPrefix(e, []byte(quicGoTicketPrefix))
		if !ok {
			continue
		}

		_, n1, err := quicvarint.Parse(body)
		if err != nil {
			return nil, fmt.Errorf("quic-go's ticket entry: %w", err)
		}

		_, n2, err := quicvarint.Parse(body[n1:])
		if err != nil {
			return nil, fmt.Errorf("quic-go's ticket entry: %w", err)
		}

		params := body[n1+n2:]

		saved, err := quictrace.ParseTransportParameters(params)
		if err != nil {
			return nil, fmt.Errorf("quic-go's ticket entry: %w", err)
		}

		out := append([]byte(quicGoTicketPrefix), body[:n1+n2]...)
		for _, tp := range saved {
			v, err := hexParam(tp)
			if err != nil {
				return nil, err
			}

			if slices.Contains(savedLimits, tp.ID) {
				v = quicvarint.Append(nil, 0)
			}

			out = quicvarint.Append(out, tp.ID)
			out = quicvarint.Append(out, uint64(len(v)))
			out = append(out, v...)
		}

		st.Extra[i] = out

		return saved, nil
	}

	return nil, errors.New("no quic-go entry in the ticket")
}

// hexParam is tp's value as encoded.
func hexParam(tp quictrace.TransportParameter) ([]byte, error) {
	switch {
	case tp.Value != nil:
		return quicvarint.Append(nil, *tp.Value), nil
	case tp.Length == 0:
		return nil, nil
	}

	return nil, fmt.Errorf("quic-go's ticket entry: parameter %#x is not a varint", tp.ID)
}

// forgettingLimits is cfg answering each QUIC connection with a
// configuration of its own, whose resumed tickets go through forgetLimits:
// what they saved is recorded under the client's address (quicLog.tickets).
func (q *quicLog) forgettingLimits(cfg *tls.Config) *tls.Config {
	out := cfg.Clone()
	inner := cfg.GetConfigForClient

	out.GetConfigForClient = func(hello *tls.ClientHelloInfo) (*tls.Config, error) {
		c := cfg
		if inner != nil {
			var err error
			if c, err = inner(hello); err != nil || c == nil {
				return c, err
			}
		}

		c = c.Clone()

		addr := ""
		if hello.Conn != nil {
			addr = hello.Conn.RemoteAddr().String()
		}

		unwrap := c.UnwrapSession

		c.UnwrapSession = func(identity []byte, cs tls.ConnectionState) (*tls.SessionState, error) {
			st, err := unwrap(identity, cs)
			if err != nil || st == nil {
				return st, err
			}

			// A ticket forgetLimits cannot read is left as it is: quic-go
			// then rejects its 0-RTT.
			if saved, err := forgetLimits(st); err == nil {
				q.ticket(addr, saved)
			}

			return st, nil
		}

		return c, nil
	}

	return out
}

// ticket records the parameters the ticket addr resumed was issued with.
func (q *quicLog) ticket(addr string, saved []quictrace.TransportParameter) {
	q.mu.Lock()
	defer q.mu.Unlock()

	if q.tickets == nil {
		q.tickets = map[string][]quictrace.TransportParameter{}
	}

	q.tickets[addr] = saved
}

// H3LimitsOutcome is what a client did on an h3-limits-reduced connection
// whose 0-RTT the server accepted while lowering a limit.
type H3LimitsOutcome struct {
	// Kind is the limit lowered: H3LowerStreams or H3LowerData.
	Kind string
	// Exceeded: what the client sent in 0-RTT already goes past the
	// lowered limit.
	Exceeded bool
	// Close is the client's own first CONNECTION_CLOSE, nil for none: a
	// NO_ERROR reply to the server's close does not count. ClosePackets
	// are the types of the packets carrying it in that datagram, each
	// with "+ACK" when an ACK goes with it.
	Close        *quictrace.Frame
	ClosePackets []string
	// Demand: the client wanted more than the lowered limit, counted from
	// its first: more bidirectional streams, or more bytes on a stream
	// or the connection. Violated: the server closed the connection for
	// going past its limits (FLOW_CONTROL_ERROR, STREAM_LIMIT_ERROR).
	Demand   bool
	Violated bool
}

// String describes o for comparison: what was lowered, then what the
// client did.
func (o H3LimitsOutcome) String() string {
	at := o.Kind + " lowered, within 0-RTT"
	if o.Exceeded {
		at = o.Kind + " lowered, 0-RTT past it"
	}

	switch {
	case o.Close != nil:
		code := "none"
		if o.Close.ErrorCode != nil {
			code = fmt.Sprintf("%#x", *o.Close.ErrorCode)
		}

		return fmt.Sprintf("%s: closed, frame %#x error %s frame type %#x reason %q in %v", at, o.Close.Code, code, o.Close.FrameType, o.Close.Reason, o.ClosePackets)

	case o.Violated:
		return at + ": went past the lowered limit"
	case o.Demand:
		return at + ": kept to the lowered limit"
	}

	return at + ": no demand past the lowered limit"
}

// H3LimitsOutcomeOf is what the client did on c; its Kind is empty if c is
// no connection whose 0-RTT the server accepted while lowering a limit
// below its ticket's.
func H3LimitsOutcomeOf(c *quictrace.Conn) (H3LimitsOutcome, error) {
	var o H3LimitsOutcome

	if !c.Resumed || !c.EarlyData || !c.EarlyDataAccepted || c.TicketTransportParameters == nil {
		return o, nil
	}

	r := paramValues(c.TicketTransportParameters)
	n := paramValues(c.ServerTransportParameters)
	lower := func(ids ...uint64) bool {
		return slices.ContainsFunc(ids, func(id uint64) bool {
			return n[id] < r[id]
		})
	}

	switch streams, data := lower(0x08), lower(0x04, 0x05, 0x06, 0x07); {
	case streams && data:
		return o, errors.New("the server lowered both streams and data; the page lowers one kind at a time")
	case streams:
		o.Kind = H3LowerStreams
	case data:
		o.Kind = H3LowerData
	default:
		return o, nil
	}

	early, all := streamUse(c, true), streamUse(c, false)
	past := func(u use) bool {
		if o.Kind == H3LowerStreams {
			return u.bidi > n[0x08]
		}

		return u.total > n[0x04] || u.bidiMax > n[0x06] || u.uniMax > n[0x07]
	}

	o.Exceeded, o.Demand = past(early), past(all)
	o.Close, o.ClosePackets = ownClose(c)
	o.Violated = c.Close != nil && c.Close.By == "server" &&
		(strings.Contains(c.Close.Error, "FLOW_CONTROL_ERROR") || strings.Contains(c.Close.Error, "STREAM_LIMIT_ERROR"))

	return o, nil
}

// paramValues are the varint parameters in tps by ID.
func paramValues(tps []quictrace.TransportParameter) map[uint64]uint64 {
	out := map[uint64]uint64{}

	for _, tp := range tps {
		if tp.Value != nil {
			out[tp.ID] = *tp.Value
		}
	}

	return out
}

// use is what a client sent on its streams: how many bidirectional ones it
// opened, the most bytes on one bidirectional or unidirectional stream,
// and the bytes on all.
type use struct {
	bidi, bidiMax, uniMax, total uint64
}

// streamUse is c's client streams' use, in its 0-RTT packets alone with
// early.
func streamUse(c *quictrace.Conn, early bool) use {
	ends := map[uint64]uint64{}

	for _, d := range c.Datagrams {
		for _, p := range d.Packets {
			if early && p.Type != quictrace.Packet0RTT {
				continue
			}

			for _, f := range p.Frames {
				if f.Type != quictrace.FrameStream || f.Stream == nil {
					continue
				}

				ends[*f.Stream] = max(ends[*f.Stream], f.Offset+f.Length)
			}
		}
	}

	var u use

	for id, end := range ends {
		u.total += end

		switch id % 4 {
		case 0:
			u.bidi++

			u.bidiMax = max(u.bidiMax, end)

		case 2:
			u.uniMax = max(u.uniMax, end)
		}
	}

	return u
}

// ownClose is the client's first CONNECTION_CLOSE on c and the packets
// that carry it in its datagram, unless it answers the server's close with
// NO_ERROR.
func ownClose(c *quictrace.Conn) (*quictrace.Frame, []string) {
	for _, d := range c.Datagrams {
		var (
			first   *quictrace.Frame
			packets []string
		)

		for pi := range d.Packets {
			p := &d.Packets[pi]

			ack := slices.ContainsFunc(p.Frames, func(f quictrace.Frame) bool {
				return f.Type == quictrace.FrameAck
			})

			for fi := range p.Frames {
				if p.Frames[fi].Type != quictrace.FrameConnectionClose {
					continue
				}

				if first == nil {
					first = &p.Frames[fi]
				}

				t := p.Type
				if ack {
					t += "+ACK"
				}

				packets = append(packets, t)

				break
			}
		}

		if first == nil {
			continue
		}

		if c.Close != nil && c.Close.By == "server" && first.ErrorCode != nil && *first.ErrorCode == 0 {
			return nil, nil
		}

		return first, packets
	}

	return nil, nil
}
