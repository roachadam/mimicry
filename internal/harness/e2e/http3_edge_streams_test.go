package e2e

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/roachadam/mimicry/internal/harness/internal/capture"
	"github.com/roachadam/mimicry/internal/harness/internal/quictrace"
	"github.com/roachadam/mimicry/internal/harness/internal/server"
	"github.com/roachadam/mimicry/profile"
)

// resumedConns are page's QUIC connections that offered a session.
func resumedConns(page *capture.Page) []*quictrace.Conn {
	var out []*quictrace.Conn
	for _, c := range page.QUIC {
		if c.Resumed {
			out = append(out, c)
		}
	}

	return out
}

// compareBurstWaits holds the h3-streams-blocked page's bursts to the
// browser's without their order: each burst's delays (from the request
// made to its arrival) sorted, the k-th shortest of mimicry's to the range
// of the samples' k-th shortest. Which request of a burst waits is the
// replay's scheduling (h3ExtendedGapRules); how many wait and for how
// long is the server's stream limit against the client's queueing. The
// samples put two at 0–3 ms, two at 284–330 ms and two at 572–632 ms in
// every burst.
//
// A wait may lie edgeSlack outside the samples' range (net of this
// process's stalls, as compareTimes), and later by burstACKSlack per
// response it waited out: quic-go raises the limit once the client has
// acknowledged the responses, which a client holds back up to its ACK
// delay when both arrive in one packet (Chrome 26–30 ms; whether they do is
// the server's timing). A client opening all six at once, or waiting a
// MAX_STREAMS more, is 300 ms out.
func compareBurstWaits(t *testing.T, got *capture.Page, want []*capture.Page, skip func(string) bool) {
	t.Helper()

	bursts := streamsBlockedBursts()
	gms, stalled := burstWaits(got, bursts)
	refs := make([]map[string]int, 0, len(want))

	for _, w := range want {
		ms, _ := burstWaits(w, bursts)

		refs = append(refs, ms)
	}

	wave := int(server.H3BlockedDelay.Milliseconds())
	for _, k := range slices.Sorted(maps.Keys(refs[0])) {
		label := "edge " + k + " ms"
		lo, hi := refs[0][k], refs[0][k]

		for _, r := range refs {
			v, ok := r[k]
			if !ok {
				t.Fatalf("%s: a browser sample has none", label)
			}

			lo, hi = min(lo, v), max(hi, v)
		}

		g, ok := gms[k]
		slack := edgeSlack(hi)
		late := hi + slack + (lo+wave/2)/wave*burstACKSlack

		switch {
		case skip(label):
		case !ok:
			t.Errorf("%s: none, the browser's %d..%d", label, lo, hi)
		case g < lo-slack || g > late && g-stalled[k] > late:
			t.Errorf("%s: %d (%d of it with the process stalled), the browser's %d..%d (from %d to %d)", label, g, stalled[k], lo, hi, lo-slack, late)
		default:
			t.Logf("%s: %d (browser %d..%d)", label, g, lo, hi)
		}
	}
}

// burstACKSlack is how much later than the browser's a wait in an
// h3-streams-blocked burst may come per response it waited out: the most a
// client held back its ACK of the responses that freed a stream (Chrome,
// 26–30 ms).
const burstACKSlack = 30

// afterRTTRecord holds every profile with quic.ack.afterRtt to it, over
// all its edge pages together: the lone packets the server sent
// quictrace.LateMicros or more after mimicry's previous ACK reached it are
// acknowledged at once (quictrace.LoneACKs), as Firefox acknowledged every
// one in the edge captures (70 of 70 on macOS, 76 of 76 on Windows;
// h3gen). A page holds only 1–9 such packets, so the count is over the
// profile's pages, and at least one must occur, or the rule went
// unexercised. A stall under -race can lift mimicry's smoothed RTT past
// the gap and hold one (1 of 2 once in 6 runs), so at most 5% (at least
// one) may wait; without the rule none goes at once. The ones sent sooner
// are not compared: whether they wait depends on the RTT.
type afterRTTRecord struct {
	mu    sync.Mutex
	byID  map[string]*quictrace.LoneACKs
	pages map[string]int
}

// add counts got's lone packets for name, when its profile has the rule.
func (r *afterRTTRecord) add(name string, p *profile.Spec, got *capture.Page) {
	if !p.QUIC.Ack.AfterRTT {
		return
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if r.byID == nil {
		r.byID = map[string]*quictrace.LoneACKs{}
		r.pages = map[string]int{}
	}

	r.pages[name]++

	n := r.byID[name]
	if n == nil {
		n = &quictrace.LoneACKs{}
		r.byID[name] = n
	}

	for _, c := range got.QUIC {
		n.Add(c)
	}
}

// compare reports each profile's count against the browser's; planned is
// how many pages each profile runs.
func (r *afterRTTRecord) compare(t *testing.T, planned map[string]int) {
	t.Helper()

	r.mu.Lock()
	defer r.mu.Unlock()

	for name, n := range r.byID {
		held := n.Late - n.LateAtOnce
		allowed := max(1, n.Late/20)

		switch {
		case n.Late == 0 && r.pages[name] < planned[name]:
			t.Logf("%s: quic.ack.afterRtt: no lone packet after a quiet spell in the %d edge pages run (of %d); not compared", name, r.pages[name], planned[name])
		case n.Late == 0:
			t.Errorf("%s: quic.ack.afterRtt: no lone packet after a quiet spell in any edge page; the rule went unexercised", name)
		case held > allowed:
			t.Errorf("%s: quic.ack.afterRtt: %d of %d lone packets after a quiet spell acknowledged at once (at most %d may wait), the browser's every one", name, n.LateAtOnce, n.Late, allowed)
		default:
			t.Logf("%s: quic.ack.afterRtt: %d of %d lone packets after a quiet spell acknowledged at once", name, n.LateAtOnce, n.Late)
		}
	}
}

// compareStreamsBlockedWith holds the STREAMS_BLOCKED that mimicry's
// waiting requests sent with their streams to the samples' as sets, which
// also hold where the samples differ (compareFeatures compares the list
// whole where they agree): each one every sample sent last in its packet
// mimicry sends too ("with streams", the feature's own label), and each of
// mimicry's some sample's burst sent, at most as often ("beyond the
// browser's", kept when the first is pinned). A browser's waiting streams
// leave in one packet per raise, ending with the frame for the limit the
// raise ended at. Chrome sent that one after the last stream of each raise
// (6, 8, 12, 14) in every sample, and one after the first of the two in 9
// of 12 raises (5, 7, 11, 13: the limit of the raise's first MAX_STREAMS
// frame); mimicry's first comes as its waiting request opens its stream
// before or after its loop has read the second frame
// (profile.StreamsBlockedRaiseAlways).
//
// The second is compared by burst: the page's two bursts are the same
// requests against the same limit, so a frame is held to the samples'
// bursts by its place in its own (blockedWith.bursts), not to the raise
// it fell on. Which raises get Chrome's first-of-two is timing: Edge on
// macOS sent it in raises 1, 2 and 4 of its samples but never in raise 3
// (11 after 10, 0 of 3), which Brave, Chrome and Edge on Windows sent.
func compareStreamsBlockedWith(t *testing.T, got *capture.Page, want []*capture.Page, skip func(string) bool) {
	t.Helper()

	g := streamsBlockedWithPackets(got)
	every, most := map[string]map[string]bool{}, map[string]map[string]int{}

	for i, w := range want {
		sample := streamsBlockedWithPackets(w)
		for host, b := range sample {
			if most[host] == nil {
				most[host] = map[string]int{}
			}

			for _, burst := range b.bursts {
				for s, n := range burst {
					most[host][s] = max(most[host][s], n)
				}
			}
		}

		for host := range every {
			maps.DeleteFunc(every[host], func(s string, _ bool) bool {
				return sample[host] == nil || sample[host].last[s] == 0
			})
		}

		if i == 0 {
			for host, b := range sample {
				every[host] = map[string]bool{}
				for s := range b.last {
					every[host][s] = true
				}
			}
		}
	}

	hosts := slices.Sorted(maps.Keys(g))
	for h := range most {
		if !slices.Contains(hosts, h) {
			hosts = append(hosts, h)
		}
	}

	for _, host := range hosts {
		b := g[host]
		if b == nil {
			b = &blockedWith{}
		}

		var missing, beyond []string

		for _, s := range slices.Sorted(maps.Keys(every[host])) {
			if b.all[s] == 0 {
				missing = append(missing, fmt.Sprintf("no %s, which every browser sample sent last in its packet", s))
			}
		}

		for _, waited := range slices.Sorted(maps.Keys(b.bursts)) {
			burst := b.bursts[waited]
			for _, s := range slices.Sorted(maps.Keys(burst)) {
				if burst[s] > most[host][s] {
					beyond = append(beyond, fmt.Sprintf("%s (W %d) %d times, the browser's at most %d in a burst", s, waited, burst[s], most[host][s]))
				}
			}
		}

		label := "edge QUIC " + host + " STREAMS_BLOCKED with streams"
		mine := strings.Join(slices.Sorted(maps.Keys(b.all)), ", ")

		for l, diffs := range map[string][]string{
			label:                            missing,
			label + ", beyond the browser's": beyond,
		} {
			if len(diffs) > 0 && !skip(l) {
				t.Errorf("%s: %s (mimicry's: %s)", l, strings.Join(diffs, "; "), mine)
			}
		}

		t.Logf("%s: %s", label, mine)
	}
}

// blockedWith is the STREAMS_BLOCKED one host's requests sent with their
// streams (streamsBlockedWith).
type blockedWith struct {
	// all counts each frame, last those last in their packet.
	all, last map[string]int
	// bursts counts them by the burst they were sent in, keyed by the
	// limit its requests waited at: the highest a frame sent alone carried
	// (a request made at the limit), up to the frame's own (0 for none).
	// Each is described relative to that limit, W: "bidi W+2 after stream
	// W+1".
	bursts map[uint64]map[string]int
}

// streamsBlockedWithPackets is the STREAMS_BLOCKED that page's requests
// sent with their streams, by host.
func streamsBlockedWithPackets(page *capture.Page) map[string]*blockedWith {
	out := map[string]*blockedWith{}

	for host, conns := range viewEdge(page).quic {
		// The limits sent alone, by frame type.
		alone := map[uint64][]uint64{}

		for _, c := range conns {
			for _, d := range c.Datagrams {
				for _, pk := range d.Packets {
					for i, fr := range pk.Frames {
						if fr.Type != quictrace.FrameStreamsBlocked {
							continue
						}

						if _, with := streamsBlockedWith(pk.Frames, i, 0); !with {
							alone[fr.Code] = append(alone[fr.Code], fr.Max)
						}
					}
				}
			}
		}

		for _, c := range conns {
			for _, d := range c.Datagrams {
				for _, pk := range d.Packets {
					end := ""

					for i, fr := range pk.Frames {
						if fr.Type != quictrace.FrameStreamsBlocked {
							continue
						}

						w, ok := streamsBlockedWith(pk.Frames, i, 0)
						if !ok {
							continue
						}

						var waited uint64
						for _, l := range alone[fr.Code] {
							if l <= fr.Max {
								waited = max(waited, l)
							}
						}

						b := out[host]
						if b == nil {
							b = &blockedWith{
								all:    map[string]int{},
								last:   map[string]int{},
								bursts: map[uint64]map[string]int{},
							}
							out[host] = b
						}

						if b.bursts[waited] == nil {
							b.bursts[waited] = map[string]int{}
						}

						rel, _ := streamsBlockedWith(pk.Frames, i, waited)
						b.bursts[waited][rel]++

						b.all[w]++

						end = w
					}

					if end != "" {
						out[host].last[end]++
					}
				}
			}
		}
	}

	return out
}

// streamsBlockedBursts are the h3-streams-blocked page's bursts, each its
// requests' paths: a step whose response is held back starts one when it
// has a pause, and the held-back steps after it without one join it.
func streamsBlockedBursts() map[string][]string {
	bursts := map[string][]string{}

	var name string
	for _, st := range server.H3StreamsBlockedSteps() {
		if st.Delay == 0 {
			continue
		}

		if st.PauseMillis > 0 {
			name = fmt.Sprintf("burst %d", len(bursts)+1)
		}

		bursts[name] = append(bursts[name], st.Path())
	}

	return bursts
}

// burstWaits are page's delays of each burst's requests, sorted: "burst 1
// wait 1" the shortest. stalled is how long this process was stalled
// within each (0 for the browser's).
func burstWaits(page *capture.Page, bursts map[string][]string) (ms, stalled map[string]int) {
	_, delays, stalls := edgeFeatures(page, false)

	ms, stalled = map[string]int{}, map[string]int{}

	type wait struct {
		ms, stalled int
	}

	for name, paths := range bursts {
		var waits []wait
		for _, path := range paths {
			k := "request " + path + " delay"
			if d, ok := delays[k]; ok {
				waits = append(waits, wait{
					ms:      d,
					stalled: stalls[k],
				})
			}
		}

		slices.SortFunc(waits, func(a, b wait) int {
			return a.ms - b.ms
		})

		for i, w := range waits {
			k := fmt.Sprintf("%s wait %d", name, i+1)

			ms[k], stalled[k] = w.ms, w.stalled
		}
	}

	return ms, stalled
}

// vnRetries are page's QUIC connections that follow one the server
// answered with Version Negotiation, to the same host.
func vnRetries(page *capture.Page) []*quictrace.Conn {
	var out []*quictrace.Conn
	for i, c := range page.QUIC {
		if i > 0 && page.QUIC[i-1].Host == c.Host && outcome(page.QUIC[i-1]) == "version negotiation" && c.Version != page.QUIC[i-1].Version {
			out = append(out, c)
		}
	}

	return out
}

// compareTimes holds each of got's times to the refs' range widened by
// edgeSlack: present where every ref has it, absent where none does. A
// stall only lengthens a time, so one above the range passes if it is in
// range less the time this process was stalled within it (stalled), and
// one below never does.
func compareTimes(t *testing.T, got, stalled map[string]int, refs []map[string]int, skip func(string) bool) {
	t.Helper()

	keys := map[string]bool{}
	for k := range got {
		keys[k] = true
	}

	for _, r := range refs {
		for k := range r {
			keys[k] = true
		}
	}

	for _, k := range slices.Sorted(maps.Keys(keys)) {
		lo, hi, in := 0, 0, 0
		for _, r := range refs {
			v, ok := r[k]
			if !ok {
				continue
			}

			if in == 0 || v < lo {
				lo = v
			}

			if in == 0 || v > hi {
				hi = v
			}

			in++
		}

		g, ok := got[k]
		slack := edgeSlack(hi)
		label := "edge " + k + " ms"
		under := ok && g < lo-slack
		over := ok && g > hi+slack && g-stalled[k] > hi+slack

		switch {
		case (in == 0 || !ok && in == len(refs) || under || over) && skip(label):
		case in == 0:
			t.Errorf("%s: %d, the browser has none", label, g)
		case !ok && in == len(refs):
			t.Errorf("%s: none, the browser's %d..%d", label, lo, hi)
		case under || over:
			t.Errorf("%s: %d (%d of it with the process stalled), the browser's %d..%d (± %d)", label, g, stalled[k], lo, hi, slack)
		case ok && g > hi+slack:
			t.Logf("%s: %d, %d of it with the process stalled (browser %d..%d)", label, g, stalled[k], lo, hi)
		case ok:
			t.Logf("%s: %d (browser %d..%d)", label, g, lo, hi)
		}
	}
}
