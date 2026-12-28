package main

import "testing"

func TestBadStep(t *testing.T) {
	const (
		streamStep = 3 << 20
		connStep   = 1 << 18
	)

	for _, tc := range []struct {
		name      string
		step, div int
		read      float64
		bad       bool
	}{
		{"stream one read over", streamStep + creditRead, 2, creditRead, false},
		{"stream past one read", streamStep + creditRead + 1, 2, creditRead, true},
		{"stream short", streamStep - 1, 2, creditRead, true},
		{"connection within 2%", connStep + 5000, 4, 0, false},
		{"connection 10% over", 290_000, 4, 0, true},
	} {
		window := float64(streamStep * 2)
		if tc.div == 4 {
			window = connStep * 4
		}

		got := badStep("MAX", []float64{window + float64(tc.step)}, window, tc.div, tc.read)
		if (got != "") != tc.bad {
			t.Errorf("%s: %q, want refused %t", tc.name, got, tc.bad)
		}
	}
}
