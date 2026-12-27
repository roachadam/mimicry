//go:build !windows

// Command nightly refreshes, unattended, the profiles a browser release has
// left behind: it asks cmd/releasewatch what is newer than the profiles,
// runs cmd/refresh -pr for what the machines can capture tonight, which
// opens a draft pull request, and keeps one GitHub issue open while it
// cannot. It never merges. launchd runs it on the second Mac
// (docs/refreshing-profiles.md, Nightly refreshes).
//
//	go run ./cmd/nightly -config ~/.config/mimicry/nightly.json   # in internal/harness/
//
// It reaches GitHub as a GitHub App installed on the repository alone: run
// under the name gh, it is a gh that signs in as the app for each command
// (app.go), and git's credentials come from that gh. The user's own gh login
// and git configuration are not read.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"
)

// configEnv hands the configuration's path to the gh nightly puts in PATH.
const configEnv = "MIMICRY_NIGHTLY_CONFIG"

// config is the machine's own: aliases and paths, never in the repository.
type config struct {
	// AppID and AppKey are the GitHub App's ID and private key file.
	AppID  string `json:"appId"`
	AppKey string `json:"appKey"`
	// Repo is the repository, owner/name.
	Repo string `json:"repo"`
	// GH is the real gh.
	GH string `json:"gh"`
	// GitName and GitEmail are the commits' author.
	GitName  string `json:"gitName"`
	GitEmail string `json:"gitEmail"`
	// State is the directory of the state file, the lock, the runs'
	// staging directories and the gh configuration.
	State string `json:"state"`
	// Mini, Windows, Linux, WSL and WSLUser are cmd/refresh's flags; an
	// empty alias leaves its targets out.
	Mini    string `json:"mini"`
	Windows string `json:"windows"`
	Linux   string `json:"linux"`
	WSL     string `json:"wsl"`
	WSLUser string `json:"wslUser"`
}

func main() {
	log.SetFlags(log.LstdFlags)

	var err error
	if filepath.Base(os.Args[0]) == "gh" {
		err = runGH(os.Args[1:])
	} else {
		err = run()
	}

	var exit *exec.ExitError

	switch {
	case err == nil:
	case errors.As(err, &exit) && filepath.Base(os.Args[0]) == "gh":
		os.Exit(exit.ExitCode())
	default:
		fmt.Fprintln(os.Stderr, "nightly:", err)
		os.Exit(1)
	}
}

func loadConfig(path string) (*config, error) {
	data, err := os.ReadFile(path) //nolint:gosec // the user's own configuration
	if err != nil {
		return nil, err
	}

	var c config
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}

	for name, v := range map[string]string{
		"appId": c.AppID, "appKey": c.AppKey, "repo": c.Repo, "gh": c.GH,
		"gitName": c.GitName, "gitEmail": c.GitEmail, "state": c.State,
	} {
		if v == "" {
			return nil, fmt.Errorf("%s: no %s", path, name)
		}
	}

	// By name, or in the state directory, it would be this program again.
	if rel, err := filepath.Rel(c.State, c.GH); !filepath.IsAbs(c.GH) || err == nil && filepath.IsLocal(rel) {
		return nil, fmt.Errorf("%s: gh %q: want the real gh's absolute path", path, c.GH)
	}

	return &c, nil
}

func run() error {
	path := flag.String("config", "", "the machine's configuration (docs/refreshing-profiles.md)")
	dryRun := flag.Bool("dry-run", false, "say what a run would capture, then stop")
	timeout := flag.Duration("timeout", 3*time.Hour, "stop the refresh after this long")

	flag.Parse()

	abs, err := filepath.Abs(*path)
	if err != nil {
		return err
	}

	c, err := loadConfig(abs)
	if err != nil {
		return err
	}

	unlock, err := lock(filepath.Join(c.State, "lock"))
	if err != nil {
		return err
	}
	defer unlock()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer stop()

	ctx, cancel := context.WithTimeout(ctx, *timeout)
	defer cancel()

	if err := c.environment(abs); err != nil {
		return err
	}

	if err := c.checkOrigin(ctx); err != nil {
		return err
	}

	n := &night{
		config:  c,
		dryRun:  *dryRun,
		command: command,
		safari:  installedSafari,
	}

	return n.run(ctx)
}

// lock keeps a second run out until the first ends, however it ends.
func lock(path string) (func(), error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}

	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}

	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		_ = f.Close()

		return nil, fmt.Errorf("another nightly run holds %s: %w", path, err)
	}

	return func() { _ = f.Close() }, nil
}

// environment makes every command this process runs, cmd/refresh's gh and
// git included, sign in to GitHub as the app and never as the user: gh is
// this program (runGH) with a configuration of its own, and git reads no
// configuration but the clone's, whose identity and credential helpers the
// environment overrides.
func (c *config) environment(path string) error {
	self, err := os.Executable()
	if err != nil {
		return err
	}

	bin := filepath.Join(c.State, "bin")
	if err := os.MkdirAll(bin, 0o700); err != nil {
		return err
	}

	link := filepath.Join(bin, "gh")
	if err := os.Remove(link); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}

	// A copy, not a link: go run's executable is gone once it ends.
	data, err := os.ReadFile(self)
	if err != nil {
		return err
	}

	if err := os.WriteFile(link, data, 0o700); err != nil { //nolint:gosec // an executable, the user's own
		return err
	}

	for k, v := range map[string]string{
		"PATH":                bin + string(os.PathListSeparator) + os.Getenv("PATH"),
		"GH_CONFIG_DIR":       filepath.Join(c.State, "gh"),
		"GH_REPO":             c.Repo,
		"GIT_CONFIG_GLOBAL":   os.DevNull,
		"GIT_CONFIG_NOSYSTEM": "1",
		"GIT_TERMINAL_PROMPT": "0",
		"GIT_AUTHOR_NAME":     c.GitName,
		"GIT_AUTHOR_EMAIL":    c.GitEmail,
		"GIT_COMMITTER_NAME":  c.GitName,
		"GIT_COMMITTER_EMAIL": c.GitEmail,
		// An empty helper clears the ones configured before it.
		"GIT_CONFIG_COUNT":   "3",
		"GIT_CONFIG_KEY_0":   "credential.helper",
		"GIT_CONFIG_VALUE_0": "",
		"GIT_CONFIG_KEY_1":   "credential.helper",
		"GIT_CONFIG_VALUE_1": "!gh auth git-credential",
		"GIT_CONFIG_KEY_2":   "core.hooksPath",
		"GIT_CONFIG_VALUE_2": os.DevNull,
		configEnv:            path,
	} {
		if err := os.Setenv(k, v); err != nil {
			return err
		}
	}

	for _, k := range []string{"GH_TOKEN", "GITHUB_TOKEN"} {
		if err := os.Unsetenv(k); err != nil {
			return err
		}
	}

	return nil
}

// cloneConfig are the settings git itself writes into a clone.
var cloneConfig = regexp.MustCompile(`^(core\.(repositoryformatversion|filemode|bare|logallrefupdates|ignorecase|precomposeunicode)|remote\.origin\.(url|fetch)|branch\..*)$`)

// checkOrigin refuses a clone that is not of the repository over https, or
// that was configured further: a rewritten URL, an added header, an ssh
// command or a signing key would sign in, or sign, as the user.
func (c *config) checkOrigin(ctx context.Context) error {
	names, err := exec.CommandContext(ctx, "git", "config", "--local", "--name-only", "--list").Output()
	if err != nil {
		return fmt.Errorf("reading the clone's configuration: %w", err)
	}

	for name := range strings.FieldsSeq(string(names)) {
		if !cloneConfig.MatchString(name) {
			return fmt.Errorf("the clone's git configuration sets %s: use a fresh clone", name)
		}
	}

	out, err := exec.CommandContext(ctx, "git", "remote", "get-url", "--push", "origin").Output()
	if err != nil {
		return fmt.Errorf("reading the clone's origin: %w", err)
	}

	want := "https://github.com/" + c.Repo
	if got := strings.TrimSuffix(strings.TrimSpace(string(out)), ".git"); got != want {
		return fmt.Errorf("the clone's origin is %s: want %s", got, want)
	}

	return nil
}

// command runs a command, its output going to the log too, and returns its
// standard output.
func command(ctx context.Context, name string, args ...string) (string, error) {
	log.Printf("running %s %s", name, strings.Join(args, " "))

	cmd := exec.CommandContext(ctx, name, args...) //nolint:gosec // this program's own commands

	// Interrupted rather than killed, so cmd/refresh cleans the machines up.
	cmd.Cancel = func() error { return cmd.Process.Signal(os.Interrupt) }
	cmd.WaitDelay = 5 * time.Minute

	var out strings.Builder

	cmd.Stdout = &out
	cmd.Stderr = os.Stderr

	err := cmd.Run()

	if s := strings.TrimSpace(out.String()); s != "" {
		log.Printf("%s", s)
	}

	if err != nil {
		return out.String(), fmt.Errorf("%s: %w", name, err)
	}

	return out.String(), nil
}

// installedSafari is this Mac's Safari version.
func installedSafari(ctx context.Context) (string, error) {
	out, err := exec.CommandContext(ctx, "defaults", "read", "/Applications/Safari.app/Contents/Info", "CFBundleShortVersionString").Output()

	return strings.TrimSpace(string(out)), err
}
