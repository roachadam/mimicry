package dist

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"net/url"
	"strings"
)

// firefox resolves Firefox from Mozilla's product details (the newest
// release, and every release with its kind) and its archive, which keeps
// every release with a SHA256SUMS file. Only en-US builds are fetched:
// the locale sets Firefox's Accept-Language.
func (c *Client) firefox(ctx context.Context, goos string, w want) (*Release, error) {
	if goos != "darwin" && goos != "windows" && goos != "linux" {
		return nil, ErrUnsupported
	}

	version := w.exact

	switch {
	case w.major != 0:
		var details struct {
			Releases map[string]struct {
				Version  string `json:"version"`
				Category string `json:"category"`
			} `json:"releases"`
		}

		if err := c.getJSON(ctx, c.firefoxDetails+"firefox.json", &details); err != nil {
			return nil, err
		}

		// "major" and "stability" releases are the release channel's;
		// "dev" are betas, "esr" the extended support releases.
		var versions []string

		for _, r := range details.Releases {
			if (r.Category == "major" || r.Category == "stability") && majorOf(r.Version) == w.major {
				versions = append(versions, r.Version)
			}
		}

		if len(versions) == 0 {
			return nil, fmt.Errorf("no Firefox %d release in Mozilla's product details", w.major)
		}

		newestFirst(versions)

		version = versions[0]

	case version == "":
		var latest struct {
			Version string `json:"LATEST_FIREFOX_VERSION"` //nolint:tagliatelle // product-details' key
		}

		if err := c.getJSON(ctx, c.firefoxDetails+"firefox_versions.json", &latest); err != nil {
			return nil, err
		}

		version = latest.Version
	}

	base := c.firefoxArchive + version + "/"

	sums, err := c.get(ctx, base+"SHA256SUMS")
	if err != nil {
		return nil, err
	}

	// Linux builds were .tar.bz2 before .tar.xz.
	for _, kind := range []string{"", "tar.xz", "tar.bz2"} {
		file := firefoxFile(goos, version, kind)
		if file == "" {
			continue
		}

		if sum := sha256sumsEntry(sums, file); sum != "" {
			if kind == "" {
				kind = map[string]string{"darwin": "dmg", "windows": "exe"}[goos]
			}

			return &Release{
				Browser: Firefox,
				OS:      goos,
				Version: version,
				URL:     base + escapePath(file),
				SHA256:  sum,
				Kind:    kind,
			}, nil
		}
	}

	return nil, fmt.Errorf("no en-US build for %s in Mozilla's SHA256SUMS of %s", goos, version)
}

// firefoxFile is the archive's path of version's en-US build for goos
// under its release directory; kind picks Linux's archive format and is
// "" elsewhere.
func firefoxFile(goos, version, kind string) string {
	switch {
	case goos == "darwin" && kind == "":
		return "mac/en-US/Firefox " + version + ".dmg"
	case goos == "windows" && kind == "":
		return "win64/en-US/Firefox Setup " + version + ".exe"
	case goos == "linux" && kind != "":
		return "linux-x86_64/en-US/firefox-" + version + "." + kind
	}

	return ""
}

// sha256sumsEntry is file's lowercase hex digest in a SHA256SUMS file
// ("<hex>  <path>" lines), "" if it is not listed.
func sha256sumsEntry(sums []byte, file string) string {
	sc := bufio.NewScanner(bytes.NewReader(sums))
	for sc.Scan() {
		if sum, name, ok := strings.Cut(sc.Text(), "  "); ok && name == file {
			return strings.ToLower(sum)
		}
	}

	return ""
}

// escapePath escapes each segment of a slash-separated path.
func escapePath(p string) string {
	segs := strings.Split(p, "/")
	for i, s := range segs {
		segs[i] = url.PathEscape(s)
	}

	return strings.Join(segs, "/")
}
