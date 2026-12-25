package main

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/roachadam/mimicry/internal/harness/internal/capture"
	"github.com/roachadam/mimicry/internal/harness/internal/quictrace"
	"github.com/roachadam/mimicry/profile"
)

// flight derives how the client answers the server's first flight: Initial
// ACKs, ACKs before Finished on full handshakes, and packet coalescing.
func flight(s *captureSet, e *collector) (ackInitial, ackBefore, coalesce bool) {
	var (
		acks, befores         []bool
		ackConns, beforeConns []*conn
	)

	for _, c := range s.done() {
		acked := false
		ackAt, finishedAt := -1, -1

		for _, pk := range c.packets() {
			long := pk.p.Type == quictrace.PacketInitial || pk.p.Type == quictrace.PacketHandshake
			if long && hasFrame(pk.p, quictrace.FrameAck) {
				acked = acked || pk.p.Type == quictrace.PacketInitial
				if ackAt == -1 {
					ackAt = pk.datagram
				}
			}

			if pk.p.Type == quictrace.PacketHandshake && hasFrame(pk.p, quictrace.FrameCrypto) && finishedAt == -1 {
				finishedAt = pk.datagram
			}
		}

		acks = append(acks, acked)
		ackConns = append(ackConns, c)

		before := ackAt != -1 && ackAt < finishedAt

		if c.resumed {
			if before && !s.gap(c, "resumedAckBeforeFinished") {
				e.addPin(c, "resumedAckBeforeFinished", "a resumed handshake acknowledges before its Finished")
			}

			continue
		}

		befores = append(befores, before)
		beforeConns = append(beforeConns, c)
	}

	ackInitial = majority(s, acks, ackConns, "ackInitial", e)
	ackBefore = majority(s, befores, beforeConns, "ackBeforeFinished", e)

	for _, c := range s.conns {
		for _, d := range c.c.Datagrams {
			coalesce = coalesce || len(d.Packets) > 1
		}
	}

	return ackInitial, ackBefore, coalesce
}

// majority is the value most connections show; every other must be
// pinned in sampleGaps.
func majority(s *captureSet, vs []bool, conns []*conn, feature string, e *collector) bool {
	yes := 0
	for _, v := range vs {
		if v {
			yes++
		}
	}

	out := yes*2 > len(vs)
	for i, v := range vs {
		if v != out && !s.gap(conns[i], feature) {
			e.addPin(conns[i], feature, "%s is %v, %d of %d connections' %v", feature, v, max(yes, len(vs)-yes), len(vs), out)
		}
	}

	return out
}

// ackDelay: constant if every completed connection's 1-RTT ACKs carry one
// ACK Delay value, the range those values span; otherwise the actual
// delay.
func ackDelay(s *captureSet) (string, *profile.Range) {
	var constants []int
	for _, c := range s.done() {
		var delays []int
		for _, pk := range c.packets() {
			if pk.p.Type != quictrace.Packet1RTT {
				continue
			}

			for _, f := range pk.p.Frames {
				if f.Type == quictrace.FrameAck && !slices.Contains(delays, int(f.Delay)) {
					delays = append(delays, int(f.Delay))
				}
			}
		}

		if len(delays) != 1 {
			return profile.AckDelayActual, nil
		}

		constants = append(constants, delays[0])
	}

	if len(constants) == 0 {
		return profile.AckDelayActual, nil
	}

	return profile.AckDelayConstant, span(constants)
}

// spinBit: zero if no 1-RTT packet sets it, spin if every connection's
// are 0 until some point and 1 after, random otherwise (some connection
// varying both ways).
func spinBit(s *captureSet) string {
	zero, spin := true, true
	for _, c := range s.done() {
		var bits []bool
		for _, pk := range c.packets() {
			if pk.p.Type == quictrace.Packet1RTT {
				bits = append(bits, pk.p.FirstByte&0x20 != 0)
			}
		}

		if slices.Contains(bits, true) {
			zero = false
		}

		i := slices.Index(bits, true)
		if i < 1 || slices.Contains(bits[i:], false) {
			spin = false
		}
	}

	switch {
	case zero:
		return profile.SpinBitZero
	case spin:
		return profile.SpinBitSpin
	}

	return profile.SpinBitRandom
}

// tokens: a connection carries a token when an earlier one in its sample
// went to the same host and received one; the first never does. A
// browser none of whose connections carries one does not use them. After
// the first of Firefox's side connections to a host (capture.SideConnection), which
// takes the session ticket and the token, later connections to it in the
// sample start fresh, without either: not measured.
func tokens(s *captureSet, e *collector) bool {
	used := false
	for _, c := range s.conns {
		if token(c) > 0 {
			used = true
		}
	}

	if !used {
		return false
	}

	for _, c := range s.conns {
		earlier := earlierToken(s, c)
		switch got := token(c) > 0; {
		case got && !earlier:
			e.add(c, "a token, but no earlier connection to %s received one", c.c.Host)
		case !got && earlier && !afterSide(s, c) && !s.gap(c, "tokens"):
			e.addPin(c, "tokens", "no token, though an earlier connection to %s received one", c.c.Host)
		}
	}

	return true
}

// tokens is q.Tokens where no connection of h3-discovery and h3-page could
// have carried one, as WebKit's never goes to a host again there: from
// h3-broken's, all of whose later connections to a host must agree. measured
// is what those two pages gave.
func (s *edgeSet) tokens(measured bool, e *collector) bool {
	if slices.ContainsFunc(s.set.conns, func(c *conn) bool {
		return earlierToken(s.set, c) && !afterSide(s.set, c)
	}) {
		return measured
	}

	with, without := 0, ""

	for _, p := range s.scenario(scenarioBroken) {
		done := map[string]bool{}

		for _, a := range p.attempts {
			switch {
			case !done[a.c.Host]:
			case sentToken(a.c):
				with++
			default:
				without = fmt.Sprintf("%s, QUIC connection %d", p.at, a.index+1)
			}

			if i, _ := a.c.FinishedDatagram(); i >= 0 {
				done[a.c.Host] = true
			}
		}
	}

	if with > 0 && without != "" {
		edgeErr(e, without, "no token, though %d other connections to a host visited before carry one", with)
	}

	return with > 0
}

// tokensResumed reports whether the browser keeps a token with the session
// it resumes: none of the connections that resume nothing, to a host visited
// before, carries one, on the edge pages as on h3-discovery and h3-page.
// They must agree, and there must be some. Firefox's side connections
// (capture.SideConnection) do not count.
func (s *edgeSet) tokensResumed(e *collector) bool {
	with, without := "", ""
	add := func(at string, c *quictrace.Conn) {
		if sentToken(c) {
			with = at
		} else {
			without = at
		}
	}

	for _, c := range s.set.conns {
		if !c.resumed && !c.side && earlierToken(s.set, c) {
			add(c.at, c.c)
		}
	}

	for _, p := range s.pages {
		done := map[string]bool{}

		for _, a := range p.attempts {
			if !a.resumed && done[a.c.Host] && !capture.SideConnection(s.set.p, p.page, a.c) {
				add(fmt.Sprintf("%s, QUIC connection %d", p.at, a.index+1), a.c)
			}

			if i, _ := a.c.FinishedDatagram(); i >= 0 {
				done[a.c.Host] = true
			}
		}
	}

	switch {
	case with == "" && without == "":
		edgeErr(e, s.set.name, "no connection to a host visited before resumed nothing: whether it would carry a token is not shown")
	case with != "" && without != "":
		edgeErr(e, without, "no token on a connection that resumes nothing, though %s's carries one", with)
	}

	return with == ""
}

// sentToken reports whether one of c's Initials carries a token.
func sentToken(c *quictrace.Conn) bool {
	return slices.ContainsFunc(c.Datagrams, func(d quictrace.Datagram) bool {
		return slices.ContainsFunc(d.Packets, func(p quictrace.Packet) bool {
			return p.TokenLength != nil && *p.TokenLength > 0
		})
	})
}

func token(c *conn) int {
	for _, pk := range c.packets() {
		if pk.p.Type == quictrace.PacketInitial && pk.p.TokenLength != nil {
			return *pk.p.TokenLength
		}
	}

	return 0
}

// afterSide reports whether one of Firefox's side connections went to c's
// host earlier in its sample.
func afterSide(s *captureSet, c *conn) bool {
	return slices.ContainsFunc(s.conns, func(o *conn) bool {
		return o.side && o.page == c.page && o.c.Host == c.c.Host && o.c.Millis < c.c.Millis
	})
}

// earlierToken reports whether a completed connection of c's sample to
// its host started before it: the capture server (quic-go) sends every
// completed handshake a NEW_TOKEN.
func earlierToken(s *captureSet, c *conn) bool {
	for _, o := range s.conns {
		if o.page == c.page && o.done && o.c.Host == c.c.Host && o.c.Millis < c.c.Millis {
			return true
		}
	}

	return false
}

// closeReply: every completed connection the server closed got the
// client's transport CONNECTION_CLOSE NO_ERROR for frame type 0x1d in
// reply, or none did.
func closeReply(s *captureSet, e *collector) bool {
	replies, closed := 0, 0
	for _, c := range s.done() {
		if c.c.Close == nil || c.c.Close.By != "server" {
			continue
		}

		closed++

		for _, pk := range c.packets() {
			for _, f := range pk.p.Frames {
				if f.Type != quictrace.FrameConnectionClose {
					continue
				}

				if f.Code != 0x1c || f.ErrorCode == nil || *f.ErrorCode != 0 || f.FrameType != 0x1d {
					e.add(c, "replies to the server's close with CONNECTION_CLOSE %#x, error %v, frame type %#x", f.Code, f.ErrorCode, f.FrameType)
				}

				replies++
			}
		}
	}

	if replies != 0 && replies != closed {
		e.add(s.conns[0], "%d of %d connections the server closed got a reply", replies, closed)
	}

	return closed > 0 && replies == closed
}

// ackOnly finds the run length of ACK-only 1-RTT packets after which the
// browser makes the next ack-eliciting; none without such packets. Where
// one counter numbers every packet (shared), it counts in that order, not
// the one they arrived in, and a handshake message ends a run as any
// ack-eliciting packet does: a 1-RTT ACK can leave before the client's
// Finished. Numbers of separate spaces do not order one another.
func ackOnly(s *captureSet, shared bool, e *collector) (int, string) {
	limit, longest := -1, 0
	for _, c := range s.done() {
		packets := c.packets()
		if shared {
			packets = slices.Clone(packets)
			slices.SortStableFunc(packets, func(a, b packet) int { return cmp.Compare(a.p.PN, b.p.PN) })
		}

		run := 0
		for _, pk := range packets {
			if pk.p.Type != quictrace.Packet1RTT {
				if shared && slices.ContainsFunc(pk.p.Frames, func(f quictrace.Frame) bool { return f.Type == quictrace.FrameCrypto }) {
					run = 0
				}

				continue
			}

			acks, maxData, other := 0, 0, 0
			for _, f := range pk.p.Frames {
				switch f.Type {
				case quictrace.FrameAck:
					acks++
				case quictrace.FrameMaxData:
					maxData++
				case quictrace.FramePadding:
				default:
					other++
				}
			}

			switch {
			case acks == 1 && maxData == 0 && other == 0:
				run++

				longest = max(longest, run)

				continue

			case acks == 1 && maxData == 1 && other == 0:
				if limit != -1 && run != limit {
					e.add(c, "ACK and MAX_DATA after %d ACK-only packets, elsewhere after %d", run, limit)
				}

				limit = run
			}

			run = 0
		}
	}

	if limit == -1 {
		return 0, ""
	}

	if longest > limit {
		e.add(s.conns[0], "a run of %d ACK-only packets, though MAX_DATA ends runs of %d", longest, limit)
	}

	return limit, profile.AckOnlyMaxData
}
