package e2e

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/roachadam/mimicry/internal/harness/internal/capture"
	"github.com/roachadam/mimicry/internal/harness/internal/quictrace"
	"github.com/roachadam/mimicry/internal/platform"
	"github.com/roachadam/mimicry/profile"
)

// pathMove is how a QUIC connection moved to a new client address, in µs
// from the last request's first send: when, its probes on the old path and
// their packet-number steps (Chrome skips one), and its PTO as the probes
// show it (probePTO) and as RFC 9002 computes it from the trace (rttPTO).
type pathMove struct {
	after    int64
	probes   int
	steps    string
	probePTO float64
	rttPTO   float64
}

// initialSteps is how far each of c's Initial packets' numbers is from
// the one before: Chrome skips one before each probe (1 2 2 2 1, the last
// its close), the others none.
func initialSteps(c *quictrace.Conn) string {
	var (
		steps []string
		prev  uint64
	)

	first := true

	for _, d := range c.Datagrams {
		for _, p := range d.Packets {
			if p.Type != quictrace.PacketInitial {
				continue
			}

			if !first {
				steps = append(steps, strconv.FormatUint(p.PN-prev, 10))
			}

			prev, first = p.PN, false
		}
	}

	return strings.Join(steps, " ")
}

// encoderShape is c's QPACK encoder stream as far as a resumed
// connection's remembered SETTINGS show (qpack.resumed): how many Set
// Dynamic Table Capacity it sent and the packet type its first bytes went
// in; "" without one.
func encoderShape(c *quictrace.Conn) string {
	if c.H3 == nil {
		return ""
	}

	for _, s := range c.H3.Streams {
		if s.Type != quictrace.StreamQPACKEncoder {
			continue
		}

		capacities := 0
		for _, in := range s.Encoder {
			if in.Op == quictrace.OpSetCapacity {
				capacities++
			}
		}

		return fmt.Sprintf("set its capacity %d times, opened in %s", capacities, streamPacket(c, s.ID))
	}

	return ""
}

// movePath is c's move to a new path; false if it never moved, or moved
// with no request before. page's clock dates its stall samples.
func movePath(c *quictrace.Conn, page *capture.Page) (pathMove, bool) {
	moved := slices.IndexFunc(c.Datagrams, func(d quictrace.Datagram) bool {
		return d.Path != 0
	})
	if moved < 0 {
		return pathMove{}, false
	}

	// The last request's first send: the last client-initiated
	// bidirectional stream's first datagram.
	sent, seen := -1, map[uint64]bool{}
	for i, d := range c.Datagrams[:moved] {
		for _, p := range d.Packets {
			for _, f := range p.Frames {
				if f.Type == quictrace.FrameStream && f.Stream != nil && *f.Stream%4 == 0 && !seen[*f.Stream] {
					seen[*f.Stream] = true
					sent = i
				}
			}
		}
	}

	if sent < 0 {
		return pathMove{}, false
	}

	start := c.Datagrams[sent].Micros
	m := pathMove{
		after:  c.Datagrams[moved].Micros - start,
		rttPTO: tracePTO(c, page, start),
	}
	last := start

	var (
		prev  uint64
		steps []string
	)

	for i, d := range c.Datagrams[sent:moved] {
		probe := i > 0 && slices.ContainsFunc(d.Packets, func(p quictrace.Packet) bool {
			return slices.ContainsFunc(p.Frames, func(f quictrace.Frame) bool {
				return f.Type != quictrace.FrameAck && f.Type != quictrace.FramePadding && f.Type != quictrace.FrameConnectionClose
			})
		})
		for _, p := range d.Packets {
			if p.Type != quictrace.Packet1RTT {
				continue
			}

			if probe {
				steps = append(steps, strconv.FormatUint(p.PN-prev, 10))
				probe = false
				m.probes++

				last = d.Micros
			}

			prev = p.PN
		}
	}

	m.steps = strings.Join(steps, " ")
	// The k-th probe goes 1 + 2 + … + 2^(k-1) = 2^k - 1 PTOs after the
	// request (RFC 9002, section 6.2.1: the timer doubles on each); each
	// timer's lateness is spread over all of them.
	if m.probes > 0 {
		m.probePTO = float64(last-start) / float64(int(1)<<m.probes-1)
	}

	return m, true
}

// tracePTO is the least PTO (µs, no back-off) RFC 9002 allows c's client
// at before (sections 5.3, 6.2.1), from the trace's RTT samples. The trace
// only shows server packets to client ACKs, so the samples are the reverse
// round trip, without RFC 9002's guards (which only lengthen a sample). A
// sample that this process's stall lengthened (stalls) counts net of it; a
// browser capture read from a file has no stalls. It is a floor: Chrome's
// probes show 31–34 ms against 27–28 here.
func tracePTO(c *quictrace.Conn, page *capture.Page, before int64) float64 {
	exponent := transportParameter(c.TransportParameters, tpAckDelayExponent, 3)
	sent := map[string]int64{}

	for _, d := range c.Server {
		for _, p := range d.Packets {
			sent[pnSpace(p.Type)+" "+strconv.FormatUint(p.PN, 10)] = d.Micros
		}
	}

	largest := map[string]uint64{}

	var smoothed, variation float64

	sampled := false

	for _, d := range c.Datagrams {
		if d.Micros >= before {
			break
		}

		for _, p := range d.Packets {
			space := pnSpace(p.Type)
			for _, f := range p.Frames {
				if l, ok := largest[space]; f.Type != quictrace.FrameAck || ok && f.Largest <= l {
					continue
				}

				largest[space] = f.Largest

				at, ok := sent[space+" "+strconv.FormatUint(f.Largest, 10)]

				if !ok {
					continue
				}

				latest := float64(d.Micros - at)
				if stall := sampleStall(page, c, at, d.Micros); stall > 0 {
					latest = max(0, latest-stall)
				}

				if !sampled {
					smoothed, variation, sampled = latest, latest/2, true
					continue
				}

				adjusted := latest
				if delay := float64(f.Delay << exponent); delay < latest {
					adjusted -= delay
				}

				variation = 0.75*variation + 0.25*math.Abs(smoothed-adjusted)
				smoothed = 0.875*smoothed + 0.125*adjusted
			}
		}
	}

	if !sampled {
		// RFC 9002's initial RTT, 333 ms.
		smoothed, variation = 333000, 333000/2
	}

	maxAckDelay := float64(transportParameter(c.ServerTransportParameters, tpMaxAckDelay, 25) * 1000)

	return smoothed + max(4*variation, 1000) + maxAckDelay
}

// sampleStall is how long this process was stalled (stalls) within one of
// c's RTT samples, from the server's send at to the client's ACK at to, in
// µs since c's first datagram; 0 for a capture read from a file (no Start).
func sampleStall(page *capture.Page, c *quictrace.Conn, from, to int64) float64 {
	if page.Start.IsZero() || c.Start.IsZero() || to <= from {
		return 0
	}

	at := c.Start.Add(time.Duration(from) * time.Microsecond)

	return float64(stalls.stalled(at, at.Add(time.Duration(to-from)*time.Microsecond)).Microseconds())
}

// pnSpace is the packet number space of a packet type.
func pnSpace(typ string) string {
	if typ == quictrace.PacketInitial || typ == quictrace.PacketHandshake {
		return typ
	}

	return "application"
}

// pathMoveGaps pins a browser sample's connection whose move to a new path
// strayed from quic.loss.pathDegrading.afterPtos, keyed "<profile>/browser
// sample N: QUIC <host> (connection M)"; mimicry's moves are never pinned.
// A pinned connection that moves on time fails, so a pin cannot go stale.
var pathMoveGaps = map[string]string{
	"edge-157-windows/browser sample 3: QUIC www.h3-a.test (connection 1)":  "Edge on Windows moved this silenced connection 112.0 ms after its last request, 2.91 of its PTOs and 13.4 ms after its second probe, where samples 1 and 2 moved after 3.89 and 3.93 (h3gen's measure; afterPtos 4, as Chrome's and Edge on macOS): an early timer on Windows, not captured",
	"brave-157-macos/browser sample 1: QUIC www.h3-a.test (connection 1)":   "Brave moved this silenced connection 122.3 ms after its last request, 3.48 of its PTOs by this test's measure, after its second probe as every Brave sample did, where sample 3 moved after 3.72 (afterPtos 4, as Chrome's, Edge's and Brave on Linux; 3 would race the second probe): when its path-degrading timer fired, not captured",
	"brave-157-macos/browser sample 2: QUIC www.h3-a.test (connection 1)":   "as sample 1: 3.41 of its PTOs",
	"brave-157-windows/browser sample 3: QUIC www.h3-a.test (connection 1)": "as brave-157-macos's sample 1: Brave on Windows moved this silenced connection 3.29 of its PTOs after its last request by this test's measure, after its second probe, where samples 1 and 2 moved after 3.87 and 3.89",
}

// checkPathMoves holds every connection of page that moved path to
// quic.loss.pathDegrading.afterPtos: the move comes that many of its own
// PTOs after its last request, within half a PTO (h3gen's rounding). The PTO
// is measured from its probes, floored by tracePTO net of the stalls in its
// RTT samples, so the rule holds under load too. A browser sample's connection
// in pathMoveGaps, keyed by source, the profile whose capture it is (inherited
// or not), is let through.
func checkPathMoves(t *testing.T, p *profile.Spec, source, who string, page *capture.Page) {
	t.Helper()

	for i, c := range page.QUIC {
		m, ok := movePath(c, page)
		if !ok {
			continue
		}

		conn := fmt.Sprintf("%s: QUIC %s (connection %d)", who, c.Host, i+1)
		d := p.QUIC.Loss.PathDegrading

		switch {
		case d == nil || d.Action != profile.PathMigrate:
			t.Errorf("%s moved to a new path; the profile never migrates", conn)

			continue

		case m.probes == 0:
			t.Errorf("%s moved to a new path %.1f ms after its last request without a probe first", conn, float64(m.after)/1000)

			continue
		}

		ratio := float64(m.after) / m.probePTO
		report := fmt.Sprintf("%s moved to a new path %.1f ms after its last request: %.2f of its %.1f ms PTOs (%d probes; RFC 9002 on its trace's RTT samples: at least %.1f ms)", conn, float64(m.after)/1000, ratio, m.probePTO/1000, m.probes, m.rttPTO/1000)
		gap, pinned := pathMoveGaps[source+"/"+conn]
		late := math.Abs(ratio-float64(d.AfterPTOs)) > 0.5

		switch {
		case late && pinned && who != "mimicry":
			t.Logf("known gap: %s: %s", report, gap)
		case pinned && who != "mimicry":
			t.Errorf("%s; pathMoveGaps pins it, but it moved on time: remove the pin", report)
		case late:
			t.Errorf("%s; want %d", report, d.AfterPTOs)
		case m.probePTO < m.rttPTO-1000:
			t.Errorf("%s; its probes came sooner than its RTT allows", report)
		default:
			t.Log(report)
		}
	}
}

// compareEdge holds mimicry's page to every browser sample, the ClientHello
// and transport parameters of a connection retried after Version
// Negotiation to the browser's retries (Firefox's: another hello than its
// first flight's, tls.quic.versionNegotiation), each resumed connection's
// ClientHello to the browser's resumed ones (tls.quic.earlyDataBefore),
// mimicry's and every sample's moves to a new path to the profile's rule
// (checkPathMoves), and mimicry's held requests to requestsAfterConfirmed
// (checkHeldConfirmed). Times are not compared against samples captured
// over a network (Safari on an iPhone, its pages' driver set): the
// server's clock puts the phone's packets a path's delay late, which h3gen
// does not measure either (its ranges stay copied, decision 0051).
func compareEdge(t *testing.T, p *profile.Spec, source string, got *capture.Page, want []*capture.Page, skip func(string) bool) {
	t.Helper()

	// Chromium omits the token from some resumed connections (gaps.md):
	// there only those that resume nothing are compared.
	omitsTokens := platform.Engine(p.Browser, p.Platform) == "" && p.Browser != "firefox" && p.Browser != "safari"
	gf, gms, stalled := edgeFeatures(got, omitsTokens)
	refs := make([]features, 0, len(want))
	refMS := make([]map[string]int, 0, len(want))

	for _, w := range want {
		f, ms, _ := edgeFeatures(w, omitsTokens)

		refs = append(refs, f)
		refMS = append(refMS, ms)
	}

	compareFeatures(t, "edge", gf, refs, skip)

	if slices.ContainsFunc(want, func(w *capture.Page) bool {
		return w.Driver != ""
	}) {
		t.Logf("times not compared: the browser's samples were captured over a network (driver %s)", want[0].Driver)
	} else {
		compareTimes(t, gms, stalled, refMS, skip)
	}

	checkPathMoves(t, p, source, "mimicry", got)

	for i, w := range want {
		checkPathMoves(t, p, source, fmt.Sprintf("browser sample %d", i+1), w)
	}

	retries := make([]*quictrace.Conn, 0, len(want))
	for _, w := range want {
		retries = append(retries, vnRetries(w)...)
	}

	for _, c := range vnRetries(got) {
		t.Run("retry after Version Negotiation", func(t *testing.T) {
			if len(retries) == 0 {
				t.Fatal("the browser retried no connection after Version Negotiation")
			}

			compareHello(t, p, c, retries)
			compareFeatures(t, "transport parameters", paramFeatures(c), mapConns(retries, paramFeatures), skip)
		})
	}

	if len(retries) > 0 && len(vnRetries(got)) == 0 {
		t.Error("no connection retried after Version Negotiation; the browser retried")
	}

	// A resumed connection's hello (Safari resumes only on these pages):
	// each of mimicry's matches some resumed one of the browser's.
	resumed := make([]*quictrace.Conn, 0, len(want))
	for _, w := range want {
		resumed = append(resumed, resumedConns(w)...)
	}

	for _, c := range resumedConns(got) {
		t.Run("resumed hello", func(t *testing.T) {
			if len(resumed) == 0 {
				t.Fatal("the browser resumed no connection")
			}

			compareHello(t, p, c, resumed)
		})
	}

	checkHeldConfirmed(t, p, got)
}

// checkHeldConfirmed holds mimicry's requests held out of 0-RTT to
// http3.requestsAfterConfirmed: each one's stream reaches the server after
// the server's answer to the client's Finished (its first datagram after
// the Finished arrived: ACK and HANDSHAKE_DONE), as h3gen reads the
// browser's.
func checkHeldConfirmed(t *testing.T, p *profile.Spec, got *capture.Page) {
	t.Helper()

	h := p.HTTP3
	if !h.RequestsAfterConfirmed || h.EarlyData == nil {
		return
	}

	for _, c := range got.QUIC {
		if !c.EarlyData || c.H3 == nil {
			continue
		}

		finished, _ := c.FinishedDatagram()
		starts := c.StreamStarts()

		for _, r := range c.H3.Requests {
			s, ok := starts[r.Stream]
			if !ok || s.PacketType != quictrace.Packet1RTT || slices.Contains(h.EarlyData.Methods, r.Method) {
				continue
			}

			if !afterConfirmation(c, finished, s.Datagram) {
				t.Errorf("%s on QUIC %s left before the handshake was confirmed (requestsAfterConfirmed)", r.Path, c.Host)
			}
		}
	}
}

// afterConfirmation reports whether c's client datagram sent arrived
// after the server answered its Finished (datagram finished): after the
// server's first datagram sent once the Finished had arrived.
func afterConfirmation(c *quictrace.Conn, finished, sent int) bool {
	if finished < 0 || sent >= len(c.Datagrams) {
		return false
	}

	at := c.Datagrams[finished].Micros
	for _, d := range c.Server {
		if d.Micros > at {
			return c.Datagrams[sent].Micros > d.Micros
		}
	}

	return false
}
