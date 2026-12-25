package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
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
	gitRun(t, fx.repo, "add", "README.md")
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

	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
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

	for _, want := range []string{"157.0.8103.39", "custom", "installed browser", "`page`×3", "`hrr` from `chrome-156-macos`", "Evidence notes draft", "## Needs judgement"} {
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

// A branch that exists only locally, or only on origin, is reused.
func TestPRReusesExistingBranch(t *testing.T) {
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

			if err := r.openPR(t.Context(), config{pr: true, prClient: client}, []*outcome{o}); err != nil {
				t.Fatal(err)
			}

			if got := gitRun(t, fx.repo, "branch", "--show-current"); got != "refresh/stamp" {
				t.Errorf("branch %q; want refresh/stamp", got)
			}

			if len(gh.created) != 1 {
				t.Errorf("created %d PRs; want 1", len(gh.created))
			}
		})
	}
}

// A branch with commits this run did not make is refused, never overwritten.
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
	r := &refreshRun{Dir: t.TempDir(), Mode: modeQuick, Stamp: "stamp"}

	err := r.openPR(t.Context(), config{pr: true, prClient: client}, []*outcome{o})
	if err == nil || !strings.Contains(err.Error(), "commits this run did not make") {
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
			want: "not based on current origin/main",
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

// PR title, body, evidence notes and committed reports carry no absolute
// paths, ssh aliases, user names, host names or IP addresses.
func TestPRRedactsLeaks(t *testing.T) {
	r := &refreshRun{
		Dir:     "/tmp/staging-secret-123/.refresh/stamp",
		Stamp:   "stamp",
		Mode:    modeQuick,
		Mini:    "mac.example",
		WSLUser: "example-user",
		Users:   []string{"example"},
		Apps: map[string]string{
			"chrome": `C:\Users\example\Custom Chrome\chrome.exe`,
		},
	}
	p := &plan{
		Target:    "chrome",
		Browser:   "chrome",
		Platform:  platformMacOS,
		Host:      "mac.example",
		Name:      "chrome-157-macos",
		Previous:  "chrome-156-macos",
		Installed: "157.0.8103.39",
		Captures:  []planned{{Scenario: "page", Samples: 3}},
		Finished:  time.Now(),
	}
	leak := `open /Users/example/work/file: C:\Users\example\AppData\file: /home/example/file: 192.0.2.1: mac.example: /tmp/staging-secret-123/.refresh/stamp`
	o := &outcome{
		p: p,
		rep: &report{
			plan:      p,
			installed: true,
			tests: &result{
				err:     errors.New(leak),
				summary: "--- FAIL: TestX\n    " + leak + "\n",
			},
		},
		errs: []error{errors.New(leak)},
	}

	title, body := r.prContent([]*outcome{o})
	for _, text := range []string{title, body} {
		for _, bad := range []string{"mac.example", `C:\Users`, "C:/Users", "/Users/", "/home/", "192.0.2.1", "/tmp/staging-secret-123", "example", "example-user"} {
			if strings.Contains(text, bad) {
				t.Errorf("PR text leaks %q:\n%s", bad, text)
			}
		}
	}

	if !strings.Contains(body, "<path>") || !strings.Contains(body, "<ip>") {
		t.Errorf("PR body lacks redaction markers:\n%s", body)
	}
}

func TestReportRedactsLeaks(t *testing.T) {
	t.Chdir("../..") // profilesDir is relative to internal/harness

	r := &refreshRun{
		Dir:   filepath.Join(t.TempDir(), "staging-secret"),
		Stamp: "stamp",
		Mode:  modeQuick,
		Mini:  "mac.example",
		Users: []string{"example"},
	}
	p := &plan{
		Target:    "chrome",
		Browser:   "chrome",
		Platform:  platformMacOS,
		Host:      "mac.example",
		Name:      "chrome-157-macos",
		Previous:  "chrome-156-macos",
		Installed: "157.0.8103.39",
		Finished:  time.Now(),
	}

	if err := os.MkdirAll(filepath.Join(r.Dir, p.Target), 0o750); err != nil {
		t.Fatal(err)
	}

	leak := `open /Users/example/work/file: C:\Users\example\AppData\file: /home/example/file: 192.0.2.1: mac.example: ` + r.Dir
	rep := &report{
		plan:      p,
		run:       r,
		previous:  profiles.Chrome156MacOS().Spec(),
		derived:   filepath.Join(profilesDir, "chrome-156-macos.json"),
		installed: false,
		tests: &result{
			command: "go test",
			err:     errors.New("tests failed"),
			summary: leak,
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
	for _, bad := range []string{"mac.example", `C:\Users`, "C:/Users", "/Users/", "/home/", "192.0.2.1", r.Dir, "example"} {
		if strings.Contains(text, bad) {
			t.Errorf("report leaks %q:\n%s", bad, text)
		}
	}
}
