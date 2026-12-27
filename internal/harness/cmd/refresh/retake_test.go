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
