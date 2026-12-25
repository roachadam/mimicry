package native

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/jonboulle/clockwork"
)

// The 4,097th new origin keeps the state written to it after originState
// returned.
func TestOriginReturnedIsNotEvicted(t *testing.T) {
	e := &Engine{
		clock: clockwork.NewFakeClockAt(time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC)),
		quic: &quicState{
			origins:       map[string]*origin{},
			originSweepAt: maxOrigins,
		},
	}

	for i := range maxOrigins {
		e.quic.origins[fmt.Sprintf("https://www.site%d.test:443", i)] = &origin{
			used:    true,
			lastUse: uint64(i + 1),
		}
		e.quic.originSeq = uint64(i + 1)
	}

	const key = "https://www.new.test:443"

	o := e.originState(route{key: key})

	o.known = true
	o.token = []byte("token")

	got := e.quic.origins[key]
	if got != o {
		t.Fatalf("the returned origin is not the map's entry (got %p, want %p)", got, o)
	}

	if !got.known || string(got.token) != "token" {
		t.Errorf("the state written to the returned origin was lost: known=%v token=%q", got.known, got.token)
	}
}

type countingClock struct {
	clockwork.Clock
	nows int
}

func (c *countingClock) Now() time.Time {
	c.nows++

	return c.Clock.Now()
}

// A map past the cap whose origins are all in use does not sweep on every
// call: sweepAt backs off past the current size.
func TestAllInUseOriginMapDoesNotSweepEveryCall(t *testing.T) {
	cc := &countingClock{
		Clock: clockwork.NewFakeClockAt(time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC)),
	}
	e := &Engine{
		clock: cc,
		quic: &quicState{
			origins:       map[string]*origin{},
			originSweepAt: maxOrigins,
		},
	}

	for i := range maxOrigins {
		o := e.originState(route{key: fmt.Sprintf("https://www.site%d.test:443", i)})

		o.last = &quicConn{}
	}

	cc.nows = 0

	const extra = 6000
	for i := range extra {
		e.originState(route{key: fmt.Sprintf("https://www.new%d.test:443", i)})
	}

	// One sweep when the cap is crossed, then none until the backed-off
	// threshold: far fewer than one per call.
	if cc.nows > 5 {
		t.Errorf("%d calls swept %d times past the cap, want only the cap crossing", extra, cc.nows)
	}
}

// Plan leaves the Alt-Svc cache's entries and recency, and the engine's
// origins map, unchanged, for a valid or an expired alternative.
func TestPlanLeavesAltSvcAndOriginsUnchanged(t *testing.T) {
	const target = "https://www.alt.test/page"

	t.Run("valid entry", func(t *testing.T) {
		clock := clockwork.NewFakeClockAt(time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC))
		e := newTestEngine(t, options{clock: clock})

		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, target, nil)
		if err != nil {
			t.Fatal(err)
		}

		r, err := e.begin(req)
		if err != nil {
			t.Fatal(err)
		}

		// The target alternative is learnt first, then the cache is filled to
		// the cap, so the target is the least recently used unless Plan makes
		// it recent.
		e.quic.alts.Learn(r.alt, r.host, []string{`h3=":443"; ma=3600`})

		for i := range maxOrigins - 1 {
			host := fmt.Sprintf("www.sub%d.test", i)
			e.quic.alts.Learn("https://"+host+":443", host, []string{`h3=":443"; ma=3600`})
		}

		beforeOrigins := len(e.quic.origins)

		if _, err := e.Plan(req); err != nil {
			t.Fatal(err)
		}

		if len(e.quic.origins) != beforeOrigins {
			t.Errorf("Plan changed origins from %d to %d", beforeOrigins, len(e.quic.origins))
		}

		if _, ok := e.quic.alts.Peek(r.alt); !ok {
			t.Fatal("Plan lost the valid alternative")
		}

		// One more entry sweeps the cache to its low-water mark, evicting the
		// least recently used; the target is still the oldest only if Plan
		// left its recency alone.
		const added = "www.added.test"
		e.quic.alts.Learn("https://"+added+":443", added, []string{`h3=":443"; ma=3600`})

		if _, ok := e.quic.alts.Peek(r.alt); ok {
			t.Error("Plan refreshed the valid alternative's recency")
		}
	})

	t.Run("expired entry", func(t *testing.T) {
		clock := clockwork.NewFakeClockAt(time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC))
		e := newTestEngine(t, options{clock: clock})

		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, target, nil)
		if err != nil {
			t.Fatal(err)
		}

		r, err := e.begin(req)
		if err != nil {
			t.Fatal(err)
		}

		e.quic.alts.Learn(r.alt, r.host, []string{`h3=":443"; ma=1`})
		clock.Advance(2 * time.Second)

		beforeOrigins := len(e.quic.origins)

		if _, err := e.Plan(req); err != nil {
			t.Fatal(err)
		}

		if len(e.quic.origins) != beforeOrigins {
			t.Errorf("Plan changed origins from %d to %d", beforeOrigins, len(e.quic.origins))
		}

		// Step the clock back before expiry: the entry is still in the cache
		// only if Plan did not delete it.
		clock.Advance(-3 * time.Second)

		if _, ok := e.quic.alts.Peek(r.alt); !ok {
			t.Error("Plan deleted the expired alternative")
		}
	})
}
