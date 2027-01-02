package main

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/roachadam/mimicry/internal/harness/internal/quictrace"
	"github.com/roachadam/mimicry/internal/harness/internal/server"
	"github.com/roachadam/mimicry/profile"
)

// loweredScenarios are the h3-lowered scenarios, which come together.
var loweredScenarios = []*server.Scenario{
	server.H3Lowered,
	server.H3LoweredStreams,
	server.H3LoweredData,
	server.H3LoweredStreamData,
}

// loweredNames are quic.loweredLimits' limits in profile order.
var loweredNames = []string{
	profile.LimitStreamsBidi,
	profile.LimitStreamsUni,
	profile.LimitStreamData,
	profile.LimitData,
}

// reconnectMillis is how soon after its close a client's next QUIC
// connection starts for it to count as the close's reconnect.
const reconnectMillis = 100

// loweredClockMillis is how far before a close, on the page's clock, a
// connection or request may seem to start and still have come after it:
// a connection's start and a request's arrival are whole milliseconds.
const loweredClockMillis = 2

// loweredConn is one resumed connection an h3-lowered server lowered, as
// the client ended it.
type loweredConn struct {
	at     string
	limits []string
	// close is how the client closed it, empty for never; frame its
	// CONNECTION_CLOSE.
	close string
	frame *quictrace.Frame
	// reconnect: its next QUIC connection started within reconnectMillis
	// of the close, with a full handshake.
	reconnect bool
}

// deriveLowered derives quic.loweredLimits from the h3-lowered captures
// (server.H3LoweredCaptures); nil without them (not measured), and a
// profile with some of the four scenarios but not all is refused. On
// every connection the server lowered, in the order of its scenario's
// cases, the client's first CONNECTION_CLOSE (one replying to the
// server's close left out) gives:
//   - the close: "flight" before the client's Finished, in an Initial, a
//     Handshake and a 1-RTT packet of one datagram; "finished" after it,
//     in a Handshake packet alone; anything else is refused, as is a
//     frame other than a transport close (0x1c), or connections that
//     close and keep;
//   - each limit's reason from the connections that lower it alone, the
//     lowered and remembered values (whole numbers) made "{new}" and
//     "{current}";
//   - the reasons' order from those that lower several: the limit whose
//     reason the close carries precedes the others. Limits with the same
//     reason keep profile order; an order the captures leave open is
//     refused;
//   - reconnect: the next QUIC connection started within reconnectMillis
//     with a full handshake, or only later; a mix is refused.
//
// The request each closed connection carried in 0-RTT must then reach the
// server over TCP. A client that never closes must keep the connection as
// the type says, with the probe pages: the burst opens more streams than
// the lowered initial_max_streams_bidi, the upload sends past the lowered
// initial_max_data, and the stream-data upload stops at the lowered
// stream window. A sample pinned "loweredLimits" in sampleGaps is left
// out when it fails.
func deriveLowered(dir string, set *captureSet) (*profile.QUICLoweredLimits, error) {
	files, err := server.H3LoweredCaptures(dir, set.p)
	if err != nil || len(files) == 0 {
		return nil, err
	}

	s, err := loadEdgeFiles(files, set)
	if err != nil {
		return nil, err
	}

	e := &collector{}
	for _, sc := range loweredScenarios {
		if len(s.scenario(sc.Name)) == 0 {
			edgeErr(e, set.name, "no %s capture: the h3-lowered scenarios come together", sc.Name)
		}
	}

	if err := e.err(); err != nil {
		return nil, err
	}

	var (
		conns []loweredConn
		kept  []*edgePage
	)

	for _, sc := range loweredScenarios {
		for _, p := range s.scenario(sc.Name) {
			var pe collector

			got := pageLowered(p, server.LoweredCases(sc), &pe)
			if len(pe.errs) > 0 && s.gap(p.at, "loweredLimits") {
				continue
			}

			e.errs = append(e.errs, pe.errs...)
			conns = append(conns, got...)
			kept = append(kept, p)
		}
	}

	if err := e.err(); err != nil {
		return nil, err
	}

	out := &profile.QUICLoweredLimits{}

	for i, c := range conns {
		if c.close != conns[0].close {
			edgeErr(e, c.at, "close %q, %s's %q", c.close, conns[0].at, conns[0].close)

			return nil, e.err()
		}

		if i == 0 {
			out.Close = c.close
		}
	}

	if out.Close == "" {
		for _, p := range kept {
			keptLimits(p, e)
		}

		return out, e.err()
	}

	first := conns[0]

	out.ErrorCode, out.FrameType, out.Reconnect = *first.frame.ErrorCode, first.frame.FrameType, first.reconnect

	for _, c := range conns[1:] {
		if *c.frame.ErrorCode != out.ErrorCode || c.frame.FrameType != out.FrameType {
			edgeErr(e, c.at, "closed with error %#x, frame type %#x; %s with %#x, %#x", *c.frame.ErrorCode, c.frame.FrameType, first.at, out.ErrorCode, out.FrameType)
		}

		if c.reconnect != out.Reconnect {
			edgeErr(e, c.at, "reconnect %t, %s %t", c.reconnect, first.at, out.Reconnect)
		}
	}

	out.Reasons = loweredReasons(conns, e)

	return out, e.err()
}

// pageLowered are the connections p's server lowered, in the order of
// cases, each checked to be case's.
func pageLowered(p *edgePage, cases []server.LoweredCase, e *collector) []loweredConn {
	var out []loweredConn

	for _, a := range p.attempts {
		limits := server.LoweredLimits(a.c)
		if len(limits) == 0 {
			continue
		}

		n := len(out)
		at := fmt.Sprintf("%s, QUIC connection %d", p.at, a.index+1)

		if n >= len(cases) {
			edgeErr(e, at, "lowered %v: more lowered connections than the %d cases", limits, len(cases))

			return nil
		}

		if want := inLimitOrder(cases[n].Limits); !slices.Equal(limits, want) {
			edgeErr(e, at, "lowered %v, case %d lowers %v", limits, n+1, want)

			return nil
		}

		if !a.resumed {
			edgeErr(e, at, "lowered without resuming")

			return nil
		}

		c, ok := loweredConnOf(p, a, n, at, e)
		if !ok {
			return nil
		}

		c.limits = limits
		out = append(out, c)
	}

	if len(out) != len(cases) {
		edgeErr(e, p.at, "%d lowered connections, %d cases", len(out), len(cases))

		return nil
	}

	return out
}

// inLimitOrder is limits in profile order.
func inLimitOrder(limits []string) []string {
	var out []string
	for _, l := range loweredNames {
		if slices.Contains(limits, l) {
			out = append(out, l)
		}
	}

	return out
}

// loweredConnOf is how the client ended a, case n of p: its close, and
// what came after.
func loweredConnOf(p *edgePage, a *attempt, n int, at string, e *collector) (loweredConn, bool) {
	out := loweredConn{
		at: at,
	}

	if a.c.Close != nil && a.c.Close.By == "server" {
		// The client's close, if any, replies to the server's.
		return out, true
	}

	di, pi := -1, -1

	for i := range a.c.Datagrams {
		if j := slices.IndexFunc(a.c.Datagrams[i].Packets, func(pk quictrace.Packet) bool {
			return hasFrame(&pk, quictrace.FrameConnectionClose)
		}); j >= 0 {
			di, pi = i, j

			break
		}
	}

	if di < 0 {
		return out, true
	}

	d := &a.c.Datagrams[di]

	finished := false
	for i := range di + 1 {
		for j, pk := range a.c.Datagrams[i].Packets {
			if i == di && j >= pi {
				break
			}

			if pk.Type == quictrace.PacketHandshake && hasFrame(&pk, quictrace.FrameCrypto) {
				finished = true
			}
		}
	}

	var types []string

	for i := range d.Packets {
		pk := &d.Packets[i]

		types = append(types, pk.Type)

		for j := range pk.Frames {
			f := &pk.Frames[j]
			if f.Type != quictrace.FrameConnectionClose {
				continue
			}

			switch {
			case f.ErrorCode == nil:
				edgeErr(e, at, "its CONNECTION_CLOSE has no error code")

				return out, false

			case f.Code != 0x1c:
				edgeErr(e, at, "closed with frame %#x, not a transport CONNECTION_CLOSE (0x1c)", f.Code)

				return out, false

			case out.frame == nil:
				out.frame = f

			case *f.ErrorCode != *out.frame.ErrorCode || f.FrameType != out.frame.FrameType || f.Reason != out.frame.Reason:
				edgeErr(e, at, "its close datagram's CONNECTION_CLOSE frames differ")

				return out, false
			}
		}
	}

	closes := func(want ...string) bool {
		return slices.Equal(types, want) && !slices.ContainsFunc(d.Packets, func(pk quictrace.Packet) bool {
			return !hasFrame(&pk, quictrace.FrameConnectionClose)
		})
	}

	switch {
	case !finished && closes(quictrace.PacketInitial, quictrace.PacketHandshake, quictrace.Packet1RTT):
		out.close = profile.LoweredCloseFlight
	case finished && closes(quictrace.PacketHandshake):
		out.close = profile.LoweredCloseFinished
	default:
		edgeErr(e, at, "closed in a datagram of %v, Finished sent before: %t; neither a close in Initial, Handshake and 1-RTT before the Finished nor in a Handshake packet alone after it", types, finished)

		return out, false
	}

	closedAt := a.millis(d.Micros)

	var next *attempt
	for _, b := range p.attempts {
		if b != a && float64(b.start) >= closedAt-loweredClockMillis && (next == nil || b.start < next.start) {
			next = b
		}
	}

	out.reconnect = next != nil && float64(next.start)-closedAt < reconnectMillis
	if out.reconnect && next.resumed {
		edgeErr(e, at, "the QUIC connection %d started %.0f ms after the close resumes", next.index+1, float64(next.start)-closedAt)

		return out, false
	}

	resume := "resume" + strconv.Itoa(n+1) + ".so"
	if !slices.ContainsFunc(p.reqs, func(r edgeReq) bool {
		return r.name() == resume && r.quic < 0 && float64(r.arrival) >= closedAt-loweredClockMillis
	}) {
		edgeErr(e, at, "%s did not reach the server over TCP after the close", resume)

		return out, false
	}

	return out, true
}

// numberRE matches a reason's whole numbers.
var numberRE = regexp.MustCompile(`\d+`)

// loweredTemplate is reason with limit's lowered value made "{new}" and
// its remembered one "{current}".
func loweredTemplate(reason, limit string) string {
	low, full := server.LoweredValues(limit)

	return numberRE.ReplaceAllStringFunc(reason, func(v string) string {
		switch v {
		case strconv.FormatUint(low, 10):
			return "{new}"
		case strconv.FormatUint(full, 10):
			return "{current}"
		}

		return v
	})
}

// loweredReason is template filled in with limit's values.
func loweredReason(template, limit string) string {
	low, full := server.LoweredValues(limit)

	return strings.NewReplacer("{new}", strconv.FormatUint(low, 10), "{current}", strconv.FormatUint(full, 10)).Replace(template)
}

// loweredReasons are the limits' reasons in the order conns show: each
// limit's template from the connections lowering it alone (all the
// same), and, from those lowering several, the limit whose reason the
// close carries ahead of the others. Limits sharing a template keep
// profile order among themselves; an order left open is refused.
func loweredReasons(conns []loweredConn, e *collector) []profile.QUICLoweredReason {
	templates := map[string]string{}
	from := map[string]string{}

	for _, c := range conns {
		if len(c.limits) != 1 {
			continue
		}

		l := c.limits[0]
		t := loweredTemplate(c.frame.Reason, l)

		if was, ok := templates[l]; ok && t != was {
			edgeErr(e, c.at, "%s lowered alone: reason %q, %s's %q", l, t, from[l], was)

			continue
		}

		templates[l], from[l] = t, c.at
	}

	for _, l := range loweredNames {
		if _, ok := templates[l]; !ok {
			edgeErr(e, "h3-lowered", "no connection lowered %s alone", l)
		}
	}

	if len(e.errs) > 0 {
		return nil
	}

	// Limits with one template are one class; before[a][b]: class a
	// precedes class b.
	var classes []string
	for _, l := range loweredNames {
		if !slices.Contains(classes, templates[l]) {
			classes = append(classes, templates[l])
		}
	}

	before := map[string]map[string]bool{}

	for _, c := range conns {
		if len(c.limits) == 1 {
			continue
		}

		var won []string
		for _, l := range c.limits {
			if loweredReason(templates[l], l) == c.frame.Reason && !slices.Contains(won, templates[l]) {
				won = append(won, templates[l])
			}
		}

		if len(won) != 1 {
			edgeErr(e, c.at, "lowered %v, reason %q: the reason of %d of their templates", c.limits, c.frame.Reason, len(won))

			continue
		}

		for _, l := range c.limits {
			if t := templates[l]; t != won[0] {
				if before[won[0]] == nil {
					before[won[0]] = map[string]bool{}
				}

				before[won[0]][t] = true
			}
		}
	}

	if len(e.errs) > 0 {
		return nil
	}

	var out []profile.QUICLoweredReason

	for left := classes; len(left) > 0; {
		var free []string
		for _, t := range left {
			if !slices.ContainsFunc(left, func(u string) bool {
				return before[u][t]
			}) {
				free = append(free, t)
			}
		}

		if len(free) != 1 {
			edgeErr(e, "h3-lowered", "the captures do not fix the order of the reasons %q", free)

			return nil
		}

		for _, l := range loweredNames {
			if templates[l] == free[0] {
				out = append(out, profile.QUICLoweredReason{
					Limit:  l,
					Reason: free[0],
				})
			}
		}

		left = slices.DeleteFunc(slices.Clone(left), func(t string) bool {
			return t == free[0]
		})
	}

	return out
}

// keptLimits checks that p's probe, on a connection the client kept,
// went by the limits as quic.loweredLimits without a close says: the
// larger initial_max_streams_bidi and initial_max_data, the lowered
// stream window.
func keptLimits(p *edgePage, e *collector) {
	for _, a := range p.attempts {
		limits := server.LoweredLimits(a.c)
		if len(limits) != 1 {
			continue
		}

		at := fmt.Sprintf("%s, QUIC connection %d", p.at, a.index+1)
		low, _ := server.LoweredValues(limits[0])

		ends := map[uint64]uint64{}
		for _, d := range a.c.Datagrams {
			for _, pk := range d.Packets {
				for _, f := range pk.Frames {
					if f.Type == quictrace.FrameStream && f.Stream != nil {
						ends[*f.Stream] = max(ends[*f.Stream], f.Offset+f.Length)
					}
				}
			}
		}

		var bidi, data, window uint64
		for id, end := range ends {
			data += end

			if id%4 == 0 {
				bidi++

				window = max(window, end)
			}
		}

		switch {
		case p.scenario == server.H3LoweredStreams.Name && bidi <= low:
			edgeErr(e, at, "kept the connection and opened %d bidirectional streams, no more than the lowered initial_max_streams_bidi %d: no quic.loweredLimits says so", bidi, low)
		case p.scenario == server.H3LoweredData.Name && data <= low:
			edgeErr(e, at, "kept the connection and sent %d bytes, no more than the lowered initial_max_data %d: no quic.loweredLimits says so", data, low)
		case p.scenario == server.H3LoweredStreamData.Name && window != low:
			edgeErr(e, at, "kept the connection and sent %d bytes on a stream, not the lowered initial_max_stream_data %d: no quic.loweredLimits says so", window, low)
		}
	}
}
