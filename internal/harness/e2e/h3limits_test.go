package e2e

import (
	"slices"
	"testing"

	"github.com/roachadam/mimicry/internal/harness/internal/server"
)

// TestH3LimitsReducedMatchesBrowser replays h3-limits-reduced: on each
// resumed connection whose 0-RTT the server accepted while lowering a limit
// below the remembered one, the client must do what the browser did on a
// connection lowered alike (server.H3LimitsOutcome): close with the same
// CONNECTION_CLOSE in the same packets, keep to the lowered limit, or go
// past it (quic.limitsReduced).
func TestH3LimitsReducedMatchesBrowser(t *testing.T) {
	for _, name := range testProfiles(t) {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			p, err := loadProfile(name)
			if err != nil {
				t.Fatal(err)
			}

			if path, _, _ := capturePath(t, p, server.H3LimitsReduced.Name, ".local-roots.pagetrace.json.gz"); !exists(path) {
				t.Skip("no h3-limits-reduced capture")
			}

			pages := h3Captures(t, p, server.H3LimitsReduced)

			var want []string

			for _, page := range pages {
				for _, c := range page.QUIC {
					o, err := server.H3LimitsOutcomeOf(c)
					if err != nil {
						t.Fatal(err)
					}

					if o.Kind != "" && !slices.Contains(want, o.String()) {
						want = append(want, o.String())
					}
				}
			}

			got := runH3Schedule(t, p, server.H3LimitsReduced, pages[0], func(string) bool {
				return false
			}, nil)
			n := 0

			for _, c := range got.QUIC {
				o, err := server.H3LimitsOutcomeOf(c)
				if err != nil {
					t.Fatal(err)
				}

				if o.Kind == "" {
					continue
				}

				n++

				if !slices.Contains(want, o.String()) {
					t.Errorf("%s: %s, want one of %q", c.Host, o, want)
				}
			}

			if n == 0 {
				t.Fatal("no connection resumed with 0-RTT accepted while a limit was lowered")
			}
		})
	}
}
