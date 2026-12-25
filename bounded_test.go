package mimicry

import (
	"fmt"
	"net/url"
	"slices"
	"testing"

	"github.com/roachadam/mimicry/profiles"
)

func netHintLen(s *netHintStore) int {
	s.mu.Lock()
	defer s.mu.Unlock()

	return len(s.entries)
}

// The network hint store keeps at most maxBoundedOrigins entries, dropping
// the least recently used, so a Transport visiting many hosts keeps bounded
// state (issue #207).
func TestNetHintStoreStaysBoundedAndKeepsRecent(t *testing.T) {
	var s netHintStore

	keep := noiseKey{host: "www.keep.test"}

	s.getOrStore(keep, func() netHints {
		return netHints{rtt: "50", downlink: "10"}
	}, true)

	for i := range maxBoundedOrigins * 2 {
		key := noiseKey{host: fmt.Sprintf("www.site%d.test", i)}

		s.getOrStore(key, func() netHints {
			return netHints{rtt: "50", downlink: "10"}
		}, true)

		if i%512 == 0 {
			s.getOrStore(keep, func() netHints {
				return netHints{rtt: "50", downlink: "10"}
			}, true)

			if _, ok := s.entries[keep]; !ok {
				t.Fatal("the recently used entry was evicted")
			}
		}
	}

	if n := netHintLen(&s); n > maxBoundedOrigins {
		t.Errorf("netHintStore holds %d entries, want at most %d", n, maxBoundedOrigins)
	}

	s.mu.Lock()

	_, kept := s.entries[keep]

	s.mu.Unlock()

	if !kept {
		t.Error("recently used entry evicted")
	}
}

// The Transport's network client hints stay bounded.
func TestTransportHintStateStaysBounded(t *testing.T) {
	tr := &Transport{}

	for i := range maxBoundedOrigins * 2 {
		tr.netHints.getOrStore(noiseKey{host: fmt.Sprintf("host%d.test", i)}, func() netHints {
			return netHints{rtt: "50", downlink: "10"}
		}, true)
	}

	if n := netHintLen(&tr.netHints); n > maxBoundedOrigins {
		t.Errorf("netHints holds %d entries, want at most %d", n, maxBoundedOrigins)
	}
}

// Brave's Accept-Language q needs no stored state: it is the Transport's
// maphash of the page origin.
func TestLanguageQIsConstantHashOfOrigin(t *testing.T) {
	tr, err := NewTransport(Config{
		Profile: profiles.BraveMacOS(),
		engine:  planEngine{},
	})
	if err != nil {
		t.Fatal(err)
	}

	u, err := url.Parse("https://www.farbled.test/page")
	if err != nil {
		t.Fatal(err)
	}

	q1, q2 := tr.languageQ(u), tr.languageQ(u)
	if q1 != q2 {
		t.Errorf("languageQ = %q then %q for one origin", q1, q2)
	}

	if !slices.Contains(tr.profile.Context.AcceptLanguageQ, q1) {
		t.Errorf("languageQ %q not among the profile's %v", q1, tr.profile.Context.AcceptLanguageQ)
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

// A peek (what Plan reads) does not change the store's eviction order.
func TestMemoryClientHintStorePeekDoesNotTouchOrder(t *testing.T) {
	s := NewClientHintStore()

	const oldest = "https://www.oldest.test"

	s.SetClientHints(oldest, []string{"sec-ch-ua-arch"})

	for i := range maxBoundedOrigins - 1 {
		s.SetClientHints(fmt.Sprintf("https://www.site%d.test", i), []string{"sec-ch-ua-arch"})
	}

	if got := s.peek(oldest); len(got) != 1 {
		t.Fatalf("peek = %v, want the hints", got)
	}

	// One more origin sweeps to the low water mark; the oldest is evicted
	// because the peek left its recency alone.
	s.SetClientHints("https://www.new.test", []string{"sec-ch-ua-arch"})

	if got := s.peek(oldest); got != nil {
		t.Errorf("oldest origin survived a sweep after only a peek: %v", got)
	}
}
