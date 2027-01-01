package e2e

import (
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/roachadam/mimicry"
	"github.com/roachadam/mimicry/internal/harness/internal/server"
)

// Every fetch() and XHR of the range page, made with its Range, is the
// browser's: Accept-Encoding identity where the page set Range (the list's
// own value on the fetch() without one), Range's place, same-origin,
// cross-site and over HTTP/1.1, and the same preflights (none: a simple
// range is safelisted). The page's <video> load is no request kind of
// mimicry's; kindsgen reads it for context.rangeAcceptEncoding.
func TestRangeMatchesBrowser(t *testing.T) {
	for _, name := range testProfiles(t) {
		t.Run(name, func(t *testing.T) {
			p, err := loadProfile(name)
			if err != nil {
				t.Fatal(err)
			}

			want, err := loadPages(t, p, server.Range.Name, ".pagetrace.json.gz")
			if err != nil {
				t.Fatal(err)
			}

			s := startPage(t, p, server.Range)
			s.planEvery()

			hosts, _, _ := server.Range.MultiHost()
			page := s.url(hosts[0], "/")
			s.send(http.MethodGet, page, mimicry.Request{}, nil, "")

			from, err := url.Parse(page)
			if err != nil {
				t.Fatal(err)
			}

			kinds := map[string]mimicry.Kind{
				"fetch": mimicry.Fetch,
				"xhr":   mimicry.XHR,
			}

			var steps []server.RangeStep

			for _, st := range server.RangeSteps() {
				kind, ok := kinds[st.API]
				if !ok {
					continue
				}

				steps = append(steps, st)

				h := http.Header{}
				if st.Range != "" {
					h.Set("Range", st.Range)
				}

				s.send(http.MethodGet, s.url(st.Host, "/r/"+st.Label), mimicry.Request{
					Kind: kind,
					From: from,
				}, h, "")
			}

			got := s.finish(s.url(hosts[0], "/done"))

			for _, st := range steps {
				h1 := strings.HasSuffix(st.Label, ".h1")
				path := "/r/" + st.Label

				for _, preflight := range []bool{false, true} {
					g := requestFields(got, path, h1, preflight)
					w := requestFields(want[0], path, h1, preflight)

					label := st.Label
					if preflight {
						label += " preflight"
					}

					switch {
					case (g == nil) != (w == nil):
						t.Errorf("%s: mimicry sent one %v, the browser %v", label, g != nil, w != nil)

						continue

					case g == nil:
						continue
					}

					forms := browserForms(t, want, path, h1, preflight)
					if !slices.ContainsFunc(forms, func(w *kindsSent) bool {
						return slices.Equal(g.lines, w.lines)
					}) {
						t.Errorf("%s:\n got %q\nwant %q", label, g.lines, forms[0].lines)
					}
				}
			}
		})
	}
}
