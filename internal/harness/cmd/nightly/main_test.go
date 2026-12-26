//go:build !windows

package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// git's commits and credentials are the app's even in a clone whose own
// configuration names the user's.
func TestEnvironmentOverridesTheClone(t *testing.T) {
	repo := t.TempDir()
	t.Chdir(repo)

	// environment sets these; Setenv restores them after the test.
	for _, k := range []string{
		"PATH", "GH_CONFIG_DIR", "GH_REPO", "GIT_CONFIG_GLOBAL", "GIT_CONFIG_NOSYSTEM", "GIT_TERMINAL_PROMPT",
		"GIT_AUTHOR_NAME", "GIT_AUTHOR_EMAIL", "GIT_COMMITTER_NAME", "GIT_COMMITTER_EMAIL", "GIT_CONFIG_COUNT",
		"GIT_CONFIG_KEY_0", "GIT_CONFIG_VALUE_0", "GIT_CONFIG_KEY_1", "GIT_CONFIG_VALUE_1", "GIT_CONFIG_KEY_2", "GIT_CONFIG_VALUE_2", configEnv, "GH_TOKEN", "GITHUB_TOKEN",
	} {
		t.Setenv(k, os.Getenv(k))
	}

	t.Setenv("GH_TOKEN", "the user's")

	git := func(args ...string) string {
		t.Helper()

		out, err := exec.CommandContext(t.Context(), "git", args...).CombinedOutput() //nolint:gosec // the test's own commands
		if err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}

		return strings.TrimSpace(string(out))
	}

	git("init", "--quiet")
	git("config", "user.name", "User")
	git("config", "user.email", "user@example.com")
	git("config", "credential.helper", "!echo password=the-users; true")
	git("remote", "add", "origin", "git@github.com:owner/name.git")

	c := &config{Repo: "owner/name", GitName: "app[bot]", GitEmail: "app@example.com", State: t.TempDir()}
	if err := c.environment("nightly.json"); err != nil {
		t.Fatal(err)
	}

	if _, ok := os.LookupEnv("GH_TOKEN"); ok {
		t.Error("the user's GH_TOKEN is still set")
	}

	git("commit", "--quiet", "--allow-empty", "--message", "test")

	if got := git("log", "-1", "--format=%an %ae %cn %ce"); got != "app[bot] app@example.com app[bot] app@example.com" {
		t.Errorf("committed as %s", got)
	}

	// The gh in PATH answers for git; the clone's helper does not run.
	gh := filepath.Join(c.State, "bin", "gh")
	if err := os.WriteFile(gh, []byte("#!/bin/sh\necho username=x-access-token\necho password=the-apps\n"), 0o700); err != nil { //nolint:gosec // an executable
		t.Fatal(err)
	}

	cmd := exec.CommandContext(t.Context(), "git", "credential", "fill")

	cmd.Stdin = strings.NewReader("protocol=https\nhost=github.com\n\n")

	out, err := cmd.Output()
	if err != nil || !strings.Contains(string(out), "password=the-apps") {
		t.Errorf("credentials %q, %v; want the app's", out, err)
	}

	if err := c.checkOrigin(t.Context()); err == nil || !strings.Contains(err.Error(), "user.name") {
		t.Errorf("a configured clone: %v; want it refused for user.name", err)
	}

	git("config", "--local", "--remove-section", "user")
	git("config", "--local", "--remove-section", "credential")

	if err := c.checkOrigin(t.Context()); err == nil || !strings.Contains(err.Error(), "origin is") {
		t.Errorf("an ssh origin: %v; want it refused", err)
	}

	git("remote", "set-url", "origin", "https://github.com/owner/name.git")

	if err := c.checkOrigin(t.Context()); err != nil {
		t.Error(err)
	}
}

// A gh that would be this program again is refused.
func TestLoadConfigRefusesItsOwnGH(t *testing.T) {
	for gh, ok := range map[string]bool{
		"/opt/homebrew/bin/gh": true,
		"gh":                   false,
		"/state/bin/gh":        false,
	} {
		data, err := json.Marshal(config{AppID: "1", AppKey: "k", Repo: "o/n", GH: gh, GitName: "n", GitEmail: "e", State: "/state"})
		if err != nil {
			t.Fatal(err)
		}

		path := filepath.Join(t.TempDir(), "nightly.json")
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}

		if _, err := loadConfig(path); (err == nil) != ok {
			t.Errorf("gh %q: %v; want accepted: %v", gh, err, ok)
		}
	}
}
