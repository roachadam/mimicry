package dist

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
)

// edgeProducts is Microsoft's Edge release feed: each channel's current
// releases per platform, with the enterprise downloads (the Mac's .pkg).
type edgeProducts []struct {
	Product  string `json:"Product"` //nolint:tagliatelle // the feed's key
	Releases []struct {
		Platform       string `json:"Platform"`       //nolint:tagliatelle // the feed's key
		Architecture   string `json:"Architecture"`   //nolint:tagliatelle // the feed's key
		ProductVersion string `json:"ProductVersion"` //nolint:tagliatelle // the feed's key
		Artifacts      []struct {
			ArtifactName  string `json:"ArtifactName"`  //nolint:tagliatelle // the feed's key
			Location      string `json:"Location"`      //nolint:tagliatelle // the feed's key
			Hash          string `json:"Hash"`          //nolint:tagliatelle // the feed's key
			HashAlgorithm string `json:"HashAlgorithm"` //nolint:tagliatelle // the feed's key
		} `json:"Artifacts"` //nolint:tagliatelle // the feed's key
	} `json:"Releases"` //nolint:tagliatelle // the feed's key
}

// edge resolves Edge. On macOS Microsoft's release feed lists the current
// stable releases with their .pkg; on Windows it names the versions, and
// the content service Edge's own updater uses serves the full installer
// of any recent one with its SHA-256. The enterprise .msi the feed lists
// for Windows wraps Edge's updater in a container nothing unpacks, so it
// is not used. On Linux Microsoft's apt repository lists every stable
// build, each with its SHA-256.
func (c *Client) edge(ctx context.Context, goos string, w want) (*Release, error) {
	if goos == "linux" {
		return c.edgeLinux(ctx, w)
	}

	platform, arch := map[string]string{"darwin": "MacOS", "windows": "Windows"}[goos], map[string]string{"darwin": "universal", "windows": "x64"}[goos]
	if platform == "" {
		return nil, ErrUnsupported
	}

	// The content service serves recent Windows versions the feed no
	// longer lists.
	if w.exact != "" && goos == "windows" {
		return c.edgeWindows(ctx, w.exact)
	}

	releases, err := c.edgeReleases(ctx, platform, arch, goos)
	if err != nil {
		return nil, err
	}

	l, err := selectEdgeRelease(releases, w, goos)
	if err != nil {
		return nil, err
	}

	if goos == "windows" {
		return c.edgeWindows(ctx, l.version)
	}

	return &Release{
		Browser: Edge,
		OS:      goos,
		Version: l.version,
		URL:     l.url,
		SHA256:  l.sha256,
		Kind:    "pkg",
	}, nil
}

// EdgeWindowsVersion is the Edge version Windows should have for want,
// from Microsoft's release feed alone: the content service's certificate
// chain is incomplete, and resolving the version needs no installer
// lookup. An exact want is returned as given; otherwise it is the current
// stable release the feed lists for Windows.
func (c *Client) EdgeWindowsVersion(ctx context.Context, want string) (string, error) {
	w, err := parseWant(want)
	if err != nil {
		return "", err
	}

	if w.exact != "" {
		return w.exact, nil
	}

	releases, err := c.edgeReleases(ctx, "Windows", "x64", "windows")
	if err != nil {
		return "", fmt.Errorf("%s %s for windows: %w", Edge, w, err)
	}

	l, err := selectEdgeRelease(releases, w, "windows")
	if err != nil {
		return "", fmt.Errorf("%s %s for windows: %w", Edge, w, err)
	}

	return l.version, nil
}

type edgeRelease struct {
	version, url, sha256 string
}

// edgeReleases are the Edge releases Microsoft's feed lists for platform
// and arch, newest first.
func (c *Client) edgeReleases(ctx context.Context, platform, arch, goos string) ([]edgeRelease, error) {
	var feed edgeProducts
	if err := c.getJSON(ctx, c.edgeProducts, &feed); err != nil {
		return nil, err
	}

	var releases []edgeRelease

	for _, p := range feed {
		if p.Product != "Stable" {
			continue
		}

		for _, r := range p.Releases {
			if r.Platform != platform || r.Architecture != arch {
				continue
			}

			l := edgeRelease{version: r.ProductVersion}

			for _, a := range r.Artifacts {
				if a.ArtifactName == "pkg" && a.HashAlgorithm == "SHA256" {
					l.url, l.sha256 = a.Location, strings.ToLower(a.Hash)
				}
			}

			// A Mac release without its .pkg is withdrawn.
			if goos == "darwin" && l.url == "" {
				continue
			}

			releases = append(releases, l)
		}
	}

	slices.SortFunc(releases, func(a, b edgeRelease) int {
		return compareVersions(b.version, a.version)
	})

	return releases, nil
}

// selectEdgeRelease picks the release w asks for from releases, or
// returns the versions the feed listed in its error.
func selectEdgeRelease(releases []edgeRelease, w want, goos string) (edgeRelease, error) {
	var versions []string

	for _, l := range releases {
		if !w.matches(l.version, majorOf(l.version)) {
			versions = append(versions, l.version)
			continue
		}

		return l, nil
	}

	if goos == "windows" && w.major != 0 {
		return edgeRelease{}, fmt.Errorf("the Edge feed on Windows lists only Microsoft's current stable (%s): name an older build as an exact version (-version edge-windows=%d.0.x.y)", strings.Join(versions, ", "), w.major)
	}

	return edgeRelease{}, fmt.Errorf("only %s in Microsoft's Edge feed", strings.Join(versions, ", "))
}

// edgeLinux resolves Edge on Linux from Microsoft's apt repository, whose
// index lists every recent microsoft-edge-stable package with its
// SHA-256; the newest version matching w wins.
func (c *Client) edgeLinux(ctx context.Context, w want) (*Release, error) {
	index, err := c.get(ctx, c.edgeApt+"dists/stable/main/binary-amd64/Packages")
	if err != nil {
		return nil, err
	}

	packages := aptPackages(index, "microsoft-edge-stable")
	if len(packages) == 0 {
		return nil, errors.New("no microsoft-edge-stable in Microsoft's Edge apt repository")
	}

	var (
		chosen  map[string]string
		version string
		all     []string
	)

	for _, pkg := range packages {
		v, _, _ := strings.Cut(pkg["Version"], "-")

		all = append(all, v)

		if !w.matches(v, majorOf(v)) {
			continue
		}

		if chosen == nil || compareVersions(v, version) > 0 {
			chosen, version = pkg, v
		}
	}

	if chosen == nil {
		newestFirst(all)

		return nil, fmt.Errorf("no microsoft-edge-stable matching %s in Microsoft's Edge apt repository (newest %s)", w, all[0])
	}

	if chosen["Filename"] == "" || chosen["SHA256"] == "" {
		return nil, fmt.Errorf("no file or SHA-256 for microsoft-edge-stable %s in Microsoft's Edge apt index", version)
	}

	return &Release{
		Browser: Edge,
		OS:      "linux",
		Version: version,
		URL:     c.edgeApt + chosen["Filename"],
		SHA256:  strings.ToLower(chosen["SHA256"]),
		Kind:    "deb",
	}, nil
}

// edgeFile is a file the content service offers for a version.
type edgeFile struct {
	FileID string `json:"FileId"` //nolint:tagliatelle // the service's key
	URL    string `json:"Url"`    //nolint:tagliatelle // the service's key
	Hashes struct {
		SHA256 string `json:"Sha256"` //nolint:tagliatelle // the service's key
	} `json:"Hashes"` //nolint:tagliatelle // the service's key
}

// edgeWindows asks the content service for version's full 64-bit
// installer. The service answers over HTTPS with the file's SHA-256, but
// its download URL is plain HTTP, as Edge's updater fetches it: the
// download host's certificate names another host. The digest, and the
// installer's Authenticode signature (verify), stand for its integrity.
func (c *Client) edgeWindows(ctx context.Context, version string) (*Release, error) {
	url := c.edgeContent + "msedge-stable-win-x64/versions/" + version + "/files?action=GenerateDownloadInfo&foregroundPriority=true"

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader([]byte(`{"targetingAttributes":{}}`)))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")

	body, err := c.fetch(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("asking Edge's content service: %w", err)
	}

	var files []edgeFile
	if err := json.Unmarshal(body, &files); err != nil {
		return nil, fmt.Errorf("reading Edge's content service's answer: %w", err)
	}

	name := "MicrosoftEdge_X64_" + version + ".exe"
	for _, f := range files {
		if f.FileID != name {
			continue
		}

		sum, err := base64.StdEncoding.DecodeString(f.Hashes.SHA256)
		if err != nil || len(sum) != 32 {
			return nil, fmt.Errorf("SHA-256 %q of %s from Edge's content service", f.Hashes.SHA256, name)
		}

		return &Release{
			Browser: Edge,
			OS:      "windows",
			Version: version,
			URL:     f.URL,
			SHA256:  hex.EncodeToString(sum),
			Kind:    "exe",
		}, nil
	}

	return nil, fmt.Errorf("no %s from Edge's content service (%d files): too old, or no such version", name, len(files))
}
