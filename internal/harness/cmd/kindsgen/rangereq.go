package main

import (
	"errors"
	"fmt"
	"strings"

	"github.com/roachadam/mimicry/internal/harness/internal/capture"
	"github.com/roachadam/mimicry/internal/harness/internal/server"
	"github.com/roachadam/mimicry/profile"
)

// rangeBases are the bases of the range page's ranged fetch() and XHR
// requests, whose groups become the kinds' Range variants.
const (
	rangeFetch = "rng-fetch"
	rangeXHR   = "rng-xhr"
)

// rangeRequests returns the range page's fetches and XHRs that carried
// Range (server.RangeSteps), base rng-fetch or rng-xhr. Its fetch() without
// one and its <video> are the kinds page's to describe, and no kind's.
func rangeRequests(samples []*capture.Page) ([]*request, error) {
	steps := map[string]server.RangeStep{}
	for _, st := range server.RangeSteps() {
		if st.Range != "" && st.API != "video" {
			steps[st.Label] = st
		}
	}

	var (
		out  []*request
		errs []error
	)

	add := func(q *request, si int) {
		st, ok := steps[q.label]
		if !ok {
			return
		}

		if _, ok := headerValue(sentHeaders(q), "range"); !ok {
			errs = append(errs, fmt.Errorf("range sample %d: %s sent no Range", si+1, q.label))
			return
		}

		target := q.label[strings.LastIndex(q.label, ".")+1:]

		q.other = true
		q.rng = true
		q.base = map[string]string{"fetch": rangeFetch, "xhr": rangeXHR}[st.API]
		q.site = map[string]string{"so": profile.SiteSameOrigin, "ss": profile.SiteSameSite, "cs": profile.SiteCrossSite, "h1": profile.SiteSameSite}[target]
		out = append(out, q)
	}

	for si, page := range samples {
		for _, q := range h2Requests(page, si, "/r/") {
			if q.method != "OPTIONS" {
				add(q, si)
			}
		}

		for _, r := range page.H1 {
			method, rest, _ := strings.Cut(r.Line, " ")
			target, _, _ := strings.Cut(rest, " ")
			label, ok := strings.CutPrefix(target, "/r/")

			if !ok || method == "OPTIONS" {
				continue
			}

			add(&request{
				label:  label,
				method: method,
				sample: si,
				h1:     h1Fields(r.Headers),
			}, si)
		}
	}

	return out, errors.Join(errs...)
}

// sentHeaders is a request's headers over the protocol it was captured on,
// names lowercase.
func sentHeaders(q *request) []profile.Header {
	hs := q.h2
	if len(hs) == 0 {
		hs = q.h1
	}

	out := make([]profile.Header, len(hs))
	for i, h := range hs {
		out[i] = profile.Header{
			Name:  strings.ToLower(h.Name),
			Value: h.Value,
		}
	}

	return out
}

// groupValues gives a variant's values from its own requests, group, where
// they agree, else kind's (orders' values).
func groupValues(group []*request, kind func(h1 bool) func(string) string) func(h1 bool) func(string) string {
	return func(h1 bool) func(string) string {
		list := (*request).h2Of
		if h1 {
			list = (*request).h1Of
		}

		return func(name string) string {
			if v := commonValue(group, list, name); v != "" {
				return v
			}

			return kind(h1)(name)
		}
	}
}
