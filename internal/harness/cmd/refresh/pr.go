package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/roachadam/mimicry/profile"
)

// draftPR is the pull request -pr opens.
type draftPR struct {
	Branch string
	Base   string
	Title  string
	Body   string
}

// prClient is the small git and gh surface -pr needs; tests use a fake.
type prClient interface {
	Preflight(ctx context.Context) error
	CreateBranch(ctx context.Context, name string) error
	ChangedFiles(ctx context.Context) ([]string, error)
	Commit(ctx context.Context, files []string, message string) error
	Push(ctx context.Context, branch string) error
	CreateDraftPR(ctx context.Context, pr draftPR) (string, error)
}

// githubPRClient runs git and gh through the network and the repository.
type githubPRClient struct {
	dir    string
	runCmd func(ctx context.Context, name string, args ...string) ([]byte, error)
}

func newGitHubPRClient(ctx context.Context) (prClient, error) {
	out, err := exec.CommandContext(ctx, "git", "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return nil, fmt.Errorf("finding the repository root: %w", err)
	}

	dir := strings.TrimSpace(string(out))

	return &githubPRClient{
		dir: dir,
		runCmd: func(ctx context.Context, name string, args ...string) ([]byte, error) {
			cmd := exec.CommandContext(ctx, name, args...) //nolint:gosec // the tool's own commands

			cmd.Dir = dir

			out, err := cmd.CombinedOutput()
			if err != nil {
				return out, fmt.Errorf("%s %s: %w: %s", name, strings.Join(args, " "), err, strings.TrimSpace(string(out)))
			}

			return out, nil
		},
	}, nil
}

func (c *githubPRClient) run(ctx context.Context, name string, args ...string) ([]byte, error) {
	if c.runCmd != nil {
		return c.runCmd(ctx, name, args...)
	}

	cmd := exec.CommandContext(ctx, name, args...) //nolint:gosec // the tool's own commands

	cmd.Dir = c.dir

	out, err := cmd.CombinedOutput()
	if err != nil {
		return out, fmt.Errorf("%s %s: %w: %s", name, strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}

	return out, nil
}

// Preflight refuses -pr unless the worktree is clean, based on the current
// origin/main, and gh authentication works.
func (c *githubPRClient) Preflight(ctx context.Context) error {
	status, err := c.run(ctx, "git", "status", "--porcelain")
	if err != nil {
		return err
	}

	if strings.TrimSpace(string(status)) != "" {
		return fmt.Errorf("worktree is not clean; commit or stash your changes first")
	}

	if _, err := c.run(ctx, "git", "fetch", "origin", "main"); err != nil {
		return fmt.Errorf("fetching current origin/main: %w", err)
	}

	if _, err := c.run(ctx, "git", "merge-base", "--is-ancestor", "FETCH_HEAD", "HEAD"); err != nil {
		return fmt.Errorf("worktree is not based on current origin/main; fetch and rebase or merge origin/main first")
	}

	if _, err := c.run(ctx, "gh", "auth", "status"); err != nil {
		return fmt.Errorf("gh auth status failed: %w", err)
	}

	return nil
}

func (c *githubPRClient) CreateBranch(ctx context.Context, name string) error {
	_, err := c.run(ctx, "git", "switch", "-c", name)
	return err
}

func (c *githubPRClient) ChangedFiles(ctx context.Context) ([]string, error) {
	out, err := c.run(ctx, "git", "status", "--porcelain", "-z")
	if err != nil {
		return nil, err
	}

	return parsePorcelainZ(out), nil
}

// parsePorcelainZ reads git status --porcelain -z paths.
func parsePorcelainZ(data []byte) []string {
	var out []string

	tokens := bytes.Split(data, []byte{0})

	for i := 0; i < len(tokens); i++ {
		t := tokens[i]
		if len(t) < 4 {
			continue
		}

		out = append(out, string(t[3:]))

		if t[0] == 'R' || t[0] == 'C' || t[1] == 'R' || t[1] == 'C' {
			if i+1 < len(tokens) {
				i++

				out = append(out, string(tokens[i]))
			}
		}
	}

	return out
}

// Commit stages only files, by path, and commits them; with no files it
// creates an empty commit so a draft can still be opened for a refusal.
func (c *githubPRClient) Commit(ctx context.Context, files []string, message string) error {
	if len(files) > 0 {
		args := append([]string{"add", "-A", "--"}, files...)
		if _, err := c.run(ctx, "git", args...); err != nil {
			return err
		}
	}

	args := []string{"commit", "-m", message}
	if len(files) == 0 {
		args = append(args, "--allow-empty")
	}

	_, err := c.run(ctx, "git", args...)

	return err
}

func (c *githubPRClient) Push(ctx context.Context, branch string) error {
	_, err := c.run(ctx, "git", "push", "-u", "origin", branch)

	return err
}

// ghPRArgs is the gh command that opens the draft pull request; it is
// always --draft and never merges or marks it ready.
func ghPRArgs(title, bodyFile, base, branch string) []string {
	return []string{
		"pr", "create",
		"--draft",
		"--base", base,
		"--head", branch,
		"--title", title,
		"--body-file", bodyFile,
	}
}

func (c *githubPRClient) CreateDraftPR(ctx context.Context, pr draftPR) (string, error) {
	f, err := os.CreateTemp("", "refresh-pr-*.md")
	if err != nil {
		return "", err
	}

	name := f.Name()

	defer func() {
		_ = os.Remove(name)
	}()

	if _, err := f.WriteString(pr.Body); err != nil {
		_ = f.Close()
		return "", err
	}

	if err := f.Close(); err != nil {
		return "", err
	}

	out, err := c.run(ctx, "gh", ghPRArgs(pr.Title, name, pr.Base, pr.Branch)...)
	if err != nil {
		return "", err
	}

	lines := strings.Split(strings.TrimSpace(string(out)), "\n")

	return lines[len(lines)-1], nil
}

// openPR creates a branch, commits only the files the run wrote, pushes,
// and opens a draft pull request. It never merges or marks it ready.
func (r *refreshRun) openPR(ctx context.Context, cfg config, outcomes []*outcome) error {
	if !cfg.pr {
		return nil
	}

	if cfg.prClient == nil {
		return errors.New("-pr: no git/gh client")
	}

	title, body, _ := r.prContent(outcomes)

	branch := "refresh/" + r.Stamp
	if r.Stamp == "" {
		branch = "refresh/" + time.Now().Format("20060102-150405")
	}

	if err := cfg.prClient.CreateBranch(ctx, branch); err != nil {
		return fmt.Errorf("creating branch %s: %w", branch, err)
	}

	changed, err := cfg.prClient.ChangedFiles(ctx)
	if err != nil {
		return fmt.Errorf("listing changed files: %w", err)
	}

	files := filterRunFiles(changed, r.allowedRunFiles(outcomes))

	if err := cfg.prClient.Commit(ctx, files, title); err != nil {
		return fmt.Errorf("committing run files: %w", err)
	}

	if err := cfg.prClient.Push(ctx, branch); err != nil {
		return fmt.Errorf("pushing %s: %w", branch, err)
	}

	url, err := cfg.prClient.CreateDraftPR(ctx, draftPR{
		Branch: branch,
		Base:   "main",
		Title:  title,
		Body:   body,
	})
	if err != nil {
		return fmt.Errorf("opening draft pull request: %w", err)
	}

	log.Printf("draft pull request: %s", url)

	return nil
}

// allowedFiles is the set of repository paths the run may have written.
type allowedFiles struct {
	exact    map[string]bool
	prefixes []string
}

func (a allowedFiles) allow(path string) bool {
	path = strings.TrimPrefix(filepath.ToSlash(filepath.Clean(path)), "./")

	if a.exact[path] {
		return true
	}

	for _, p := range a.prefixes {
		if strings.HasPrefix(path, p) {
			return true
		}
	}

	return false
}

func (r *refreshRun) allowedRunFiles(outcomes []*outcome) allowedFiles {
	a := allowedFiles{
		exact: map[string]bool{},
	}

	for _, o := range outcomes {
		if !o.rep.installed {
			continue
		}

		if o.p.Name != "" {
			a.exact["profiles/data/"+o.p.Name+".json"] = true
			a.prefixes = append(a.prefixes, "internal/harness/testdata/captures/"+o.p.Name+".")
		}

		a.exact["profiles/profiles.gen.go"] = true

		if o.report != "" {
			a.exact[repoPath(o.report)] = true
		}
	}

	return a
}

// repoPath is path from refresh's working directory (internal/harness) as
// a repository-relative path.
func repoPath(path string) string {
	if filepath.IsAbs(path) {
		if wd, err := os.Getwd(); err == nil {
			if rel, err := filepath.Rel(wd, path); err == nil && !strings.HasPrefix(rel, "..") {
				path = rel
			}
		}
	}

	path = filepath.ToSlash(filepath.Clean(path))

	switch {
	case strings.HasPrefix(path, "reports/"), strings.HasPrefix(path, "testdata/"):
		return "internal/harness/" + path
	case strings.HasPrefix(path, "../../"):
		return strings.TrimPrefix(path, "../../")
	}

	return path
}

// filterRunFiles keeps only paths the run wrote, dropping unrelated files.
func filterRunFiles(changed []string, allowed allowedFiles) []string {
	var out []string

	seen := map[string]bool{}

	for _, p := range changed {
		clean := strings.TrimPrefix(filepath.ToSlash(filepath.Clean(p)), "./")
		if seen[clean] || !allowed.allow(clean) {
			continue
		}

		seen[clean] = true
		out = append(out, clean)
	}

	slices.Sort(out)

	return out
}

// prContent is the draft's title and body from the run's own data, and
// whether anything needs a look first.
func (r *refreshRun) prContent(outcomes []*outcome) (string, string, bool) {
	needsLook := false

	var names []string

	for _, o := range outcomes {
		if len(o.errs) > 0 || o.capture || o.rep.tests != nil && o.rep.tests.err != nil || o.rep.realcheck != nil && o.rep.realcheck.err != nil {
			needsLook = true
		}

		name := o.p.Name
		if name == "" {
			name = o.p.Target
		}

		if !slices.Contains(names, name) {
			names = append(names, name)
		}
	}

	title := "Refresh profiles"
	if len(names) > 0 {
		title = "Refresh " + strings.Join(names, ", ")
	}

	if needsLook {
		title = "needs a look: " + title
	}

	return title, r.prBody(outcomes, needsLook), needsLook
}

func (r *refreshRun) prBody(outcomes []*outcome, needsLook bool) string {
	var b strings.Builder

	fmt.Fprintf(&b, "Draft refresh generated by `go run ./cmd/refresh` (staging `%s`, %s mode).\n\n", harnessPath(r.Dir), r.Mode)

	if needsLook {
		b.WriteString("> **needs a look:** at least one target failed, a generator refused a sample, or a test failed. Review the errors and exact differences below before merging.\n\n")
	}

	b.WriteString("## Builds and versions\n\n")

	for _, o := range outcomes {
		p := o.p
		fmt.Fprintf(&b, "- **%s** (`%s`): %s %s on %s; build: %s.\n", p.Target, p.Name, p.Browser, p.Installed, r.machine(p).role(), r.buildSource(p))
	}

	b.WriteString("\n## Captured and inherited scenarios\n\n")

	for _, o := range outcomes {
		b.WriteString(r.scenarioSummary(o))
	}

	b.WriteString("\n## Profile changes from previous version\n\n")

	for _, o := range outcomes {
		name := o.p.Name
		if name == "" {
			name = o.p.Target
		}

		fmt.Fprintf(&b, "**%s** (from `%s`):\n\n", name, o.p.Previous)

		if text, ok := o.profileDiff(); ok {
			b.WriteString(text)
			b.WriteString("\n")
		} else {
			b.WriteString("Not obtained: the profile was not derived, so there is no exact profile difference.\n\n")
		}
	}

	b.WriteString("## Verification\n\n")

	for _, o := range outcomes {
		name := o.p.Name
		if name == "" {
			name = o.p.Target
		}

		fmt.Fprintf(&b, "- **%s**: %s; %s.\n", name, resultText("e2e tests", o.rep.tests, o.rep.installed), resultText("realcheck", o.rep.realcheck, o.rep.installed))
	}

	b.WriteString("\n## Failed targets\n\n")

	failures := 0

	for _, o := range outcomes {
		if len(o.errs) == 0 && !o.capture && o.p.CaptureErr == "" {
			continue
		}

		failures++

		name := o.p.Name
		if name == "" {
			name = o.p.Target
		}

		errText := errors.Join(o.errs...)
		if errText == nil {
			errText = errors.New(o.p.CaptureErr)
		}

		fmt.Fprintf(&b, "- **%s** (`%s`): %s\n", o.p.Target, name, strings.ReplaceAll(errText.Error(), "\n", "\n  "))

		if o.derived == "" && !o.capture {
			b.WriteString("  - Missing: the profile was not derived or committed; the generator refusal above names what is missing.\n")
		}
	}

	if failures == 0 {
		b.WriteString("None.\n")
	}

	b.WriteString("\n## Evidence notes draft (for `profiles/evidence/profiles.md`)\n\n")

	for _, o := range outcomes {
		b.WriteString(r.evidenceNotes(o))
		b.WriteString("\n")
	}

	b.WriteString("## Needs judgement\n\n")
	b.WriteString("- [needs judgement] Review the profile changes above: decide whether each change is a browser behaviour to model or a gap to record in `profiles/evidence/gaps.md`.\n")
	b.WriteString("- [needs judgement] Review the evidence notes draft: the capture class (W/I/C), inherited rows and wording are for the maintainer to confirm.\n")
	b.WriteString("- [needs judgement] Check whether any pinned gap changed or was closed.\n")

	return b.String()
}

// buildSource says where p's captured build came from.
func (r *refreshRun) buildSource(p *plan) string {
	m := r.machine(p)

	switch {
	case r.Apps[p.Browser] != "":
		return fmt.Sprintf("`-app %s=%s` on %s", p.Browser, r.Apps[p.Browser], m.role())
	case p.App != "":
		if p.Want != "" {
			return fmt.Sprintf("fetched %s %s from its vendor to `%s` on %s", p.Browser, p.Installed, p.App, m.role())
		}

		return fmt.Sprintf("fetched the newest stable %s from its vendor to `%s` on %s", p.Browser, p.App, m.role())

	case p.RequiredVersion != "":
		return fmt.Sprintf("installed Edge %s on %s (Windows captures the installed Edge)", p.Installed, m.role())
	case r.UseInstalled:
		return fmt.Sprintf("installed browser on %s (`-installed`)", m.role())
	default:
		return fmt.Sprintf("installed browser on %s", m.role())
	}
}

// scenarioSummary lists p's planned captures and inherited scenarios.
func (r *refreshRun) scenarioSummary(o *outcome) string {
	p := o.p

	var b strings.Builder

	name := p.Name
	if name == "" {
		name = p.Target
	}

	fmt.Fprintf(&b, "- **%s** (`%s`): ", p.Target, name)

	switch {
	case o.capture || p.CaptureErr != "":
		fmt.Fprintf(&b, "captures not obtained (%s).", cmpOr(p.CaptureErr, "capture failed"))
	case len(p.Captures) == 0:
		b.WriteString("no captures planned.")
	default:
		labels := make([]string, 0, len(p.Captures))
		for _, c := range p.Captures {
			labels = append(labels, fmt.Sprintf("`%s`×%d", c.label(), c.Samples))
		}

		fmt.Fprintf(&b, "captured %s.", strings.Join(labels, ", "))
	}

	b.WriteString(" Inherited: ")

	if len(p.CapturesFrom) == 0 {
		b.WriteString("none.\n")
	} else {
		keys := make([]string, 0, len(p.CapturesFrom))
		for k := range p.CapturesFrom {
			keys = append(keys, k)
		}

		slices.Sort(keys)

		parts := make([]string, 0, len(keys))
		for _, k := range keys {
			parts = append(parts, fmt.Sprintf("`%s` from `%s`", k, p.CapturesFrom[k]))
		}

		fmt.Fprintf(&b, "%s.\n", strings.Join(parts, ", "))
	}

	return b.String()
}

func cmpOr(s, fallback string) string {
	if s != "" {
		return s
	}

	return fallback
}

// profileDiff is the exact profile difference from the previous version,
// or false when no profile was derived.
func (o *outcome) profileDiff() (string, bool) {
	if o.derived == "" {
		return "", false
	}

	data, err := os.ReadFile(o.derived)
	if err != nil {
		return "Not obtained: " + err.Error(), true
	}

	cur, err := profile.Decode(data)
	if err != nil {
		return "Not obtained: " + err.Error(), true
	}

	prev := o.rep.previous
	if prev == nil {
		builtins, err := loadProfiles(profilesDir)
		if err != nil {
			return "Not obtained: " + err.Error(), true
		}

		prev = builtins[o.p.Previous]
	}

	if prev == nil {
		return fmt.Sprintf("Not obtained: previous profile `%s` not found", o.p.Previous), true
	}

	var b strings.Builder
	if err := writeProfileDiff(&b, prev, cur, data); err != nil {
		return "Not obtained: " + err.Error(), true
	}

	return b.String(), true
}

// resultText is one verification result for the PR body, saying when it
// was not obtained.
func resultText(title string, res *result, installed bool) string {
	if res == nil {
		if !installed {
			return title + " not obtained (profile not installed)"
		}

		return title + " not obtained (not run)"
	}

	if res.err != nil {
		text := fmt.Sprintf("%s failed: %s", title, res.err)
		if s := strings.TrimSpace(res.summary); s != "" {
			text += "\n```\n" + s + "\n```"
		}

		return text
	}

	if title == "realcheck" {
		return fmt.Sprintf("realcheck ran (%s)", res.duration.Round(time.Second))
	}

	return fmt.Sprintf("e2e tests passed (%s)", res.duration.Round(time.Second))
}

// evidenceNotes drafts the profiles.md notes from the run's facts only.
func (r *refreshRun) evidenceNotes(o *outcome) string {
	p := o.p

	var b strings.Builder

	name := p.Name
	if name == "" {
		name = p.Target
	}

	fmt.Fprintf(&b, "### %s\n\n", name)

	date := time.Now().Format("2006-01-02")
	if !p.Finished.IsZero() {
		date = p.Finished.Format("2006-01-02")
	}

	fmt.Fprintf(&b, "- **Captured:** %s refresh, %s, %s %s on %s; build: %s.\n", r.Mode, date, p.Browser, p.Installed, r.machine(p).role(), r.buildSource(p))

	switch {
	case o.capture || p.CaptureErr != "":
		fmt.Fprintf(&b, "- **Own captures:** not obtained: capture failed (%s).\n", cmpOr(p.CaptureErr, "failure"))
	case len(p.Captures) == 0:
		b.WriteString("- **Own captures:** none planned.\n")
	default:
		parts := make([]string, 0, len(p.Captures))
		for _, c := range p.Captures {
			parts = append(parts, fmt.Sprintf("`%s` (%d samples)", c.label(), c.Samples))
		}

		fmt.Fprintf(&b, "- **Own captures:** %s.\n", strings.Join(parts, ", "))
	}

	if len(p.CapturesFrom) == 0 {
		b.WriteString("- **Inherited / copied:** nothing.\n")
	} else {
		keys := make([]string, 0, len(p.CapturesFrom))
		for k := range p.CapturesFrom {
			keys = append(keys, k)
		}

		slices.Sort(keys)

		parts := make([]string, 0, len(keys))
		for _, k := range keys {
			parts = append(parts, fmt.Sprintf("`%s` from `%s`", k, p.CapturesFrom[k]))
		}

		fmt.Fprintf(&b, "- **Inherited / copied:** %s.\n", strings.Join(parts, ", "))
	}

	if o.derived != "" {
		fmt.Fprintf(&b, "- **Differs from %s:** see the exact field changes under \"Profile changes from previous version\" above.\n", p.Previous)
	} else {
		fmt.Fprintf(&b, "- **Differs from %s:** not obtained: the profile was not derived.\n", p.Previous)
	}

	fmt.Fprintf(&b, "- **Checks:** %s; %s.\n", resultText("e2e tests", o.rep.tests, o.rep.installed), resultText("realcheck", o.rep.realcheck, o.rep.installed))

	return b.String()
}
