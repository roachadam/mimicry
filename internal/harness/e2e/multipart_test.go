package e2e

import (
	"bytes"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/roachadam/mimicry"
	"github.com/roachadam/mimicry/internal/harness/internal/capture"
	"github.com/roachadam/mimicry/internal/harness/internal/server"
	"github.com/roachadam/mimicry/profile"
)

// multipartType is the Content-Type of every multipart body captured,
// before its boundary.
const multipartType = "multipart/form-data; boundary="

// Every POST of the multipart page, made by mimicry with the body
// mimicry.NewMultipartWriter writes of the page's entries, is the
// browser's: FormData by fetch() and XHR, and the form's POST, byte for
// byte but the boundary (names and file names escaped, line endings,
// part types, the closing delimiter), with its Content-Type and its
// Content-Length. And the boundaries NewMultipartWriter draws are drawn as
// the browser's: the same prefix and characters, each character and each
// length as often as in the captures' boundaries, within six standard
// deviations.
func TestMultipartMatchesBrowser(t *testing.T) {
	for _, name := range testProfiles(t) {
		t.Run(name, func(t *testing.T) {
			p, err := loadProfile(name)
			if err != nil {
				t.Fatal(err)
			}

			want, err := loadPages(t, p, server.Multipart.Name, ".pagetrace.json.gz")
			if err != nil {
				t.Fatal(err)
			}

			prof := checked(p)
			s := startPage(t, p, server.Multipart)

			hosts, _, _ := server.Multipart.MultiHost()
			page := s.url(hosts[0], "/")
			s.send(http.MethodGet, page, mimicry.Request{}, nil, "")

			from, err := url.Parse(page)
			if err != nil {
				t.Fatal(err)
			}

			for _, st := range server.MultipartSteps() {
				body, contentType := multipartBody(t, prof, st)

				r := mimicry.Request{
					Kind: map[string]mimicry.Kind{"fetch": mimicry.Fetch, "boundary": mimicry.Fetch, "xhr": mimicry.XHR, "form": mimicry.Navigate}[st.API],
					From: from,
				}
				h := http.Header{
					"Content-Type": {contentType},
				}

				if st.API == "form" {
					// The page's script submits it: no user activation,
					// so no Sec-Fetch-User.
					h["Sec-Fetch-User"] = nil
				}

				s.send(http.MethodPost, s.url(hosts[0], "/mp/"+st.Label), r, h, body)
			}

			got := s.finish(s.url(hosts[0], "/done"))

			for _, st := range server.MultipartSteps() {
				path := "/mp/" + st.Label

				g, ok := multipartSent(got, path)
				if !ok {
					t.Errorf("%s: mimicry sent no body", path)

					continue
				}

				for i, sample := range want {
					w, ok := multipartSent(sample, path)
					if !ok {
						t.Fatalf("%s: browser sample %d sent no body", path, i+1)
					}

					if g.contentType != w.contentType || g.body != w.body || g.length != w.length {
						t.Errorf("%s, against sample %d:\n got %s, content-length %s, %q\nwant %s, content-length %s, %q", path, i+1, g.contentType, g.length, g.body, w.contentType, w.length, w.body)
					}
				}
			}

			checkBoundaries(t, prof, want)
		})
	}
}

// multipartBody is the body of step st, the page's entries written by
// mimicry.NewMultipartWriter as the page's FormData or form has them, and
// its Content-Type.
func multipartBody(t *testing.T, p profile.Profile, st server.MultipartStep) (string, string) {
	t.Helper()

	var b bytes.Buffer

	w, err := mimicry.NewMultipartWriter(&b, p)
	if err != nil {
		t.Fatal(err)
	}

	entries := server.MultipartEntries()
	if st.API == "boundary" {
		entries = entries[:1]
	}

	for _, e := range entries {
		switch {
		case !e.File:
			err = w.WriteField(e.Name, e.Value)
		case e.Blob && st.API == "form":
			// A form's file input takes Files only.
			continue
		default:
			fileName := e.FileName
			if e.Blob {
				fileName = "blob"
			}

			var f io.Writer
			if f, err = w.CreateFormFile(e.Name, fileName, e.Type); err == nil {
				_, err = io.WriteString(f, e.Content)
			}
		}

		if err != nil {
			t.Fatal(err)
		}
	}

	if err := w.Close(); err != nil {
		t.Fatal(err)
	}

	return b.String(), w.FormDataContentType()
}

// multipartPost is what one POST sent: its Content-Type and body with the
// boundary written <B>, and its content-length header.
type multipartPost struct {
	contentType, body, length string
	boundary                  string
}

// multipartSent is page's request for path, if it has one with a
// multipart Content-Type.
func multipartSent(page *capture.Page, path string) (multipartPost, bool) {
	for _, tr := range page.H2 {
		for _, r := range tr.Requests {
			if r.Path != path {
				continue
			}

			var out multipartPost

			for _, ins := range r.Instructions {
				switch ins.Name {
				case "content-type":
					out.contentType = ins.Value
				case "content-length":
					out.length = ins.Value
				}
			}

			b, ok := strings.CutPrefix(out.contentType, multipartType)
			if !ok || b == "" {
				return multipartPost{}, false
			}

			out.boundary = b
			out.contentType = multipartType + "<B>"
			out.body = strings.ReplaceAll(string(r.Body), b, "<B>")

			switch out.length {
			case "":
				out.length = "none"
			case strconv.Itoa(len(r.Body)):
				out.length = "the body's"
			default:
				out.length += ", not the body's " + strconv.Itoa(len(r.Body))
			}

			return out, true
		}
	}

	return multipartPost{}, false
}

// checkBoundaries compares the boundaries mimicry.NewMultipartWriter
// draws for p with every boundary of the browser's samples.
func checkBoundaries(t *testing.T, p profile.Profile, samples []*capture.Page) {
	t.Helper()

	var browser []string

	for _, page := range samples {
		for _, st := range server.MultipartSteps() {
			if w, ok := multipartSent(page, "/mp/"+st.Label); ok {
				browser = append(browser, w.boundary)
			}
		}
	}

	const draws = 20000

	ours := make([]string, draws)
	for i := range ours {
		w, err := mimicry.NewMultipartWriter(io.Discard, p)
		if err != nil {
			t.Fatal(err)
		}

		ours[i] = w.Boundary()
	}

	prefix := commonPrefix(browser)
	if got := commonPrefix(ours); got != prefix {
		t.Errorf("boundaries start %q, the browser's %q", got, prefix)

		return
	}

	chars := func(bs []string) (map[string]int, int) {
		counts, total := map[string]int{}, 0

		for _, b := range bs {
			total += len(b) - len(prefix)

			for i := len(prefix); i < len(b); i++ {
				counts[b[i:i+1]]++
			}
		}

		return counts, total
	}

	lengths := func(bs []string) (map[int]int, int) {
		counts := map[int]int{}
		for _, b := range bs {
			counts[len(b)-len(prefix)]++
		}

		return counts, len(bs)
	}

	gc, gn := chars(ours)
	wc, wn := chars(browser)
	compareShares(t, "character", gc, gn, wc, wn)

	gl, gln := lengths(ours)
	wl, wln := lengths(browser)
	compareShares(t, "length", gl, gln, wl, wln)
}

// compareShares fails for each key whose share of got (of n) differs from
// its share of want (of m) by more than six standard deviations.
func compareShares[K comparable](t *testing.T, what string, got map[K]int, n int, want map[K]int, m int) {
	t.Helper()

	keys := map[K]bool{}
	for k := range got {
		keys[k] = true
	}

	for k := range want {
		keys[k] = true
	}

	for k := range keys {
		g, w := float64(got[k])/float64(n), float64(want[k])/float64(m)
		pooled := float64(got[k]+want[k]) / float64(n+m)
		sd := math.Sqrt(pooled * (1 - pooled) * (1/float64(n) + 1/float64(m)))

		if math.Abs(g-w) > 6*sd {
			t.Errorf("%s %q: %.4f of mimicry's boundaries' (%d of %d), %.4f of the browser's (%d of %d)", what, fmt.Sprint(k), g, got[k], n, w, want[k], m)
		}
	}
}

func commonPrefix(ss []string) string {
	if len(ss) == 0 {
		return ""
	}

	prefix := ss[0]
	for _, s := range ss[1:] {
		for !strings.HasPrefix(s, prefix) {
			prefix = prefix[:len(prefix)-1]
		}
	}

	return prefix
}
