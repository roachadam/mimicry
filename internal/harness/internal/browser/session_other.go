//go:build !windows

package browser

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
)

var macOSApps = map[string]string{
	"chrome":  "/Applications/Google Chrome.app",
	"edge":    "/Applications/Microsoft Edge.app",
	"brave":   "/Applications/Brave Browser.app",
	"firefox": "/Applications/Firefox.app",
	"safari":  "/Applications/Safari.app",
}

var linuxCommands = map[string][]string{
	"chrome": {
		"google-chrome-stable",
		"google-chrome",
	},
	"edge": {
		"microsoft-edge-stable",
		"microsoft-edge",
	},
	"brave": {
		"brave-browser-stable",
		"brave-browser",
	},
	"firefox": {
		"firefox",
	},
}

// Supported reports whether every named browser can be captured on this
// platform: here all of them.
func Supported([]string) error {
	return nil
}

// Find returns the supported browsers installed here, Chrome, Edge, Brave,
// Firefox, then Safari, each from Apps if it names a build of it: on macOS
// a bundle, on Linux its launcher.
func Find() []*Browser {
	var found []*Browser
	for _, name := range []string{"chrome", "edge", "brave", "firefox", "safari"} {
		b := &Browser{
			Name: name,
		}

		app, ok := Apps[name]
		switch {
		case !ok:
			app = macOSApps[name]
		case runtime.GOOS == "linux":
			if _, err := os.Stat(app); err == nil {
				b.Path = app
			}

			app = ""
		}

		if app != "" {
			if _, err := os.Stat(app); err == nil {
				b.App = app
			}
		}

		if b.App == "" && !ok {
			for _, cmd := range linuxCommands[name] {
				if p, err := exec.LookPath(cmd); err == nil {
					b.Path = p
					break
				}
			}
		}

		if b.App == "" && b.Path == "" {
			continue
		}

		switch {
		case chromium(name):
			b.prepare = chromeArgs
			b.warmup = chromeWarmup
			b.binary = b.Path

			if b.App != "" {
				// The executable is named after the application.
				b.binary = filepath.Join(b.App, "Contents", "MacOS", strings.TrimSuffix(filepath.Base(b.App), ".app"))
			}

		case name == "firefox":
			b.prepare = firefoxProfile
		case name == "safari":
			b.Shared = true
		}

		found = append(found, b)
	}

	return found
}

// Version is the installed browser's version as its executable records it,
// which only Windows reads (macOS has the bundle's Info.plist).
func (b *Browser) Version(context.Context) (string, error) {
	return "", fmt.Errorf("%s: no executable version resource here", b.Name)
}

// handTo passes url to the instance running on profile directory dir by
// invoking the browser again on it, with the keychain flags its launch had
// (chromeArgs): this second process opens the keychain before handing the
// URL over, and a build the login keychain does not know (one fetched
// beside the installed browser) would otherwise ask on screen, which over
// ssh fails (errSecInteractionNotAllowed).
func (b *Browser) handTo(ctx context.Context, dir, url string) error {
	cmd := exec.CommandContext(ctx, b.binary, "--user-data-dir="+dir, "--use-mock-keychain", "--password-store=basic", url) //nolint:gosec // the binary is a known browser location; dir is our own

	cmd.Env = browserEnv(b, dir)

	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("handing %s the capture URL: %w: %s", b.Name, err, strings.TrimSpace(string(out)))
	}

	return nil
}

// outputWait is how long a session's Wait reads a browser's output after
// the browser exited (exec.Cmd.WaitDelay): its helper processes keep the
// pipe open for as long as they run.
const outputWait = 500 * time.Millisecond

// start launches b with args on the profile directory dir, which the
// session removes when it closes (and start, if it fails).
func (b *Browser) start(ctx context.Context, dir string, args []string) (*Session, error) {
	var cmd *exec.Cmd
	if b.App != "" {
		// -n: a new instance even if the user's browser is open. -W: open
		// exits when the browser does, so Wait tracks its lifetime.
		cmd = exec.CommandContext(ctx, "open", append([]string{"-n", "-W", "-a", b.App, "--args"}, args...)...) //nolint:gosec // the app is a known browser location
	} else {
		cmd = exec.CommandContext(ctx, b.Path, args...) //nolint:gosec // the path is a known browser location
		cmd.Env = browserEnv(b, dir)
	}

	output := &tailWriter{}
	if b.App == "" {
		// What a browser that exits early said (ErrWarmupExit). Its
		// helper processes inherit the pipe and outlive it: Wait stops
		// reading a moment after it exits rather than waiting for them.
		cmd.Stdout, cmd.Stderr = output, output
		cmd.WaitDelay = outputWait
		// A group of its own, signalled whole (stop, reap): Brave's
		// launcher script on Linux runs the browser without exec, so a
		// signal to the script alone left the browser and its helpers
		// running, one more set per sample, until the display refused
		// new windows.
		cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	}

	if err := cmd.Start(); err != nil {
		_ = os.RemoveAll(dir)
		return nil, fmt.Errorf("starting %s: %w", b.Name, err)
	}

	s := &Session{
		proc:   cmd.Process,
		dir:    dir,
		app:    b.App != "",
		done:   make(chan struct{}),
		output: output,
	}

	go func() {
		_ = cmd.Wait()

		close(s.done)
	}()

	return s, nil
}

// stop signals the browser. A browser started through open(1) is not our
// child, so it is found by its profile directory, which no other process uses.
func (s *Session) stop(kill bool) {
	if s.app {
		signal := "-TERM"
		if kill {
			signal = "-KILL"
		}

		_ = exec.Command("pkill", signal, "-f", s.dir).Run() //nolint:noctx,gosec // must run after the caller's context ends; s.dir is our own temp directory
		if kill {
			_ = s.proc.Kill()
		}

		return
	}

	signal := syscall.SIGINT
	if kill {
		signal = syscall.SIGKILL
	}

	if err := syscall.Kill(-s.proc.Pid, signal); err != nil && !errors.Is(err, syscall.ESRCH) {
		_ = s.proc.Kill()
	}
}

// stopMain asks the browser's main process alone to exit (SIGTERM), which
// shuts its helpers down itself. A browser started through open(1) is
// found by its profile directory; its helpers are the processes with a
// --type= (Chromium) or -contentproc (Firefox) argument.
func (s *Session) stopMain() {
	if !s.app {
		_ = s.proc.Signal(syscall.SIGTERM)

		return
	}

	out, err := exec.Command("pgrep", "-f", s.dir).Output() //nolint:noctx,gosec // must run after the caller's context ends; s.dir is our own temp directory
	if err != nil {
		return
	}

	for pid := range strings.FieldsSeq(string(out)) {
		cmdline, err := exec.Command("ps", "-o", "command=", "-p", pid).Output() //nolint:noctx,gosec // a PID pgrep just listed
		if err != nil || strings.Contains(string(cmdline), "--type=") || strings.Contains(string(cmdline), "-contentproc") {
			continue
		}

		if n, err := strconv.Atoi(pid); err == nil {
			_ = syscall.Kill(n, syscall.SIGTERM)
		}
	}
}

// reap kills what is left of a session's process group once its main
// process exited: helpers that outlived it.
func (s *Session) reap() {
	if !s.app {
		_ = syscall.Kill(-s.proc.Pid, syscall.SIGKILL)
	}
}

// removeProfile removes the stopped browser's profile directory.
func (s *Session) removeProfile() error {
	return os.RemoveAll(s.dir)
}
