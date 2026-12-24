package main

import (
	"context"
	"errors"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

// A tar stream between two commands (putTar, fetch) arrives whole, and
// ends when its receiver does: a receiver that exits without reading (ssh
// losing the host) fails the copy at once instead of leaving the sender
// blocked on a full pipe forever.
func TestPipeEndsWithEitherSide(t *testing.T) {
	for _, tc := range []struct {
		name     string
		src, dst []string
		want     string
		dstCode  int
	}{
		{
			name:    "delivered",
			src:     []string{"printf", "a tar stream"},
			dst:     []string{"cat"},
			want:    "a tar stream",
			dstCode: 0,
		},
		{
			name:    "receiver gone",
			src:     []string{"yes"},
			dst:     []string{"sh", "-c", "exit 3"},
			want:    "",
			dstCode: 3,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
			defer cancel()

			src := exec.CommandContext(ctx, tc.src[0], tc.src[1:]...) //nolint:gosec // the test's own commands
			dst := exec.CommandContext(ctx, tc.dst[0], tc.dst[1:]...) //nolint:gosec // the test's own commands

			var out strings.Builder

			dst.Stdout = &out

			srcErr, dstErr := pipe(src, dst)
			if ctx.Err() != nil {
				t.Fatalf("still running after 30s: sender %v, receiver %v", srcErr, dstErr)
			}

			var exit *exec.ExitError

			switch {
			case tc.dstCode == 0 && (srcErr != nil || dstErr != nil):
				t.Fatalf("sender %v, receiver %v", srcErr, dstErr)
			case tc.dstCode != 0 && (!errors.As(dstErr, &exit) || exit.ExitCode() != tc.dstCode):
				t.Fatalf("receiver %v, want exit status %d", dstErr, tc.dstCode)
			case tc.dstCode != 0 && srcErr == nil:
				t.Fatal("the sender wrote to a pipe nobody reads and succeeded")
			}

			if out.String() != tc.want {
				t.Errorf("received %q, want %q", out.String(), tc.want)
			}
		})
	}
}

// A WSL step's command line carries nothing the Windows host's shell
// (PowerShell or cmd) would read but one double-quoted word of base64 and
// fixed characters, and that word, run by bash, runs the step's own line:
// quotes, $, backslashes, newlines and non-ASCII text arrive as written.
// The policy manifest covers every value under the listed keys, not just the
// three that broke captures before: it has to round-trip each registry type
// (including Binary) and subkeys' values, and refuse a type it cannot carry
// before removing anything.
func TestPolicyManifestCoversEveryValue(t *testing.T) {
	m := &machine{host: "pc", dir: "run", windows: true}
	script := m.setAsidePoliciesScript()

	for _, want := range []string{
		"GetValueNames()",
		"GetSubKeyNames()",
		"OpenSubKey($child, $true)",
		"DoNotExpandEnvironmentNames",
		"'DWord'",
		"'QWord'",
		"'String'",
		"'ExpandString'",
		"'MultiString'",
		"'Binary'",
		"ToBase64String",
		"unsupported registry value type",
		"manifest in policy-backup\\manifest.json",
		"$temp = $manifest + '.tmp'",
		"$stream.Flush($true)",
		"Get-Content -Raw -LiteralPath $temp",
		"Move-Item -LiteralPath $temp -Destination $manifest",
		"DeleteValue($r.name, $false)",
	} {
		if !strings.Contains(script, want) {
			t.Errorf("set-aside script lacks %q", want)
		}
	}

	if strings.Contains(script, "$values") {
		t.Error("set-aside script still filters to fixed value names")
	}

	if strings.Contains(script, "Remove-ItemProperty") || strings.Contains(script, "Set-Content -LiteralPath $manifest") {
		t.Error("set-aside script removes values without the verified manifest or through Remove-ItemProperty")
	}

	writeAt := strings.Index(script, "Move-Item -LiteralPath $temp -Destination $manifest")
	removeAt := strings.Index(script, "foreach ($r in $removals)")

	if writeAt < 0 || removeAt < 0 || writeAt > removeAt {
		t.Error("manifest is not moved into place before any value is removed")
	}

	for _, k := range policyKeys {
		if !strings.Contains(script, k.name) {
			t.Errorf("set-aside script lacks key %s", k.name)
		}
	}

	for _, want := range []string{
		"GetValueNames() -contains $e.name",
		"throw \"unsupported registry value type $($e.kind)\"",
		"elseif ($e.kind -eq 'Binary') { $data = [Convert]::FromBase64String([string]$e.data) }",
		"$key.SetValue($e.name, $data, $kind)",
		"finally {",
	} {
		if !strings.Contains(psRestoreManifestFunc, want) {
			t.Errorf("restore function lacks %q", want)
		}
	}

	if strings.Index(psRestoreManifestFunc, "try {") > strings.Index(psRestoreManifestFunc, "[Microsoft.Win32.RegistryValueKind]") {
		t.Error("restore kind conversion is outside the per-entry try")
	}
}

// The Windows refresh lock is an exclusive file handle held by a remote
// process that waits on this process's stdin: a second run is refused with
// a clear message, and a dead process's handle is released with its
// connection so the next run reclaims the lock.
func TestWindowsRefreshLockScript(t *testing.T) {
	m := &machine{host: "pc", dir: "mimicry-capture/refresh-test", windows: true}
	script := m.lockRefreshScript("host:1234")

	for _, want := range []string{
		"OpenOrCreate",
		"FileShare]::Read",
		"$d + '|' + $ownerMeta",
		"$ownerMeta = 'host:1234'",
		"Flush($true)",
		"LOCKED",
		"BUSY age=",
		"another refresh holds the lock",
		"OpenStandardInput()",
		"$in.ReadAsync($buf, 0, $buf.Length)",
		"$task.Wait(1000)",
		".refresh-heartbeat-",
		"$age -gt 120",
	} {
		if !strings.Contains(script, want) {
			t.Errorf("lock script lacks %q", want)
		}
	}

	reader := &lockReader{ch: make(chan string, 1)}

	_, _ = reader.Write([]byte("LOCKED\r\n"))
	_, _ = reader.Write([]byte("ignored\n"))

	if got := <-reader.ch; got != "LOCKED" {
		t.Errorf("lock reader sent %q, want LOCKED", got)
	}

	if hb := m.heartbeatScript(); !strings.Contains(hb, ".refresh-heartbeat-") || !strings.Contains(hb, "Split-Path -Leaf $d") {
		t.Errorf("heartbeat script %q is not owner-scoped", hb)
	}

	if rel := m.releaseHeartbeatScript(); !strings.Contains(rel, ".refresh-heartbeat-") || !strings.Contains(rel, "Split-Path -Leaf $d") {
		t.Errorf("release heartbeat script %q is not owner-scoped", rel)
	}

	verify := m.lockVerifyScript()
	for _, want := range []string{"FileShare]::ReadWrite", "'MINE'", "'OTHER '", "'UNREADABLE '", "'MISSING'"} {
		if !strings.Contains(verify, want) {
			t.Errorf("lock verify script lacks %q", want)
		}
	}
}

func TestLockBusyLine(t *testing.T) {
	for _, tc := range []struct {
		line   string
		msg    string
		age    float64
		hasAge bool
		ok     bool
	}{
		{line: "BUSY age=12.5 another refresh holds the lock\n", msg: "age=12.5 another refresh holds the lock", age: 12.5, hasAge: true, ok: true},
		{line: "BUSY another refresh holds the lock\n", msg: "another refresh holds the lock", ok: true},
		{line: "LOCKED\n"},
		{line: ""},
	} {
		msg, age, hasAge, ok := lockBusy(tc.line)
		if msg != tc.msg || age != tc.age || hasAge != tc.hasAge || ok != tc.ok {
			t.Errorf("lockBusy(%q) = %q, %v, %v, %v; want %q, %v, %v, %v", tc.line, msg, age, hasAge, ok, tc.msg, tc.age, tc.hasAge, tc.ok)
		}
	}
}

func TestWSLLineRunsTheLineAsWritten(t *testing.T) {
	bash := ""

	for _, b := range []string{"bash", "/opt/homebrew/bin/bash", "/usr/local/bin/bash"} {
		p, err := exec.LookPath(b)
		if err != nil {
			continue
		}

		// bash 3.2 (macOS's) cannot source a process substitution; every
		// Linux distribution's bash can.
		v, err := exec.CommandContext(t.Context(), p, "-c", "echo ${BASH_VERSINFO[0]}").Output() //nolint:gosec // a bash found on PATH
		if major, _ := strconv.Atoi(strings.TrimSpace(string(v))); err == nil && major >= 4 {
			bash = p
			break
		}
	}

	if bash == "" {
		t.Skip("no bash 4 or later")
	}

	safe := regexp.MustCompile(`^wsl\.exe -d Ubuntu-24\.04( -u capture)? --cd ~ -- bash -c "(source <\(echo [A-Za-z0-9+/=]+ \| base64 -d\))"$`)

	line := "printf '%s|' \"double\" 'single' $'tab\\there' \"$((6*7))\" `echo back` 'ünïcødé'\necho 'second line' \\& done"
	want := "double|single|tab\there|42|back|ünïcødé|second line & done\n"

	for _, user := range []string{"capture", ""} {
		got := wslLine("Ubuntu-24.04", user, line)

		m := safe.FindStringSubmatch(got)
		if m == nil {
			t.Fatalf("user %q: %q is not one quoted base64 word after wsl.exe's own arguments", user, got)
		}

		out, err := exec.CommandContext(t.Context(), bash, "-c", m[2]).CombinedOutput() //nolint:gosec // the line under test, run locally
		if err != nil {
			t.Fatalf("user %q: running %q: %v: %s", user, m[2], err, out)
		}

		if string(out) != want {
			t.Errorf("user %q: ran as %q, want %q", user, out, want)
		}

		if user == "" && strings.Contains(got, " -u ") {
			t.Errorf("no user: %q names one", got)
		}
	}
}
