package mimicry

import (
	"fmt"
	"testing"
)

func mapLen[K comparable, V any](b *boundedMap[K, V]) int {
	n := 0

	b.m.Range(func(_, _ any) bool {
		n++

		return true
	})

	return n
}

// A boundedMap keeps at most maxBoundedOrigins entries, dropping the least
// recently used, so a Transport visiting many origins keeps bounded state
// (issue #207).
func TestBoundedMapStaysBoundedAndKeepsRecent(t *testing.T) {
	var b boundedMap[string, string]

	b.loadOrStore("keep", "value")

	for i := range maxBoundedOrigins * 2 {
		b.loadOrStore(fmt.Sprintf("origin%d", i), "value")

		if i%512 == 0 {
			if _, ok := b.load("keep"); !ok {
				t.Fatal("the recently used entry was evicted")
			}
		}
	}

	if n := mapLen(&b); n > maxBoundedOrigins {
		t.Errorf("boundedMap holds %d entries, want at most %d", n, maxBoundedOrigins)
	}

	if v, ok := b.load("keep"); !ok || v != "value" {
		t.Errorf("recently used entry = %q, %v; want it kept", v, ok)
	}
}

// The Transport's network client hints and Accept-Language q values stay
// bounded too.
func TestTransportHintStateStaysBounded(t *testing.T) {
	tr := &Transport{}

	for i := range maxBoundedOrigins * 2 {
		tr.netHints.loadOrStore(noiseKey{host: fmt.Sprintf("host%d.test", i)}, netHints{rtt: "50", downlink: "10"})
		tr.languageQs.loadOrStore(fmt.Sprintf("https://origin%d.test", i), "0.9")
	}

	if n := mapLen(&tr.netHints); n > maxBoundedOrigins {
		t.Errorf("netHints holds %d entries, want at most %d", n, maxBoundedOrigins)
	}

	if n := mapLen(&tr.languageQs); n > maxBoundedOrigins {
		t.Errorf("languageQs holds %d entries, want at most %d", n, maxBoundedOrigins)
	}
}

// The default client hint store is bounded and keeps an origin in use.
func TestMemoryClientHintStoreBounded(t *testing.T) {
	s := NewClientHintStore()

	const keep = "https://www.keep.test"

	s.SetClientHints(keep, []string{"sec-ch-ua-arch", "sec-ch-ua-model"})

	for i := range maxBoundedOrigins * 2 {
		s.SetClientHints(fmt.Sprintf("https://www.site%d.test", i), []string{"sec-ch-ua-arch"})

		if i%512 == 0 {
			if got := s.ClientHints(keep); len(got) != 2 {
				t.Fatalf("in-use origin's hints = %v, want both kept", got)
			}
		}
	}

	s.mu.Lock()

	n := len(s.origins)

	s.mu.Unlock()

	if n > maxBoundedOrigins {
		t.Errorf("MemoryClientHintStore holds %d origins, want at most %d", n, maxBoundedOrigins)
	}

	if got := s.ClientHints(keep); len(got) != 2 {
		t.Errorf("in-use origin's hints = %v, want both kept", got)
	}
}
