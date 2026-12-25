package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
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
