package dist

import (
	"bufio"
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"
)

// omahaApp is how Google's update server knows Chrome on an OS: the app
// ID, and the platform, OS version and architecture of a machine asking.
// The Mac's build is universal; Windows' is the 64-bit x86 one the PC runs.
type omahaApp struct {
	appID     string
	platform  string
	osVersion string
	arch      string
	// dash is chromiumdash's name for the platform.
	dash string
}

var omahaApps = map[string]omahaApp{
	"darwin": {
		appID:     "com.google.Chrome",
		platform:  "mac",
		osVersion: "26.0",
		arch:      "arm64",
		dash:      "Mac",
	},
	"windows": {
		appID:     "{8A69D345-D564-463C-AFF1-A69D9E530F96}",
		platform:  "win",
		osVersion: "10.0",
		arch:      "x64",
		dash:      "Windows",
	},
}

// rolloutMajors is how many majors below the newest stable one Resolve
// tries for the newest Chrome: a new major is stable on chromiumdash for
// days before Google's update server serves it to a fresh install (a
// staged rollout), and until then the newest it serves is the previous
// major's.
const rolloutMajors = 1

// chrome resolves Chrome. On macOS and Windows Google's update server
// serves every recent version by prefix (targetversionprefix, the
// TargetVersionPrefix policy's mechanism), with each download's SHA-256.
// On Linux Google publishes Chrome only through its apt repository, whose
// index lists the current stable alone.
func (c *Client) chrome(ctx context.Context, goos string, w want) (*Release, error) {
	if goos == "linux" {
		return c.chromeLinux(ctx, w)
	}

	app, ok := omahaApps[goos]
	if !ok {
		return nil, ErrUnsupported
	}

	var prefixes []string

	switch {
	case w.exact != "":
		prefixes = []string{w.exact}
	case w.major != 0:
		prefixes = []string{strconv.Itoa(w.major) + "."}
	default:
		stable, err := c.chromeStable(ctx, app.dash)
		if err != nil {
			return nil, err
		}

		for m := majorOf(stable); m >= majorOf(stable)-rolloutMajors; m-- {
			prefixes = append(prefixes, strconv.Itoa(m)+".")
		}
	}

	for _, p := range prefixes {
		r, err := c.omahaCheck(ctx, goos, app, p)
		if err != nil {
			return nil, err
		}

		if r != nil && w.matches(r.Version, majorOf(r.Version)) {
			return r, nil
		}
	}

	return nil, fmt.Errorf("no Chrome %s for a new install from Google's update server (tried prefixes %s); a major still rolling out is served to some installs only",
		w, strings.Join(prefixes, ", "))
}

// chromeStable is chromiumdash's current stable Chrome on platform.
func (c *Client) chromeStable(ctx context.Context, platform string) (string, error) {
	var releases []struct {
		Version string `json:"version"`
	}

	if err := c.getJSON(ctx, c.chromiumDash+"?channel=Stable&num=1&platform="+platform, &releases); err != nil {
		return "", err
	}

	if len(releases) == 0 || releases[0].Version == "" {
		return "", fmt.Errorf("chromiumdash lists no stable Chrome for %s", platform)
	}

	return releases[0].Version, nil
}

// omahaResponse is what Google's update server answers an update check
// with (Omaha protocol 3).
type omahaResponse struct {
	Apps []struct {
		Status      string `xml:"status,attr"`
		UpdateCheck struct {
			Status string `xml:"status,attr"`
			URLs   []struct {
				Codebase string `xml:"codebase,attr"`
			} `xml:"urls>url"`
			Manifest struct {
				Version  string `xml:"version,attr"`
				Packages []struct {
					Name   string `xml:"name,attr"`
					SHA256 string `xml:"hash_sha256,attr"`
				} `xml:"packages>package"`
			} `xml:"manifest"`
		} `xml:"updatecheck"`
	} `xml:"app"`
}

// omahaCheck asks Google's update server for the newest Chrome whose
// version starts with prefix, as a machine without Chrome would: nil if
// it serves none.
func (c *Client) omahaCheck(ctx context.Context, goos string, app omahaApp, prefix string) (*Release, error) {
	var body bytes.Buffer

	body.WriteString(`<?xml version="1.0" encoding="UTF-8"?><request protocol="3.0" ismachine="1">`)
	fmt.Fprintf(&body, `<os platform="%s" version="%s" arch="%s"/>`, app.platform, app.osVersion, app.arch)
	fmt.Fprintf(&body, `<app appid="%s" version="0.0.0.0" lang="en-us"><updatecheck targetversionprefix="`, app.appID)

	if err := xml.EscapeText(&body, []byte(prefix)); err != nil {
		return nil, err
	}

	body.WriteString(`"/></app></request>`)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.omaha, &body)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/xml")

	data, err := c.fetch(ctx, req)
	if err != nil {
		return nil, err
	}

	var resp omahaResponse
	if err := xml.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("reading Google's update server's answer: %w", err)
	}

	if len(resp.Apps) != 1 {
		return nil, fmt.Errorf("an answer for %d apps from Google's update server", len(resp.Apps))
	}

	check := resp.Apps[0].UpdateCheck
	if check.Status != "ok" {
		// noupdate: nothing with that prefix for a new install.
		return nil, nil //nolint:nilnil // none served is no error
	}

	pkgs := check.Manifest.Packages
	if len(pkgs) != 1 || pkgs[0].SHA256 == "" {
		return nil, fmt.Errorf("%d packages in the manifest of Chrome %s from Google's update server, want one with a SHA-256", len(pkgs), check.Manifest.Version)
	}

	var base string

	for _, u := range check.URLs {
		if strings.HasPrefix(u.Codebase, "https://dl.google.com/") {
			base = u.Codebase
			break
		}
	}

	if base == "" {
		return nil, errors.New("no https://dl.google.com/ URL from Google's update server")
	}

	kind := strings.TrimPrefix(path.Ext(pkgs[0].Name), ".")
	if kind != "dmg" && kind != "exe" {
		return nil, fmt.Errorf("%s from Google's update server, not a .dmg or .exe", pkgs[0].Name)
	}

	return &Release{
		Browser: Chrome,
		OS:      goos,
		Version: check.Manifest.Version,
		URL:     base + url.PathEscape(pkgs[0].Name),
		SHA256:  strings.ToLower(pkgs[0].SHA256),
		Kind:    kind,
	}, nil
}

// chromeLinux resolves Chrome on Linux from Google's apt repository, whose
// index lists only the current stable google-chrome-stable package.
func (c *Client) chromeLinux(ctx context.Context, w want) (*Release, error) {
	index, err := c.get(ctx, c.chromeApt+"dists/stable/main/binary-amd64/Packages")
	if err != nil {
		return nil, err
	}

	packages := aptPackages(index, "google-chrome-stable")
	if len(packages) == 0 {
		return nil, errors.New("no google-chrome-stable in Google's apt repository")
	}

	var (
		pkg     map[string]string
		version string
		listed  []string
	)

	for _, p := range packages {
		// Debian's revision: 159.0.8154.58-1.
		v, _, _ := strings.Cut(p["Version"], "-")

		listed = append(listed, v)

		if !w.matches(v, majorOf(v)) {
			continue
		}

		if pkg == nil || compareVersions(v, version) > 0 {
			pkg, version = p, v
		}
	}

	if pkg == nil {
		return nil, fmt.Errorf("google's apt repository lists only %s, none matching %s", strings.Join(listed, ", "), w)
	}

	if pkg["Filename"] == "" || pkg["SHA256"] == "" {
		return nil, fmt.Errorf("no file or SHA-256 for google-chrome-stable %s in Google's apt index", version)
	}

	return &Release{
		Browser: Chrome,
		OS:      "linux",
		Version: version,
		URL:     c.chromeApt + pkg["Filename"],
		SHA256:  strings.ToLower(pkg["SHA256"]),
		Kind:    "deb",
	}, nil
}

// aptPackages are the fields of each stanza named name in an apt Packages
// index, in index order.
func aptPackages(index []byte, name string) []map[string]string {
	var out []map[string]string

	fields := map[string]string{}
	sc := bufio.NewScanner(bytes.NewReader(index))

	flush := func() {
		if fields["Package"] == name {
			out = append(out, fields)
		}

		fields = map[string]string{}
	}

	for sc.Scan() {
		line := sc.Text()
		if line == "" {
			flush()

			continue
		}

		if k, v, ok := strings.Cut(line, ": "); ok && !strings.HasPrefix(line, " ") {
			fields[k] = v
		}
	}

	if fields["Package"] == name {
		out = append(out, fields)
	}

	return out
}
