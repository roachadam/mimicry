package e2e

import (
	"cmp"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/roachadam/mimicry"
	"github.com/roachadam/mimicry/internal/harness/internal/capture"
	"github.com/roachadam/mimicry/internal/harness/internal/dnsstub"
	"github.com/roachadam/mimicry/internal/harness/internal/h2trace"
	"github.com/roachadam/mimicry/internal/harness/internal/server"
	"github.com/roachadam/mimicry/profile"
)

// connectionsPreconnects are the connections a browser opened on the
// connections page and never used, which mimicry does not open: host,
// one entry per connection. Chrome preconnects to the page's host once
// more (a handshake, no HTTP/2 preface, in every sample, on macOS,
// Windows and Linux).
var connectionsPreconnects = map[string][]string{
	"chrome-155-macos": {
		"www.conns-a.test",
	},
	"chrome-156-windows": {
		"www.conns-a.test",
	},
	"chrome-157-linux": {
		"www.conns-a.test",
	},
}

// unusedOpenings are the browsers that open a second TCP connection to a
// page's first host as the page starts, send the HTTP/2 preface on it and
// close it with GOAWAY, unused: Firefox on Windows, 0–27 ms after the
// first, in 131 of the 135 samples of its pages opened directly over HTTPS
// (none through a proxy; Firefox on macOS never). mimicry opens none, as
// it makes no preconnects (decision 0023, amendment 2026-10-30). Keyed by
// the profile that took the capture; dropUnusedOpenings leaves the
// connection out of the browser's pages where tests count or number
// connections.
var unusedOpenings = map[string]bool{
	"firefox-158-windows": true,
}

// unusedOpeningMillis bounds how long after the page's first connection to
// its host the unused one opens (Firefox on Windows: 0–27 ms).
const unusedOpeningMillis = 50

// dropUnusedOpenings removes from each of pages, p's capture of scenario,
// the unused opening connection (unusedOpenings) where the browser opened
// one: the first connection to the page's first host that carried no
// request and opened within unusedOpeningMillis of the first, from its
// connections and its HTTP/2 traces.
func dropUnusedOpenings(p *profile.Spec, scenario string, pages []*capture.Page) {
	if !unusedOpenings[gapSource(unusedOpenings, capture.Source(p, scenario))] {
		return
	}

	for _, page := range pages {
		if len(page.Connections) == 0 {
			continue
		}

		first := slices.MinFunc(page.Connections, func(a, b capture.Connection) int {
			return cmp.Compare(a.Millis, b.Millis)
		})
		if i := slices.IndexFunc(page.Connections, func(c capture.Connection) bool {
			return c.Host == first.Host && c.Requests == 0 && c.Millis-first.Millis <= unusedOpeningMillis
		}); i >= 0 {
			page.Connections = slices.Delete(page.Connections, i, i+1)
		}

		var opened int64 = -1

		for _, tr := range page.H2 {
			if tr.Host == first.Host && (opened < 0 || tr.Millis < opened) {
				opened = tr.Millis
			}
		}

		if i := slices.IndexFunc(page.H2, func(tr *h2trace.Trace) bool {
			return tr.Host == first.Host && len(tr.Requests) == 0 && tr.Millis-opened <= unusedOpeningMillis
		}); i >= 0 {
			page.H2 = slices.Delete(page.H2, i, i+1)
		}
	}
}

// The connections page through mimicry opens the browser's connections.
// By default ("browser"): same hosts, protocols and requests per
// connection, the same coalescing (Firefox's declined connections
// included), and the 10 parallel HTTP/1.1 requests spread over 6
// connections. With Config.DisableCoalescing ("disabled", decision 0037):
// the same with every coalesced host on a connection of its own, and no
// connection opened only to be declined.
func TestConnectionsMatchBrowser(t *testing.T) {
	for _, name := range testProfiles(t) {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			p, err := loadProfile(name)
			if err != nil {
				t.Fatal(err)
			}

			want, err := loadPages(t, p, "connections", ".pagetrace.json.gz")
			if err != nil {
				t.Fatal(err)
			}

			dropUnusedOpenings(p, "connections", want)

			for _, disabled := range []bool{false, true} {
				mode := "browser"
				if disabled {
					mode = "disabled"
				}

				t.Run(mode, func(t *testing.T) {
					t.Parallel()

					s := startPageWith(t, p, server.Connections, func(cfg *mimicry.Config) {
						cfg.DisableCoalescing = disabled
					})
					hosts, _, _ := server.Connections.MultiHost()
					page := s.url(hosts[0], "/")
					s.send(http.MethodGet, page, mimicry.Request{}, nil, "")

					from, err := url.Parse(page)
					if err != nil {
						t.Fatal(err)
					}

					for _, st := range server.ConnectionsSteps() {
						time.Sleep(300 * time.Millisecond)
						connectionsStep(t, s, from, st)
					}

					got := s.finish(s.url(hosts[0], "/done"))
					gotConns, gotGroups := connectionsSeen(got, nil), connectionsGrouping(got)
					skip := connectionsPreconnects[gapSource(connectionsPreconnects, capture.Source(p, "connections"))]

					for i, w := range want {
						wc, wg := connectionsSeen(w, skip), connectionsGrouping(w)
						if disabled {
							wc, wg = uncoalesced(w, skip)
						}

						if !slices.Equal(gotConns, wc) {
							t.Errorf("sample %d: connections differ:\n got %q\nwant %q", i+1, gotConns, wc)
						}

						if !slices.Equal(gotGroups, wg) {
							t.Errorf("sample %d: requests per connection differ:\n got %q\nwant %q", i+1, gotGroups, wg)
						}
					}
				})
			}
		})
	}
}

// uncoalesced is connectionsSeen and connectionsGrouping for page with
// every host on its own HTTP/2 connection: the requests a browser's
// connection carried for other hosts on connections of their own, and the
// connections it carried nothing on (Firefox's declined ones) left out.
// HTTP/1.1 connections are as the browser's.
func uncoalesced(page *capture.Page, skip []string) (conns, groups []string) {
	byHost := map[string][]string{}

	for _, tr := range page.H2 {
		if len(tr.Requests) == 0 {
			continue
		}

		for _, r := range h2Requests(tr) {
			host, _, _ := strings.Cut(r, " ")

			byHost[host] = append(byHost[host], r)
		}
	}

	for host, reqs := range byHost {
		conns = append(conns, fmt.Sprintf("%s h2 %d", host, len(reqs)))
		groups = append(groups, host+": "+strings.Join(reqs, ", "))
	}

	for _, c := range connectionsSeen(page, skip) {
		if !strings.Contains(c, " h2 ") {
			conns = append(conns, c)
		}
	}

	for _, g := range connectionsGrouping(page) {
		if strings.HasPrefix(g, "http/1.1: ") {
			groups = append(groups, g)
		}
	}

	slices.Sort(conns)
	slices.Sort(groups)

	return conns, groups
}

// connectionsStep makes st's requests as the page does: no-cors fetches
// with credentials, all at once. They start in the page's order, a few
// milliseconds apart, so they reach the connection pool in that order
// (the page makes them in one synchronous loop).
func connectionsStep(t *testing.T, s *pageSession, from *url.URL, st server.ConnectionsStep) {
	t.Helper()

	var wg sync.WaitGroup
	for _, label := range st.Labels {
		target := s.url(st.Host, "/c/"+label)
		wg.Go(func() {
			req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, target, nil)
			if err != nil {
				t.Error(err)

				return
			}

			resp, err := s.client.Do(mimicry.With(req, mimicry.Request{
				Kind:        mimicry.Fetch,
				From:        from,
				NoCORS:      true,
				Credentials: mimicry.CredentialsInclude,
			}))
			if err != nil {
				t.Errorf("%s: %v", label, err)

				return
			}

			_, _ = io.Copy(io.Discard, resp.Body)
			_ = resp.Body.Close()
		})
		time.Sleep(20 * time.Millisecond)
	}

	wg.Wait()
}

// connectionsSeen lists page's connections as "host protocol requests",
// sorted, leaving out one unused connection to each host in skip.
func connectionsSeen(page *capture.Page, skip []string) []string {
	skip = slices.Clone(skip)

	var out []string

	for _, c := range page.Connections {
		if i := slices.Index(skip, c.Host); i >= 0 && c.Requests == 0 {
			skip = slices.Delete(skip, i, i+1)
			continue
		}

		out = append(out, fmt.Sprintf("%s %s %d", c.Host, c.Protocol, c.Requests))
	}

	slices.Sort(out)

	return out
}

// connectionsGrouping lists, sorted, each connection's requests: on an
// HTTP/2 connection, each request's host and path in stream order, or
// the frames of one that carried none; on an HTTP/1.1 one, whether each
// request, in order, was among the first six the page made ("early") or
// the four after ("late"), which go out as connections free up.
func connectionsGrouping(page *capture.Page) []string {
	labels := map[int][]string{}

	var conns []int

	for _, r := range page.H1 {
		_, rest, _ := strings.Cut(r.Line, " ")
		target, _, _ := strings.Cut(rest, " ")
		label := strings.TrimPrefix(target, "/c/")

		if !slices.Contains(conns, r.Conn) {
			conns = append(conns, r.Conn)
		}

		labels[r.Conn] = append(labels[r.Conn], label)
	}

	out := make([]string, 0, len(page.H2)+len(conns))
	for _, tr := range page.H2 {
		out = append(out, tr.Host+": "+strings.Join(h2Requests(tr), ", "))
	}

	parallel := server.ConnectionsSteps()[len(server.ConnectionsSteps())-1].Labels
	for _, c := range conns {
		var row []string
		for _, l := range labels[c] {
			switch i := slices.Index(parallel, l); {
			case i < 0:
				row = append(row, l)
			case i < 6:
				row = append(row, "early")
			default:
				row = append(row, "late")
			}
		}

		out = append(out, "http/1.1: "+strings.Join(row, " "))
	}

	slices.Sort(out)

	return out
}

// h2Requests are tr's requests in stream order as "host path", or, if it
// carried none, its frame types.
func h2Requests(tr *h2trace.Trace) []string {
	if len(tr.Requests) == 0 {
		frames := make([]string, 0, len(tr.Frames))
		for _, f := range tr.Frames {
			frames = append(frames, f.Type)
		}

		return []string{
			"no requests (" + strings.Join(frames, " ") + ")",
		}
	}

	reqs := slices.Clone(tr.Requests)
	slices.SortFunc(reqs, func(a, b h2trace.Request) int {
		return int(a.Stream) - int(b.Stream)
	})

	out := make([]string, 0, len(reqs))
	for _, r := range reqs {
		authority := ""
		for _, ins := range r.Instructions {
			if ins.Name == ":authority" {
				authority = ins.Value
			}
		}

		host, _, err := net.SplitHostPort(authority)
		if err != nil {
			host = authority
		}

		out = append(out, host+" "+r.Path)
	}

	return out
}

// stubResolver is a resolver answering as the capture machines' DNS does
// (dnsstub): every name under .test is 127.0.0.1, where the test servers
// listen, and the ech page's hosts have its HTTPS records.
func stubResolver(t *testing.T) *net.Resolver {
	t.Helper()

	return stubResolverFor(t, nil)
}

// stubResolverFor is stubResolver telling srv, when set, of every lookup
// of a name under .test (server.Server.DNSQuery).
func stubResolverFor(t *testing.T, srv *server.Server) *net.Resolver {
	t.Helper()

	addr := stubDNSFor(t, srv)

	return &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, "udp", addr)
		},
	}
}

// stubDNSFor serves stubResolverFor's answers until the test ends and
// returns the stub's UDP address (mimicry-core's Config.dns_server).
func stubDNSFor(t *testing.T, srv *server.Server) string {
	t.Helper()

	pc, err := (&net.ListenConfig{}).ListenPacket(t.Context(), "udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	cfg := dnsstub.Config{
		Answer: netip.AddrFrom4([4]byte{127, 0, 0, 1}),
		HTTPS:  server.ECHRecord,
	}
	if srv != nil {
		cfg.OnQuery = srv.DNSQuery
	}

	done := make(chan error, 1)

	go func() {
		// Serve stops as the test ends, before its cleanups run.
		done <- dnsstub.Serve(t.Context(), pc, cfg)
	}()

	t.Cleanup(func() {
		if err := <-done; err != nil {
			t.Error(err)
		}
	})

	return pc.LocalAddr().String()
}
