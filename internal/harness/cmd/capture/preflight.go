package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"strconv"
	"strings"
	"time"

	"github.com/roachadam/mimicry/internal/harness/internal/browser"
	"github.com/roachadam/mimicry/internal/harness/internal/dnsstub"
	"github.com/roachadam/mimicry/internal/harness/internal/server"
)

// preflightReport is what -preflight prints: what a capture on this Mac (or
// Windows PC) needs, checked the way a capture run checks it. cmd/refresh
// decodes it.
type preflightReport struct {
	// User runs the tool; ConsoleUser owns the login window's session
	// (/dev/console; on Windows the console session's user, "" when nobody
	// is logged on). Browsers opened over ssh show on that session, so
	// they must be the same user.
	User        string             `json:"user"`
	ConsoleUser string             `json:"consoleUser"`
	Browsers    []preflightBrowser `json:"browsers"`
	// CAPath is the capture CA's certificate (created if missing). Safari
	// needs CATrusted, and Chrome processes Alt-Svc only then. On Windows
	// a capture run trusts it for the run only, so it is normally false.
	CAPath    string `json:"caPath"`
	CATrusted bool   `json:"caTrusted"`
	// Resolver says whether /etc/resolver/test sends *.test to the DNS
	// stub (Safari needs it).
	Resolver bool `json:"resolver"`
	// Aioquic is why python3 with aioquic is unavailable (h3-v2 needs
	// it), empty when it is available.
	Aioquic string `json:"aioquic,omitempty"`
	// SafariProxy is how the system sends Safari to the capture proxy
	// (safariProxyConfig): "none", "pac", "manual" or "socks4".
	SafariProxy string `json:"safariProxy"`
	// Platform, Admin, Certutil and Missing are set on Windows and Linux
	// only: Platform is "windows" or "linux"; Admin says the tool runs
	// elevated (Windows); Certutil is certutil's path ("" if absent:
	// Windows' for its Root store, Linux's NSS one for each browser's
	// profile); Missing lists, as instructions, everything that keeps a
	// capture from running here; UnprivilegedPortStart (Linux) is the
	// lowest port a user may bind, which must be 443 at most for a
	// scenario naming https://'s default port (Scenario.DefaultPort);
	// ClientCertPolicies (Linux) are the Chromium browsers (chrome, edge, brave)
	// whose client-certificate policy file (clientcert.LinuxPolicyFiles)
	// holds exactly what this run's scenarios need.
	Platform              string   `json:"platform,omitempty"`
	Admin                 bool     `json:"admin,omitempty"`
	Certutil              string   `json:"certutil,omitempty"`
	Missing               []string `json:"missing,omitempty"`
	UnprivilegedPortStart int      `json:"unprivilegedPortStart,omitempty"`
	ClientCertPolicies    []string `json:"clientCertPolicies,omitempty"`
}

// preflightBrowser is an installed browser.
type preflightBrowser struct {
	Name string `json:"name"`
	// App is the application bundle (Windows: the executable).
	App string `json:"app"`
	// Version is the bundle's CFBundleShortVersionString (Windows: the
	// executable's product version).
	Version string `json:"version"`
	// Unapproved is set when Gatekeeper has not yet approved the app's
	// first launch: its quarantine flags lack 0x40, so opening it shows a
	// dialog nobody at an ssh session can answer.
	Unapproved bool `json:"unapproved,omitempty"`
}

// printPreflight prints the preflight report. The browsers on a paired
// iPhone connected to this Mac (iosDevice: its UDID, or any) are listed by
// their browser.IOSNames with browser.IPhoneVersion: Safari's is the
// iPhone's iOS version, Chrome's its installed app's.
func printPreflight(caDir, iosDevice string) error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	r := preflightReport{
		Resolver: dnsstub.ResolverInstalled(),
	}

	u, err := user.Current()
	if err != nil {
		return err
	}

	r.User = u.Username
	if r.ConsoleUser, err = consoleUser(ctx); err != nil {
		return err
	}

	// -app names a build: a missing path is that flag's error, not a
	// browser that is not installed.
	for _, name := range []string{"chrome", "edge", "brave", "firefox"} {
		if app, ok := browser.Apps[name]; ok {
			if _, err := os.Stat(app); err != nil {
				return fmt.Errorf("-app %s=%s: %w", name, app, err)
			}
		}
	}

	for _, b := range browser.Find() {
		pb := preflightBrowser{
			Name: b.Name,
			App:  b.App,
		}
		if b.App != "" {
			if pb.Version, err = bundleVersion(ctx, b.App); err != nil {
				return fmt.Errorf("%s: %w", b.Name, err)
			}

			pb.Unapproved = quarantined(ctx, b.App)
		} else if err := describeExecutable(ctx, b, &pb); err != nil {
			return fmt.Errorf("%s: %w", b.Name, err)
		}

		r.Browsers = append(r.Browsers, pb)
	}

	for _, name := range browser.IOSNames() {
		if v, err := browser.IPhoneVersion(ctx, name, iosDevice); err == nil {
			r.Browsers = append(r.Browsers, preflightBrowser{
				Name:    name,
				Version: v,
			})
		}
	}

	if caDir == "" {
		if caDir, err = server.DefaultCADir(); err != nil {
			return err
		}
	}

	ca, err := server.LoadOrCreateCA(caDir, server.CADomains, time.Now())
	if err != nil {
		return err
	}

	cert, err := ca.Issue(server.CAHosts, time.Now())
	if err != nil {
		return err
	}

	r.CAPath = ca.CertPath
	r.CATrusted = server.TrustedBySystem(cert, server.CaptureHost)

	if err := server.AioquicAvailable(ctx); err != nil {
		r.Aioquic = err.Error()
	}

	r.SafariProxy = [...]string{
		safariProxyNone:   "none",
		safariProxyPAC:    "pac",
		safariProxyManual: "manual",
		safariProxySOCKS4: "socks4",
	}[safariProxyConfig(ctx)]

	if err := preflightPlatform(ctx, &r); err != nil {
		return err
	}

	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")

	return enc.Encode(r)
}

// bundleVersion reads an app's CFBundleShortVersionString.
func bundleVersion(ctx context.Context, app string) (string, error) {
	out, err := exec.CommandContext(ctx, "defaults", "read", app+"/Contents/Info", "CFBundleShortVersionString").Output() //nolint:gosec // a known browser location
	if err != nil {
		return "", fmt.Errorf("reading %s's version: %w", app, err)
	}

	return strings.TrimSpace(string(out)), nil
}

// quarantined reports whether app carries a quarantine attribute whose
// flags lack 0x40, which Gatekeeper sets once a user approved the first
// launch.
func quarantined(ctx context.Context, app string) bool {
	out, err := exec.CommandContext(ctx, "xattr", "-p", "com.apple.quarantine", app).Output() //nolint:gosec // a known browser location
	if err != nil {
		return false
	}

	flags, _, _ := strings.Cut(strings.TrimSpace(string(out)), ";")
	v, err := strconv.ParseUint(flags, 16, 32)

	return err == nil && v&0x40 == 0
}
