package mimicry

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/roachadam/mimicry/cookies"
	"github.com/roachadam/mimicry/internal/cors"
	"github.com/roachadam/mimicry/internal/headerorder"
	"github.com/roachadam/mimicry/internal/site"
	"github.com/roachadam/mimicry/internal/weburl"
	"github.com/roachadam/mimicry/profile"
)

// resolve returns how to send req as r describes it, from page from (nil:
// none), with config (Config.Header, keys canonical) added, client hints
// as hints says (nil: the list's) and Accept-Language's last q value
// languageQ (farbled, profile.Context.AcceptLanguageQ; "": the list's).
func resolve(p *profile.Spec, req *http.Request, r Request, from *url.URL, config http.Header, hints *hintsOut, languageQ string) (*sending, error) {
	h := req.Header.Clone()
	if h == nil {
		h = http.Header{}
	}

	// The redirect chain this request ends, first URL first.
	target := req.URL
	chain := append(redirectsBefore(req), target)
	// Browsers send Sec-Fetch-*, client hints and their full
	// Accept-Encoding only to potentially trustworthy URLs.
	insecure := !site.Trustworthy(target)
	// insecureBefore: the request a redirect answered went to a non-secure
	// URL (http:// upgraded to https://).
	insecureBefore := len(chain) > 1 && !site.Trustworthy(chain[len(chain)-2])
	// Config.Header count as the page's from here on: for the variant,
	// credentials and the preflight.
	crossed := crossedOrigin(chain)
	addHeaders(h, config, crossed)

	if crossed && r.Kind != Navigate {
		// The Fetch standard's HTTP-redirect fetch deletes Authorization,
		// the one CORS non-wildcard request-header name, once a redirect
		// changes origin, before the CORS check: the page's own too, which
		// http.Client keeps on a subdomain. (A navigation with its own
		// headers after such a redirect is not measured.)
		delHeader(h, "Authorization")
	}

	if r.Stylesheet != nil && r.Kind != Font && r.Kind != Image {
		return nil, fmt.Errorf("mimicry: %s requests take no stylesheet: CSS loads fonts and images", r.Kind)
	}

	if r.ClientHints < HintsDefault || r.ClientHints > HintsWithheld {
		return nil, fmt.Errorf("mimicry: unknown Request.ClientHints %d", int(r.ClientHints))
	}

	var (
		list, h1  []profile.Header
		variants  []profile.Variant
		weight    uint8
		kind      *profile.Kind
		emptyBody *profile.EmptyBody
	)
	if r.Kind == Navigate {
		if r.Priority != PriorityAuto || r.CrossOrigin != CrossOriginNone || r.Credentials != CredentialsSameOrigin || r.NoCORS {
			return nil, errors.New("mimicry: a navigation takes no priority, crossorigin, credentials or mode")
		}

		if r.ClientHints != HintsDefault {
			return nil, errors.New("mimicry: a navigation takes no Request.ClientHints: it sends what its own origin opted in to")
		}

		if from == nil && req.Method != http.MethodGet && req.Method != http.MethodHead {
			// Only a page's form makes a navigation that is not a GET: no
			// browser types one into the address bar.
			return nil, fmt.Errorf("mimicry: a %s navigation needs Request.From, the page whose form sends it; an API call is a Fetch", req.Method)
		}

		list, variants, emptyBody = p.Headers, p.Variants, p.EmptyBody
		if p.HTTP1 != nil {
			h1 = p.HTTP1.Headers
		}
	} else {
		name, ok := profileKinds[r.Kind]
		if !ok {
			return nil, fmt.Errorf("mimicry: unknown request kind %d", int(r.Kind))
		}

		if kind = p.Kinds[name]; kind == nil {
			return nil, fmt.Errorf("%w: profile %s has no %s requests", ErrNotMeasured, p.Name, r.Kind)
		}

		if r.CrossOrigin != CrossOriginNone && !slices.Contains(elements, r.Kind) {
			return nil, fmt.Errorf("mimicry: %s requests take no crossorigin attribute", r.Kind)
		}

		if (r.Credentials != CredentialsSameOrigin || r.NoCORS) && r.Kind != Fetch && (r.Kind != XHR || r.NoCORS) {
			return nil, fmt.Errorf("mimicry: %s requests take no credentials mode or no-cors", r.Kind)
		}

		// No browser sends these: the Fetch standard's Request constructor
		// refuses a no-cors one, and sendBeacon always POSTs.
		if r.NoCORS && !cors.SafelistedMethod(req.Method) {
			return nil, fmt.Errorf("mimicry: a no-cors fetch() cannot use method %s, only GET, HEAD or POST", req.Method)
		}

		if r.Kind == Beacon && req.Method != http.MethodPost {
			return nil, fmt.Errorf("mimicry: a beacon is a POST, not %s", req.Method)
		}

		list, h1, variants, weight, emptyBody = kind.Headers, kind.HTTP1, kind.Variants, kind.Weight, kind.EmptyBody
	}

	ctx := p.Context
	if ctx == nil {
		ctx = &profile.Context{}
	}

	redirected := len(chain) > 1
	if redirected {
		// http.Client sets Referer to the previous URL when it follows a
		// redirect, as the caller spelled it (the chain is canonical);
		// browsers keep the page's. A caller's own value stays.
		prev := *chain[len(chain)-2]

		prev.User = nil

		if ref, err := url.Parse(h.Get("Referer")); err == nil {
			if c, err := canonicalURL(ref, p); err == nil && weburl.String(c) == weburl.String(&prev) {
				h.Del("Referer")
			}
		}
	}

	// site is sec-fetch-site, the most distant relation along the chain
	// (from the last cross-site hop under redirects.navigationSite
	// restart); targetSite is this URL's own, which picks the order.
	// tainted means Origin: null (Fetch standard); sameOrigin is a chain
	// that never left the page's origin.
	site, targetSite := "none", "none"
	crossOrigin, tainted, sameOrigin := false, false, true

	if from != nil {
		targetSite, crossOrigin = relation(from, target)
		site = targetSite

		counted := 0

		if r.Kind == Navigate && p.Redirects != nil && p.Redirects.NavigationSite == profile.RedirectSiteRestart {
			for i := len(chain) - 1; i > 0; i-- {
				if rel, _ := relation(chain[i-1], chain[i]); rel == "cross-site" {
					counted = i
					break
				}
			}
		}

		for i, u := range chain {
			s, other := relation(from, u)
			if i >= counted && siteRank[s] > siteRank[site] {
				site = s
			}

			sameOrigin = sameOrigin && !other
		}

		tainted = isTainted(from, chain)
	}

	if r.Kind == Beacon && targetSite == "cross-site" && p.Context != nil && p.Context.BlocksCrossSiteBeacons {
		// Brave's Shields drop it: the browser never sends one.
		return nil, fmt.Errorf("%w: profile %s sends no beacon to another site (profile.Context.BlocksCrossSiteBeacons)", ErrBlocked, p.Name)
	}

	values := map[string]string{}
	mode := valueOf(list, "sec-fetch-mode")

	switch {
	case r.CrossOrigin != CrossOriginNone:
		mode = "cors"
	case r.NoCORS:
		mode = "no-cors"
	}

	if r.Kind != Navigate {
		values["sec-fetch-mode"] = mode
	}

	if r.Kind != Navigate || from != nil || redirected {
		// A typed navigation's redirect keeps sec-fetch-site none, which
		// its hop's list leaves to fill.
		values["sec-fetch-site"] = site
	}

	// Credentials: fetch() and XHR follow their credentials mode
	// (same-origin by default, whatever the mode); elements carry them in
	// no-cors mode, and in CORS mode only same-origin unless
	// crossorigin="use-credentials"; navigations, frames and beacons always.
	var credentialed bool
	switch {
	case r.Kind == Preflight:
		// A preflight never carries credentials (Fetch standard), as
		// every browser's captures show.
		credentialed = false
	case r.Kind == Fetch || r.Kind == XHR:
		credentialed = r.Credentials == CredentialsInclude || (r.Credentials == CredentialsSameOrigin && sameOrigin)
	case mode == "cors":
		credentialed = sameOrigin || r.CrossOrigin == CrossOriginUseCredentials
	default:
		credentialed = true
	}

	if !credentialed {
		delHeader(h, "Cookie")
	}

	// Origin: on every request but GET and HEAD, and on CORS requests to
	// another origin (or same-origin element ones, where the browser does);
	// "null" once the chain is tainted.
	sentOrigin, err := originOf(p, ctx, req, r, mode, from)
	if err != nil {
		return nil, err
	}

	sendOrigin := sentOrigin != ""
	if sendOrigin {
		values["origin"] = sentOrigin
	}

	referrerURL := from
	if r.Stylesheet != nil && ctx.StylesheetReferrer {
		referrerURL = r.Stylesheet
	}

	if ref := referrer(referrerURL, chain); ref != "" {
		values["referer"] = ref
	}

	if targetSite == "cross-site" && credentialed && ctx.StorageAccess != "" {
		values["sec-fetch-storage-access"] = ctx.StorageAccess
	}

	if r.Kind == Preflight {
		// Safari sends an empty preflight's length; lists without the
		// slot drop it.
		values["content-length"] = "0"
	}

	// Connections: Chrome keeps credential-less requests, and a cross-site
	// frame's navigation, on connections of their own.
	s := &sending{
		header:       h,
		credentialed: credentialed,
		cookies: cookies.Request{
			URL:        target,
			Method:     req.Method,
			Navigation: r.Kind == Navigate,
			Page:       from,
			Redirects:  chain[:len(chain)-1],
			WebSocket:  r.Kind == kindWebSocket,
		},
	}
	if sendOrigin && mode == "cors" && (crossOrigin || tainted) && (r.Kind == Fetch || r.Kind == XHR || slices.Contains(elements, r.Kind)) {
		s.corsOrigin = values["origin"]
	}

	switch {
	case ctx.FrameConnections && r.Kind == Frame && targetSite == "cross-site":
		s.partition = framePartition(target)
	case ctx.AnonymousConnections && !credentialed:
		s.partition = "anonymous"
	}

	// h3Only: the request's priority was measured over HTTP/3 only
	// (http3.high, http3.low), so a TCP connection refuses it.
	h3Only := false
	switch r.Priority {
	case PriorityHigh, PriorityLow:
		var u *profile.Urgency
		if kind != nil {
			u = kind.High
			if r.Priority == PriorityLow {
				u = kind.Low
			}
		}

		if u == nil && p.HTTP3 != nil {
			byKind := p.HTTP3.High
			if r.Priority == PriorityLow {
				byKind = p.HTTP3.Low
			}

			if v, ok := byKind[profileKinds[r.Kind]]; ok {
				u = &profile.Urgency{
					Priority: v,
				}
				h3Only = true
			}
		}

		if u == nil {
			return nil, fmt.Errorf("%w: profile %s has no measured fetchpriority %s for %s requests", ErrNotMeasured, p.Name, map[Priority]string{PriorityHigh: "high", PriorityLow: "low"}[r.Priority], r.Kind)
		}

		values["priority"] = u.Priority
		if u.Priority == "" {
			// The browser sends none: suppress the kind's default.
			if !hasHeader(h, "Priority") {
				h["Priority"] = nil
			}
		}

		if u.Weight != 0 {
			weight = u.Weight
		}

	case PriorityAuto:
		// The kind's own priority.
	}

	// The order: the variant matching this request's conditions, else the
	// kind's own. A redirected request of a kind with redirected variants
	// takes only its exact one; a non-secure request never takes the
	// secure lists.
	set := pageSet(h, list)
	switch r.Kind {
	case Preflight:
		// A preflight carries the page's headers by name only
		// (Access-Control-Request-Headers): Safari orders one that does
		// otherwise (kinds and cors pages, against redirects2's PATCH).
		set = hasHeader(h, "Access-Control-Request-Headers")
	case kindWebSocket:
		// No page sets a WebSocket's headers, and its Origin is no CORS
		// check: the kind's lists place every header it sends.
		set = false
	default:
		// A page's headers decide.
	}

	var table *profile.HeaderTable
	if r.Kind == Fetch || r.Kind == XHR {
		table = ctx.HeaderTable

		combinePageHeaders(h, list)
	}

	// rng: a fetch() or XHR carrying Range takes only a Range variant,
	// whose lists place Range and send the Accept-Encoding the browser
	// sends with it (identity); Range is then none of the page's own
	// headers. A profile without Range variants (no range capture) sends
	// it as before, a page header in the kind's lists (decision 0076).
	rng := false
	if (r.Kind == Fetch || r.Kind == XHR) && carries(h, "Range") {
		rng = slices.ContainsFunc(variants, func(v profile.Variant) bool {
			return v.Range
		})
	}

	if rng {
		without := h.Clone()
		delHeader(without, "Range")

		set = pageSet(without, list)
	}

	cond := profile.Variant{
		Site:        map[string]string{"same-site": profile.SiteSameSite, "cross-site": profile.SiteCrossSite, "none": profile.SiteNone}[targetSite],
		CORSChecked: (sendOrigin || set) && r.Kind != kindWebSocket,
		PageSet:     set,
		// A preflight for a redirect's next URL is a request of its own.
		Redirected: redirected && r.Kind != Preflight,
		Insecure:   insecure,
		Range:      rng,
	}
	if req.Method != http.MethodGet {
		cond.Method = req.Method
	}

	if cond.Redirected {
		prev := req.Response.Request

		cond.CrossOriginRedirect = !isSameOrigin(chain[len(chain)-2], target)

		before, err := originOf(p, ctx, prev, r, mode, from)
		if err != nil {
			return nil, err
		}

		cond.OriginBeforeRedirect = before != ""
		cond.MethodChangedByRedirect = methodOf(prev) != methodOf(req)
		cond.InsecureBeforeRedirect = insecureBefore

		if r.Kind == Navigate {
			rel, _ := relation(chain[len(chain)-2], target)

			cond.CrossSiteRedirect = rel == "cross-site"
		}
	}

	if cond.Range && cond.PageSet {
		// No capture shows a ranged request with headers of the page's own.
		return nil, fmt.Errorf("%w: profile %s has no %s request carrying Range with other headers the page set", ErrNotMeasured, p.Name, r.Kind)
	}

	i := slices.IndexFunc(variants, func(v profile.Variant) bool {
		return sameCondition(v, cond)
	})
	if i < 0 && set && table != nil {
		if cond.Redirected && !table.Redirected {
			// The captures do not show the table ordering a redirect's
			// request: only a capture of this condition says how.
			return nil, fmt.Errorf("%w: profile %s has no %s request after a redirect with headers the page set for method %q, site %q, non-secure %v", ErrNotMeasured, p.Name, r.Kind, cond.Method, cond.Site, cond.Insecure)
		}

		// The browser's header table places the page's headers among its
		// own: the order is the request's without them, the table's run
		// added (headerorder.TableOrder).
		base := cond

		base.CORSChecked, base.PageSet = sendOrigin, false
		i = slices.IndexFunc(variants, func(v profile.Variant) bool {
			return sameCondition(v, base)
		})
	}

	if i < 0 && cond.Range {
		return nil, fmt.Errorf("%w: profile %s has no %s request carrying Range for method %q, site %q, CORS-checked %v, redirected %v, non-secure %v", ErrNotMeasured, p.Name, r.Kind, cond.Method, cond.Site, cond.CORSChecked, cond.Redirected, cond.Insecure)
	}

	if i < 0 && cond.Redirected && slices.ContainsFunc(variants, func(v profile.Variant) bool {
		return v.Redirected
	}) {
		// The kind's redirects were captured, and browsers order a
		// redirect's request by how it was made (Safari rebuilds it
		// whole): no other list is this one.
		return nil, fmt.Errorf("%w: profile %s has no %s request after a redirect for method %q, site %q, CORS-checked %v, page-set headers %v, cross-origin redirect %v, cross-site redirect %v, Origin before the redirect %v, method changed by the redirect %v, non-secure before the redirect %v, non-secure %v", ErrNotMeasured, p.Name, r.Kind, cond.Method, cond.Site, cond.CORSChecked, cond.PageSet, cond.CrossOriginRedirect, cond.CrossSiteRedirect, cond.OriginBeforeRedirect, cond.MethodChangedByRedirect, cond.InsecureBeforeRedirect, cond.Insecure)
	}

	// user: a user's navigation (a typed URL, a link, a clicked form),
	// which sends Sec-Fetch-User, in a variant's condition.
	user := r.Kind == Navigate && i >= 0 && !cond.Insecure && userNavigation(p, req, cond.Redirected, h)
	if user && !placesHeader(variants[i].Headers, "sec-fetch-user") {
		// The variant was measured on navigations without it (a
		// script's): where the browser places it is not measured.
		return nil, fmt.Errorf("%w: profile %s has no %s navigation sending Sec-Fetch-User (a typed URL, a link or a clicked form) for site %q, redirected %v, cross-origin redirect %v; a script's navigation suppresses it (a nil Sec-Fetch-User header)", ErrNotMeasured, p.Name, methodOf(req), cond.Site, cond.Redirected, cond.CrossOriginRedirect)
	}

	measured := i >= 0
	if i < 0 && cond.Insecure {
		i = slices.IndexFunc(variants, func(v profile.Variant) bool {
			return v.Insecure && v.Method == "" && v.Site == "" && !v.CORSChecked && !v.PageSet && !v.Redirected
		})
		if i < 0 {
			return nil, fmt.Errorf("%w: profile %s has no %s request to a non-secure origin (http://) for method %q, site %q, CORS-checked %v, page-set headers %v, redirected %v", ErrNotMeasured, p.Name, r.Kind, cond.Method, cond.Site, cond.CORSChecked, cond.PageSet, cond.Redirected)
		}
	}

	if i >= 0 {
		list, h1 = variants[i].Headers, variants[i].HTTP1
	}

	// The client hints the request's page opted in to join its list
	// (decision 0055).
	ownRun := false
	if hints != nil {
		nav := r.Kind == Navigate || r.Kind == Frame

		var run *profile.HeaderTable

		list, run = withHints(p.ClientHints, list, hints, nav, ctx.HeaderTable)
		if len(h1) > 0 {
			h1, _ = withHints(p.ClientHints, h1, hints, nav, ctx.HeaderTable)
		}

		if run != nil {
			table, ownRun = run, true
		}
	}

	if p.ClientHints != nil {
		s.hints = sentHints(p.ClientHints, list)
	}

	s.cond, s.variant = cond, i
	// A variant measured over HTTP/2 only has no HTTP/1.1 list, and one
	// measured over HTTP/1.1 only on a script's navigations no slot for a
	// user's Sec-Fetch-User: the connection refuses it if it turns out to
	// be HTTP/1.1.
	noHTTP1 := i >= 0 && (len(h1) == 0 || user && !placesHeader(h1, "sec-fetch-user")) && p.HTTP1 != nil
	if _, ok := values["origin"]; ok && !measured {
		// A fallback list (the kind's own, or its non-secure one) without
		// an Origin slot was measured only on requests without one: it
		// cannot say where this one sends it. Non-secure lists are
		// HTTP/1.1 only.
		placing := list
		if cond.Insecure {
			placing = h1
		}

		if !slices.ContainsFunc(placing, func(hd profile.Header) bool {
			return strings.EqualFold(hd.Name, "origin")
		}) {
			return nil, fmt.Errorf("%w: profile %s has no %s request with Origin for method %q, site %q, CORS-checked %v, page-set headers %v, redirected %v, non-secure %v", ErrNotMeasured, p.Name, r.Kind, cond.Method, cond.Site, cond.CORSChecked, cond.PageSet, cond.Redirected, cond.Insecure)
		}
	}

	if languageQ != "" && r.Kind != Preflight {
		value := valueOf(list, "accept-language")
		if value == "" {
			value = valueOf(h1, "Accept-Language")
		}

		if value != "" {
			values["accept-language"] = withQ(value, languageQ)
		}
	}

	if r.Kind == Navigate && i < 0 && len(values) == 0 && cond.Method == "" && !cond.Insecure && hints == nil {
		// A typed GET navigation: the profile's own lists.
		return s, nil
	}

	// A POST or PUT without a body may send content-length: 0, where the
	// list places it or last (profile.EmptyBody).
	zero := (req.Body == nil || req.Body == http.NoBody) && emptyBody != nil && slices.Contains(emptyBody.ContentLength, methodOf(req)) && (emptyBody.Last || placesHeader(list, "content-length"))

	s.plan = &headerorder.Plan{
		Kind:    profileKinds[r.Kind],
		Headers: fill(list, values),
		NoHTTP1: noHTTP1,
		// Measured over HTTP/3 only: refused on TCP.
		HTTP3Only: h3Only,
		Weight:    weight,
		Table:     table,
		OwnRun:    ownRun,
		// fetch()'s Headers object lowercases names; XHR keeps the
		// page's spelling (headers-order capture, over HTTP/1.1).
		LowerOwn: r.Kind == Fetch,
		// A body whose measured list has no content-length goes without
		// one (Safari's redirected PATCH and POST after a preflight).
		NoContentLength: measured && req.Body != nil && req.Body != http.NoBody && !slices.ContainsFunc(list, func(hd profile.Header) bool {
			return strings.EqualFold(hd.Name, "content-length")
		}),
		ZeroContentLength:     zero,
		ZeroContentLengthLast: zero && emptyBody.Last,
		EmptyData:             zero && emptyBody.Data,
	}
	if len(h1) > 0 {
		s.plan.HTTP1 = fill(h1, values)
	}

	return s, nil
}

// fill copies list with the computed values set, case-blind. A computed
// header the list does not place is not sent: the list is what the browser
// sends in this case (no priority over Chrome's HTTP/1.1, no sec-fetch-* on
// Safari's redirected fetches).
func fill(list []profile.Header, values map[string]string) []profile.Header {
	out := make([]profile.Header, len(list))
	for i, hd := range list {
		if v, ok := lookupLower(values, hd.Name); ok {
			hd.Value = v
		}

		out[i] = hd
	}

	return out
}

// lookupLower is values[strings.ToLower(name)], without allocating for the
// ASCII names HTTP/1.1 lists spell in the browser's case.
func lookupLower(values map[string]string, name string) (string, bool) {
	var buf [64]byte

	lower, ok := headerorder.AppendLower(buf[:0], name)
	if !ok {
		v, found := values[strings.ToLower(name)]
		return v, found
	}

	// The conversion in the index expression does not allocate.
	v, found := values[string(lower)]

	return v, found
}

// siteRank orders sec-fetch-site values from nearest to most distant.
var siteRank = map[string]int{
	"none":        0,
	"same-origin": 1,
	"same-site":   2,
	"cross-site":  3,
}

func valueOf(list []profile.Header, name string) string {
	for _, h := range list {
		if h.Name == name {
			return h.Value
		}
	}

	return ""
}

// placesHeader reports whether list has a slot for name, in any case
// (HTTP/1.1 lists keep the browser's casing).
func placesHeader(list []profile.Header, name string) bool {
	return slices.ContainsFunc(list, func(hd profile.Header) bool {
		return strings.EqualFold(hd.Name, name)
	})
}

// pageSet reports whether h carries a header list does not name: one the
// page set itself, which makes the browser CORS-check the request. A key
// with no values suppresses a default and sends nothing: not one.
func pageSet(h http.Header, list []profile.Header) bool {
	for name, values := range h {
		if len(values) > 0 && pageHeader(name, list) {
			return true
		}
	}

	return false
}

// pageHeader reports whether name is a header the page set itself: one
// list does not name, other than those any request may carry (cookie, the
// body's type, framing the connection builds) and HeaderOrderKey.
func pageHeader(name string, list []profile.Header) bool {
	if headerorder.Framing(name) {
		return false
	}

	lower := strings.ToLower(name)
	switch lower {
	case "cookie", "content-type", strings.ToLower(headerorder.Key):
		return false
	}

	return !slices.ContainsFunc(list, func(hd profile.Header) bool {
		return hd.Name == lower
	})
}

// combinePageHeaders gives each header the page set itself one line, as
// fetch() and XHR send a name set twice, in any case: its values joined by
// ", " (headers-order capture, every browser), under the page's first
// spelling, here the first of h's in sorted order.
func combinePageHeaders(h http.Header, list []profile.Header) {
	spellings := map[string][]string{}
	for name, values := range h {
		if len(values) > 0 && pageHeader(name, list) {
			key := strings.ToLower(name)

			spellings[key] = append(spellings[key], name)
		}
	}

	for _, names := range spellings {
		if len(names) == 1 && len(h[names[0]]) == 1 {
			continue
		}

		slices.Sort(names)

		var values []string
		for _, name := range names {
			values = append(values, h[name]...)
			delete(h, name)
		}

		h[names[0]] = []string{strings.Join(values, ", ")}
	}
}

// sameCondition reports whether variant v is for exactly the requests cond
// describes.
func sameCondition(v, cond profile.Variant) bool {
	return v.Method == cond.Method && v.Site == cond.Site && v.CORSChecked == cond.CORSChecked && v.PageSet == cond.PageSet && v.Redirected == cond.Redirected && v.CrossOriginRedirect == cond.CrossOriginRedirect && v.CrossSiteRedirect == cond.CrossSiteRedirect && v.OriginBeforeRedirect == cond.OriginBeforeRedirect && v.MethodChangedByRedirect == cond.MethodChangedByRedirect && v.InsecureBeforeRedirect == cond.InsecureBeforeRedirect && v.Insecure == cond.Insecure && v.Range == cond.Range
}

// userNavigation reports whether navigation req sends Sec-Fetch-User: after
// a redirect, if the request before did; otherwise if the profile's
// navigation does. Never if the caller suppressed it.
func userNavigation(p *profile.Spec, req *http.Request, redirected bool, h http.Header) bool {
	if hasHeader(h, "Sec-Fetch-User") {
		return false
	}

	if redirected {
		return sentFetchUser(p, req.Response.Request)
	}

	return valueOf(p.Headers, "sec-fetch-user") != ""
}

// sentFetchUser reports whether navigation req, as sent, carried
// Sec-Fetch-User: its plan's list (none: the profile's navigation) has
// it with a value, and the caller did not suppress it.
func sentFetchUser(p *profile.Spec, req *http.Request) bool {
	list := p.Headers
	if plan := headerorder.PlanFrom(req.Context()); plan != nil {
		list = plan.Headers
	}

	return valueOf(list, "sec-fetch-user") != "" && !hasHeader(req.Header, "Sec-Fetch-User")
}

// methodOf is req's method, GET when empty.
func methodOf(req *http.Request) string {
	if req.Method == "" {
		return http.MethodGet
	}

	return req.Method
}

// originOf returns the Origin req sends from page from ("" for none): on
// methods other than GET and HEAD, and on cross-origin CORS requests (and
// same-origin element ones where the browser sends it); "null" once the
// redirect chain is tainted.
func originOf(p *profile.Spec, ctx *profile.Context, req *http.Request, r Request, mode string, from *url.URL) (string, error) {
	if from == nil {
		return "", nil
	}

	_, crossOrigin := relation(from, req.URL)
	chain := append(redirectsBefore(req), req.URL)
	tainted := isTainted(from, chain)
	send := false

	switch {
	case r.Kind == kindWebSocket:
		// Every WebSocket handshake carries its page's origin (RFC 6455,
		// section 4.1; every browser's captures).
		send = true
	case req.Method != http.MethodGet && req.Method != http.MethodHead:
		send = true
	case mode == "cors" && (crossOrigin || tainted):
		send = true
	case mode == "cors" && ctx.SameOriginElementOrigin && slices.Contains(elements, r.Kind):
		send = true
	}

	if !send && mode == "cors" && (r.Kind == Fetch || r.Kind == XHR) && redirectedToGet(req) {
		// A redirect turned the request into a GET: whether the Origin
		// it sent goes on is the browser's (Safari: it does). Measured
		// on fetch(); XHR, the same CORS-mode request, follows it.
		if p.Redirects == nil {
			return "", fmt.Errorf("%w: profile %s has no redirects rules, for a %s redirected to a GET", ErrNotMeasured, p.Name, r.Kind)
		}

		send = p.Redirects.MethodChangeOrigin == profile.RedirectOriginKeep
	}

	if send && r.Kind == Navigate && !tainted && slices.ContainsFunc(chain[1:], func(u *url.URL) bool {
		return !isSameOrigin(u, chain[0])
	}) {
		// A navigation that kept its Origin (a form POST answered 307 or
		// 308) after a redirect to another origin: the browser's rule.
		if p.Redirects == nil {
			return "", fmt.Errorf("%w: profile %s has no redirects rules, for a navigation's Origin after a redirect to another origin", ErrNotMeasured, p.Name)
		}

		tainted = p.Redirects.NavigationOrigin == profile.RedirectNavOriginCrossOrigin
	}

	switch {
	case !send:
		return "", nil
	case tainted:
		return "null", nil
	}

	return origin(from), nil
}

// preflightOrigin returns the origin a CORS preflight for req, made as r
// from page from, comes from ("null" once its redirect chain is tainted),
// or "" when req is never preflighted: not a fetch() or XHR in CORS mode,
// no page, or to the page's own origin. cors.Preflight decides the rest.
func preflightOrigin(req *http.Request, r Request, from *url.URL) string {
	if from == nil || (r.Kind != Fetch && r.Kind != XHR) || r.NoCORS {
		return ""
	}

	if isTainted(from, append(redirectsBefore(req), req.URL)) {
		return "null"
	}

	if isSameOrigin(from, req.URL) {
		return ""
	}

	return origin(from)
}

// hasHeader reports whether h has name, in any case, even with no values
// (a suppressed default).
func hasHeader(h http.Header, name string) bool {
	for k := range h {
		if strings.EqualFold(k, name) {
			return true
		}
	}

	return false
}

// carries reports whether h sends name, in any case: with a value.
func carries(h http.Header, name string) bool {
	for k, v := range h {
		if len(v) > 0 && strings.EqualFold(k, name) {
			return true
		}
	}

	return false
}

// delHeader deletes name from h in every case.
func delHeader(h http.Header, name string) {
	for k := range h {
		if strings.EqualFold(k, name) {
			delete(h, k)
		}
	}
}

// crossedOrigin reports whether a redirect chain has gone from one origin
// to another anywhere along it.
func crossedOrigin(chain []*url.URL) bool {
	for i := 1; i < len(chain); i++ {
		if !isSameOrigin(chain[i-1], chain[i]) {
			return true
		}
	}

	return false
}

// addHeaders adds the config headers h lacks. Once the chain has crossed
// an origin, Authorization and Cookie are dropped, as browsers drop
// Authorization (Fetch standard) and http.Client both.
func addHeaders(h, config http.Header, crossed bool) {
	for k, v := range config {
		if crossed && (k == "Authorization" || k == "Cookie") {
			continue
		}

		if !hasHeader(h, k) {
			h[k] = v
		}
	}
}

// relation returns target's sec-fetch-site relation to page from, and
// whether it is another origin. Sites are schemeful (internal/site).
func relation(from, target *url.URL) (rel string, crossOrigin bool) {
	if isSameOrigin(from, target) {
		return "same-origin", false
	}

	if site.Same(from, target) {
		return "same-site", true
	}

	return "cross-site", true
}

// isTainted reports whether a redirect chain from page from went from
// another origin than the page's to yet another one, which makes the
// request's origin opaque (Origin: null).
func isTainted(from *url.URL, chain []*url.URL) bool {
	for i := 1; i < len(chain); i++ {
		if !isSameOrigin(chain[i-1], chain[i]) && !isSameOrigin(chain[i-1], from) {
			return true
		}
	}

	return false
}

// framePartition is the connection partition of a cross-site frame's
// navigation: its own site.
func framePartition(target *url.URL) string {
	return "frame " + site.Of(target)
}

// origin serializes u's origin: scheme://host[:port], the port only when it
// is not the scheme's default.
func origin(u *url.URL) string {
	host := strings.ToLower(u.Hostname())
	if strings.Contains(host, ":") {
		host = "[" + host + "]"
	}

	if port := originPort(u); port != "" {
		return strings.ToLower(u.Scheme) + "://" + host + ":" + port
	}

	return strings.ToLower(u.Scheme) + "://" + host
}

// isSameOrigin reports origin(a) == origin(b) without building either.
func isSameOrigin(a, b *url.URL) bool {
	return lowerEqual(a.Scheme, b.Scheme) && lowerEqual(a.Hostname(), b.Hostname()) && originPort(a) == originPort(b)
}

// lowerEqual reports strings.ToLower(a) == strings.ToLower(b), allocating
// only when they differ and either has upper case. strings.EqualFold is
// not the same comparison: it folds "ſ" to "s", origin does not.
func lowerEqual(a, b string) bool {
	if a == b {
		return true
	}

	lowerA, lowerB := strings.ToLower(a), strings.ToLower(b)

	return lowerA == lowerB
}

// originPort is u's port as its origin serializes it: none for the
// scheme's default.
func originPort(u *url.URL) string {
	port := u.Port()
	if (u.Scheme == "https" && port == "443") || (u.Scheme == "http" && port == "80") {
		return ""
	}

	return port
}

// referrer is the Referer for a request from page from along chain under
// strict-origin-when-cross-origin. Each hop applies the policy to the
// previous hop's referrer (Fetch main fetch), so once the chain leaves the
// page's origin only the origin is sent, and nothing after an http:// URL
// (nav-redirect-page captures).
func referrer(from *url.URL, chain []*url.URL) string {
	if from == nil {
		return ""
	}

	stripped := false
	for _, target := range chain {
		if from.Scheme == "https" && target.Scheme == "http" {
			return ""
		}

		stripped = stripped || !isSameOrigin(from, target)
	}

	if stripped {
		return origin(from) + "/"
	}

	u := *from

	u.User, u.Fragment, u.RawFragment = nil, "", ""

	if u.Path == "" {
		u.Path = "/"
	}

	return weburl.String(&u)
}

// redirectsBefore returns the URLs that redirected to req, first first:
// http.Client sets Response on each request it makes by following a
// redirect.
func redirectsBefore(req *http.Request) []*url.URL {
	var urls []*url.URL
	for prev := req; prev.Response != nil && prev.Response.Request != nil; {
		prev = prev.Response.Request
		urls = append([]*url.URL{prev.URL}, urls...)
	}

	return urls
}

// redirectedToGet reports a GET that a redirect made of a request with
// another method than GET or HEAD (browserHop's rules).
func redirectedToGet(req *http.Request) bool {
	if (req.Method != "" && req.Method != http.MethodGet) || req.Response == nil || req.Response.Request == nil {
		return false
	}

	prev := req.Response.Request.Method

	return prev != "" && prev != http.MethodGet && prev != http.MethodHead
}
