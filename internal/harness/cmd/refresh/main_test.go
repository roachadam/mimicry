package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// One target's capture failing records the failure on that plan and saves
// it, leaving the other targets' captures untouched so the run can finish
// them.
func TestCaptureRecordsTargetFailure(t *testing.T) {
	orig := capturePlanFn
	t.Cleanup(func() { capturePlanFn = orig })

	dir := t.TempDir()
	r := &refreshRun{
		Dir:  dir,
		Mode: modeQuick,
		Plans: []*plan{
			{Target: "chrome", Browser: "chrome", Platform: platformMacOS},
			{Target: "firefox", Browser: "firefox", Platform: platformMacOS},
		},
	}

	var (
		mu  sync.Mutex
		ran = map[string]bool{}
	)

	capturePlanFn = func(_ *refreshRun, _ context.Context, p *plan) error {
		mu.Lock()

		ran[p.Target] = true

		mu.Unlock()

		if p.Target == "chrome" {
			return errors.New("no request within 1m5s")
		}

		p.Finished = time.Now()
		p.Measured = []summaryLine{{Scenario: "page"}}

		return nil
	}

	if err := r.capture(t.Context()); err != nil {
		t.Fatalf("capture returned %v; target failures belong on their plans", err)
	}

	mu.Lock()
	defer mu.Unlock()

	for _, target := range []string{"chrome", "firefox"} {
		if !ran[target] {
			t.Errorf("%s did not capture", target)
		}
	}

	if r.Plans[0].CaptureErr != "no request within 1m5s" {
		t.Errorf("chrome CaptureErr %q", r.Plans[0].CaptureErr)
	}

	if r.Plans[1].CaptureErr != "" || r.Plans[1].Finished.IsZero() {
		t.Errorf("firefox CaptureErr %q, Finished %v; want a complete capture", r.Plans[1].CaptureErr, r.Plans[1].Finished)
	}

	saved, err := loadRun(dir)
	if err != nil {
		t.Fatal(err)
	}

	if saved.Plans[0].CaptureErr == "" {
		t.Error("saved plan lost chrome's capture failure")
	}
}

// An interrupt still ends capture with its error instead of treating the
// cancelled plans as ordinary target failures to finish without.
func TestCaptureInterruptReturnsError(t *testing.T) {
	orig := capturePlanFn
	t.Cleanup(func() { capturePlanFn = orig })

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	started := make(chan struct{})

	capturePlanFn = func(_ *refreshRun, ctx context.Context, _ *plan) error {
		close(started)
		cancel()
		<-ctx.Done()

		return ctx.Err()
	}

	r := &refreshRun{
		Dir:  t.TempDir(),
		Mode: modeQuick,
		Plans: []*plan{{
			Target: "chrome", Browser: "chrome", Platform: platformMacOS,
		}},
	}

	if err := r.capture(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("capture returned %v, want context.Canceled", err)
	}
}

// finish derives the targets whose captures completed even when another
// target's capture failed, lists the failed one as FAIL (capture), and
// exits non-zero.
func TestFinishMarksCaptureFailureAndContinues(t *testing.T) {
	t.Chdir("../..") // profilesDir and capturesDir are relative to internal/harness

	r := &refreshRun{
		Dir:  t.TempDir(),
		Mode: modeQuick,
		Plans: []*plan{
			{
				Target:     "chrome-windows",
				Browser:    "chrome",
				Platform:   platformMacOS,
				CaptureErr: "no request within 1m5s",
			},
			{
				Target:    "chrome",
				Browser:   "chrome",
				Platform:  platformMacOS,
				Name:      "chrome-159-macos",
				Previous:  "chrome-159-macos",
				InPlace:   true,
				Captures:  []planned{{Scenario: "page", Samples: 1}},
				Installed: "159.0.1.1",
				Version:   "159",
				Finished:  time.Now(),
				Started:   time.Now(),
			},
		},
	}

	err := r.finish(t.Context(), config{deriveOnly: true})
	if err == nil {
		t.Fatal("finish returned nil despite a capture failure")
	}

	data, rerr := os.ReadFile(filepath.Join(r.Dir, "summary.txt"))
	if rerr != nil {
		t.Fatal(rerr)
	}

	summary := string(data)
	if !strings.Contains(summary, "chrome-windows: FAIL (capture): no request within 1m5s") {
		t.Errorf("summary:\n%s\nwant chrome-windows FAIL (capture)", summary)
	}

	if !strings.Contains(summary, "chrome: FAIL:") || strings.Contains(summary, "chrome: FAIL (capture)") {
		t.Errorf("summary:\n%s\nwant the completed target attempted, not marked FAIL (capture)", summary)
	}
}

// A lost lock aborts the run's context and is returned with any other
// error.
func TestLockErrorCancelsRun(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	r := &refreshRun{cancel: cancel}

	lost := errors.New("lost the refresh lock")
	r.setLockError(lost)

	if ctx.Err() == nil {
		t.Error("setLockError did not cancel the run context")
	}

	if !errors.Is(r.lockError(), lost) {
		t.Errorf("lockError() = %v, want %v", r.lockError(), lost)
	}

	other := errors.New("capture failed")

	err := joinLockError(r, other)
	if !errors.Is(err, lost) || !errors.Is(err, other) {
		t.Errorf("joinLockError = %v; want both errors", err)
	}
}

// Two runs starting in the same second on one Mac get different staging
// directories, because the name includes the process id.
func TestRunStampUniquePerProcess(t *testing.T) {
	now := time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)

	a, b := runStamp(now, 101), runStamp(now, 102)
	if a == b {
		t.Fatalf("same stamp %q for two processes", a)
	}

	if a != "20261223-120000-101" || b != "20261223-120000-102" {
		t.Errorf("stamps %q, %q; want the start time and pid", a, b)
	}
}

// -resume recaptures only the incomplete targets: one with CaptureErr set
// or Finished zero, leaving complete targets untouched.
func TestResumeCapturesOnlyIncompleteTarget(t *testing.T) {
	origPreflight, origBuild, origCapture := preflightFunc, buildFunc, capturePlanFn
	t.Cleanup(func() {
		preflightFunc, buildFunc, capturePlanFn = origPreflight, origBuild, origCapture
	})

	now := time.Now()
	complete := &plan{Target: "chrome", Browser: "chrome", Platform: platformMacOS, Installed: "159.0.1.1", Finished: now, Started: now}
	failed := &plan{Target: "firefox", Browser: "firefox", Platform: platformMacOS, Installed: "159.0.1.1", Finished: now, Started: now, CaptureErr: "exit status 1", Captures: []planned{{Scenario: "page", Samples: 1}}}
	other := &plan{Target: "edge", Browser: "edge", Platform: platformMacOS, Installed: "159.0.1.1", Finished: now, Started: now}

	buildFunc = func(_ context.Context, _ string, _ string, _ string) (string, error) {
		return filepath.Join(t.TempDir(), "capture"), nil
	}

	preflightFunc = func(_ context.Context, _ *machine) (*preflightReport, error) {
		rep := &preflightReport{}

		for _, b := range []struct{ name, version string }{{"chrome", "159.0.1.1"}, {"firefox", "159.0.1.1"}, {"edge", "159.0.1.1"}} {
			rep.Browsers = append(rep.Browsers, struct {
				Name       string `json:"name"`
				App        string `json:"app"`
				Version    string `json:"version"`
				Unapproved bool   `json:"unapproved"`
			}{Name: b.name, Version: b.version})
		}

		return rep, nil
	}

	var captured []string

	capturePlanFn = func(_ *refreshRun, _ context.Context, p *plan) error {
		captured = append(captured, p.Target)
		p.Finished = time.Now()
		p.Measured = []summaryLine{{Scenario: "page"}}
		p.Completed = []string{"page"}

		return nil
	}

	r := &refreshRun{Dir: t.TempDir(), Mode: modeQuick, Plans: []*plan{complete, failed, other}}

	if err := r.resumeCapture(t.Context()); err != nil {
		t.Fatal(err)
	}

	if len(captured) != 1 || captured[0] != "firefox" {
		t.Fatalf("captured %v; want only the failed firefox target", captured)
	}

	if complete.Finished != now || other.Finished != now || complete.CaptureAttempt != 0 || other.CaptureAttempt != 0 {
		t.Error("resume changed a complete target")
	}

	if failed.CaptureErr != "" || failed.Finished.IsZero() {
		t.Errorf("failed target after resume: CaptureErr %q, Finished %v", failed.CaptureErr, failed.Finished)
	}
}

// -resume refuses to recapture when the browser version on the machine no
// longer matches the plan, so a profile never mixes builds.
func TestResumeRefusesVersionDrift(t *testing.T) {
	origPreflight, origBuild, origCapture := preflightFunc, buildFunc, capturePlanFn
	t.Cleanup(func() {
		preflightFunc, buildFunc, capturePlanFn = origPreflight, origBuild, origCapture
	})

	failed := &plan{Target: "firefox", Browser: "firefox", Platform: platformMacOS, Installed: "159.0.1.1", Finished: time.Now(), CaptureErr: "exit status 1"}

	buildFunc = func(_ context.Context, _ string, _ string, _ string) (string, error) {
		return filepath.Join(t.TempDir(), "capture"), nil
	}

	preflightFunc = func(_ context.Context, _ *machine) (*preflightReport, error) {
		rep := &preflightReport{}

		rep.Browsers = append(rep.Browsers, struct {
			Name       string `json:"name"`
			App        string `json:"app"`
			Version    string `json:"version"`
			Unapproved bool   `json:"unapproved"`
		}{Name: "firefox", Version: "160.0.1.1"})

		return rep, nil
	}

	called := false

	capturePlanFn = func(_ *refreshRun, _ context.Context, _ *plan) error {
		called = true
		return nil
	}

	r := &refreshRun{Dir: t.TempDir(), Mode: modeQuick, Plans: []*plan{failed}}

	err := r.resumeCapture(t.Context())
	if err == nil || !strings.Contains(err.Error(), "refusing to mix browser builds") {
		t.Fatalf("resumeCapture returned %v; want a version-drift refusal", err)
	}

	if called {
		t.Error("resume captured despite version drift")
	}
}

// -retries bounds automatic retries: a target that keeps failing is tried
// once plus the configured retries and then reported.
func TestRetriesBounded(t *testing.T) {
	orig := capturePlanFn
	t.Cleanup(func() { capturePlanFn = orig })

	calls := 0

	capturePlanFn = func(_ *refreshRun, _ context.Context, _ *plan) error {
		calls++
		return errors.New("no request within 1m5s")
	}

	r := &refreshRun{
		Dir:     t.TempDir(),
		Mode:    modeQuick,
		Retries: 2,
		Plans:   []*plan{{Target: "chrome", Browser: "chrome", Platform: platformMacOS}},
	}

	if err := r.capture(t.Context()); err != nil {
		t.Fatal(err)
	}

	if calls != 3 {
		t.Errorf("capture attempted %d times; want 1 + 2 retries", calls)
	}

	if r.Plans[0].CaptureErr == "" {
		t.Error("final capture failure was not recorded")
	}

	saved, err := loadRun(r.Dir)
	if err != nil {
		t.Fatal(err)
	}

	if saved.Plans[0].CaptureErr == "" || saved.Plans[0].CaptureAttempt != 3 {
		t.Errorf("saved plan: CaptureErr %q, attempts %d; want the failure and 3 attempts persisted", saved.Plans[0].CaptureErr, saved.Plans[0].CaptureAttempt)
	}
}

// Retrying a failed target leaves a target that succeeded alone, and the
// other target's completed capture still lets the run continue.
func TestRetryOnlyFailedTarget(t *testing.T) {
	orig := capturePlanFn
	t.Cleanup(func() { capturePlanFn = orig })

	var (
		mu    sync.Mutex
		calls = map[string]int{}
	)

	capturePlanFn = func(_ *refreshRun, _ context.Context, p *plan) error {
		mu.Lock()

		calls[p.Target]++

		mu.Unlock()

		if p.Target == "chrome" {
			return errors.New("no request within 1m5s")
		}

		p.Finished = time.Now()
		p.Measured = []summaryLine{{Scenario: "page"}}

		return nil
	}

	r := &refreshRun{
		Dir:     t.TempDir(),
		Mode:    modeQuick,
		Retries: 1,
		Plans: []*plan{
			{Target: "chrome", Browser: "chrome", Platform: platformMacOS},
			{Target: "firefox", Browser: "firefox", Platform: platformMacOS},
		},
	}

	if err := r.capture(t.Context()); err != nil {
		t.Fatal(err)
	}

	mu.Lock()
	defer mu.Unlock()

	if calls["chrome"] != 2 || calls["firefox"] != 1 {
		t.Errorf("calls %v; want chrome retried once and firefox captured once", calls)
	}

	if r.Plans[0].CaptureErr == "" {
		t.Error("chrome's final failure was not recorded")
	}

	if r.Plans[1].CaptureErr != "" || r.Plans[1].Finished.IsZero() {
		t.Errorf("firefox after retry round: CaptureErr %q, Finished %v; want complete", r.Plans[1].CaptureErr, r.Plans[1].Finished)
	}
}

// A cancelled context stops capture at once and is not retried.
func TestCancelledCaptureNotRetried(t *testing.T) {
	orig := capturePlanFn
	t.Cleanup(func() { capturePlanFn = orig })

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	calls := 0

	capturePlanFn = func(_ *refreshRun, ctx context.Context, _ *plan) error {
		calls++

		cancel()
		<-ctx.Done()

		return ctx.Err()
	}

	r := &refreshRun{
		Dir:     t.TempDir(),
		Mode:    modeQuick,
		Retries: 3,
		Plans:   []*plan{{Target: "chrome", Browser: "chrome", Platform: platformMacOS}},
	}

	if err := r.capture(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("capture returned %v; want context.Canceled", err)
	}

	if calls != 1 {
		t.Errorf("capture attempted %d times after cancellation; want 1", calls)
	}
}

// A lost lock cancels the run and is not retried.
func TestLostLockNotRetried(t *testing.T) {
	orig := capturePlanFn
	t.Cleanup(func() { capturePlanFn = orig })

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	calls := 0

	r := &refreshRun{
		Dir:     t.TempDir(),
		Mode:    modeQuick,
		Retries: 3,
		cancel:  cancel,
		Plans:   []*plan{{Target: "chrome", Browser: "chrome", Platform: platformMacOS}},
	}

	capturePlanFn = func(run *refreshRun, _ context.Context, _ *plan) error {
		calls++

		run.setLockError(errors.New("lost the refresh lock"))

		return errors.New("capture failed")
	}

	if err := r.capture(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("capture returned %v; want context.Canceled", err)
	}

	if r.lockError() == nil {
		t.Error("lost lock was not recorded")
	}

	if calls != 1 {
		t.Errorf("capture attempted %d times after losing the lock; want 1", calls)
	}
}

// A preflight problem is not retried.
func TestPreflightProblemNotRetried(t *testing.T) {
	orig := capturePlanFn
	t.Cleanup(func() { capturePlanFn = orig })

	calls := 0

	capturePlanFn = func(_ *refreshRun, _ context.Context, _ *plan) error {
		calls++
		return &noRetryError{err: errors.New("preflight failed")}
	}

	r := &refreshRun{
		Dir:     t.TempDir(),
		Mode:    modeQuick,
		Retries: 3,
		Plans:   []*plan{{Target: "chrome", Browser: "chrome", Platform: platformMacOS}},
	}

	if err := r.capture(t.Context()); err != nil {
		t.Fatal(err)
	}

	if calls != 1 {
		t.Errorf("capture attempted %d times for a preflight problem; want 1", calls)
	}

	if !r.Plans[0].CaptureNoRetry {
		t.Error("preflight problem was not marked no-retry")
	}
}
