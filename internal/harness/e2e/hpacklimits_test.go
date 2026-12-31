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

					got := splitFrames(t, (<-captures).Trace, "/big-block")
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
}

// withHPACKLimitsMissing adds to missing an entry for each hpack-limits
// scenario of every other built-in profile but the iPhone's, which
// missingWhy covers, and of the synthetic inheriting one.
func withHPACKLimitsMissing(missing map[string]string) map[string]string {
	const why = "hpack-limits was not captured for this profile (hpackLimitsCaptured lists the profiles it was, 2026-12-30 and 2026-12-31)"

	for _, name := range append(profiles.Names(), testprofiles.InheritingName) {
		if slices.Contains(hpackLimitsCaptured, name) || strings.HasSuffix(name, "-ios") {
			continue
		}

		for _, sc := range []*server.Scenario{server.HPACKLimits, server.HPACKLimits2048} {
			missing[name+"."+sc.Name+".h2trace.json.gz"] = why
		}
	}

	return missing
}
