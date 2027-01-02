// Package e2e proves the profiles against the real browsers: each test
// replays a browser's captures (internal/harness/testdata/captures) through
// mimicry and fails on any difference not pinned as a known gap.
//
// Tests check the profiles MIMICRY_PROFILES selects (testprofiles, decision
// 0035), against their own captures or those capturesFrom names. Gap tables
// are keyed by the profile that took the capture and listed in
// profiles/evidence/gaps.md (Not covered by any claim); they apply to a newer version's captures too, until
// it has entries of its own (gapSource). A pinned gap that stops appearing fails, except in six
// tables that never check that they were used: redirectsLineGaps (it only
// logs), redirectsSampleGaps, redirectsMerged, connectionsPreconnects,
// raceCookieLabels and clientCertH1Resumes.
// Timer-driven behaviour is tested in internal/h2 with a fake clock, not
// here.
package e2e

import (
	"encoding/json"
	"errors"
	"io/fs"
	"maps"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/roachadam/mimicry/internal/harness/internal/capture"
	"github.com/roachadam/mimicry/internal/harness/internal/gaprule"
	"github.com/roachadam/mimicry/internal/harness/internal/h2trace"
	"github.com/roachadam/mimicry/internal/harness/internal/quictrace"
	"github.com/roachadam/mimicry/internal/harness/internal/server"
	"github.com/roachadam/mimicry/internal/harness/internal/testprofiles"
	"github.com/roachadam/mimicry/profile"
	"github.com/roachadam/mimicry/profiles"
)

const captureDir = "../testdata/captures/"

// testProfiles names the profiles each test checks: the newest of each
// browser on each platform, every supported one with MIMICRY_PROFILES=all, or those it lists
// (testprofiles, decision 0035).
func testProfiles(t testing.TB) []string {
	t.Helper()

	names, err := testprofiles.Names()
	if err != nil {
		t.Fatal(err)
	}

	return names
}

// loadProfile returns a copy of the profile under test called name, its
// Accept-Language farbling off (profile.Context.AcceptLanguageQ): the
// tests compare mimicry's requests with the samples unfarbled (the
// loaders below, capture.UnfarblePages), and TestAcceptLanguageFarbling
// checks the farbling on its own.
func loadProfile(name string) (*profile.Spec, error) {
	p, _, err := testprofiles.Load(name)

	s := p.Spec()
	if s.Context != nil {
		s.Context.AcceptLanguageQ = nil
	}

	return s, err
}

// checked returns s checked, for a client: when s is a profile under test
// unchanged, that profile itself, since profiles of equal content share
// one copy.
func checked(s *profile.Spec) profile.Profile {
	return profile.Profile{}.With(func(e *profile.Spec) {
		*e = *s
	})
}

// capturePath resolves p's capture of scenario (rest is what follows the
// scenario in the file name: ".pagetrace.json.gz", ".local-roots.h2trace.json")
// through capturesFrom: its own, or the earlier profile's it inherits with
// the Rewriter to its version. It returns the file name too, the key of
// missingCaptures.
func capturePath(t testing.TB, p *profile.Spec, scenario, rest string) (string, string, *capture.Rewriter) {
	t.Helper()

	source, rw, err := capture.Inherited(p, scenario)
	if err != nil {
		t.Fatal(err)
	}

	file := source + rest
	if scenario != capture.DefaultScenario {
		file = source + "." + scenario + rest
	}

	if source != p.Name {
		t.Logf("%s: %s inherited, versions rewritten %s", scenario, file, rw)
	}

	return captureDir + file, file, rw
}

// loadPages reads p's page capture of scenario as loadSamples does, rewritten
// to p's version where inherited, skipping the test when the capture is
// one known missing (missingWhy).
func loadPages(t testing.TB, p *profile.Spec, scenario, rest string) ([]*capture.Page, error) {
	t.Helper()

	path, file, rw := capturePath(t, p, scenario, rest)
	skipIfMissing(t, path, file)

	pages, err := capture.LoadPages(path)
	if err != nil {
		return nil, err
	}

	rw.Pages(pages)
	capture.UnfarblePages(p.Browser, pages)
	dropSideConnections(p, pages)

	return pages, nil
}

// gapSource is the source whose entries of gaps, a list by the profile that
// took a capture, apply to source: its own, or without any those of the
// newest older version of its browser on its platform, since a known gap
// lasts until mimicry closes it, or for a desktop Firefox with neither
// firefox-158-macos's, whose gaps every platform shows.
func gapSource[V any](gaps map[string]V, source string) string {
	has := func(s string) bool {
		_, ok := gaps[s]

		return ok
	}

	switch older := olderSource(source, has); {
	case has(source):
		return source
	case older != "":
		return older
	case desktopFirefox(source):
		return "firefox-158-macos"
	}

	return source
}

// olderSource is the newest version before source's of its browser on its
// platform that has says yes to, "" for none.
func olderSource(source string, has func(string) bool) string {
	browser, rest, _ := strings.Cut(source, "-")
	version, platform, _ := strings.Cut(rest, "-")

	v, err := strconv.Atoi(version)
	if err != nil {
		return ""
	}

	for v--; v > 0; v-- {
		if s := browser + "-" + strconv.Itoa(v) + "-" + platform; has(s) {
			return s
		}
	}

	return ""
}

// gapPage is the page whose entries of gaps, a list keyed "<source>/<page>
// <feature>", apply to page name ("<source>/<page>"): its own, or without
// any an older version's as gapSource has it. An older version's need not
// all appear.
func gapPage(gaps map[string]string, name string) string {
	source, page, _ := strings.Cut(name, "/")
	has := func(s string) bool { return hasPage(gaps, s+"/"+page) }

	if has(source) {
		return name
	}

	if older := olderSource(source, has); older != "" {
		return older + "/" + page
	}

	return name
}

// gapScenario is the key, "<source>/<scenario>", of gaps' entry for source's
// capture of scenario: its own, or without one an older version's as
// gapSource has it.
func gapScenario[V any](gaps map[string]V, source, scenario string) string {
	has := func(s string) bool {
		_, ok := gaps[s+"/"+scenario]

		return ok
	}

	if older := olderSource(source, has); !has(source) && older != "" {
		return older + "/" + scenario
	}

	return source + "/" + scenario
}

// carriedGap is why gaps, a list keyed as gapPage's, has feature for name:
// the entry of the page gapPage gives, or where that is an older version's
// (or there is none) and name is a desktop Chromium's, an entry any of them
// has for the page, since which of the engine's gaps every sample shows is
// chance.
func carriedGap(gaps map[string]string, name, feature string) (string, bool) {
	page := gapPage(gaps, name)
	if why, ok := gaps[page+" "+feature]; ok || page == name && hasPage(gaps, name) {
		return why, ok
	}

	source, scenario, _ := strings.Cut(name, "/")
	if !desktopChromium(source) {
		return "", false
	}

	for _, k := range slices.Sorted(maps.Keys(gaps)) {
		s, rest, _ := strings.Cut(k, "/")
		if desktopChromium(s) && rest == scenario+" "+feature {
			return gaps[k], true
		}
	}

	return "", false
}

// hasPage reports whether gaps has an entry of its own for page name.
func hasPage(gaps map[string]string, name string) bool {
	for k := range gaps {
		if strings.HasPrefix(k, name+" ") {
			return true
		}
	}

	return false
}

// desktopChromium reports whether source names a desktop Chrome, Edge or
// Brave profile.
func desktopChromium(source string) bool {
	return slices.ContainsFunc(chromiumDesktops, func(p string) bool { return gaprule.Match(p, source) })
}

// desktopFirefox reports whether source names a Firefox profile but the
// iPhone's, which is WebKit.
func desktopFirefox(source string) bool {
	return strings.HasPrefix(source, "firefox-") && !strings.HasSuffix(source, "-ios")
}

// dropSideConnections leaves out the pages' QUIC connections mimicry has no
// counterpart of (capture.SideConnection).
func dropSideConnections(p *profile.Spec, pages []*capture.Page) {
	for _, page := range pages {
		kept := make([]*quictrace.Conn, 0, len(page.QUIC))

		for _, q := range page.QUIC {
			if !capture.SideConnection(p, page, q) {
				kept = append(kept, q)
			}
		}

		page.QUIC = kept
	}
}

// loadH2Traces reads p's HTTP/2 traces of scenario, rewritten to p's version
// where inherited (not for HPACK reproduction, which needs them as sent).
func loadH2Traces(t testing.TB, p *profile.Spec, scenario string) ([]*h2trace.Trace, error) {
	t.Helper()

	rest := ".h2trace.json"
	if sc, err := server.ScenarioByName(scenario); err == nil && sc.Gzipped() {
		rest += ".gz"
	}

	path, file, rw := capturePath(t, p, scenario, rest)
	skipIfMissing(t, path, file)

	traces, err := h2trace.Load(path)
	if err != nil {
		return nil, err
	}

	rw.Traces(traces)
	capture.UnfarbleTraces(p.Browser, traces)

	return traces, nil
}

// loadSamples reads the samples of p's capture of scenario (rest as
// capturePath's), rewritten to p's version where inherited, skipping the
// test when the capture is one of missingCaptures. T is *capture.Page for
// page captures, []capture.ProxyRequest or []capture.H1Request for the
// proxy's and HTTP/1.1 traces.
func loadSamples[T any](t *testing.T, p *profile.Spec, scenario, rest string) []T {
	t.Helper()

	path, file, rw := capturePath(t, p, scenario, rest)

	var (
		data []byte
		err  error
	)

	if strings.HasSuffix(file, ".pagetrace.json.gz") {
		var pages []*capture.Page

		pages, err = capture.LoadPages(path)
		if err == nil {
			dropSideConnections(p, pages)

			data, err = json.Marshal(pages)
		}
	} else {
		data, err = capture.ReadTrace(path)
	}

	skipIfMissing(t, path, file)

	if errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("no capture %s", file)
	}

	if err != nil {
		t.Fatal(err)
	}

	var samples []T
	if err := json.Unmarshal(data, &samples); err != nil {
		t.Fatal(err)
	}

	switch s := any(samples).(type) {
	case []*capture.Page:
		capture.UnfarblePages(p.Browser, s)
	case [][]capture.H1Request:
		for _, sample := range s {
			capture.UnfarbleH1(p.Browser, sample)
		}
	}

	if rw == nil {
		return samples
	}

	switch s := any(samples).(type) {
	case []*capture.Page:
		rw.Pages(s)
	case [][]capture.ProxyRequest:
		for _, sample := range s {
			rw.Proxy(sample)
		}

	case [][]capture.H1Request:
		for _, sample := range s {
			rw.H1(sample)
		}

	default:
		t.Fatalf("%s is inherited, but loadSamples cannot rewrite a %T", file, samples)
	}

	return samples
}

func TestMain(m *testing.M) {
	if dir := os.Getenv(interopChildEnv); dir != "" {
		os.Exit(runChildBackend(dir))
	}

	code := m.Run()

	removeCore()
	os.Exit(code)
}

func scenario(t *testing.T, name string) *server.Scenario {
	t.Helper()

	sc, err := server.ScenarioByName(name)
	if err != nil {
		t.Fatal(err)
	}

	return sc
}

// skipIfMissing skips the test when file, at path, is a capture known not
// to exist (missingWhy), and fails it when such a capture exists.
func skipIfMissing(t testing.TB, path, file string) {
	t.Helper()

	why, ok := missingWhy(file)
	if !ok {
		return
	}

	if exists(path) {
		t.Fatalf("capture %s exists but is listed missing (%s)", file, why)
	}

	t.Skipf("no capture %s: %s", file, why)
}

// missingWhy says why file, a capture keyed as missingCaptures, does not
// exist; false for one that should. Besides missingCaptures, an iPhone
// profile's (<browser>-<major>-ios) capture of a scenario it neither
// captures (server.IOSScenarios) nor inherits is missing: decision 0051.
func missingWhy(file string) (string, bool) {
	if why, ok := missingCaptures[file]; ok {
		return why, true
	}

	name, rest, _ := strings.Cut(file, ".")
	if !strings.HasSuffix(name, "-ios") {
		return "", false
	}

	scenario, _, _ := strings.Cut(rest, ".")

	set := server.IOSScenarios()
	if strings.HasPrefix(name, "safari-") && name != "safari-26-ios" {
		// Safari 26 was captured before its set had the scenarios only
		// Safari's captures hold.
		set = server.IOSSafariScenarios()
	}

	if slices.ContainsFunc(set, func(s server.Planned) bool {
		return s.Scenario.Name == scenario
	}) {
		return "", false
	}

	sc, err := server.ScenarioByName(scenario)
	if err != nil {
		// The default scenario's files carry no scenario name
		// (safari-27-ios.h2trace.json); a replay's does.
		if !strings.HasPrefix(scenario, "replay-") {
			return "", false
		}

		return "not taken on the iPhone, nor inherited: a replay's CORS requests are in macOS Safari's header order (decision 0051)", true
	}

	for _, why := range []string{sc.UnsupportedOnIOS(), sc.NotInheritedOnIOS()} {
		if why != "" {
			return "not taken on the iPhone, nor inherited: " + why, true
		}
	}

	if sc.Clicks() {
		return "the iPhone's clicks need someone tapping (docs/capturing.md, Safari on an iPhone)", true
	}

	return "not captured on the iPhone (server.IOSScenarios), nor inherited (decision 0051)", true
}

// missingCaptures are the captures known not to exist, and why; a test
// needing one is skipped. Any other missing capture fails. Keyed by the file
// of the profile that holds the scenario's captures, so a profile that
// inherits the scenario (capturesFrom) inherits the entry too.
var missingCaptures = withLoweredMissing(withHPACKLimitsMissing(withClientCertMissing(withTwinsMissing(map[string]string{
	"safari-26-macos.proxy-auth.proxytrace.json":    "Safari 26 proxy credentials were never captured",
	"safari-26-macos.proxy-plain-auth.h1trace.json": "Safari 26 proxy credentials were never captured",
	// Safari answers a proxy's 407 only with credentials macOS holds: a
	// com.apple.proxy.http.global device profile and the system's login
	// dialog, which need a person at the screen (docs/capturing.md). Safari 26's
	// socket credential rules are copied from Safari 27's capture.
	"safari-26-macos.proxy-websocket-auth.pagetrace.json.gz": "Safari 26 WebSockets through a proxy with credentials were never captured (macOS proxy credentials need a person at the screen); its rules are copied from Safari 27's",
	// The capture tool clicks in Safari through the system's mouse
	// events, which need Accessibility access; captures taken
	// remotely over ssh have none.
	"safari-26-macos.nav-redirect-click.pagetrace.json.gz":         "Safari 26 clicks were never captured (no Accessibility access over ssh)",
	"safari-26-macos.nav-redirect-click-cookies.pagetrace.json.gz": "Safari 26 clicks were never captured (no Accessibility access over ssh)",
	// h3-streams-blocked (2026-10-31) was captured on the capture Mac
	// only, from Chrome 156, Firefox 158 and Safari 27.
	"chrome-155-macos.h3-streams-blocked.pagetrace.json.gz":               "h3-streams-blocked came after Chrome 155, no longer installable as branded Chrome",
	testprofiles.InheritingName + ".h3-streams-blocked.pagetrace.json.gz": "chrome-155-macos, whose captures it inherits, has none",
	"chrome-156-windows.h3-streams-blocked.pagetrace.json.gz":             "h3-streams-blocked was captured on macOS only (2026-10-31); not yet on the Windows PC",
	"safari-26-macos.h3-streams-blocked.pagetrace.json.gz":                "h3-streams-blocked was captured with Safari 27 only (2026-10-31); not yet on the macOS 26 Mac",
	// bodiless (2026-11-03) was captured on the capture Macs only, from
	// the newest macOS versions.
	"chrome-155-macos.bodiless.pagetrace.json.gz":               "bodiless came after Chrome 155, no longer installable as branded Chrome",
	testprofiles.InheritingName + ".bodiless.pagetrace.json.gz": "chrome-155-macos, whose captures it inherits, has none",
	"chrome-156-windows.bodiless.pagetrace.json.gz":             "bodiless was captured on macOS only (2026-11-03); not yet on the Windows PC",
	"firefox-158-windows.bodiless.pagetrace.json.gz":            "bodiless was captured on macOS only (2026-11-03); not yet on the Windows PC",
	"firefox-159-windows.bodiless.pagetrace.json.gz":            "bodiless was captured on macOS only (2026-11-03); not yet on the Windows PC",
	"safari-26-macos.bodiless.pagetrace.json.gz":                "bodiless was captured with Safari 27 only (2026-11-03); not yet on the macOS 26 Mac",
	// hrr (2026-11-03) was captured from Chrome 156 and Safari 27 on the
	// capture Mac and Firefox 158 on the macOS 26 Mac.
	"chrome-155-macos.hrr.pagetrace.json.gz":               "hrr came after Chrome 155, no longer installable as branded Chrome",
	testprofiles.InheritingName + ".hrr.pagetrace.json.gz": "chrome-155-macos, whose captures it inherits, has none",
	"chrome-156-windows.hrr.pagetrace.json.gz":             "hrr was captured on macOS only (2026-11-03); not yet on the Windows PC",
	"firefox-158-windows.hrr.pagetrace.json.gz":            "hrr was captured on macOS only (2026-11-03); not yet on the Windows PC",
	"safari-26-macos.hrr.pagetrace.json.gz":                "hrr was captured with Safari 27 only (2026-11-03); not yet on the macOS 26 Mac",
	// client-hints (2026-11-03) was captured from Chrome 156 and Safari 27
	// on the capture Mac, Chrome 156 on the Windows PC and Firefox 159 on
	// the macOS 26 Mac. The Windows PC's Chrome was 156.0.8078.81 (its
	// full-version hints say so); chrome-156-windows and the macOS capture
	// are .80.
	"chrome-155-macos.client-hints.pagetrace.json.gz":               "client-hints came after Chrome 155, no longer installable as branded Chrome",
	testprofiles.InheritingName + ".client-hints.pagetrace.json.gz": "chrome-155-macos, whose captures it inherits, has none",
	"firefox-158-macos.client-hints.pagetrace.json.gz":              "client-hints was captured with Firefox 159 only (2026-11-03)",
	"firefox-158-windows.client-hints.pagetrace.json.gz":            "client-hints was captured with Firefox 159 on macOS only (2026-11-03)",
	"firefox-159-windows.client-hints.pagetrace.json.gz":            "client-hints was captured with Firefox 159 on macOS only (2026-11-03); not yet on the Windows PC",
	"safari-26-macos.client-hints.pagetrace.json.gz":                "client-hints was captured with Safari 27 only (2026-11-03); not yet on the macOS 26 Mac",
	// h3-resume-table (2026-11-06) was captured from Chrome, Edge and
	// Firefox on every platform, Firefox 158 from Mozilla's archive
	// (decision 0060); Safari 26 never uses a QPACK table, so it shows
	// nothing for it; Safari 27.2 opens the encoder stream once the server
	// allows a table, so it has the capture. Chrome 155's is its testing
	// build's, which only http3.qpack.resumed reads (capture.TestingPages).
	"chrome-155-macos.h3-resume-table.pagetrace.json.gz":               "h3-resume-table came after Chrome 155, no longer installable as branded Chrome; Chrome for Testing 155's capture feeds http3.qpack.resumed alone",
	testprofiles.InheritingName + ".h3-resume-table.pagetrace.json.gz": "chrome-155-macos, whose captures it inherits, has none",
	"safari-26-macos.h3-resume-table.pagetrace.json.gz":                "h3-resume-table measures QPACK's table on resumption, which Safari 26 never uses",
	// urls (2026-11-04) came after Chrome 155; Chrome for Testing 155's
	// capture feeds tls.trailingDotSni alone (the network stack's), so
	// chrome-155-macos has no urls rules.
	"chrome-155-macos.urls.pagetrace.json.gz":               "urls came after Chrome 155, no longer installable as branded Chrome; Chrome for Testing 155's capture feeds tls.trailingDotSni alone",
	testprofiles.InheritingName + ".urls.pagetrace.json.gz": "chrome-155-macos, whose captures it inherits, has none",
	// range (2027-01-01) was captured from every supported version the
	// capture machines could install: Edge keeps no older version on macOS
	// or Windows, nor Google's apt repository an older Chrome than the
	// newest but the one installed in WSL (157). Without the capture a
	// profile keeps its Range requests as before (decision 0076).
	"chrome-158-linux.range.pagetrace.json.gz":               "range came after Chrome 158 left Google's apt repository",
	"edge-157-macos.range.pagetrace.json.gz":                 "range came after Edge 157 left Microsoft's feed",
	"edge-158-macos.range.pagetrace.json.gz":                 "range came after Edge 158 left Microsoft's feed",
	"edge-157-windows.range.pagetrace.json.gz":               "range came after Edge 157 left Microsoft's feed, and Windows captures the installed Edge",
	"edge-158-windows.range.pagetrace.json.gz":               "range came after Edge 158 left Microsoft's feed, and Windows captures the installed Edge",
	"chrome-157-ios.range.pagetrace.json.gz":                 "range came after Chrome 157 left the App Store, which offers only the newest",
	"firefox-159-ios.range.pagetrace.json.gz":                "range came after Firefox 159 left the App Store, which offers only the newest",
	"chrome-155-macos.range.pagetrace.json.gz":               "deprecated: range not measured, unchanged",
	"chrome-156-macos.range.pagetrace.json.gz":               "deprecated: range not measured, unchanged",
	"chrome-156-windows.range.pagetrace.json.gz":             "deprecated: range not measured, unchanged",
	"firefox-158-macos.range.pagetrace.json.gz":              "deprecated: range not measured, unchanged",
	"firefox-159-macos.range.pagetrace.json.gz":              "deprecated: range not measured, unchanged",
	"firefox-158-linux.range.pagetrace.json.gz":              "deprecated: range not measured, unchanged",
	"firefox-159-linux.range.pagetrace.json.gz":              "deprecated: range not measured, unchanged",
	"firefox-158-windows.range.pagetrace.json.gz":            "deprecated: range not measured, unchanged",
	"firefox-159-windows.range.pagetrace.json.gz":            "deprecated: range not measured, unchanged",
	"safari-26-macos.range.pagetrace.json.gz":                "deprecated: range not measured, unchanged",
	"safari-26-ios.range.pagetrace.json.gz":                  "deprecated: range not measured, unchanged",
	testprofiles.InheritingName + ".range.pagetrace.json.gz": "chrome-155-macos, whose captures it inherits, has none",
	// multipart (2027-01-01) was captured from every supported desktop
	// version the capture machines could install: Edge keeps no older
	// version on macOS or Windows (edge-158-macos is a build fetched while
	// it was current), nor Google's apt repository a Chrome between the
	// newest and the one installed in WSL (157). Without the capture a
	// profile has no multipart boundary: NewMultipartWriter is
	// ErrNotMeasured and the SDKs keep the runtime's (decision 0077). The
	// iPhone profiles neither take nor inherit it (missingWhy).
	"chrome-158-linux.multipart.pagetrace.json.gz":               "multipart came after Chrome 158 left Google's apt repository",
	"edge-157-macos.multipart.pagetrace.json.gz":                 "multipart came after Edge 157 left Microsoft's feed",
	"edge-157-windows.multipart.pagetrace.json.gz":               "multipart came after Edge 157 left Microsoft's feed, and Windows captures the installed Edge",
	"edge-158-windows.multipart.pagetrace.json.gz":               "multipart came after Edge 158 left Microsoft's feed, and Windows captures the installed Edge",
	"chrome-155-macos.multipart.pagetrace.json.gz":               "deprecated: multipart not measured",
	"chrome-156-macos.multipart.pagetrace.json.gz":               "deprecated: multipart not measured",
	"chrome-156-windows.multipart.pagetrace.json.gz":             "deprecated: multipart not measured",
	"firefox-158-macos.multipart.pagetrace.json.gz":              "deprecated: multipart not measured",
	"firefox-159-macos.multipart.pagetrace.json.gz":              "deprecated: multipart not measured",
	"firefox-158-linux.multipart.pagetrace.json.gz":              "deprecated: multipart not measured",
	"firefox-159-linux.multipart.pagetrace.json.gz":              "deprecated: multipart not measured",
	"firefox-158-windows.multipart.pagetrace.json.gz":            "deprecated: multipart not measured",
	"firefox-159-windows.multipart.pagetrace.json.gz":            "deprecated: multipart not measured",
	"safari-26-macos.multipart.pagetrace.json.gz":                "deprecated: multipart not measured",
	testprofiles.InheritingName + ".multipart.pagetrace.json.gz": "chrome-155-macos, whose captures it inherits, has none",
}, map[string]string{
	// The cookie twins (server.CookieTwins) came after Chrome 155, which
	// is no longer installable as branded Chrome; capturesFrom names only
	// an older version, so it cannot inherit Chrome 156's (profiles/evidence/gaps.md).
	"chrome-155-macos": "the cookie twins came after Chrome 155, no longer installable as branded Chrome",
	// TestInheritedProfile's synthetic profile inherits only the scenarios
	// chrome-155-macos has captures of.
	testprofiles.InheritingName: "chrome-155-macos, whose captures it inherits, has none",
}))))

// loweredCaptured are the profiles with h3-lowered captures (2027-01-01):
// the newest of each browser on macOS.
var loweredCaptured = []string{"chrome-159-macos", "edge-159-macos", "brave-159-macos", "firefox-162-macos", "safari-27-macos"}

// withLoweredMissing adds to missing an entry for each h3-lowered page
// (loweredScenarios) of every other profile: their quic.loweredLimits is
// not measured, and they keep the larger limits as before.
func withLoweredMissing(missing map[string]string) map[string]string {
	for _, name := range append(profiles.Names(), testprofiles.InheritingName) {
		if slices.Contains(loweredCaptured, name) {
			continue
		}

		for _, sc := range loweredScenarios {
			missing[name+"."+sc.Name+".pagetrace.json.gz"] = "the h3-lowered pages were captured for the newest of each browser on macOS only (issue #244); quic.loweredLimits is not measured"
		}
	}

	return missing
}

// withTwinsMissing adds to missing an entry for each cookie twin
// (server.CookieTwins) of each profile in profiles, with why.
func withTwinsMissing(missing, profiles map[string]string) map[string]string {
	for name, why := range profiles {
		for _, sc := range server.CookieTwins {
			missing[name+"."+sc.Name+".pagetrace.json.gz"] = why
		}
	}

	return missing
}

// testPort matches a .test host's port.
var testPort = regexp.MustCompile(`\.test:\d+`)

// normalisePort replaces the capture ports in s.
func normalisePort(s string) string {
	return testPort.ReplaceAllString(s, ".test:PORT")
}

// portless replaces ports after .test hosts.
func portless(lines []string) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = normalisePort(l)
	}

	return out
}
