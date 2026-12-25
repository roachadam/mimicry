package e2e

import (
	"cmp"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/roachadam/mimicry/internal/harness/internal/capture"
	"github.com/roachadam/mimicry/internal/harness/internal/h2trace"
	"github.com/roachadam/mimicry/internal/harness/internal/quictrace"
)

// edgeSlack is how far outside the browser's samples' range a time may
// lie: loopback handshakes, timers and a loaded machine's scheduling.
// hi may be negative (a race's signed gap).
func edgeSlack(hi int) int {
	return 50 + max(hi, -hi)/20
}

// raceWindow is how close a host's TCP connection and QUIC attempt must
// start to be compared as a race.
const raceWindow = 500

// triggerSlack is how far into a request's millisecond an event may come
// before it and still have been caused by it (its issue time is ?t= plus
// the sample's clock offset, which rounds).
const triggerSlack = 3

// edgeRequest is one request of a page, as the server saw it.
type edgeRequest struct {
	label string
	// issued is when the page made it, on the page's clock: its ?t= plus
	// the sample's clock offset, or without one its first arrival.
	issued int64
	// delay is its last arrival less issued; -1 without ?t=.
	delay int64
	// sent are the connections it went on, in order of arrival.
	sent []string
	// streams are its streams on QUIC connections that sent 0-RTT, in
	// order of arrival: the connection and how the stream went
	// (earlyStream.describe).
	streams []string
}

// edgeView is what compareEdge compares of a page.
type edgeView struct {
	requests []*edgeRequest
	// tcp are each host's HTTP/2 connections that carried requests, in
	// order; declined counts the others.
	tcp      map[string][]*h2trace.Trace
	declined map[string]int
	quic     map[string][]*quictrace.Conn
}

// arrival is one request's arrival on a connection.
type arrival struct {
	at   int64
	path string
	via  string
	// early is its stream, on a QUIC connection that sent 0-RTT; nil
	// otherwise.
	early *earlyStream
}

// earlyStream is a request stream on a QUIC connection that sent 0-RTT:
// its packet type (of its first STREAM frame), whether that went in the
// datagram with the client's Finished, when the Finished went (page
// clock, ms), and whether an earlier stream of the connection carried the
// same URL (its retry after 425 Too Early).
type earlyStream struct {
	packet       string
	withFinished bool
	finished     int64
	again        bool
}

// describe is how s went, for a request issued at issued (page clock):
// in 0-RTT; held for the handshake (in 1-RTT though made before the
// Finished went, within triggerSlack: the page's clock is in whole ms),
// in the Finished's datagram or after it; in 1-RTT, made later; or again
// after a 425, in its packet type.
func (s *earlyStream) describe(issued int64) string {
	switch {
	case s.again:
		return "again after 425, " + s.packet
	case s.packet == quictrace.Packet0RTT:
		return "0-RTT"
	case issued > s.finished+triggerSlack:
		return s.packet
	case s.withFinished:
		return "held, with the Finished"
	}

	return "held, after the Finished"
}

// viewEdge reads page's requests and connections.
func viewEdge(page *capture.Page) edgeView {
	v := edgeView{
		tcp:      map[string][]*h2trace.Trace{},
		declined: map[string]int{},
		quic:     map[string][]*quictrace.Conn{},
	}
	traces := slices.Clone(page.H2)
	slices.SortStableFunc(traces, func(a, b *h2trace.Trace) int {
		return int(a.Millis - b.Millis)
	})

	var arrivals []arrival
	for _, tr := range traces {
		if len(tr.Requests) == 0 {
			v.declined[tr.Host]++
			continue
		}

		v.tcp[tr.Host] = append(v.tcp[tr.Host], tr)

		via := fmt.Sprintf("h2 %s #%d", tr.Host, len(v.tcp[tr.Host]))

		for _, r := range tr.Requests {
			at := tr.Millis
			for _, f := range tr.Frames {
				if f.Type == "HEADERS" && f.Stream == r.Stream {
					at += f.Millis
					break
				}
			}

			arrivals = append(arrivals, arrival{
				at:   at,
				path: r.Path,
				via:  via,
			})
		}
	}

	for _, c := range page.QUIC {
		v.quic[c.Host] = append(v.quic[c.Host], c)

		via := fmt.Sprintf("h3 %s #%d", c.Host, len(v.quic[c.Host]))

		if c.EarlyData {
			via += " 0-RTT"
		}

		if c.H3 == nil {
			continue
		}

		finished, finishedAt := c.FinishedDatagram()
		starts := c.StreamStarts()
		reqs := slices.Clone(c.H3.Requests)
		slices.SortFunc(reqs, func(a, b quictrace.H3Request) int {
			return cmp.Compare(a.Stream, b.Stream)
		})

		seen := map[string]bool{}
		for _, r := range reqs {
			a := arrival{
				at:   r.Millis,
				path: r.Path,
				via:  via,
			}
			if s, ok := starts[r.Stream]; ok && c.EarlyData {
				a.early = &earlyStream{
					packet:       s.PacketType,
					withFinished: s.Datagram == finished,
					finished:     c.Millis + finishedAt/1000,
					again:        seen[r.Path],
				}
			}

			seen[r.Path] = true

			arrivals = append(arrivals, a)
		}
	}

	slices.SortStableFunc(arrivals, func(a, b arrival) int {
		return int(a.at - b.at)
	})

	byPath := map[string]*edgeRequest{}
	last := map[string]int64{}
	ts := map[string]int64{}
	early := map[string][]arrival{}

	for _, a := range arrivals {
		r := byPath[a.path]
		if r == nil {
			label, t := splitT(a.path)

			r = &edgeRequest{
				label:  label,
				issued: a.at,
				delay:  -1,
			}

			if t >= 0 {
				ts[a.path] = t
			}

			byPath[a.path] = r
			v.requests = append(v.requests, r)
		}

		if len(r.sent) == 0 || r.sent[len(r.sent)-1] != a.via {
			r.sent = append(r.sent, a.via)
		}

		last[a.path] = a.at
		if a.early != nil {
			early[a.path] = append(early[a.path], a)
		}
	}

	offset, found := int64(0), false
	for path, t := range ts {
		if d := last[path] - t; !found || d < offset {
			offset, found = d, true
		}
	}

	for path, t := range ts {
		r := byPath[path]

		r.issued = t + offset
		r.delay = last[path] - r.issued
	}

	for path, as := range early {
		r := byPath[path]
		for _, a := range as {
			r.streams = append(r.streams, a.via+": "+a.early.describe(r.issued))
		}
	}

	slices.SortStableFunc(v.requests, func(a, b *edgeRequest) int {
		return int(a.issued - b.issued)
	})

	return v
}

// splitT is path without its query, and its ?t= (-1 without).
func splitT(path string) (string, int64) {
	p, query, _ := strings.Cut(path, "?")
	q, err := url.ParseQuery(query)

	if err != nil || q.Get("t") == "" {
		return p, -1
	}

	t, err := strconv.ParseInt(q.Get("t"), 10, 64)
	if err != nil {
		return p, -1
	}

	return p, t
}

// trigger is the last request the page made at or before at: of those
// with ?t=, whose issue time is known, or else of the others (the
// navigation), whose arrival stands for it and so comes after the
// requests its response let the page make.
func (v edgeView) trigger(at int64) *edgeRequest {
	var timed, other *edgeRequest
	for _, r := range v.requests {
		switch {
		case r.issued > at+triggerSlack:
		case r.delay >= 0:
			timed = r
		default:
			other = r
		}
	}

	if timed != nil {
		return timed
	}

	return other
}

// outcome is what the server sent a QUIC attempt: "version negotiation",
// "handshake" (it got as far as the server's Handshake packets),
// "initial" or "nothing".
func outcome(c *quictrace.Conn) string {
	out := "nothing"
	for _, d := range c.Server {
		for _, p := range d.Packets {
			switch p.Type {
			case quictrace.PacketVN:
				return "version negotiation"
			case quictrace.PacketHandshake, quictrace.Packet1RTT:
				out = "handshake"
			case quictrace.PacketInitial:
				if out == "nothing" {
					out = "initial"
				}
			}
		}
	}

	return out
}

// edgeFeatures are what compareEdge compares: categories and counts
// (features), times in ms (ms) and, for a time from when the page made a
// request (a request's delay, a connection's start after its trigger),
// how long this process was stalled within it (stalled: stalledIn).
func edgeFeatures(page *capture.Page, omitsTokens bool) (f features, ms, stalled map[string]int) {
	v := viewEdge(page)

	f = newFeatures()
	ms, stalled = map[string]int{}, map[string]int{}

	for _, r := range v.requests {
		if r.label == "/" || r.label == "/done" {
			continue
		}

		f.cat["request "+r.label+" sent"] = strings.Join(r.sent, ", ")
		if len(r.streams) > 0 {
			f.cat["request "+r.label+" streams"] = strings.Join(r.streams, "; ")
		}

		if r.delay >= 0 {
			k := "request " + r.label + " delay"

			ms[k], stalled[k] = int(r.delay), stalledIn(page, r.issued, r.delay)
		}
	}

	// The TCP connection that carried the page itself has no trigger: it
	// is the page's start.
	tcpTrigger := map[*h2trace.Trace]*edgeRequest{}
	for _, traces := range v.tcp {
		for _, tr := range traces {
			if !slices.ContainsFunc(tr.Requests, func(r h2trace.Request) bool {
				return r.Path == "/"
			}) {
				tcpTrigger[tr] = v.trigger(tr.Millis)
			}
		}
	}

	quicTrigger := map[*quictrace.Conn]*edgeRequest{}
	for host, conns := range v.quic {
		for i, c := range conns {
			k := fmt.Sprintf("QUIC %s #%d", host, i+1)
			version := c.Version

			if c.NegotiatedVersion != "" {
				version += " to " + c.NegotiatedVersion
			}

			f.cat[k] = fmt.Sprintf("resumed %v, version %s, server sent %s", c.Resumed, version, outcome(c))
			if !omitsTokens || !c.Resumed {
				f.cat[k+" token"] = strconv.FormatBool(slices.ContainsFunc(c.Datagrams, func(d quictrace.Datagram) bool {
					return slices.ContainsFunc(d.Packets, func(p quictrace.Packet) bool {
						return p.TokenLength != nil && *p.TokenLength > 0
					})
				}))
			}

			if c.Close != nil {
				f.cat[k+" closed by"] = c.Close.By
			}

			if e := encoderShape(c); e != "" {
				f.cat[k+" encoder stream"] = e
			}

			if tr := v.trigger(c.Millis); tr != nil {
				quicTrigger[c] = tr
				f.cat[k+" trigger"] = tr.label
				ms[k+" after its trigger"], stalled[k+" after its trigger"] = int(c.Millis-tr.issued), stalledIn(page, tr.issued, c.Millis-tr.issued)
			}

			if o := outcome(c); o != "handshake" && len(c.Datagrams) > 0 {
				f.num[k+" datagrams"] = len(c.Datagrams)
				f.cat[k+" Initial packet number steps"] = initialSteps(c)
				ms[k+" last datagram"] = int(c.Datagrams[len(c.Datagrams)-1].Micros / 1000)
			}

			if m, ok := movePath(c, page); ok {
				f.cat[k+" new path"] = "yes"
				f.num[k+" probes before new path"] = m.probes
				f.cat[k+" probe packet number steps"] = m.steps
			}
		}
	}

	// The STREAMS_BLOCKED frames sent to each host, over all its
	// connections (a browser's connection may be retired before use):
	// those sent in a packet without a request's STREAM frame (a request
	// made at the limit), and those sent with a stream's
	// (streamsBlockedWith: a waiting request's, once the limit was
	// raised).
	for host, conns := range v.quic {
		var alone, with []string
		for _, c := range conns {
			for _, d := range c.Datagrams {
				for _, pk := range d.Packets {
					for i, fr := range pk.Frames {
						if fr.Type != quictrace.FrameStreamsBlocked {
							continue
						}

						if w, ok := streamsBlockedWith(pk.Frames, i, 0); ok {
							with = append(with, w)
						} else {
							alone = append(alone, streamsBlockedLimit(fr))
						}
					}
				}
			}
		}

		k := "QUIC " + host + " STREAMS_BLOCKED"
		if len(alone) > 0 {
			f.num[k+" alone"] = len(alone)
			f.cat[k+" alone limits"] = strings.Join(alone, " ")
		}

		if len(with) > 0 {
			f.cat[k+" with streams"] = strings.Join(with, ", ")
		}
	}

	for host, traces := range v.tcp {
		for j, tr := range traces {
			k := fmt.Sprintf("TCP %s #%d", host, j+1)
			if r := tcpTrigger[tr]; r != nil {
				f.cat[k+" trigger"] = r.label
				ms[k+" after its trigger"], stalled[k+" after its trigger"] = int(tr.Millis-r.issued), stalledIn(page, r.issued, tr.Millis-r.issued)
			}

			// A race: the request that started a QUIC attempt started
			// this connection too. The gap is signed (negative where the
			// TCP connection came first): the two start side by side, so
			// which arrives first by a few milliseconds is the client's
			// scheduling (Chrome's attempt leads its TCP connection by 2–4
			// ms; mimicry's hello is built while its TCP connects, and a
			// loaded machine can put either first), not a rule; the
			// order's weight is in the gap, held to the samples' range.
			for i, c := range v.quic[host] {
				if r := tcpTrigger[tr]; r == nil || quicTrigger[c] != r {
					continue
				}

				if d := tr.Millis - c.Millis; d >= -raceWindow && d <= raceWindow {
					ms[fmt.Sprintf("%s after QUIC #%d", k, i+1)] = int(d)
				}
			}

			goaway := "no"
			for _, fr := range tr.Frames {
				if fr.Type == "GOAWAY" {
					goaway = fr.ErrCode
				}
			}

			f.cat[k+" goaway"] = goaway
		}
	}

	for host, n := range v.declined {
		f.num["TCP "+host+" declined"] = n
	}

	return f, ms, stalled
}

// streamsBlockedLimit is a STREAMS_BLOCKED frame's type and limit: "bidi 4"
// (frame type 0x16) or "uni 4" (0x17).
func streamsBlockedLimit(fr quictrace.Frame) string {
	return fmt.Sprintf("%s %d", streamsBlockedKind(fr), fr.Max)
}

// streamsBlockedKind is a STREAMS_BLOCKED frame's stream type: "bidi"
// (frame type 0x16) or "uni" (0x17).
func streamsBlockedKind(fr quictrace.Frame) string {
	if fr.Code == 0x17 {
		return "uni"
	}

	return "bidi"
}

// streamsBlockedWith describes the STREAMS_BLOCKED frames[i] in a packet
// carrying a request's STREAM frame, by its limit and where it sits:
// "bidi 6 after stream 5" (right after the STREAM frame of the stream that
// took the limit up, the last before it), "bidi 6 before stream 5" (the
// first after it), else "bidi 6 with streams". False in a packet with no
// request's STREAM frame. With waited not 0, the numbers are relative to
// it, W: "bidi W+2 after stream W+1" (blockedWith.bursts).
func streamsBlockedWith(frames []quictrace.Frame, i int, waited uint64) (string, bool) {
	fr := frames[i]
	num := func(n uint64) string {
		switch {
		case waited == 0:
			return strconv.FormatUint(n, 10)
		case n == waited:
			return "W"
		case n < waited:
			return fmt.Sprintf("W-%d", waited-n)
		}

		return fmt.Sprintf("W+%d", n-waited)
	}

	l := streamsBlockedKind(fr) + " " + num(fr.Max)

	var prev, next *uint64

	for j, f := range frames {
		if f.Type != quictrace.FrameStream || f.Stream == nil || *f.Stream%4 != 0 {
			continue
		}

		switch {
		case j < i:
			prev = f.Stream
		case next == nil:
			next = f.Stream
		}
	}

	switch {
	case prev == nil && next == nil:
		return "", false
	case fr.Max > 0 && prev != nil && *prev/4 == fr.Max-1:
		return fmt.Sprintf("%s after stream %s", l, num(fr.Max-1)), true
	case fr.Max > 0 && next != nil && *next/4 == fr.Max-1:
		return fmt.Sprintf("%s before stream %s", l, num(fr.Max-1)), true
	}

	return l + " with streams", true
}

// stalledIn is how long this process was stalled (stalls) within the d ms
// of page's clock starting at from; 0 for a capture read from a file (the
// browser's), which has no Start.
func stalledIn(page *capture.Page, from, d int64) int {
	if page.Start.IsZero() || d <= 0 {
		return 0
	}

	at := page.Start.Add(time.Duration(from) * time.Millisecond)

	return int(stalls.stalled(at, at.Add(time.Duration(d)*time.Millisecond)).Milliseconds())
}
