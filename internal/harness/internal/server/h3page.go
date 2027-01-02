package server

import (
	"errors"
	"fmt"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"golang.org/x/net/http2/hpack"

	"github.com/roachadam/mimicry/internal/harness/internal/capture"
	"github.com/roachadam/mimicry/internal/harness/internal/quictrace"
	"github.com/roachadam/mimicry/profile"
)

// The h3 pages' hosts: the page's own site and another site. Both
// advertise HTTP/3 on every response, over TCP and QUIC alike.
const (
	h3Host      = "www.h3-a.test"
	h3CrossSite = "www.h3-b.test"
)

// H3Discovery is the h3-discovery scenario: every response advertises
// HTTP/3, then spaced requests, a second page, another site, a GOAWAY and an
// idle spell show when each browser moves to HTTP/3 and whether it races
// TCP. Its server allows no QPACK dynamic table. See H3DiscoverySteps.
var H3Discovery = &Scenario{
	Name: "h3-discovery",
	Doc:  "HTTP/3 discovery: Alt-Svc on every response, then subresources, fetches and a POST spaced in time, a second page, a cross-site host, a GOAWAY and a 35 s idle: when each browser switches to QUIC, whether it races TCP, its QUIC Initial, transport parameters, HTTP/3 SETTINGS and requests",
	multi: h3Page{
		fixedHosts: fixedHosts{
			names: []string{
				h3Host,
				h3CrossSite,
			},
			runFor: 65 * time.Second,
		},
		steps: H3DiscoverySteps,
	},
	h3: &h3Server{},
}

// H3Quit is the h3-quit scenario: a fetch to each site over HTTP/3, then
// the capture tool quits the browser, so the page's QUIC connections show
// how the browser closes connections that are still open as it exits.
var H3Quit = &Scenario{
	Name: "h3-quit",
	Doc:  "HTTP/3 at browser exit: a warm-up and a fetch to each of two sites, then the browser quits with both QUIC connections open: its CONNECTION_CLOSE (frame type, error code, reason) and whether an ACK goes with it",
	multi: h3Page{
		fixedHosts: fixedHosts{
			names: []string{
				h3Host,
				h3CrossSite,
			},
			runFor: 15 * time.Second,
		},
		steps: H3QuitSteps,
	},
	h3:           &h3Server{},
	quitsBrowser: true,
}

// H3QuitSteps lists the h3-quit page's requests: a warm-up to each site
// (over TCP, which advertises HTTP/3), then a fetch to each over HTTP/3.
func H3QuitSteps() []H3Step {
	return []H3Step{
		{Label: "warm.so", Kind: "fetch", Host: h3Host, Page: "/"},
		{Label: "warm.cs", Kind: "fetch", Host: h3CrossSite, Mode: "no-cors", Credentials: "include", Page: "/"},
		{Label: "fetch.so", Kind: "fetch", Host: h3Host, Page: "/", PauseMillis: 2000},
		{Label: "fetch.cs", Kind: "fetch", Host: h3CrossSite, Mode: "no-cors", Credentials: "include", Page: "/", PauseMillis: 500},
	}
}

// H3Page is the h3-page scenario: every request kind over HTTP/3 (see
// H3PageSteps), for header lists, priorities and QPACK encoding. Its server
// allows a 64 KiB QPACK dynamic table and 100 blocked streams (quiche's
// defaults), so the browser's encoder may use it.
var H3Page = &Scenario{
	Name: "h3-page",
	Doc:  "request kinds over HTTP/3 (navigation, scripts, styles, images by priority, fetch GET/POST, XHR, beacon, iframe, font, cross-site): header lists, priorities and PRIORITY_UPDATE, QPACK with a 64 KiB dynamic table allowed",
	multi: h3Page{
		fixedHosts: fixedHosts{
			names: []string{
				h3Host,
				h3CrossSite,
			},
			runFor: 30 * time.Second,
		},
		steps: H3PageSteps,
	},
	h3: &h3Server{
		settings: [][2]uint64{
			{quictrace.SettingQPACKMaxTableCapacity, 64 << 10},
			{quictrace.SettingQPACKBlockedStreams, 100},
		},
	},
}

// H3ProfileCaptures returns p's existing h3-discovery and h3-page captures
// in dir (own or inherited, with and without -h3-local-roots): what a
// profile's QUIC and HTTP/3 sections are generated from.
func H3ProfileCaptures(dir string, p *profile.Spec) ([]capture.File, error) {
	return existingCaptures(dir, p, H3Discovery, H3Page)
}

// H3EdgeCaptures is H3ProfileCaptures for the edge scenarios h3gen reads
// (loss recovery, fallback, version negotiation, credit, key updates, early
// data, STREAMS_BLOCKED). h3-v2 is left out: only internal/quic and
// internal/harness/e2e check it.
func H3EdgeCaptures(dir string, p *profile.Spec) ([]capture.File, error) {
	return existingCaptures(dir, p, H3Blackhole, H3Broken, H3VN, H3Download, H3Early, H3TooEarly, H3StreamsBlocked)
}

// H3QuitCaptures is H3ProfileCaptures for h3-quit, which h3gen reads for
// http3.shutdown alone.
func H3QuitCaptures(dir string, p *profile.Spec) ([]capture.File, error) {
	return existingCaptures(dir, p, H3Quit)
}

// H3ResumeTableCaptures is H3ProfileCaptures for h3-resume-table, which h3gen
// reads for http3.qpack.resumed alone.
func H3ResumeTableCaptures(dir string, p *profile.Spec) ([]capture.File, error) {
	return existingCaptures(dir, p, H3ResumeTable)
}

// H3LoweredCaptures is H3ProfileCaptures for the h3-lowered scenarios,
// which h3gen reads for quic.loweredLimits alone.
func H3LoweredCaptures(dir string, p *profile.Spec) ([]capture.File, error) {
	return existingCaptures(dir, p, H3Lowered, H3LoweredStreams, H3LoweredData, H3LoweredStreamData)
}

// existingCaptures returns p's existing captures of scenarios in dir,
// sorted by scenario, the -h3-local-roots one first.
func existingCaptures(dir string, p *profile.Spec, scenarios ...*Scenario) ([]capture.File, error) {
	var out []capture.File
	for _, sc := range scenarios {
		source, rw, err := capture.Inherited(p, sc.Name)
		if err != nil {
			return nil, err
		}

		for _, cond := range []string{"", ".local-roots"} {
			path := filepath.Join(dir, source+"."+sc.Name+cond+".pagetrace.json.gz")
			_, err := os.Stat(path)

			switch {
			case err == nil:
				out = append(out, capture.File{
					Path:     path,
					Scenario: sc.Name,
					Source:   source,
					Rewriter: rw,
				})

			case !errors.Is(err, fs.ErrNotExist):
				return nil, err
			}
		}
	}

	slices.SortFunc(out, func(a, b capture.File) int {
		return strings.Compare(
			strings.TrimPrefix(filepath.Base(a.Path), a.Source+"."),
			strings.TrimPrefix(filepath.Base(b.Path), b.Source+"."),
		)
	})

	return out, nil
}

// H3Step is one request of the h3 pages: a KindsStep (Host's /h3/<Label>)
// made by the document at Page, PauseMillis after the previous step
// completed (or started, if NoWait). A step with a Tag is in the markup
// instead. A "navigate" step loads its own URL as the next document (POST:
// via a form of Body's one field); otherwise a page ends by asking for /done.
type H3Step struct {
	KindsStep
	Page        string `json:"-"`
	PauseMillis int    `json:"pause"`
	// NoWait starts the next step's pause without waiting, keeping the
	// schedule; its URL gets ?t=<performance.now() ms>.
	NoWait bool `json:"nowait,omitempty"`
	// Delay holds the response back so the browser can reprioritise it.
	// CloseAfter closes the connection after answering (GOAWAY, plus
	// CONNECTION_CLOSE over HTTP/3); GoAwayTCP does so only over HTTP/2.
	Delay      time.Duration `json:"-"`
	CloseAfter bool          `json:"-"`
	GoAwayTCP  bool          `json:"-"`
	// Silence, first time over HTTP/3, leaves the request unanswered and
	// drops its connection's datagrams. Blackhole, with CloseAfter, leaves
	// every later QUIC connection unanswered.
	Silence   bool `json:"-"`
	Blackhole bool `json:"-"`
	// Download, when set, answers with that many incompressible bytes.
	Download int `json:"-"`
	// HoldBody, over HTTP/3, leaves the request's body unread that long
	// after its HEADERS, so no flow control credit returns meanwhile.
	HoldBody time.Duration `json:"-"`
	// Redirect, when set, answers 302 to the step with that label, which
	// no page makes (an empty Page): a navigation's next document is that
	// step's.
	Redirect string `json:"-"`
}

// Path is the step's path.
func (s H3Step) Path() string {
	return "/h3/" + s.Label
}

// h3Idle is the h3-discovery page's idle spell: longer than the idle
// timeout browsers announce (30 s), shorter than the server's.
const h3Idle = 35 * time.Second

// H3DiscoverySteps lists the h3-discovery page's requests in order: markup
// and spaced requests on / (over TCP), a navigation to /h3/second.so, the
// other site, a GOAWAY, and after h3Idle a fetch to each site.
func H3DiscoverySteps() []H3Step {
	const second = "/h3/second.so"

	upload := strings.Repeat("h3-discovery-", 8192/13+1)[:8192]

	return []H3Step{
		{Label: "markup-style.so", Kind: "style", Host: h3Host, Tag: `<link rel="stylesheet" href="%s">`, Page: "/"},
		{Label: "markup-script.so", Kind: "script", Host: h3Host, Tag: `<script src="%s"></script>`, Page: "/"},
		{Label: "markup-image.so", Kind: "image", Host: h3Host, Tag: `<img src="%s" alt="">`, Page: "/"},
		{Label: "fetch1.so", Kind: "fetch", Host: h3Host, Page: "/", PauseMillis: 1000},
		{Label: "image1.so", Kind: "image", Host: h3Host, Page: "/", PauseMillis: 1000},
		{Label: "script1.so", Kind: "script", Host: h3Host, Page: "/", PauseMillis: 1000},
		{Label: "post1.so", Kind: "fetch", Host: h3Host, Method: "POST", Body: upload, Page: "/", PauseMillis: 1000},
		{Label: "fetch2.so", Kind: "fetch", Host: h3Host, Page: "/", PauseMillis: 2000},
		{Label: "second.so", Kind: "navigate", Host: h3Host, Page: "/", PauseMillis: 1000},
		{Label: "markup-image2.so", Kind: "image", Host: h3Host, Tag: `<img src="%s" alt="">`, Page: second},
		{Label: "fetch3.so", Kind: "fetch", Host: h3Host, Page: second, PauseMillis: 1000},
		{Label: "xfetch1.cs", Kind: "fetch", Host: h3CrossSite, Mode: "no-cors", Credentials: "include", Page: second, PauseMillis: 1000},
		{Label: "ximage1.cs", Kind: "image", Host: h3CrossSite, Page: second, PauseMillis: 1000},
		{Label: "xfetch2.cs", Kind: "fetch", Host: h3CrossSite, Mode: "no-cors", Credentials: "include", Page: second, PauseMillis: 2000},
		{Label: "goaway.so", Kind: "fetch", Host: h3Host, Page: second, PauseMillis: 1000, CloseAfter: true},
		{Label: "after-goaway.so", Kind: "fetch", Host: h3Host, Page: second, PauseMillis: 2000},
		{Label: "after-idle.so", Kind: "fetch", Host: h3Host, Page: second, PauseMillis: int(h3Idle / time.Millisecond)},
		{Label: "xafter-idle.cs", Kind: "fetch", Host: h3CrossSite, Mode: "no-cors", Credentials: "include", Page: second},
	}
}

// h3ImageDelay holds the h3-page's images back, so a browser that
// reprioritises an image once laid out (in or out of the viewport) does so
// while it is in flight.
const h3ImageDelay = time.Second

// H3PageSteps lists the h3-page's requests in order: a warm-up fetch to each
// host, then /h3/kinds.so, whose markup and script make every request kind,
// including from the other site.
func H3PageSteps() []H3Step {
	const kinds = "/h3/kinds.so"

	upload := strings.Repeat("h3-page-upload-", 65536/15+1)[:65536]
	// scripted are the kinds page's script steps to host, 300 ms apart.
	scripted := func(host string, kindsSteps []KindsStep) []H3Step {
		out := make([]H3Step, len(kindsSteps))
		for i, s := range kindsSteps {
			s.Host = host
			out[i] = H3Step{
				KindsStep:   s,
				Page:        kinds,
				PauseMillis: 300,
			}
		}

		return out
	}
	// first are the warm-up page's steps and the kinds page's markup.
	first := []H3Step{
		{Label: "warm.so", Kind: "fetch", Host: h3Host, Page: "/"},
		{Label: "warm.cs", Kind: "fetch", Host: h3CrossSite, Mode: "no-cors", Credentials: "include", Page: "/"},
		{Label: "kinds.so", Kind: "navigate", Host: h3Host, Page: "/", PauseMillis: 2000},
		{Label: "style-head.so", Kind: "style", Host: h3Host, Tag: `<link rel="stylesheet" href="%s">`, Page: kinds},
		{Label: "script-blocking.so", Kind: "script", Host: h3Host, Tag: `<script src="%s"></script>`, Page: kinds},
		{Label: "script-async.so", Kind: "script", Host: h3Host, Tag: `<script async src="%s"></script>`, Page: kinds},
		{Label: "image-markup.so", Kind: "image", Host: h3Host, Tag: `<img src="%s" alt="">`, Page: kinds, Delay: h3ImageDelay},
		{Label: "image-offscreen.so", Kind: "image", Host: h3Host, Tag: `<div style="height: 5000px"></div><img src="%s" alt="">`, Page: kinds, Delay: h3ImageDelay},
	}

	return slices.Concat(first, scripted(h3Host, []KindsStep{
		{Label: "script.so", Kind: "script"},
		{Label: "style.so", Kind: "style"},
		{Label: "image.so", Kind: "image"},
		{Label: "image-high.so", Kind: "image", Priority: "high"},
		{Label: "image-low.so", Kind: "image", Priority: "low"},
		{Label: "fetch.so", Kind: "fetch"},
		{Label: "fetch-high.so", Kind: "fetch", Priority: "high"},
		{Label: "fetch-low.so", Kind: "fetch", Priority: "low"},
		{Label: "fetch-json.so", Kind: "fetch", Method: "POST", Headers: map[string]string{"content-type": "application/json"}, Body: `{"a":1}`},
		{Label: "fetch-upload.so", Kind: "fetch", Method: "POST", Body: upload},
		{Label: "xhr.so", Kind: "xhr"},
		{Label: "xhr-post.so", Kind: "xhr", Method: "POST", Body: "a=1"},
		{Label: "beacon.so", Kind: "beacon", Body: "x"},
		{Label: "iframe.so", Kind: "iframe"},
		{Label: "font.so", Kind: "font"},
	}), scripted(h3CrossSite, []KindsStep{
		{Label: "fetch.cs", Kind: "fetch", Mode: "no-cors", Credentials: "include"},
		{Label: "image.cs", Kind: "image"},
		{Label: "script.cs", Kind: "script"},
	}))
}

// h3Page serves an h3 page's documents and steps, advertising HTTP/3 except
// on plainHosts. The page starts at / on its first host. With doneHost,
// /done goes there (a TCP-only host). With headers, each response also
// carries what it returns for its host, port and path (without the query);
// with head, each document's head also holds what it returns for the
// document's path and port.
type h3Page struct {
	fixedHosts
	steps      func() []H3Step
	plainHosts []string
	doneHost   string
	headers    func(host, port, path string) []hpack.HeaderField
	head       func(path, port string) string
}

func (p h3Page) answer(req request) response {
	host, port := splitAuthority(req.host)
	path, _, _ := strings.Cut(req.path, "?")
	r := p.respond(host, port, path)

	if req.method == "HEAD" {
		r.body = nil
	}

	if req.origin != "" {
		r.headers = append(r.headers, corsAllow(req.origin)...)
	}

	if !slices.Contains(p.plainHosts, host) {
		r.headers = append(r.headers, altSvc(port))
	}

	if p.headers != nil {
		r.headers = append(r.headers, p.headers(host, port, path)...)
	}

	return r
}

func (p h3Page) respond(host, port, path string) response {
	switch {
	case path == "/" && host == p.names[0]:
		return response{status: 200, contentType: "text/html; charset=utf-8", body: p.document("/", port)}
	case path == "/done":
		return response{status: 200, contentType: "text/plain", body: []byte("ok\n")}
	}

	for _, s := range p.steps() {
		if s.Host != host || s.Path() != path {
			continue
		}

		if s.Redirect != "" {
			return p.redirect(s.Redirect, port)
		}

		if s.Kind == "navigate" {
			return response{status: 200, contentType: "text/html; charset=utf-8", body: p.document(path, port)}
		}

		r := kindsBody(s.Kind)
		if s.Download > 0 {
			r = response{
				status:      200,
				contentType: "application/octet-stream",
				body:        incompressible()[:s.Download],
			}
		}

		r.delay, r.holdBody = s.Delay, s.HoldBody
		r.closeAfter, r.tcpOnly, r.blackhole = s.CloseAfter || s.GoAwayTCP, s.GoAwayTCP, s.Blackhole
		r.silence = s.Silence

		return r
	}

	return response{status: 404, contentType: "text/plain", body: []byte("not found\n")}
}

// redirect answers 302 to the step labelled label.
func (p h3Page) redirect(label, port string) response {
	for _, s := range p.steps() {
		if s.Label == label {
			return response{status: 302, contentType: "text/plain", headers: []hpack.HeaderField{
				{
					Name:  "location",
					Value: "https://" + net.JoinHostPort(s.Host, port) + s.Path(),
				},
			}}
		}
	}

	return response{status: 500, contentType: "text/plain", body: []byte("no step " + label + "\n")}
}

// document is the page at path: its steps' markup, then a script running
// the others one after another.
func (p h3Page) document(path, port string) []byte {
	var head, body strings.Builder

	steps := []H3Step{}

	for _, s := range p.steps() {
		if s.Page != path {
			continue
		}

		s.URL = "https://" + net.JoinHostPort(s.Host, port) + s.Path()
		switch {
		case s.Tag == "":
			steps = append(steps, s)
		case s.Kind == "image":
			fmt.Fprintf(&body, s.Tag+"\n", s.URL)
		default:
			fmt.Fprintf(&head, s.Tag+"\n", s.URL)
		}
	}

	if p.head != nil {
		head.WriteString(p.head(path, port))
	}

	stepsJSON := mustJSON(steps)
	done := "fetch('/done');"

	if p.doneHost != "" {
		done = "fetch('https://" + net.JoinHostPort(p.doneHost, port) + "/done', {mode: 'no-cors'});"
	}

	script := "(async () => {\nconst steps = " + string(stepsJSON) + ";\n" + kindsRun + `
for (const s of steps) {
  await new Promise(d => setTimeout(d, s.pause));
  const url = s.nowait ? s.url + '?t=' + Math.round(performance.now()) : s.url;
  if (s.kind === 'navigate' && s.method === 'POST') {
    const f = document.createElement('form'); f.method = 'POST'; f.action = url;
    if (s.body) {
      const [name, value] = s.body.split('=');
      const i = document.createElement('input'); i.name = name; i.value = value; f.appendChild(i);
    }
    document.body.appendChild(f); f.submit(); return;
  }
  if (s.kind === 'navigate') { location.href = url; return; }
  if (s.nowait) { run({...s, url}); continue; }
  await run(s);
}
` + done + `
})();`

	return htmlPage("h3 "+path, "\n"+head.String(), body.String()+"<script>"+script+"</script>\n")
}
