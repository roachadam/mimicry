package capture

import (
	"fmt"
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/roachadam/mimicry/internal/harness/internal/h2trace"
	"github.com/roachadam/mimicry/profile"
	"github.com/roachadam/mimicry/profiles"
)

// Source names the profile whose captures of scenario a profile is checked
// against: the one its capturesFrom names (decision 0035), or the profile
// itself. cmd/profilegen refuses chains, so this never needs following.
func Source(p *profile.Spec, scenario string) string {
	if from, ok := p.CapturesFrom[scenario]; ok {
		return from
	}

	return p.Name
}

// Inherited returns Source's answer for p's scenario and, when it is another
// profile, the Rewriter that brings that profile's captures to p's version.
// The other profile is a built-in one; its captures were taken under its
// version.
func Inherited(p *profile.Spec, scenario string) (string, *Rewriter, error) {
	source := Source(p, scenario)
	if source == p.Name {
		// An in-place refresh keeps the captures of scenarios it cannot
		// recapture (clicks, proxy credentials, SOCKS4) from the previous
		// patch version. Rewrite their version tokens to the profile's, as
		// for an inherited capture; tokens of other major versions (another
		// client's user agent in the page) stay.
		return source, newSelfRewriter(p), nil
	}

	from, err := profiles.ByName(source)
	if err != nil {
		return "", nil, fmt.Errorf("%s inherits %s: %w", p.Name, scenario, err)
	}

	return source, NewRewriter(from.Spec(), p), nil
}

// suffixes are the kinds of capture file, longest first where one ends
// another.
var suffixes = []string{
	".pagetrace.json.gz",
	".h2trace.json.gz",
	".h1trace.json.gz",
	".h2trace.json",
	".h1trace.json",
	".proxytrace.json",
	".proxytls.json.gz",
	".clientauth.json",
	".clienthello",
	".json",
}

// localRoots marks a capture taken with the capture CA among the browser's
// local roots (cmd/capture's -h3-local-roots), the same scenario otherwise.
const localRoots = ".local-roots"

// forTesting marks a capture taken with a browser's testing build, not the
// branded browser (<name>.<scenario>.chrome-for-testing<suffix>): no
// scenario's capture, it feeds only the network stack's fields, which the
// testing build shares with the brand (http2.openingRecords,
// http1.uploadRecords, tls.trailingDotSni, http3.qpack.resumed; decisions
// 0042, 0052), for a version no longer installable as the brand.
const forTesting = ".chrome-for-testing"

// ScenarioOf returns the scenario of a capture file of the profile name
// (<name>[.<scenario>][.local-roots]<suffix>, DefaultScenario without a
// scenario part), and false for a file that is not one.
func ScenarioOf(name, file string) (string, bool) {
	sc, _, ok := splitFile(name, file)
	return sc, ok
}

// splitFile returns a capture file's scenario and kind (its suffix).
func splitFile(name, file string) (string, string, bool) {
	rest, ok := strings.CutPrefix(filepath.Base(file), name+".")
	if !ok {
		return "", "", false
	}

	rest = "." + rest
	for _, s := range suffixes {
		if sc, ok := strings.CutSuffix(rest, s); ok {
			if strings.HasSuffix(sc, forTesting) {
				return "", "", false
			}

			sc = strings.TrimSuffix(sc, localRoots)
			if sc == "" {
				return DefaultScenario, s, true
			}

			return strings.TrimPrefix(sc, "."), s, true
		}
	}

	return "", "", false
}

// File is one capture file a profile is checked against.
type File struct {
	Path     string
	Scenario string
	// Source is the profile that took it: the profile itself or the one
	// it inherits the scenario from. Rewriter is nil for its own.
	Source   string
	Rewriter *Rewriter
}

// Files lists every capture file in dir of the kind suffix (".h2trace.json")
// that p is checked against: its own for the scenarios it does not inherit,
// and its sources' for those it does, sorted by path.
func Files(dir string, p *profile.Spec, suffix string) ([]File, error) {
	names := []string{p.Name}
	for _, from := range p.CapturesFrom {
		if !slices.Contains(names, from) {
			names = append(names, from)
		}
	}

	var out []File
	for _, name := range names {
		matches, err := filepath.Glob(filepath.Join(dir, name+".*"+strings.TrimPrefix(suffix, ".")))
		if err != nil {
			return nil, err
		}

		for _, path := range matches {
			sc, kind, ok := splitFile(name, path)
			if !ok || kind != suffix {
				continue
			}

			source, rw, err := Inherited(p, sc)
			if err != nil {
				return nil, err
			}

			if source != name {
				continue
			}

			out = append(out, File{
				Path:     path,
				Scenario: sc,
				Source:   source,
				Rewriter: rw,
			})
		}
	}

	slices.SortFunc(out, func(a, b File) int {
		return strings.Compare(a.Path, b.Path)
	})

	return out, nil
}

// Rewriter brings captures taken under one browser version to another's by
// changing only the version tokens in header values, and accept-encoding,
// which a version may extend, so any other difference still shows; from
// another platform (Safari on macOS for Safari, Chrome or Firefox on
// iOS, internal/platform) or another browser (Safari for Chrome or Firefox
// on iOS; Chrome for Edge's first profile, in cmd/refresh's report) it
// also changes the user agent whole. A nil Rewriter changes nothing.
type Rewriter struct {
	tokens  *regexp.Regexp
	replace map[string]string
	// sameMajor matches this browser's version tokens of the profile's
	// major version, for a profile's own older captures (in-place refresh).
	sameMajor *regexp.Regexp
	majorTo   map[string]string
	chFrom    string
	chTo      string
	uaFrom    string
	uaTo      string
	aeFrom    string
	aeTo      string
	fromName  string
	toName    string
}

// versionTokens are the parts of each browser's user agent that carry its
// version: Chrome/155.0.0.0, rv:158.0 and Firefox/158.0, Version/27.0.1,
// Edge's Chrome/156.0.0.0 and Edg/156.0.0.0, and Brave's Chrome/157.0.0.0
// (Chrome's user agent). On iOS CriOS/160.0.8195.43 and FxiOS/162.1.1, and
// the iOS version Chrome names (iPhone OS 27_3_1; the others' is frozen).
var versionTokens = map[string][]string{
	"chrome":  {`Chrome/[0-9][0-9.]*`, `iPhone OS [0-9][0-9_]*`, `CriOS/[0-9][0-9.]*`},
	"edge":    {`Chrome/[0-9][0-9.]*`, `Edg/[0-9][0-9.]*`},
	"brave":   {`Chrome/[0-9][0-9.]*`},
	"firefox": {`rv:[0-9][0-9.]*`, `Firefox/[0-9][0-9.]*`, `FxiOS/[0-9][0-9.]*`},
	"safari":  {`Version/[0-9][0-9.]*`},
}

// newSelfRewriter normalizes version tokens of p's own major version (a
// skipped scenario kept from the previous patch of the same profile).
func newSelfRewriter(p *profile.Spec) *Rewriter {
	if p.Browser != "safari" {
		return nil
	}

	toUA := headerValue(p, "user-agent")
	if toUA == "" {
		return nil
	}

	targets := map[string]string{}
	seen := map[string]bool{}

	for _, pattern := range versionTokens[p.Browser] {
		re := regexp.MustCompile(pattern)

		cur := re.FindString(toUA)
		if cur == "" {
			continue
		}

		// Separate the version token's prefix (Version/, Chrome/, rv:,
		// Firefox/, Edg/) and its first component. Rewrite only tokens of
		// the same major version, as an in-place refresh keeps skipped
		// scenarios from an older patch of this profile; another client's
		// user agent in a page keeps its version.
		i := strings.LastIndexAny(cur, "/:")
		if i < 0 {
			continue
		}

		prefix, ver := cur[:i+1], cur[i+1:]

		major, _, hasDot := strings.Cut(ver, ".")
		if !hasDot || major == "" {
			continue
		}

		pat := regexp.QuoteMeta(prefix+major) + `[0-9.]*`
		if seen[pat] {
			continue
		}

		seen[pat] = true

		targets[pat] = cur
	}

	if len(targets) == 0 {
		return nil
	}

	alts := slices.Sorted(maps.Keys(targets))

	return &Rewriter{
		sameMajor: regexp.MustCompile(strings.Join(alts, "|")),
		majorTo:   targets,
	}
}

// NewRewriter returns the Rewriter from the captures of from to to's
// version, nil if from is nil or the same profile. Tokens come from each
// profile's user-agent; sec-ch-ua, whose brand order also changes with the
// major version, is mapped whole, and so is user-agent when from is on
// another platform or another browser. accept-encoding is mapped where it
// is the whole value of the navigation's (Safari 26.6.2 on the iPhone adds
// zstd to macOS Safari 26.2's), not the other lists' (plain HTTP's has no
// br).
func NewRewriter(from, to *profile.Spec) *Rewriter {
	if from == nil || from.Name == to.Name {
		return nil
	}

	r := &Rewriter{
		replace:  make(map[string]string),
		chFrom:   headerValue(from, "sec-ch-ua"),
		chTo:     headerValue(to, "sec-ch-ua"),
		aeFrom:   headerValue(from, "accept-encoding"),
		aeTo:     headerValue(to, "accept-encoding"),
		fromName: from.Name,
		toName:   to.Name,
	}
	fromUA, toUA := headerValue(from, "user-agent"), headerValue(to, "user-agent")

	if from.Platform != to.Platform || from.Browser != to.Browser {
		r.uaFrom, r.uaTo = fromUA, toUA
	}

	var patterns []string

	for _, pattern := range versionTokens[to.Browser] {
		re := regexp.MustCompile(pattern)
		old, cur := re.FindString(fromUA), re.FindString(toUA)

		if old != "" && cur != "" && old != cur {
			r.replace[old] = cur

			patterns = append(patterns, pattern)
		}
	}

	if len(patterns) > 0 {
		r.tokens = regexp.MustCompile(strings.Join(patterns, "|"))
	}

	return r
}

// headerValue returns p's navigation's value of the header name, from its
// HTTP/2 list or else its HTTP/1.1 one; "" if it sends none.
func headerValue(p *profile.Spec, name string) string {
	lists := [][]profile.Header{p.Headers}
	if p.HTTP1 != nil {
		lists = append(lists, p.HTTP1.Headers)
	}

	for _, list := range lists {
		for _, h := range list {
			if strings.EqualFold(h.Name, name) && h.Value != "" {
				return h.Value
			}
		}
	}

	return ""
}

// String describes the rewrite for logs: "chrome-155-macos → chrome-156-macos".
func (r *Rewriter) String() string {
	if r == nil {
		return "none"
	}

	return r.fromName + " → " + r.toName
}

// Value rewrites one header value, or a header line, request line or
// CONNECT line containing one.
func (r *Rewriter) Value(s string) string {
	if r == nil {
		return s
	}

	if r.chFrom != "" && r.chTo != "" && r.chFrom != r.chTo {
		s = strings.ReplaceAll(s, r.chFrom, r.chTo)
	}

	if r.uaFrom != "" && r.uaTo != "" && r.uaFrom != r.uaTo {
		s = strings.ReplaceAll(s, r.uaFrom, r.uaTo)
	}

	s = r.acceptEncoding(s)

	if r.tokens != nil {
		s = r.tokens.ReplaceAllStringFunc(s, func(m string) string {
			if to, ok := r.replace[m]; ok {
				return to
			}

			return m
		})
	}

	if r.sameMajor != nil {
		s = r.sameMajor.ReplaceAllStringFunc(s, func(m string) string {
			for pat, to := range r.majorTo {
				if strings.HasPrefix(m, strings.TrimSuffix(pat, `[0-9.]*`)) {
					return to
				}
			}

			return m
		})
	}

	return s
}

// acceptEncoding maps s, an accept-encoding value or line whose value is the
// navigation's of the captures' profile, to the profile's.
func (r *Rewriter) acceptEncoding(s string) string {
	if r.aeFrom == "" || r.aeTo == "" || r.aeFrom == r.aeTo {
		return s
	}

	if s == r.aeFrom {
		return r.aeTo
	}

	name, value, ok := strings.Cut(s, ": ")
	if ok && strings.EqualFold(name, "accept-encoding") && value == r.aeFrom {
		return name + ": " + r.aeTo
	}

	return s
}

// Lines rewrites header lines in place.
func (r *Rewriter) Lines(lines []string) {
	if r == nil {
		return
	}

	for i := range lines {
		lines[i] = r.Value(lines[i])
	}
}

// Traces rewrites each decoded header value of HTTP/2 traces in place. The
// encoded blocks keep their captured bytes, which HPACK reproduction reads.
func (r *Rewriter) Traces(traces []*h2trace.Trace) {
	if r == nil {
		return
	}

	for _, t := range traces {
		for i := range t.Requests {
			ins := t.Requests[i].Instructions
			for j := range ins {
				ins[j].Value = r.Value(ins[j].Value)
			}
		}
	}
}

// H1 rewrites HTTP/1.1 requests in place.
func (r *Rewriter) H1(reqs []H1Request) {
	if r == nil {
		return
	}

	for i := range reqs {
		reqs[i].Line = r.Value(reqs[i].Line)
		r.Lines(reqs[i].Headers)
	}
}

// Proxy rewrites what reached a proxy in place: CONNECT lines.
func (r *Rewriter) Proxy(reqs []ProxyRequest) {
	if r == nil {
		return
	}

	for i := range reqs {
		r.Lines(reqs[i].Lines)
	}
}

// ProxyTLS rewrites the connections to an https:// proxy in place: each
// HTTP/2 connection's CONNECT header blocks, as Traces does. The
// ClientHellos carry no header value, so they stay as captured.
func (r *Rewriter) ProxyTLS(conns []ProxyTLS) {
	if r == nil {
		return
	}

	for i := range conns {
		if conns[i].H2 != nil {
			r.Traces([]*h2trace.Trace{
				conns[i].H2,
			})
		}
	}
}

// Pages rewrites page captures in place: HTTP/2 traces, HTTP/1.1 requests,
// and each QUIC connection's HTTP/3 field sections and QPACK encoder
// inserts. Encoded blocks keep their captured bytes (see Traces).
func (r *Rewriter) Pages(pages []*Page) {
	if r == nil {
		return
	}

	for _, p := range pages {
		r.Traces(p.H2)
		r.H1(p.H1)

		for _, c := range p.QUIC {
			if c.H3 == nil {
				continue
			}

			for i := range c.H3.Streams {
				enc := c.H3.Streams[i].Encoder
				for j := range enc {
					enc[j].Value = r.Value(enc[j].Value)
				}
			}

			for i := range c.H3.Requests {
				req := &c.H3.Requests[i]
				for j := range req.Section.Fields {
					req.Section.Fields[j].Value = r.Value(req.Section.Fields[j].Value)
				}

				if req.Trailers != nil {
					for j := range req.Trailers.Fields {
						req.Trailers.Fields[j].Value = r.Value(req.Trailers.Fields[j].Value)
					}
				}
			}
		}
	}
}
