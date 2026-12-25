package native

import (
	"fmt"
	"testing"
	"time"

	"github.com/jonboulle/clockwork"
)

// The engine's per-origin HTTP/3 state stays bounded, while an origin with
// an open connection or a broken mark is kept (issue #207).
func TestOriginStateStaysBounded(t *testing.T) {
	e := &Engine{
		clock: clockwork.NewFakeClockAt(time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC)),
		quic: &quicState{
			origins:       map[string]*origin{},
			originSweepAt: maxOrigins,
		},
	}

	openKey := "https://www.open.test:443"
	open := e.originState(route{key: openKey})

	open.last = &quicConn{}

	brokenKey := "https://www.broken.test:443"
	broken := e.originState(route{key: brokenKey})

	broken.broken = true

	for i := range maxOrigins * 2 {
		o := e.originState(route{key: fmt.Sprintf("https://www.site%d.test:443", i)})

		o.known = true
		o.used = true
	}

	if n := len(e.quic.origins); n > maxOrigins {
		t.Errorf("engine keeps %d origins, want at most %d", n, maxOrigins)
	}

	if _, ok := e.quic.origins[openKey]; !ok {
		t.Error("an origin with an open QUIC connection was evicted")
	}

	if _, ok := e.quic.origins[brokenKey]; !ok {
		t.Error("a broken-QUIC mark was evicted")
	}
}
