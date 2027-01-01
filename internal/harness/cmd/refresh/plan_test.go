package main

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/roachadam/mimicry/internal/harness/internal/server"
	"github.com/roachadam/mimicry/profile"
	"github.com/roachadam/mimicry/profiles"
)

// A new profile inherits a scenario only from a profile holding captures
// of it: Chrome 158 captured proxy-socks4 but, having no SOCKS4A, never
// proxy-socks4a; its proxy-socks5 captures are Chrome 155's.
func TestInheritOnlyCapturedScenarios(t *testing.T) {
	t.Chdir("../..") // capturesDir is relative to internal/harness

	builtins := map[string]*profile.Spec{}
	for _, name := range []string{"chrome-155-macos", "chrome-157-macos", "chrome-158-macos"} {
		p, err := profiles.ByName(name)
		if err != nil {
			t.Fatal(err)
		}

		builtins[name] = p.Spec()
	}

	prev := builtins["chrome-158-macos"]
	got := inherit(&plan{
		Name:     "chrome-159-macos",
		Previous: prev.Name,
		Platform: prev.Platform,
	}, builtins)

	for scenario, want := range map[string]string{
		"proxy-socks4":  "chrome-157-macos",
		"proxy-socks4a": "",
		"proxy-socks5":  "chrome-155-macos",
	} {
		if got[scenario] != want {
			t.Errorf("capturesFrom[%q] = %q, want %q", scenario, got[scenario], want)
		}
	}
}

// A quick iPhone refresh captures what the older profile has no iPhone's
// captures of too: safari-26-ios takes nav-redirect-so and others from macOS,
// and the profiles before chrome-160-ios and safari-27-ios the hpack-*
// scenarios and range.
func TestQuickWithMissing(t *testing.T) {
	t.Chdir("../..") // capturesDir is relative to internal/harness

	quick := server.IOSQuickScenarios()

	hpack := 0

	for _, s := range server.IOSScenarios() {
		if strings.HasPrefix(s.Scenario.Name, "hpack-") {
			hpack++
		}
	}

	for _, c := range []struct {
		previous string
		full     []server.Planned
		added    int
	}{
		{"chrome-157-ios", server.IOSScenarios(), hpack + 1},
		{"chrome-160-ios", server.IOSScenarios(), 0},
		{"safari-27-ios", server.IOSSafariScenarios(), 0},
		{"safari-26-ios", server.IOSSafariScenarios(), len(server.IOSSafariScenarios()) - len(server.IOSScenarios()) + hpack + 1},
	} {
		if got := withMissing(slices.Clone(quick), c.full, c.previous)[len(quick):]; len(got) != c.added {
			t.Errorf("from %s: %d scenarios beside the quick set, want %d", c.previous, len(got), c.added)
		}
	}
}

// On an iPhone, what macOS Safari's captures cannot stand for
// (Scenario.NotInheritedOnIOS) is inherited from an iPhone's captures only.
func TestInheritOnIPhone(t *testing.T) {
	t.Chdir("../..") // capturesDir is relative to internal/harness

	builtins := map[string]*profile.Spec{}

	for _, name := range []string{"chrome-157-ios", "safari-26-macos", "safari-27-macos"} {
		p, err := profiles.ByName(name)
		if err != nil {
			t.Fatal(err)
		}

		builtins[name] = p.Spec()
	}

	ios := inherit(&plan{
		Name:     "chrome-160-ios",
		Previous: "chrome-157-ios",
		Platform: platformIOS,
	}, builtins)
	mac := inherit(&plan{
		Name:     "safari-28-ios",
		Previous: "safari-27-macos",
		Platform: platformIOS,
	}, builtins)

	for _, c := range []struct {
		scenario         string
		fromIOS, fromMac string
	}{
		{"headers-order", "chrome-157-ios", ""},
		{"kinds-http1", "chrome-157-ios", ""},
		{"proxy-plain", "chrome-157-ios", "safari-27-macos"},
		{"urls", "safari-27-ios", "safari-27-macos"},
	} {
		if ios[c.scenario] != c.fromIOS || mac[c.scenario] != c.fromMac {
			t.Errorf("capturesFrom[%q] = %q from chrome-157-ios, %q from safari-27-macos; want %q, %q",
				c.scenario, ios[c.scenario], mac[c.scenario], c.fromIOS, c.fromMac)
		}
	}
}

// A new profile starts from the browser's newest one on its platform; the
// first there from the browser's macOS one, and the first of a Chromium
// browser (Edge) from Chrome's on its platform, else on macOS, capturing
// everything and inheriting nothing (NewPlatform). A browser older than
// its newest profile is a problem unless -version asked for it, when it
// starts from the newest older one; one with nothing to start from always is.
func TestChoosePrevious(t *testing.T) {
	spec := func(name string) *profile.Spec {
		parts := strings.Split(name, "-")

		return &profile.Spec{
			Name:     name,
			Browser:  parts[0],
			Version:  parts[1],
			Platform: parts[2],
		}
	}

	builtins := func(names ...string) map[string]*profile.Spec {
		out := map[string]*profile.Spec{}
		for _, n := range names {
			out[n] = spec(n)
		}

		return out
	}

	chrome := builtins("chrome-155-macos", "chrome-156-macos", "chrome-156-windows", "chrome-157-linux", "firefox-159-macos")

	for _, c := range []struct {
		name        string
		builtins    map[string]*profile.Spec
		browser     string
		platform    string
		version     int
		want        string
		previous    string
		newPlatform bool
		problem     string
	}{
		{
			name:     "next version",
			builtins: chrome,
			browser:  "chrome",
			platform: platformMacOS,
			version:  157,
			previous: "chrome-156-macos",
		},
		{
			name:     "older than the newest",
			builtins: chrome,
			browser:  "chrome",
			platform: platformWindows,
			version:  155,
			previous: "chrome-156-windows",
			problem:  "older than the newest profile",
		},
		{
			name:     "a gap asked for, from the newest older one",
			builtins: builtins("chrome-156-windows", "chrome-158-windows", "chrome-159-windows", "chrome-157-macos"),
			browser:  "chrome",
			platform: platformWindows,
			version:  157,
			want:     "157",
			previous: "chrome-156-windows",
		},
		{
			name:        "asked for, older than every profile there, as a first one",
			builtins:    builtins("chrome-155-macos", "chrome-158-macos", "chrome-158-windows", "chrome-159-windows"),
			browser:     "chrome",
			platform:    platformWindows,
			version:     155,
			want:        "155.0.1.2",
			previous:    "chrome-155-macos",
			newPlatform: true,
		},
		{
			name:        "asked for, older than every profile there, from an older one on macOS",
			builtins:    builtins("chrome-154-macos", "chrome-158-macos", "chrome-158-windows"),
			browser:     "chrome",
			platform:    platformWindows,
			version:     156,
			want:        "156",
			previous:    "chrome-154-macos",
			newPlatform: true,
		},
		{
			name:     "asked for, newer than the newest",
			builtins: chrome,
			browser:  "chrome",
			platform: platformMacOS,
			version:  158,
			want:     "158",
			previous: "chrome-156-macos",
		},
		{
			name:        "first on a platform, from macOS",
			builtins:    chrome,
			browser:     "firefox",
			platform:    platformWindows,
			version:     159,
			previous:    "firefox-159-macos",
			newPlatform: true,
		},
		{
			name:        "first edge on macOS, from chrome there",
			builtins:    chrome,
			browser:     "edge",
			platform:    platformMacOS,
			version:     156,
			previous:    "chrome-156-macos",
			newPlatform: true,
		},
		{
			name:        "first edge on windows, from chrome there",
			builtins:    chrome,
			browser:     "edge",
			platform:    platformWindows,
			version:     157,
			previous:    "chrome-156-windows",
			newPlatform: true,
		},
		{
			name:        "first edge on linux, from chrome there",
			builtins:    chrome,
			browser:     "edge",
			platform:    platformLinux,
			version:     157,
			previous:    "chrome-157-linux",
			newPlatform: true,
		},
		{
			name:        "first edge with no chrome on its platform, from chrome on macOS",
			builtins:    builtins("chrome-155-macos", "chrome-156-macos"),
			browser:     "edge",
			platform:    platformWindows,
			version:     156,
			previous:    "chrome-156-macos",
			newPlatform: true,
		},
		{
			name:        "edge on a new platform, from edge on macOS",
			builtins:    builtins("chrome-156-windows", "edge-156-macos"),
			browser:     "edge",
			platform:    platformWindows,
			version:     156,
			previous:    "edge-156-macos",
			newPlatform: true,
		},
		{
			name:     "edge's next version",
			builtins: builtins("chrome-157-macos", "edge-156-macos"),
			browser:  "edge",
			platform: platformMacOS,
			version:  157,
			previous: "edge-156-macos",
		},
		{
			name:     "first edge with no chrome",
			builtins: builtins("firefox-159-macos"),
			browser:  "edge",
			platform: platformMacOS,
			version:  156,
			problem:  "no built-in edge profile",
		},
		{
			name:     "first firefox never starts from chrome",
			builtins: builtins("chrome-156-macos"),
			browser:  "firefox",
			platform: platformMacOS,
			version:  159,
			problem:  "no built-in firefox profile",
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			p := &plan{
				Browser:   c.browser,
				Platform:  c.platform,
				Want:      c.want,
				Installed: strconv.Itoa(c.version) + ".0.1.2",
				Version:   strconv.Itoa(c.version),
				Name:      c.browser + "-" + strconv.Itoa(c.version) + "-" + c.platform,
			}

			p.choosePrevious(c.builtins, c.version, &machine{})

			if p.Previous != c.previous || p.NewPlatform != c.newPlatform {
				t.Errorf("previous %q, new platform %v; want %q, %v", p.Previous, p.NewPlatform, c.previous, c.newPlatform)
			}

			problems := strings.Join(p.Problems, "\n")
			if (c.problem == "") != (problems == "") || !strings.Contains(problems, c.problem) {
				t.Errorf("problems %q; want one with %q", problems, c.problem)
			}
		})
	}
}

// edge-windows resolves the Edge version it wants without fetching or
// unpacking it: its unpacked build does not capture on Windows, so the
// installed Edge is used when it matches and a problem names the version
// to install otherwise.
func TestEdgeWindowsUsesInstalledEdge(t *testing.T) {
	orig := resolveEdgeWindows
	t.Cleanup(func() { resolveEdgeWindows = orig })

	var asked string

	resolveEdgeWindows = func(_ context.Context, want string) (string, error) {
		asked = want
		return "159.0.4402.78", nil
	}

	r := &refreshRun{Plans: []*plan{{
		Target: "edge-windows", Browser: "edge", Platform: platformWindows, Host: "pc", Want: "159",
	}}}
	m := &machine{host: "pc", dir: "run", windows: true}

	if err := r.fetch(t.Context(), m, r.Plans[0]); err != nil {
		t.Fatal(err)
	}

	p := r.Plans[0]

	if asked != "159" {
		t.Errorf("resolved want %q, want 159", asked)
	}

	if p.RequiredVersion != "159.0.4402.78" {
		t.Errorf("RequiredVersion %q, want 159.0.4402.78", p.RequiredVersion)
	}

	if p.App != "" {
		t.Errorf("edge-windows got fetched App %q; it must use the installed Edge", p.App)
	}
}

// -installed captures what is on the PC: edge-windows must not resolve the
// feed's current stable version and demand that the installed Edge match it.
func TestEdgeWindowsInstalledUsesInstalledVersion(t *testing.T) {
	orig := resolveEdgeWindows
	t.Cleanup(func() { resolveEdgeWindows = orig })

	called := false

	resolveEdgeWindows = func(_ context.Context, _ string) (string, error) {
		called = true
		return "999.0.0.0", nil
	}

	p := &plan{Target: "edge-windows", Browser: "edge", Platform: platformWindows, Host: "pc"}
	r := &refreshRun{UseInstalled: true, Plans: []*plan{p}}
	m := &machine{host: "pc", dir: "run", windows: true}

	if err := r.fetch(t.Context(), m, p); err != nil {
		t.Fatal(err)
	}

	if called {
		t.Error("-installed resolved Edge's feed version")
	}

	if p.RequiredVersion != "" {
		t.Errorf("-installed RequiredVersion %q, want none", p.RequiredVersion)
	}

	if got := edgeWindowsVersionProblem(p, m, "158.0.1.2"); got != "" {
		t.Errorf("-installed Edge %s reported %q, want no problem", "158.0.1.2", got)
	}
}

func TestEdgeWindowsVersionProblem(t *testing.T) {
	m := &machine{host: "pc", dir: "run", windows: true}
	p := &plan{Target: "edge-windows", Browser: "edge", Platform: platformWindows, RequiredVersion: "159.0.4402.78"}

	if got := edgeWindowsVersionProblem(p, m, "159.0.4402.78"); got != "" {
		t.Errorf("matching installed Edge reported %q", got)
	}

	got := edgeWindowsVersionProblem(p, m, "159.0.4402.77")
	if !strings.Contains(got, "install Edge 159.0.4402.78") {
		t.Errorf("older installed Edge problem %q; want the version to install", got)
	}

	got = edgeWindowsVersionProblem(p, m, "")
	if !strings.Contains(got, "install Edge 159.0.4402.78") {
		t.Errorf("missing installed Edge problem %q; want the version to install", got)
	}

	if got := edgeWindowsVersionProblem(&plan{Browser: "chrome"}, m, ""); got != "" {
		t.Errorf("non-edge plan reported %q", got)
	}
}

func TestPlanTargetReportsWrongEdgeVersion(t *testing.T) {
	r := &refreshRun{Stamp: "stamp", Plans: []*plan{{
		Target: "edge-windows", Browser: "edge", Platform: platformWindows, Host: "pc", RequiredVersion: "159.0.4402.78",
	}}}
	p := r.Plans[0]
	rep := &preflightReport{
		Platform: platformWindows,
		Browsers: []struct {
			Name       string `json:"name"`
			App        string `json:"app"`
			Version    string `json:"version"`
			Unapproved bool   `json:"unapproved"`
		}{{Name: "edge", Version: "159.0.4402.77"}},
	}

	if err := r.planTarget(p, rep, map[string]*profile.Spec{}, config{}); err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(strings.Join(p.Problems, "\n"), "install Edge 159.0.4402.78") {
		t.Errorf("problems %v; want one naming the version to install", p.Problems)
	}

	if len(p.Captures) != 0 {
		t.Errorf("planned %d captures for a wrong Edge version; want none", len(p.Captures))
	}
}

// Quick mode captures a machine's Chromium browsers and Firefox at once on
// every platform: on a Mac, on a Windows PC (the CA is trusted once for
// the run) and on Linux; full mode, a first profile on a platform (which
// captures the full set), safari and -serial capture one at a time. Linux
// containers with different aliases are different machines and all run at
// once.
func TestSchedule(t *testing.T) {
	mk := func(browser, platform, host string) *plan {
		return &plan{Target: browser + "-" + platform, Browser: browser, Platform: platform, Host: host}
	}

	mac := func() []*plan {
		return []*plan{mk("chrome", platformMacOS, ""), mk("firefox", platformMacOS, ""), mk("edge", platformMacOS, "")}
	}
	mkCert := func() *plan {
		p := mk("chrome", platformWindows, "pc")

		p.Captures = []planned{{Scenario: "client-cert-ec"}}

		return p
	}

	lengths := func(steps [][]*plan) []int {
		out := make([]int, len(steps))
		for i, s := range steps {
			out[i] = len(s)
		}

		return out
	}

	for _, tc := range []struct {
		name   string
		mode   string
		serial bool
		plans  []*plan
		want   map[string][]int
	}{
		{
			name:  "quick mac together",
			mode:  modeQuick,
			plans: mac(),
			want:  map[string][]int{"": {3}},
		},
		{
			name:   "quick mac serial",
			mode:   modeQuick,
			serial: true,
			plans:  mac(),
			want:   map[string][]int{"": {1, 1, 1}},
		},
		{
			name:  "full mac together",
			mode:  modeFull,
			plans: mac(),
			want:  map[string][]int{"": {3}},
		},
		{
			name:  "new platform alone",
			mode:  modeQuick,
			plans: []*plan{mk("chrome", platformMacOS, ""), func() *plan { p := mk("edge", platformMacOS, ""); p.NewPlatform = true; return p }()},
			want:  map[string][]int{"": {1, 1}},
		},
		{
			name:  "quick windows together",
			mode:  modeQuick,
			plans: []*plan{mk("chrome", platformWindows, "pc"), mk("edge", platformWindows, "pc"), mk("brave", platformWindows, "pc"), mk("firefox", platformWindows, "pc")},
			want:  map[string][]int{"pc": {4}},
		},
		{
			name:  "windows client certs together, taking turns",
			mode:  modeQuick,
			plans: []*plan{mkCert(), mk("edge", platformWindows, "pc"), mk("brave", platformWindows, "pc")},
			want:  map[string][]int{"pc": {3}},
		},
		{
			name:  "quick linux containers at once",
			mode:  modeQuick,
			plans: []*plan{mk("chrome", platformLinux, "linuxcap"), mk("brave", platformLinux, "linuxcap2"), mk("firefox", platformLinux, "linuxcap3")},
			want:  map[string][]int{"linuxcap": {1}, "linuxcap2": {1}, "linuxcap3": {1}},
		},
		{
			name:  "quick linux one container together",
			mode:  modeQuick,
			plans: []*plan{mk("chrome", platformLinux, "linuxcap"), mk("brave", platformLinux, "linuxcap")},
			want:  map[string][]int{"linuxcap": {2}},
		},
		{
			name:  "safari alone",
			mode:  modeQuick,
			plans: []*plan{mk("safari", platformMacOS, ""), mk("chrome", platformMacOS, "")},
			want:  map[string][]int{"": {1, 1}},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := &refreshRun{Mode: tc.mode, Serial: tc.serial, Plans: tc.plans}
			got := r.schedule()

			if len(got) != len(tc.want) {
				t.Fatalf("%d machines, want %d", len(got), len(tc.want))
			}

			for host, want := range tc.want {
				if g := lengths(got[host]); !slices.Equal(g, want) {
					t.Errorf("host %q: step sizes %v, want %v", host, g, want)
				}
			}
		})
	}
}

func TestSplitAliases(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want []string
	}{
		{"", nil},
		{"linuxcap", []string{"linuxcap"}},
		{"linuxcap, linuxcap2,,linuxcap3", []string{"linuxcap", "linuxcap2", "linuxcap3"}},
	} {
		if got := splitAliases(tc.in); !slices.Equal(got, tc.want) {
			t.Errorf("splitAliases(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}

// -browser all names every desktop target and no iPhone target; every name
// is a known target and appears once.
func TestExpandBrowsersAll(t *testing.T) {
	got := expandBrowsers("all")

	seen := map[string]bool{}
	for _, name := range got {
		if seen[name] {
			t.Errorf("%s appears twice", name)
		}

		seen[name] = true

		tg, ok := targets[name]
		if !ok {
			t.Errorf("%s is not a known target", name)

			continue
		}

		if tg.platform() == platformIOS {
			t.Errorf("%s is an iPhone target", name)
		}
	}

	for _, want := range []string{"chrome", "firefox", "edge", "brave", "chrome-windows", "firefox-windows", "edge-windows", "brave-windows", "chrome-linux", "firefox-linux", "edge-linux", "brave-linux", "safari-mini"} {
		if !seen[want] {
			t.Errorf("missing %s", want)
		}
	}

	if seen["safari"] {
		t.Error("all includes safari alongside safari-mini, which map to the same profile")
	}

	if gotSingle := expandBrowsers("chrome,brave-windows"); !slices.Equal(gotSingle, []string{"chrome", "brave-windows"}) {
		t.Errorf("expandBrowsers(chrome,brave-windows) = %v", gotSingle)
	}
}

// A target's install records what it changes before doing so: rolling it
// back restores overwritten and removed files and deletes the ones it
// created, leaving earlier targets' changes alone.
func TestInstallTxnRollback(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "profile.json")
	removed := filepath.Join(dir, "old.json")
	added := filepath.Join(dir, "new.json")
	other := filepath.Join(dir, "other.json")

	for path, content := range map[string]string{
		target:  "old profile",
		removed: "old capture",
		other:   "other target",
	} {
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	tx, err := newInstallTxn(dir)
	if err != nil {
		t.Fatal(err)
	}

	defer func() {
		_ = tx.commit()
	}()

	src := filepath.Join(dir, "src.json")
	if err := os.WriteFile(src, []byte("new profile"), 0o600); err != nil {
		t.Fatal(err)
	}

	cp := tx.checkpoint()

	if err := tx.copy(src, target); err != nil {
		t.Fatal(err)
	}

	if err := tx.copy(src, added); err != nil {
		t.Fatal(err)
	}

	if err := tx.remove(removed); err != nil {
		t.Fatal(err)
	}

	if err := tx.copy(src, other); err != nil {
		t.Fatal(err)
	}

	otherCP := tx.checkpoint()

	if err := tx.copy(src, added); err != nil {
		t.Fatal(err)
	}

	if err := tx.rollback(cp); err != nil {
		t.Fatal(err)
	}

	if otherCP == 0 {
		t.Fatal("checkpoint did not advance")
	}

	for path, want := range map[string]string{
		target:  "old profile",
		removed: "old capture",
		other:   "other target",
	} {
		got, err := os.ReadFile(path)
		if err != nil || string(got) != want {
			t.Errorf("%s = %q, %v; want %q", path, got, err, want)
		}
	}

	if _, err := os.Stat(added); !os.IsNotExist(err) {
		t.Errorf("created file still exists: %v", err)
	}
}
