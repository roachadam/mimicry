package mimicry

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/roachadam/mimicry/cookies"
	"github.com/roachadam/mimicry/profile"
	"github.com/roachadam/mimicry/profiles"
)

// Concurrent requests for one host must see one network hint value while
// other goroutines insert many hosts.
func TestConcurrentNetworkHintsAgree(t *testing.T) {
	tr, err := NewTransport(Config{
		Profile: profiles.ChromeMacOS(),
		engine:  planEngine{},
	})
	if err != nil {
		t.Fatal(err)
	}

	tr.connectRTT.Store(int64(3 * time.Second))

	const target = "www.target.test"

	seen := map[string]struct{}{}

	for round := range 4 {
		var inserted atomic.Int64

		reached := make(chan struct{})

		var once sync.Once

		var wg sync.WaitGroup

		for g := range 4 {
			wg.Go(func() {
				for i := range 1500 {
					tr.networkHint(profile.HintRTT, fmt.Sprintf("r%d-h%d-%d.test", round, g, i), false)

					if inserted.Add(1) == 5000 {
						once.Do(func() {
							close(reached)
						})
					}
				}
			})
		}

		// The target request waits until the inserters have pushed it past
		// the cap, then runs while the rest are still inserting.
		<-reached

		seen[tr.networkHint(profile.HintRTT, target, false)] = struct{}{}

		wg.Wait()
	}

	if len(seen) != 1 {
		t.Errorf("one host saw %d network hint values: %v", len(seen), seen)
	}
}

// A MemoryClientHintStore export of exactly the cap round-trips in full.
func TestMemoryClientHintStoreExactCapRoundTrip(t *testing.T) {
	s := NewClientHintStore()
	for i := range maxBoundedOrigins {
		s.SetClientHints(fmt.Sprintf("https://www.site%d.test", i), []string{"sec-ch-ua-arch"})
	}

	var buf bytes.Buffer
	if err := s.WriteJSON(&buf); err != nil {
		t.Fatal(err)
	}

	saved := bytes.Clone(buf.Bytes())

	var exported map[string][]string
	if err := json.NewDecoder(bytes.NewReader(saved)).Decode(&exported); err != nil {
		t.Fatal(err)
	}

	if len(exported) != maxBoundedOrigins {
		t.Fatalf("export of the cap has %d origins, want %d", len(exported), maxBoundedOrigins)
	}

	loaded := NewClientHintStore()
	if err := loaded.ReadJSON(bytes.NewReader(saved)); err != nil {
		t.Fatal(err)
	}

	var again bytes.Buffer
	if err := loaded.WriteJSON(&again); err != nil {
		t.Fatal(err)
	}

	var round map[string][]string
	if err := json.NewDecoder(&again).Decode(&round); err != nil {
		t.Fatal(err)
	}

	if len(round) != len(exported) {
		t.Errorf("round-trip has %d origins, want %d", len(round), len(exported))
	}
}

// cookieEngine returns a response setting one cookie.
type cookieEngine struct{}

func (cookieEngine) RoundTrip(req *http.Request) (*http.Response, error) {
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Set-Cookie": {"a=b"}},
		Body:       io.NopCloser(strings.NewReader("")),
		Request:    req,
	}, nil
}

func (cookieEngine) CloseIdleConnections() {}

// An OnSetCookie event's URL must not be the caller's own *url.URL.
func TestCookieEventURLIsNotCallers(t *testing.T) {
	var ev cookies.Event

	jar, err := cookies.New(cookies.Config{
		Rules: profiles.ChromeMacOS().Spec().Cookies,
		OnSetCookie: func(e cookies.Event) {
			ev = e
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	tr, err := NewTransport(Config{
		Profile: profiles.ChromeMacOS(),
		Cookies: jar,
		engine:  cookieEngine{},
	})
	if err != nil {
		t.Fatal(err)
	}

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "https://www.cookie.test/page", nil)
	if err != nil {
		t.Fatal(err)
	}

	callerURL := req.URL

	if _, err := tr.RoundTrip(req); err != nil {
		t.Fatal(err)
	}

	if ev.URL == nil {
		t.Fatal("no OnSetCookie event")
	}

	if ev.URL == callerURL {
		t.Error("OnSetCookie event URL is the caller's *url.URL")
	}

	callerURL.Path = "/changed"

	if ev.URL.Path == "/changed" {
		t.Error("changing the caller's URL changed the event's URL")
	}
}
