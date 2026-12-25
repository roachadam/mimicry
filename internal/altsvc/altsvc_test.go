package altsvc

import (
	"bytes"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jonboulle/clockwork"
)

// A saved cache loads back as it was, every entry expiring at its ma; a
// "clear" forgets its origin's; expired entries are neither used, written
// nor loaded; a malformed file adds nothing.
func TestCacheRoundTrip(t *testing.T) {
	clock := clockwork.NewFakeClockAt(time.Date(2026, 10, 28, 12, 0, 0, 0, time.UTC))
	c := New(clock)

	const (
		www    = "https://www.example.test:443"
		cdn    = "https://cdn.example.test:443"
		anon   = "https://cdn.example.test:443 anonymous"
		gone   = "https://gone.example.test:443"
		other  = "https://other.example.test:8443"
		hourMa = `h3=":443"; ma=3600`
	)

	learn := map[string][]string{
		www:   {`h2=":443", h3=":8443"; ma=60`},
		cdn:   {hourMa},
		anon:  {hourMa},
		gone:  {hourMa},
		other: {`h3="elsewhere.test:443"`},
	}
	for key, values := range learn {
		hostPort := strings.TrimPrefix(strings.Fields(key)[0], "https://")
		host, _, _ := strings.Cut(hostPort, ":")
		c.Learn(key, host, values)
	}

	if c.Learn(gone, "gone.example.test", []string{"clear"}) {
		t.Fatal("clear reported an alternative")
	}

	var saved bytes.Buffer
	if err := c.WriteJSON(&saved); err != nil {
		t.Fatal(err)
	}

	loaded := New(clock)
	if err := loaded.ReadJSON(bytes.NewReader(saved.Bytes())); err != nil {
		t.Fatal(err)
	}

	want := map[string]uint16{
		www:   8443,
		cdn:   443,
		anon:  443,
		gone:  0,
		other: 0,
	}
	for key, port := range want {
		got, ok := loaded.Get(key)
		if got != port || ok != (port != 0) {
			t.Errorf("%s after loading: port %d, %v; want %d", key, got, ok, port)
		}
	}

	var again bytes.Buffer
	if err := loaded.WriteJSON(&again); err != nil {
		t.Fatal(err)
	}

	if again.String() != saved.String() {
		t.Errorf("saved again:\n%s\nfirst saved:\n%s", &again, &saved)
	}

	// www's ma=60 runs out: it is gone from the cache and from what it
	// writes, and loading the first save skips it.
	clock.Advance(61 * time.Second)

	if _, ok := loaded.Get(www); ok {
		t.Error("an expired alternative is still used")
	}

	again.Reset()

	if err := loaded.WriteJSON(&again); err != nil {
		t.Fatal(err)
	}

	if strings.Contains(again.String(), "www.example.test") {
		t.Errorf("an expired alternative was written:\n%s", &again)
	}

	late := New(clock)
	if err := late.ReadJSON(bytes.NewReader(saved.Bytes())); err != nil {
		t.Fatal(err)
	}

	if _, ok := late.Get(www); ok {
		t.Error("an expired alternative was loaded")
	}

	if _, ok := late.Get(cdn); !ok {
		t.Error("an unexpired alternative was not loaded")
	}

	late.Clear()

	if _, ok := late.Get(cdn); ok {
		t.Error("Clear kept an alternative")
	}

	for _, bad := range []string{
		`[{"origin":"http://www.example.test:443","port":443,"expires":"2030-01-01T00:00:00Z"}]`,
		`[{"origin":"https://www.example.test","port":443,"expires":"2030-01-01T00:00:00Z"}]`,
		`[{"origin":"https://www.example.test:443","expires":"2030-01-01T00:00:00Z"}]`,
		`{"origin":"https://www.example.test:443"}`,
	} {
		fresh := New(clock)
		if err := fresh.ReadJSON(strings.NewReader(`[{"origin":"https://ok.test:443","port":443,"expires":"2030-01-01T00:00:00Z"},` + strings.TrimPrefix(bad, "["))); err == nil {
			t.Errorf("loaded %s", bad)
		}

		if _, ok := fresh.Get("https://ok.test:443"); ok {
			t.Errorf("a failed load of %s added an entry", bad)
		}
	}
}

// The cache keeps a bounded number of alternatives: an entry that is still
// in use (not expiring soonest) survives, and expired entries are dropped on
// a sweep (issue #207).
func TestCacheIsBounded(t *testing.T) {
	clock := clockwork.NewFakeClockAt(time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC))
	c := New(clock)

	const keep = "https://www.keep.test:443"
	c.Learn(keep, "www.keep.test", []string{`h3=":443"; ma=86400`})

	for i := range maxEntries * 2 {
		key := "https://www.site" + strconv.Itoa(i) + ".test:443"
		c.Learn(key, "www.site"+strconv.Itoa(i)+".test", []string{`h3=":443"; ma=3600`})
	}

	c.mu.Lock()

	n := len(c.alts)

	c.mu.Unlock()

	if n > maxEntries {
		t.Errorf("cache holds %d entries, want at most %d", n, maxEntries)
	}

	if port, ok := c.Get(keep); !ok || port != 443 {
		t.Errorf("in-use alternative = %d, %v; want it kept", port, ok)
	}
}

// Expired entries go first on a sweep.
func TestCacheSweepDropsExpired(t *testing.T) {
	clock := clockwork.NewFakeClockAt(time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC))
	c := New(clock)

	for i := range maxEntries {
		key := "https://www.site" + strconv.Itoa(i) + ".test:443"
		c.Learn(key, "www.site"+strconv.Itoa(i)+".test", []string{`h3=":443"; ma=1`})
	}

	clock.Advance(2 * time.Second)

	const fresh = "https://www.fresh.test:443"
	c.Learn(fresh, "www.fresh.test", []string{`h3=":443"; ma=86400`})

	// Fill to the cap again so a sweep runs: the expired entries go first.
	for i := range maxEntries {
		key := "https://www.new" + strconv.Itoa(i) + ".test:443"
		c.Learn(key, "www.new"+strconv.Itoa(i)+".test", []string{`h3=":443"; ma=3600`})
	}

	c.mu.Lock()

	n := len(c.alts)
	_, oldKept := c.alts["https://www.site0.test:443"]

	c.mu.Unlock()

	if oldKept {
		t.Error("an expired alternative survived the sweep")
	}

	if n > maxEntries {
		t.Errorf("cache holds %d entries after sweeping expired ones, want at most %d", n, maxEntries)
	}

	if port, ok := c.Get(fresh); !ok || port != 443 {
		t.Errorf("fresh alternative = %d, %v; want it kept", port, ok)
	}
}
