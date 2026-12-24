package capture

import (
	"slices"

	"github.com/roachadam/mimicry/internal/harness/internal/quictrace"
	"github.com/roachadam/mimicry/profile"
)

// SideConnection reports whether q, of a page captured from p's browser, is
// one of the QUIC connections desktop Firefox opens beside those carrying a
// page's requests: in some samples up to 159 and in every one from 160 on,
// one for nearly every request. It carries no request, and Firefox closes it
// itself (H3_NO_ERROR) 1 to 13 ms after opening it, often before its last
// NEW_CONNECTION_ID or its control stream left. The first to a host takes
// its session ticket and token, so later connections to the host in the
// sample start fresh. The one beside the page's last request may still be in
// its first flight when the sample ends (cutOff). What opens them is not
// captured, and mimicry opens none.
func SideConnection(p *profile.Spec, page *Page, q *quictrace.Conn) bool {
	if p.Browser != "firefox" || p.Platform == "ios" {
		return false
	}

	closed := q.H3 != nil && len(q.H3.Requests) == 0 && q.Close != nil && q.Close.By == "client"
	if !closed && !cutOff(page, q) {
		return false
	}

	return slices.ContainsFunc(page.QUIC, func(o *quictrace.Conn) bool {
		return o.Host == q.Host && o.H3 != nil && len(o.H3.Requests) > 0
	})
}

// cutOff reports whether the sample ended with q's first flight: the server
// had not answered it, and it started within 50 ms of the page's last
// HTTP/3 request, on another connection to its host.
func cutOff(page *Page, q *quictrace.Conn) bool {
	if q.H3 != nil || q.Close != nil || len(q.Server) > 0 {
		return false
	}

	last, host := int64(-1), ""

	for _, o := range page.QUIC {
		if o.H3 == nil {
			continue
		}

		for _, r := range o.H3.Requests {
			if r.Millis > last {
				last, host = r.Millis, o.Host
			}
		}
	}

	return host == q.Host && max(q.Millis-last, last-q.Millis) <= 50
}

// HasSideConnection reports whether page has a SideConnection to host.
func HasSideConnection(p *profile.Spec, page *Page, host string) bool {
	return slices.ContainsFunc(page.QUIC, func(q *quictrace.Conn) bool {
		return q.Host == host && SideConnection(p, page, q)
	})
}
