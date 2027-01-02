package server

import (
	"bytes"
	"errors"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/quic-go/quic-go"
	"github.com/quic-go/quic-go/quicvarint"

	"github.com/roachadam/mimicry/internal/harness/internal/quictrace"
	"github.com/roachadam/mimicry/profile"
)

// The h3-lowered scenarios: a QUIC server that accepts 0-RTT on every
// resumed connection but announces limits below those the resumed
// ticket's connection announced, which RFC 9000 (section 7.4.1) forbids:
// what a resuming browser does when a server lowers initial_max_data, the
// stream windows or the stream counts (issue #244). Each resumed
// connection lowers the next of its scenario's cases (LoweredCases);
// every other connection announces h3LimitsFull. See H3LoweredSteps.
var (
	// H3Lowered lowers each limit alone, then all four and two of their
	// subsets, which show which lowered limit a browser names when
	// several are.
	H3Lowered = h3Lowered("h3-lowered", "some of initial_max_data, the initial_max_stream_data limits and the initial_max_streams limits, a different set on each resumed connection: whether and how the browser closes, which limit it names, and where the request and the next ones go", []LoweredCase{
		{
			Limits: []string{profile.LimitStreamsBidi},
		},
		{
			Limits: []string{profile.LimitStreamsUni},
		},
		{
			Limits: []string{profile.LimitStreamData},
		},
		{
			Limits: []string{profile.LimitData},
		},
		{
			Limits: []string{profile.LimitStreamsBidi, profile.LimitStreamsUni, profile.LimitStreamData, profile.LimitData},
		},
		{
			Limits: []string{profile.LimitStreamsUni, profile.LimitStreamData, profile.LimitData},
		},
		{
			Limits: []string{profile.LimitStreamData, profile.LimitData},
		},
	})
	// H3LoweredStreams lowers initial_max_streams_bidi, then opens more
	// streams than it allows.
	H3LoweredStreams = h3Lowered("h3-lowered-streams", "initial_max_streams_bidi, then more fetches at once than it allows: whether a browser that keeps the connection keeps to the lowered limit", []LoweredCase{
		{
			Limits: []string{profile.LimitStreamsBidi},
			Probe:  ProbeBurst,
		},
	})
	// H3LoweredData lowers initial_max_data, then uploads more than it
	// allows.
	H3LoweredData = h3Lowered("h3-lowered-data", "initial_max_data, then an upload longer than it allows, its body left unread: whether a browser that keeps the connection keeps to the lowered limit", []LoweredCase{
		{
			Limits: []string{profile.LimitData},
			Probe:  ProbeUpload,
		},
	})
	// H3LoweredStreamData lowers the initial_max_stream_data limits, then
	// uploads more than they allow.
	H3LoweredStreamData = h3Lowered("h3-lowered-stream-data", "the initial_max_stream_data limits, then an upload longer than they allow, its body left unread: whether a browser that keeps the connection keeps to the lowered limit", []LoweredCase{
		{
			Limits: []string{profile.LimitStreamData},
			Probe:  ProbeUpload,
		},
	})
)

// h3Lowered is an h3-lowered scenario whose resumed connections lower
// cases in order; what says what they lower.
func h3Lowered(name, what string, cases []LoweredCase) *Scenario {
	return &Scenario{
		Name: name,
		Doc:  "a QUIC server that accepts 0-RTT on a resumed connection but lowers limits below what the ticket's connection announced (RFC 9000, 7.4.1 forbids it): " + what,
		multi: h3Page{
			fixedHosts: fixedHosts{
				names: []string{
					h3Host,
				},
				runFor: time.Duration(10000+len(cases)*(h3LoweredGap+1500)) * time.Millisecond,
			},
			steps: func() []H3Step {
				return loweredSteps(cases)
			},
		},
		h3: &h3Server{
			idleTimeout: h3EarlyIdle,
			lowered:     cases,
		},
	}
}

// Probes of a LoweredCase.
const (
	// ProbeUpload is a POST whose body the server leaves unread for
	// h3LoweredHold, longer than the lowered windows and shorter than the
	// remembered ones.
	ProbeUpload = "upload"
	// ProbeBurst is H3LoweredBurst fetches at once, more than the lowered
	// stream count, each answered a second late.
	ProbeBurst = "burst"
)

// LoweredCase is what one resumed connection of an h3-lowered page
// lowers (profile.LimitStreamsBidi, ...; LimitStreamData the three stream
// windows together, as quic-go announces one value for them), and the
// probe its page makes 500 ms after the resumed request (ProbeUpload,
// ProbeBurst, or none). A probe a browser fails (it sends past the
// lowered limit) makes quic-go close the connection, after which Firefox
// sends every request over TCP: each probe has a page of its own.
type LoweredCase struct {
	Limits []string
	Probe  string
}

// LoweredLimits are the limits c's server announced below h3LimitsFull,
// in profile.QUICLoweredLimits' order of names; none on a connection an
// h3-lowered server did not lower. Values are h3LimitsLow's, and
// LoweredValues gives them.
func LoweredLimits(c *quictrace.Conn) []string {
	var out []string

	for _, name := range []string{profile.LimitStreamsBidi, profile.LimitStreamsUni, profile.LimitStreamData, profile.LimitData} {
		low, _ := LoweredValues(name)
		if slices.ContainsFunc(c.ServerTransportParameters, func(tp quictrace.TransportParameter) bool {
			return tp.Value != nil && *tp.Value == low && limitOf(tp.ID) == name
		}) {
			out = append(out, name)
		}
	}

	return out
}

// LoweredValues are limit's lowered value on an h3-lowered page and the
// value the ticket's connection announced.
func LoweredValues(limit string) (lowered, full uint64) {
	switch limit {
	case profile.LimitStreamsBidi:
		return uint64(h3LimitsLow.bidi), uint64(h3LimitsFull.bidi)
	case profile.LimitStreamsUni:
		return uint64(h3LimitsLow.uni), uint64(h3LimitsFull.uni)
	case profile.LimitStreamData:
		return h3LimitsLow.streamData, h3LimitsFull.streamData
	case profile.LimitData:
		return h3LimitsLow.data, h3LimitsFull.data
	}

	return 0, 0
}

// limitOf is the limit the transport parameter id counts in.
func limitOf(id uint64) string {
	switch id {
	case 0x04:
		return profile.LimitData
	case 0x05, 0x06, 0x07:
		return profile.LimitStreamData
	case 0x08:
		return profile.LimitStreamsBidi
	case 0x09:
		return profile.LimitStreamsUni
	}

	return ""
}

// LoweredCases are sc's cases in the order its resumed connections lower
// them; none for a scenario other than the h3-lowered ones.
func LoweredCases(sc *Scenario) []LoweredCase {
	if sc.h3 == nil {
		return nil
	}

	return sc.h3.lowered
}

// H3LoweredUpload is the size of an upload probe's body: above the
// lowered initial_max_data and stream windows, below the full ones.
const H3LoweredUpload = 400 << 10

// h3LoweredHold is how long the server leaves an upload probe's body
// unread, so a browser that keeps to the lowered window stops at it.
const h3LoweredHold = 2 * time.Second

// H3LoweredBurst is how many fetches a burst probe makes at once: more
// than the lowered initial_max_streams_bidi.
const H3LoweredBurst = 12

// h3LoweredGap separates the resumed connections' requests: their last
// connection has idled out (h3EarlyIdle) after an upload probe's hold.
const h3LoweredGap = 6000

// H3LoweredSteps lists sc's requests (an h3-lowered page) on a fixed
// schedule (NoWait): a warm-up and a GOAWAY that moves the page to
// HTTP/3, a fresh QUIC connection that leaves a ticket, then, for each of
// its cases once the last connection idled out, a fetch that resumes with
// 0-RTT (resumeN.so), the case's probe 500 ms later, and a fetch 1 s
// after that (nextN.so; 1.5 s after the resumed one without a probe):
// where the browser sends requests once the server lowered its limits.
func H3LoweredSteps(sc *Scenario) []H3Step {
	return loweredSteps(LoweredCases(sc))
}

func loweredSteps(cases []LoweredCase) []H3Step {
	goAway := h3Fetch(h3Host, "goaway.so", 1000)

	goAway.GoAwayTCP = true

	steps := []H3Step{
		h3Fetch(h3Host, "warm.so", 0),
		goAway,
		h3Fetch(h3Host, "fetch1.so", 1500),
	}

	for i, c := range cases {
		n := strconv.Itoa(i + 1)

		steps = append(steps, h3Fetch(h3Host, "resume"+n+".so", h3LoweredGap))

		next := 1000

		switch c.Probe {
		case ProbeUpload:
			s := h3Fetch(h3Host, "upload"+n+".so", 500)

			s.Method, s.Body, s.HoldBody = "POST", strings.Repeat("u", H3LoweredUpload), h3LoweredHold
			steps = append(steps, s)

		case ProbeBurst:
			for j := range H3LoweredBurst {
				s := h3Fetch(h3Host, "burst"+n+"-"+strconv.Itoa(j+1)+".so", 0)

				s.Delay = time.Second
				if j == 0 {
					s.PauseMillis = 500
				}

				steps = append(steps, s)
			}

		default:
			next = 1500
		}

		steps = append(steps, h3Fetch(h3Host, "next"+n+".so", next))
	}

	return steps
}

// quicLimits are the flow control and stream limits a QUIC server
// announces (RFC 9000, section 18.2): data is initial_max_data,
// streamData each initial_max_stream_data, bidi and uni the
// initial_max_streams.
type quicLimits struct {
	data       uint64
	streamData uint64
	bidi       int64
	uni        int64
}

// h3LimitsFull are the limits the h3-lowered server announces on a
// connection that does not resume with 0-RTT: quic-go's defaults.
var h3LimitsFull = quicLimits{
	data:       768 << 10,
	streamData: 512 << 10,
	bidi:       100,
	uni:        100,
}

// h3LimitsLow are the lowered values: a quarter of the windows and a
// tenth of the stream counts, which leaves HTTP/3 its 3 unidirectional
// streams and a 0-RTT request room.
var h3LimitsLow = quicLimits{
	data:       h3LimitsFull.data / 4,
	streamData: h3LimitsFull.streamData / 4,
	bidi:       h3LimitsFull.bidi / 10,
	uni:        h3LimitsFull.uni / 10,
}

// lowered is h3LimitsFull with c's limits at h3LimitsLow.
func (c LoweredCase) lowered() quicLimits {
	l := h3LimitsFull

	for _, name := range c.Limits {
		switch name {
		case profile.LimitData:
			l.data = h3LimitsLow.data
		case profile.LimitStreamData:
			l.streamData = h3LimitsLow.streamData
		case profile.LimitStreamsBidi:
			l.bidi = h3LimitsLow.bidi
		case profile.LimitStreamsUni:
			l.uni = h3LimitsLow.uni
		}
	}

	return l
}

// config is c with l's limits.
func (l quicLimits) config(c *quic.Config) *quic.Config {
	c = c.Clone()
	c.InitialConnectionReceiveWindow = l.data
	c.InitialStreamReceiveWindow = l.streamData
	c.MaxIncomingStreams = l.bidi
	c.MaxIncomingUniStreams = l.uni

	return c
}

// of is l's value of the transport parameter id, and whether l has it.
func (l quicLimits) of(id uint64) (uint64, bool) {
	switch id {
	case 0x04:
		return l.data, true
	case 0x05, 0x06, 0x07:
		return l.streamData, true
	case 0x08:
		return uint64(l.bidi), true
	case 0x09:
		return uint64(l.uni), true
	}

	return 0, false
}

// h3ZeroRTTWait bounds how long the h3-lowered server waits, at a new
// connection's first Initial, for a 0-RTT packet from its address: the
// browsers send theirs within a millisecond of the Initials.
const h3ZeroRTTWait = 5 * time.Millisecond

// lowerLimits makes qcfg give each connection that sends 0-RTT the next
// of lowered's limits, and every other one h3LimitsFull. quic-go picks a
// connection's configuration at its first Initial, before its ClientHello
// is whole, so the server waits up to h3ZeroRTTWait for the address's
// 0-RTT: a full handshake's answer comes that much later.
func lowerLimits(qcfg *quic.Config, q *quicLog, lowered []LoweredCase) {
	full := h3LimitsFull.config(qcfg)
	cases := make([]*quic.Config, len(lowered))

	for i, c := range lowered {
		cases[i] = c.lowered().config(qcfg)
	}

	var resumed atomic.Int64

	qcfg.GetConfigForClient = func(info *quic.ClientInfo) (*quic.Config, error) {
		addr := info.RemoteAddr.String()

		for deadline := time.Now().Add(h3ZeroRTTWait); !q.sentZeroRTT(addr); {
			if time.Now().After(deadline) {
				return full, nil
			}

			time.Sleep(100 * time.Microsecond)
		}

		n := int(resumed.Add(1))
		if n > len(cases) {
			return full, nil
		}

		return cases[n-1], nil
	}
}

// sentZeroRTT reports whether addr has sent a datagram with a QUIC v1
// 0-RTT packet in it in the last second: on this connection, not on an
// earlier one from the same port.
func (q *quicLog) sentZeroRTT(addr string) bool {
	q.mu.Lock()
	defer q.mu.Unlock()

	since := time.Now().Add(-time.Second)

	for _, d := range q.datagrams[addr] {
		if d.At.After(since) && hasZeroRTT(d.Data) {
			return true
		}
	}

	return false
}

// hasZeroRTT reports whether a datagram's coalesced long-header packets
// include a QUIC v1 0-RTT packet (RFC 9000, section 17.2).
func hasZeroRTT(b []byte) bool {
	for len(b) > 7 && b[0]&0x80 != 0 {
		typ := b[0] >> 4 & 3
		if typ == 1 {
			return true
		}

		if typ == 3 {
			return false
		}

		p := 5
		for range 2 {
			if p >= len(b) {
				return false
			}

			p += 1 + int(b[p])
		}

		if p >= len(b) {
			return false
		}

		if typ == 0 {
			token, n, err := quicvarint.Parse(b[p:])
			if err != nil || uint64(len(b)-p-n) < token {
				return false
			}

			p += n + int(token)
		}

		if p >= len(b) {
			return false
		}

		length, n, err := quicvarint.Parse(b[p:])
		if err != nil || uint64(len(b)-p-n) < length {
			return false
		}

		b = b[p+n+int(length):]
	}

	return false
}

// quicGoExtra prefixes quic-go's data in a TLS session state's Extra.
const quicGoExtra = "quic-go1"

// lowerTicket lowers the limits quic-go saved in a ticket's session state
// (its Extra) to h3LimitsLow, so its check that the server's limits are
// at least those saved (ValidFor0RTT) lets 0-RTT through whatever the
// connection lowers: a varint revision, a varint version, then transport
// parameters as on the wire, each limit a varint.
func lowerTicket(extra [][]byte) error {
	for i, e := range extra {
		b, ok := bytes.CutPrefix(e, []byte(quicGoExtra))
		if !ok {
			continue
		}

		out := []byte(quicGoExtra)

		for range 2 {
			v, n, err := quicvarint.Parse(b)
			if err != nil {
				return err
			}

			out, b = quicvarint.Append(out, v), b[n:]
		}

		for len(b) > 0 {
			id, n, err := quicvarint.Parse(b)
			if err != nil {
				return err
			}

			b = b[n:]

			size, n, err := quicvarint.Parse(b)
			if err != nil {
				return err
			}

			b = b[n:]
			if uint64(len(b)) < size {
				return errors.New("session ticket: transport parameter past the end")
			}

			value := b[:size]

			b = b[size:]

			if low, ok := h3LimitsLow.of(id); ok {
				v, _, err := quicvarint.Parse(value)
				if err != nil {
					return err
				}

				value = quicvarint.Append(nil, min(v, low))
			}

			out = quicvarint.Append(out, id)
			out = quicvarint.Append(out, uint64(len(value)))
			out = append(out, value...)
		}

		extra[i] = out

		return nil
	}

	return errors.New("session ticket: no quic-go data")
}
