package server

import (
	"slices"
	"strings"
	"time"

	"golang.org/x/net/http2/hpack"

	"github.com/roachadam/mimicry/internal/harness/internal/capture"
	"github.com/roachadam/mimicry/profile"
)

// Range is the range scenario: the headers a browser sends with a Range
// header a page sets on fetch() and XHR, Accept-Encoding above all, to
// each of rangeTargets, and with the one a <video> element's load sets
// itself, beside a fetch() without one (see RangeSteps).
var Range = &Scenario{
	Name: "range",
	Doc:  "Range requests: fetch() and XHR with a page-set Range, same-origin, same-site, cross-site and over HTTP/1.1, a <video> element's own load, and a fetch() without one; what each sends as Accept-Encoding, and where Range goes",
	multi: rangePage{
		fixedHosts: fixedHosts{
			names: []string{
				kindsHost,
				kindsSameSite,
				kindsCrossSite,
				resumeH1,
			},
			http1: []string{
				resumeH1,
			},
			runFor: 25 * time.Second,
		},
	},
}

// rangeTargets are the hosts each API's ranged request goes to, with the
// suffix their labels carry: the page's origin, its site and another site
// over HTTP/2, and an HTTP/1.1-only origin of the page's site, so that the
// same-site requests are seen over both protocols.
var rangeTargets = []struct {
	host, suffix string
}{
	{kindsHost, "so"},
	{kindsSameSite, "ss"},
	{kindsCrossSite, "cs"},
	{resumeH1, "h1"},
}

// RangeStep is one request of the range page: to /r/<label> on Host by API
// ("fetch", "xhr" or "video", an element the page adds), with Range set by
// the page unless empty.
type RangeStep struct {
	Label string `json:"label"`
	API   string `json:"api"`
	Host  string `json:"-"`
	Range string `json:"range,omitempty"`
	// URL is filled in when the page is rendered.
	URL string `json:"url"`
}

// RangeSteps lists the range page's requests, one after another: a
// fetch() without Range; per API, <api>-range.<target> to each of
// rangeTargets; an open-ended range; the <video>.
func RangeSteps() []RangeStep {
	steps := []RangeStep{
		{
			Label: "fetch.so",
			API:   "fetch",
			Host:  kindsHost,
		},
	}

	for _, api := range []string{"fetch", "xhr"} {
		for _, t := range rangeTargets {
			steps = append(steps, RangeStep{
				Label: api + "-range." + t.suffix,
				API:   api,
				Host:  t.host,
				Range: "bytes=0-99",
			})
		}
	}

	return append(steps, RangeStep{
		Label: "fetch-range-open.so",
		API:   "fetch",
		Host:  kindsHost,
		Range: "bytes=100-",
	}, RangeStep{
		Label: "video.so",
		API:   "video",
		Host:  kindsHost,
	})
}

// RangeCaptures is p's existing range captures in dir (its own or the ones
// it inherits), which kindsgen derives the kinds' Range variants from.
func RangeCaptures(dir string, p *profile.Spec) ([]capture.File, error) {
	return existingCaptures(dir, p, Range)
}

// rangeBody is what every step gets, with 200 whatever Range it sent: the
// page reads the request's headers only.
var rangeBody = []byte(strings.Repeat("0123456789", 100))

type rangePage struct {
	fixedHosts
}

func (p rangePage) answer(req request) response {
	host, port := splitAuthority(req.host)
	origin := originOn("https://", port)
	path, _, _ := strings.Cut(req.path, "?")

	if host == kindsHost && path == "/" {
		return response{
			status:      200,
			contentType: "text/html; charset=utf-8",
			body:        rangeDocument(origin),
		}
	}

	if path == "/done" {
		return response{
			status:      200,
			contentType: "text/plain",
			body:        []byte("ok\n"),
		}
	}

	label, _ := strings.CutPrefix(path, "/r/")

	i := slices.IndexFunc(RangeSteps(), func(s RangeStep) bool {
		return s.Label == label && s.Host == host
	})
	if i < 0 {
		return response{
			status:      404,
			contentType: "text/plain",
			body:        []byte("not found\n"),
		}
	}

	var allow []hpack.HeaderField
	if req.origin != "" {
		allow = corsAllow(req.origin)
	}

	if req.method == "OPTIONS" {
		return response{
			status:      204,
			contentType: "text/plain",
			headers:     preflightAllow(allow, "GET", req.preflightHeaders),
		}
	}

	r := response{
		status:      200,
		contentType: "application/octet-stream",
		body:        rangeBody,
		headers:     allow,
	}

	if RangeSteps()[i].API == "video" {
		r.contentType = "video/mp4"
	}

	return r
}

// rangeDocument runs RangeSteps one after another, 5 s at most each, then
// asks for /done.
func rangeDocument(origin func(string) string) []byte {
	steps := RangeSteps()
	for i := range steps {
		steps[i].URL = origin(steps[i].Host) + "/r/" + steps[i].Label
	}

	list := mustJSON(steps)

	return htmlPage("range", "", "<script>(async () => {\nconst steps = "+string(list)+";\n"+rangeScript+"\n})();</script>\n")
}

// rangeScript sends each step: fetch() or XHR with the step's Range, or a
// muted <video> that preloads its source, done at its first data, an error
// or 5 s.
const rangeScript = `function run(s) {
  return new Promise(done => {
    const fin = () => done();
    setTimeout(fin, 5000);
    if (s.api === 'video') {
      const v = document.createElement('video');
      v.muted = true; v.preload = 'auto';
      v.onloadeddata = fin; v.onerror = fin;
      v.src = s.url; document.body.appendChild(v); return;
    }
    if (s.api === 'xhr') {
      const x = new XMLHttpRequest(); x.open('GET', s.url);
      if (s.range) x.setRequestHeader('Range', s.range);
      x.onloadend = fin; x.send(); return;
    }
    fetch(s.url, s.range ? {headers: {'Range': s.range}} : {}).then(r => r.arrayBuffer()).then(fin, fin);
  });
}
for (const s of steps) await run(s);
fetch('/done');`
