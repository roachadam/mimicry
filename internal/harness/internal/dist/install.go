package dist

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
)

// marker is the file in an installed release's directory that records
// what it holds; a directory without it is a failed install's leftover.
const marker = ".mimicry-dist.json"

// installed is a marker's contents.
type installed struct {
	Release Release `json:"release"`
	// App is the path to run, relative to the directory.
	App string `json:"app"`
}

// Install puts r's build into its own directory under root, unless an
// earlier Install did, and returns the path to run it by: the application
// bundle on macOS, the executable on Windows, the vendor's launcher
// script on Linux. It runs on the OS r is for. logf reports progress.
func (c *Client) Install(ctx context.Context, r *Release, root string, logf func(format string, args ...any)) (string, error) {
	if r.OS != runtime.GOOS {
		return "", fmt.Errorf("%s %s is for %s, not %s", r.Browser, r.Version, r.OS, runtime.GOOS)
	}

	root, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}

	dir := filepath.Join(root, r.Browser+"-"+r.Version)
	if app, ok := installedApp(dir, r); ok {
		logf("%s %s: already in %s", r.Browser, r.Version, dir)

		return app, nil
	}

	if err := os.MkdirAll(root, 0o750); err != nil {
		return "", err
	}

	file, err := c.download(ctx, r, root, logf)
	if err != nil {
		return "", err
	}

	defer func() {
		_ = os.Remove(file)
	}()

	tmp, err := os.MkdirTemp(root, ".unpack-")
	if err != nil {
		return "", err
	}

	defer removeAll(tmp)

	logf("%s %s: unpacking", r.Browser, r.Version)

	rel, err := unpack(ctx, r, file, tmp)
	if err != nil {
		return "", fmt.Errorf("unpacking %s %s: %w", r.Browser, r.Version, err)
	}

	if err := verify(ctx, r, filepath.Join(tmp, rel)); err != nil {
		return "", fmt.Errorf("%s %s: %w", r.Browser, r.Version, err)
	}

	if err := pin(r, filepath.Join(tmp, rel)); err != nil {
		return "", fmt.Errorf("%s %s: %w", r.Browser, r.Version, err)
	}

	data, err := json.MarshalIndent(installed{Release: *r, App: rel}, "", "  ")
	if err != nil {
		return "", err
	}

	if err := os.WriteFile(filepath.Join(tmp, marker), data, 0o600); err != nil {
		return "", err
	}

	// A failed install's leftover.
	removeAll(dir)

	if err := os.Rename(tmp, dir); err != nil {
		return "", err
	}

	logf("%s %s: installed in %s", r.Browser, r.Version, dir)

	return filepath.Join(dir, rel), nil
}

// installedApp is the app of r's build installed in dir, if it is.
func installedApp(dir string, r *Release) (string, bool) {
	data, err := os.ReadFile(filepath.Join(dir, marker))
	if err != nil {
		return "", false
	}

	var in installed
	if json.Unmarshal(data, &in) != nil || in.Release.SHA256 != r.SHA256 {
		return "", false
	}

	app := filepath.Join(dir, in.App)
	if _, err := os.Stat(app); err != nil {
		return "", false
	}

	return app, true
}

// download fetches r into a file under root, checking its SHA-256 as it
// goes, and returns the file's path.
func (c *Client) download(ctx context.Context, r *Release, root string, logf func(format string, args ...any)) (string, error) {
	f, err := os.CreateTemp(root, ".download-*."+r.Kind)
	if err != nil {
		return "", err
	}

	ok := false

	defer func() {
		if !ok {
			_ = f.Close()
			_ = os.Remove(f.Name())
		}
	}()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, r.URL, nil)
	if err != nil {
		return "", err
	}

	logf("%s %s: downloading %s", r.Browser, r.Version, r.URL)

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return "", err
	}

	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("%s: %s", r.URL, resp.Status)
	}

	h := sha256.New()

	n, err := io.Copy(f, io.TeeReader(resp.Body, h))
	if err != nil {
		return "", fmt.Errorf("%s: %w", r.URL, err)
	}

	if err := f.Close(); err != nil {
		return "", err
	}

	if sum := hex.EncodeToString(h.Sum(nil)); sum != r.SHA256 {
		return "", fmt.Errorf("%s: SHA-256 %s, but its vendor publishes %s", r.URL, sum, r.SHA256)
	}

	logf("%s %s: %d MB, SHA-256 as published", r.Browser, r.Version, n>>20)

	ok = true

	return f.Name(), nil
}

// removeAll removes dir, made writable first: a pinned macOS bundle is
// read-only (pin).
func removeAll(dir string) {
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && d.Type()&fs.ModeSymlink == 0 {
			if info, err := d.Info(); err == nil {
				_ = os.Chmod(p, info.Mode().Perm()|0o200) //nolint:gosec // dist's own directory; symbolic links are skipped
			}
		}

		return nil
	})

	_ = os.RemoveAll(dir)
}

// errNotFound is an unpacked download without the file Install wants.
var errNotFound = errors.New("not found in the download")
