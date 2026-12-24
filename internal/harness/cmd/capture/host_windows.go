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
	"sort"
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

	// While a refresh holds the PC's lock, its own cleanup restores its
	// manifest and sibling manifests wait for the next run.
	var rerr error

	if held, herr := refreshLockHeld(ctx); herr != nil {
		rerr = fmt.Errorf("checking the refresh lock: %w", herr)
	} else if !held {
		var restored []string

		restored, rerr = restorePolicyBackups(ctx)

		for _, d := range restored {
			log.Print(d)
		}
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

// activeCaptureDirs are the directories of capture.exe processes running on
// this PC right now, lowercased for path comparison.
func activeCaptureDirs(ctx context.Context) (map[string]bool, error) {
	out, err := browser.PowerShell(ctx, `foreach ($p in @(Get-CimInstance Win32_Process -Filter "Name='capture.exe'" -ErrorAction SilentlyContinue)) {
  if ($p.ExecutablePath) { [Console]::Out.WriteLine($p.ExecutablePath) }
}`)
	if err != nil {
		return nil, err
	}

	dirs := map[string]bool{}

	for line := range strings.SplitSeq(out, "\n") {
		p := strings.TrimSpace(line)
		if p == "" {
			continue
		}

		dirs[strings.ToLower(filepath.Clean(filepath.Dir(p)))] = true
	}

	return dirs, nil
}

// refreshLockHeld reports whether a refresh currently holds this PC's
// refresh lock beside the run directory, so recovery waits for it.
func refreshLockHeld(ctx context.Context) (bool, error) {
	out, err := browser.PowerShell(ctx, `$paths = @((Join-Path (Get-Location) '.refresh.lock'), (Join-Path (Split-Path -Parent (Get-Location)) '.refresh.lock'))
foreach ($p in $paths) {
  if (-not (Test-Path -LiteralPath $p)) { continue }
  try {
    $s = [System.IO.File]::Open($p, [System.IO.FileMode]::Open, [System.IO.FileAccess]::ReadWrite, [System.IO.FileShare]::None)
    $s.Close()
  } catch { [Console]::Out.WriteLine('HELD'); exit 0 }
}
[Console]::Out.WriteLine('FREE')`)
	if err != nil {
		return false, err
	}

	return strings.TrimSpace(out) == "HELD", nil
}

// restorePolicyBackups restores absent browser policy values from
// policy-backup manifests under this run directory and its refresh-*
// siblings, oldest first. It skips a sibling with a capture.exe process
// running under it; the current directory ignores the active capture check
// so `capture -restore-policies` works after a hard kill. Each manifest is
// renamed .restored; forensic .reg exports are never imported.
func restorePolicyBackups(ctx context.Context) ([]string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return nil, err
	}

	current, err := filepath.Abs(filepath.Join(cwd, "policy-backup", "manifest.json"))
	if err != nil {
		return nil, err
	}

	var (
		manifests []string
		seen      = map[string]bool{}
		siblings  = false
	)

	for _, pattern := range []string{
		filepath.Join("policy-backup", "manifest.json"),
		filepath.Join("..", "refresh-*", "policy-backup", "manifest.json"),
	} {
		files, err := filepath.Glob(pattern)
		if err != nil {
			return nil, err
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
			manifests = append(manifests, abs)

			if !strings.EqualFold(abs, current) {
				siblings = true
			}
		}
	}

	if len(manifests) == 0 {
		return nil, nil
	}

	var active map[string]bool

	if siblings {
		if active, err = activeCaptureDirs(ctx); err != nil {
			return nil, fmt.Errorf("listing running captures: %w", err)
		}
	}

	filtered := make([]string, 0, len(manifests))

	for _, m := range manifests {
		if !strings.EqualFold(m, current) {
			runDir := strings.ToLower(filepath.Clean(filepath.Dir(filepath.Dir(m))))
			if active[runDir] {
				continue
			}
		}

		filtered = append(filtered, m)
	}

	manifests = filtered
	if len(manifests) == 0 {
		return nil, nil
	}

	sort.Slice(manifests, func(i, j int) bool {
		di := filepath.Base(filepath.Dir(filepath.Dir(manifests[i])))
		dj := filepath.Base(filepath.Dir(filepath.Dir(manifests[j])))

		return di < dj
	})

	quoted := make([]string, len(manifests))
	for i, m := range manifests {
		quoted[i] = browser.PSQuote(m)
	}

	script := "$restoreFailed = $false\n" + psRestoreManifestFunc + `
foreach ($m in @(` + strings.Join(quoted, ", ") + `)) {
  if (Test-Path -LiteralPath $m) {
    Restore-Manifest $m
  }
}
if ($restoreFailed) { [Console]::Out.WriteLine('RESTORE-FAILED') }
`

	out, err := browser.PowerShell(ctx, script)
	if err != nil {
		return nil, fmt.Errorf("restoring browser policies: %w", err)
	}

	var (
		done  []string
		faild bool
	)

	for line := range strings.SplitSeq(out, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		if line == "RESTORE-FAILED" {
			faild = true

			continue
		}

		done = append(done, line)
	}

	if faild {
		return done, fmt.Errorf("restoring browser policies failed: %s", out)
	}

	return done, nil
}

// restorePoliciesOnly is -restore-policies: restore absent browser policy
// values from manifests here and in sibling refresh-* directories.
func restorePoliciesOnly() error {
	ctx := context.Background()
	if held, err := refreshLockHeld(ctx); err != nil {
		return fmt.Errorf("checking the refresh lock: %w", err)
	} else if held {
		return errors.New("a refresh is running on this PC; wait for it to finish before restoring policy backups")
	}

	done, err := restorePolicyBackups(ctx)
	for _, d := range done {
		log.Print(d)
	}

	return err
}

// psRestoreManifestFunc writes back every manifest entry whose value is
// absent, leaving values the user set since alone, and renames the manifest
// .restored. It sets $script:restoreFailed on failure.
const psRestoreManifestFunc = `function Restore-Manifest([string]$manifestPath) {
  $failed = $false
  try { $m = Get-Content -Raw -LiteralPath $manifestPath -ErrorAction Stop | ConvertFrom-Json -ErrorAction Stop }
  catch { [Console]::Out.WriteLine("reading $manifestPath failed: $($_.Exception.Message)"); $script:restoreFailed = $true; return }
  foreach ($e in @($m.entries)) {
    $key = $null
    $base = $null
    try {
      $hive = if ($e.key.StartsWith('HKLM\')) { [Microsoft.Win32.RegistryHive]::LocalMachine } else { [Microsoft.Win32.RegistryHive]::CurrentUser }
      $sub = $e.key.Substring(5)
      $base = [Microsoft.Win32.RegistryKey]::OpenBaseKey($hive, [Microsoft.Win32.RegistryView]::Default)
      $key = $base.OpenSubKey($sub, $true)
      if ($null -eq $key) { $key = $base.CreateSubKey($sub) }
      if ($null -eq $key) { throw "cannot open key" }
      if ($key.GetValueNames() -contains $e.name) { continue }
      if ($e.kind -eq 'DWord') { $kind = [Microsoft.Win32.RegistryValueKind]::DWord }
      elseif ($e.kind -eq 'QWord') { $kind = [Microsoft.Win32.RegistryValueKind]::QWord }
      elseif ($e.kind -eq 'String') { $kind = [Microsoft.Win32.RegistryValueKind]::String }
      elseif ($e.kind -eq 'ExpandString') { $kind = [Microsoft.Win32.RegistryValueKind]::ExpandString }
      elseif ($e.kind -eq 'MultiString') { $kind = [Microsoft.Win32.RegistryValueKind]::MultiString }
      elseif ($e.kind -eq 'Binary') { $kind = [Microsoft.Win32.RegistryValueKind]::Binary }
      else { throw "unsupported registry value type $($e.kind)" }
      if ($e.kind -eq 'DWord') { $data = [int]$e.data }
      elseif ($e.kind -eq 'QWord') { $data = [long]$e.data }
      elseif ($e.kind -eq 'String') { $data = [string]$e.data }
      elseif ($e.kind -eq 'ExpandString') { $data = [string]$e.data }
      elseif ($e.kind -eq 'MultiString') {
        if ($null -eq $e.data) { $data = [string[]]@() } else { $data = [string[]]@($e.data) }
      }
      elseif ($e.kind -eq 'Binary') { $data = [Convert]::FromBase64String([string]$e.data) }
      else { $data = $e.data }
      $key.SetValue($e.name, $data, $kind)
    }
    catch {
      [Console]::Out.WriteLine("restoring $($e.key)\$($e.name) failed: $($_.Exception.Message)")
      $failed = $true
    }
    finally {
      if ($null -ne $key) { $key.Close() }
      if ($null -ne $base) { $base.Close() }
    }
  }
  if ($failed) { $script:restoreFailed = $true; return }
  Move-Item -LiteralPath $manifestPath -Destination ($manifestPath + '.restored') -Force
  [Console]::Out.WriteLine("restored browser policies from $manifestPath")
}`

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
