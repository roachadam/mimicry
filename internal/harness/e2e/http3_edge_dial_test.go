package e2e

import (
	"maps"
	"math"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/roachadam/mimicry/internal/harness/internal/capture"
	"github.com/roachadam/mimicry/internal/harness/internal/h2trace"
	"github.com/roachadam/mimicry/profile"
)

// dialClock is the browsers' dial delays' resolution, as h3gen reads them
// (dialClockMillis): the ?t= clock's rounding. dialWindow bounds how long
// after its trigger a dial was the trigger's (h3gen's dialWindowMillis);
// a later one followed something else (a reconnection).
const (
	dialClock  = 3
	dialWindow = 50
)

// checkDialDelays holds mimicry's QUIC dials to the profile's dial delays
// (http3.discovery.dialDelayMs, resumedDialDelayMs), each measured from
// the request to its host that triggered it, net of this process's
// stalls where an upper bound is held. With Config.BrowserDialDelay
// (browser): none starts sooner than the samples' least delay less the
// issue time's rounding (triggerSlack); their median, given 5, no sooner
// than the samples' median less triggerSlack; and some starts more than
// dialClock after its trigger, once the page has enough dials that none
// doing so would be a 1-in-10,000 draw from the samples. By default: the
// dials start at once, their median no more than dialClock +
// triggerSlack after the trigger, which tells a delay whose samples'
// median lies beyond that (Safari's) from none. The race detector slows
// mimicry's own dial setup (its hello and keys) by 5–12 ms, about the
// browsers' delay, so under it the default goes unchecked here; the
// modes' difference (dialRecord, from the delays returned) holds both
// with or without it.
func checkDialDelays(t *testing.T, p *profile.Spec, got *capture.Page, browser bool) [2][]int64 {
	t.Helper()

	d := p.HTTP3.Discovery
	v := viewEdge(got)
	samples := [2][]int{d.DialDelayMillis, d.ResumedDialDelayMillis}

	// Per kind (fresh, resumed): each dial's delay, raw and net of stalls.
	var raw, net [2][]int64

	for host, conns := range v.quic {
		for i, c := range conns {
			kind := 0
			if c.Resumed {
				kind = 1
			}

			s := samples[kind]

			tr := v.trigger(c.Millis)
			if len(s) == 0 || tr == nil || tr.delay < 0 || !slices.ContainsFunc(tr.sent, func(s string) bool {
				return strings.Contains(s, " "+host+" ")
			}) || slices.ContainsFunc(v.tcp[host], func(tcp *h2trace.Trace) bool {
				// TCP dialled first: Discovery.RaceAfterGoAway's dial, on
				// the TCP response (Firefox), as h3gen leaves it out.
				return tcp.Millis >= tr.issued && tcp.Millis < c.Millis
			}) {
				continue
			}

			delay := c.Millis - tr.issued
			if browser && delay < int64(s[0]-triggerSlack) {
				t.Errorf("QUIC %s #%d started %d ms after %s, before the profile's least dial delay (%d ms)", host, i+1, delay, tr.label, s[0])
			}

			if delay <= dialWindow {
				raw[kind] = append(raw[kind], delay)
				net[kind] = append(net[kind], delay-int64(stalledIn(got, tr.issued, delay)))
			}
		}
	}

	for kind, s := range samples {
		ds := net[kind]
		if len(s) == 0 || len(ds) == 0 {
			continue
		}

		slices.Sort(ds)

		if !browser {
			if m := ds[len(ds)/2]; !raceEnabled && m > dialClock+triggerSlack {
				t.Errorf("dials (resumed %v) held back by default: their median started %d ms after its trigger", kind == 1, m)
			}

			continue
		}

		// The chance that every dial drew no more than dialClock.
		under := float64(len(s)-len(slices.DeleteFunc(slices.Clone(s), func(v int) bool {
			return v <= dialClock
		}))) / float64(len(s))
		if ds[len(ds)-1] <= dialClock && math.Pow(under, float64(len(ds))) < 1e-4 {
			t.Errorf("none of %d dials (resumed %v) started more than %d ms after its trigger, net of stalls; the profile's delays are %v ms", len(ds), kind == 1, dialClock, s)
		}

		// A stall only lengthens a delay: the median, stalls in, holds
		// to the samples' less the issue time's rounding.
		rs := slices.Sorted(slices.Values(raw[kind]))
		if m := rs[len(rs)/2]; len(rs) >= 5 && m < int64(s[len(s)/2]-triggerSlack) {
			t.Errorf("the median of %d dials (resumed %v) started %d ms after its trigger, before the samples' median of %d ms", len(rs), kind == 1, m, s[len(s)/2])
		}
	}

	return net
}

// dialRecord gathers each profile's dial delays (checkDialDelays), per
// mode and kind, across the edge pages, to compare the modes once every
// page has run (compare): mimicry's own dial setup takes about as long as
// the browsers' delay (more under the race detector), which the
// difference of the two modes' medians cancels.
type dialRecord struct {
	mu sync.Mutex
	// by is per profile name: samples, then each mode's (fast, browser)
	// delays by kind (fresh, resumed).
	by map[string]*profileDials
}

type profileDials struct {
	samples [2][]int
	delays  [2][2][]int64
}

// minDials is how many dials each mode needs for dialRecord.compare.
const minDials = 8

// spread is how far apart the middle half of vs lies.
func spread(vs []int64) int64 {
	vs = slices.Sorted(slices.Values(vs))

	return vs[len(vs)*3/4] - vs[len(vs)/4]
}

// add records name's page's delays in its mode.
func (r *dialRecord) add(name string, p *profile.Spec, browser bool, raw [2][]int64) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.by == nil {
		r.by = map[string]*profileDials{}
	}

	pd := r.by[name]
	if pd == nil {
		d := p.HTTP3.Discovery

		pd = &profileDials{
			samples: [2][]int{d.DialDelayMillis, d.ResumedDialDelayMillis},
		}
		r.by[name] = pd
	}

	mode := 0
	if browser {
		mode = 1
	}

	for kind := range raw {
		pd.delays[mode][kind] = append(pd.delays[mode][kind], raw[kind]...)
	}
}

// compare holds, per profile and kind with samples, the browser mode's
// median delay above the fast one's by at least half the samples' median:
// the delay is applied with Config.BrowserDialDelay and not by default.
// Where the fast mode's own dials, which nothing delays, spread wider than
// that median and dialClock (spread), net of the process's stalls, the
// machine's noise hides it: not compared.
// It needs minDials dials in each mode. The browser mode runs every page,
// so with fewer there the edge pages cannot measure the kind; with enough
// there and fewer in the fast mode once every page of the profile has run
// (complete), the pages h3EdgeFast picks no longer feed the check, which
// fails.
func (r *dialRecord) compare(t *testing.T, complete func(name string) bool) {
	t.Helper()

	r.mu.Lock()
	defer r.mu.Unlock()

	median := func(vs []int64) int64 {
		vs = slices.Sorted(slices.Values(vs))
		return vs[len(vs)/2]
	}

	for _, name := range slices.Sorted(maps.Keys(r.by)) {
		pd := r.by[name]
		for kind, s := range pd.samples {
			fast, browser := pd.delays[0][kind], pd.delays[1][kind]

			if len(s) == 0 {
				continue
			}

			switch {
			case len(browser) < minDials:
				t.Logf("%s: the dials (resumed %v): %d with BrowserDialDelay, fewer than %d; not compared", name, kind == 1, len(browser), minDials)

				continue

			case len(fast) < minDials && !complete(name):
				t.Logf("%s: the dials (resumed %v): %d without BrowserDialDelay, and not every edge page ran; not compared", name, kind == 1, len(fast))

				continue

			case len(fast) < minDials:
				t.Errorf("%s: the dials (resumed %v): %d with BrowserDialDelay and %d without, fewer than %d; the pages h3EdgeFast picks must feed the check", name, kind == 1, len(browser), len(fast), minDials)

				continue
			}

			t.Logf("%s: the dials (resumed %v): %d with BrowserDialDelay, %d without", name, kind == 1, len(browser), len(fast))

			if n := spread(fast); n > int64(s[len(s)/2]+dialClock) {
				t.Logf("%s: the dials (resumed %v): without BrowserDialDelay they spread over %d ms, more than the samples' median delay (%d ms) and the clock's step: the machine is too busy to show it; not compared", name, kind == 1, n, s[len(s)/2])

				continue
			}

			if diff, want := median(browser)-median(fast), int64(s[len(s)/2]/2); diff < want {
				t.Errorf("%s: the dials (resumed %v) start %d ms later with BrowserDialDelay than without (medians of %d and %d dials); the samples' median is %d ms, so at least %d", name, kind == 1, diff, len(browser), len(fast), s[len(s)/2], want)
			}
		}
	}
}
