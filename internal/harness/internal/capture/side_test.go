package capture_test

import (
	"testing"

	"github.com/roachadam/mimicry/internal/harness/internal/capture"
	"github.com/roachadam/mimicry/internal/harness/internal/quictrace"
	"github.com/roachadam/mimicry/profile"
)

// Only a connection beside the page's, without a request and closed by
// Firefox itself or cut off with the page's last request, is a side
// connection: a failed or unanswered attempt, the server's close and other
// browsers' unused connections stay in what mimicry is held to.
func TestSideConnection(t *testing.T) {
	const host = "www.h3-a.test"

	serving := &quictrace.Conn{Host: host, Millis: 100, H3: &quictrace.H3{Requests: []quictrace.H3Request{{Millis: 5000, Path: "/done"}}}}
	unused := func(by string) *quictrace.Conn {
		return &quictrace.Conn{Host: host, Millis: 900, H3: &quictrace.H3{}, Close: &quictrace.Close{By: by, Millis: 905, Error: "Application error 0x100 (remote)"}}
	}
	elsewhere := unused("client")

	elsewhere.Host = "www.h3-b.test"

	late := unused("client")

	late.Close.Millis = 5900

	failed := unused("client")

	failed.Close.Error = "Application error 0x102 (remote)"

	early := &quictrace.Conn{Host: host, Millis: 4998, Datagrams: []quictrace.Datagram{{Packets: []quictrace.Packet{{Type: quictrace.PacketInitial}, {Type: quictrace.Packet0RTT}}}}}

	firefox := &profile.Spec{Browser: "firefox", Platform: "macos"}

	for _, c := range []struct {
		name string
		p    *profile.Spec
		q    *quictrace.Conn
		want bool
	}{
		{name: "closed by Firefox", p: firefox, q: unused("client"), want: true},
		{name: "closed by the server", p: firefox, q: unused("server")},
		{name: "idled out", p: firefox, q: unused("idle")},
		{name: "closed seconds later", p: firefox, q: late},
		{name: "closed with an error", p: firefox, q: failed},
		{name: "an unanswered 0-RTT attempt at the end", p: firefox, q: early},
		{name: "the page's", p: firefox, q: serving},
		{name: "to a host without another", p: firefox, q: elsewhere},
		{name: "another browser's", p: &profile.Spec{Browser: "chrome", Platform: "macos"}, q: unused("client")},
		{name: "Firefox on iOS's", p: &profile.Spec{Browser: "firefox", Platform: "ios"}, q: unused("client")},
		{name: "cut off with the last request", p: firefox, q: &quictrace.Conn{Host: host, Millis: 4998}, want: true},
		{name: "unanswered earlier", p: firefox, q: &quictrace.Conn{Host: host, Millis: 3000}},
		{name: "answered, unfinished", p: firefox, q: &quictrace.Conn{Host: host, Millis: 4998, Server: make([]quictrace.Datagram, 1)}},
	} {
		t.Run(c.name, func(t *testing.T) {
			page := &capture.Page{QUIC: []*quictrace.Conn{serving, c.q}}
			if got := capture.SideConnection(c.p, page, c.q); got != c.want {
				t.Errorf("SideConnection = %v, want %v", got, c.want)
			}
		})
	}
}
