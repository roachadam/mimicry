package mimicry

import (
	"errors"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/roachadam/mimicry/internal/engine/native"
	"github.com/roachadam/mimicry/internal/headerorder"
	"github.com/roachadam/mimicry/profile"
	"github.com/roachadam/mimicry/profiles"
)

// recordingEngine records the Referer and Origin of each request and returns
// an empty 200 response.
type recordingEngine struct {
	referers []string
	origins  []string
}

func (e *recordingEngine) RoundTrip(req *http.Request) (*http.Response, error) {
	header := func(name string) string {
		plan := headerorder.PlanFrom(req.Context())
		if plan == nil {
			return ""
		}

		for _, hd := range plan.Headers {
			if strings.EqualFold(hd.Name, name) {
				return hd.Value
			}
		}

		return ""
	}

	e.referers = append(e.referers, header("Referer"))
	e.origins = append(e.origins, header("Origin"))

	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{},
		Body:       io.NopCloser(strings.NewReader("")),
		Request:    req,
	}, nil
}

func (*recordingEngine) CloseIdleConnections() {}

// A Transport keeps the URL of the last navigation it sent, not the
// caller's *url.URL: changing the caller's request after RoundTrip must not
// change the page later requests come from (issue #206).
func TestNavigationKeepsURLAfterCallerChangesIt(t *testing.T) {
	e := &recordingEngine{}

	tr, err := NewTransport(Config{
		Profile: profiles.ChromeMacOS(),
		engine:  e,
	})
	if err != nil {
		t.Fatal(err)
	}

	nav, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "https://www.site.test/one", nil)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := tr.RoundTrip(As(nav, Navigate)); err != nil {
		t.Fatal(err)
	}

	// The RoundTripper contract allows reuse after RoundTrip returns.
	nav.URL.Path = "/two"
	nav.URL.RawQuery = "changed=1"

	fetch, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "https://www.site.test/resource", nil)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := tr.RoundTrip(As(fetch, Fetch)); err != nil {
		t.Fatal(err)
	}

	if len(e.referers) != 2 {
		t.Fatalf("engine saw %d requests, want 2", len(e.referers))
	}

	if got := e.referers[1]; got != "https://www.site.test/one" {
		t.Errorf("second request Referer %q, want the page as navigated %q", got, "https://www.site.test/one")
	}
}

// finish keeps a copy of the navigation's URL, not the caller's *url.URL:
// changing the request's URL afterwards neither changes the page later
// requests come from nor races with them (issue #206). This calls finish
// directly because RoundTrip's ready clone already isolates the URL, so the
// state finish itself keeps is what is checked.
func TestFinishStoresCopyOfNavigationURL(t *testing.T) {
	tr := &Transport{
		raw: true,
	}

	target := url.URL{
		Scheme: "https",
		Host:   "other.site.test",
		Path:   "/",
	}

	nav, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "https://www.site.test/one", nil)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := tr.finish(nav, Request{Kind: Navigate}, false, &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{},
	}, nil); err != nil {
		t.Fatal(err)
	}

	// The RoundTripper contract lets the caller reuse its request once
	// RoundTrip returns, concurrently with later requests.
	var wg sync.WaitGroup

	wg.Add(2)

	go func() {
		defer wg.Done()

		for range 1000 {
			nav.URL.Path = "/two"
			nav.URL.RawQuery = "changed=1"
		}
	}()

	go func() {
		defer wg.Done()

		for range 1000 {
			if got := tr.pageFor(&target).String(); got != "https://www.site.test/one" {
				t.Errorf("pageFor = %q, want the page as navigated", got)

				return
			}
		}
	}()

	wg.Wait()
}

// planEngine copies the resolved header list into a single-protocol plan.
type planEngine struct{}

func (planEngine) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, errors.New("planEngine sends nothing")
}

func (planEngine) CloseIdleConnections() {}

func (planEngine) Plan(req *http.Request) (*native.Plan, error) {
	p := &native.Plan{
		Protocols: []string{native.HTTP2},
	}

	if hp := headerorder.PlanFrom(req.Context()); hp != nil {
		for _, hd := range hp.Headers {
			p.HTTP2.Fields = append(p.HTTP2.Fields, native.Field{
				Name:  hd.Name,
				Value: hd.Value,
			})
		}
	}

	return p, nil
}

func planHeader(t *testing.T, p *Plan, name string) string {
	t.Helper()

	for _, h := range p.HTTP2.Headers {
		if strings.EqualFold(h.Name, name) {
			return h.Value
		}
	}

	t.Fatalf("plan has no %s header", name)

	return ""
}

// Plan settles the farbled values a first request would draw, so the plan
// shows what the next request sends (issue #206, decision 0034's amendment):
// Brave's per-origin Accept-Language q and a host's network client hints are
// fixed by the first plan and kept for the next plan and the wire.
func TestPlanSettlesFarbledValues(t *testing.T) {
	t.Run("accept-language q", func(t *testing.T) {
		tr, err := NewTransport(Config{
			Profile: profiles.BraveMacOS(),
			engine:  planEngine{},
		})
		if err != nil {
			t.Fatal(err)
		}

		target := "https://www.farbled.test/page"
		first := func() string {
			req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, target, nil)
			if err != nil {
				t.Fatal(err)
			}

			p, err := tr.Plan(req)
			if err != nil {
				t.Fatal(err)
			}

			return planHeader(t, p, "accept-language")
		}

		a, b := first(), first()
		if a != b {
			t.Errorf("Accept-Language planned %q, then %q: the origin's q was not kept", a, b)
		}

		q := a[strings.LastIndex(a, ";q=")+3:]
		if !strings.Contains(a, ";q=") || !slices.Contains(tr.profile.Context.AcceptLanguageQ, q) {
			t.Errorf("planned Accept-Language %q has no q from the profile's %v", a, tr.profile.Context.AcceptLanguageQ)
		}
	})

	t.Run("network hints", func(t *testing.T) {
		store := NewClientHintStore()

		const target = "https://www.hinted.test/"

		store.SetClientHints(target[:len(target)-1], []string{profile.HintRTT, profile.HintDownlink})

		tr, err := NewTransport(Config{
			Profile:         profiles.ChromeMacOS(),
			ClientHintStore: store,
			engine:          planEngine{},
		})
		if err != nil {
			t.Fatal(err)
		}

		plan := func() (string, string) {
			req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, target, nil)
			if err != nil {
				t.Fatal(err)
			}

			p, err := tr.Plan(req)
			if err != nil {
				t.Fatal(err)
			}

			return planHeader(t, p, "rtt"), planHeader(t, p, "downlink")
		}

		rtt1, down1 := plan()
		rtt2, down2 := plan()

		if rtt1 != rtt2 || down1 != down2 {
			t.Errorf("network hints planned %s/%s, then %s/%s: not kept", rtt1, down1, rtt2, down2)
		}
	})
}
