// Package dist fetches a browser's own build, of the version a capture
// needs, from its vendor, and unpacks it into a directory of its own beside
// whatever the machine has installed (decision 0071). cmd/capture runs it
// on the machine the browser is captured on (-install), so a refresh does
// not depend on which version that machine happens to have, and no update
// lands in the middle of a run.
//
// Chrome comes from Google's update server (macOS, Windows) or its apt
// repository (Linux), Edge from Microsoft's update services (macOS,
// Windows) or apt repository (Linux), Brave from its GitHub releases and
// Firefox from Mozilla's archive. Each download is checked against the
// SHA-256 its vendor publishes over HTTPS; on macOS and Windows the unpacked browser is then
// checked against its vendor's code signature too. Safari comes with macOS
// and cannot be fetched.
package dist

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// The browsers dist fetches, by the capture tool's names.
const (
	Chrome  = "chrome"
	Edge    = "edge"
	Brave   = "brave"
	Firefox = "firefox"
)

// Browsers are the browsers dist fetches.
func Browsers() []string {
	return []string{Chrome, Edge, Brave, Firefox}
}

// Release is one build of a browser for one OS, as its vendor serves it.
type Release struct {
	Browser string `json:"browser"`
	// OS is a GOOS: darwin, windows or linux.
	OS string `json:"os"`
	// Version is the browser's own version: four parts for Chrome and
	// Edge, Brave's three (1.101.63), Firefox's (162.0, 162.0.1).
	Version string `json:"version"`
	// Chromium is the Chromium version a Brave release is built on, ""
	// for the others.
	Chromium string `json:"chromium,omitempty"`
	URL      string `json:"url"`
	// SHA256 is the download's digest as its vendor publishes it, in
	// lowercase hex.
	SHA256 string `json:"sha256"`
	// Kind is the download's format: dmg, pkg, exe, zip, deb, tar.xz or
	// tar.bz2.
	Kind string `json:"kind"`
}

// Major is the major version a profile of the release is named by:
// Chromium's for Brave.
func (r *Release) Major() string {
	v := r.Version
	if r.Chromium != "" {
		v = r.Chromium
	}

	head, _, _ := strings.Cut(v, ".")

	return head
}

// Client resolves and fetches releases. Its endpoints are the vendors'
// own; tests point them elsewhere.
type Client struct {
	// HTTP fetches everything. Metadata requests get their own timeout;
	// downloads, hundreds of megabytes, only the caller's context.
	HTTP *http.Client

	omaha          string
	chromiumDash   string
	chromeApt      string
	edgeProducts   string
	edgeContent    string
	edgeApt        string
	braveReleases  string
	firefoxDetails string
	firefoxArchive string
}

// New returns a Client of the vendors' endpoints.
func New() *Client {
	return &Client{
		HTTP:           &http.Client{},
		omaha:          "https://tools.google.com/service/update2",
		chromiumDash:   "https://chromiumdash.appspot.com/fetch_releases",
		chromeApt:      "https://dl.google.com/linux/chrome/deb/",
		edgeProducts:   "https://edgeupdates.microsoft.com/api/products",
		edgeContent:    "https://msedge.api.cdp.microsoft.com/api/v1.1/internal/contents/Browser/namespaces/Default/names/",
		edgeApt:        "https://packages.microsoft.com/repos/edge/",
		braveReleases:  "https://api.github.com/repos/brave/brave-browser/releases",
		firefoxDetails: "https://product-details.mozilla.org/1.0/",
		firefoxArchive: "https://archive.mozilla.org/pub/firefox/releases/",
	}
}

// ErrUnsupported is a browser dist does not fetch for an OS.
var ErrUnsupported = errors.New("not fetched by dist")

// Resolve finds the release of browser for goos that want names: "" for
// the newest stable release its vendor serves, a major version ("160";
// Chromium's for Brave) for the newest of that major, or an exact version
// (Brave's own: "1.101.63").
func (c *Client) Resolve(ctx context.Context, browser, goos, want string) (*Release, error) {
	w, err := parseWant(want)
	if err != nil {
		return nil, err
	}

	var r *Release

	switch browser {
	case Chrome:
		r, err = c.chrome(ctx, goos, w)
	case Edge:
		r, err = c.edge(ctx, goos, w)
	case Brave:
		r, err = c.brave(ctx, goos, w)
	case Firefox:
		r, err = c.firefox(ctx, goos, w)
	default:
		return nil, fmt.Errorf("%s: %w", browser, ErrUnsupported)
	}

	if err != nil {
		return nil, fmt.Errorf("%s %s for %s: %w", browser, w, goos, err)
	}

	return r, nil
}

// want is what a caller asks for: the newest stable release (both zero),
// the newest of a major, or one exact version.
type want struct {
	major int
	exact string
}

func (w want) String() string {
	switch {
	case w.exact != "":
		return w.exact
	case w.major != 0:
		return strconv.Itoa(w.major)
	}

	return "(newest stable)"
}

// matches reports whether version, of major major, is what w asks for.
func (w want) matches(version string, major int) bool {
	switch {
	case w.exact != "":
		return version == w.exact
	case w.major != 0:
		return major == w.major
	}

	return true
}

var versionPattern = regexp.MustCompile(`^\d+(\.\d+)+$`)

func parseWant(s string) (want, error) {
	if s == "" {
		return want{}, nil
	}

	if n, err := strconv.Atoi(s); err == nil && n > 0 {
		return want{major: n}, nil
	}

	if !versionPattern.MatchString(s) {
		return want{}, fmt.Errorf("version %q: want a major version (160) or an exact one (160.0.8195.19)", s)
	}

	return want{exact: s}, nil
}

// majorOf is version's leading number, 0 if it has none.
func majorOf(version string) int {
	head, _, _ := strings.Cut(version, ".")
	n, _ := strconv.Atoi(head)

	return n
}

// compareVersions orders dotted versions part by part, numerically; a
// part that is no number sorts as 0.
func compareVersions(a, b string) int {
	as, bs := strings.Split(a, "."), strings.Split(b, ".")
	for i := range max(len(as), len(bs)) {
		var x, y int
		if i < len(as) {
			x, _ = strconv.Atoi(as[i])
		}

		if i < len(bs) {
			y, _ = strconv.Atoi(bs[i])
		}

		if x != y {
			return x - y
		}
	}

	return 0
}

// newestFirst sorts versions from the newest.
func newestFirst(versions []string) {
	slices.SortFunc(versions, func(a, b string) int {
		return compareVersions(b, a)
	})
}

// metadataTimeout bounds each metadata request.
const metadataTimeout = 30 * time.Second

// maxMetadata bounds a metadata response: Brave's 100 releases with their
// assets are a few megabytes.
const maxMetadata = 32 << 20

// fetch makes the request and returns its body, which must come with 200.
func (c *Client) fetch(ctx context.Context, req *http.Request) ([]byte, error) {
	body, _, err := c.fetchHeader(ctx, req)

	return body, err
}

// fetchHeader is fetch, also returning the response's header.
func (c *Client) fetchHeader(ctx context.Context, req *http.Request) ([]byte, http.Header, error) {
	ctx, cancel := context.WithTimeout(ctx, metadataTimeout)
	defer cancel()

	req.Header.Set("User-Agent", "mimicry-harness (github.com/roachadam/mimicry)")

	resp, err := c.HTTP.Do(req.WithContext(ctx))
	if err != nil {
		return nil, nil, err
	}

	defer func() {
		_ = resp.Body.Close()
	}()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxMetadata))
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", req.URL, err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, nil, fmt.Errorf("%s: %s", req.URL, resp.Status)
	}

	return body, resp.Header, nil
}

// get fetches url.
func (c *Client) get(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	return c.fetch(ctx, req)
}

// getJSON fetches url and decodes it into v.
func (c *Client) getJSON(ctx context.Context, url string, v any) error {
	body, err := c.get(ctx, url)
	if err != nil {
		return err
	}

	if err := json.Unmarshal(body, v); err != nil {
		return fmt.Errorf("%s: %w", url, err)
	}

	return nil
}

// getPage fetches url and decodes it into v, returning the next page's
// URL from the Link header, "" if there is none.
func (c *Client) getPage(ctx context.Context, url string, v any) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}

	body, header, err := c.fetchHeader(ctx, req)
	if err != nil {
		return "", err
	}

	if err := json.Unmarshal(body, v); err != nil {
		return "", fmt.Errorf("%s: %w", url, err)
	}

	return nextLink(header.Get("Link")), nil
}

// nextLink is the URL of a Link header's rel="next" entry, "" if none.
func nextLink(header string) string {
	for part := range strings.SplitSeq(header, ",") {
		if !strings.Contains(part, `rel="next"`) {
			continue
		}

		start, end := strings.IndexByte(part, '<'), strings.IndexByte(part, '>')
		if start >= 0 && end > start {
			return part[start+1 : end]
		}
	}

	return ""
}
