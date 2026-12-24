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

// -resume must refuse a run whose capture did not complete for every
// target, rather than derive a profile from an incomplete capture set.
func TestResumeRefusesIncompleteCapture(t *testing.T) {
	complete := &plan{Target: "chrome", Finished: time.Now()}
	failed := &plan{Target: "firefox", Finished: time.Now(), CaptureErr: "exit status 1"}
	uncaptured := &plan{Target: "edge"}

	for _, tc := range []struct {
		name  string
		plans []*plan
		want  string
	}{
		{name: "complete", plans: []*plan{complete}},
		{name: "failed capture", plans: []*plan{complete, failed}, want: "firefox"},
		{name: "never captured", plans: []*plan{complete, uncaptured}, want: "edge"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := &refreshRun{Dir: t.TempDir(), Plans: tc.plans}
			err := r.checkCaptured()

			if tc.want == "" {
				if err != nil {
					t.Fatalf("checkCaptured returned %v", err)
				}

				return
			}

			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("checkCaptured returned %v; want one naming %s", err, tc.want)
			}
		})
	}
}
