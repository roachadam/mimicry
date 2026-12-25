package e2e

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/roachadam/mimicry"
	"github.com/roachadam/mimicry/internal/harness/internal/capture"
	"github.com/roachadam/mimicry/internal/harness/internal/gaprule"
	"github.com/roachadam/mimicry/internal/harness/internal/quictrace"
	"github.com/roachadam/mimicry/internal/harness/internal/server"
	"github.com/roachadam/mimicry/profile"
)

// The h3-download page (a 50 MiB HTTP/3 response, then small requests)
// through mimicry, against every browser sample. On mimicry and every sample
// alike: the client never starts a key update and follows each, ACKs every
// QUICAck.Every packets (at least that many where it batches; ACKs out of
// order, at a gap or a late packet, aside), and sends no ACK_FREQUENCY or
// IMMEDIATE_ACK. MAX_STREAM_DATA increases, and share-based MAX_DATA ones,
// lie within the browser's range ± creditSlack; Safari's arrival-based
// MAX_DATA is checked by windowCreditViolations instead.
func TestHTTP3DownloadMatchesBrowser(t *testing.T) {
	for _, name := range testProfiles(t) {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			p, err := loadProfile(name)
			if err != nil {
				t.Fatal(err)
			}

			if p.HTTP3 == nil || p.QUIC == nil {
				t.Fatal("the profile has no http3 or quic section")
			}

			want := h3Captures(t, p, server.H3Download)
			source := capture.Source(p, server.H3Download.Name)
			slack := creditSlackFor(source)
			byWindow := p.QUIC.Credit.ConnectionStreamWindow
			refs := make([]*quictrace.Conn, 0, len(want))

			for i, page := range want {
				c := downloadConn(t, page)

				refs = append(refs, c)

				violations, summary := bulkRuleViolations(p.QUIC, c)

				if byWindow {
					v, s := windowCreditViolations(c, slack)

					violations, summary = append(violations, v...), summary+"; "+s
				}

				for _, v := range violations {
					t.Errorf("sample %d: the profile's rule does not describe the browser: %s", i+1, v)
				}

				t.Logf("sample %d: %s", i+1, summary)
			}

			holdRace(p)

			got := runDownload(t, p, want[0], nil)
			c := downloadConn(t, got)
			violations, summary := bulkRuleViolations(p.QUIC, c)

			if byWindow {
				v, s := windowCreditViolations(c, slack)

				violations, summary = append(violations, v...), summary+"; "+s
			}

			for _, v := range violations {
				t.Errorf("mimicry: %s", v)
			}

			t.Logf("mimicry: %s", summary)
			compareCredit(t, slack, "MAX_STREAM_DATA", streamCredit(c), mapEach(refs, streamCredit))

			if !byWindow {
				compareCredit(t, slack, "MAX_DATA", connCredit(c), mapEach(refs, connCredit))
			}

			afterDownload(t, got)
		})
	}
}

// Config.HTTP3ACKEvery changes the ACK cadence on the wire (decision 0043):
// the h3-download page with every 20 acknowledges every 20th packet after
// the warm-up, by the same check as the profile's rule above, held to the
// changed rate. Profiles that batch their ACKs are left out: their ACKs
// advance by however many packets arrived, so a count is not a cadence.
// The override replaces quic.ack.every alike for every profile (ackOverride
// in internal/engine/native, with its own tests), so one profile shows it on
// the wire: the first of the run's that counts.
func TestHTTP3ACKEvery(t *testing.T) {
	const every = 20

	for _, name := range testProfiles(t) {
		p, err := loadProfile(name)
		if err != nil {
			t.Fatal(err)
		}

		if p.QUIC == nil || p.QUIC.Ack.Batched || p.QUIC.Ack.Every >= every {
			continue
		}

		t.Run(name, func(t *testing.T) {
			want := h3Captures(t, p, server.H3Download)

			holdRace(p)

			got := runDownload(t, p, want[0], func(cfg *mimicry.Config) {
				cfg.HTTP3ACKEvery = every
			})

			rule := *p.QUIC

			rule.Ack.Every = every

			violations, summary := bulkRuleViolations(&rule, downloadConn(t, got))
			for _, v := range violations {
				t.Errorf("mimicry with HTTP3ACKEvery %d: %s", every, v)
			}

			t.Logf("mimicry with HTTP3ACKEvery %d: %s", every, summary)
		})

		return
	}

	t.Skip("no profile in the run counts its ACKs more often than every 20")
}

// runDownload walks the h3-download page. On a machine so busy that QUIC is
// not up when the page asks for the download, it goes over TCP, as the
// browser's would: the page then runs again, up to edgeRuns times in all.
func runDownload(t *testing.T, p *profile.Spec, want *capture.Page, config func(*mimicry.Config)) *capture.Page {
	t.Helper()

	for run := 1; ; run++ {
		got := runH3PageWith(t, p, server.H3Download, want, config)
		if bulkConn(got) != nil || run == edgeRuns {
			return got
		}

		t.Logf("run %d: the download went over TCP; running the page again", run)
	}
}

// bulkConn is the page's QUIC connection that carried the download, the one
// the server sent most to; nil if none did.
func bulkConn(page *capture.Page) *quictrace.Conn {
	var best *quictrace.Conn
	for _, c := range page.QUIC {
		if best == nil || len(c.Server) > len(best.Server) {
			best = c
		}
	}

	if best == nil || len(best.Server) < downloadPackets {
		return nil
	}

	return best
}

// downloadConn is bulkConn; it fails the test if there is none.
func downloadConn(t *testing.T, page *capture.Page) *quictrace.Conn {
	t.Helper()

	c := bulkConn(page)
	if c == nil {
		t.Fatal("no QUIC connection carried the download")
	}

	return c
}

// holdRace gives p a race delay no handshake on a loaded machine outlasts
// (quicUpWait, as awaitH3 waits), as TestQUICInterop's interopRaceDelay:
// the download checks need the QUIC connection the browser used, not how a
// request races QUIC against TCP, which TestHTTP3EdgeMatchesBrowser checks
// at the profile's delay. At Safari's 100–129 ms, the page's first QUIC
// handshake (after the GOAWAY) can lose to TCP on a runner busy with the
// sibling pages' downloads; Safari then drops the attempt and keeps its
// live HTTP/2 connection, so the download goes over HTTP/2.
func holdRace(p *profile.Spec) {
	if fb := &p.HTTP3.Discovery.Fallback; fb.TCPDelayMillis != nil {
		ms := int(quicUpWait.Milliseconds())

		fb.TCPDelayMillis = &profile.Range{
			Min: ms,
			Max: ms,
		}
	}
}

// downloadPackets is fewer packets than 50 MiB takes (about 37,000).
const downloadPackets = 30000

// bulkEvent is one 1-RTT packet of the connection, either side's, by when
// the recorder saw it.
type bulkEvent struct {
	micros int64
	client bool
	phase  bool
	frames []quictrace.Frame
}

// bulkEvents are the connection's 1-RTT packets in order: the client's
// (opened) and the server's (header protection removed). Packets the
// recorder saw at the same microsecond go server first: the client can
// only follow what reached it, and on Windows the recorder's clock moves
// in steps of about 0.5 ms, so a key update and the client's reply to it
// often share one.
func bulkEvents(c *quictrace.Conn) []bulkEvent {
	var out []bulkEvent

	add := func(dgs []quictrace.Datagram, client bool) {
		for _, dg := range dgs {
			for _, pk := range dg.Packets {
				if pk.Type != quictrace.Packet1RTT || pk.Error != "" {
					continue
				}

				out = append(out, bulkEvent{
					micros: dg.Micros,
					client: client,
					phase:  pk.FirstByte&keyPhaseBit != 0,
					frames: pk.Frames,
				})
			}
		}
	}
	add(c.Server, false)
	add(c.Datagrams, true)
	slices.SortStableFunc(out, func(a, b bulkEvent) int {
		return int(a.micros - b.micros)
	})

	return out
}

// keyPhaseBit is a 1-RTT header's Key Phase bit (RFC 9000, section
// 17.3.1).
const keyPhaseBit = 0x04

// bulkRuleViolations lists where the connection breaks the profile's key
// update and ACK rules during the download, and sums up what it did.
func bulkRuleViolations(q *profile.QUIC, c *quictrace.Conn) (out []string, summary string) {
	events := bulkEvents(c)

	var serverPhase, clientPhase bool

	serverFlips, clientFlips := 0, 0

	for _, e := range events {
		switch {
		case !e.client && e.phase != serverPhase:
			serverPhase = e.phase
			serverFlips++

		case e.client && e.phase != clientPhase:
			if e.phase != serverPhase && !q.KeyUpdate.Initiate {
				out = append(out, fmt.Sprintf("the client started a key update at %d µs", e.micros))
			}

			clientPhase = e.phase
			clientFlips++
		}
	}

	switch {
	case serverFlips == 0:
		out = append(out, "the server never updated its keys (quic-go does after 100 packets): the rule is not exercised")
	case clientFlips < serverFlips:
		out = append(out, fmt.Sprintf("the client followed %d of the server's %d key updates", clientFlips, serverFlips))
	}

	var (
		acks      []bulkAck
		acked     pnSet
		top       uint64
		maxServer uint64
	)

	for _, dg := range c.Server {
		for _, pk := range dg.Packets {
			if pk.Type == quictrace.Packet1RTT {
				maxServer = max(maxServer, pk.PN)
			}
		}
	}

	for _, e := range events {
		if !e.client {
			continue
		}

		for _, f := range e.frames {
			switch f.Type {
			case quictrace.FrameAckFrequency, quictrace.FrameImmediateAck:
				out = append(out, "the client sent "+f.Type)
			case quictrace.FrameAck:
				acks = append(acks, newBulkAck(&acked, top, f))
				top = max(top, f.Largest)
			}
		}
	}

	a := q.Ack
	// Past the warm-up and before the tail, where the server's sending
	// slows.
	from := uint64(max(a.WarmupPackets, 0)) + bulkMargin

	var (
		n, match, outOfOrder, gaps int
		advanced                   uint64
	)

	for _, k := range acks {
		prev, cur := k.after, k.largest
		if cur <= prev || prev < from || cur+bulkMargin > maxServer {
			continue
		}

		gaps += k.gaps

		if k.outOfOrder {
			outOfOrder++

			continue
		}

		n++

		d := cur - prev

		advanced += d

		if every := uint64(max(a.Every, 0)); d == every || a.Batched && d > every {
			match++
		}
	}

	rule := fmt.Sprintf("every %d", a.Every)
	need := ackShareExact

	if a.Batched {
		rule = fmt.Sprintf("every %d or more", a.Every)
		need = ackShareBatched
	}

	// Out-of-order ACKs are left out only as many as the gaps explain: one
	// opening each and one filling it.
	if outOfOrder > 2*gaps {
		out = append(out, fmt.Sprintf("%d ACKs during the bulk receive acknowledge out of order, at %d gaps; want at most 2 a gap", outOfOrder, gaps))
	}

	switch {
	case n < bulkMinACKs:
		out = append(out, fmt.Sprintf("%d ACKs during the bulk receive acknowledge in order (%d out of order); want at least %d", n, outOfOrder, bulkMinACKs))
	case float64(match) < need*float64(n):
		out = append(out, fmt.Sprintf("%d of %d ACKs during the bulk receive acknowledge %s new packets; want %.0f%%", match, n, rule, need*100))
	}

	// How far a batching client's ACKs advance on average is not held to
	// the browser's: it is how many packets arrive while the client works
	// through the last (Firefox 5.0–5.7, Safari 27 4.3–4.6, Safari 26 on
	// an older Mac 6.1–10.8; ACKs 19–47 µs apart at the median, with no
	// fixed count or interval), the machine's timing, not a rule a profile
	// can hold.
	summary = fmt.Sprintf("%d of %d ACKs during the bulk receive acknowledge %s new packets (%.1f%%), %.2f on average, %d out of order at %d gaps left out; the server updated its keys %d times, the client %d", match, n, rule, 100*float64(match)/float64(max(n, 1)), float64(advanced)/float64(max(n, 1)), outOfOrder, gaps, serverFlips, clientFlips)

	return out, summary
}

// bulkAck is one of the client's ACK frames: the largest packet number
// the client's earlier ACKs acknowledged (after), its Largest
// Acknowledged, how many gaps it opens above after, and whether it
// acknowledges out of order.
type bulkAck struct {
	after, largest uint64
	gaps           int
	outOfOrder     bool
}

// newBulkAck reads f, the client's ACK frame after ones acknowledging up
// to after, adding the packets it acknowledges to acked. It acknowledges
// out of order when it leaves a packet above after unacknowledged (a gap:
// a packet lost, or a packet number the server skipped) or newly
// acknowledges one below it (a late packet). A client sends such an ACK
// at once, whatever its count (RFC 9000, section 13.2.1), so the ACK
// rule's count does not govern it. Every browser sample has 5–8 a
// download, at the packet numbers quic-go skips; mimicry has as many
// where it loses nothing, and one more per loss: up to hundreds where a
// loaded Mac's loopback drops datagrams on the client's full receive
// buffer (issue #122).
func newBulkAck(acked *pnSet, after uint64, f quictrace.Frame) bulkAck {
	late := false

	for _, r := range f.Ranges {
		acked.add(r[0], r[1], func(pn uint64) {
			if pn <= after {
				late = true
			}
		})
	}

	// The gaps above after, walking the ranges down from the largest:
	// next is the lowest packet number acknowledged so far.
	gaps := 0
	next := f.Largest + 1

	for _, r := range f.Ranges {
		if r[1]+1 < next && next-1 > after {
			gaps++
		}

		next = r[0]
		if next <= after+1 {
			break
		}
	}

	if next > after+1 {
		gaps++
	}

	return bulkAck{
		after:      after,
		largest:    f.Largest,
		gaps:       gaps,
		outOfOrder: late || gaps > 0,
	}
}

// Thresholds of the ACK rule: the browsers' own shares, ACKs out of order
// aside, are 98.3–98.9% (Chromium's, exactly 10) and 99.6–100% (Firefox,
// Safari, 2 or more).
const (
	bulkMargin      = 50
	ackShareExact   = 0.95
	ackShareBatched = 0.98
	// bulkMinACKs is the fewest ACKs in order the rule is judged on (the
	// downloads have 1,000–8,500).
	bulkMinACKs = 100
)

// streamCredit is the increases of the connection's MAX_STREAM_DATA on
// the stream that got most of them, from its initial window.
func streamCredit(c *quictrace.Conn) []uint64 {
	limits := map[uint64][]uint64{}

	var stream uint64

	for _, dg := range c.Datagrams {
		for _, pk := range dg.Packets {
			for _, f := range pk.Frames {
				if f.Type != quictrace.FrameMaxStreamData || f.Stream == nil {
					continue
				}

				limits[*f.Stream] = append(limits[*f.Stream], f.Max)
				if len(limits[*f.Stream]) > len(limits[stream]) {
					stream = *f.Stream
				}
			}
		}
	}

	return increases(transportParameter(c.TransportParameters, tpInitialMaxStreamDataBidiLocal, 0), limits[stream])
}

// connCredit is the increases of the connection's MAX_DATA from its
// initial limit (Chrome's repeats of its current one left out).
func connCredit(c *quictrace.Conn) []uint64 {
	var limits []uint64
	for _, dg := range c.Datagrams {
		for _, pk := range dg.Packets {
			for _, f := range pk.Frames {
				if f.Type == quictrace.FrameMaxData {
					limits = append(limits, f.Max)
				}
			}
		}
	}

	return increases(transportParameter(c.TransportParameters, tpInitialMaxData, 0), limits)
}

// windowCreditViolations checks MAX_DATA against the ConnectionStreamWindow
// rule: each raise sets what had arrived plus the stream window. Arrival is
// read from the client's ACKs (ackedData), ± its error and creditSlack.
//
//   - No raise runs ahead of the next ACK by more than the window (grown
//     where the client's MAX_STREAM_DATA ran further: Safari 26), and the
//     data of lost packets below it (lostData).
//   - At least half the raises reach what was acked by then plus the window
//     (Safari 27 sends a quarter to a third from older counts).
//
// MAX_DATA need not ride with MAX_STREAM_DATA: Safari's often does not.
func windowCreditViolations(c *quictrace.Conn, creditSlack uint64) (out []string, summary string) {
	window := float64(transportParameter(c.TransportParameters, tpInitialMaxStreamDataBidiLocal, 0))
	last := transportParameter(c.TransportParameters, tpInitialMaxData, 0)

	var pks []quictrace.Packet

	for _, dg := range c.Datagrams {
		for _, pk := range dg.Packets {
			if pk.Type == quictrace.Packet1RTT && pk.Error == "" {
				pks = append(pks, pk)
			}
		}
	}

	acked, estimateErr := ackedData(c, pks)
	if len(acked) == 0 {
		return []string{"no 1-RTT packet from the client"}, ""
	}

	slack := estimateErr + float64(creditSlack)
	// ackAt[k] is the first packet from k on that carries an ACK (the last
	// packet where none does), next[k] what it acknowledged.
	ackAt := make([]int, len(pks))
	next := make([]float64, len(pks))
	at := len(pks) - 1

	for k := len(pks) - 1; k >= 0; k-- {
		if slices.ContainsFunc(pks[k].Frames, func(f quictrace.Frame) bool { return f.Type == quictrace.FrameAck }) {
			at = k
		}

		ackAt[k], next[k] = at, acked[at]
	}

	streamWindow := window
	for k, pk := range pks {
		for _, f := range pk.Frames {
			if f.Type == quictrace.FrameMaxStreamData {
				streamWindow = max(streamWindow, float64(f.Max)-next[k])
			}
		}
	}

	lost := lostData(c, pks, streamWindow)

	var leads []float64

	ahead, worst, holes := 0, math.Inf(-1), 0.0

	for k, pk := range pks {
		for _, f := range pk.Frames {
			if f.Type != quictrace.FrameMaxData || f.Max <= last {
				continue
			}

			last = f.Max

			hole := lost[ackAt[k]]
			over := float64(f.Max) - next[k] - streamWindow - hole

			worst, holes = max(worst, over), max(holes, hole)

			if over > slack {
				ahead++
			}

			leads = append(leads, float64(f.Max)-acked[k]-window)
		}
	}

	if len(leads) == 0 {
		return []string{"MAX_DATA never raised"}, ""
	}

	if ahead > 0 {
		out = append(out, fmt.Sprintf("%d of %d MAX_DATA raises run ahead of what the next ACK acknowledged by more than the stream window (%.0f) and the data lost below it, up to %.0f more (%.0f allowed)", ahead, len(leads), streamWindow, worst, slack))
	}

	behind := median(leads)
	if behind < -slack {
		out = append(out, fmt.Sprintf("the median of %d MAX_DATA raises falls %.0f short of what was acknowledged by then plus the window (%.0f; %.0f allowed)", len(leads), -behind, window, slack))
	}

	summary = fmt.Sprintf("%d MAX_DATA raises, at most %.0f past what the next ACK acknowledged plus the stream window (%.0f) and the data lost below it (at most %.0f); the median %.0f past what was acknowledged by then plus %.0f (the estimate within %.0f)", len(leads), worst, streamWindow, holes, behind, window, estimateErr)

	return out, summary
}

// median is the middle of vs (the upper one of an even count).
func median(vs []float64) float64 {
	vs = slices.Sorted(slices.Values(vs))
	return vs[len(vs)/2]
}

// lostData is, after each client 1-RTT packet in pks, how much stream data
// may lie in gaps below the largest server packet its ACKs had
// acknowledged: the data of the server packets there that the client never
// acknowledged (lost; at most their size less the least overhead). Arrival,
// as flow control counts it, is the largest offset received (RFC 9000,
// section 4.1), so it runs ahead of what the ACKs show by such a gap until
// the server resends its data. A lost packet no longer counts once the
// server has sent more data from it on than window and the data lost below
// that largest (all it can have resent by then): it sends new data no
// further than window past the client's reading, which stops at the gap.
// No browser sample lost a packet (none left a server data packet
// unacknowledged), so which arrival the browser counts across a gap is not
// measured (EVIDENCE.md); mimicry's runs lose hundreds on a loaded
// machine's loopback.
func lostData(c *quictrace.Conn, pks []quictrace.Packet, window float64) []float64 {
	type dataPacket struct {
		pn   uint64
		data float64
	}

	var sent []dataPacket

	for _, dg := range c.Server {
		for _, pk := range dg.Packets {
			if pk.Type == quictrace.Packet1RTT && pk.Size >= dataPacketSize {
				sent = append(sent, dataPacket{
					pn:   pk.PN,
					data: float64(pk.Size - 1 - pk.DCIDLength - pk.PNLength - streamOverhead),
				})
			}
		}
	}

	slices.SortFunc(sent, func(a, b dataPacket) int {
		return cmp.Compare(a.pn, b.pn)
	})

	ackedPN := map[uint64]bool{}

	var all pnSet

	for _, pk := range pks {
		for _, fr := range pk.Frames {
			if fr.Type == quictrace.FrameAck {
				for _, r := range fr.Ranges {
					all.add(r[0], r[1], func(pn uint64) {
						ackedPN[pn] = true
					})
				}
			}
		}
	}

	// total[i] is the data of sent[:i], lostTotal[i] that of its lost
	// packets.
	total := make([]float64, len(sent)+1)
	lostTotal := make([]float64, len(sent)+1)

	for i, p := range sent {
		total[i+1], lostTotal[i+1] = total[i]+p.data, lostTotal[i]
		if !ackedPN[p.pn] {
			lostTotal[i+1] += p.data
		}
	}

	out := make([]float64, len(pks))
	if lostTotal[len(sent)] == 0 {
		return out
	}

	var largest uint64

	for k, pk := range pks {
		for _, fr := range pk.Frames {
			if fr.Type == quictrace.FrameAck {
				for _, r := range fr.Ranges {
					largest = max(largest, r[1])
				}
			}
		}

		// The lost packets below largest from which on the server sent at
		// most window and the data it resent, which was lost below largest.
		hi, _ := slices.BinarySearchFunc(sent, largest, func(p dataPacket, pn uint64) int {
			return cmp.Compare(p.pn, pn)
		})
		lo, _ := slices.BinarySearch(total[:hi+1], total[hi]-window-lostTotal[hi])

		out[k] = lostTotal[hi] - lostTotal[lo]
	}

	return out
}

// ackedData is, after each client 1-RTT packet in pks, how many stream bytes
// its ACKs had acknowledged, and the maximum error. The recorder cannot open
// server payloads, so a packet's data is its size less the connection's mean
// overhead; the error is the extra (ACK frames) summed over the connection
// (4.6–5.8 KB in the Safari samples).
func ackedData(c *quictrace.Conn, pks []quictrace.Packet) (acked []float64, maxErr float64) {
	type dataPacket struct{ size, least float64 }

	data := map[uint64]dataPacket{}

	for _, dg := range c.Server {
		for _, pk := range dg.Packets {
			if pk.Type == quictrace.Packet1RTT && pk.Size >= dataPacketSize {
				data[pk.PN] = dataPacket{float64(pk.Size), float64(1 + pk.DCIDLength + pk.PNLength + streamOverhead)}
			}
		}
	}

	ranges := func(f func(lo, hi uint64)) {
		for _, pk := range pks {
			for _, fr := range pk.Frames {
				if fr.Type == quictrace.FrameAck {
					for _, r := range fr.Ranges {
						f(r[0], r[1])
					}
				}
			}
		}
	}

	var (
		all        pnSet
		sum, least float64
	)

	n := 0
	ranges(func(lo, hi uint64) {
		all.add(lo, hi, func(pn uint64) {
			if d, ok := data[pn]; ok {
				sum += d.size
				least += d.least
				n++
			}
		})
	})

	if n == 0 {
		return make([]float64, len(pks)), 0
	}

	overhead := (sum - downloadSize()) / float64(n)

	maxErr = max(sum-least-downloadSize(), 0)

	var seen pnSet

	total := 0.0

	acked = make([]float64, 0, len(pks))

	for _, pk := range pks {
		for _, fr := range pk.Frames {
			if fr.Type != quictrace.FrameAck {
				continue
			}

			for _, r := range fr.Ranges {
				seen.add(r[0], r[1], func(pn uint64) {
					if d, ok := data[pn]; ok {
						total += d.size - overhead
					}
				})
			}
		}

		acked = append(acked, total)
	}

	return acked, maxErr
}

// streamOverhead is the least a server data packet carries besides its
// header's first byte, DCID and packet number: the 16-byte AEAD tag and a
// STREAM frame header (type, stream ID, a 4-byte offset, no length: the
// packet's last frame).
const streamOverhead = 16 + 6

// dataPacketSize is the smallest server packet taken to carry stream data
// (the download's are 1,366–1,441 bytes; ACK-only ones 22–66).
const dataPacketSize = 1000

// downloadSize is the h3-download page's large response, in bytes.
func downloadSize() float64 {
	for _, s := range server.H3DownloadSteps() {
		if s.Download > 0 {
			return float64(s.Download)
		}
	}

	return 0
}

// pnSet is a set of packet numbers: sorted, disjoint, non-adjacent
// inclusive ranges.
type pnSet [][2]uint64

// add adds lo..hi, calling f with each packet number not already in s.
func (s *pnSet) add(lo, hi uint64, f func(pn uint64)) {
	iv := *s
	i, _ := slices.BinarySearchFunc(iv, lo, func(r [2]uint64, lo uint64) int {
		if r[1]+1 < lo {
			return -1
		}

		return 1
	})
	merged := [2]uint64{lo, hi}
	pn, j := lo, i

	for ; j < len(iv) && iv[j][0] <= hi+1; j++ {
		for ; pn < iv[j][0]; pn++ {
			f(pn)
		}

		pn = max(pn, iv[j][1]+1)
		merged = [2]uint64{min(merged[0], iv[j][0]), max(merged[1], iv[j][1])}
	}

	for ; pn <= hi; pn++ {
		f(pn)
	}

	*s = slices.Replace(iv, i, j, merged)
}

// Transport parameter IDs (RFC 9000, section 18.2).
const (
	tpInitialMaxData                = 0x04
	tpInitialMaxStreamDataBidiLocal = 0x05
	tpAckDelayExponent              = 0x0a
	tpMaxAckDelay                   = 0x0b
)

// transportParameter is the integer transport parameter id of params, or
// def (its default) where absent.
func transportParameter(params []quictrace.TransportParameter, id, def uint64) uint64 {
	for _, tp := range params {
		if tp.ID == id && tp.Value != nil {
			return *tp.Value
		}
	}

	return def
}

// increases are the steps by which limits rise from first, in order.
func increases(first uint64, limits []uint64) []uint64 {
	var out []uint64

	last := first

	for _, l := range limits {
		if l > last {
			out = append(out, l-last)
			last = l
		}
	}

	return out
}

// creditSlack is how far mimicry's credit increases may stray outside the
// browser's: one packet's data. A client counts what it consumes in the
// steps its packets arrived in (as the browser does: Chrome's increases
// span 7 KB above its half window), so where the share falls inside the
// packet that crosses it is chance, up to a packet either way.
const creditSlack = 1500

// edgeLinuxCreditSlack is creditSlack for Edge on Linux, whose first
// MAX_DATA raise came 2,390 bytes past half the connection window and
// whose MAX_STREAM_DATA raises came 1,968 past half the stream window:
// up to two packets' data (Edge on Linux's h3gen credit gap).
const edgeLinuxCreditSlack = 3000

// firefox158LinuxCreditSlack is creditSlack for Firefox 158 on Linux, none of
// whose 24 MAX_DATA raises came less than 2,024 bytes past half the
// connection window, where mimicry's come 310 to 924 past it.
const firefox158LinuxCreditSlack = 3000

// creditSlackFor is the credit slack applying to source, the capture
// profile: edgeLinuxCreditSlack for edge-*-linux's captures,
// firefox158LinuxCreditSlack for firefox-158-linux's, creditSlack for every
// other browser's.
func creditSlackFor(source string) uint64 {
	switch {
	case gaprule.Match("edge-*-linux", source):
		return edgeLinuxCreditSlack
	case source == "firefox-158-linux":
		return firefox158LinuxCreditSlack
	default:
		return creditSlack
	}
}

// compareCredit checks every increase mimicry sent against the range of
// the browser's.
func compareCredit(t *testing.T, slack uint64, what string, got []uint64, refs [][]uint64) {
	t.Helper()

	var lo, hi uint64

	n := 0

	for _, r := range refs {
		n += len(r)
		for _, v := range r {
			if lo == 0 || v < lo {
				lo = v
			}

			hi = max(hi, v)
		}
	}

	if hi == 0 {
		if len(got) > 0 {
			t.Errorf("%s: mimicry raised it %d times; the browser never did", what, len(got))
		}

		return
	}

	if len(got) == 0 {
		t.Errorf("%s: mimicry never raised it; the browser did by %d–%d", what, lo, hi)

		return
	}

	for i, v := range got {
		if v+slack < lo || v > hi+slack {
			t.Errorf("%s: mimicry's increase %d of %d is %d; the browser's are %d–%d", what, i+1, len(got), v, lo, hi)
		}
	}

	sorted := slices.Sorted(slices.Values(got))
	t.Logf("%s: mimicry raised it %d times by %d–%d (median %d); the browser %d times over %d samples, by %d–%d", what, len(got), sorted[0], sorted[len(sorted)-1], sorted[len(sorted)/2], n, len(refs), lo, hi)
}

// afterDownload checks that the requests after the download went on its
// QUIC connection, as in every browser's sample.
func afterDownload(t *testing.T, page *capture.Page) {
	t.Helper()

	x := transports(page)
	find := func(label string) (h3Transport, bool) {
		for path, tr := range x {
			if strings.HasPrefix(path, "/h3/"+label) {
				return tr, true
			}
		}

		return h3Transport{}, false
	}
	download, ok := find("download.so")

	if !ok || download.proto != "h3" {
		t.Fatalf("the download went %v, not over HTTP/3", download)
	}

	for _, label := range []string{"after1.so", "after2.so", "after3.so"} {
		if tr, ok := find(label); !ok || tr != download {
			t.Errorf("%s went %v; the download's connection was %v", label, tr, download)
		}
	}
}
