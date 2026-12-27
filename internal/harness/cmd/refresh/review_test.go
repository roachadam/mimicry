package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func newProofFixture(t *testing.T) (*refreshRun, *plan) {
	t.Helper()

	r := &refreshRun{
		Dir:  t.TempDir(),
		Mode: modeQuick,
	}
	p := &plan{
		Target:    "chrome",
		Browser:   "chrome",
		Platform:  platformMacOS,
		Name:      "chrome-157-macos",
		Installed: "157.0.8103.39",
		Captures:  []planned{{Scenario: "page", Samples: 3}},
	}

	staged := r.stagedCaptures(p)
	if err := os.MkdirAll(staged, 0o750); err != nil {
		t.Fatal(err)
	}

	files := map[string]string{
		p.Name + ".json":        `{"name":"chrome-157-macos"}` + "\n",
		p.Name + ".clienthello": "16030100\n",
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(staged, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	proof, err := r.makeScenarioProof(p, staged, p.Captures[0])
	if err != nil {
		t.Fatal(err)
	}

	p.Completed = []scenarioProof{proof}

	lines := []summaryLine{{
		Scenario:  "page",
		Name:      p.Name,
		UserAgent: "Chrome/157",
		Samples:   3,
		File:      p.Name + ".json",
	}}
	if err := writeSummaryLines(r.summaryPath(p), lines); err != nil {
		t.Fatal(err)
	}

	return r, p
}

// Reusing finished scenarios requires the staged set to match the proofs
// exactly: a missing file, a changed byte, an extra file or a lost state
// save recaptures the target.
func TestScenarioProofRequiresExactStagedSet(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mutate func(t *testing.T, r *refreshRun, p *plan)
		want   bool
	}{
		{"intact", func(_ *testing.T, _ *refreshRun, _ *plan) {}, true},
		{
			"one of two files missing",
			func(t *testing.T, r *refreshRun, p *plan) {
				t.Helper()

				if err := os.Remove(filepath.Join(r.stagedCaptures(p), p.Name+".clienthello")); err != nil {
					t.Fatal(err)
				}
			},
			false,
		},
		{
			"changed byte",
			func(t *testing.T, r *refreshRun, p *plan) {
				t.Helper()

				path := filepath.Join(r.stagedCaptures(p), p.Name+".json")

				data, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}

				data[0] ^= 0xff
				if err := os.WriteFile(path, data, 0o600); err != nil { //nolint:gosec // test's own temp file
					t.Fatal(err)
				}
			},
			false,
		},
		{
			"extra file",
			func(t *testing.T, r *refreshRun, p *plan) {
				t.Helper()

				path := filepath.Join(r.stagedCaptures(p), p.Name+".page.h2trace.json")
				if err := os.WriteFile(path, []byte("[]\n"), 0o600); err != nil {
					t.Fatal(err)
				}
			},
			false,
		},
		{
			"browser version drift",
			func(_ *testing.T, _ *refreshRun, p *plan) {
				p.Installed = "158.0.1.1"
			},
			false,
		},
		{
			"sample count drift",
			func(_ *testing.T, _ *refreshRun, p *plan) {
				p.Captures[0].Samples = 1
			},
			false,
		},
		{
			"kill between file copy and state save",
			func(_ *testing.T, _ *refreshRun, p *plan) {
				p.Completed = nil
			},
			false,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, p := newProofFixture(t)
			tc.mutate(t, r, p)

			_, _, ok := r.provenCompleted(p)
			if ok != tc.want {
				t.Fatalf("provenCompleted = %v; want %v", ok, tc.want)
			}
		})
	}
}

// plan.json is written through a temporary file, synced and renamed, and a
// truncated plan.json is refused.
func TestPlanJSONAtomicAndTruncated(t *testing.T) {
	r := &refreshRun{
		Dir:   t.TempDir(),
		Stamp: "stamp",
		Mode:  modeQuick,
		Plans: []*plan{{Target: "chrome", Browser: "chrome", Platform: platformMacOS}},
	}

	if err := r.save(); err != nil {
		t.Fatal(err)
	}

	if _, err := loadRun(r.Dir); err != nil {
		t.Fatal(err)
	}

	leftovers, err := filepath.Glob(filepath.Join(r.Dir, "plan.json.tmp-*"))
	if err != nil {
		t.Fatal(err)
	}

	if len(leftovers) != 0 {
		t.Errorf("save left temporary files: %v", leftovers)
	}

	if err := os.WriteFile(filepath.Join(r.Dir, "plan.json"), []byte(`{"dir":"`), 0o600); err != nil {
		t.Fatal(err)
	}

	if _, err := loadRun(r.Dir); err == nil {
		t.Error("loadRun accepted a truncated plan.json")
	}
}

// Windows cleanup never runs without holding that PC's lock, as in a dry
// run or a run that failed before taking it.
func TestWindowsCleanupRequiresLock(t *testing.T) {
	orig := machineCleanWindows
	t.Cleanup(func() { machineCleanWindows = orig })

	called := false

	machineCleanWindows = func(_ *machine, _ context.Context, _ string, _ bool) error {
		called = true
		return nil
	}

	r := &refreshRun{
		Dir:  t.TempDir(),
		Mode: modeQuick,
		Plans: []*plan{{
			Target:   "chrome-windows",
			Browser:  "chrome",
			Platform: platformWindows,
			Host:     "pc",
			Finished: time.Now(),
		}},
	}

	r.cleanWindows(t.Context())

	if called {
		t.Error("cleanWindows ran on a Windows PC without holding its lock")
	}
}

// An unrelated branch commit is never overwritten even if the branch is on
// origin, and a PR body with no derived profile says the diff was not
// obtained rather than claiming field changes.
func TestPRBodyNotObtainedWithoutProof(t *testing.T) {
	r := &refreshRun{Dir: t.TempDir(), Mode: modeQuick, Stamp: "stamp"}
	p := &plan{
		Target:    "chrome",
		Browser:   "chrome",
		Platform:  platformMacOS,
		Name:      "chrome-157-macos",
		Previous:  "chrome-156-macos",
		Installed: "157.0.8103.39",
		Captures:  []planned{{Scenario: "page", Samples: 3}},
	}
	o := &outcome{
		p:   p,
		rep: &report{plan: p},
		errs: []error{
			errors.New("generator refused"),
		},
	}

	_, body := r.prContent([]*outcome{o})

	if !strings.Contains(body, "captures not obtained") {
		t.Errorf("evidence/body claimed captures without completion:\n%s", body)
	}

	if strings.Count(body, "profile diff was not produced") < 2 {
		t.Errorf("evidence/body claimed a diff that was not produced:\n%s", body)
	}
}

// Capture failures map to the fixed safe categories, and generator
// failures name the generator and a safe rule name only.
func TestFailureCategories(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want string
	}{
		{errors.New("lost the refresh lock on the Windows PC"), failCaptureLockLost},
		{errors.New("ssh: connect to host: Connection refused"), failCaptureMachineUnreachable},
		{errors.New("browser did not start"), failCaptureBrowserNotStarted},
		{errors.New("captures in staging refused: no capture of page"), failCaptureScenarioIncomplete},
		{errors.New("browser updated during the run; capture again"), failCaptureVersionDrift},
		{&noRetryError{err: errHidden}, failCaptureHidden},
		{errors.New("something unexpected"), failOther},
	} {
		if got := classifyCaptureError(tc.err, nil); got != tc.want {
			t.Errorf("classifyCaptureError(%v) = %q; want %q", tc.err, got, tc.want)
		}
	}

	for _, tc := range []struct {
		raw  string
		want string
	}{
		{`gap rule "chrome-159-macos.h3-page.local-roots: sample 1" matched too few`, "chrome-159-macos.h3-page.local-roots"},
		{`pin: "firefox-*-macos.ech.pagetrace.json.gz: sample *, connection *": "why",`, "firefox-*-macos.ech.pagetrace.json.gz"},
		{`sampleGaps pins "chrome-159-macos.h3-page: sample *", which no longer appears`, "chrome-159-macos.h3-page"},
		{`sampleGaps pins "firefox-159-linux.h3-broken.local-roots: sample 2: keepAlive"`, "firefox-159-linux.h3-broken.local-roots"},
		{`gap rule "tls.foo"`, ""},
		{`pin: "kinds.foo": "why",`, ""},
		{`bad name with spaces "no rule"`, ""},
	} {
		if got := generatorRuleName(tc.raw); got != tc.want {
			t.Errorf("generatorRuleName(%q) = %q; want %q", tc.raw, got, tc.want)
		}
	}

	r := &refreshRun{Dir: t.TempDir(), Mode: modeQuick, Stamp: "stamp"}
	o := &outcome{
		p: &plan{
			Target:    "chrome",
			Browser:   "chrome",
			Platform:  platformMacOS,
			Name:      "chrome-157-macos",
			Previous:  "chrome-156-macos",
			Installed: "157.0.8103.39",
		},
		rep: &report{plan: &plan{Name: "chrome-157-macos"}},
		failures: []failure{
			{category: failGenerator, generator: "hellogen", rule: "chrome-159-macos.h3-page.local-roots"},
			{category: failGenerator, generator: "h3gen", rule: "tls.foo"},
			{category: failTests, tests: []string{"TestHTTP3", "bad name"}},
			{category: failRealcheck, counts: realcheckCounts{ComparedEndpoints: 2, Fields: 4, Same: 3, Differ: 1}},
		},
	}

	_, body := r.prContent([]*outcome{o})
	for _, want := range []string{
		"category `generator`",
		"Generator: `hellogen`",
		"Rule: `chrome-159-macos.h3-page.local-roots`",
		"Generator: `h3gen`",
		"Rule: `other`",
		"category `tests`",
		"Failing tests: TestHTTP3",
		"category `realcheck`",
		"Realcheck counts: 2 endpoints, 4 fields",
		"refresh.log in the run's staging directory `stamp`",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("PR body lacks %q:\n%s", want, body)
		}
	}

	if strings.Contains(body, "bad name") {
		t.Errorf("unsafe test name entered PR body:\n%s", body)
	}
}

// -pr excludes every path under the staging directory from allowedRunFiles.
func TestAllowedRunFilesExcludesStaging(t *testing.T) {
	root := findRepoRoot()
	if root == "" {
		t.Fatal("no repository root")
	}

	r := &refreshRun{
		Dir:  filepath.Join(root, "profiles", "data"),
		Mode: modeQuick,
	}
	p := &plan{
		Name:      "chrome-157-macos",
		Browser:   "chrome",
		Platform:  platformMacOS,
		Installed: "157.0.8103.39",
		Target:    "chrome",
	}
	o := &outcome{
		p:      p,
		rep:    &report{installed: true},
		report: "reports/refresh-chrome-157-macos-2026-12-25.md",
	}

	allowed := r.allowedRunFiles([]*outcome{o})
	if allowed.allow("profiles/data/chrome-157-macos.json") {
		t.Error("a profile under the staging directory was allowed")
	}

	if !allowed.allow("internal/harness/testdata/captures/chrome-157-macos.json") {
		t.Error("a capture outside the staging directory was refused")
	}
}

// -staging inside testdata, profiles or reports is refused.
func TestStagingInsideInputsRefused(t *testing.T) {
	t.Chdir("../..") // internal/harness

	root := findRepoRoot()
	for _, bad := range []string{
		"testdata/staging",
		"testdata",
		"reports/staging",
		"../../profiles/data/staging",
		"../../profiles",
		filepath.Join(root, "profiles", "staging"),
	} {
		if err := validateStagingDir(bad); err == nil {
			t.Errorf("validateStagingDir(%q) = nil; want a refusal", bad)
		}
	}

	for _, ok := range []string{".refresh", "staging", ".git/refresh"} {
		if err := validateStagingDir(ok); err != nil {
			t.Errorf("validateStagingDir(%q) returned %v; want allowed", ok, err)
		}
	}
}

// A persisted CaptureCategory that is not one of the constants becomes
// other when plan.json is loaded.
func TestLoadRunValidatesCaptureCategory(t *testing.T) {
	r := &refreshRun{
		Dir:   t.TempDir(),
		Stamp: "stamp",
		Mode:  modeQuick,
		Plans: []*plan{
			{Target: "chrome", Browser: "chrome", Platform: platformMacOS, CaptureErr: "x", CaptureCategory: failCaptureLockLost},
			{Target: "firefox", Browser: "firefox", Platform: platformMacOS, CaptureErr: "y", CaptureCategory: "not-a-category"},
		},
	}

	if err := r.save(); err != nil {
		t.Fatal(err)
	}

	got, err := loadRun(r.Dir)
	if err != nil {
		t.Fatal(err)
	}

	if got.Plans[0].CaptureCategory != failCaptureLockLost {
		t.Errorf("valid category became %q", got.Plans[0].CaptureCategory)
	}

	if got.Plans[1].CaptureCategory != failOther {
		t.Errorf("unknown category became %q; want %q", got.Plans[1].CaptureCategory, failOther)
	}
}

// A profile diff too long for a pull request is cut at a line, and the
// lines left out are counted.
func TestShortenDiff(t *testing.T) {
	const text = "- one\n- two\n- three\n"

	if got := shortenDiff(text, len(text)); got != text {
		t.Errorf("a diff that fits became %q", got)
	}

	if got, want := shortenDiff(text, 14), "- one\n- two\n\n1 more lines are in the committed report.\n"; got != want {
		t.Errorf("got %q; want %q", got, want)
	}

	if got, want := shortenDiff(text, 3), "\n3 more lines are in the committed report.\n"; got != want {
		t.Errorf("got %q; want %q", got, want)
	}
}

// The body of a run of many targets fits a pull request.
func TestPRBodyFitsManyTargets(t *testing.T) {
	outcomes := make([]*outcome, 200)
	for i := range outcomes {
		outcomes[i] = runOutcome()
	}

	r := &refreshRun{Dir: t.TempDir(), Mode: modeQuick, Stamp: "stamp"}
	if full := r.prBody(outcomes, false, maxPRDiffs); len(full) <= maxPRBody {
		t.Fatalf("the full body is only %d bytes", len(full))
	}

	if _, body := r.prContent(outcomes); len(body) > 65536 {
		t.Errorf("body of %d bytes; want at most GitHub's 65536", len(body))
	}
}

// A capture step that fails keeps the scenarios it finished, and only
// those: a file without a summary line is taken again.
func TestKeepFinished(t *testing.T) {
	p := &plan{
		Target: "chrome", Browser: "chrome", Platform: platformMacOS, Tool: "chrome", Name: "chrome-159-macos", Installed: "159.0.1.1",
		Captures: []planned{{Scenario: "http1", Samples: 3}, {Scenario: "cookies", Samples: 3}, {Scenario: "cors", Samples: 3}},
	}
	r := &refreshRun{Dir: t.TempDir(), Plans: []*plan{p}}
	staged := r.stagedCaptures(p)

	if err := os.MkdirAll(staged, 0o750); err != nil {
		t.Fatal(err)
	}

	for _, sc := range []string{"http1", "cookies", "cors"} {
		if err := os.WriteFile(filepath.Join(staged, "chrome-159-macos."+sc+".pagetrace.json.gz"), []byte(sc), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	done := make([]summaryLine, 0, 2)
	for _, sc := range []string{"http1", "cookies"} {
		done = append(done, summaryLine{Scenario: sc, Name: p.Name, UserAgent: "Mozilla/5.0", Samples: 3, File: "chrome-159-macos." + sc + ".pagetrace.json.gz"})
	}

	summary := filepath.Join(t.TempDir(), "summary.jsonl")
	if err := writeSummaryLines(summary, done); err != nil {
		t.Fatal(err)
	}

	var lines []summaryLine
	if err := r.keepFinished(t.Context(), r.machine(p), p, summary, p.Captures, &lines); err != nil {
		t.Fatal(err)
	}

	kept, saved, proven := r.provenCompleted(p)
	if !proven || len(kept) != 2 || len(saved) != 2 || kept["http1"].Label == "" || kept["cookies"].Label == "" {
		t.Errorf("kept %v, proven %v; want http1 and cookies", kept, proven)
	}

	if _, err := os.Stat(filepath.Join(staged, "chrome-159-macos.cors.pagetrace.json.gz")); !os.IsNotExist(err) {
		t.Errorf("the unfinished scenario's file: %v; want it removed", err)
	}
}

// No plan starts its timed scenarios while another has others left, one
// that failed counts as done, and only quietAtOnce run at a time.
func TestQuietPhase(t *testing.T) {
	plans := []*plan{{}, {}, {}, {}}
	q := newQuietPhase(len(plans))

	var entered atomic.Int32

	for _, p := range plans[:3] {
		go func() {
			if q.enter(t.Context(), p) == nil {
				entered.Add(1)
			}
		}()
	}

	time.Sleep(50 * time.Millisecond)

	if n := entered.Load(); n != 0 {
		t.Fatalf("%d plans entered while one had other scenarios left", n)
	}

	q.othersDone(plans[3])
	q.othersDone(plans[3])

	deadline := time.Now().Add(5 * time.Second)
	for entered.Load() < quietAtOnce && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}

	time.Sleep(50 * time.Millisecond)

	if n := entered.Load(); n != quietAtOnce {
		t.Fatalf("%d plans at once; want %d", n, quietAtOnce)
	}

	q.leave()

	for entered.Load() < 3 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}

	if n := entered.Load(); n != 3 {
		t.Errorf("%d plans entered in all; want 3", n)
	}
}

// Plans that capture at once save the run's state while the others change
// theirs (go test -race).
func TestPlansSaveAtOnce(t *testing.T) {
	plans := make([]*plan, 8)
	for i := range plans {
		plans[i] = &plan{Target: "chrome", Browser: "chrome", Platform: platformMacOS}
	}

	r := &refreshRun{Dir: t.TempDir(), Plans: plans}

	var wg sync.WaitGroup

	for _, p := range plans {
		wg.Go(func() {
			for range 20 {
				r.update(func() { p.Completed = append(p.Completed, scenarioProof{Label: "page"}) })

				if err := r.save(); err != nil {
					t.Error(err)
				}
			}
		})
	}

	wg.Wait()

	saved, err := loadRun(r.Dir)
	if err != nil {
		t.Fatal(err)
	}

	for i, p := range saved.Plans {
		if len(p.Completed) != 20 {
			t.Errorf("plan %d saved %d scenarios; want 20", i, len(p.Completed))
		}
	}
}
