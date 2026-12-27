package main

import (
	"bufio"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode/utf16"

	"github.com/roachadam/mimicry/internal/harness/internal/browser"
)

const (
	platformMacOS   = "macos"
	platformWindows = "windows"
	platformLinux   = "linux"
	platformIOS     = "ios"

	remoteMini    = "mini"
	remoteWindows = "windows"
	remoteLinux   = "linux"
)

// target is a browser the tool refreshes and where it runs.
type target struct {
	// browser is the profile's browser and, unless tool is set, the
	// capture tool's name for it (-browsers).
	browser string
	// tool is the capture tool's name for the browser when it is not
	// browser: one of browser.IOSNames, a browser on an iPhone served from
	// this Mac over the network.
	tool string
	// remote is where it runs over ssh: remoteMini (the second Mac, -mini),
	// remoteWindows (a Windows PC, -windows), remoteLinux (a Linux machine,
	// or a WSL distribution on a Windows PC: -linux, -wsl), or "" for this
	// Mac (and the iPhone it serves).
	remote string
}

// platform is the profile platform of the browser's captures.
func (t target) platform() string {
	switch {
	case t.remote == remoteWindows:
		return platformWindows
	case t.remote == remoteLinux:
		return platformLinux
	case slices.Contains(browser.IOSNames(), t.tool):
		return platformIOS
	}

	return platformMacOS
}

var targets = map[string]target{
	"chrome": {
		browser: "chrome",
		remote:  remoteMini,
	},
	"chrome-windows": {
		browser: "chrome",
		remote:  remoteWindows,
	},
	"firefox": {
		browser: "firefox",
		remote:  remoteMini,
	},
	"firefox-windows": {
		browser: "firefox",
		remote:  remoteWindows,
	},
	"edge": {
		browser: "edge",
		remote:  remoteMini,
	},
	"edge-windows": {
		browser: "edge",
		remote:  remoteWindows,
	},
	"edge-linux": {
		browser: "edge",
		remote:  remoteLinux,
	},
	"brave": {
		browser: "brave",
		remote:  remoteMini,
	},
	"brave-windows": {
		browser: "brave",
		remote:  remoteWindows,
	},
	"chrome-linux": {
		browser: "chrome",
		remote:  remoteLinux,
	},
	"firefox-linux": {
		browser: "firefox",
		remote:  remoteLinux,
	},
	"brave-linux": {
		browser: "brave",
		remote:  remoteLinux,
	},
	"safari": {
		browser: "safari",
	},
	"safari-mini": {
		browser: "safari",
		remote:  remoteMini,
	},
	"safari-ios": {
		browser: "safari",
		tool:    browser.IOSSafariName,
	},
	"chrome-ios": {
		browser: "chrome",
		tool:    browser.IOSChromeName,
	},
	"firefox-ios": {
		browser: "firefox",
		tool:    browser.IOSFirefoxName,
	},
}

// machine is where a browser runs: this Mac, or a host reached over ssh,
// where the tool's binaries and outputs live in dir under the home
// directory.
type machine struct {
	// host is the ssh host; "" for this Mac.
	host string
	// dir is the working directory: absolute here, relative to the home
	// directory (%USERPROFILE% on Windows) on host.
	dir string
	// windows is a Windows PC: its ssh shell is PowerShell, the tool's
	// binaries are windows/amd64 .exe files.
	windows bool
	// linux is a Linux machine: the tool's binaries are linux/amd64. With
	// wsl, it is that WSL distribution on host, a Windows PC, each command
	// run in it as wslUser through wsl.exe (wslLine).
	linux   bool
	wsl     string
	wslUser string
	// iphone is the iPhone this Mac serves over the network: the capture
	// tool runs here and opens each URL in the phone's browser through
	// devicectl over USB. iosDevice is its UDID (-ios-device), "" for the
	// one there.
	iphone    bool
	iosDevice string
	// apps are the builds the capture tool runs on m instead of the
	// installed browsers, by browser: those fetched for the run's plans
	// on m (plan.App) and -app's (refreshRun.Apps).
	apps map[string]string
}

func (m *machine) String() string {
	switch {
	case m.iphone:
		return "the iPhone"
	case m.host == "":
		return "this Mac"
	case m.wsl != "":
		return m.host + " (WSL " + m.wsl + ")"
	}

	return m.host
}

// goos is the GOOS of the tool's binaries for m.
func (m *machine) goos() string {
	switch {
	case m.windows:
		return "windows"
	case m.linux:
		return "linux"
	}

	return "darwin"
}

// role names m in a report, which is committed: by what it is, never by
// its ssh alias, which is the maintainer's own name for the machine.
func (m *machine) role() string {
	switch {
	case m.iphone:
		return "the iPhone, served from this Mac"
	case m.host == "":
		return "this Mac"
	case m.windows:
		return "the Windows PC"
	case m.wsl != "":
		return "the Linux machine (WSL2 on the Windows PC)"
	case m.linux:
		return "the Linux machine"
	default:
		return "the second Mac"
	}
}

var sshOptions = []string{
	"-o", "BatchMode=yes",
	"-o", "ConnectTimeout=15",
	"-o", "ServerAliveInterval=30",
}

// ssh runs the shell command line on host.
func ssh(ctx context.Context, host, line string) *exec.Cmd {
	return exec.CommandContext(ctx, "ssh", append(slices.Clone(sshOptions), host, line)...) //nolint:gosec // the host is the tool's flag
}

// sh runs the POSIX shell command line on m, a remote host that is not
// Windows: in its WSL distribution, if it has one.
func (m *machine) sh(ctx context.Context, line string) *exec.Cmd {
	if m.wsl != "" {
		line = wslLine(m.wsl, m.wslUser, line)
	}

	return ssh(ctx, m.host, line)
}

// wslLine is the command line a Windows host's ssh shell (PowerShell or
// cmd) runs to run line in WSL distribution distro as user (the
// distribution's default user if ""), from that user's home directory.
// line goes base64-encoded, so neither shell between sees anything in it
// to quote, and standard input and output stay the command's own (a tar
// stream passes through intact). It needs bash 4 or later in the
// distribution (3.2 cannot source a process substitution): every current
// one has it.
func wslLine(distro, user, line string) string {
	as := ""
	if user != "" {
		as = " -u " + user
	}

	return "wsl.exe -d " + distro + as + " --cd ~ -- bash -c \"source <(echo " + base64.StdEncoding.EncodeToString([]byte(line)) + " | base64 -d)\""
}

// powershell runs the PowerShell script on a Windows host, whatever its
// ssh shell: encoded, so nothing in it needs quoting for the shell between.
// Script errors stop it with exit status 1; native commands' output is
// read and written as UTF-8.
func powershell(ctx context.Context, host, script string) *exec.Cmd {
	script = "$ErrorActionPreference = 'Stop'; $ProgressPreference = 'SilentlyContinue'; " +
		"try { [Console]::OutputEncoding = New-Object System.Text.UTF8Encoding $false } catch {}\n" + script

	units := utf16.Encode([]rune(script))
	b := make([]byte, 2*len(units))

	for i, u := range units {
		b[2*i] = byte(u)
		b[2*i+1] = byte(u >> 8)
	}

	return ssh(ctx, host, "powershell -NoProfile -NonInteractive -InputFormat None -EncodedCommand "+base64.StdEncoding.EncodeToString(b))
}

// psQuote quotes s as a PowerShell string literal.
func psQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "''") + "'"
}

// psDir sets $d to m.dir's full path on a Windows host.
func (m *machine) psDir() string {
	return "$d = [System.IO.Path]::GetFullPath((Join-Path $env:USERPROFILE " + psQuote(m.dir) + "))\n"
}

// psExit exits with the last native command's status, 1 if none ran.
const psExit = "\nif ($null -eq $LASTEXITCODE) { exit 1 }\nexit $LASTEXITCODE"

// psRun is the script running name with args in m.dir on a Windows host;
// merged sends the command's standard error to its standard output, as
// plain lines.
func (m *machine) psRun(name string, args []string, merged bool) string {
	words := make([]string, 0, 2+len(args))

	words = append(words, "&", psQuote(name))

	for _, a := range args {
		words = append(words, psQuote(a))
	}

	line := strings.Join(words, " ")
	if merged {
		line += ` 2>&1 | ForEach-Object { "$_" }`
	}

	// Native commands' standard error must not stop the script.
	return m.psDir() + "Set-Location -LiteralPath $d\n$ErrorActionPreference = 'Continue'\n" + line + psExit
}

// command runs name (a path in m.dir for the tool's own binaries) with args
// in m.dir.
func (m *machine) command(ctx context.Context, name string, args ...string) *exec.Cmd {
	if m.host == "" {
		cmd := exec.CommandContext(ctx, name, args...) //nolint:gosec // the tool's own binaries and fixed commands

		cmd.Dir = m.dir

		return cmd
	}

	if m.windows {
		return powershell(ctx, m.host, m.psRun(name, args, false))
	}

	words := make([]string, 0, 1+len(args))

	// By its full path, which names the run's directory: stream finds what
	// a cancelled run left there by it, since the end of the ssh connection
	// does not end the command.
	if file, ok := strings.CutPrefix(name, "./"); ok {
		words = append(words, `"$PWD"/`+shellQuote(file))
	} else {
		words = append(words, shellQuote(name))
	}

	for _, a := range args {
		words = append(words, shellQuote(a))
	}

	return m.sh(ctx, "cd "+shellQuote(m.dir)+" && "+strings.Join(words, " "))
}

// output runs name with args on m and returns its standard output.
func (m *machine) output(ctx context.Context, name string, args ...string) ([]byte, error) {
	cmd := m.command(ctx, name, args...)

	var stderr strings.Builder

	cmd.Stderr = &stderr

	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("%s on %s: %w: %s", name, m, err, strings.TrimSpace(stderr.String()))
	}

	return out, nil
}

// readFile returns the file name (m.path) on m.
func (m *machine) readFile(ctx context.Context, name string) ([]byte, error) {
	if !m.windows {
		return m.output(ctx, "cat", name)
	}

	// Base64, since PowerShell passes text only.
	cmd := powershell(ctx, m.host, m.psDir()+"[Convert]::ToBase64String([System.IO.File]::ReadAllBytes((Join-Path $d "+psQuote(name)+")))")

	var stderr strings.Builder

	cmd.Stderr = &stderr

	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("reading %s on %s: %w: %s", name, m, err, strings.TrimSpace(stderr.String()))
	}

	data, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(out)))
	if err != nil {
		return nil, fmt.Errorf("reading %s on %s: %w", name, m, err)
	}

	return data, nil
}

// stream runs name with args on m, logging every line it prints prefixed
// with prefix and appending it to logFile. Interrupted, it also stops what
// it started on a remote host, which ssh without a terminal leaves running.
// For the iPhone it reads this tool's standard input: the capture tool
// waits there for Enter once someone has changed the phone's proxy.
func (m *machine) stream(ctx context.Context, prefix, logFile, name string, args ...string) error {
	// On Windows, standard error joins the output as plain lines.
	var cmd *exec.Cmd
	if m.windows {
		cmd = powershell(ctx, m.host, m.psRun(name, args, true))
	} else {
		cmd = m.command(ctx, name, args...)
	}

	if m.iphone {
		cmd.Stdin = os.Stdin
	}

	return m.streamCmd(ctx, prefix, logFile, name, cmd)
}

// streamCmd runs cmd for stream.
func (m *machine) streamCmd(ctx context.Context, prefix, logFile, name string, cmd *exec.Cmd) error {
	f, err := os.OpenFile(logFile, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}

	defer func() {
		_ = f.Close()
	}()

	pr, pw := io.Pipe()

	cmd.Stdout = pw
	cmd.Stderr = pw

	var wg sync.WaitGroup
	wg.Go(func() {
		sc := bufio.NewScanner(pr)
		sc.Buffer(make([]byte, 0, 64<<10), 1<<20)

		for sc.Scan() {
			log.Printf("[%s] %s", prefix, sc.Text())

			_, _ = fmt.Fprintln(f, sc.Text())
		}

		if err := sc.Err(); err != nil {
			log.Printf("[%s] reading output: %v", prefix, err)
		}

		_, _ = io.Copy(io.Discard, pr)
	})

	err = cmd.Run()
	_ = pw.Close()

	wg.Wait()

	if err != nil && ctx.Err() != nil && m.host != "" {
		if m.windows {
			_ = powershell(context.WithoutCancel(ctx), m.host, m.psDir()+psStopUnder).Run()
		} else {
			_ = m.sh(context.WithoutCancel(ctx), "pkill -f "+shellQuote(m.dir+"/")).Run()
		}
	}

	if err != nil {
		return fmt.Errorf("%s on %s: %w", name, m, err)
	}

	return nil
}

// psStopUnder stops every process on a Windows host run from $d or naming
// it on its command line (the browser's profile directory is in it).
const psStopUnder = `Get-CimInstance Win32_Process | Where-Object {
  ($_.ExecutablePath -and $_.ExecutablePath.StartsWith($d, [System.StringComparison]::OrdinalIgnoreCase)) -or
  ($_.CommandLine -and $_.CommandLine.IndexOf($d, [System.StringComparison]::OrdinalIgnoreCase) -ge 0)
} | ForEach-Object {
  "stopping $($_.Name) ($($_.ProcessId))"
  Stop-Process -Id $_.ProcessId -Force -ErrorAction SilentlyContinue
}
`

// put copies the local files into m.dir on a remote host: by scp, or, into
// a WSL distribution, which scp cannot reach, as a tar stream.
func (m *machine) put(ctx context.Context, files ...string) error {
	if m.host == "" {
		return nil
	}

	if m.wsl != "" {
		return m.putTar(ctx, files)
	}

	mkdir := ssh(ctx, m.host, "mkdir -p "+shellQuote(m.dir))
	if m.windows {
		mkdir = powershell(ctx, m.host, m.psDir()+"New-Item -ItemType Directory -Force -Path $d | Out-Null")
	}

	if out, err := mkdir.CombinedOutput(); err != nil {
		return fmt.Errorf("creating %s on %s: %w: %s", m.dir, m, err, out)
	}

	args := append(slices.Clone(sshOptions), "-q", "-r")

	args = append(args, files...)
	args = append(args, m.host+":"+m.dir+"/")

	if out, err := exec.CommandContext(ctx, "scp", args...).CombinedOutput(); err != nil { //nolint:gosec // the tool's own files and host
		return fmt.Errorf("copying to %s: %w: %s", m, err, out)
	}

	return nil
}

// putTar is put through tar: the files, each by its base name, unpacked
// into m.dir.
func (m *machine) putTar(ctx context.Context, files []string) error {
	// No macOS metadata: Linux's tar would warn of its extended headers.
	args := make([]string, 0, 4+3*len(files))

	args = append(args, "--no-mac-metadata", "--no-xattrs", "-cf", "-")
	for _, f := range files {
		args = append(args, "-C", filepath.Dir(f), filepath.Base(f))
	}

	src := exec.CommandContext(ctx, "tar", args...) //nolint:gosec // the tool's own files

	src.Env = append(os.Environ(), "COPYFILE_DISABLE=1")

	dst := m.sh(ctx, "mkdir -p "+shellQuote(m.dir)+" && tar -C "+shellQuote(m.dir)+" -xf -")

	var srcErr, dstOut strings.Builder

	src.Stderr = &srcErr
	dst.Stdout = &dstOut
	dst.Stderr = &dstOut

	packErr, copyErr := pipe(src, dst)
	if copyErr != nil {
		return fmt.Errorf("copying to %s: %w: %s", m, copyErr, dstOut.String())
	}

	if packErr != nil {
		return fmt.Errorf("packing for %s: %w: %s", m, packErr, srcErr.String())
	}

	return nil
}

// pipe runs src with its standard output piped into dst's standard input
// and waits for both, returning each one's error. Only the two commands
// hold the pipe's ends, so when dst exits early (ssh losing the host),
// src's next write fails (EPIPE) instead of blocking on a full pipe.
func pipe(src, dst *exec.Cmd) (srcErr, dstErr error) {
	r, w, err := os.Pipe()
	if err != nil {
		return err, nil
	}

	src.Stdout = w
	dst.Stdin = r

	err = src.Start()
	_ = w.Close()

	if err != nil {
		_ = r.Close()
		return err, nil
	}

	dstErr = dst.Start()
	_ = r.Close()

	if dstErr == nil {
		dstErr = dst.Wait()
	}

	return src.Wait(), dstErr
}

// fetch copies the directory remote (in m.dir) of a remote host into
// local, through tar, so an empty directory is no error. Here, remote is
// local already.
func (m *machine) fetch(ctx context.Context, remote, local string) error {
	if err := os.MkdirAll(local, 0o750); err != nil {
		return err
	}

	if m.host == "" {
		return nil
	}

	if m.windows {
		return m.fetchWindows(ctx, remote, local)
	}

	src := m.command(ctx, "tar", "-C", remote, "-cf", "-", ".")
	dst := exec.CommandContext(ctx, "tar", "-C", local, "-xf", "-") //nolint:gosec // the tool's own staging directory

	var srcErr, dstErr strings.Builder

	src.Stderr = &srcErr
	dst.Stderr = &dstErr

	packErr, unpackErr := pipe(src, dst)
	if unpackErr != nil {
		return fmt.Errorf("unpacking %s from %s: %w: %s", remote, m, unpackErr, dstErr.String())
	}

	if packErr != nil {
		return fmt.Errorf("packing %s on %s: %w: %s", remote, m, packErr, srcErr.String())
	}

	return nil
}

// fetchWindows is fetch from a Windows host: PowerShell passes text only,
// so Windows' tar writes an archive file in m.dir that scp copies here.
func (m *machine) fetchWindows(ctx context.Context, remote, local string) error {
	archive := remote + ".tar"

	pack := powershell(ctx, m.host, m.psDir()+"Set-Location -LiteralPath $d\n$ErrorActionPreference = 'Continue'\n"+
		`& (Join-Path $env:SystemRoot 'System32\tar.exe') -C `+psQuote(remote)+" -cf (Join-Path $d "+psQuote(archive)+`) . 2>&1 | ForEach-Object { "$_" }`+psExit)
	if out, err := pack.CombinedOutput(); err != nil {
		return fmt.Errorf("packing %s on %s: %w: %s", remote, m, err, out)
	}

	tmp, err := os.CreateTemp("", "refresh-*.tar")
	if err != nil {
		return err
	}

	_ = tmp.Close()

	defer func() {
		_ = os.Remove(tmp.Name())
	}()

	args := append(slices.Clone(sshOptions), "-q", m.host+":"+m.dir+"/"+archive, tmp.Name())
	if out, err := exec.CommandContext(ctx, "scp", args...).CombinedOutput(); err != nil { //nolint:gosec // the tool's own files and host
		return fmt.Errorf("copying %s from %s: %w: %s", archive, m, err, out)
	}

	if out, err := exec.CommandContext(ctx, "tar", "-C", local, "-xf", tmp.Name()).CombinedOutput(); err != nil { //nolint:gosec // the tool's own staging directory
		return fmt.Errorf("unpacking %s from %s: %w: %s", remote, m, err, out)
	}

	return nil
}

// policyKeys are the Windows registry policy keys whose values refresh sets
// aside before capturing and restores in cleanWindows, even after an
// interrupt. backup is the forensic reg export kept under policy-backup in
// m.dir; it is never imported automatically. Every value under these keys,
// and under any subkey of them, is recorded in the manifest and removed:
// Chromium browsers apply any machine policy, and a single unrelated value
// can turn secure DNS off for the ech scenario.
var policyKeys = []struct{ name, backup string }{
	{`HKLM\SOFTWARE\Policies\Google\Chrome`, "chrome-hklm.reg"},
	{`HKCU\SOFTWARE\Policies\Google\Chrome`, "chrome-hkcu.reg"},
	{`HKLM\SOFTWARE\Policies\Microsoft\Edge`, "edge-hklm.reg"},
	{`HKCU\SOFTWARE\Policies\Microsoft\Edge`, "edge-hkcu.reg"},
	{`HKLM\SOFTWARE\Policies\BraveSoftware\Brave`, "brave-hklm.reg"},
	{`HKCU\SOFTWARE\Policies\BraveSoftware\Brave`, "brave-hkcu.reg"},
}

// policyBackup is where setAsidePolicies keeps its manifest and forensic
// reg exports, in m.dir.
const policyBackup = "policy-backup"

// psRestoreManifestFunc is the PowerShell function that writes back every
// manifest entry whose value is absent, leaving values the user set since
// alone, and renames the manifest .restored. It sets $script:restoreFailed
// on failure. Messages go straight to standard output, never the pipeline.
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

// policySibling is a sibling run directory holding an un-restored policy
// manifest.
type policySibling struct {
	Dir string `json:"dir"`
}

// recoverPolicies restores un-restored policy manifests left in sibling
// refresh-* directories by an earlier run that was hard-killed, SIGHUPed or
// crashed before cleanWindows could restore them. It runs under the PC's
// refresh lock, so no other refresh is live; it processes manifests oldest
// first and never overwrites a value the user set since.
func (m *machine) recoverPolicies(ctx context.Context) error {
	if !m.windows {
		return nil
	}

	query := m.psDir() + `$ErrorActionPreference = 'Continue'
$root = Split-Path -Parent $d
$out = @()
if (Test-Path -LiteralPath $root) {
  foreach ($dir in @(Get-ChildItem -LiteralPath $root -Directory -Filter 'refresh-*' | Sort-Object Name)) {
    if ($dir.Name -eq (Split-Path -Leaf $d)) { continue }
    $manifest = Join-Path $dir.FullName ` + psQuote(policyBackup+`\manifest.json`) + `
    if (-not (Test-Path -LiteralPath $manifest)) { continue }
    $out += @{ dir = $dir.Name }
  }
}
ConvertTo-Json -InputObject @($out) -Compress`

	cmd := powershell(ctx, m.host, query)

	var stderr strings.Builder

	cmd.Stderr = &stderr

	out, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("looking for browser policy backups on %s: %w: %s", m, err, strings.TrimSpace(stderr.String()))
	}

	text := strings.TrimSpace(string(out))

	var siblings []policySibling

	if text != "" {
		if err := json.Unmarshal([]byte(text), &siblings); err != nil {
			return fmt.Errorf("reading browser policy backup list on %s: %w: %s", m, err, text)
		}
	}

	var dirs []string
	for _, s := range siblings {
		dirs = append(dirs, s.Dir)
	}

	slices.Sort(dirs)

	if len(dirs) == 0 {
		return nil
	}

	var script strings.Builder
	script.WriteString(m.psDir())
	script.WriteString("$ErrorActionPreference = 'Continue'\n$restoreFailed = $false\n")
	script.WriteString(psRestoreManifestFunc)
	script.WriteString("\n$root = Split-Path -Parent $d\n")

	quoted := make([]string, len(dirs))
	for i, dir := range dirs {
		quoted[i] = psQuote(dir)
	}

	fmt.Fprintf(&script, "foreach ($dir in @(%s)) {\n", strings.Join(quoted, ", "))
	fmt.Fprintf(&script, "  $runDir = Join-Path $root $dir\n")
	fmt.Fprintf(&script, "  $manifest = Join-Path $runDir %s\n", psQuote(policyBackup+`\manifest.json`))
	script.WriteString("  if (Test-Path -LiteralPath $manifest) { Restore-Manifest $manifest }\n")
	script.WriteString("}\nif ($restoreFailed) { exit 1 }\n")

	out, err = powershell(ctx, m.host, script.String()).CombinedOutput()
	if s := strings.TrimSpace(string(out)); s != "" {
		for line := range strings.SplitSeq(s, "\n") {
			log.Printf("%s: %s", m, strings.TrimSpace(line))
		}
	}

	if err != nil {
		return fmt.Errorf("restoring browser policies left on %s: %w: %s", m, err, strings.TrimSpace(string(out)))
	}

	return nil
}

// lockRefreshScript is the PowerShell that holds a Windows PC's refresh
// lock. The lock file names the owner run directory ($d), is opened for
// read/write sharing read only so this run can verify ownership, and a
// second run's open fails with BUSY. The keeper exits when its stdin sends
// EOF (this run's release, or its ssh connection closing when it is killed),
// when the owner-scoped heartbeat file disappears (release), or after two
// minutes without a heartbeat (a crashed run whose ssh connection lingers).
func (m *machine) lockRefreshScript(ownerMeta string) string {
	return m.psDir() + fmt.Sprintf("$ownerMeta = %s\n", psQuote(ownerMeta)) + `$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $d
$lock = Join-Path $root '.refresh.lock'
$beat = Join-Path $root ('.refresh-heartbeat-' + (Split-Path -Leaf $d))
try {
  New-Item -ItemType Directory -Force -Path $root | Out-Null
  $stream = [System.IO.File]::Open($lock, [System.IO.FileMode]::OpenOrCreate, [System.IO.FileAccess]::ReadWrite, [System.IO.FileShare]::Read)
} catch {
  $age = -1
  try {
    $s = [System.IO.File]::Open($lock, [System.IO.FileMode]::Open, [System.IO.FileAccess]::Read, [System.IO.FileShare]::ReadWrite)
    $r = New-Object System.IO.StreamReader($s)
    $owner = $r.ReadToEnd().Trim()
    $r.Close(); $s.Close()
    $parts = $owner -split '\|', 2
    $runDir = $parts[0]
    $meta = ''
    if ($parts.Length -gt 1) { $meta = $parts[1] }
    if ($runDir) {
      $ob = Join-Path $root ('.refresh-heartbeat-' + (Split-Path -Leaf $runDir))
      if (Test-Path -LiteralPath $ob) { $age = ((Get-Date).ToUniversalTime() - [System.IO.File]::GetLastWriteTimeUtc($ob)).TotalSeconds }
    }
  } catch { }
  [Console]::Out.WriteLine("BUSY age=$age owner=$meta beat=$(Split-Path -Leaf $runDir) another refresh holds the lock $lock")
  [Console]::Out.Flush()
  exit 3
}
try {
  $bytes = ([System.Text.UTF8Encoding]::new($false)).GetBytes($d + '|' + $ownerMeta)
  $stream.SetLength(0)
  $stream.Write($bytes, 0, $bytes.Length)
  $stream.Flush($true)
  [System.IO.File]::WriteAllText($beat, (Get-Date).ToUniversalTime().ToString('o'))
  [Console]::Out.WriteLine("LOCKED")
  [Console]::Out.Flush()
  $in = [Console]::OpenStandardInput()
  $buf = New-Object byte[] 64
  $task = $in.ReadAsync($buf, 0, $buf.Length)
  while ($true) {
    if ($task.Wait(1000)) {
      $n = $task.Result
      if ($n -le 0) { break }
      $task = $in.ReadAsync($buf, 0, $buf.Length)
    }
    if (-not (Test-Path -LiteralPath $beat)) { break }
    $age = ((Get-Date).ToUniversalTime() - [System.IO.File]::GetLastWriteTimeUtc($beat)).TotalSeconds
    if ($age -gt 120) { break }
  }
} finally {
  $stream.Close()
}
`
}

// heartbeatScript keeps this run's owner-scoped lock heartbeat fresh.
func (m *machine) heartbeatScript() string {
	return m.psDir() + `[System.IO.File]::WriteAllText((Join-Path (Split-Path -Parent $d) ('.refresh-heartbeat-' + (Split-Path -Leaf $d))), (Get-Date).ToUniversalTime().ToString('o'))`
}

// releaseHeartbeatScript removes only this run's owner-scoped heartbeat.
func (m *machine) releaseHeartbeatScript() string {
	return m.psDir() + `Remove-Item -LiteralPath (Join-Path (Split-Path -Parent $d) ('.refresh-heartbeat-' + (Split-Path -Leaf $d))) -Force -ErrorAction SilentlyContinue`
}

// removeHeartbeatScript removes a dead run's owner-scoped heartbeat file,
// named by beat (its run directory leaf), so its keeper releases the lock.
func (m *machine) removeHeartbeatScript(beat string) string {
	return m.psDir() + "Remove-Item -LiteralPath (Join-Path (Split-Path -Parent $d) " + psQuote(".refresh-heartbeat-"+beat) + ") -Force -ErrorAction SilentlyContinue\n"
}

// lockVerifyScript reports whether the Windows PC's lock file still names
// m.dir (MINE), names another run (OTHER ...), is missing, or is unreadable.
func (m *machine) lockVerifyScript() string {
	return m.psDir() + `$ErrorActionPreference = 'Stop'
$lock = Join-Path (Split-Path -Parent $d) '.refresh.lock'
if (-not (Test-Path -LiteralPath $lock)) { [Console]::Out.Write('MISSING'); exit 0 }
try {
  $s = [System.IO.File]::Open($lock, [System.IO.FileMode]::Open, [System.IO.FileAccess]::Read, [System.IO.FileShare]::ReadWrite)
  $r = New-Object System.IO.StreamReader($s)
  $t = ($r.ReadToEnd().Trim() -split '\|', 2)[0]
  $r.Close(); $s.Close()
  if ($t -eq $d) { [Console]::Out.Write('MINE') } else { [Console]::Out.Write('OTHER ' + $t) }
} catch {
  [Console]::Out.Write('UNREADABLE ' + $_.Exception.Message)
}
`
}

// machineLock is one Windows PC's held refresh lock.
type machineLock struct {
	m      *machine
	cmd    *exec.Cmd
	stdin  io.WriteCloser
	done   chan struct{}
	lost   chan struct{}
	hbStop chan struct{}
	hbDone chan struct{}

	mu         sync.Mutex
	waitErr    error
	released   bool
	releaseErr error
	once       sync.Once
}

// verify checks that the keeper is still alive and the lock file still
// names this run.
func (l *machineLock) verify(ctx context.Context) error {
	l.mu.Lock()

	released := l.released

	l.mu.Unlock()

	if !released {
		select {
		case <-l.done:
			return fmt.Errorf("the refresh lock keeper on %s exited unexpectedly: %w", l.m, l.waitError())
		default:
		}
	}

	cmd := powershell(ctx, l.m.host, l.m.lockVerifyScript())

	var stderr strings.Builder

	cmd.Stderr = &stderr

	out, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("verifying the refresh lock on %s: %w: %s", l.m, err, strings.TrimSpace(stderr.String()))
	}

	if s := strings.TrimSpace(string(out)); s != "MINE" {
		return fmt.Errorf("the refresh lock on %s is no longer held by this run (%s)", l.m, s)
	}

	return nil
}

func (l *machineLock) waitError() error {
	l.mu.Lock()
	defer l.mu.Unlock()

	return l.waitErr
}

// release verifies ownership, closes the keeper's stdin so it exits, and
// waits for it; if the lock no longer names this run, it still stops this
// run's own keeper but returns the ownership error.
func (l *machineLock) release(ctx context.Context) error {
	l.once.Do(func() {
		close(l.hbStop)
		<-l.hbDone

		vctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 15*time.Second)

		verr := l.verify(vctx)

		cancel()

		l.mu.Lock()

		l.released = true
		l.releaseErr = verr

		l.mu.Unlock()

		if l.stdin != nil {
			_ = l.stdin.Close()
		}

		relCtx, relCancel := context.WithTimeout(context.WithoutCancel(ctx), 15*time.Second)

		_ = powershell(relCtx, l.m.host, l.m.releaseHeartbeatScript()).Run()

		relCancel()

		select {
		case <-l.done:
		case <-time.After(15 * time.Second):
			if l.cmd != nil && l.cmd.Process != nil {
				_ = l.cmd.Process.Kill()
			}

			<-l.done
		}
	})

	l.mu.Lock()
	defer l.mu.Unlock()

	return l.releaseErr
}

// lockReader turns the first line written by lockRefreshScript into a
// channel, without blocking on a pipe a later Wait closes.
type lockReader struct {
	mu   sync.Mutex
	buf  strings.Builder
	ch   chan string
	once sync.Once
}

func (w *lockReader) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	w.buf.Write(p)

	text := w.buf.String()

	if i := strings.IndexByte(text, '\n'); i >= 0 {
		w.once.Do(func() { w.ch <- strings.TrimSpace(text[:i]) })
	}

	return len(p), nil
}

// lockBusy reports whether a keeper line says another run holds the lock,
// the reason, and the owner heartbeat's age when the keeper provided it.
func lockField(busy, key string) string {
	for field := range strings.FieldsSeq(busy) {
		if v, ok := strings.CutPrefix(field, key+"="); ok {
			return v
		}
	}

	return ""
}

func lockBusy(line string) (msg string, age float64, hasAge, ok bool) {
	msg, ok = strings.CutPrefix(strings.TrimSpace(line), "BUSY")
	if !ok {
		return "", 0, false, false
	}

	msg = strings.TrimSpace(msg)
	for field := range strings.FieldsSeq(msg) {
		v, isAge := strings.CutPrefix(field, "age=")
		if !isAge {
			continue
		}

		if a, err := strconv.ParseFloat(v, 64); err == nil {
			return msg, a, true, true
		}
	}

	return msg, 0, false, true
}

// shellIsPowerShell reports whether m's ssh shell is PowerShell, so the
// lock keeper can run in it directly and see stdin EOF when the connection
// closes.
func (m *machine) shellIsPowerShell(ctx context.Context) (bool, error) {
	out, err := ssh(ctx, m.host, "$PSVersionTable.PSVersion.Major").Output()
	if err != nil {
		if _, ok := errors.AsType[*exec.ExitError](err); ok {
			return false, nil
		}

		return false, fmt.Errorf("probing the ssh shell on %s: %w", m, err)
	}

	s := strings.TrimSpace(string(out))

	return s != "" && s[0] >= '0' && s[0] <= '9', nil
}

// lockRefresh takes m's exclusive refresh lock and returns it. A busy lock
// is retried: a dead local owner's heartbeat is removed so its keeper
// releases, a live owner is reported once its heartbeat refreshes, and a
// remote dead owner's keeper releases after its stale timeout.
func (m *machine) lockRefresh(ctx context.Context) (*machineLock, error) {
	if !m.windows {
		return &machineLock{m: m}, nil
	}

	direct, err := m.shellIsPowerShell(ctx)
	if err != nil {
		return nil, err
	}

	host, _ := os.Hostname()
	ownerMeta := host + ":" + strconv.Itoa(os.Getpid())

	deadline := time.Now().Add(130 * time.Second)
	start := time.Now()

	var (
		lastAge float64
		haveAge bool
		removed = map[string]bool{}
	)

	busyErr := func(busy string) error {
		return fmt.Errorf("another refresh is running on %s (%s); wait for it to finish", m, busy)
	}

	for {
		lock, busy, err := m.lockRefreshOnce(ctx, direct, ownerMeta)
		if err != nil {
			return nil, err
		}

		if lock != nil {
			return lock, nil
		}

		age, hasAge := lockBusyAge(busy)
		if owner := lockField(busy, "owner"); owner != "" && owner != ownerMeta {
			if oldHost, pidText, ok := strings.Cut(owner, ":"); ok && oldHost == host {
				if pid, err := strconv.Atoi(pidText); err == nil {
					if proc, perr := os.FindProcess(pid); perr == nil && proc.Signal(syscall.Signal(0)) != nil {
						if beat := lockField(busy, "beat"); beat != "" && !removed[beat] {
							removed[beat] = true

							rmCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)

							_ = powershell(rmCtx, m.host, m.removeHeartbeatScript(beat)).Run()

							cancel()
						}
					}
				}
			}
		}

		if hasAge && age >= 0 {
			if haveAge && age < lastAge-1 {
				return nil, busyErr(busy)
			}

			if time.Since(start) > 25*time.Second && age < 20 {
				return nil, busyErr(busy)
			}

			lastAge, haveAge = age, true
		} else if time.Since(start) > 25*time.Second {
			return nil, busyErr(busy)
		}

		if time.Now().After(deadline) {
			return nil, busyErr(busy)
		}

		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(250 * time.Millisecond):
		}
	}
}

func lockBusyAge(busy string) (float64, bool) {
	_, age, hasAge, ok := lockBusy("BUSY " + busy)

	return age, ok && hasAge
}

// lockRefreshOnce makes one attempt at taking m's refresh lock: lock is
// non-nil when acquired, busy is why another run holds it, or err is a
// failure to talk to the PC. A keeper that is busy prints BUSY and exits;
// the line is read before the exit status is judged.
func (m *machine) lockRefreshOnce(ctx context.Context, direct bool, ownerMeta string) (lock *machineLock, busy string, err error) {
	script := m.lockRefreshScript(ownerMeta)

	// Not ended by ctx, nor by the signal that cancelled it: a cancelled run still needs the lock to put the PC's
	// policies back (cleanWindows), and release ends it.
	keep := context.WithoutCancel(ctx)

	var cmd *exec.Cmd
	if direct {
		b64 := base64.StdEncoding.EncodeToString([]byte(script))

		cmd = ssh(keep, m.host, "& ([ScriptBlock]::Create([Text.Encoding]::UTF8.GetString([Convert]::FromBase64String('"+b64+"'))))")
	} else {
		cmd = powershell(keep, m.host, script)
	}

	ownGroup(cmd)

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, "", fmt.Errorf("preparing the refresh lock on %s: %w", m, err)
	}

	reader := &lockReader{ch: make(chan string, 1)}

	cmd.Stdout = reader

	var stderr strings.Builder

	cmd.Stderr = &stderr

	if err := cmd.Start(); err != nil {
		return nil, "", fmt.Errorf("starting the refresh lock on %s: %w", m, err)
	}

	lock = &machineLock{
		m:      m,
		cmd:    cmd,
		stdin:  stdin,
		done:   make(chan struct{}),
		lost:   make(chan struct{}),
		hbStop: make(chan struct{}),
		hbDone: make(chan struct{}),
	}

	go func(l *machineLock) {
		werr := cmd.Wait()

		l.mu.Lock()

		l.waitErr = werr

		released := l.released

		l.mu.Unlock()

		close(l.done)

		if !released {
			close(l.lost)
		}
	}(lock)

	var line string

	select {
	case line = <-reader.ch:
	case <-lock.done:
		select {
		case line = <-reader.ch:
		default:
		}

	case <-ctx.Done():
		_ = cmd.Process.Kill()

		<-lock.done

		return nil, "", ctx.Err()
	}

	if line != "LOCKED" {
		<-lock.done

		if msg, _, _, ok := lockBusy(line); ok {
			return nil, msg, nil
		}

		return nil, "", fmt.Errorf("taking the refresh lock on %s: %w: %s", m, lock.waitError(), strings.TrimSpace(stderr.String()))
	}

	go func(l *machineLock) {
		defer close(l.hbDone)

		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-l.hbStop:
				return
			case <-l.done:
				return
			case <-ticker.C:
				beatCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 15*time.Second)

				_ = powershell(beatCtx, m.host, m.heartbeatScript()).Run()

				cancel()
			}
		}
	}(lock)

	return lock, "", nil
}

// setAsidePolicies writes a policy-backup manifest of every policy value it
// removes (under policyKeys and their subkeys), each with key, value name,
// type and data, and keeps a forensic reg export of each key it touches
// (never imported automatically); cleanWindows restores missing values
// from the manifest. Values of a type the manifest cannot carry are refused
// before anything is removed.
func (m *machine) setAsidePolicies(ctx context.Context) error {
	if !m.windows {
		return nil
	}

	out, err := powershell(ctx, m.host, m.setAsidePoliciesScript()).CombinedOutput()
	if s := strings.TrimSpace(string(out)); s != "" {
		for line := range strings.SplitSeq(s, "\n") {
			log.Printf("%s: %s", m, strings.TrimSpace(line))
		}
	}

	if err != nil {
		return fmt.Errorf("setting aside the browser policy keys on %s: %w: %s", m, err, strings.TrimSpace(string(out)))
	}

	return nil
}

// setAsidePoliciesScript is the PowerShell setAsidePolicies runs on a
// Windows host: every value under policyKeys (and their subkeys) is
// recorded in the manifest, with its exact registry type and data, then
// removed. An unsupported type or unreadable subkey stops it before any
// value is removed.
func (m *machine) setAsidePoliciesScript() string {
	var script strings.Builder
	script.WriteString(m.psDir())
	script.WriteString("$ErrorActionPreference = 'Continue'\n")
	fmt.Fprintf(&script, "$backup = Join-Path $d %s\n", psQuote(policyBackup))
	script.WriteString("$keys = @(\n")

	for _, k := range policyKeys {
		fmt.Fprintf(&script, "  @{ Name = %s; Backup = %s }\n", psQuote(k.name), psQuote(k.backup))
	}

	script.WriteString(`)
$entries = New-Object System.Collections.ArrayList
$removals = New-Object System.Collections.ArrayList
$touched = New-Object System.Collections.ArrayList
$script:ok = $true
function Read-PolicyValues([string]$keyPath, [Microsoft.Win32.RegistryKey]$key) {
  foreach ($v in $key.GetValueNames()) {
    $kind = $key.GetValueKind($v).ToString()
    $raw = $key.GetValue($v, $null, [Microsoft.Win32.RegistryValueOptions]::DoNotExpandEnvironmentNames)
    $data = $raw
    switch ($kind) {
      'DWord' { $data = [int]$raw }
      'QWord' { $data = [long]$raw }
      'String' { $data = [string]$raw }
      'ExpandString' { $data = [string]$raw }
      'MultiString' { $data = [string[]]@($raw) }
      'Binary' {
        if ($null -eq $raw) { $raw = [byte[]]@() }
        $data = [Convert]::ToBase64String([byte[]]$raw)
      }
      default {
        [Console]::Out.WriteLine("cannot set aside ${keyPath}\${v}: unsupported registry value type ${kind}")
        $script:ok = $false
        return
      }
    }
    [void]$entries.Add(@{ key = $keyPath; name = $v; kind = $kind; data = $data })
    [void]$removals.Add(@{ key = $keyPath; name = $v })
  }
  foreach ($child in $key.GetSubKeyNames()) {
    $sub = $key.OpenSubKey($child, $true)
    if ($null -eq $sub) {
      [Console]::Out.WriteLine("cannot set aside subkey ${keyPath}\${child}: cannot open it")
      $script:ok = $false
      return
    }
    Read-PolicyValues ($keyPath + '\' + $child) $sub
    $sub.Close()
    if (-not $script:ok) { return }
  }
}
foreach ($k in $keys) {
  $hive = if ($k.Name.StartsWith('HKLM\')) { [Microsoft.Win32.RegistryHive]::LocalMachine } else { [Microsoft.Win32.RegistryHive]::CurrentUser }
  $sub = $k.Name.Substring(5)
  $base = [Microsoft.Win32.RegistryKey]::OpenBaseKey($hive, [Microsoft.Win32.RegistryView]::Default)
  $key = $base.OpenSubKey($sub, $true)
  if ($null -eq $key) { $base.Close(); continue }
  $before = $entries.Count
  Read-PolicyValues $k.Name $key
  if ($entries.Count -gt $before) { [void]$touched.Add($k) }
  $key.Close()
  $base.Close()
  if (-not $script:ok) { exit 1 }
}
if ($entries.Count -eq 0) { [Console]::Out.WriteLine("no policy values to set aside"); exit 0 }
try { New-Item -ItemType Directory -Force -Path $backup -ErrorAction Stop | Out-Null }
catch { [Console]::Out.WriteLine("creating $backup failed: $($_.Exception.Message)"); exit 1 }
foreach ($k in $touched) {
  $out = Join-Path $backup $k.Backup
  & reg.exe export $k.Name $out /y | Out-Null
  if ($LASTEXITCODE -ne 0) { [Console]::Out.WriteLine("reg export $($k.Name) failed: $LASTEXITCODE"); exit 1 }
}
$manifest = Join-Path $backup 'manifest.json'
$temp = $manifest + '.tmp'
try {
  $json = ConvertTo-Json -InputObject @{ entries = @($entries) } -Depth 5 -ErrorAction Stop
  $bytes = ([System.Text.UTF8Encoding]::new($false)).GetBytes($json)
  $stream = [System.IO.File]::Open($temp, [System.IO.FileMode]::Create, [System.IO.FileAccess]::Write, [System.IO.FileShare]::None)
  try { $stream.Write($bytes, 0, $bytes.Length); $stream.Flush($true) } finally { $stream.Close() }
  $check = @((Get-Content -Raw -LiteralPath $temp -ErrorAction Stop | ConvertFrom-Json -ErrorAction Stop).entries)
  if ($check.Count -ne $entries.Count) { throw "manifest has $($check.Count) entries, expected $($entries.Count)" }
  for ($i = 0; $i -lt $entries.Count; $i++) {
    $e = $entries[$i]
    $c = $check[$i]
    if ($c.key -ne $e.key -or $c.name -ne $e.name -or $c.kind -ne $e.kind) { throw "manifest entry $i does not match" }
    if ((ConvertTo-Json -InputObject @($c.data) -Compress -Depth 5) -ne (ConvertTo-Json -InputObject @($e.data) -Compress -Depth 5)) { throw "manifest entry $i data does not match" }
  }
  Move-Item -LiteralPath $temp -Destination $manifest -Force -ErrorAction Stop
}
catch {
  [Console]::Out.WriteLine("writing manifest $manifest failed: $($_.Exception.Message)")
  if (Test-Path -LiteralPath $temp) { Remove-Item -LiteralPath $temp -Force -ErrorAction SilentlyContinue }
  exit 1
}
foreach ($r in $removals) {
  $hive = if ($r.key.StartsWith('HKLM\')) { [Microsoft.Win32.RegistryHive]::LocalMachine } else { [Microsoft.Win32.RegistryHive]::CurrentUser }
  $sub = $r.key.Substring(5)
  $base = [Microsoft.Win32.RegistryKey]::OpenBaseKey($hive, [Microsoft.Win32.RegistryView]::Default)
  $key = $base.OpenSubKey($sub, $true)
  if ($null -eq $key) { $base.Close(); [Console]::Out.WriteLine("set aside $($r.key): $($r.name) failed: cannot open key"); exit 1 }
  try { $key.DeleteValue($r.name, $false) }
  catch { $key.Close(); $base.Close(); [Console]::Out.WriteLine("set aside $($r.key): $($r.name) failed: $($_.Exception.Message)"); exit 1 }
  $key.Close()
  $base.Close()
  [Console]::Out.WriteLine("set aside $($r.key): $($r.name) (manifest in ` + policyBackup + `\manifest.json; forensic export kept)")
}
`)

	return script.String()
}

// cleanWindows stops what the run left running in m.dir on a Windows
// host, restores absent policy values from its manifest, runs capture
// -cleanup (the capture CA out of the LocalMachine Root store, leftover
// mimicry-capture-* scheduled tasks deleted: never left behind, even after
// a killed capture) and, unless keep, removes m.dir, logging to logFile. If
// restore or capture -cleanup fails, m.dir (with policy-backup and
// capture.exe) is kept for manual recovery.
func (m *machine) cleanWindows(ctx context.Context, logFile string, keep bool) error {
	script := m.psDir() + `if (-not (Test-Path -LiteralPath $d)) { "nothing in $d"; exit 0 }
$ErrorActionPreference = 'Continue'
$restoreFailed = $false
` + psRestoreManifestFunc + `
$manifest = Join-Path (Join-Path $d ` + psQuote(policyBackup) + `) 'manifest.json'
if (Test-Path -LiteralPath $manifest) { Restore-Manifest $manifest }
` + psStopUnder + `Set-Location -LiteralPath $d
if (Test-Path -LiteralPath '.\capture.exe') {
  "capture -cleanup: the capture CA out of the LocalMachine Root store, leftover scheduled tasks deleted"
  & '.\capture.exe' -cleanup -browser-data 'browser-data' 2>&1 | ForEach-Object { "$_" }
  if ($LASTEXITCODE -ne 0) { "capture -cleanup failed: $LASTEXITCODE"; $restoreFailed = $true }
}
Set-Location -LiteralPath $env:USERPROFILE
if ($restoreFailed) { "kept ${d}: restore or cleanup failed"; exit 1 }
`
	if keep {
		script += `"kept $d (-keep)"` + "\n"
	} else {
		script += `for ($i = 0; $i -lt 5 -and (Test-Path -LiteralPath $d); $i++) {
  if ($i -gt 0) { Start-Sleep -Seconds 2 }
  Remove-Item -LiteralPath $d -Recurse -Force -ErrorAction SilentlyContinue
}
if (Test-Path -LiteralPath $d) { "could not remove $d"; exit 1 }
"removed $d"
$parent = Split-Path -Parent $d
if (-not (Get-ChildItem -LiteralPath $parent -Force)) { Remove-Item -LiteralPath $parent -Force }
`
	}

	script += "exit 0"

	return m.streamCmd(ctx, m.host+" cleanup", logFile, "cleanup", powershell(ctx, m.host, script))
}

// shellQuote quotes s for a POSIX shell.
func shellQuote(s string) string {
	if s != "" && strings.Trim(s, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-_./:=,@+") == "" {
		return s
	}

	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// build compiles the harness command ./cmd/<name> for goos into dir:
// darwin/arm64 for the Macs, windows/amd64 into dir/windows-amd64, or
// linux/amd64 into dir/linux-amd64.
func build(ctx context.Context, dir, name, goos string) (string, error) {
	goarch, out := "arm64", filepath.Join(dir, name)

	switch goos {
	case "windows":
		goarch, out = "amd64", filepath.Join(dir, "windows-amd64", name+".exe")
	case "linux":
		goarch, out = "amd64", filepath.Join(dir, "linux-amd64", name)
	}

	if err := os.MkdirAll(filepath.Dir(out), 0o750); err != nil {
		return "", err
	}

	cmd := exec.CommandContext(ctx, "go", "build", "-o", out, "./cmd/"+name) //nolint:gosec // the tool's own commands

	cmd.Env = append(os.Environ(), "GOOS="+goos, "GOARCH="+goarch)

	if b, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("building %s for %s/%s: %w: %s", name, goos, goarch, err, b)
	}

	return out, nil
}
