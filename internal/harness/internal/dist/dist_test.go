package dist

import (
	"archive/zip"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// vendor serves the vendors' endpoints from fixtures: Google's update
// server answers each targetversionprefix from served.
func vendor(t *testing.T, served map[string]string, files map[string]string) *Client {
	t.Helper()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /omaha", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		_, rest, _ := strings.Cut(string(body), `targetversionprefix="`)
		prefix, _, _ := strings.Cut(rest, `"`)

		version, ok := served[prefix]
		if !ok {
			_, _ = io.WriteString(w, `<response><app status="ok"><updatecheck status="noupdate"/></app></response>`)
			return
		}

		_, _ = io.WriteString(w, `<response><app status="ok"><updatecheck status="ok"><urls><url codebase="http://dl.google.com/x/"/><url codebase="https://dl.google.com/x/"/></urls>`+
			`<manifest version="`+version+`"><packages><package name="GoogleChrome-`+version+`.dmg" hash_sha256="ABCD"/></packages></manifest></updatecheck></app></response>`)
	})

	for path, body := range files {
		mux.HandleFunc("GET "+path, func(w http.ResponseWriter, _ *http.Request) {
			_, _ = io.WriteString(w, body)
		})
	}

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	return &Client{
		HTTP:           srv.Client(),
		omaha:          srv.URL + "/omaha",
		chromiumDash:   srv.URL + "/dash",
		chromeApt:      srv.URL + "/apt/",
		edgeProducts:   srv.URL + "/edge",
		braveReleases:  srv.URL + "/brave",
		firefoxDetails: srv.URL + "/ff/",
		firefoxArchive: srv.URL + "/archive/",
	}
}

func TestChromeNewestDuringRollout(t *testing.T) {
	// chromiumdash calls 160 stable, but Google's update server does not
	// serve it to a new install yet: the newest it serves is 159's.
	c := vendor(t, map[string]string{"159.": "159.0.8154.59"}, map[string]string{
		"/dash": `[{"version":"160.0.8195.19"}]`,
	})

	r, err := c.Resolve(t.Context(), Chrome, "darwin", "")
	if err != nil {
		t.Fatal(err)
	}

	if r.Version != "159.0.8154.59" || r.URL != "https://dl.google.com/x/GoogleChrome-159.0.8154.59.dmg" || r.SHA256 != "abcd" || r.Kind != "dmg" {
		t.Errorf("got %+v", r)
	}
}

func TestChromeExactNotServed(t *testing.T) {
	// A prefix the server answers with another version is no match.
	c := vendor(t, map[string]string{"159.0.8154": "159.0.8154.59"}, nil)

	if r, err := c.Resolve(t.Context(), Chrome, "windows", "159.0.8154"); err == nil {
		t.Errorf("got %+v, want an error", r)
	}
}

const aptIndex = `Package: google-chrome-beta
Version: 160.0.8195.19-1
Filename: pool/main/g/google-chrome-beta/google-chrome-beta_160.0.8195.19-1_amd64.deb
SHA256: 1111

Package: google-chrome-stable
Version: 159.0.8154.58-1
Filename: pool/main/g/google-chrome-stable/google-chrome-stable_159.0.8154.58-1_amd64.deb
SHA256: 2222
`

func TestChromeLinux(t *testing.T) {
	c := vendor(t, nil, map[string]string{"/apt/dists/stable/main/binary-amd64/Packages": aptIndex})

	r, err := c.Resolve(t.Context(), Chrome, "linux", "159")
	if err != nil {
		t.Fatal(err)
	}

	if r.Version != "159.0.8154.58" || !strings.HasSuffix(r.URL, "/apt/pool/main/g/google-chrome-stable/google-chrome-stable_159.0.8154.58-1_amd64.deb") || r.SHA256 != "2222" {
		t.Errorf("got %+v", r)
	}

	// The beta's stanza is not the stable one, and older majors are gone.
	if r, err := c.Resolve(t.Context(), Chrome, "linux", "158"); err == nil {
		t.Errorf("158: got %+v, want an error", r)
	}
}

const braveReleases = `[
 {"tag_name":"v1.102.10","name":"Beta v1.102.10 (Chromium 160.0.8195.19)","prerelease":true,"assets":[]},
 {"tag_name":"v1.101.63","name":"Release v1.101.63 (Chromium 159.0.8154.59)","assets":[
  {"name":"brave-v1.101.63-win32-x64.zip","browser_download_url":"https://github.com/z1.zip","digest":"sha256:AA11"}]},
 {"tag_name":"v1.100.62","name":"Release v1.100.62 (Chromium 158.0.8127.108)","assets":[
  {"name":"brave-v1.100.62-win32-x64.zip","browser_download_url":"https://github.com/z2.zip","digest":"sha256:BB22"}]}
]`

func TestBrave(t *testing.T) {
	c := vendor(t, nil, map[string]string{
		"/brave": braveReleases,
		// Older than the newest releases' page: found by its tag.
		"/brave/tags/v1.99.55": `{"tag_name":"v1.99.55","name":"Release v1.99.55 (Chromium 157.0.8103.39) ","assets":[
		 {"name":"brave-v1.99.55-win32-x64.zip","browser_download_url":"https://github.com/z3.zip","digest":"sha256:CC33"}]}`,
		"/brave/tags/v1.102.10": `{"tag_name":"v1.102.10","name":"Beta v1.102.10 (Chromium 160.0.8195.19)","prerelease":true,"assets":[]}`,
	})

	for want, version := range map[string]string{"": "1.101.63", "158": "1.100.62", "1.99.55": "1.99.55"} {
		r, err := c.Resolve(t.Context(), Brave, "windows", want)
		if err != nil {
			t.Fatalf("%q: %v", want, err)
		}

		if r.Version != version {
			t.Errorf("%q: got %s, want %s", want, r.Version, version)
		}
	}

	r, err := c.Resolve(t.Context(), Brave, "windows", "158")
	if err != nil {
		t.Fatal(err)
	}

	// Profiles are named by Chromium's major.
	if r.Major() != "158" || r.SHA256 != "bb22" || r.Kind != "zip" {
		t.Errorf("got %+v, major %s", r, r.Major())
	}

	if r, err := c.Resolve(t.Context(), Brave, "windows", "160"); err == nil {
		t.Errorf("160, only a beta: got %+v, want an error", r)
	}

	if r, err := c.Resolve(t.Context(), Brave, "windows", "1.102.10"); err == nil {
		t.Errorf("1.102.10, a beta: got %+v, want an error", r)
	}

	if r, err := c.Resolve(t.Context(), Brave, "windows", "1.98.1"); err == nil {
		t.Errorf("1.98.1, no such tag: got %+v, want an error", r)
	}
}

func TestFirefox(t *testing.T) {
	c := vendor(t, nil, map[string]string{
		"/ff/firefox.json": `{"releases":{
			"firefox-161.0":{"version":"161.0","category":"major"},
			"firefox-161.0.1":{"version":"161.0.1","category":"stability"},
			"firefox-161.0b9":{"version":"161.0b9","category":"dev"},
			"firefox-161.0esr":{"version":"161.0esr","category":"esr"}}}`,
		"/archive/161.0.1/SHA256SUMS": "c0ffee  linux-x86_64/en-US/firefox-161.0.1.tar.bz2\nbeef  mac/en-US/Firefox 161.0.1.dmg\n",
	})

	r, err := c.Resolve(t.Context(), Firefox, "linux", "161")
	if err != nil {
		t.Fatal(err)
	}

	if r.Version != "161.0.1" || r.Kind != "tar.bz2" || r.SHA256 != "c0ffee" {
		t.Errorf("got %+v", r)
	}

	r, err = c.Resolve(t.Context(), Firefox, "darwin", "161.0.1")
	if err != nil {
		t.Fatal(err)
	}

	if !strings.HasSuffix(r.URL, "/archive/161.0.1/mac/en-US/Firefox%20161.0.1.dmg") || r.SHA256 != "beef" {
		t.Errorf("got %+v", r)
	}
}

func TestEdgeMacSkipsWithdrawn(t *testing.T) {
	c := vendor(t, nil, map[string]string{"/edge": `[{"Product":"Stable","Releases":[
		{"Platform":"MacOS","Architecture":"universal","ProductVersion":"160.0.4430.10","Artifacts":[]},
		{"Platform":"MacOS","Architecture":"universal","ProductVersion":"159.0.4402.55","Artifacts":[
			{"ArtifactName":"pkg","Location":"https://msedge/e.pkg","Hash":"ABC","HashAlgorithm":"SHA256"}]},
		{"Platform":"Windows","Architecture":"x64","ProductVersion":"161.0.1.1","Artifacts":[]}]}]`})

	r, err := c.Resolve(t.Context(), Edge, "darwin", "")
	if err != nil {
		t.Fatal(err)
	}

	if r.Version != "159.0.4402.55" || r.SHA256 != "abc" || r.Kind != "pkg" {
		t.Errorf("got %+v", r)
	}
}

func TestUnpackZipRefusesEscape(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "b.zip")

	f, err := os.Create(file)
	if err != nil {
		t.Fatal(err)
	}

	zw := zip.NewWriter(f)
	if _, err := zw.Create("../outside.exe"); err != nil {
		t.Fatal(err)
	}

	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}

	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	dst := filepath.Join(dir, "dst")
	if _, err := unpackZip(&Release{Browser: Brave}, file, dst); err == nil {
		t.Error("unpacked an entry outside its directory")
	}

	if _, err := os.Stat(filepath.Join(dir, "outside.exe")); err == nil {
		t.Error("wrote outside the directory")
	}
}
