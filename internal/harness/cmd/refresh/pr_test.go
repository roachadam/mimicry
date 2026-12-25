package main

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/roachadam/mimicry/profiles"
)

type fakePRClient struct {
	preflightErr error
	changed      []string
	branch       string
	committed    []string
	commitMsg    string
	pushed       string
	pr           draftPR
	prErr        error
	prURL        string
	preflights   int
}

func (f *fakePRClient) Preflight(_ context.Context) error {
	f.preflights++
	return f.preflightErr
}

func (f *fakePRClient) CreateBranch(_ context.Context, name string) error {
	f.branch = name
	return nil
}

func (f *fakePRClient) ChangedFiles(_ context.Context) ([]string, error) {
	return f.changed, nil
}

func (f *fakePRClient) Commit(_ context.Context, files []string, message string) error {
	f.committed = slices.Clone(files)
	f.commitMsg = message

	return nil
}

func (f *fakePRClient) Push(_ context.Context, branch string) error {
	f.pushed = branch
	return nil
}

func (f *fakePRClient) CreateDraftPR(_ context.Context, pr draftPR) (string, error) {
	f.pr = pr
	if f.prErr != nil {
		return "", f.prErr
	}

	return f.prURL, nil
}

// -pr refuses a dirty or outdated worktree before any capture runs.
func TestPRRefusesBeforeCapture(t *testing.T) {
	t.Chdir("../..") // testdata/captures is relative to internal/harness

	orig := capturePlanFn
	t.Cleanup(func() { capturePlanFn = orig })

	for _, tc := range []struct {
		name string
		err  error
	}{
		{"dirty worktree", errors.New("worktree is not clean")},
		{"outdated worktree", errors.New("worktree is not based on current origin/main")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			captured := false

			capturePlanFn = func(_ *refreshRun, _ context.Context, _ *plan) error {
				captured = true
				return nil
			}

			fake := &fakePRClient{preflightErr: tc.err}
			cfg := config{
				mode:     modeQuick,
				mini:     "mini",
				staging:  t.TempDir(),
				pr:       true,
				prClient: fake,
			}

			err := execute(t.Context(), func() {}, cfg, "chrome")
			if err == nil || !strings.Contains(err.Error(), "-pr refused") || !strings.Contains(err.Error(), tc.err.Error()) {
				t.Fatalf("execute returned %v; want a -pr refusal", err)
			}

			if fake.preflights != 1 {
				t.Errorf("Preflight called %d times; want 1", fake.preflights)
			}

			if captured {
				t.Error("capture ran despite -pr refusing the worktree")
			}
		})
	}
}

// A successful run opens a draft PR, commits only the files the run wrote,
// and builds its body from the run's data.
func TestPROpensDraftAndCommitsOnlyRunFiles(t *testing.T) {
	t.Chdir("../..") // profilesDir and profiles are relative to internal/harness

	prev := profiles.Chrome156MacOS().Spec()

	p := &plan{
		Target:    "chrome",
		Browser:   "chrome",
		Platform:  platformMacOS,
		Tool:      "chrome",
		Name:      "chrome-157-macos",
		Previous:  prev.Name,
		Installed: "157.0.8103.39",
		Version:   "157",
		Captures:  []planned{{Scenario: "page", Samples: 3}, {Scenario: "http1", Samples: 1}},
		CapturesFrom: map[string]string{
			"hrr": "chrome-156-macos",
		},
		Finished: time.Now(),
	}
	rep := &report{
		plan:      p,
		installed: true,
		previous:  prev,
		tests:     &result{command: "go test", duration: time.Second},
		realcheck: &result{command: "realcheck", duration: 2 * time.Second},
	}
	o := &outcome{
		p:       p,
		rep:     rep,
		derived: filepath.Join(profilesDir, "chrome-156-macos.json"),
		report:  "reports/refresh-chrome-157-macos-2026-12-25.md",
	}

	fake := &fakePRClient{
		prURL: "https://github.com/roachadam/mimicry/pull/1",
		changed: []string{
			"README.md",
			"profiles/data/chrome-156-macos.json",
			"internal/harness/cmd/refresh/main.go",
			"profiles/data/chrome-157-macos.json",
			"internal/harness/testdata/captures/chrome-157-macos.json",
			"internal/harness/testdata/captures/chrome-157-macos.http1.h1trace.json",
			"profiles/profiles.gen.go",
			"internal/harness/reports/refresh-chrome-157-macos-2026-12-25.md",
		},
	}

	r := &refreshRun{Dir: t.TempDir(), Mode: modeQuick, Stamp: "stamp"}

	if err := r.openPR(t.Context(), config{pr: true, prClient: fake}, []*outcome{o}); err != nil {
		t.Fatal(err)
	}

	if fake.branch != "refresh/stamp" || fake.pushed != fake.branch {
		t.Errorf("branch %q, pushed %q; want refresh/stamp pushed", fake.branch, fake.pushed)
	}

	wantFiles := []string{
		"internal/harness/reports/refresh-chrome-157-macos-2026-12-25.md",
		"internal/harness/testdata/captures/chrome-157-macos.http1.h1trace.json",
		"internal/harness/testdata/captures/chrome-157-macos.json",
		"profiles/data/chrome-157-macos.json",
		"profiles/profiles.gen.go",
	}
	if !slices.Equal(fake.committed, wantFiles) {
		t.Errorf("committed %v; want only the run's files %v", fake.committed, wantFiles)
	}

	if strings.HasPrefix(fake.pr.Title, "needs a look:") {
		t.Errorf("title %q; want no needs-a-look prefix for a clean run", fake.pr.Title)
	}

	if fake.pr.Base != "main" {
		t.Errorf("base %q; want main", fake.pr.Base)
	}

	for _, want := range []string{
		"157.0.8103.39",
		"installed browser",
		"`page`×3",
		"`hrr` from `chrome-156-macos`",
		"e2e tests passed",
		"realcheck ran",
		"Evidence notes draft",
		"## Needs judgement",
	} {
		if !strings.Contains(fake.pr.Body, want) {
			t.Errorf("PR body lacks %q:\n%s", want, fake.pr.Body)
		}
	}
}

// A failing test still opens a draft, with the needs-a-look title and the
// exact failure in the body.
func TestPRFailingTestsNeedsLook(t *testing.T) {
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
		p: p,
		rep: &report{
			plan:      p,
			installed: true,
			tests: &result{
				err:     errors.New("tests failed"),
				summary: "--- FAIL: TestHTTP3ACKEvery (42.99s)\n",
			},
		},
	}

	fake := &fakePRClient{prURL: "https://github.com/roachadam/mimicry/pull/2"}
	r := &refreshRun{Dir: t.TempDir(), Mode: modeQuick, Stamp: "stamp"}

	if err := r.openPR(t.Context(), config{pr: true, prClient: fake}, []*outcome{o}); err != nil {
		t.Fatal(err)
	}

	if !strings.HasPrefix(fake.pr.Title, "needs a look:") {
		t.Errorf("title %q; want needs a look prefix", fake.pr.Title)
	}

	for _, want := range []string{"e2e tests failed: tests failed", "TestHTTP3ACKEvery", "not obtained"} {
		if !strings.Contains(fake.pr.Body, want) {
			t.Errorf("PR body lacks %q:\n%s", want, fake.pr.Body)
		}
	}
}

// A generator refusal still opens a draft, never commits the refused
// profile, and says what is missing.
func TestPRGeneratorRefusalDoesNotCommitProfile(t *testing.T) {
	p := &plan{
		Target:    "chrome",
		Browser:   "chrome",
		Platform:  platformMacOS,
		Name:      "chrome-157-macos",
		Previous:  "chrome-156-macos",
		Installed: "157.0.8103.39",
	}

	o := &outcome{
		p:   p,
		rep: &report{plan: p},
		errs: []error{
			errors.New("hellogen refused (the sample it names is in staging): no rule for this sample"),
		},
	}

	fake := &fakePRClient{
		prURL: "https://github.com/roachadam/mimicry/pull/3",
		changed: []string{
			"profiles/data/chrome-157-macos.json",
			"README.md",
		},
	}

	r := &refreshRun{Dir: t.TempDir(), Mode: modeQuick, Stamp: "stamp"}

	if err := r.openPR(t.Context(), config{pr: true, prClient: fake}, []*outcome{o}); err != nil {
		t.Fatal(err)
	}

	if len(fake.committed) != 0 {
		t.Errorf("committed %v; a refused profile and unrelated files must not be committed", fake.committed)
	}

	if !strings.HasPrefix(fake.pr.Title, "needs a look:") {
		t.Errorf("title %q; want needs a look prefix", fake.pr.Title)
	}

	for _, want := range []string{"hellogen refused", "Missing:", "was not derived or committed"} {
		if !strings.Contains(fake.pr.Body, want) {
			t.Errorf("PR body lacks %q:\n%s", want, fake.pr.Body)
		}
	}
}

// The gh command always opens a draft and never merges or marks ready.
func TestGHPROpensDraftOnly(t *testing.T) {
	args := ghPRArgs("title", "body.md", "main", "branch")

	if !slices.Contains(args, "--draft") {
		t.Errorf("gh args %v lack --draft", args)
	}

	for _, forbidden := range []string{"--ready", "merge", "ready"} {
		if slices.Contains(args, forbidden) {
			t.Errorf("gh args %v contain %q", args, forbidden)
		}
	}
}

// Preflight refuses a dirty worktree, an outdated one and a failing gh
// auth status, before any capture.
func TestGitHubPRClientPreflight(t *testing.T) {
	for _, tc := range []struct {
		name      string
		status    string
		fetchErr  error
		ancestor  error
		ghErr     error
		want      string
		forbidden string
	}{
		{name: "clean", want: ""},
		{name: "dirty", status: " M README.md\n", want: "not clean", forbidden: "git fetch"},
		{name: "fetch fails", fetchErr: errors.New("offline"), want: "fetching current origin/main"},
		{name: "outdated", ancestor: errors.New("exit status 1"), want: "not based on current origin/main", forbidden: "gh auth"},
		{name: "gh auth fails", ghErr: errors.New("not logged in"), want: "gh auth status failed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := &githubPRClient{}

			var calls []string

			client.runCmd = func(_ context.Context, name string, args ...string) ([]byte, error) {
				calls = append(calls, name+" "+strings.Join(args, " "))

				switch {
				case name == "git" && args[0] == "status":
					return []byte(tc.status), nil
				case name == "git" && args[0] == "fetch":
					return nil, tc.fetchErr
				case name == "git" && args[0] == "merge-base":
					return nil, tc.ancestor
				case name == "gh":
					return nil, tc.ghErr
				}

				return nil, nil
			}

			err := client.Preflight(t.Context())
			if tc.want == "" {
				if err != nil {
					t.Fatalf("Preflight returned %v", err)
				}

				return
			}

			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Preflight returned %v; want %q", err, tc.want)
			}

			if tc.forbidden != "" {
				for _, c := range calls {
					if strings.Contains(c, tc.forbidden) {
						t.Errorf("Preflight ran %q after refusing", c)
					}
				}
			}
		})
	}
}
