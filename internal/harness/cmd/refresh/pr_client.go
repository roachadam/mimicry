package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"strings"
	"time"
)

// draftPR is the pull request -pr opens or updates.
type draftPR struct {
	Branch string
	Base   string
	Title  string
	Body   string
}

// prStatus is an existing pull request for the run's branch.
type prStatus struct {
	Number  int
	URL     string
	State   string
	IsDraft bool
}

// prClient is git and gh for -pr; tests use the real git client with a
// fake gh and a temporary repository.
type prClient interface {
	Preflight(ctx context.Context) error
	BaseCommit(ctx context.Context) (string, error)
	PrepareBranch(ctx context.Context, branch string, allowed []string, marker string) error
	ChangedFiles(ctx context.Context) ([]string, error)
	Commit(ctx context.Context, files []string, message string) (string, error)
	Push(ctx context.Context, branch string) error
	FindPR(ctx context.Context, branch string) (prStatus, bool, error)
	CreateDraftPR(ctx context.Context, pr draftPR) (string, error)
	UpdateDraftPR(ctx context.Context, status *prStatus, pr draftPR) error
}

// ghClient is the gh surface; tests fake it.
type ghClient interface {
	AuthStatus(ctx context.Context) error
	FindPR(ctx context.Context, branch string) (prStatus, bool, error)
	CreateDraft(ctx context.Context, pr draftPR) (string, error)
	UpdateDraft(ctx context.Context, status *prStatus, pr draftPR) error
}

// githubPRClient runs real git in a repository and gh through ghClient.
type githubPRClient struct {
	dir string
	gh  ghClient
}

func newGitHubPRClient(ctx context.Context) (prClient, error) {
	out, err := exec.CommandContext(ctx, "git", "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return nil, fmt.Errorf("finding the repository root: %w", err)
	}

	dir := strings.TrimSpace(string(out))

	return &githubPRClient{
		dir: dir,
		gh:  &ghCLI{dir: dir},
	}, nil
}

func (c *githubPRClient) runIn(ctx context.Context, name string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, name, args...) //nolint:gosec // the tool's own commands

	cmd.Dir = c.dir

	return cmd.CombinedOutput()
}

func (c *githubPRClient) git(ctx context.Context, args ...string) (string, error) {
	out, err := c.runIn(ctx, "git", args...)
	if err != nil {
		return "", fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}

	return strings.TrimSpace(string(out)), nil
}

// headOf returns ref's commit, false if it does not exist.
func (c *githubPRClient) headOf(ctx context.Context, ref string) (string, bool, error) {
	out, err := c.runIn(ctx, "git", "rev-parse", "--verify", "--quiet", ref)
	if err != nil {
		var exit *exec.ExitError

		if errors.As(err, &exit) && exit.ExitCode() == 1 {
			return "", false, nil
		}

		return "", false, fmt.Errorf("git rev-parse %s: %w: %s", ref, err, strings.TrimSpace(string(out)))
	}

	return strings.TrimSpace(string(out)), true, nil
}

// Preflight refuses -pr unless the worktree is clean, based on the current
// origin/main, and gh authentication works.
func (c *githubPRClient) Preflight(ctx context.Context) error {
	status, err := c.git(ctx, "status", "--porcelain")
	if err != nil {
		return err
	}

	if status != "" {
		return fmt.Errorf("worktree is not clean; commit or stash your changes first")
	}

	if _, err := c.git(ctx, "fetch", "origin", "refs/heads/main:refs/remotes/origin/main"); err != nil {
		return fmt.Errorf("fetching current origin/main: %w", err)
	}

	if _, err := c.git(ctx, "merge-base", "--is-ancestor", "origin/main", "HEAD"); err != nil {
		return fmt.Errorf("worktree is not based on current origin/main; fetch and rebase or merge origin/main first")
	}

	if err := c.gh.AuthStatus(ctx); err != nil {
		return fmt.Errorf("gh auth status failed: %w", err)
	}

	return nil
}

func (c *githubPRClient) BaseCommit(ctx context.Context) (string, error) {
	return c.git(ctx, "rev-parse", "origin/main")
}

func (c *githubPRClient) currentBranch(ctx context.Context) string {
	out, err := c.git(ctx, "symbolic-ref", "--quiet", "--short", "HEAD")
	if err != nil {
		return ""
	}

	return out
}

// PrepareBranch creates or reuses branch without force-pushing over commits
// this run did not make. A branch head is accepted only when it is one of
// allowed, or carries marker.
func (c *githubPRClient) PrepareBranch(ctx context.Context, branch string, allowed []string, marker string) error {
	allowedSet := map[string]bool{}

	for _, sha := range allowed {
		if sha != "" {
			allowedSet[sha] = true
		}
	}

	isAllowed := func(sha string) bool {
		if allowedSet[sha] {
			return true
		}

		if marker == "" {
			return false
		}

		msg, err := c.git(ctx, "show", "-s", "--format=%B", sha)

		return err == nil && strings.Contains(msg, marker)
	}

	localHead, localExists, err := c.headOf(ctx, "refs/heads/"+branch)
	if err != nil {
		return err
	}

	remoteHead := ""

	if out, err := c.git(ctx, "ls-remote", "--heads", "origin", "refs/heads/"+branch); err != nil {
		return err
	} else if out != "" {
		remoteHead = strings.Fields(out)[0]

		if _, err := c.git(ctx, "fetch", "origin", "refs/heads/"+branch+":refs/remotes/origin/"+branch); err != nil {
			return fmt.Errorf("fetching origin/%s: %w", branch, err)
		}
	}

	if localExists && !isAllowed(localHead) {
		return fmt.Errorf("branch %s has commits this run did not make (head %s); refusing to reuse it", branch, localHead)
	}

	if remoteHead != "" && !isAllowed(remoteHead) {
		return fmt.Errorf("origin/%s has commits this run did not make (head %s); refusing to reuse it", branch, remoteHead)
	}

	switch {
	case localExists:
		if remoteHead != "" && localHead != remoteHead {
			if c.isAncestor(ctx, localHead, remoteHead) {
				if err := c.switchTo(ctx, branch); err != nil {
					return err
				}

				if _, err := c.git(ctx, "merge", "--ff-only", remoteHead); err != nil {
					return fmt.Errorf("updating local %s to origin/%s: %w", branch, branch, err)
				}
			} else if !c.isAncestor(ctx, remoteHead, localHead) {
				return fmt.Errorf("branch %s and origin/%s diverged; refusing to overwrite commits", branch, branch)
			} else if err := c.switchTo(ctx, branch); err != nil {
				return err
			}
		} else if err := c.switchTo(ctx, branch); err != nil {
			return err
		}

	case remoteHead != "":
		if _, err := c.git(ctx, "switch", "-c", branch, "--track", "origin/"+branch); err != nil {
			return fmt.Errorf("checking out origin/%s: %w", branch, err)
		}

	default:
		if _, err := c.git(ctx, "switch", "-c", branch); err != nil {
			return fmt.Errorf("creating branch %s: %w", branch, err)
		}
	}

	return nil
}

func (c *githubPRClient) isAncestor(ctx context.Context, ancestor, descendant string) bool {
	_, err := c.git(ctx, "merge-base", "--is-ancestor", ancestor, descendant)

	return err == nil
}

func (c *githubPRClient) switchTo(ctx context.Context, branch string) error {
	if c.currentBranch(ctx) == branch {
		return nil
	}

	if _, err := c.git(ctx, "switch", branch); err != nil {
		return fmt.Errorf("switching to %s: %w", branch, err)
	}

	return nil
}

func (c *githubPRClient) ChangedFiles(ctx context.Context) ([]string, error) {
	out, err := c.runIn(ctx, "git", "status", "--porcelain", "-z", "-uall")
	if err != nil {
		return nil, fmt.Errorf("git status: %w: %s", err, strings.TrimSpace(string(out)))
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
func (c *githubPRClient) Commit(ctx context.Context, files []string, message string) (string, error) {
	if len(files) > 0 {
		args := append([]string{"add", "-A", "--"}, files...)
		if _, err := c.git(ctx, args...); err != nil {
			return "", err
		}
	}

	args := []string{"commit", "-m", message}
	if len(files) == 0 {
		args = append(args, "--allow-empty")
	}

	if _, err := c.git(ctx, args...); err != nil {
		return "", err
	}

	return c.git(ctx, "rev-parse", "HEAD")
}

func (c *githubPRClient) Push(ctx context.Context, branch string) error {
	// No force: a non-fast-forward push is refused, never overwritten.
	_, err := c.git(ctx, "push", "-u", "origin", branch)

	return err
}

func (c *githubPRClient) FindPR(ctx context.Context, branch string) (prStatus, bool, error) {
	return c.gh.FindPR(ctx, branch)
}

func (c *githubPRClient) CreateDraftPR(ctx context.Context, pr draftPR) (string, error) {
	return c.gh.CreateDraft(ctx, pr)
}

func (c *githubPRClient) UpdateDraftPR(ctx context.Context, status *prStatus, pr draftPR) error {
	return c.gh.UpdateDraft(ctx, status, pr)
}

// ghCLI runs gh in the repository.
type ghCLI struct {
	dir string
}

func (g *ghCLI) run(ctx context.Context, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "gh", args...) //nolint:gosec // the tool's own commands

	cmd.Dir = g.dir

	out, err := cmd.CombinedOutput()
	if err != nil {
		return out, fmt.Errorf("gh %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}

	return out, nil
}

func (g *ghCLI) AuthStatus(ctx context.Context) error {
	_, err := g.run(ctx, "auth", "status")

	return err
}

func (g *ghCLI) FindPR(ctx context.Context, branch string) (prStatus, bool, error) {
	out, err := g.run(ctx, "pr", "list", "--head", branch, "--state", "all", "--json", "number,state,isDraft,url", "--limit", "1")
	if err != nil {
		return prStatus{}, false, err
	}

	var list []struct {
		Number  int    `json:"number"`
		State   string `json:"state"`
		IsDraft bool   `json:"isDraft"`
		URL     string `json:"url"`
	}

	if err := json.Unmarshal(out, &list); err != nil {
		return prStatus{}, false, fmt.Errorf("gh pr list: %w", err)
	}

	if len(list) == 0 {
		return prStatus{}, false, nil
	}

	return prStatus{
		Number:  list[0].Number,
		URL:     list[0].URL,
		State:   strings.ToUpper(list[0].State),
		IsDraft: list[0].IsDraft,
	}, true, nil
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

func withBodyFile(body string, fn func(name string) error) error {
	f, err := os.CreateTemp("", "refresh-pr-*.md")
	if err != nil {
		return err
	}

	name := f.Name()

	defer func() {
		_ = os.Remove(name)
	}()

	if _, err := f.WriteString(body); err != nil {
		_ = f.Close()
		return err
	}

	if err := f.Close(); err != nil {
		return err
	}

	return fn(name)
}

func (g *ghCLI) CreateDraft(ctx context.Context, pr draftPR) (string, error) {
	var url string

	if err := withBodyFile(pr.Body, func(name string) error {
		out, err := g.run(ctx, ghPRArgs(pr.Title, name, pr.Base, pr.Branch)...)
		if err != nil {
			return err
		}

		lines := strings.Split(strings.TrimSpace(string(out)), "\n")

		url = lines[len(lines)-1]

		return nil
	}); err != nil {
		return "", err
	}

	return url, nil
}

func (g *ghCLI) UpdateDraft(ctx context.Context, status *prStatus, pr draftPR) error {
	return withBodyFile(pr.Body, func(name string) error {
		_, err := g.run(ctx, "pr", "edit", status.URL, "--title", pr.Title, "--body-file", name)
		return err
	})
}

// openPR creates or reuses the run's branch, commits only the files the run
// wrote, pushes without force, and opens or updates its draft pull request.
func (r *refreshRun) openPR(ctx context.Context, cfg config, outcomes []*outcome) error {
	if !cfg.pr {
		return nil
	}

	if cfg.prClient == nil {
		return errors.New("-pr: no git/gh client")
	}

	title, body := r.prContent(outcomes)

	branch := r.PRBranch
	if branch == "" {
		stamp := r.Stamp
		if stamp == "" {
			stamp = time.Now().Format("20060102-150405")
		}

		branch = "refresh/" + stamp
	}

	status, found, err := cfg.prClient.FindPR(ctx, branch)
	if err != nil {
		return fmt.Errorf("looking up pull request for %s: %w", branch, err)
	}

	if found {
		if status.State != "OPEN" {
			return fmt.Errorf("pull request %s for %s is %s; refusing to reuse it", status.URL, branch, strings.ToLower(status.State))
		}

		if !status.IsDraft {
			return fmt.Errorf("pull request %s for %s is no longer a draft; refusing to update it", status.URL, branch)
		}
	}

	base, err := cfg.prClient.BaseCommit(ctx)
	if err != nil {
		return fmt.Errorf("resolving origin/main: %w", err)
	}

	allowed := []string{base, r.PRBase, r.PRCommit}

	if err := cfg.prClient.PrepareBranch(ctx, branch, allowed, "Refresh-Stamp: "+r.Stamp); err != nil {
		return err
	}

	r.PRBranch = branch
	r.PRBase = base

	if err := r.save(); err != nil {
		return err
	}

	changed, err := cfg.prClient.ChangedFiles(ctx)
	if err != nil {
		return fmt.Errorf("listing changed files: %w", err)
	}

	files := filterRunFiles(changed, r.allowedRunFiles(outcomes))

	if len(files) > 0 || r.PRCommit == "" {
		message := title
		if r.Stamp != "" {
			message += "\n\nRefresh-Stamp: " + r.Stamp
		}

		sha, err := cfg.prClient.Commit(ctx, files, message)
		if err != nil {
			return fmt.Errorf("committing run files: %w", err)
		}

		r.PRCommit = sha

		if err := r.save(); err != nil {
			return err
		}
	}

	if err := cfg.prClient.Push(ctx, branch); err != nil {
		return fmt.Errorf("pushing %s: %w", branch, err)
	}

	pr := draftPR{
		Branch: branch,
		Base:   "main",
		Title:  title,
		Body:   body,
	}

	var url string

	if found {
		if err := cfg.prClient.UpdateDraftPR(ctx, &status, pr); err != nil {
			return fmt.Errorf("updating draft pull request: %w", err)
		}

		url = status.URL
		r.PRNumber = status.Number
	} else {
		url, err = cfg.prClient.CreateDraftPR(ctx, pr)
		if err != nil {
			return fmt.Errorf("opening draft pull request: %w", err)
		}
	}

	r.PRURL = url

	if err := r.save(); err != nil {
		return err
	}

	log.Printf("draft pull request: %s", url)

	return nil
}
