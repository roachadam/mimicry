package e2e

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/roachadam/mimicry"
	"github.com/roachadam/mimicry/internal/harness/internal/capture"
	"github.com/roachadam/mimicry/internal/harness/internal/diff"
	"github.com/roachadam/mimicry/internal/harness/internal/server"
	"github.com/roachadam/mimicry/profile"
)

// mimicry resumes TLS sessions as the browser does on the resume page, from
// TLS 1.3 and TLS 1.2-only servers: per host, as many used and resumed
// connections as one browser sample (or resumeCountGaps' count), and every
// resumed ClientHello is the browser's, one X25519 key in both shares or
// not alike (from the hellos' bytes, in captures that kept them). Unused
// speculative connections are ignored.
func TestResumptionMatchesBrowser(t *testing.T) {
	for _, name := range testProfiles(t) {
		for _, sc := range []*server.Scenario{server.Resume, server.ResumeTLS12} {
			t.Run(name+"/"+sc.Name, func(t *testing.T) {
				p, err := loadProfile(name)
				if err != nil {
					t.Fatal(err)
				}

				want, err := loadPages(t, p, sc.Name, ".pagetrace.json.gz")
				if err != nil {
					t.Fatal(err)
				}

				checkResumption(t, p, sc, want, runResumePage(t, p, sc))
			})
		}
	}
}

func checkResumption(t *testing.T, p *profile.Spec, sc *server.Scenario, want []*capture.Page, got *capture.Page) {
	t.Helper()

	g := resumeCounts(got)
	samples := make([]string, 0, len(want))

	for _, page := range want {
		samples = append(samples, resumeCounts(page))
	}

	switch gap, ok := resumeCountGaps[capture.Source(p, sc.Name)+"/"+sc.Name]; {
	case ok && g != gap.mimicry:
		t.Errorf("used connections per host (total/resumed):\n got %s\nwant %s (the browser's %q: %s)", g, gap.mimicry, samples, gap.why)
	case ok && slices.Contains(samples, gap.mimicry):
		t.Errorf("known gap no longer appears: a browser sample's counts are %s", gap.mimicry)
	case ok:
		t.Logf("known gap: used connections per host %s, the browser's %q: %s", g, samples, gap.why)
	case !slices.Contains(samples, g) && slices.Contains(preconnectUsed(p, sc, want), g):
		t.Logf("known gap: used connections per host %s, the browser's %q: Chrome's preconnect to the page's host (connectionsPreconnects) carried a request in every sample, so it was a second full handshake there", g, samples)
	case !slices.Contains(samples, g):
		t.Errorf("used connections per host (total/resumed):\n got %s\nwant one of %q", g, samples)
	}

	browserResumed := resumedHello(want)
	browserReuse, measured := resumedX25519Reuse(want)
	tls13 := sc == server.Resume

	for i, c := range got.Connections {
		if !c.Resumed {
			continue
		}

		if browserResumed == nil {
			t.Errorf("connection %d resumed; the browser never does", i+1)

			continue
		}

		offered := c.PSKIdentities == 1 && c.Ticket == ""
		if !tls13 {
			offered = c.PSKIdentities == 0 && c.Ticket != ""
		}

		if !offered || !c.Accepted {
			t.Errorf("connection %d: %d TLS 1.3 tickets, TLS 1.2 ticket %q, accepted %v", i+1, c.PSKIdentities, c.Ticket, c.Accepted)
		}

		w := profile.Spec{
			TLS: *browserResumed,
		}
		h := profile.Spec{
			TLS: *c.Hello,
		}

		w.TLS.ExtensionOrder, h.TLS.ExtensionOrder = p.TLS.ExtensionOrder, p.TLS.ExtensionOrder

		for _, d := range diff.Compare(&w, &h) {
			t.Errorf("connection %d's resumed ClientHello: %s", i+1, d)
		}

		if reused, both := x25519Reuse(c.ClientHelloBytes()); measured && both && reused != browserReuse {
			t.Errorf("connection %d's resumed ClientHello reuses the X25519 key across key shares: %v, the browser's %v", i+1, reused, browserReuse)
		}
	}
}

// preconnectUsed is the counts of the samples whose page took its first
// requests on Chrome's preconnect to the page's host too, as they are when
// the preconnect goes unused: one more connection resumed there. Which
// happens varies between samples (Chrome 155 on macOS: used in 2 of 3). A
// sample with an unused connection to the host is no such one. Nil for a
// browser without a preconnect.
func preconnectUsed(p *profile.Spec, sc *server.Scenario, samples []*capture.Page) []string {
	if len(connectionsPreconnects[gapSource(connectionsPreconnects, capture.Source(p, sc.Name))]) == 0 {
		return nil
	}

	const (
		host         = "www.kinds-a.test"
		used, unused = host + " 5/3,", host + " 5/4,"
	)

	var out []string

	for _, page := range samples {
		if slices.ContainsFunc(page.Connections, func(c capture.Connection) bool {
			return c.Host == host && c.Requests == 0
		}) {
			continue
		}

		if rest, ok := strings.CutPrefix(resumeCounts(page), used); ok {
			out = append(out, unused+rest)
		}
	}

	return out
}

// resumeCount is a resumeCountGaps entry: the counts mimicry gives
// (resumeCounts), and why the browser's differ.
type resumeCount struct {
	mimicry string
	why     string
}

// resumeCountGaps are the resume pages whose used and resumed connections
// mimicry is held to a count of its own, by "<profile>/<scenario>" (the
// profile that took the capture).
var resumeCountGaps = map[string]resumeCount{
	"firefox-158-windows/resume-tls12": {
		mimicry: "www.kinds-a.test 5/2, static.kinds-a.test 2/1, h1.kinds-a.test 5/1",
		why:     "Firefox's unused opening connection (unusedOpenings) made a full handshake too, so it held two single-use TLS 1.2 tickets for the page's host where mimicry holds one, and one more of its connections there resumed (every sample; macOS's 5/2 is mimicry's)",
	},
	"firefox-158-linux/resume-tls12": {
		mimicry: "www.kinds-a.test 5/2, static.kinds-a.test 2/1, h1.kinds-a.test 5/1",
		why:     "Firefox resumed 2 of its 5 parallel HTTP/1.1 connections to h1.kinds-a.test (every sample): one more opened after the first one's ticket came, which is timing (as clientCertH1Resumes)",
	},
}

// resumedX25519Reuse reports whether the browser's resumed ClientHellos
// with both key shares send one X25519 key in both, and whether any
// capture kept such a hello's bytes.
func resumedX25519Reuse(pages []*capture.Page) (reused, measured bool) {
	for _, page := range pages {
		for _, c := range page.Connections {
			if r, both := x25519Reuse(c.ClientHelloBytes()); c.Resumed && both {
				return r, true
			}
		}
	}

	return false, false
}

// x25519Reuse reports whether ClientHello msg sends X25519MLKEM768's and
// x25519's key shares (both), and one X25519 key in them (reused).
func x25519Reuse(msg []byte) (reused, both bool) {
	if msg == nil {
		return false, false
	}

	t, err := server.ParseClientHello(msg)
	if err != nil {
		return false, false
	}

	for _, e := range t.Extensions {
		if e.Type == profile.ExtKeyShare {
			both = slices.Contains(e.KeyShares, 0x11ec) && slices.Contains(e.KeyShares, 0x001d)
		}
	}

	return t.X25519Reuse, both
}

// resumedHello returns the browser's resumed ClientHello as captured, the
// first sample's first, with GREASE ECH's cipher suites and payload lengths
// every resumed connection of every sample picked from; nil if the browser
// never resumed.
func resumedHello(pages []*capture.Page) *profile.TLS {
	var hellos []*profile.TLS
	for _, page := range pages {
		for _, c := range page.Connections {
			if c.Resumed {
				hellos = append(hellos, c.Hello)
			}
		}
	}

	return mergeHellos(hellos)
}

// mergeHellos returns the first of hellos, with GREASE ECH's cipher
// suites and payload lengths every one of them picked from; nil for none.
func mergeHellos(hellos []*profile.TLS) *profile.TLS {
	var (
		hello *profile.TLS
		ech   *profile.ECH
	)

	for _, h := range hellos {
		if hello == nil {
			t := *h

			t.Extensions = slices.Clone(t.Extensions)
			hello = &t
		}

		for _, e := range h.Extensions {
			if e.ECH == nil {
				continue
			}

			if ech == nil {
				ech = &profile.ECH{
					EncLength: e.ECH.EncLength,
				}
			}

			ech.CipherSuites = append(ech.CipherSuites, e.ECH.CipherSuites...)
			ech.PayloadLengths = append(ech.PayloadLengths, e.ECH.PayloadLengths...)
		}
	}

	if hello == nil || ech == nil {
		return hello
	}

	slices.SortFunc(ech.CipherSuites, profile.HPKESuite.Compare)

	ech.CipherSuites = slices.Compact(ech.CipherSuites)
	slices.Sort(ech.PayloadLengths)

	ech.PayloadLengths = slices.Compact(ech.PayloadLengths)
	for i := range hello.Extensions {
		if hello.Extensions[i].ECH != nil {
			hello.Extensions[i].ECH = ech
		}
	}

	return hello
}

// resumeCounts summarizes a page's used connections as host
// total/resumed, in the order hosts first appear.
func resumeCounts(page *capture.Page) string {
	var hosts []string

	total, resumed := map[string]int{}, map[string]int{}

	for _, c := range page.Connections {
		if c.Requests == 0 {
			continue
		}

		if total[c.Host] == 0 {
			hosts = append(hosts, c.Host)
		}

		total[c.Host]++
		if c.Resumed {
			resumed[c.Host]++
		}
	}

	parts := make([]string, len(hosts))
	for i, h := range hosts {
		parts[i] = fmt.Sprintf("%s %d/%d", h, total[h], resumed[h])
	}

	return strings.Join(parts, ", ")
}

// runResumePage walks the resume page of sc through mimicry as profile p:
// the page, then each step from it with credentials (the parallel step's
// requests together), then /done.
func runResumePage(t *testing.T, p *profile.Spec, sc *server.Scenario) *capture.Page {
	t.Helper()

	return runResumeCapture(t, p, sc).Page
}

// runResumeCapture is runResumePage returning the whole capture, a
// client-certificate scenario's handshakes included.
func runResumeCapture(t *testing.T, p *profile.Spec, sc *server.Scenario) *capture.Capture {
	t.Helper()

	s := startPage(t, p, sc)
	hosts, _, _ := sc.MultiHost()
	hostOf := map[string]string{
		"so": hosts[0],
		"ss": hosts[1],
		"h1": hosts[2],
	}
	pageURL := s.url(hosts[0], "/")
	s.send(http.MethodGet, pageURL, mimicry.Request{}, nil, "")

	page, err := url.Parse(pageURL)
	if err != nil {
		t.Fatal(err)
	}

	fetch := mimicry.Request{
		Kind:        mimicry.Fetch,
		From:        page,
		Credentials: mimicry.CredentialsInclude,
	}
	for _, step := range server.ResumeSteps {
		labels := strings.Split(step, "|")
		errs := make([]error, len(labels))

		var wg sync.WaitGroup

		for i, label := range labels {
			_, suffix, _ := strings.Cut(label, ".")
			target := s.url(hostOf[suffix], "/k/"+label)
			wg.Go(func() {
				req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, target, nil)
				if err != nil {
					errs[i] = err
					return
				}

				resp, err := s.client.Do(mimicry.With(req, fetch))
				if err != nil {
					errs[i] = err
					return
				}

				_, _ = io.Copy(io.Discard, resp.Body)
				errs[i] = resp.Body.Close()
			})
		}

		wg.Wait()

		for _, err := range errs {
			if err != nil {
				t.Fatal(err)
			}
		}
	}

	return s.finishCapture(s.url(hosts[0], "/done"))
}
