package dist

import (
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// macApps are the browsers' application bundles, as their disk images and
// packages hold them.
var macApps = map[string]string{
	Chrome:  "Google Chrome.app",
	Edge:    "Microsoft Edge.app",
	Brave:   "Brave Browser.app",
	Firefox: "Firefox.app",
}

// windowsExes are the browsers' executables on Windows.
var windowsExes = map[string]string{
	Chrome:  "chrome.exe",
	Edge:    "msedge.exe",
	Brave:   "brave.exe",
	Firefox: "firefox.exe",
}

// linuxLaunchers are the scripts the Debian packages run the browsers by
// (/usr/bin/google-chrome-stable links to Chrome's), under the package's
// root; Firefox's archive has its own launcher, firefox/firefox.
var linuxLaunchers = map[string]string{
	Chrome: "opt/google/chrome/google-chrome",
	Edge:   "opt/microsoft/msedge/microsoft-edge",
	Brave:  "opt/brave.com/brave/brave-browser",
}

// unpack unpacks the download file of r into dst, laid out as the
// vendor's installer lays it out, and returns the path to run it by,
// relative to dst.
func unpack(ctx context.Context, r *Release, file, dst string) (string, error) {
	switch r.Kind {
	case "dmg":
		return unpackDMG(ctx, r, file, dst)
	case "pkg":
		return unpackPKG(ctx, r, file, dst)
	case "exe":
		return unpack7z(ctx, r, file, dst)
	case "zip":
		return unpackZip(r, file, dst)
	case "deb":
		return unpackDeb(ctx, r, file, dst)
	case "tar.xz", "tar.bz2":
		if err := run(ctx, "tar", "-xf", file, "-C", dst); err != nil {
			return "", err
		}

		rel := filepath.Join("firefox", "firefox")
		if _, err := os.Stat(filepath.Join(dst, rel)); err != nil {
			return "", fmt.Errorf("firefox/firefox: %w", errNotFound)
		}

		return rel, nil
	}

	return "", fmt.Errorf("a .%s download", r.Kind)
}

// unpackDMG copies the browser's bundle out of its disk image, mounted
// read-only and out of Finder's sight for the copy.
func unpackDMG(ctx context.Context, r *Release, file, dst string) (string, error) {
	mnt, err := os.MkdirTemp("", "mimicry-dmg-")
	if err != nil {
		return "", err
	}

	defer func() {
		_ = os.Remove(mnt)
	}()

	if err := run(ctx, "hdiutil", "attach", "-nobrowse", "-readonly", "-noautoopen", "-mountpoint", mnt, file); err != nil {
		return "", err
	}

	defer func() {
		_ = run(context.WithoutCancel(ctx), "hdiutil", "detach", "-force", mnt)
	}()

	app := macApps[r.Browser]
	if _, err := os.Stat(filepath.Join(mnt, app)); err != nil {
		return "", fmt.Errorf("%s: %w", app, errNotFound)
	}

	// ditto keeps the bundle's symbolic links and modes. The disk images
	// of Chrome and Brave mark files with empty com.apple.FinderInfo
	// attributes, which strict signature verification rejects as
	// detritus, so extended attributes stay behind: the signature covers
	// none of them, as verify's strict check then proves.
	if err := run(ctx, "ditto", "--norsrc", "--noextattr", "--noqtn", filepath.Join(mnt, app), filepath.Join(dst, app)); err != nil {
		return "", err
	}

	return app, nil
}

// unpackPKG expands an installer package (Edge's) without installing it,
// and keeps the browser's bundle from its payload. The package's scripts,
// which install Microsoft's updater, are not run.
func unpackPKG(ctx context.Context, r *Release, file, dst string) (string, error) {
	expanded := filepath.Join(dst, ".pkg")
	defer removeAll(expanded)

	if err := run(ctx, "pkgutil", "--expand-full", file, expanded); err != nil {
		return "", err
	}

	app := macApps[r.Browser]

	found, err := findName(expanded, app, true)
	if err != nil {
		return "", err
	}

	if err := os.Rename(found, filepath.Join(dst, app)); err != nil {
		return "", err
	}

	return app, nil
}

// unpack7z unpacks a Windows installer with 7-Zip, layer by layer until
// the browser's executable shows: Chrome's and Edge's hold an archive
// (Edge's MSEDGE.7z inside the executable) of Chrome-bin/<version>/, the
// executable inside the version directory, which their installer copies
// up a level as the installed layout has it; Firefox's is a self-extracting
// archive whose core/ is the installed directory.
func unpack7z(ctx context.Context, r *Release, file, dst string) (string, error) {
	sevenZip, err := sevenZipPath()
	if err != nil {
		return "", err
	}

	work := filepath.Join(dst, ".7z")
	defer removeAll(work)

	exe := windowsExes[r.Browser]
	archive := file

	for depth := range 3 {
		out := filepath.Join(work, strconv.Itoa(depth))
		if err := run(ctx, sevenZip, "x", "-y", "-o"+out, archive); err != nil {
			return "", err
		}

		found, err := findName(out, exe, false)
		if errors.Is(err, errNotFound) {
			if archive, err = findExt(out, ".7z"); err != nil {
				return "", fmt.Errorf("%s: %w", exe, errNotFound)
			}

			continue
		}

		if err != nil {
			return "", err
		}

		top := filepath.Dir(found)
		if versionPattern.MatchString(filepath.Base(top)) {
			top = filepath.Dir(top)
			if err := copyFile(found, filepath.Join(top, exe)); err != nil {
				return "", err
			}
		}

		if err := os.Rename(top, filepath.Join(dst, r.Browser)); err != nil {
			return "", err
		}

		return filepath.Join(r.Browser, exe), nil
	}

	return "", fmt.Errorf("%s: %w", exe, errNotFound)
}

// sevenZipPath finds 7-Zip: on the PATH, or where its Windows installer
// puts it.
func sevenZipPath() (string, error) {
	if p, err := exec.LookPath("7z"); err == nil {
		return p, nil
	}

	if pf := os.Getenv("ProgramFiles"); pf != "" {
		p := filepath.Join(pf, "7-Zip", "7z.exe")
		if _, err := os.Stat(p); err == nil { //nolint:gosec // where 7-Zip's installer puts it
			return p, nil
		}
	}

	return "", errors.New("7-Zip unpacks Chrome's, Edge's and Firefox's Windows installers and is not installed: winget install 7zip.7zip")
}

// unpackZip unpacks Brave's Windows zip, the installed layout (brave.exe
// beside its version directory), into dst/brave.
func unpackZip(r *Release, file, dst string) (string, error) {
	zr, err := zip.OpenReader(file)
	if err != nil {
		return "", err
	}

	defer func() {
		_ = zr.Close()
	}()

	root := filepath.Join(dst, r.Browser)

	for _, f := range zr.File {
		name := filepath.FromSlash(f.Name)
		if !filepath.IsLocal(name) {
			return "", fmt.Errorf("zip entry %q leaves its directory", f.Name)
		}

		p := filepath.Join(root, name)
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(p, 0o750); err != nil {
				return "", err
			}

			continue
		}

		if err := extractZipFile(f, p); err != nil {
			return "", err
		}
	}

	rel := filepath.Join(r.Browser, windowsExes[r.Browser])
	if _, err := os.Stat(filepath.Join(dst, rel)); err != nil {
		return "", fmt.Errorf("%s: %w", windowsExes[r.Browser], errNotFound)
	}

	return rel, nil
}

func extractZipFile(f *zip.File, p string) error {
	if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
		return err
	}

	src, err := f.Open()
	if err != nil {
		return err
	}

	defer func() {
		_ = src.Close()
	}()

	out, err := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_EXCL, f.Mode().Perm()|0o600)
	if err != nil {
		return err
	}

	if _, err := io.Copy(out, src); err != nil { //nolint:gosec // a vendor's archive, checked against its SHA-256
		_ = out.Close()
		return err
	}

	return out.Close()
}

// unpackDeb unpacks a Debian package with dpkg-deb, without installing
// it, and keeps the directory holding its launcher as dst/<browser>,
// without its setuid sandbox helper (chrome-sandbox; Edge's
// msedge-sandbox): unpacked, that helper is not root's setuid binary, and
// a browser that finds one so configured aborts rather than start. Without
// it, the browser sandboxes itself with user namespaces, as it does
// wherever they are allowed.
func unpackDeb(ctx context.Context, r *Release, file, dst string) (string, error) {
	launcher := linuxLaunchers[r.Browser]
	if launcher == "" {
		return "", fmt.Errorf("no Debian package layout for %s", r.Browser)
	}

	if _, err := exec.LookPath("dpkg-deb"); err != nil {
		return "", errors.New("dpkg-deb unpacks the Debian package and is not installed: apt install dpkg")
	}

	expanded := filepath.Join(dst, ".deb")
	defer removeAll(expanded)

	if err := run(ctx, "dpkg-deb", "-x", file, expanded); err != nil {
		return "", err
	}

	found := filepath.Join(expanded, filepath.FromSlash(launcher))
	if _, err := os.Stat(found); err != nil {
		return "", fmt.Errorf("%s: %w", launcher, errNotFound)
	}

	if err := dropSandbox(filepath.Dir(found)); err != nil {
		return "", err
	}

	if err := os.Rename(filepath.Dir(found), filepath.Join(dst, r.Browser)); err != nil {
		return "", err
	}

	return filepath.Join(r.Browser, filepath.Base(found)), nil
}

// dropSandbox removes the setuid sandbox helper (chrome-sandbox or
// msedge-sandbox) from the launcher's directory, if it is there.
func dropSandbox(dir string) error {
	for _, name := range []string{"chrome-sandbox", "msedge-sandbox"} {
		if err := os.Remove(filepath.Join(dir, name)); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}

	return nil
}

// findName finds the file (dirs: directory) named name under root,
// ignoring case, at the shallowest depth.
func findName(root, name string, dirs bool) (string, error) {
	var found string

	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return err
		case found != "":
			return fs.SkipAll
		case strings.EqualFold(d.Name(), name) && d.IsDir() == dirs && d.Type()&fs.ModeSymlink == 0:
			found = p
			return fs.SkipAll
		}

		return nil
	})
	if err != nil {
		return "", err
	}

	if found == "" {
		return "", fmt.Errorf("%s: %w", name, errNotFound)
	}

	return found, nil
}

// findExt finds a file whose name ends in ext, ignoring case, under root.
func findExt(root, ext string) (string, error) {
	var found string

	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if !d.IsDir() && strings.HasSuffix(strings.ToLower(d.Name()), ext) {
			found = p
			return fs.SkipAll
		}

		return nil
	})
	if err != nil {
		return "", err
	}

	if found == "" {
		return "", errNotFound
	}

	return found, nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}

	defer func() {
		_ = in.Close()
	}()

	info, err := in.Stat()
	if err != nil {
		return err
	}

	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, info.Mode().Perm())
	if err != nil {
		return err
	}

	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}

	return out.Close()
}

// run runs a command, returning its output with its error.
func run(ctx context.Context, name string, args ...string) error {
	out, err := exec.CommandContext(ctx, name, args...).CombinedOutput() //nolint:gosec // fixed tools (hdiutil, 7-Zip, dpkg-deb, codesign) on dist's own files
	if err != nil {
		return fmt.Errorf("%s %s: %w: %s", name, strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}

	return nil
}
