package capture

import (
	"slices"
	"strings"

	"github.com/roachadam/mimicry/internal/harness/internal/quictrace"
	"github.com/roachadam/mimicry/profile"
)

// SideConnection reports whether q, of a page captured from p's browser, is
// one of the QUIC connections desktop Firefox opens beside those carrying a
// page's requests, one for nearly every request: in some samples captured by
// November 2026, and in every one of December 24, 2026, of 158 on Linux as
// of 160 to 162. So the version does not decide it. It carries no request,
// and Firefox closes it itself (H3_NO_ERROR) 1 to 13 ms after opening it,
// often before its last NEW_CONNECTION_ID or its control stream left. The
// first to a host takes its session ticket and token, so later connections
// to the host in the sample start fresh. The one beside the page's last
// request may still be in its first flight when the sample ends (cutOff).
// Firefox's Happy Eyeballs opens them (network.http.happy_eyeballs_enabled:
// none with it off); mimicry opens none, and the capture tool turns it off
// where the session matters (decision 0072).
func SideConnection(p *profile.Spec, page *Page, q *quictrace.Conn) bool {
	if p.Browser != "firefox" || p.Platform == "ios" {
		return false
	}

	closed := q.H3 != nil && len(q.H3.Requests) == 0 && q.Close != nil && q.Close.By == "client" &&
		q.Close.Millis-q.Millis <= sideMillis && strings.Contains(q.Close.Error, "0x100 ")
	if !closed && !cutOff(page, q) {
		return false
	}

	return slices.ContainsFunc(page.QUIC, func(o *quictrace.Conn) bool {
		return o.Host == q.Host && o.H3 != nil && len(o.H3.Requests) > 0
	})
}

// sideMillis bounds how long a side connection lives, and how far from the
// page's last request one cut off started: 13 and 4 ms at most in the
// captures, with room for a loaded machine.
const sideMillis = 50

// cutOff reports whether the sample ended with q's first flight: a fresh
// handshake's Initials alone, which the server had not answered, started
// within sideMillis of the page's last HTTP/3 request, on another
// connection to its host.
func cutOff(page *Page, q *quictrace.Conn) bool {
	if q.H3 != nil || q.Close != nil || q.Resumed || len(q.Server) > 0 {
		return false
	}

	for _, d := range q.Datagrams {
		for _, pk := range d.Packets {
			if pk.Type != quictrace.PacketInitial {
				return false
			}
		}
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

	return host == q.Host && max(q.Millis-last, last-q.Millis) <= sideMillis
}

// HasSideConnection reports whether page has a SideConnection to host.
func HasSideConnection(p *profile.Spec, page *Page, host string) bool {
	return slices.ContainsFunc(page.QUIC, func(q *quictrace.Conn) bool {
		return q.Host == host && SideConnection(p, page, q)
	})
}
