package native

import (
	"fmt"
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
