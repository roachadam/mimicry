//go:build !windows

package main

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

// maxAttempts is how many nights a version is tried on a target before it
// waits for a person.
const maxAttempts = 3

// issueTitle is the one issue open while the nightly refresh needs help.
const issueTitle = "Nightly refresh: could not refresh every profile"

// entry is a browser's version on a platform, as cmd/releasewatch -json
// writes it.
type entry struct {
	Browser  string `json:"browser"`
	Platform string `json:"platform"`
	Version  string `json:"version"`
}

// watch is cmd/releasewatch -json's output.
type watch struct {
	Profiles []entry `json:"profiles"`
	Behind   []entry `json:"behind"`
}

// target is one cmd/refresh -browser target due tonight.
type target struct {
	entry

	name string
	// alias is the ssh alias of the machine that captures it.
	alias string
}

// major is the version's first number.
func (e entry) major() string {
	m, _, _ := strings.Cut(e.Version, ".")

	return m
}

// profile is the name of the profile a refresh of e writes.
func (e entry) profile() string {
	return e.Browser + "-" + e.major() + "-" + e.Platform
}

// key names e's attempts in the state file.
func (e entry) key() string {
	v := e.major()
	if e.Browser == "safari" {
		v = e.Version
	}

	return e.Browser + "-" + e.Platform + "@" + v
}

// night is one run.
type night struct {
	*config

	dryRun  bool
	command func(ctx context.Context, name string, args ...string) (string, error)
	safari  func(ctx context.Context) (string, error)
}

// result is what a run tells .github/workflows/nightly-alert.yml.
type result struct {
	// refreshed are the profiles whose pull request the run opened,
	// problems those it left to a person.
	refreshed int
	problems  int
}

// run does the night's work and reports its end, however it ended.
func (n *night) run(ctx context.Context) error {
	var res result

	err := n.refresh(ctx, &res)
	if n.dryRun {
		return err
	}

	report, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Minute)
	defer cancel()

	_, herr := n.command(report, "gh", "api", "repos/"+n.Repo+"/dispatches", "-f", "event_type=nightly-refresh",
		"-F", fmt.Sprintf("client_payload[refreshed]=%d", res.refreshed),
		"-F", fmt.Sprintf("client_payload[problems]=%d", res.problems),
		"-F", fmt.Sprintf("client_payload[failed]=%t", err != nil))

	return errors.Join(err, herr)
}

func (n *night) refresh(ctx context.Context, res *result) error {
	due, err := n.due(ctx)
	if err != nil {
		return err
	}

	state, err := n.loadState()
	if err != nil {
		return err
	}

	open, err := n.openRefreshes(ctx)
	if err != nil {
		return err
	}

	// problems are the lines of the issue: fixed wording, profile names and
	// versions only, since the repository is public.
	var (
		targets  []target
		problems []string
	)

	up := map[string]bool{}

	for _, t := range due {
		if slices.ContainsFunc(open, func(title string) bool { return names(title, t.profile()) }) {
			log.Printf("%s: a refresh pull request is open", t.profile())

			continue
		}

		if state[t.key()] >= maxAttempts {
			problems = append(problems, fmt.Sprintf("`%s`: tried on %d nights and no pull request is open; run the refresh by hand", t.profile(), maxAttempts))

			continue
		}

		if _, tried := up[t.alias]; !tried {
			_, err := n.command(ctx, "ssh", "-o", "BatchMode=yes", "-o", "ConnectTimeout=15", t.alias, "exit 0")

			up[t.alias] = err == nil
		}

		if !up[t.alias] {
			problems = append(problems, fmt.Sprintf("`%s`: its machine did not answer; tried again the next night", t.profile()))

			continue
		}

		targets = append(targets, t)
	}

	if len(targets) == 0 {
		log.Printf("nothing to refresh")
	}

	if n.dryRun {
		for _, t := range targets {
			log.Printf("would refresh %s to %s", t.profile(), t.Version)
		}

		for _, p := range problems {
			log.Printf("would report: %s", p)
		}

		return nil
	}

	var refreshErr error

	if len(targets) > 0 {
		for _, t := range targets {
			state[t.key()]++
		}

		// Saved first, so a run that dies counts.
		if err := n.saveState(state); err != nil {
			return err
		}

		// Built, not go run: go run keeps the deadline's interrupt from it,
		// and it must clean the machines up.
		bin := filepath.Join(n.State, "bin", "refresh")
		if _, refreshErr = n.command(ctx, "go", "build", "-o", bin, "./cmd/refresh"); refreshErr == nil {
			_, refreshErr = n.command(ctx, bin, n.refreshArgs(targets)...)
		}

		// The deadline may have ended the refresh; the report still goes out.
		report, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Minute)
		defer cancel()

		ctx = report

		// A failed refresh usually has opened its pull request, which says
		// what failed: only one without is a problem here.
		if open, err = n.openRefreshes(ctx); err != nil {
			return errors.Join(refreshErr, err)
		}

		for _, t := range targets {
			if !slices.ContainsFunc(open, func(title string) bool { return names(title, t.profile()) }) {
				problems = append(problems, fmt.Sprintf("`%s`: the refresh left no open pull request (night %d of %d); the log is on the machine that ran it", t.profile(), state[t.key()], maxAttempts))
			} else {
				res.refreshed++
			}
		}
	}

	res.problems = len(problems)

	return errors.Join(refreshErr, n.report(ctx, problems))
}

// due is what to refresh: the releases newer than the profiles that a
// machine here captures. Safari's comes with macOS, so it is the version
// installed here that counts; an iPhone needs a person.
func (n *night) due(ctx context.Context) ([]target, error) {
	out, err := n.command(ctx, "go", "run", "./cmd/releasewatch", "-json")
	if err != nil {
		return nil, err
	}

	var w watch
	if err := json.Unmarshal([]byte(out), &w); err != nil {
		return nil, fmt.Errorf("releasewatch -json: %w", err)
	}

	var due []target

	for _, e := range w.Behind {
		t := target{
			name:  e.Browser,
			entry: e,
		}

		switch {
		case e.Browser == "safari", e.Platform == "ios":
			continue

		case e.Platform == "macos":
			t.alias = n.Mini

		case e.Platform == "windows":
			t.name += "-windows"

			t.alias = n.Windows

		case e.Platform == "linux":
			t.name += "-linux"

			t.alias = n.Linux
		}

		if t.alias != "" {
			due = append(due, t)
		}
	}

	i := slices.IndexFunc(w.Profiles, func(e entry) bool {
		return e.Browser == "safari" && e.Platform == "macos"
	})
	if i < 0 || n.Mini == "" {
		return due, nil
	}

	installed, err := n.safari(ctx)
	if err != nil {
		return nil, fmt.Errorf("reading Safari's version: %w", err)
	}

	newer, err := newerVersion(installed, w.Profiles[i].Version)
	if err != nil {
		return nil, err
	}

	if newer {
		due = append(due, target{
			name:     "safari-mini",
			alias:    n.Mini,
			Browser:  "safari",
			Platform: "macos",
			Version:  installed,
		})
	}

	return due, nil
}

// newerVersion reports whether dotted version a is after b, a missing
// component counting as 0.
func newerVersion(a, b string) (bool, error) {
	parse := func(v string) ([]int, error) {
		var out []int

		for part := range strings.SplitSeq(v, ".") {
			n, err := strconv.Atoi(part)
			if err != nil {
				return nil, fmt.Errorf("version %q: %w", v, err)
			}

			out = append(out, n)
		}

		for len(out) > 0 && out[len(out)-1] == 0 {
			out = out[:len(out)-1]
		}

		return out, nil
	}

	x, err := parse(a)
	if err != nil {
		return false, err
	}

	y, err := parse(b)
	if err != nil {
		return false, err
	}

	return slices.CompareFunc(x, y, cmp.Compare[int]) > 0, nil
}

// refreshArgs runs cmd/refresh for targets, each at its release's major,
// Safari as installed.
func (n *night) refreshArgs(targets []target) []string {
	args := []string{"-pr", "-yes", "-mode", "quick", "-staging", filepath.Join(n.State, "runs")}

	list := make([]string, len(targets))
	for i, t := range targets {
		list[i] = t.name
	}

	args = append(args, "-browser", strings.Join(list, ","))

	for _, t := range targets {
		if t.Browser != "safari" {
			args = append(args, "-version", t.name+"="+t.major())
		}
	}

	for _, f := range [][2]string{{"-mini", n.Mini}, {"-windows", n.Windows}, {"-linux", n.Linux}, {"-wsl", n.WSL}, {"-wsl-user", n.WSLUser}} {
		if f[1] != "" {
			args = append(args, f[0], f[1])
		}
	}

	return args
}

// openRefreshes are the titles of the open pull requests that refresh a
// profile, cmd/refresh's own or a person's.
func (n *night) openRefreshes(ctx context.Context) ([]string, error) {
	out, err := n.command(ctx, "gh", "pr", "list", "--state", "open", "--limit", "200", "--json", "title", "--jq", ".[].title")
	if err != nil {
		return nil, err
	}

	return strings.Split(strings.TrimSpace(out), "\n"), nil
}

// names reports whether a pull request's title names profile.
func names(title, profile string) bool {
	return slices.Contains(strings.FieldsFunc(title, func(r rune) bool {
		return r == ' ' || r == ',' || r == ':'
	}), profile)
}

// report keeps issueTitle's issue: opened with problems, its description
// rewritten when they change, closed when there are none.
func (n *night) report(ctx context.Context, problems []string) error {
	out, err := n.command(ctx, "gh", "issue", "list", "--state", "open", "--limit", "200", "--json", "number,title,body")
	if err != nil {
		return err
	}

	type issue struct {
		Number int    `json:"number"`
		Title  string `json:"title"`
		Body   string `json:"body"`
	}

	var issues []issue
	if err := json.Unmarshal([]byte(out), &issues); err != nil {
		return fmt.Errorf("gh issue list: %w", err)
	}

	i := slices.IndexFunc(issues, func(is issue) bool {
		return is.Title == issueTitle
	})

	body := "The nightly refresh (`cmd/nightly`) could not refresh:\n\n- " + strings.Join(problems, "\n- ") + "\n\nIt closes this issue once nothing is left."

	switch {
	case len(problems) == 0 && i >= 0:
		_, err = n.command(ctx, "gh", "issue", "close", strconv.Itoa(issues[i].Number), "--comment", "Nothing is left to report.")
	case len(problems) > 0 && i < 0:
		_, err = n.command(ctx, "gh", "issue", "create", "--title", issueTitle, "--body", body)
	case len(problems) > 0 && strings.TrimSpace(strings.ReplaceAll(issues[i].Body, "\r", "")) != body:
		_, err = n.command(ctx, "gh", "issue", "edit", strconv.Itoa(issues[i].Number), "--body", body)
	}

	return err
}

// statePath holds how many nights each release was tried.
func (n *night) statePath() string {
	return filepath.Join(n.State, "attempts.json")
}

func (n *night) loadState() (map[string]int, error) {
	state := map[string]int{}

	data, err := os.ReadFile(n.statePath())
	if errors.Is(err, os.ErrNotExist) {
		return state, nil
	}

	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal(data, &state); err != nil {
		return nil, fmt.Errorf("%s: %w", n.statePath(), err)
	}

	return state, nil
}

func (n *night) saveState(state map[string]int) error {
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}

	tmp := n.statePath() + ".new"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}

	return os.Rename(tmp, n.statePath())
}
