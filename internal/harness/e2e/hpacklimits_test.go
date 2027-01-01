package e2e

import (
	"io"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/roachadam/mimicry"
	"github.com/roachadam/mimicry/internal/harness/internal/h2trace"
	"github.com/roachadam/mimicry/internal/harness/internal/server"
	"github.com/roachadam/mimicry/internal/harness/internal/testprofiles"
	"github.com/roachadam/mimicry/profile"
	"github.com/roachadam/mimicry/profiles"
)

// The hpack-limits pages through mimicry: the navigation, then each fetch()
// of the scenario's HPACKRequests with its page-set headers. The big block's
// HEADERS and CONTINUATION frames, all but its last, are as long as the
// browser's in every sample: the most each browser puts in one frame,
// whatever SETTINGS_MAX_FRAME_SIZE allows (64 KiB in hpack-limits-2048).
// Which probes enter the dynamic table is TestHPACKReproducesBrowserBlocks'.
func TestHPACKLimitsMatchBrowser(t *testing.T) {
	for _, name := range testProfiles(t) {
		t.Run(name, func(t *testing.T) {
			p, err := loadProfile(name)
			if err != nil {
				t.Fatal(err)
			}

			for _, sc := range []*server.Scenario{server.HPACKLimits, server.HPACKLimits2048} {
				t.Run(sc.Name, func(t *testing.T) {
					want, err := loadH2Traces(t, p, sc.Name)
					if err != nil {
						t.Fatal(err)
					}

					got := splitFrames(t, hpackPage(t, p, sc), "/big-block")
					for i, w := range want {
						if w := splitFrames(t, w, "/big-block"); got != w {
							t.Errorf("sample %d: /big-block's frames but its last\n got %s\nwant %s", i+1, got, w)
						}
					}
				})
			}
		})
	}
}

// The HPACK pages through mimicry's own connection, live: how each request
// of the page encodes, as the browser's did in every sample. The replay
// test (TestHPACKReproducesBrowserBlocks) gives the encoder the table size
// where the browser acknowledged the server's SETTINGS; this one checks that
// mimicry's connection gets there at the same point. So the navigation, the
// connection's first block, is compared field by field (before the server's
// SETTINGS land Chrome indexes into 4096 bytes of a 0-byte table), and for
// every request the size updates sent so far and its page-set headers. The
// navigation is left out where the browser acknowledged the SETTINGS before
// it: Firefox and Safari had opened that connection ahead of the request,
// which mimicry never does (decision 0023), and their connections opened
// for a request are the page replays' (TestHPACKReproducesBrowserBlocks).
// Other fields of later requests are left out: the test server's
// :authority is shorter than the capture host's, which moves evictions.
func TestHPACKRequestsMatchBrowser(t *testing.T) {
	for _, name := range testProfiles(t) {
		t.Run(name, func(t *testing.T) {
			p, err := loadProfile(name)
			if err != nil {
				t.Fatal(err)
			}

			for _, sc := range hpackScenarios {
				t.Run(sc.Name, func(t *testing.T) {
					want, err := loadH2Traces(t, p, sc.Name)
					if err != nil {
						t.Fatal(err)
					}

					got := hpackPage(t, p, sc)

					paths := []string{"/"}
					for _, r := range sc.HPACKRequests() {
						paths = append(paths, r.Path)
					}

					for i, w := range want {
						for j, path := range paths {
							if j == 0 && ackedFirst(w) {
								// The browser opened the connection ahead
								// of the navigation, which mimicry never
								// does (decision 0023), so the server's
								// SETTINGS were in before its first block.
								continue
							}

							g, wr := requestShape(t, got, path, j == 0), requestShape(t, w, path, j == 0)
							if g != wr {
								t.Errorf("sample %d: %s\n got %s\nwant %s", i+1, path, g, wr)
							}
						}
					}
				})
			}
		})
	}
}

// ackedFirst says whether the client acknowledged the server's SETTINGS
// before it sent its first HEADERS on tr's connection.
func ackedFirst(tr *h2trace.Trace) bool {
	for _, f := range tr.Frames {
		switch {
		case f.Type == "HEADERS":
			return false
		case f.Type == "SETTINGS" && f.Flags&0x1 != 0:
			return true
		}
	}

	return false
}

// hpackScenarios are the scenarios whose pages hpackPage sends.
var hpackScenarios = []*server.Scenario{
	server.HPACKLimits,
	server.HPACKLimits2048,
	server.HPACKLimits3000,
	server.HPACKLimits4095,
	server.HPACKTable0,
	server.HPACKTable65536,
	server.HPACKEvict,
}

// hpackPage sends sc's page through mimicry as p, on one connection: the
// navigation, then each fetch() of sc's HPACKRequests with its page-set
// headers. It returns the server's trace of that connection.
func hpackPage(t *testing.T, p *profile.Spec, sc *server.Scenario) *h2trace.Trace {
	t.Helper()

	base, tr, captures := captureClient(t, p, sc)
	client := &http.Client{Transport: tr}

	page, err := url.Parse(base + "/")
	if err != nil {
		t.Fatal(err)
	}

	send := func(path string, headers [][2]string, r mimicry.Request) {
		t.Helper()

		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, base+path, http.NoBody)
		if err != nil {
			t.Fatal(err)
		}

		for _, h := range headers {
			req.Header.Add(h[0], h[1])
		}

		resp, err := client.Do(mimicry.With(req, r))
		if err != nil {
			t.Fatal(err)
		}

		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
	}

	send("/", nil, mimicry.Request{})

	for _, r := range sc.HPACKRequests() {
		send(r.Path, r.Headers, mimicry.Request{
			Kind: mimicry.Fetch,
			From: page,
		})
	}

	tr.CloseIdleConnections()

	return (<-captures).Trace
}

// requestShape renders how path's first request in tr encodes: the table
// size updates the connection has sent by the end of its block, then the
// representation of each of its fields, by name. all keeps every field;
// otherwise only the page-set ones (x-hpack-*). The updates are counted
// from the connection's start because a browser's page fetches subresources
// between the navigation and the page's fetch()es, and Chromium signals a
// new size in its second block, whichever request that is.
func requestShape(t *testing.T, tr *h2trace.Trace, path string, all bool) string {
	t.Helper()

	i := slices.IndexFunc(tr.Requests, func(r h2trace.Request) bool {
		return r.Path == path
	})
	if i < 0 {
		t.Fatalf("no request for %s", path)
	}

	var sizes, fields []string

	for j, r := range tr.Requests[:i+1] {
		for _, in := range r.Instructions {
			switch {
			case in.Rep == h2trace.SizeUpdate:
				sizes = append(sizes, strconv.FormatUint(in.Size, 10))
			case j == i && (all || strings.HasPrefix(in.Name, "x-hpack-")):
				fields = append(fields, in.Name+"="+string(in.Rep))
			}
		}
	}

	slices.Sort(fields)

	return "size updates [" + strings.Join(sizes, " ") + "] fields [" + strings.Join(fields, " ") + "]"
}

// splitFrames renders the frames carrying path's header block in tr, all
// but the last: type and payload length each.
func splitFrames(t *testing.T, tr *h2trace.Trace, path string) string {
	t.Helper()

	i := slices.IndexFunc(tr.Requests, func(r h2trace.Request) bool {
		return r.Path == path
	})
	if i < 0 {
		t.Fatalf("no request for %s", path)
	}

	var frames []string

	for _, f := range tr.Frames {
		if f.Stream == tr.Requests[i].Stream && (f.Type == "HEADERS" || f.Type == "CONTINUATION") {
			frames = append(frames, f.Type+" "+strconv.FormatUint(uint64(f.Length), 10))
		}
	}

	if len(frames) == 0 {
		t.Fatalf("no frames for %s", path)
	}

	return "[" + strings.Join(frames[:len(frames)-1], ", ") + "]"
}

// hpackLimitsCaptured are the profiles with captures of hpack-limits and
// hpack-limits-2048: macOS 27.3.1 on 2026-12-30 (Edge and Brave on
// 2026-12-31); Windows 10 and Linux (WSL2, Ubuntu 24.04) on 2026-12-31.
var hpackLimitsCaptured = []string{
	"brave-159-macos",
	"chrome-159-macos",
	"edge-159-macos",
	"firefox-162-macos",
	"safari-27-macos",
	"chrome-159-windows",
	"edge-159-windows",
	"brave-159-windows",
	"firefox-162-windows",
	"chrome-159-linux",
	"edge-159-linux",
	"brave-159-linux",
	"firefox-162-linux",
	"chrome-160-ios",
	"firefox-162-ios",
	"safari-27-ios",
}

// withHPACKLimitsMissing adds to missing an entry for each HPACK scenario
// (hpackScenarios) of every other built-in profile, older iPhone ones
// included (server.IOSScenarios lists these scenarios, so missingWhy would
// expect them), and of the synthetic inheriting one.
func withHPACKLimitsMissing(missing map[string]string) map[string]string {
	const why = "hpack-limits was not captured for this profile (hpackLimitsCaptured lists the profiles it was, 2026-12-30 and 2026-12-31)"

	for _, name := range append(profiles.Names(), testprofiles.InheritingName) {
		if slices.Contains(hpackLimitsCaptured, name) {
			continue
		}

		for _, sc := range hpackScenarios {
			missing[name+"."+sc.Name+".h2trace.json.gz"] = why
		}
	}

	return missing
}
