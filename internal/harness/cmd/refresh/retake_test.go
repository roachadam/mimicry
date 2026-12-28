package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestQuestioned(t *testing.T) {
	p := &plan{
		Name: "chrome-159-macos",
		Captures: []planned{
			{Scenario: "page"},
			{Scenario: "h3-page"},
			{Scenario: "h3-page", LocalRoots: true},
			{Scenario: "h3-discovery", LocalRoots: true},
			{Scenario: "h3-broken", LocalRoots: true},
			{Scenario: "proxy-https-h1"},
			{Scenario: "proxy-https-h1-auth"},
		},
		Retaken: []string{"h3-broken.local-roots"},
	}

	for _, tc := range []struct {
		name, output string
		want         []string
	}{
		{"sample", "h3gen: chrome-159-macos.h3-page.local-roots: sample 2: x", []string{"h3-page.local-roots"}},
		{"unforced twin", "chrome-159-macos.h3-page: sample 2: x", []string{"h3-page"}},
		{"longest label", "(chrome-159-macos.proxy-https-h1-auth sample 2: 1)", []string{"proxy-https-h1-auth"}},
		{"file name", "chrome-159-macos.proxy-https-h1.proxytrace.json: bad", []string{"proxy-https-h1"}},
		{"rule bound", `gap rule "chrome-*-macos.h3-page.local-roots: x" matched 7 keys: chrome-159-macos.h3-discovery.local-roots: sample 1`, []string{"h3-discovery.local-roots"}},
		{"default scenario's file", "/overlay/chrome-159-macos.h2trace.json: sample 2: x", []string{"page"}},
		{"profile's own file", "/chrome/chrome-159-macos.json: x", nil},
		{"already retaken", "chrome-159-macos.h3-broken.local-roots: sample 1: x", nil},
		{"stale pin", `sampleGaps pins "chrome-159-macos.h3-page: sample 1: x", which no longer appears: remove it`, nil},
		{"another profile", "chrome-158-macos.h3-page: sample 1, xchrome-159-macos.h3-page: y", nil},
		{"no capture named", "chrome-159-macos: no unanswered fresh QUIC attempt", nil},
	} {
		if got := p.questioned(tc.output); !slices.Equal(got, tc.want) {
			t.Errorf("%s: questioned %v, want %v", tc.name, got, tc.want)
		}
	}
}

// retakeRun is a run whose one plan has captured the scenarios http1 and
// kinds, with captures faked: each writes its file again with the attempt's
// number, and says which scenarios it took.
func retakeRun(t *testing.T) (*refreshRun, *plan, *[]string) {
	t.Helper()

	p := &plan{
		Target: "chrome", Browser: "chrome", Platform: platformMacOS, Name: "chrome-159-macos", Installed: "159.0.1",
		Captures: []planned{{Scenario: "http1", Samples: 3}, {Scenario: "kinds", Samples: 3}},
	}
	r := &refreshRun{Dir: t.TempDir(), Mode: modeFull, Plans: []*plan{p}}

	var took []string

	orig := capturePlanFn
	t.Cleanup(func() { capturePlanFn = orig })

	capturePlanFn = func(r *refreshRun, _ context.Context, p *plan) error {
		staged := r.stagedCaptures(p)
		if err := os.MkdirAll(staged, 0o750); err != nil {
			return err
		}

		have, lines, proven := r.provenCompleted(p)
		if len(p.Completed) > 0 && !proven {
			t.Error("the scenarios kept are not proven complete")
		}

		for _, c := range p.Captures {
			if _, ok := have[c.label()]; ok {
				continue
			}

			took = append(took, c.label())

			file := p.Name + "." + c.label() + ".h1trace.json"
			if err := os.WriteFile(filepath.Join(staged, file), []byte{byte('0' + p.CaptureAttempt)}, 0o600); err != nil {
				return err
			}

			line := summaryLine{Name: p.Name, Scenario: c.label(), Samples: 3, UserAgent: "x", File: file}
			if err := r.record(p, c, []summaryLine{line}, &lines); err != nil {
				return err
			}
		}

		p.Finished = time.Now()

		return r.saveRecorded(p, lines)
	}

	if err := r.captureAttempts(t.Context(), r.Plans); err != nil {
		t.Fatal(err)
	}

	p.prepared = true
	took = nil

	return r, p, &took
}

// refuseKinds has derive refuse a sample of kinds times times.
func refuseKinds(t *testing.T, times int) {
	t.Helper()

	orig := deriveFn
	t.Cleanup(func() { deriveFn = orig })

	deriveFn = func(_ *refreshRun, _ context.Context, p *plan, _ *report) (string, error) {
		if times--; times >= 0 {
			return "", &generatorRefusalError{generator: "h3gen", err: errors.New("refused"), output: p.Name + ".kinds: sample 2: odd"}
		}

		return "profile.json", nil
	}
}

func TestDeriveRetakesQuestionedScenario(t *testing.T) {
	r, p, took := retakeRun(t)
	refuseKinds(t, 1)

	o := &outcome{p: p, rep: &report{plan: p, run: r}}
	if err := r.deriveAll(t.Context(), []*outcome{o}); err != nil {
		t.Fatal(err)
	}

	if o.derived == "" || len(o.errs) > 0 {
		t.Errorf("derived %q with errors %v, want a profile", o.derived, o.errs)
	}

	if !slices.Equal(*took, []string{"kinds"}) {
		t.Errorf("captured %v again, want kinds alone", *took)
	}

	first, err := os.ReadFile(filepath.Join(r.Dir, "chrome", "questioned", "chrome-159-macos.kinds.h1trace.json"))
	if err != nil || string(first) != "1" {
		t.Errorf("the first capture kept is %q (%v), want attempt 1's", first, err)
	}

	if text := retakenText(o); !strings.Contains(text, "`kinds`") {
		t.Errorf("the pull request says %q, want kinds named", text)
	}
}

func TestDeriveRetakesOnce(t *testing.T) {
	r, p, took := retakeRun(t)
	refuseKinds(t, 5)

	o := &outcome{p: p, rep: &report{plan: p, run: r}}
	if err := r.deriveAll(t.Context(), []*outcome{o}); err != nil {
		t.Fatal(err)
	}

	if len(*took) != 1 || o.derived != "" || len(o.failures) != 1 || o.failures[0].category != failGenerator {
		t.Errorf("captured %v, derived %q, failures %+v; want one retake and the refusal", *took, o.derived, o.failures)
	}
}

// A resumed run that captured nothing has no machine ready to capture on.
func TestDeriveWithoutMachineDoesNotRetake(t *testing.T) {
	r, p, took := retakeRun(t)
	refuseKinds(t, 1)

	p.prepared = false

	o := &outcome{p: p, rep: &report{plan: p, run: r}}
	if err := r.deriveAll(t.Context(), []*outcome{o}); err != nil {
		t.Fatal(err)
	}

	if len(*took) != 0 || len(o.failures) != 1 {
		t.Errorf("captured %v, failures %+v; want the refusal alone", *took, o.failures)
	}
}

func TestDeriveReportsFailedRetake(t *testing.T) {
	r, p, _ := retakeRun(t)
	refuseKinds(t, 1)

	capturePlanFn = func(*refreshRun, context.Context, *plan) error { return errors.New("no request within 1m5s") }

	o := &outcome{p: p, rep: &report{plan: p, run: r}}
	if err := r.deriveAll(t.Context(), []*outcome{o}); err != nil {
		t.Fatal(err)
	}

	if !o.capture || o.derived != "" || len(o.failures) != 1 {
		t.Errorf("capture failed %t, derived %q, failures %+v; want a failed capture", o.capture, o.derived, o.failures)
	}

	if text := retakenText(o); text != "" {
		t.Errorf("the pull request says %q of a retake that failed", text)
	}
}

// A run that ends between setting captures aside and taking them again is
// incomplete, so -resume captures them.
func TestSetAsideLeavesTargetIncomplete(t *testing.T) {
	r, p, _ := retakeRun(t)

	if err := r.setAside(p, []string{"kinds"}); err != nil {
		t.Fatal(err)
	}

	saved, err := loadRun(r.Dir)
	if err != nil {
		t.Fatal(err)
	}

	if got := saved.incompletePlans(); len(got) != 1 {
		t.Errorf("%d incomplete targets saved, want the one set aside", len(got))
	}
}

func TestTestedBy(t *testing.T) {
	p := &plan{
		Name: "brave-159-macos",
		Captures: []planned{
			{Scenario: "kinds"},
			{Scenario: "proxy-plain"},
			{Scenario: "proxy-plain-auth"},
			{Scenario: "proxy-https"},
			{Scenario: "proxy-https-h1-auth"},
			{Scenario: "http1"},
			{Scenario: "connections"},
			{Scenario: "h3-page", LocalRoots: true},
			{Scenario: "h3-broken"},
			{Scenario: "h3-broken", LocalRoots: true},
		},
		Retaken: []string{"h3-broken"},
	}

	got := p.testedBy([]string{
		"TestKindsMatchBrowserTraces",
		"TestKindsMatchBrowserTraces/brave-159-macos",
		"TestKindsMatchBrowserTraces/brave-159-macos/kinds",
		"TestProxyMatchesBrowser/brave-159-macos/plain-auth-upfront",
		"TestConnectionsMatchBrowser/brave-159-macos",
		"TestHTTPSProxyMatchesBrowser/brave-159-macos/h2",
		"TestHTTPSProxyMatchesBrowser/brave-159-macos/h1-auth",
		"TestHPACKReproducesBrowserBlocks/brave-159-macos/http1_sample_2",
		"TestQPACKReproducesBrowserSections/brave-159-macos/h3-page.local-roots_sample_1_connection_1",
		"TestHTTP3EdgeMatchesBrowser/brave-159-macos/h3-broken/fast",
	})
	if want := []string{"kinds", "proxy-plain-auth", "proxy-https", "proxy-https-h1-auth", "http1", "connections", "h3-page.local-roots", "h3-broken.local-roots"}; !slices.Equal(got, want) {
		t.Errorf("testedBy %v, want %v", got, want)
	}
}

// failedRun is retakeRun after its tests failed on kinds, with installing
// left to a repository of its own and the tests' next run ending in err.
func failedRun(t *testing.T, err error) (*refreshRun, *outcome, *[]string) {
	t.Helper()

	r, p, took := retakeRun(t)

	repo := filepath.Join(t.TempDir(), "internal", "harness")
	for _, dir := range []string{filepath.Join(repo, capturesDir), filepath.Join(repo, profilesDir), filepath.Join(r.Dir, "chrome", "overlay")} {
		if err := os.MkdirAll(dir, 0o750); err != nil {
			t.Fatal(err)
		}
	}

	t.Chdir(repo)

	origDerive, origGenerate, origTest := deriveFn, generateProfilesFn, goTestFn

	t.Cleanup(func() { deriveFn, generateProfilesFn, goTestFn = origDerive, origGenerate, origTest })

	deriveFn = func(r *refreshRun, _ context.Context, p *plan, _ *report) (string, error) {
		path := filepath.Join(r.Dir, p.Target, p.Name+".json")

		return path, errors.Join(
			os.RemoveAll(filepath.Join(r.Dir, p.Target, "overlay")),
			os.CopyFS(filepath.Join(r.Dir, p.Target, "overlay"), os.DirFS(r.stagedCaptures(p))),
			os.WriteFile(path, []byte("{}"), 0o600))
	}
	generateProfilesFn = func(*refreshRun, context.Context, *installTxn) error { return nil }
	goTestFn = func(context.Context, *plan, string, string, []string) ([]byte, error) { return nil, err }

	o := &outcome{p: p, derived: "first.json", rep: &report{plan: p, run: r, installed: true, tests: &result{
		err:         errors.New("exit status 1"),
		rerun:       []string{"TestKinds"},
		failedAlone: []string{"TestKinds/chrome-159-macos/kinds"},
	}}}

	return r, o, took
}

func TestRetakeFailedPasses(t *testing.T) {
	r, o, took := failedRun(t, nil)
	r.retakeFailed(t.Context(), []*outcome{o})

	if !slices.Equal(*took, []string{"kinds"}) || o.rep.tests.err != nil || len(o.errs) > 0 {
		t.Errorf("captured %v, tests %v, errors %v; want kinds alone and a pass", *took, o.rep.tests.err, o.errs)
	}

	got, err := os.ReadFile(filepath.Join(capturesDir, "chrome-159-macos.kinds.h1trace.json"))
	if err != nil || string(got) != "2" {
		t.Errorf("installed capture %q (%v), want attempt 2's", got, err)
	}
}

func TestRetakeFailedKeepsFailure(t *testing.T) {
	r, o, took := failedRun(t, errors.New("exit status 1"))
	r.retakeFailed(t.Context(), []*outcome{o})
	r.retakeFailed(t.Context(), []*outcome{o})

	if len(*took) != 1 || o.rep.tests.err == nil {
		t.Errorf("captured %v, tests %v; want one retake and the failure", *took, o.rep.tests.err)
	}
}

// A second capture that fails, or that the generators refuse, leaves the
// first installed, staged and proven complete.
func TestRetakeFailedKeepsFirst(t *testing.T) {
	for name, breakIt := range map[string]func(*testing.T){
		"refused": func(t *testing.T) {
			t.Helper()
			refuseKinds(t, 1)
		},
		"not captured": func(*testing.T) {
			capturePlanFn = func(*refreshRun, context.Context, *plan) error { return errors.New("no request within 1m5s") }
		},
	} {
		t.Run(name, func(t *testing.T) {
			r, o, _ := failedRun(t, nil)
			breakIt(t)
			r.retakeFailed(t.Context(), []*outcome{o})

			if o.rep.tests.err == nil || o.derived != filepath.Join(profilesDir, "chrome-159-macos.json") || len(o.failures) != 1 {
				t.Errorf("tests %v, derived %q, failures %+v; want the first capture's failure and profile, and why the second failed", o.rep.tests.err, o.derived, o.failures)
			}

			got, err := os.ReadFile(filepath.Join(r.stagedCaptures(o.p), "chrome-159-macos.kinds.h1trace.json"))
			if err != nil || string(got) != "1" {
				t.Errorf("staged capture %q (%v), want attempt 1's", got, err)
			}

			if _, _, proven := r.provenCompleted(o.p); !proven || !captureCompleted(o) {
				t.Errorf("proven complete %t, completed %t; want the first captures whole", proven, captureCompleted(o))
			}
		})
	}
}
