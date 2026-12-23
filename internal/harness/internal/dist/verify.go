package dist

import (
	"context"
	"crypto/x509"
	"encoding/base64"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// macTeams are the vendors' Apple Developer team IDs, which sign their
// bundles.
var macTeams = map[string]string{
	Chrome:  "EQHXZ8M8AV",
	Edge:    "UBF8T346G9",
	Brave:   "KL8N8XSYF4",
	Firefox: "43AQ936H96",
}

// windowsSigners are the Organization in each vendor's Authenticode
// signing certificate's subject.
var windowsSigners = map[string]string{
	Chrome:  "Google LLC",
	Edge:    "Microsoft Corporation",
	Brave:   "Brave Software, Inc.",
	Firefox: "Mozilla Corporation",
}

// teamIdentifier is the signing team in codesign -d's description.
var teamIdentifier = regexp.MustCompile(`(?m)^TeamIdentifier=(\S+)$`)

// verifyTimeout bounds each check: codesign reads every file of a bundle.
const verifyTimeout = 5 * time.Minute

// verify checks the unpacked app against its vendor's code signature
// (macOS, Windows; Linux packages carry none of their own, so there the
// download's SHA-256 is the check) and that it reports r's version.
func verify(ctx context.Context, r *Release, app string) error {
	ctx, cancel := context.WithTimeout(ctx, verifyTimeout)
	defer cancel()

	var version string

	switch r.OS {
	case "darwin":
		if err := run(ctx, "codesign", "--verify", "--deep", "--strict", app); err != nil {
			return fmt.Errorf("code signature: %w", err)
		}

		// codesign -d writes its description to standard error.
		out, err := exec.CommandContext(ctx, "codesign", "-d", "--verbose=2", app).CombinedOutput() //nolint:gosec // the bundle dist unpacked
		if err != nil {
			return fmt.Errorf("codesign -d: %w: %s", err, out)
		}

		var team string
		if m := teamIdentifier.FindSubmatch(out); m != nil {
			team = string(m[1])
		}

		if team != macTeams[r.Browser] {
			return fmt.Errorf("signed by team %q, not %s's %s", team, r.Browser, macTeams[r.Browser])
		}

		v, err := exec.CommandContext(ctx, "plutil", "-extract", "CFBundleShortVersionString", "raw", "-o", "-", filepath.Join(app, "Contents", "Info.plist")).Output() //nolint:gosec // the bundle dist unpacked
		if err != nil {
			return fmt.Errorf("reading its version: %w", err)
		}

		version = string(v)

	case "windows":
		lit := "'" + strings.ReplaceAll(app, "'", "''") + "'"
		script := "$s = Get-AuthenticodeSignature -LiteralPath " + lit + "\n" +
			"$s.Status.ToString()\n" +
			"if ($s.SignerCertificate) { [Convert]::ToBase64String($s.SignerCertificate.RawData) } else { '' }\n" +
			"(Get-Item -LiteralPath " + lit + ").VersionInfo.ProductVersion"

		out, err := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script).Output() //nolint:gosec // the path is quoted as a PowerShell literal
		if err != nil {
			return fmt.Errorf("reading its signature: %w", err)
		}

		lines := strings.Split(strings.ReplaceAll(strings.TrimSpace(string(out)), "\r", ""), "\n")
		if len(lines) != 3 || lines[0] != "Valid" {
			return fmt.Errorf("an Authenticode signature %q, want Valid by %s", lines, windowsSigners[r.Browser])
		}

		if err := checkWindowsSigner(lines[1], windowsSigners[r.Browser]); err != nil {
			return fmt.Errorf("an Authenticode signature %q, want Valid by %s: %w", lines, windowsSigners[r.Browser], err)
		}

		version = lines[2]

	case "linux":
		out, err := exec.CommandContext(ctx, app, "--version").Output()
		if err != nil {
			return fmt.Errorf("%s --version: %w", app, err)
		}

		version = string(out)
	}

	// Brave reports Chromium's major before its own version
	// (159.1.101.63); the others their version alone.
	if !strings.Contains(version, r.Version) {
		return fmt.Errorf("reports version %q, not %s", strings.TrimSpace(version), r.Version)
	}

	return nil
}

// checkWindowsSigner requires the base64 DER signer certificate's subject
// to name want as its only organization.
func checkWindowsSigner(b64, want string) error {
	der, err := base64.StdEncoding.DecodeString(strings.TrimSpace(b64))
	if err != nil {
		return fmt.Errorf("signer certificate: %w", err)
	}

	cert, err := x509.ParseCertificate(der)
	if err != nil {
		return fmt.Errorf("signer certificate: %w", err)
	}

	if len(cert.Subject.Organization) != 1 || cert.Subject.Organization[0] != want {
		return fmt.Errorf("signed by %q, not %s", cert.Subject.Organization, want)
	}

	return nil
}

// pin keeps the unpacked browser at its version. On macOS the bundle is
// made read-only, which leaves every vendor's updater unable to replace
// it (a policy file inside would break the bundle's signature). Elsewhere
// only Firefox updates a directory it runs from, which its enterprise
// policy turns off; the Chromium browsers update only through the
// installer and updater service an unpacked copy does not have.
func pin(r *Release, app string) error {
	switch {
	case r.OS == "darwin":
		return filepath.WalkDir(app, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.Type()&fs.ModeSymlink != 0 {
				return err
			}

			info, err := d.Info()
			if err != nil {
				return err
			}

			return os.Chmod(p, info.Mode().Perm()&^0o222) //nolint:gosec // dist's own directory; symbolic links are skipped
		})

	case r.Browser == Firefox:
		dir := filepath.Join(filepath.Dir(app), "distribution")
		if err := os.MkdirAll(dir, 0o750); err != nil {
			return err
		}

		return os.WriteFile(filepath.Join(dir, "policies.json"), []byte(`{"policies":{"DisableAppUpdate":true}}`+"\n"), 0o600)
	}

	return nil
}
