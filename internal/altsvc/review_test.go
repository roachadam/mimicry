package altsvc

import (
	"strconv"
	"testing"
	"time"

	"github.com/jonboulle/clockwork"
)

// A short-lived Alt-Svc entry just learnt survives its own insert's sweep.
func TestShortLivedAltSvcSurvivesOwnInsert(t *testing.T) {
	clock := clockwork.NewFakeClockAt(time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC))
	c := New(clock)

	for i := range maxEntries - 1 {
		key := "https://www.site" + strconv.Itoa(i) + ".test:443"
		c.Learn(key, "www.site"+strconv.Itoa(i)+".test", []string{`h3=":443"; ma=86400`})
	}

	const short = "https://www.short.test:443"
	c.Learn(short, "www.short.test", []string{`h3=":443"; ma=1`})

	if port, ok := c.Get(short); !ok || port != 443 {
		t.Errorf("just-learnt short-lived alternative = %d, %v; want it kept", port, ok)
	}
}
