package e2e

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/roachadam/mimicry/internal/harness/internal/quictrace"
	"github.com/roachadam/mimicry/internal/harness/internal/server"
)

// TestH3QuitMatchesBrowser replays h3-quit: once the page is done, the
// client's CloseIdleConnections must close each HTTP/3 connection as the
// browser closed its own as it quit (http3.shutdown): the same
// CONNECTION_CLOSE, with an ACK in its packet or without.
func TestH3QuitMatchesBrowser(t *testing.T) {
	for _, name := range testProfiles(t) {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			p, err := loadProfile(name)
			if err != nil {
				t.Fatal(err)
			}

			if path, _, _ := capturePath(t, p, server.H3Quit.Name, ".local-roots.pagetrace.json.gz"); !exists(path) {
				t.Skip("no h3-quit capture")
			}

			var want []string

			for _, page := range h3Captures(t, p, server.H3Quit) {
				for _, c := range page.QUIC {
					if c.H3 != nil && !slices.Contains(want, quitClose(c)) {
						want = append(want, quitClose(c))
					}
				}
			}

			stalls.watch()

			s := startPageWith(t, p, server.H3Quit, nil)
			driveH3Page(t, s, server.H3Quit, h3Captures(t, p, server.H3Quit)[0])
			s.transport().CloseIdleConnections()

			// The close datagrams reach the server over loopback: under
			// load (the race detector, a busy CI runner) that can take
			// longer than a fixed pause.
			closed := func() bool {
				for _, c := range s.srv.RecordedQUIC() {
					if c.H3 != nil && quitClose(c) == "no CONNECTION_CLOSE" {
						return false
					}
				}

				return true
			}
			for deadline := time.Now().Add(5 * time.Second); !closed() && time.Now().Before(deadline); {
				time.Sleep(20 * time.Millisecond)
			}

			n := 0

			for _, c := range s.srv.RecordedQUIC() {
				if c.H3 == nil {
					continue
				}

				n++

				if got := quitClose(c); !slices.Contains(want, got) {
					t.Errorf("%s: closed with %s, want %v", c.Host, got, want)
				}
			}

			if n == 0 {
				t.Fatal("no HTTP/3 connection")
			}
		})
	}
}

// quitClose describes the client's first CONNECTION_CLOSE on c: frame
// type, error code and reason, and whether an ACK went in its packet.
func quitClose(c *quictrace.Conn) string {
	for _, d := range c.Datagrams {
		for _, pkt := range d.Packets {
			ack := slices.ContainsFunc(pkt.Frames, func(f quictrace.Frame) bool {
				return f.Type == quictrace.FrameAck
			})

			for _, f := range pkt.Frames {
				if f.Type != quictrace.FrameConnectionClose {
					continue
				}

				code := "none"
				if f.ErrorCode != nil {
					code = fmt.Sprintf("%#x", *f.ErrorCode)
				}

				return fmt.Sprintf("frame %#x error %s reason %q ack %v", f.Code, code, f.Reason, ack)
			}
		}
	}

	return "no CONNECTION_CLOSE"
}
