package main

import (
	"context"
	"crypto/sha1" //nolint:gosec // a certificate store names a certificate by its SHA-1 thumbprint
	"errors"
	"fmt"
	"log"
	"net/netip"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"strings"

	"github.com/roachadam/mimicry/internal/harness/internal/browser"
	"github.com/roachadam/mimicry/internal/harness/internal/server"
)

// On Windows a capture runs over ssh as an administrator: it trusts the
// capture CA in the machine's Root store for the run (the Chromium browsers trust
// the machine's roots, so they also take HTTP/3 through Alt-Svc; Firefox
// imports them, security.enterprise_roots.enabled) and opens the browser on
// the console user's desktop through scheduled tasks. The Chromium browsers map
// the capture hosts with --host-resolver-rules and Firefox with
// network.dns.localDomains in its throwaway profile, so DNS is never touched.

// windowsHost is what a capture needs of this PC.
type windowsHost struct {
	// user runs the tool, console is logged on at the console ("" for
	// nobody).
	user, console string
	// admin: the tool runs elevated.
	admin bool
	// certutil and schtasks are the tools' paths, "" when absent.
	certutil, schtasks string
	// browsers are the supported browsers installed here (browser.Find).
	browsers []string
}

// checkHost looks at this PC.
func checkHost(ctx context.Context) (windowsHost, error) {
	var h windowsHost

	u, err := user.Current()
	if err != nil {
		return h, err
	}

	h.user = u.Username
	if h.console, err = browser.ConsoleUser(ctx); err != nil {
		return h, fmt.Errorf("finding the console user: %w", err)
	}

	out, err := browser.PowerShell(ctx, `([Security.Principal.WindowsPrincipal][Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)`)
	if err != nil {
		return h, fmt.Errorf("checking for administrator rights: %w", err)
	}

	h.admin = out == "True"
	h.certutil, _ = exec.LookPath("certutil.exe")
	h.schtasks, _ = exec.LookPath("schtasks.exe")

	for _, b := range browser.Find() {
		h.browsers = append(h.browsers, b.Name)
	}

	return h, nil
}

// problems lists, as instructions, what keeps a capture from running here.
func (h windowsHost) problems() []string {
	var p []string
	if !h.admin {
		p = append(p, "the capture tool does not run elevated as an administrator: each run trusts the capture CA in the machine's Root store (certutil -addstore Root) and removes it after; connect over ssh as an administrator (OpenSSH gives administrators an elevated session)")
	}

	switch {
	case h.console == "":
		p = append(p, browser.ErrNoConsoleUser.Error())
	case !strings.EqualFold(h.console, h.user):
		p = append(p, fmt.Sprintf("the console session belongs to %s, not %s: the browser opens on the console user's desktop as that user and must share the run's directory with this tool; log on at the screen as %s", h.console, h.user, h.user))
	}

	if h.certutil == "" {
		p = append(p, "certutil.exe is not on PATH (Windows ships it in System32): it trusts and removes the capture CA")
	}

	if h.schtasks == "" {
		p = append(p, "schtasks.exe is not on PATH (Windows ships it in System32): it opens the browser on the console user's desktop")
	}

	if len(h.browsers) == 0 {
		names := []string{"chrome", "edge", "brave", "firefox"}
		looked := make([]string, 0, 3*len(names))

		for _, name := range names {
			looked = append(looked, browser.Locations(name)...)
		}

		p = append(p, "none of Chrome, Edge, Brave and Firefox is installed: looked for "+strings.Join(looked, ", "))
	}

	return p
}

// prepareHost fails fast if this PC cannot capture, then trusts the capture
// CA in the machine's Root store. The returned function removes it; the run
// calls it however it ends, short of being killed (then -cleanup). With
// caInstalled the CA is already trusted (cmd/refresh trusts it once for its
// parallel captures, and removes it with -cleanup), so neither happens here.
func prepareHost(ctx context.Context, ca *server.CA, caInstalled bool) (func(), error) {
	h, err := checkHost(ctx)
	if err != nil {
		return nil, err
	}

	if p := h.problems(); len(p) > 0 {
		return nil, fmt.Errorf("this PC cannot capture yet:\n  - %s", strings.Join(p, "\n  - "))
	}

	if caInstalled {
		log.Printf("the capture CA is already trusted in the machine's Root store (-ca-installed); leaving it there for the run")

		return func() {}, nil
	}

	thumb, err := addCA(ctx, h.certutil, ca)
	if err != nil {
		return nil, err
	}

	return func() {
		if err := untrust(context.Background(), h.certutil, thumb); err != nil {
			log.Printf("%v; remove it as an administrator:\n  certutil -delstore Root %s\n(or run capture -cleanup)", err, thumb)

			return
		}

		log.Printf("removed the capture CA (SHA-1 %s) from the machine's Root store", thumb)
	}, nil
}

// installCA checks this PC and trusts the capture CA in the machine's Root
// store, leaving it there: -trust-ca, for cmd/refresh to trust it once before
// its parallel captures; capture -cleanup removes it afterwards.
func installCA(ctx context.Context, ca *server.CA) error {
	h, err := checkHost(ctx)
	if err != nil {
		return err
	}

	if p := h.problems(); len(p) > 0 {
		return fmt.Errorf("this PC cannot capture yet:\n  - %s", strings.Join(p, "\n  - "))
	}

	_, err = addCA(ctx, h.certutil, ca)

	return err
}

// addCA trusts ca in the machine's Root store and returns its SHA-1
// thumbprint.
func addCA(ctx context.Context, certutil string, ca *server.CA) (string, error) {
	path, err := filepath.Abs(ca.CertPath)
	if err != nil {
		return "", err
	}

	thumb := fmt.Sprintf("%X", sha1.Sum(ca.Cert.Raw)) //nolint:gosec // the store's name for the certificate

	if out, err := exec.CommandContext(ctx, certutil, "-addstore", "Root", path).CombinedOutput(); err != nil { //nolint:gosec // the CA is ours
		return "", fmt.Errorf("trusting the capture CA: certutil -addstore Root %s: %w: %s", path, err, strings.TrimSpace(string(out)))
	}

	log.Printf("trusted the capture CA %s (SHA-1 %s) in the machine's Root store", path, thumb)

	return thumb, nil
}

// untrust removes the certificate with SHA-1 thumbprint thumb from the
// machine's Root store.
func untrust(ctx context.Context, certutil, thumb string) error {
	if out, err := exec.CommandContext(ctx, certutil, "-delstore", "Root", thumb).CombinedOutput(); err != nil { //nolint:gosec // the CA is ours
		return fmt.Errorf("removing the capture CA (SHA-1 %s) from the machine's Root store: certutil -delstore Root %s: %w: %s", thumb, thumb, err, strings.TrimSpace(string(out)))
	}

	return nil
}

// cleanUp is -cleanup: it removes what a killed run left behind: browser
// processes on profiles under dataDir, the tool's scheduled tasks, and every
// capture CA (found by its subject, whichever directory it came from) in the
// machine's Root store. It does nothing, successfully, when nothing is left.
func cleanUp(dataDir string) error {
	ctx := context.Background()

	restored, rerr := restorePolicyBackups(ctx)
	for _, d := range restored {
		log.Print(d)
	}

	done, err := browser.Cleanup(ctx, dataDir)
	for _, d := range done {
		log.Print(d)
	}

	err = errors.Join(err, rerr)

	dirs, derr := removeClientCertDirs()
	for _, d := range dirs {
		log.Print(d)
	}

	err = errors.Join(err, derr)

	certutil, lookErr := exec.LookPath("certutil.exe")
	if lookErr != nil {
		return errors.Join(err, lookErr)
	}

	out, psErr := browser.PowerShell(ctx, `Get-ChildItem Cert:\LocalMachine\Root | Where-Object {
	$_.GetNameInfo([Security.Cryptography.X509Certificates.X509NameType]::SimpleName, $false) -eq `+browser.PSQuote(server.CACommonName)+`
} | ForEach-Object { $_.Thumbprint }`)
	if psErr != nil {
		return errors.Join(err, fmt.Errorf("listing capture CAs in the machine's Root store: %w", psErr))
	}

	for thumb := range strings.FieldsSeq(out) {
		if uerr := untrust(ctx, certutil, thumb); uerr != nil {
			err = errors.Join(err, uerr)
			continue
		}

		log.Printf("removed a capture CA (SHA-1 %s) from the machine's Root store", thumb)
	}

	return errors.Join(err, removeClientCerts(ctx))
}

// restorePolicyBackups imports the un-restored browser policy .reg exports
// left under this run's directory or its refresh-* siblings by a killed
// refresh run, marking each imported one .restored so it is never imported
// twice.
func restorePolicyBackups(ctx context.Context) ([]string, error) {
	var (
		done []string
		errs []error
		seen = map[string]bool{}
	)

	for _, pattern := range []string{
		filepath.Join("policy-backup", "*.reg"),
		filepath.Join("..", "refresh-*", "policy-backup", "*.reg"),
	} {
		files, err := filepath.Glob(pattern)
		if err != nil {
			errs = append(errs, err)
			continue
		}

		for _, f := range files {
			abs, err := filepath.Abs(f)
			if err != nil {
				abs = f
			}

			if seen[abs] {
				continue
			}

			seen[abs] = true

			if out, err := exec.CommandContext(ctx, "reg.exe", "import", abs).CombinedOutput(); err != nil { //nolint:gosec // our own backup file
				errs = append(errs, fmt.Errorf("restoring browser policies from %s: %w: %s", abs, err, strings.TrimSpace(string(out))))
				continue
			}

			if err := os.Rename(abs, abs+".restored"); err != nil {
				errs = append(errs, fmt.Errorf("marking restored browser policies %s: %w", abs, err))
				continue
			}

			done = append(done, "restored browser policies from "+abs)
		}
	}

	return done, errors.Join(errs...)
}

// startDNSStub starts nothing on Windows: only Safari needs the stub, and
// Chrome, Edge, Brave and Firefox map the capture hosts themselves. Serving a
// device on the network (-listen, for Safari on an iPhone) is for the Mac.
func startDNSStub(_ context.Context, _ netip.Addr, clients netip.Prefix) error {
	if clients.IsValid() {
		return errors.New("-listen serves a device on the network from a Mac; not on Windows")
	}

	return nil
}

// consoleUser is the user logged on at the console, "" when nobody is.
func consoleUser(ctx context.Context) (string, error) {
	return browser.ConsoleUser(ctx)
}

// describeExecutable reports the browser's executable and its product version.
func describeExecutable(ctx context.Context, b *browser.Browser, pb *preflightBrowser) error {
	pb.App = b.Path

	var err error

	pb.Version, err = b.Version(ctx)

	return err
}

// preflightPlatform adds what a Windows capture needs: elevation, a console
// user who runs the tool, certutil, schtasks and Chrome, Edge, Brave or Firefox.
func preflightPlatform(ctx context.Context, r *preflightReport) error {
	h, err := checkHost(ctx)
	if err != nil {
		return err
	}

	r.Platform = "windows"
	r.Admin = h.admin
	r.Certutil = h.certutil
	r.Missing = h.problems()

	return nil
}
