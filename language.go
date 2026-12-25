package mimicry

import (
	"hash/maphash"
	"net/http"
	"net/url"
	"strings"
)

// topPage is the top-level page whose farbled Accept-Language a request
// takes (profile.Context.AcceptLanguageQ): a navigation's own first URL,
// its redirects keeping it, as Brave's do; a frame's and any other
// request's page, from.
func topPage(req *http.Request, r Request, from *url.URL) *url.URL {
	if r.Kind != Navigate {
		return from
	}

	if chain := redirectsBefore(req); len(chain) > 0 {
		return chain[0]
	}

	return req.URL
}

// languageQ is the q value the requests of top-level page top put on
// Accept-Language's last language, "" where the profile farbles none
// (profile.Context.AcceptLanguageQ). It is the Transport's maphash of the
// page origin, so it is constant for the Transport and origin without a
// map, as Brave keeps one per origin for its session.
func (t *Transport) languageQ(top *url.URL) string {
	ctx := t.profile.Context
	if ctx == nil || len(ctx.AcceptLanguageQ) == 0 || top == nil {
		return ""
	}

	qs := ctx.AcceptLanguageQ

	return qs[hashString(t.seed, "q", origin(top))%uint64(len(qs))]
}

// hashString is seed's maphash of domain and s, in its own domain so that
// two uses of the seed do not correlate.
func hashString(seed maphash.Seed, domain, s string) uint64 {
	var h maphash.Hash

	h.SetSeed(seed)

	_, _ = h.WriteString(domain)
	_, _ = h.WriteString(s)

	return h.Sum64()
}

// withQ is an Accept-Language value with its last q value replaced by q;
// the value itself when it has none.
func withQ(value, q string) string {
	before, _, ok := strings.CutLast(value, ";q=")
	if !ok {
		return value
	}

	return before + ";q=" + q
}
