//go:build !windows

package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"slices"
	"strings"
	"testing"
)

// fakes answers the commands a night runs and records those that change
// something.
type fakes struct {
	watch     string
	prs       []string
	issues    string
	down      string
	refresh   error
	afterPRs  []string
	refreshed []string
	issue     []string
	reports   []string
}

func (f *fakes) command(_ context.Context, name string, args ...string) (string, error) {
	line := strings.Join(args, " ")

	switch {
	case name == "ssh":
		if f.down != "" && slices.Contains(args, f.down) {
			return "", errors.New("timed out")
		}

		return "", nil

	case strings.HasSuffix(name, "/refresh"):
		f.refreshed = args
		f.prs = append(f.prs, f.afterPRs...)

		return "", f.refresh

	case strings.HasPrefix(line, "run ./cmd/releasewatch"):
		return f.watch, nil
	case strings.HasPrefix(line, "build "):
		return "", nil
	case strings.HasPrefix(line, "pr list"):
		return strings.Join(f.prs, "\n"), nil
	case strings.HasPrefix(line, "api repos/owner/name/dispatches"):
		f.reports = append(f.reports, line)

		return "", nil

	case strings.HasPrefix(line, "issue list"):
		return f.issues, nil
	case strings.HasPrefix(line, "issue "):
		f.issue = append(f.issue, line)

		return "", nil
	}

	return "", errors.New("unexpected command: " + name + " " + line)
}

const threeBehind = `{
	"profiles": [{"browser": "safari", "platform": "macos", "version": "27.3.1"}],
	"behind": [
		{"browser": "chrome", "platform": "macos", "version": "160.0.8195.60"},
		{"browser": "chrome", "platform": "windows", "version": "160.0.8195.61"},
		{"browser": "firefox", "platform": "linux", "version": "163.0"},
		{"browser": "chrome", "platform": "ios", "version": "161.0.1.1"},
		{"browser": "safari", "platform": "ios", "version": "27.4"}
	]
}`

func newNight(t *testing.T, f *fakes, safari string) *night {
	t.Helper()

	if f.issues == "" {
		f.issues = "[]"
	}

	return &night{
		config: &config{
			Repo:    "owner/name",
			State:   t.TempDir(),
			Mini:    "mac.example",
			Windows: "windows.example",
			Linux:   "windows.example",
			WSL:     "Ubuntu",
		},
		command: f.command,
		safari:  func(context.Context) (string, error) { return safari, nil },
	}
}

func argAfter(args []string, flag string) string {
	if i := slices.Index(args, flag); i >= 0 {
		return args[i+1]
	}

	return ""
}

// Every release a machine here can capture is refreshed at its major, the
// iPhone's left out, and Safari counts by the version installed.
func TestNightRefreshesWhatIsBehind(t *testing.T) {
	f := &fakes{
		watch:    threeBehind,
		afterPRs: []string{"Refresh chrome-160-macos, chrome-160-windows, firefox-163-linux, safari-27-macos"},
	}

	if err := newNight(t, f, "27.4").run(t.Context()); err != nil {
		t.Fatal(err)
	}

	if got, want := argAfter(f.refreshed, "-browser"), "chrome,chrome-windows,firefox-linux,safari-mini"; got != want {
		t.Errorf("refreshed %q; want %q", got, want)
	}

	for _, want := range []string{"chrome=160", "chrome-windows=160", "firefox-linux=163"} {
		if !slices.Contains(f.refreshed, want) {
			t.Errorf("no -version %s in %q", want, f.refreshed)
		}
	}

	if !slices.Contains(f.refreshed, "-pr") || len(f.issue) != 0 {
		t.Errorf("arguments %q, issue commands %q; want -pr and no issue", f.refreshed, f.issue)
	}
}

// Nothing runs for a profile whose pull request is open, or when the
// installed Safari is the profile's.
func TestNightLeavesOpenPullRequestsAlone(t *testing.T) {
	f := &fakes{
		watch: threeBehind,
		prs:   []string{"needs a look: Refresh chrome-160-macos, chrome-160-windows", "Refresh firefox-163-linux"},
	}

	if err := newNight(t, f, "27.3.1").run(t.Context()); err != nil {
		t.Fatal(err)
	}

	if f.refreshed != nil || f.issue != nil {
		t.Errorf("refreshed %q, issue %q; want neither", f.refreshed, f.issue)
	}
}

// wantReport checks that the last run ended with one report saying want.
func wantReport(t *testing.T, f *fakes, want ...string) {
	t.Helper()

	if len(f.reports) != 1 {
		t.Fatalf("reports %q; want one", f.reports)
	}

	for _, w := range want {
		if !strings.Contains(f.reports[0], w) {
			t.Errorf("report %q; want %s", f.reports[0], w)
		}
	}

	f.reports = nil
}

// A night that cannot even learn what is due still reports, as failed; a
// dry run does not.
func TestNightReportsItsFailure(t *testing.T) {
	f := &fakes{watch: "not JSON"}
	n := newNight(t, f, "")

	if err := n.run(t.Context()); err == nil {
		t.Error("the night succeeded")
	}

	wantReport(t, f, "[refreshed]=0", "[problems]=0", "[failed]=true")

	n.dryRun, f.watch = true, `{"behind": []}`

	if err := n.run(t.Context()); err != nil || f.reports != nil {
		t.Errorf("dry run: %v, reports %q; want neither", err, f.reports)
	}
}

// A machine that is off is left out and reported without naming it; the
// others are refreshed.
func TestNightMachineDown(t *testing.T) {
	f := &fakes{
		watch:    threeBehind,
		down:     "windows.example",
		afterPRs: []string{"Refresh chrome-160-macos"},
	}

	if err := newNight(t, f, "27.3.1").run(t.Context()); err != nil {
		t.Fatal(err)
	}

	if got := argAfter(f.refreshed, "-browser"); got != "chrome" {
		t.Errorf("refreshed %q; want chrome", got)
	}

	wantReport(t, f, "[refreshed]=1", "[problems]=2", "[failed]=false")

	if len(f.issue) != 1 || !strings.HasPrefix(f.issue[0], "issue create") ||
		!strings.Contains(f.issue[0], "chrome-160-windows") || !strings.Contains(f.issue[0], "firefox-163-linux") ||
		strings.Contains(f.issue[0], "example") {
		t.Errorf("issue commands %q; want one naming both profiles and no machine", f.issue)
	}
}

// A release whose refresh never opens a pull request is tried maxAttempts
// nights, then left to a person; the error's text stays out of the issue.
func TestNightGivesUp(t *testing.T) {
	f := &fakes{
		watch:   `{"behind": [{"browser": "chrome", "platform": "macos", "version": "160.0.8195.60"}]}`,
		refresh: errors.New("secret detail"),
	}
	n := newNight(t, f, "")

	for i := range maxAttempts {
		f.refreshed = nil

		if err := n.run(t.Context()); err == nil || f.refreshed == nil {
			t.Fatalf("night %d: error %v, refreshed %q; want a failed refresh", i+1, err, f.refreshed)
		}
	}

	f.refreshed = nil

	if err := n.run(t.Context()); err != nil || f.refreshed != nil {
		t.Errorf("after %d nights: error %v, refreshed %q; want neither", maxAttempts, err, f.refreshed)
	}

	if last := f.issue[len(f.issue)-1]; !strings.Contains(last, "by hand") || strings.Contains(strings.Join(f.issue, "\n"), "secret") {
		t.Errorf("issue commands %q", f.issue)
	}
}

// The issue is rewritten only when it changes, and closed once nothing is
// left.
func TestReport(t *testing.T) {
	f := &fakes{}
	n := newNight(t, f, "")

	if err := n.report(t.Context(), []string{"`chrome-160-macos`: down"}); err != nil {
		t.Fatal(err)
	}

	_, body, _ := strings.Cut(f.issue[0], "--body ")

	data, err := json.Marshal([]map[string]any{{"number": 7, "title": issueTitle, "body": body}})
	if err != nil {
		t.Fatal(err)
	}

	f.issues, f.issue = string(data), nil

	if err := n.report(t.Context(), []string{"`chrome-160-macos`: down"}); err != nil || f.issue != nil {
		t.Errorf("the same problems ran %q, %v; want nothing", f.issue, err)
	}

	if err := n.report(t.Context(), []string{"`edge-160-macos`: down"}); err != nil || len(f.issue) != 1 || !strings.HasPrefix(f.issue[0], "issue edit 7") {
		t.Errorf("other problems ran %q, %v; want an edit", f.issue, err)
	}

	f.issue = nil

	if err := n.report(t.Context(), nil); err != nil || len(f.issue) != 1 || !strings.HasPrefix(f.issue[0], "issue close 7") {
		t.Errorf("no problems ran %q, %v; want a close", f.issue, err)
	}
}

func TestLockKeepsASecondRunOut(t *testing.T) {
	path := t.TempDir() + "/state/lock"

	unlock, err := lock(path)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := lock(path); err == nil {
		t.Error("a second run got the lock")
	}

	unlock()

	again, err := lock(path)
	if err != nil {
		t.Fatalf("after the first run: %v", err)
	}

	again()

	if _, err := os.Stat(path); err != nil {
		t.Error(err)
	}
}
