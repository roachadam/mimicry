package e2e

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/roachadam/mimicry/internal/harness/internal/capture"
)

// features are categorical features (compared exactly where the
// browser's samples agree) and numbers (within the samples' range).
type features struct {
	cat map[string]string
	num map[string]int
}

func newFeatures() features {
	return features{
		cat: map[string]string{},
		num: map[string]int{},
	}
}

// compareFeatures holds got to refs: a categorical feature every ref has
// alike must be that (absent included); one they differ on is logged
// when got's is none of theirs; a number must lie within the refs'
// range, and be absent where every ref lacks it.
func compareFeatures(t *testing.T, label string, got features, refs []features, skip func(string) bool) {
	t.Helper()

	keys := map[string]bool{}
	for k := range got.cat {
		keys[k] = true
	}

	for _, r := range refs {
		for k := range r.cat {
			keys[k] = true
		}
	}

	for _, k := range slices.Sorted(maps.Keys(keys)) {
		var values []string
		for _, r := range refs {
			v, ok := r.cat[k]
			if !ok {
				v = "<none>"
			}

			if !slices.Contains(values, v) {
				values = append(values, v)
			}
		}

		g, ok := got.cat[k]
		if !ok {
			g = "<none>"
		}

		switch {
		case len(values) == 1 && g != values[0] && !skip(label+" "+k):
			t.Errorf("%s %s:\n%s", label, k, firstDifference(g, values[0]))
		case len(values) > 1 && !slices.Contains(values, g):
			t.Logf("%s %s varies in the browser's samples (%d forms); mimicry's is none of them", label, k, len(values))
		}
	}

	nums := map[string]bool{}
	for k := range got.num {
		nums[k] = true
	}

	for _, r := range refs {
		for k := range r.num {
			nums[k] = true
		}
	}

	for _, k := range slices.Sorted(maps.Keys(nums)) {
		lo, hi, in := 0, 0, 0
		for _, r := range refs {
			v, ok := r.num[k]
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

		g, ok := got.num[k]
		switch {
		case (in == 0 || !ok && in == len(refs) || ok && (g < lo || g > hi)) && skip(label+" "+k):
		case in == 0:
			t.Errorf("%s %s: %d, the browser has none", label, k, g)
		case !ok && in == len(refs):
			t.Errorf("%s %s: none, the browser's %d..%d", label, k, lo, hi)
		case ok && (g < lo || g > hi):
			t.Errorf("%s %s: %d, the browser's %d..%d", label, k, g, lo, hi)
		}
	}
}

// firstDifference shows got and want, or for values of several lines the
// first line that differs.
func firstDifference(got, want string) string {
	g, w := strings.Split(got, "\n"), strings.Split(want, "\n")
	if len(g) == 1 && len(w) == 1 {
		return " got " + got + "\nwant " + want
	}

	for i := range max(len(g), len(w)) {
		var gl, wl string
		if i < len(g) {
			gl = g[i]
		}

		if i < len(w) {
			wl = w[i]
		}

		if gl != wl {
			return fmt.Sprintf(" line %d of %d (want %d):\n got %s\nwant %s", i+1, len(g), len(w), gl, wl)
		}
	}

	return ""
}

// tcpFeatures: per host's TCP connection that carried requests, whether
// the client sent GOAWAY on it.
func tcpFeatures(page *capture.Page) features {
	f := newFeatures()
	seen := map[string]int{}

	for _, tr := range page.H2 {
		if len(tr.Requests) == 0 {
			continue
		}

		n := seen[tr.Host]
		seen[tr.Host]++

		goaway := "no"

		for _, fr := range tr.Frames {
			if fr.Type == "GOAWAY" {
				goaway = fr.ErrCode
			}
		}

		f.cat[fmt.Sprintf("%s #%d goaway", tr.Host, n+1)] = goaway
	}

	return f
}

// quicWithTCP is how soon after a host's first TCP ClientHello its first
// QUIC connection must start to count as started with it: Firefox's (on
// the response carrying Alt-Svc, 3–85 ms) and Chrome's to the page's host
// (beside the first request after it, 28–45 ms) do; one started by a
// request after a script's pause (1 s or more) does not.
const quicWithTCP = 500 * time.Millisecond

// quicHosts: how many QUIC connections each host had, and whether the
// first started with the host's first TCP connection (quicWithTCP).
func quicHosts(page *capture.Page) features {
	f := newFeatures()
	n := map[string]int{}

	for _, c := range page.QUIC {
		if n[c.Host] == 0 {
			tcp := int64(-1)
			for _, tc := range page.Connections {
				if tc.Host == c.Host && (tcp < 0 || tc.Millis < tcp) {
					tcp = tc.Millis
				}
			}

			f.cat[c.Host+" QUIC #1 starts with its TCP connection"] = strconv.FormatBool(tcp >= 0 && time.Duration(c.Millis-tcp)*time.Millisecond <= quicWithTCP)
		}

		n[c.Host]++
	}

	for h, k := range n {
		f.cat[h+" connections"] = strconv.Itoa(k)
	}

	return f
}
