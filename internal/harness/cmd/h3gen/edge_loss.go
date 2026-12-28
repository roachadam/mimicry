package main

import (
	"cmp"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/roachadam/mimicry/internal/harness/internal/quictrace"
	"github.com/roachadam/mimicry/profile"
)

// Transport error codes of a CONNECTION_CLOSE (0x1c).
const (
	errNoError          = 0x00
	errApplicationError = 0x0c
)

// ptoSlack is how much later than doubling a probe may come: Firefox's
// probe timeout follows its RTT estimate, which grows a little with each
// unanswered probe (2117 to 4816 ms after a 1212 ms interval, 12% late).
const ptoSlack = 1.15

// ptoEarlyMillis is how much sooner a probe may come, counted from the last
// one, which itself left late (Firefox: 4795.9 ms after for 4800).
const ptoEarlyMillis = 5

// unanswered is a QUIC attempt the server never answered, with its page.
type unanswered struct {
	p *edgePage
	a *attempt
}

func (u unanswered) at() string {
	return fmt.Sprintf("%s, QUIC connection %d", u.p.at, u.a.index+1)
}

// abandoned: a request that waited for the attempt went on TCP while it
// ran (fellBack), and the attempt sent no Initial packet after that
// request reached the server, the page's slack allowed: the client
// dropped it once TCP carried the request (Safari; Chrome on the iPhone,
// after probing). An attempt that sends one, a probe or its give-up
// close, ran on (desktop Chrome); one no request fell back from while it
// ran (Firefox's, beside TCP; one holding its requests until it gave up)
// is not abandoned.
func (u unanswered) abandoned() bool {
	at, ok := u.fellBack()
	if !ok {
		return false
	}

	for _, f := range u.a.flights {
		for _, d := range f {
			if u.a.millis(d.Micros) > at+u.p.slack && slices.ContainsFunc(d.Packets, func(p quictrace.Packet) bool {
				return p.Type == quictrace.PacketInitial
			}) {
				return false
			}
		}
	}

	return true
}

// fellBack is when the first request that waited for the attempt
// (backgroundMillis or more) reached the server over TCP while it ran:
// from its start, before any close it sent. The request was made at
// most 50 ms (and the page's slack) before the attempt started, race's
// window for the request that started it, or later, so a request held
// by an earlier attempt is not paired with this one.
func (u unanswered) fellBack() (float64, bool) {
	end := math.Inf(1)
	if f := u.a.closeFlight(); f != nil {
		end = u.a.millis(f[0].Micros)
	}

	from := float64(u.a.start) - 50 - u.p.slack

	for _, r := range u.p.reqs {
		at := float64(r.arrival)
		if r.host == u.a.c.Host && r.quic < 0 && r.made >= 0 && float64(r.made) >= from && r.delay() >= backgroundMillis && at >= float64(u.a.start) && at <= end {
			return at, true
		}
	}

	return 0, false
}

// unansweredAttempts are the attempts of the h3-blackhole and h3-broken
// samples that the server never answered, fresh and resumed.
func (s *edgeSet) unansweredAttempts() (fresh, resumed []unanswered) {
	for _, p := range s.pages {
		if p.scenario != scenarioBlackhole && p.scenario != scenarioBroken {
			continue
		}

		for _, a := range p.attempts {
			if a.answered || a.vn {
				continue
			}

			u := unanswered{
				p: p,
				a: a,
			}
			if a.resumed {
				resumed = append(resumed, u)
			} else {
				fresh = append(fresh, u)
			}
		}
	}

	return fresh, resumed
}

// loss derives quic.loss: the handshake's probes and give-ups from every
// unanswered attempt, and path degrading from h3-broken's silenced
// connection.
func (s *edgeSet) loss(q *profile.QUIC, e *collector) profile.QUICLoss {
	var out profile.QUICLoss

	fresh, resumed := s.unansweredAttempts()

	if len(fresh) == 0 {
		edgeErr(e, s.set.name, "no unanswered fresh QUIC attempt")

		return out
	}

	all := append(slices.Clone(fresh), resumed...)
	abandoned := 0

	for _, u := range all {
		if u.abandoned() {
			abandoned++
		}
	}

	switch abandoned {
	case len(all):
		out.AbandonClose = abandonClose(fresh, resumed, e)
	case 0:
		s.probes(&out, fresh, resumed, e)

		out.Fresh = giveUp(q, fresh, "loss.fresh", s, e)
		out.Resumed = giveUp(q, resumed, "loss.resumed", s, e)

	default:
		// At the fewer ones, whose captures are the odd ones.
		few := 2*abandoned <= len(all)

		for _, u := range all {
			if u.abandoned() == few {
				edgeErr(e, u.at(), "abandoned %t once a request went on TCP, unlike most of the %d unanswered attempts", few, len(all))
			}
		}
	}

	out.PathDegrading = s.pathDegrading(q, e)

	return out
}

// abandonClose is what abandoned attempts sent after their first flight:
// nothing (fresh; one that probed before it was abandoned is refused,
// as loss has no probes to model for it), or one 0-RTT datagram
// (resumed with 0-RTT: CloseZeroRTT).
func abandonClose(fresh, resumed []unanswered, e *collector) string {
	for _, u := range fresh {
		if len(u.a.flights) > 1 {
			edgeErr(e, u.at(), "an abandoned fresh attempt sent %d more flights first", len(u.a.flights)-1)
		}
	}

	out := ""
	for i, u := range resumed {
		got := ""
		if len(u.a.flights) == 2 && len(u.a.flights[1]) == 1 && !slices.ContainsFunc(u.a.flights[1][0].Packets, func(p quictrace.Packet) bool {
			return p.Type != quictrace.Packet0RTT
		}) {
			got = profile.CloseZeroRTT
		} else if len(u.a.flights) > 1 {
			edgeErr(e, u.at(), "an abandoned resumed attempt sent %d flights after its first, not one 0-RTT datagram", len(u.a.flights)-1)
		}

		if i > 0 && got != out {
			edgeErr(e, u.at(), "abandoned with close %q, others with %q", got, out)
		}

		out = got
	}

	return out
}

// probes derives the probe timeout, the probes' contents and packet
// number skips from the fresh attempts, and the cached RTT from the
// resumed ones. A fresh attempt sampleGaps pins under "probes" (one whose
// first flight the recorder split, say) is left out, its pin used only
// where it disagrees with the rule.
func (s *edgeSet) probes(out *profile.QUICLoss, fresh, resumed []unanswered, e *collector) {
	var pinned []unanswered

	fresh = slices.DeleteFunc(slices.Clone(fresh), func(u unanswered) bool {
		pinnedHere := s.set.hasPin(u.at() + ": probes")
		if pinnedHere {
			pinned = append(pinned, u)
		}

		return pinnedHere
	})

	// The rule is the middle attempt's by its first probe, so one odd
	// attempt is refused, not the others by it.
	type firstProbe struct {
		a  *attempt
		ms float64
	}

	var probed []firstProbe

	for _, u := range fresh {
		if p := u.a.probes(); len(p) > 0 {
			probed = append(probed, firstProbe{a: u.a, ms: u.a.millis(p[0][0].Micros) - float64(u.a.start)})
		}
	}

	if len(probed) == 0 {
		edgeErr(e, s.set.name, "no fresh attempt sent a probe")

		return
	}

	slices.SortStableFunc(probed, func(x, y firstProbe) int { return cmp.Compare(x.ms, y.ms) })

	middle := probed[len(probed)/2]

	out.InitialPTOMillis = roundTo(middle.ms, 100)
	out.Probe = probeKind(middle.a)
	out.SkipPacketNumber = skips(middle.a)

	for _, u := range fresh {
		if bad := probeDiffs(out, u); bad != "" {
			edgeErr(e, u.at(), "%s", bad)
		}
	}

	for _, u := range pinned {
		if probeDiffs(out, u) != "" {
			s.gap(u.at(), "probes")
		}
	}

	type resumedProbe struct {
		u       unanswered
		t       float64
		cached  bool
		ackWait bool
	}

	var firsts []resumedProbe

	votes := map[[2]bool]int{}

	for _, u := range resumed {
		p := u.a.probes()
		if len(p) == 0 {
			edgeErr(e, u.at(), "a resumed attempt sent no probe")

			continue
		}

		t := u.a.millis(p[0][0].Micros) - float64(u.a.start)
		f := resumedProbe{
			u:      u,
			t:      t,
			cached: t < float64(out.InitialPTOMillis)/4,
			// A probe timeout of max_ack_delay (25 ms) and more
			// on a loopback RTT counts it before the handshake
			// completes.
			ackWait: t >= 15,
		}

		firsts = append(firsts, f)
		votes[[2]bool{f.cached, f.ackWait}]++
	}

	best := -1
	for v, n := range votes {
		if n > best {
			best = n
			out.CachedRTT, out.PTOAckDelay = v[0], v[1]
		}
	}

	for _, f := range firsts {
		if (f.cached != out.CachedRTT || f.ackWait != out.PTOAckDelay) && !s.gap(f.u.at(), "loss.cachedRtt") {
			edgeErrPin(e, f.u.at(), "loss.cachedRtt", "first probe after %.1f ms, unlike the other resumed attempts", f.t)
		}
	}

	if !out.CachedRTT {
		out.PTOAckDelay = false
	}
}

// probeDiffs is how u's probes differ from out's rule: their times,
// contents or packet number skips; "" when they follow it.
func probeDiffs(out *profile.QUICLoss, u unanswered) string {
	var diffs []string

	prev := float64(u.a.start)
	for k, f := range u.a.probes() {
		t := u.a.millis(f[0].Micros)
		want := float64(out.InitialPTOMillis) * math.Pow(2, float64(k))

		if got := t - prev; got < want-ptoEarlyMillis || got > want*ptoSlack+10 {
			diffs = append(diffs, fmt.Sprintf("probe %d %.1f ms after the last, want %.0f (up to %.0f%% later)", k+1, got, want, (ptoSlack-1)*100))
		}

		prev = t
	}

	if got := probeKind(u.a); got != out.Probe {
		diffs = append(diffs, fmt.Sprintf("probes are %q, others' %q", got, out.Probe))
	}

	if got := skips(u.a); got != out.SkipPacketNumber {
		diffs = append(diffs, fmt.Sprintf("skipPacketNumber %v, others' %v", got, out.SkipPacketNumber))
	}

	return strings.Join(diffs, "; ")
}

// probeKind is how a's probes repeat its first flight: ProbeFlight (every
// Initial as sent), ProbeOnePacket (one packet cycling the data), or "".
func probeKind(a *attempt) string {
	first := initials(a.flights[0])
	flight, one := true, true

	for k, f := range a.probes() {
		got := initials(f)
		if len(got) != len(first) {
			flight = false
		} else {
			for i := range got {
				if !slices.Equal(cryptoFrames(got[i]), cryptoFrames(first[i])) {
					flight = false
				}
			}
		}

		if len(got) != 1 || len(f) != 1 || !slices.Equal(covered(got[0]), covered(first[k%len(first)])) {
			one = false
		}
	}

	switch {
	case flight:
		return profile.ProbeFlight
	case one:
		return profile.ProbeOnePacket
	}

	return ""
}

// skips reports whether a skips a packet number before each probe, and
// fails to say so consistently by returning the first probe's answer.
func skips(a *attempt) bool {
	var last uint64

	skip := false

	for k, f := range a.flights {
		ps := initials(f)
		if len(ps) == 0 {
			continue
		}

		if k > 0 && !closing(f) {
			skip = ps[0].PN == last+2
		}

		last = ps[len(ps)-1].PN
	}

	return skip
}

// initials are a flight's Initial packets.
func initials(f []*quictrace.Datagram) []*quictrace.Packet {
	var out []*quictrace.Packet
	for _, d := range f {
		for i := range d.Packets {
			if d.Packets[i].Type == quictrace.PacketInitial {
				out = append(out, &d.Packets[i])
			}
		}
	}

	return out
}

// covered is the ClientHello bytes p's CRYPTO frames carry, as merged
// ranges.
func covered(p *quictrace.Packet) []cryptoRange {
	rs := cryptoFrames(p)
	slices.SortFunc(rs, func(a, b cryptoRange) int {
		return a.start - b.start
	})

	var out []cryptoRange
	for _, r := range rs {
		if n := len(out); n > 0 && r.start <= out[n-1].end {
			out[n-1].end = max(out[n-1].end, r.end)
			continue
		}

		out = append(out, r)
	}

	return out
}

// elapsedRE finds quiche's elapsed time in a close reason.
var elapsedRE = regexp.MustCompile(`after (\d+)us`)

// giveUp derives when attempts give up and what they send then, each
// within 20 ms after the round time it implies. An attempt sampleGaps pins
// under feature is left out of the derivation; its pin is used only when
// that attempt differs (silent while others closed, or closed otherwise
// or outside the window), so a pin that no longer differs is stale.
func giveUp(q *profile.QUIC, us []unanswered, feature string, s *edgeSet, e *collector) profile.QUICGiveUp {
	var out profile.QUICGiveUp

	idle := math.Inf(1)

	for _, tp := range q.TransportParameters {
		if tp.ID == profile.TPMaxIdleTimeout && tp.Value != nil {
			idle = float64(*tp.Value)
		}
	}

	var (
		closes, pinned []gaveUp
		silent         int
	)

	for _, u := range us {
		if _, ok := sampleGaps[u.at()+": "+feature]; ok {
			var pe collector

			g := attemptGaveUp(u, idle, &pe)

			g.bad = len(pe.errs) > 0
			pinned = append(pinned, g)

			continue
		}

		g := attemptGaveUp(u, idle, e)
		if g.silent {
			silent++

			continue
		}

		closes = append(closes, g)
	}

	switch {
	case len(closes) == 0:
	case silent > 0:
		edgeErr(e, s.set.name, "%s: %d attempts closed, %d ended silently", feature, len(closes), silent)
	default:
		// The middle one by its time, so one odd attempt is refused, not
		// the others by it.
		slices.SortStableFunc(closes, func(x, y gaveUp) int { return cmp.Compare(x.at, y.at) })

		middle := closes[(len(closes)-1)/2]

		out = middle.give

		out.AfterMillis = roundTo(middle.at, 100)
		for _, c := range closes {
			closed, timed := sameClose(c.give, out), inWindow(c, out)
			if closed && timed || s.gap(c.u.at(), feature) {
				continue
			}

			if !closed {
				edgeErrPin(e, c.u.at(), feature, "%s: closed %+v, others %+v", feature, c.give, out)
			}

			if !timed {
				edgeErrPin(e, c.u.at(), feature, "%s: gave up %.1f ms in, not within %.0f ms of %d", feature, c.at, 20+c.u.p.slack, out.AfterMillis)
			}
		}
	}

	for _, c := range pinned {
		var differs bool

		switch {
		case c.bad:
			differs = true
		case c.silent:
			differs = len(closes) > 0
		default:
			differs = len(closes) == 0 || !sameClose(c.give, out) || !inWindow(c, out)
		}

		if differs {
			s.gap(c.u.at(), feature)
		}
	}

	return out
}

// gaveUp is how an attempt gave up: silently, or with give's close at
// millisecond at. bad: the attempt failed a check of its own.
type gaveUp struct {
	u      unanswered
	silent bool
	at     float64
	give   profile.QUICGiveUp
	bad    bool
}

// attemptGaveUp reads how u gave up, refusing to e a silent attempt that
// outlived idle (max_idle_timeout) or a close giveUp cannot model.
func attemptGaveUp(u unanswered, idle float64, e *collector) gaveUp {
	f := u.a.closeFlight()
	if f == nil {
		if end := u.a.end() - float64(u.a.start); end >= idle {
			edgeErr(e, u.at(), "sent its last datagram %.0f ms in, past max_idle_timeout", end)
		}

		return gaveUp{
			u:      u,
			silent: true,
		}
	}

	p, fr := closeFrame(f)
	t := u.a.millis(f[0].Micros) - float64(u.a.start)
	g := profile.QUICGiveUp{
		DatagramSize: f[0].Size,
	}

	switch {
	case p.Type != quictrace.PacketInitial || fr.Code != 0x1c || fr.ErrorCode == nil:
		edgeErr(e, u.at(), "gave up with a %s close (frame %#x), not an Initial transport one", p.Type, fr.Code)
	case *fr.ErrorCode == errNoError && fr.Reason != "":
		g.Close = profile.CloseTransport

		m := elapsedRE.FindStringSubmatchIndex(fr.Reason)

		if m == nil {
			g.Reason = fr.Reason
			break
		}

		g.Reason = fr.Reason[:m[2]] + "{elapsed_us}" + fr.Reason[m[3]:]
		if us, _ := strconv.ParseFloat(fr.Reason[m[2]:m[3]], 64); math.Abs(us/1000-t) > 5 {
			edgeErr(e, u.at(), "close reason says %.0f us, sent at %.1f ms", us, t)
		}

	case *fr.ErrorCode == errApplicationError && fr.Reason == "":
		g.Close = profile.CloseApplication
	default:
		edgeErr(e, u.at(), "gave up with error %#x reason %q: neither a transport nor an application close", *fr.ErrorCode, fr.Reason)
	}

	return gaveUp{
		u:    u,
		at:   t,
		give: g,
	}
}

// sameClose reports whether g closes as out does, timing aside.
func sameClose(g, out profile.QUICGiveUp) bool {
	return g.Close == out.Close && g.Reason == out.Reason && g.DatagramSize == out.DatagramSize
}

// inWindow reports whether c gave up within 20 ms (plus its sample's
// slack) after out.AfterMillis.
func inWindow(c gaveUp, out profile.QUICGiveUp) bool {
	return c.at >= float64(out.AfterMillis)-1 && c.at <= float64(out.AfterMillis)+20+c.u.p.slack
}

// silenced is a h3-broken sample's silenced connection: the one that
// carried silence.so, with when the request arrived and the last
// datagram the server sent before it went dark.
type silenced struct {
	p *edgePage
	a *attempt
	// sent is when silence.so arrived; stream its stream.
	sent   float64
	stream uint64
}

func (s *edgeSet) silencedConns(e *collector) []silenced {
	var out []silenced
	for _, p := range s.scenario(scenarioBroken) {
		r := p.request("silence.so")
		if r == nil || r.quic < 0 {
			edgeErr(e, p.at, "silence.so did not go over QUIC")

			continue
		}

		a := p.attempts[r.quic]
		sl := silenced{
			p:    p,
			a:    a,
			sent: float64(r.arrival),
		}

		for _, hr := range a.c.H3.Requests {
			if hr.Millis == r.arrival && label(hr.Path) == r.label {
				sl.stream = hr.Stream
			}
		}

		out = append(out, sl)
	}

	return out
}

// lastReceived is when the server sent sl's connection its last datagram
// before t.
func (sl silenced) lastReceived(t float64) float64 {
	last := math.Inf(-1)
	for _, d := range sl.a.c.Server {
		if at := sl.a.millis(d.Micros); at < t {
			last = max(last, at)
		}
	}

	return last
}

// clientClose is sl's connection's first client CONNECTION_CLOSE after
// the silence, with when it was sent.
func (sl silenced) clientClose() (*quictrace.Frame, float64) {
	for di := range sl.a.c.Datagrams {
		d := &sl.a.c.Datagrams[di]
		if t := sl.a.millis(d.Micros); t > sl.sent {
			if _, f := closeFrame([]*quictrace.Datagram{d}); f != nil {
				return f, t
			}
		}
	}

	return nil, 0
}

// pathDegrading derives when the browser gives up on the silenced path
// and whether it migrates, closes, or waits for the idle timeout.
func (s *edgeSet) pathDegrading(q *profile.QUIC, e *collector) *profile.QUICPathDegrading {
	var out *profile.QUICPathDegrading
	for i, sl := range s.silenced {
		var got *profile.QUICPathDegrading

		at := sl.p.at
		migrated := slices.IndexFunc(sl.a.c.Datagrams, func(d quictrace.Datagram) bool {
			return d.Path != 0
		})
		cl, closedAt := sl.clientClose()

		switch {
		case migrated >= 0:
			got = migration(q, sl, migrated, at, e)
		case cl != nil && cl.Reason != "":
			last := sl.lastReceived(closedAt)

			got = &profile.QUICPathDegrading{
				AfterMillis: roundTo(closedAt-last, 1000),
				Action:      profile.PathClose,
				CloseReason: cl.Reason,
			}

			if d := closedAt - last; d < float64(got.AfterMillis) || d > float64(got.AfterMillis)+50+sl.p.slack {
				edgeErr(e, at, "closed %.1f ms after the last datagram received, not within %.0f ms of %d", d, 50+sl.p.slack, got.AfterMillis)
			}

		case sl.a.c.Close == nil || sl.a.c.Close.By != "idle":
			edgeErr(e, at, "the silenced connection neither migrated, closed with a reason nor idled out")

			continue
		}

		if i == 0 {
			out = got
			continue
		}

		switch {
		case (got == nil) != (out == nil):
			edgeErr(e, at, "path degrading %+v, others %+v", got, out)
		case got != nil && (got.Action != out.Action || got.CloseReason != out.CloseReason || got.AfterMillis != out.AfterMillis):
			edgeErr(e, at, "path degrading %+v, others %+v", *got, *out)
		}
	}

	return out
}

// migration checks sl's move to a new port (padded PATH_CHALLENGE, then
// RETIRE_CONNECTION_ID, nothing more on the old path) and derives after
// how many probe timeouts it came. A datagram answering the server's
// PATH_CHALLENGE is the server's timing, not part of the move: it can
// come before the RETIRE_CONNECTION_ID or after it.
//
// Each probe doubles the timeout, so the k-th goes 2^k-1 PTOs after the
// request. The move is rounded to whole PTOs but kept after the last probe
// the browser sent before it: a move rounded onto that probe's moment
// races it (Brave moved 3.4 PTOs in, after its second probe at 3; 3 would
// move before mimicry's second probe went).
func migration(q *profile.QUIC, sl silenced, first int, at string, e *collector) *profile.QUICPathDegrading {
	ds := sl.a.c.Datagrams
	d := &ds[first]

	if d.Size != q.DatagramSize || len(d.Packets) == 0 || !hasFrame(&d.Packets[0], quictrace.FramePathChallenge) {
		edgeErr(e, at, "first datagram on the new path (%d B) is not a PATH_CHALLENGE padded to %d", d.Size, q.DatagramSize)
	}

	retired := false
	for i, burst := first, 0; i < len(ds) && burst < 4; i++ {
		reply, retire := false, false
		for j := range ds[i].Packets {
			reply = reply || hasFrame(&ds[i].Packets[j], quictrace.FramePathResponse)
			retire = retire || hasFrame(&ds[i].Packets[j], quictrace.FrameRetireConnectionID)
		}

		retired = retired || retire

		if !reply {
			burst++
		}
	}

	if !retired {
		edgeErr(e, at, "no RETIRE_CONNECTION_ID in the first datagrams on the new path")
	}

	for _, later := range ds[first:] {
		if later.Path == 0 {
			edgeErr(e, at, "a datagram on the old path after the migration")

			break
		}
	}

	var sends []float64
	for _, dg := range ds[:first] {
		for _, p := range dg.Packets {
			if slices.ContainsFunc(p.Frames, func(f quictrace.Frame) bool {
				return f.Type == quictrace.FrameStream && f.Stream != nil && *f.Stream == sl.stream && f.Offset == 0
			}) {
				sends = append(sends, sl.a.millis(dg.Micros))
			}
		}
	}

	if len(sends) < 2 {
		edgeErr(e, at, "silence.so's stream sent %d times before the migration, want a retransmission", len(sends))

		return nil
	}

	pto := sends[1] - sends[0]
	ratio := (sl.a.millis(d.Micros) - sends[0]) / pto
	probes := len(sends) - 1
	lastProbe, nextProbe := 1<<probes-1, 1<<(probes+1)-1
	out := &profile.QUICPathDegrading{
		AfterPTOs: max(int(math.Round(ratio)), lastProbe+1),
		Action:    profile.PathMigrate,
	}

	// A probe's timer jitters (Brave and Edge on Windows each sent a
	// second probe early in one sample and moved 2.9 PTOs in): what has to
	// hold is the rounded move, after the last probe and before the next.
	if out.AfterPTOs >= nextProbe {
		edgeErr(e, at, "migrated %.2f probe timeouts after the request, after %d probes: not before the next at %d", ratio, probes, nextProbe)
	}

	return out
}

// keepAlive derives the keep-alive PING period and its start moment: the
// candidate every sample puts within 50 ms of one period. PINGs within
// 5 ms of another datagram are probes, not keep-alives. Where the samples
// fit several moments alike, prev, the moment the profile has (measured on
// captures that tell them apart: Firefox on Windows's last received
// datagram came 2.0 s before its idle timer's restart in every sample, as
// macOS's did not), is kept if it is one of them.
func (s *edgeSet) keepAlive(prev string, e *collector) profile.QUICKeepAlive {
	var out profile.QUICKeepAlive

	froms := []string{profile.KeepAliveFromSent, profile.KeepAliveFromIdle, profile.KeepAliveFromReceived}
	deltas := map[string][]float64{}

	// ats name each PING's sample; slacks are its page's network slack,
	// which only a delta from a datagram the server sent (received)
	// carries: the client's own datagrams reach the server equally late.
	var (
		ats    []string
		slacks []float64
	)

	for _, sl := range s.silenced {
		ds := sl.a.c.Datagrams
		found := false

		for i := range ds {
			t := sl.a.millis(ds[i].Micros)
			if t <= sl.sent || !pingOnly(&ds[i]) || i > 0 && ds[i].Micros-ds[i-1].Micros < 5000 || i+1 < len(ds) && ds[i+1].Micros-ds[i].Micros < 5000 {
				continue
			}

			received := sl.lastReceived(t)
			sent, idle := math.Inf(-1), math.Inf(1)

			for j := range ds[:i] {
				if at := sl.a.millis(ds[j].Micros); ackEliciting(&ds[j]) {
					sent = at
					if at > received {
						idle = min(idle, at)
					}
				}
			}

			if math.IsInf(idle, 1) {
				idle = received
			}

			deltas[profile.KeepAliveFromSent] = append(deltas[profile.KeepAliveFromSent], t-sent)
			deltas[profile.KeepAliveFromIdle] = append(deltas[profile.KeepAliveFromIdle], t-idle)
			deltas[profile.KeepAliveFromReceived] = append(deltas[profile.KeepAliveFromReceived], t-received)
			ats = append(ats, sl.p.at)
			slacks = append(slacks, sl.p.slack)
			found = true

			break
		}

		if !found {
			edgeErr(e, sl.p.at, "no keep-alive PING on the silenced connection")
		}
	}

	if len(ats) == 0 {
		return out
	}

	late := func(d float64, period int, slack float64) bool {
		return d < float64(period)-1 || d > float64(period)+50+slack
	}

	var fitting []profile.QUICKeepAlive

	for _, from := range froms {
		ds := deltas[from]
		period := roundTo(slices.Min(ds), 100)
		fits := true

		for i, d := range ds {
			slack := 0.0
			if from == profile.KeepAliveFromReceived {
				slack = slacks[i]
			}

			if late(d, period, slack) && !s.set.hasPin(ats[i]+": keepAlive") {
				fits = false
			}
		}

		if fits {
			fitting = append(fitting, profile.QUICKeepAlive{
				PeriodMillis: period,
				From:         from,
			})
		}
	}

	switch i := slices.IndexFunc(fitting, func(k profile.QUICKeepAlive) bool {
		return k.From == prev
	}); {
	case len(fitting) == 0:
		edgeErr(e, s.set.name, "keep-alive PINGs fit no moment they count from: %v", deltas)

		return out

	case len(fitting) == 1:
		out = fitting[0]
	case i >= 0:
		out = fitting[i]
	default:
		edgeErr(e, s.set.name, "keep-alive PINGs fit counting from each of %v, the profile's %q none of them", fitting, prev)

		return out
	}

	for i, d := range deltas[out.From] {
		slack := 0.0
		if out.From == profile.KeepAliveFromReceived {
			slack = slacks[i]
		}

		if late(d, out.PeriodMillis, slack) {
			s.gap(ats[i], "keepAlive")
		}
	}

	return out
}

// ackEliciting reports a datagram carrying a frame other than ACK,
// PADDING and CONNECTION_CLOSE.
func ackEliciting(d *quictrace.Datagram) bool {
	for _, p := range d.Packets {
		for _, f := range p.Frames {
			switch f.Type {
			case quictrace.FrameAck, quictrace.FramePadding, quictrace.FrameConnectionClose:
			default:
				return true
			}
		}
	}

	return false
}

// pingOnly reports a datagram of 1-RTT packets carrying only PING (and
// PADDING) frames.
func pingOnly(d *quictrace.Datagram) bool {
	ping := false
	for _, p := range d.Packets {
		if p.Type != quictrace.Packet1RTT {
			return false
		}

		for _, f := range p.Frames {
			switch f.Type {
			case quictrace.FramePing:
				ping = true
			case quictrace.FramePadding:
			default:
				return false
			}
		}
	}

	return ping
}

// versionNegotiation derives the response to Version Negotiation from
// h3-vn: a retry in another version within 10 ms (and whether it closes
// on missing version_information), or no other attempt.
func (s *edgeSet) versionNegotiation(e *collector) profile.QUICVersionNegotiation {
	var out profile.QUICVersionNegotiation
	for i, p := range s.scenario(scenarioVN) {
		var got profile.QUICVersionNegotiation

		vn := slices.IndexFunc(p.attempts, func(a *attempt) bool {
			return a.vn
		})

		if vn < 0 {
			edgeErr(e, p.at, "no attempt got Version Negotiation")

			continue
		}

		a := p.attempts[vn]

		var vnAt float64

		for _, d := range a.c.Server {
			vnAt = a.millis(d.Micros)
			break
		}

		// Every later attempt to the host, by arrival: on Windows the
		// recorder's clock moves in steps of about 0.5 ms, so the retry
		// can share the first attempt's millisecond.
		var later []*attempt

		for _, b := range p.attempts[vn+1:] {
			if b.c.Host == a.c.Host {
				later = append(later, b)
			}
		}

		if len(later) > 0 {
			r := later[0]

			got.Retry = true

			switch {
			case float64(r.start)-vnAt > 10:
				edgeErr(e, p.at, "retried %.1f ms after Version Negotiation", float64(r.start)-vnAt)
			case r.c.Version == "00000001":
				edgeErr(e, p.at, "retried in version 1")
			case slices.ContainsFunc(r.c.ServerTransportParameters, func(tp quictrace.TransportParameter) bool {
				return tp.ID == uint64(profile.TPVersionInformation)
			}):
				edgeErr(e, p.at, "the server's transport parameters carry version_information: no downgrade check shows")
			}

			if f := r.closeFlight(); f != nil {
				if _, fr := closeFrame(f); fr.ErrorCode != nil {
					got.DowngradeError = profile.QUICErrorCode(*fr.ErrorCode)
				}
			}

			if len(later) > 1 {
				edgeErr(e, p.at, "%d attempts after the retry", len(later)-1)
			}
		}

		if i > 0 && got != out {
			edgeErr(e, p.at, "version negotiation %+v, others %+v", got, out)
		}

		out = got
	}

	return out
}
