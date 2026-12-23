package dist

import (
	"context"
	"fmt"
	"regexp"
	"strings"
)

// braveRelease is a GitHub release of Brave's.
type braveRelease struct {
	TagName    string `json:"tag_name"` //nolint:tagliatelle // GitHub's key
	Name       string `json:"name"`
	Draft      bool   `json:"draft"`
	Prerelease bool   `json:"prerelease"`
	Assets     []struct {
		Name string `json:"name"`
		URL  string `json:"browser_download_url"` //nolint:tagliatelle // GitHub's key
		// Digest is GitHub's "sha256:<hex>" of the asset.
		Digest string `json:"digest"`
	} `json:"assets"`
}

// braveName is a stable release's name, with the Chromium it is built on:
// "Release v1.101.63 (Chromium 159.0.8154.59)". Betas and nightlies are
// named otherwise, and marked prereleases.
var braveName = regexp.MustCompile(`^Release v[\d.]+ \(Chromium ([\d.]+)\)`)

// braveAsset is the asset of version (Brave's own) for goos: the
// universal disk image the Mac installs from, the Windows build as a zip
// (the installed layout: brave.exe beside its version directory), and the
// Debian package Brave's apt repository serves.
func braveAsset(goos, version string) (name, kind string) {
	switch goos {
	case "darwin":
		return "Brave-Browser-universal.dmg", "dmg"
	case "windows":
		return "brave-v" + version + "-win32-x64.zip", "zip"
	case "linux":
		return "brave-browser_" + version + "_amd64.deb", "deb"
	}

	return "", ""
}

// brave resolves Brave from its GitHub releases: a major (Chromium's, what
// its profiles are named by) from the newest, an exact version (Brave's
// own) from its tag, however old. GitHub publishes each asset's SHA-256.
func (c *Client) brave(ctx context.Context, goos string, w want) (*Release, error) {
	if name, _ := braveAsset(goos, ""); name == "" {
		return nil, ErrUnsupported
	}

	// find is r as a release, if it is a stable one matching w.
	find := func(r braveRelease) (*Release, bool, error) {
		m := braveName.FindStringSubmatch(r.Name)
		if r.Draft || r.Prerelease || m == nil {
			return nil, false, nil
		}

		version, chromium := strings.TrimPrefix(r.TagName, "v"), m[1]

		if w.exact != "" && version != w.exact || w.major != 0 && majorOf(chromium) != w.major {
			return nil, false, nil
		}

		name, kind := braveAsset(goos, version)
		for _, a := range r.Assets {
			if a.Name != name {
				continue
			}

			sum, ok := strings.CutPrefix(a.Digest, "sha256:")
			if !ok {
				return nil, true, fmt.Errorf("no SHA-256 on GitHub for Brave %s's %s", version, name)
			}

			return &Release{
				Browser:  Brave,
				OS:       goos,
				Version:  version,
				Chromium: chromium,
				URL:      a.URL,
				SHA256:   strings.ToLower(sum),
				Kind:     kind,
			}, true, nil
		}

		return nil, true, fmt.Errorf("no %s in Brave %s's release", name, version)
	}

	if w.exact != "" {
		var r braveRelease
		if err := c.getJSON(ctx, c.braveReleases+"/tags/v"+w.exact, &r); err != nil {
			return nil, fmt.Errorf("brave %s: %w", w.exact, err)
		}

		if rel, matched, err := find(r); matched {
			return rel, err
		}

		return nil, fmt.Errorf("brave %s is not a stable release", w.exact)
	}

	url := c.braveReleases + "?per_page=100"
	total := 0

	for range braveMaxPages {
		if url == "" {
			break
		}

		var releases []braveRelease

		next, err := c.getPage(ctx, url, &releases)
		if err != nil {
			return nil, err
		}

		total += len(releases)

		for _, r := range releases {
			if rel, matched, err := find(r); matched {
				return rel, err
			}
		}

		if len(releases) == 0 {
			break
		}

		url = next
	}

	return nil, fmt.Errorf("none of Brave's %d newest GitHub releases is a stable one that matches", total)
}

// braveMaxPages bounds how many pages of Brave's releases a major search
// reads: 100 each, so 500 releases.
const braveMaxPages = 5
