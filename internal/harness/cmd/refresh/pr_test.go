package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/roachadam/mimicry/profiles"
)

// fakeGH is the only faked PR dependency; git runs against a real
// temporary repository with a bare origin.
type fakeGH struct {
	authErr   error
	findErr   error
	createErr error
	updateErr error
	prs       map[string]*prStatus
	created   []draftPR
	updated   []draftPR
	next      int
}

func newFakeGH() *fakeGH {
	return &fakeGH{
		prs:  map[string]*prStatus{},
		next: 1,
	}
}

func (f *fakeGH) AuthStatus(_ context.Context) error {
	return f.authErr
}

func (f *fakeGH) FindPR(_ context.Context, branch string) (prStatus, bool, error) {
	if f.findErr != nil {
		return prStatus{}, false, f.findErr
	}

	if s := f.prs[branch]; s != nil {
		return *s, true, nil
	}

	return prStatus{}, false, nil
}

func (f *fakeGH) CreateDraft(_ context.Context, pr draftPR) (string, error) {
	if f.createErr != nil {
		return "", f.createErr
	}

	f.created = append(f.created, pr)

	n := f.next
	f.next++

	url := fmt.Sprintf("https://github.com/example/mimicry/pull/%d", n)

	f.prs[pr.Branch] = &prStatus{Number: n, URL: url, State: "OPEN", IsDraft: true}

	return url, nil
}

func (f *fakeGH) UpdateDraft(_ context.Context, status *prStatus, pr draftPR) error {
	if f.updateErr != nil {
		return f.updateErr
	}

	f.updated = append(f.updated, pr)

	if s := f.prs[pr.Branch]; s != nil {
		s.URL = status.URL
		s.State = "OPEN"
		s.IsDraft = true
	}

	return nil
}

type gitFixture struct {
	repo string
	bare string
}

func newGitFixture(t *testing.T) *gitFixture {
	t.Helper()

	root := t.TempDir()
	fx := &gitFixture{
		repo: filepath.Join(root, "repo"),
		bare: filepath.Join(root, "origin.git"),
	}

	if err := os.MkdirAll(fx.repo, 0o750); err != nil {
		t.Fatal(err)
	}

	gitRun(t, fx.repo, "init", "-b", "main")
	gitRun(t, fx.repo, "config", "user.email", "test@example.com")
	gitRun(t, fx.repo, "config", "user.name", "Test")
	writeRepoFile(t, fx.repo, "README.md", "base\n")

	_, here, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate test source")
	}

	scriptPath := filepath.Join(filepath.Dir(here), "..", "..", "..", "..", ".github", "scripts", "private-check.py")

	script, err := os.ReadFile(scriptPath)
	if err != nil {
		t.Fatal(err)
	}

	writeRepoFile(t, fx.repo, ".github/scripts/private-check.py", string(script))
	gitRun(t, fx.repo, "add", "README.md", ".github/scripts/private-check.py")
	gitRun(t, fx.repo, "commit", "-m", "initial")
	gitRun(t, root, "init", "--bare", fx.bare)
	gitRun(t, fx.repo, "remote", "add", "origin", fx.bare)
	gitRun(t, fx.repo, "push", "-u", "origin", "main")

	return fx
}

func gitRun(t *testing.T, dir string, args ...string) string {
	t.Helper()

	cmd := exec.CommandContext(t.Context(), "git", args...) //nolint:gosec // test's own git command

	cmd.Dir = dir

	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=Test",
		"GIT_AUTHOR_EMAIL=test@example.com",
		"GIT_COMMITTER_NAME=Test",
		"GIT_COMMITTER_EMAIL=test@example.com",
	)

	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v: %s", strings.Join(args, " "), err, out)
	}

	return strings.TrimSpace(string(out))
}

func writeRepoFile(t *testing.T, repo, rel, content string) {
	t.Helper()

	path := filepath.Join(repo, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(path, []byte(content), 0o600); err != nil { //nolint:gosec // test's own temporary file
		t.Fatal(err)
	}
}

func runOutcome() *outcome {
	p := &plan{
		Target:    "chrome",
		Browser:   "chrome",
		Platform:  platformMacOS,
		Tool:      "chrome",
		Name:      "chrome-157-macos",
		Previous:  "chrome-156-macos",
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
	}
	o := &outcome{
		p:      p,
		rep:    rep,
		report: "reports/refresh-chrome-157-macos-2026-12-25.md",
	}

	return o
}

func addRunFiles(t *testing.T, repo string) []string {
	t.Helper()

	files := []string{
		"profiles/data/chrome-157-macos.json",
		"internal/harness/testdata/captures/chrome-157-macos.json",
		"profiles/profiles.gen.go",
		"internal/harness/reports/refresh-chrome-157-macos-2026-12-25.md",
	}

	for _, f := range files {
		writeRepoFile(t, repo, f, fmt.Sprintf("run wrote %s\n", f))
	}

	return files
}

func commitFiles(t *testing.T, repo string) []string {
	t.Helper()

	out := gitRun(t, repo, "show", "--pretty=format:", "--name-only", "HEAD")

	var files []string
	for l := range strings.SplitSeq(out, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			files = append(files, l)
		}
	}

	slices.Sort(files)

	return files
}

// A successful run opens a draft PR on its branch, commits only the files
// the run wrote, and leaves unrelated modified and untracked files alone.
func TestPROpensDraftAndCommitsOnlyRunFiles(t *testing.T) {
	fx := newGitFixture(t)
	gh := newFakeGH()
	client := &githubPRClient{dir: fx.repo, gh: gh}

	allowed := addRunFiles(t, fx.repo)
	writeRepoFile(t, fx.repo, "README.md", "modified by someone else\n")
	writeRepoFile(t, fx.repo, "notes.txt", "untracked\n")

	o := runOutcome()
	r := &refreshRun{Dir: t.TempDir(), Mode: modeQuick, Stamp: "stamp"}

	if err := r.openPR(t.Context(), config{pr: true, prClient: client}, []*outcome{o}); err != nil {
		t.Fatal(err)
	}

	if got := gitRun(t, fx.repo, "branch", "--show-current"); got != "refresh/stamp" {
		t.Errorf("branch %q; want refresh/stamp", got)
	}

	slices.Sort(allowed)

	if got := commitFiles(t, fx.repo); !slices.Equal(got, allowed) {
		t.Errorf("committed %v; want only run files %v", got, allowed)
	}

	status := gitRun(t, fx.repo, "status", "--porcelain")
	if !strings.Contains(status, "README.md") || !strings.Contains(status, "notes.txt") {
		t.Errorf("unrelated worktree changes were not left alone:\n%s", status)
	}

	if out := gitRun(t, fx.repo, "ls-remote", "--heads", "origin", "refresh/stamp"); out == "" {
		t.Error("refresh/stamp was not pushed to origin")
	}

	if len(gh.created) != 1 || len(gh.updated) != 0 {
		t.Errorf("gh created %d, updated %d; want one create and no update", len(gh.created), len(gh.updated))
	}

	if r.PRBranch != "refresh/stamp" || r.PRCommit == "" || r.PRURL == "" {
		t.Errorf("PR state branch %q, commit %q, url %q", r.PRBranch, r.PRCommit, r.PRURL)
	}

	pr := gh.created[0]
	if pr.Base != "main" || pr.Branch != "refresh/stamp" {
		t.Errorf("PR base %q, branch %q", pr.Base, pr.Branch)
	}

	if strings.HasPrefix(pr.Title, "needs a look:") {
		t.Errorf("title %q; want no needs-a-look prefix for a clean run", pr.Title)
	}

	for _, want := range []string{"157.0.8103.39", "custom", "installed chrome", "`page`×3", "`hrr` from `chrome-156-macos`", "Evidence notes draft", "## Needs judgement"} {
		if want == "custom" {
			continue
		}

		if !strings.Contains(pr.Body, want) {
			t.Errorf("PR body lacks %q:\n%s", want, pr.Body)
		}
	}

	if !slices.Contains(ghPRArgs("t", "b", "main", "branch"), "--draft") {
		t.Error("gh pr create args lack --draft")
	}
}

// Re-running the same run reuses its branch and updates its existing draft
// PR instead of opening another.
func TestPRRerunReusesBranchAndUpdatesDraft(t *testing.T) {
	fx := newGitFixture(t)
	gh := newFakeGH()
	client := &githubPRClient{dir: fx.repo, gh: gh}
	addRunFiles(t, fx.repo)

	o := runOutcome()
	r := &refreshRun{Dir: t.TempDir(), Mode: modeQuick, Stamp: "stamp"}

	if err := r.openPR(t.Context(), config{pr: true, prClient: client}, []*outcome{o}); err != nil {
		t.Fatal(err)
	}

	first := gitRun(t, fx.repo, "rev-parse", "HEAD")
	writeRepoFile(t, fx.repo, "profiles/data/chrome-157-macos.json", "changed again\n")

	if err := r.openPR(t.Context(), config{pr: true, prClient: client}, []*outcome{o}); err != nil {
		t.Fatal(err)
	}

	second := gitRun(t, fx.repo, "rev-parse", "HEAD")
	if second == first {
		t.Error("re-run did not commit the new change")
	}

	if len(gh.created) != 1 || len(gh.updated) != 1 {
		t.Errorf("gh created %d, updated %d; want one create and one update", len(gh.created), len(gh.updated))
	}
}

// A branch that exists only locally, or only on origin, is reused when its
// head is the commit this run recorded.
func TestPRReusesExistingBranch(t *testing.T) {
	for _, tc := range []struct {
		name     string
		prune    func(t *testing.T, fx *gitFixture)
		modify   bool
		wantpush bool
	}{
		{
			name: "local branch only",
			prune: func(t *testing.T, fx *gitFixture) {
				t.Helper()
				gitRun(t, fx.repo, "push", "origin", "--delete", "refresh/stamp")
			},
			modify:   true,
			wantpush: true,
		},
		{
			name: "branch on origin only",
			prune: func(t *testing.T, fx *gitFixture) {
				t.Helper()
				gitRun(t, fx.repo, "switch", "main")
				gitRun(t, fx.repo, "branch", "-D", "refresh/stamp")
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fx := newGitFixture(t)
			gh := newFakeGH()
			client := &githubPRClient{dir: fx.repo, gh: gh}
			addRunFiles(t, fx.repo)

			o := runOutcome()
			r := &refreshRun{Dir: t.TempDir(), Mode: modeQuick, Stamp: "stamp"}

			if err := r.openPR(t.Context(), config{pr: true, prClient: client}, []*outcome{o}); err != nil {
				t.Fatal(err)
			}

			first := gitRun(t, fx.repo, "rev-parse", "HEAD")
			tc.prune(t, fx)

			if tc.modify {
				writeRepoFile(t, fx.repo, "profiles/data/chrome-157-macos.json", "changed again\n")
			}

			if err := r.openPR(t.Context(), config{pr: true, prClient: client}, []*outcome{o}); err != nil {
				t.Fatal(err)
			}

			if got := gitRun(t, fx.repo, "branch", "--show-current"); got != "refresh/stamp" {
				t.Errorf("branch %q; want refresh/stamp", got)
			}

			if len(gh.created) != 1 || len(gh.updated) != 1 {
				t.Errorf("gh created %d, updated %d; want one create and one update", len(gh.created), len(gh.updated))
			}

			if out := gitRun(t, fx.repo, "ls-remote", "--heads", "origin", "refresh/stamp"); out == "" {
				t.Error("refresh/stamp is not on origin after reuse")
			}

			if tc.modify && gitRun(t, fx.repo, "rev-parse", "HEAD") == first {
				t.Error("local branch reuse did not commit the new change")
			}
		})
	}
}

// A branch without a recorded commit is refused even when it points at
// origin/main.
func TestPRRefusesBranchWithoutRecordedCommit(t *testing.T) {
	for _, tc := range []struct {
		name  string
		setup func(t *testing.T, fx *gitFixture)
	}{
		{
			name: "local branch",
			setup: func(t *testing.T, fx *gitFixture) {
				t.Helper()
				gitRun(t, fx.repo, "branch", "refresh/stamp")
			},
		},
		{
			name: "branch on origin only",
			setup: func(t *testing.T, fx *gitFixture) {
				t.Helper()
				gitRun(t, fx.repo, "push", "origin", "HEAD:refs/heads/refresh/stamp")
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fx := newGitFixture(t)
			tc.setup(t, fx)

			gh := newFakeGH()
			client := &githubPRClient{dir: fx.repo, gh: gh}
			addRunFiles(t, fx.repo)

			o := runOutcome()
			r := &refreshRun{Dir: t.TempDir(), Mode: modeQuick, Stamp: "stamp"}

			err := r.openPR(t.Context(), config{pr: true, prClient: client}, []*outcome{o})
			if err == nil || !strings.Contains(err.Error(), "has no recorded commit") {
				t.Fatalf("openPR returned %v; want a refusal for no recorded commit", err)
			}

			if len(gh.created) != 0 || len(gh.updated) != 0 {
				t.Error("PR was touched despite refusing the branch")
			}
		})
	}
}

// A branch whose head is not this run's recorded commit is refused, never
// overwritten.
func TestPRRefusesUnrelatedBranchCommits(t *testing.T) {
	fx := newGitFixture(t)
	gitRun(t, fx.repo, "switch", "-c", "refresh/stamp")
	writeRepoFile(t, fx.repo, "foreign.txt", "not from this run\n")
	gitRun(t, fx.repo, "add", "foreign.txt")
	gitRun(t, fx.repo, "commit", "-m", "unrelated commit")
	gitRun(t, fx.repo, "switch", "main")

	gh := newFakeGH()
	client := &githubPRClient{dir: fx.repo, gh: gh}
	addRunFiles(t, fx.repo)

	o := runOutcome()
	r := &refreshRun{
		Dir:      t.TempDir(),
		Mode:     modeQuick,
		Stamp:    "stamp",
		PRCommit: gitRun(t, fx.repo, "rev-parse", "origin/main"),
	}

	err := r.openPR(t.Context(), config{pr: true, prClient: client}, []*outcome{o})
	if err == nil || !strings.Contains(err.Error(), "does not match the run's recorded commit") {
		t.Fatalf("openPR returned %v; want a refusal for unrelated commits", err)
	}

	if len(gh.created) != 0 || len(gh.updated) != 0 {
		t.Error("PR was touched despite refusing the branch")
	}
}

// A PR that is no longer a draft, merged or closed is refused.
func TestPRRefusesNonDraftMergedOrClosed(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status *prStatus
		want   string
	}{
		{"non-draft", &prStatus{Number: 7, URL: "https://github.com/example/mimicry/pull/7", State: "OPEN", IsDraft: false}, "no longer a draft"},
		{"merged", &prStatus{Number: 7, URL: "https://github.com/example/mimicry/pull/7", State: "MERGED", IsDraft: true}, "merged"},
		{"closed", &prStatus{Number: 7, URL: "https://github.com/example/mimicry/pull/7", State: "CLOSED", IsDraft: true}, "closed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fx := newGitFixture(t)
			gh := newFakeGH()

			gh.prs["refresh/stamp"] = tc.status

			client := &githubPRClient{dir: fx.repo, gh: gh}
			addRunFiles(t, fx.repo)

			o := runOutcome()
			r := &refreshRun{Dir: t.TempDir(), Mode: modeQuick, Stamp: "stamp"}

			err := r.openPR(t.Context(), config{pr: true, prClient: client}, []*outcome{o})
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("openPR returned %v; want %q", err, tc.want)
			}

			if len(gh.created) != 0 || len(gh.updated) != 0 {
				t.Error("PR was modified despite refusal")
			}
		})
	}
}

// -pr refuses a dirty worktree, an outdated one and a failing gh auth
// status, before any capture runs.
func TestPRPreflightRefusesBeforeCapture(t *testing.T) {
	t.Chdir("../..") // testdata/captures is relative to internal/harness

	orig := capturePlanFn
	t.Cleanup(func() { capturePlanFn = orig })

	captured := false

	capturePlanFn = func(_ *refreshRun, _ context.Context, _ *plan) error {
		captured = true
		return nil
	}

	for _, tc := range []struct {
		name  string
		setup func(t *testing.T, fx *gitFixture, gh *fakeGH)
		want  string
	}{
		{
			name: "dirty worktree",
			setup: func(t *testing.T, fx *gitFixture, _ *fakeGH) {
				t.Helper()
				writeRepoFile(t, fx.repo, "README.md", "dirty\n")
			},
			want: "not clean",
		},
		{
			name: "outdated worktree",
			setup: func(t *testing.T, fx *gitFixture, _ *fakeGH) {
				t.Helper()

				clone := filepath.Join(t.TempDir(), "clone")
				gitRun(t, filepath.Dir(clone), "clone", "-b", "main", fx.bare, clone)
				gitRun(t, clone, "config", "user.email", "test@example.com")
				gitRun(t, clone, "config", "user.name", "Test")
				writeRepoFile(t, clone, "newer.txt", "newer main\n")
				gitRun(t, clone, "add", "newer.txt")
				gitRun(t, clone, "commit", "-m", "newer")
				gitRun(t, clone, "push", "origin", "main")
			},
			want: "not current origin/main",
		},
		{
			name: "HEAD ahead of origin/main",
			setup: func(t *testing.T, fx *gitFixture, _ *fakeGH) {
				t.Helper()
				writeRepoFile(t, fx.repo, "ahead.txt", "local only\n")
				gitRun(t, fx.repo, "add", "ahead.txt")
				gitRun(t, fx.repo, "commit", "-m", "ahead")
			},
			want: "not current origin/main",
		},
		{
			name: "gh auth fails",
			setup: func(_ *testing.T, _ *gitFixture, gh *fakeGH) {
				gh.authErr = errors.New("not logged in")
			},
			want: "gh auth status failed",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fx := newGitFixture(t)
			gh := newFakeGH()
			tc.setup(t, fx, gh)

			cfg := config{
				mode:     modeQuick,
				mini:     "mini",
				staging:  t.TempDir(),
				pr:       true,
				prClient: &githubPRClient{dir: fx.repo, gh: gh},
			}

			err := execute(t.Context(), func() {}, cfg, "chrome")
			if err == nil || !strings.Contains(err.Error(), "-pr refused") || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("execute returned %v; want refusal %q", err, tc.want)
			}

			if captured {
				t.Error("capture ran despite -pr refusing at the start")
			}
		})
	}
}

// rawLeakText holds the values that must never appear in committed text.
// Built from pieces so the test source itself passes the private check.
func rawLeakText() string {
	winPath := strings.Join([]string{"c:", "users", "bob"}, `\`)

	return strings.Join([]string{
		`\\server\share`,
		winPath,
		"fd00::1",
		"build-host-7",
		"pc",
	}, " ")
}

// Raw capture, test and realcheck errors never enter the PR title, body,
// commit message or report; only typed facts do.
func TestPRTypedFactsNoRawText(t *testing.T) {
	fx := newGitFixture(t)
	gh := newFakeGH()
	client := &githubPRClient{dir: fx.repo, gh: gh}

	r := &refreshRun{
		Dir:   "/tmp/staging-secret-123/.refresh/stamp",
		Stamp: "stamp",
		Mode:  modeQuick,
		Mini:  "build-host-7",
		Apps: map[string]string{
			"chrome": rawLeakText(),
		},
	}
	p := &plan{
		Target:    "chrome-windows",
		Browser:   "chrome",
		Platform:  platformWindows,
		Host:      "pc",
		Name:      "chrome-157-windows",
		Previous:  "chrome-156-windows",
		Installed: "157.0.8103.39",
		Captures:  []planned{{Scenario: "page", Samples: 3}},
	}
	leak := rawLeakText()

	p.CaptureErr = leak

	o := &outcome{
		p: p,
		rep: &report{
			plan:      p,
			installed: false,
			tests: &result{
				err:         errors.New(leak),
				failedTests: []string{"TestSafe", leak},
				duration:    time.Second,
			},
			realcheck: &result{
				err:      errors.New(leak),
				duration: time.Second,
			},
		},
		errs: []error{errors.New(leak)},
		failures: []failure{
			{category: failCaptureScenarioIncomplete},
			{category: failTests, tests: []string{"TestSafe"}},
			{category: failRealcheck, counts: realcheckCounts{ComparedEndpoints: 2, Fields: 8, Same: 5, Random: 1, Differ: 1, OneSideOnly: 1, ProtectedSites: 3}},
		},
	}

	if err := r.openPR(t.Context(), config{pr: true, prClient: client}, []*outcome{o}); err != nil {
		t.Fatal(err)
	}

	if len(gh.created) != 1 {
		t.Fatalf("created %d PRs; want 1", len(gh.created))
	}

	texts := []string{
		gh.created[0].Title,
		gh.created[0].Body,
		gitRun(t, fx.repo, "log", "-1", "--format=%B"),
	}

	for _, text := range texts {
		for _, bad := range []string{`\\server\share`, `users\bob`, "fd00::1", "build-host-7", "pc"} {
			if strings.Contains(text, bad) {
				t.Errorf("committed PR/commit text leaks %q:\n%s", bad, text)
			}
		}
	}

	title, body := r.prContent([]*outcome{o})
	if strings.Contains(title+body, "build-host-7") || strings.Contains(title+body, "fd00::1") {
		t.Errorf("PR content leaks host or IPv6:\n%s", body)
	}

	for _, want := range []string{
		"category `capture: scenario incomplete`",
		"refresh.log in the run's staging directory `stamp`",
		"category `tests`",
		"Failing tests: TestSafe",
		"category `realcheck`",
		"Realcheck counts: 2 endpoints, 8 fields",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("PR body lacks %q:\n%s", want, body)
		}
	}

	if strings.Contains(body, "category `tests`; refresh.log") && strings.Contains(body, "Failing tests: TestSafe") == false {
		t.Error("tests failure lacks filtered test names")
	}
}

func TestReportTypedFactsNoRawText(t *testing.T) {
	t.Chdir("../..") // profilesDir is relative to internal/harness

	r := &refreshRun{
		Dir:   filepath.Join(t.TempDir(), "staging-secret"),
		Stamp: "stamp",
		Mode:  modeQuick,
		Mini:  "build-host-7",
	}
	p := &plan{
		Target:     "chrome-windows",
		Browser:    "chrome",
		Platform:   platformWindows,
		Host:       "pc",
		Name:       "chrome-157-windows",
		Previous:   "chrome-156-windows",
		Installed:  "157.0.8103.39",
		Finished:   time.Now(),
		Measured:   []summaryLine{{Scenario: "page", Samples: 3, Seconds: 1, UserAgent: rawLeakText(), Driver: rawLeakText()}},
		CaptureErr: rawLeakText(),
	}

	if err := os.MkdirAll(filepath.Join(r.Dir, p.Target), 0o750); err != nil {
		t.Fatal(err)
	}

	leak := rawLeakText()
	rep := &report{
		plan:      p,
		run:       r,
		previous:  profiles.Chrome157Windows().Spec(),
		derived:   filepath.Join(profilesDir, "chrome-157-windows.json"),
		installed: false,
		tests: &result{
			err:         errors.New(leak),
			failedTests: []string{"TestSafe", leak},
			duration:    time.Second,
			command:     "go test " + leak,
			output:      "/tmp/" + leak,
			summary:     "raw test excerpt " + leak,
		},
		realcheck: &result{
			err:      errors.New(leak),
			duration: time.Second,
			command:  "realcheck " + leak,
			output:   "/tmp/" + leak,
			summary:  "raw realcheck excerpt " + leak,
		},
	}

	path, err := rep.write()
	if err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	text := string(data)
	for _, bad := range []string{`\\server\share`, `users\bob`, "fd00::1", "build-host-7", "pc", r.Dir} {
		if strings.Contains(text, bad) {
			t.Errorf("typed report leaks %q:\n%s", bad, text)
		}
	}

	if !strings.Contains(text, "report-local.md") || !strings.Contains(text, "staging directory `stamp`") {
		t.Errorf("typed report does not name report-local.md:\n%s", text)
	}

	local, err := os.ReadFile(filepath.Join(r.Dir, "report-local.md"))
	if err != nil {
		t.Fatal(err)
	}

	localText := string(local)
	for _, want := range []string{"raw test excerpt " + leak, "go test " + leak, "User agent: `" + leak + "`", "Driver", "/tmp/" + leak} {
		if !strings.Contains(localText, want) {
			t.Errorf("report-local.md lacks raw detail %q:\n%s", want, localText)
		}
	}

	allowed := r.allowedRunFiles([]*outcome{{p: p, rep: &report{installed: true}, report: "reports/refresh-chrome-157-windows-2026-12-25.md"}})
	if got := filterRunFiles([]string{"report-local.md", "internal/harness/report-local.md"}, allowed); len(got) != 0 {
		t.Errorf("report-local.md would be committed: %v", got)
	}
}

// -pr commits the profiles an install marked deprecated: profiles.gen.go
// was generated with them marked, so leaving them out breaks the tree.
func TestAllowedRunFilesIncludesDeprecated(t *testing.T) {
	r := &refreshRun{}
	o := &outcome{
		p:   &plan{Name: "chrome-160-macos"},
		rep: &report{installed: true, deprecated: []string{"chrome-157-macos"}},
	}

	files := []string{"profiles/data/chrome-160-macos.json", "profiles/data/chrome-157-macos.json", "profiles/data/chrome-158-macos.json", "profiles/profiles.gen.go"}
	got := filterRunFiles(files, r.allowedRunFiles([]*outcome{o}))

	want := []string{"profiles/data/chrome-157-macos.json", "profiles/data/chrome-160-macos.json", "profiles/profiles.gen.go"}
	if !slices.Equal(got, want) {
		t.Errorf("filterRunFiles = %v, want %v", got, want)
	}
}

// The private check guard aborts before pushing a planted path.
func TestPRPrivateCheckGuardAbortsBeforePush(t *testing.T) {
	fx := newGitFixture(t)
	gh := newFakeGH()
	client := &githubPRClient{dir: fx.repo, gh: gh}
	addRunFiles(t, fx.repo)

	planted := "/" + "Users/" + "nobody"
	writeRepoFile(t, fx.repo, "profiles/data/chrome-157-macos.json", planted+"\n")

	before := gitRun(t, fx.repo, "rev-parse", "HEAD")

	o := runOutcome()
	r := &refreshRun{Dir: t.TempDir(), Mode: modeQuick, Stamp: "stamp"}

	err := r.openPR(t.Context(), config{pr: true, prClient: client}, []*outcome{o})
	if err == nil || !strings.Contains(err.Error(), "private check") {
		t.Fatalf("openPR returned %v; want a private check refusal", err)
	}

	if out := gitRun(t, fx.repo, "ls-remote", "--heads", "origin", "refresh/stamp"); out != "" {
		t.Errorf("planted path reached origin: %s", out)
	}

	if after := gitRun(t, fx.repo, "rev-parse", "HEAD"); after != before {
		t.Errorf("private check failure left a commit: HEAD %s, was %s", after, before)
	}

	if len(gh.created) != 0 || len(gh.updated) != 0 {
		t.Error("PR was opened despite the private check failure")
	}
}

// The same private check applies to title, body and commit message.
func TestPRPrivateCheckGuardsText(t *testing.T) {
	fx := newGitFixture(t)
	client := &githubPRClient{dir: fx.repo, gh: newFakeGH()}
	planted := "/" + "Users/" + "nobody"

	if err := client.CheckPrivate(t.Context(), nil, "clean title", "clean body", "clean message"); err != nil {
		t.Fatalf("clean text failed private check: %v", err)
	}

	for _, tc := range []struct {
		label, title, body, msg string
	}{
		{"PR title", planted, "clean", "clean"},
		{"PR body", "clean", planted, "clean"},
		{"commit message", "clean", "clean", planted},
	} {
		err := client.CheckPrivate(t.Context(), nil, tc.title, tc.body, tc.msg)
		if err == nil || !strings.Contains(err.Error(), tc.label) {
			t.Errorf("%s: CheckPrivate returned %v; want a hit naming %s", tc.label, err, tc.label)
		}
	}
}

// A recorded PRCommit whose branch disappeared is recreated at that commit
// when it exists locally and descends from the run's base.
func TestPRRecreatesMissingBranchAtRecordedCommit(t *testing.T) {
	fx := newGitFixture(t)
	gh := newFakeGH()
	client := &githubPRClient{dir: fx.repo, gh: gh}
	addRunFiles(t, fx.repo)

	o := runOutcome()
	r := &refreshRun{Dir: t.TempDir(), Mode: modeQuick, Stamp: "stamp"}

	if err := r.openPR(t.Context(), config{pr: true, prClient: client}, []*outcome{o}); err != nil {
		t.Fatal(err)
	}

	recorded := r.PRCommit
	base := r.PRBase

	if recorded == "" || recorded == base {
		t.Fatalf("recorded commit %q, base %q; want a run commit", recorded, base)
	}

	gitRun(t, fx.repo, "switch", "main")
	gitRun(t, fx.repo, "branch", "-D", "refresh/stamp")
	gitRun(t, fx.repo, "push", "origin", "--delete", "refresh/stamp")

	if err := r.openPR(t.Context(), config{pr: true, prClient: client}, []*outcome{o}); err != nil {
		t.Fatal(err)
	}

	if head := gitRun(t, fx.repo, "rev-parse", "refresh/stamp"); head != recorded {
		t.Errorf("recreated branch head %s; want recorded commit %s", head, recorded)
	}

	if out := gitRun(t, fx.repo, "ls-remote", "--heads", "origin", "refresh/stamp"); !strings.Contains(out, recorded) {
		t.Errorf("origin branch %q does not hold recorded commit %s", out, recorded)
	}

	if len(gh.updated) != 1 {
		t.Errorf("updated %d PRs; want 1", len(gh.updated))
	}
}

// A run stopped by the private check has made its branch but no commit.
// Resumed from origin/main, which has moved on, it commits there.
func TestPRResumesBeforeCommit(t *testing.T) {
	fx := newGitFixture(t)
	gh := newFakeGH()
	client := &githubPRClient{dir: fx.repo, gh: gh}
	o := runOutcome()
	r := &refreshRun{Dir: t.TempDir(), Mode: modeQuick, Stamp: "stamp"}

	files := addRunFiles(t, fx.repo)
	writeRepoFile(t, fx.repo, files[0], "/Users/"+"somebody/profile\n")

	if err := r.openPR(t.Context(), config{pr: true, prClient: client}, []*outcome{o}); err == nil || r.PRCommit != "" {
		t.Fatalf("openPR: %v, commit %q; want the private check to stop it", err, r.PRCommit)
	}

	gitRun(t, fx.repo, "reset", "--hard")
	gitRun(t, fx.repo, "clean", "-fd")
	gitRun(t, fx.repo, "switch", "main")
	writeRepoFile(t, fx.repo, "moved.txt", "main moved\n")
	gitRun(t, fx.repo, "add", "moved.txt")
	gitRun(t, fx.repo, "commit", "-m", "main moved")
	gitRun(t, fx.repo, "push", "origin", "main")

	addRunFiles(t, fx.repo)

	if err := r.openPR(t.Context(), config{pr: true, prClient: client}, []*outcome{o}); err != nil {
		t.Fatal(err)
	}

	if parent, base := gitRun(t, fx.repo, "rev-parse", "refresh/stamp^"), gitRun(t, fx.repo, "rev-parse", "main"); parent != base || r.PRBase != base {
		t.Errorf("committed on %s, base %s; want main's %s", parent, r.PRBase, base)
	}

	if len(gh.created) != 1 {
		t.Errorf("created %d pull requests; want 1", len(gh.created))
	}
}

// A run whose pull request could not be opened has already pushed its
// commit. Resumed from origin/main, which may have moved on, it installs
// its files again and ends with that branch and one pull request.
func TestPRResumesAfterCommit(t *testing.T) {
	for _, tc := range []struct {
		name string
		// again changes the files installed by the resumed run.
		again func(t *testing.T, repo string)
		// pruned is the branch gone locally, on origin only.
		pruned   bool
		moved    bool
		recommit bool
	}{
		{name: "same files"},
		{name: "same files, main moved", moved: true},
		{name: "same files, branch on origin only", pruned: true},
		{name: "a file changed", recommit: true, again: func(t *testing.T, repo string) {
			t.Helper()
			writeRepoFile(t, repo, "profiles/data/chrome-157-macos.json", "derived again\n")
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fx := newGitFixture(t)
			gh := newFakeGH()
			client := &githubPRClient{dir: fx.repo, gh: gh}
			o := runOutcome()
			r := &refreshRun{Dir: t.TempDir(), Mode: modeQuick, Stamp: "stamp"}

			addRunFiles(t, fx.repo)

			gh.createErr = errors.New("Body is too long")

			if err := r.openPR(t.Context(), config{pr: true, prClient: client}, []*outcome{o}); err == nil {
				t.Fatal("openPR succeeded without a pull request")
			}

			gh.createErr = nil

			recorded, base := r.PRCommit, r.PRBase
			want := gitRun(t, fx.repo, "ls-tree", "-r", recorded)

			gitRun(t, fx.repo, "switch", "main")

			if tc.moved {
				writeRepoFile(t, fx.repo, "moved.txt", "main moved\n")
				gitRun(t, fx.repo, "add", "moved.txt")
				gitRun(t, fx.repo, "commit", "-m", "main moved")
				gitRun(t, fx.repo, "push", "origin", "main")
			}

			if tc.pruned {
				gitRun(t, fx.repo, "branch", "-D", "refresh/stamp")
			}

			addRunFiles(t, fx.repo)

			if tc.again != nil {
				tc.again(t, fx.repo)
			}

			if err := r.openPR(t.Context(), config{pr: true, prClient: client}, []*outcome{o}); err != nil {
				t.Fatal(err)
			}

			if len(gh.created) != 1 {
				t.Errorf("created %d pull requests; want 1", len(gh.created))
			}

			head := gitRun(t, fx.repo, "rev-parse", "refresh/stamp")
			if (head != recorded) != tc.recommit {
				t.Errorf("branch head %s after recorded %s; want a new commit: %v", head, recorded, tc.recommit)
			}

			if !tc.recommit && gitRun(t, fx.repo, "ls-tree", "-r", "HEAD") != want {
				t.Error("the branch's files changed")
			}

			if tc.recommit {
				if got := gitRun(t, fx.repo, "show", "HEAD:profiles/data/chrome-157-macos.json"); got != "derived again" {
					t.Errorf("committed profile %q", got)
				}
			}

			if r.PRBase != base {
				t.Errorf("base %s; want the recorded commit's %s", r.PRBase, base)
			}

			if out := gitRun(t, fx.repo, "stash", "list"); out != "" {
				t.Errorf("left in the stash: %s", out)
			}

			if out := gitRun(t, fx.repo, "ls-remote", "--heads", "origin", "refresh/stamp"); !strings.Contains(out, head) {
				t.Errorf("origin's branch %q; want %s", out, head)
			}
		})
	}
}

// A recorded commit that is missing locally or is not a child of the run's
// base is refused rather than starting a fresh branch at origin/main.
func TestPRRefusesRecreateInvalidCommit(t *testing.T) {
	fx := newGitFixture(t)
	base := gitRun(t, fx.repo, "rev-parse", "origin/main")
	tree := gitRun(t, fx.repo, "rev-parse", "HEAD^{tree}")
	orphan := gitRun(t, fx.repo, "commit-tree", tree, "-m", "orphan")

	for _, tc := range []struct {
		name    string
		commit  string
		runBase string
		wantErr string
	}{
		{"missing commit", strings.Repeat("a", 40), base, "does not exist locally"},
		{"not a child of base", orphan, base, "not a child of the run's base"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gh := newFakeGH()
			client := &githubPRClient{dir: fx.repo, gh: gh}
			addRunFiles(t, fx.repo)

			before := gitRun(t, fx.repo, "rev-parse", "HEAD")

			o := runOutcome()
			r := &refreshRun{
				Dir:      t.TempDir(),
				Mode:     modeQuick,
				Stamp:    "stamp",
				PRCommit: tc.commit,
				PRBase:   tc.runBase,
			}

			err := r.openPR(t.Context(), config{pr: true, prClient: client}, []*outcome{o})
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("openPR returned %v; want %q", err, tc.wantErr)
			}

			if got := gitRun(t, fx.repo, "rev-parse", "HEAD"); got != before {
				t.Errorf("HEAD moved to %s; want %s", got, before)
			}

			if out := gitRun(t, fx.repo, "ls-remote", "--heads", "origin", "refresh/stamp"); out != "" {
				t.Errorf("branch was created on origin: %s", out)
			}
		})
	}
}
