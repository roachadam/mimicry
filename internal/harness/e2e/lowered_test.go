package e2e

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/roachadam/mimicry"
	"github.com/roachadam/mimicry/internal/harness/internal/capture"
	"github.com/roachadam/mimicry/internal/harness/internal/quictrace"
	"github.com/roachadam/mimicry/internal/harness/internal/server"
)

// loweredScenarios are the h3-lowered pages: a server that accepts 0-RTT
// and lowers the limits the ticket remembered (quic.loweredLimits).
var loweredScenarios = []*server.Scenario{server.H3Lowered, server.H3LoweredStreams, server.H3LoweredData, server.H3LoweredStreamData}

// Every h3-lowered page through mimicry on the browser's schedule, against
// every sample. Per resumed connection whose server lowered its limits, in
// order: the limits lowered; whether the client closed it, before or after
// sending its Finished, the packet types its CONNECTION_CLOSE went in, its
// error code, frame type and reason; whether a fresh QUIC connection
// followed at once; the *_BLOCKED frames it sent there and the error the
// server closed it with (the probe pages: whether a client that keeps the
// connection keeps to the lowered limits). Per request, the connections
// it went on: over TCP (at once after the close of the connection that
// carried it in 0-RTT, or not), on a lowered connection the client kept,
// on a fresh or a resumed one.
func TestLoweredLimitsMatchBrowser(t *testing.T) {
	for _, name := range testProfiles(t) {
		p, err := loadProfile(name)
		if err != nil {
			t.Fatal(err)
		}

		if twin := chromeTwin(t, p); twin != "" {
			t.Logf("%s: not run: its HTTP/3 rules are %s's, which runs (%s=1 runs both)", name, twin, repeatsEnv)

			continue
		}

		for _, sc := range loweredScenarios {
			t.Run(name+"/"+sc.Name, func(t *testing.T) {
				want := h3Captures(t, p, sc)

				t.Parallel()

				skip, unused := edgeGapsFor(t, capture.Source(p, sc.Name)+"/"+sc.Name, false)
				got := runH3Schedule(t, p, sc, want[0], skip, func(cfg *mimicry.Config) {
					cfg.BrowserQUICFallback = true
					cfg.BrowserDialDelay = true
				})

				compareLowered(t, viewLowered(got), want)
				unused()
			})
		}
	}
}

// compareLowered fails for each feature of got that no sample of want
// shows.
func compareLowered(t *testing.T, got map[string]string, want []*capture.Page) {
	t.Helper()

	samples := make([]map[string]string, len(want))
	keys := map[string]bool{}

	for i, w := range want {
		samples[i] = viewLowered(w)
		for k := range samples[i] {
			keys[k] = true
		}
	}

	for k := range got {
		keys[k] = true
	}

	for _, k := range slices.Sorted(func(yield func(string) bool) {
		for k := range keys {
			if !yield(k) {
				return
			}
		}
	}) {
		var seen []string

		for _, s := range samples {
			if v := s[k]; !slices.Contains(seen, v) {
				seen = append(seen, v)
			}
		}

		if !slices.Contains(seen, got[k]) {
			t.Errorf("%s:\n got %q\nwant %q", k, got[k], seen)
		}
	}
}

// viewLowered is what TestLoweredLimitsMatchBrowser compares of a page,
// keyed by feature ("lowered #N close", "request /h3/resume1.so").
func viewLowered(page *capture.Page) map[string]string {
	out := map[string]string{}
	kind := map[*quictrace.Conn]string{}
	n := 0
	serverClosed := false
	// closes are when the client closed the lowered connections it
	// closed: a request over TCP within 50 ms of one went at once.
	var closes []float64

	for i, c := range page.QUIC {
		limits := server.LoweredLimits(c)

		switch {
		case len(limits) > 0:
			kind[c] = "lowered"
		case c.Resumed:
			kind[c] = "resumed"
		default:
			kind[c] = "fresh"
		}

		if len(limits) == 0 {
			continue
		}

		n++

		key := fmt.Sprintf("lowered #%d ", n)

		out[key+"limits"] = strings.Join(limits, "+")
		out[key+"blocked"] = blockedFrames(c)

		if c.Close != nil && c.Close.By == "server" {
			// The server closed it (the client sent past a lowered
			// limit); what the client sends after a server's error close
			// is not this test's (profiles/evidence/gaps.md), so neither
			// its reply nor where the page's requests went are compared.
			class, _, _ := strings.Cut(c.Close.Error, " ")

			out[key+"close"] = "by the server: " + class
			serverClosed = true

			continue
		}

		how, at := clientClose(c)

		out[key+"close"] = how

		if at < 0 {
			continue
		}

		kind[c] = "lowered, closed"

		next := "none"

		if i+1 < len(page.QUIC) {
			nc := page.QUIC[i+1]

			switch {
			case float64(nc.Millis)-at <= 100 && !nc.Resumed:
				next = "fresh at once"
			case nc.Resumed:
				next = "resumed later"
			default:
				next = "fresh later"
			}
		}

		out[key+"next QUIC connection"] = next

		closes = append(closes, at)
	}

	if serverClosed {
		return out
	}

	type carrier struct {
		at  float64
		via string
	}

	sent := map[string][]carrier{}

	for _, tr := range page.H2 {
		for _, r := range tr.Requests {
			at := float64(tr.Millis)
			for _, f := range tr.Frames {
				if f.Type == "HEADERS" && f.Stream == r.Stream {
					at += float64(f.Millis)

					break
				}
			}

			via := "tcp"
			if slices.ContainsFunc(closes, func(c float64) bool {
				// The two sockets' readers stamp their arrivals apart:
				// the request can be read a millisecond or two first.
				return math.Abs(at-c) <= 50
			}) {
				via = "tcp at once"
			}

			sent[nameOf(r.Path)] = append(sent[nameOf(r.Path)], carrier{
				at:  at,
				via: via,
			})
		}
	}

	for _, c := range page.QUIC {
		if c.H3 == nil || kind[c] == "lowered, closed" {
			// What quic-go read of the requests the client sent in 0-RTT
			// before it closed depends on its goroutines.
			continue
		}

		for _, r := range c.H3.Requests {
			sent[nameOf(r.Path)] = append(sent[nameOf(r.Path)], carrier{
				at:  float64(r.Millis),
				via: "quic " + kind[c],
			})
		}
	}

	for path, cs := range sent {
		if !strings.HasPrefix(path, "/h3/") {
			continue
		}

		slices.SortStableFunc(cs, func(a, b carrier) int {
			switch {
			case a.at < b.at:
				return -1
			case a.at > b.at:
				return 1
			}

			return 0
		})

		vias := make([]string, len(cs))
		for i, c := range cs {
			vias[i] = c.via
		}

		out["request "+path] = strings.Join(vias, ", ")
	}

	return out
}

// nameOf is a request path without its query.
func nameOf(path string) string {
	p, _, _ := strings.Cut(path, "?")

	return p
}

// clientClose describes the client's first CONNECTION_CLOSE on c and when
// it sent it on the page's clock: "none" and -1 without one. It names the
// packet types of the datagram that carried it, and whether the client's
// Finished had gone before.
func clientClose(c *quictrace.Conn) (string, float64) {
	finished, _ := c.FinishedDatagram()

	for di, d := range c.Datagrams {
		var (
			types []string
			frame *quictrace.Frame
		)

		for pi := range d.Packets {
			pk := &d.Packets[pi]
			for fi := range pk.Frames {
				if f := &pk.Frames[fi]; f.Type == quictrace.FrameConnectionClose {
					types = append(types, pk.Type)
					frame = cmpOr(frame, f)
				}
			}
		}

		if frame == nil {
			continue
		}

		when := "before its Finished"
		if finished >= 0 && finished < di {
			when = "after its Finished"
		}

		code := uint64(0)
		if frame.ErrorCode != nil {
			code = *frame.ErrorCode
		}

		return fmt.Sprintf("%s, in %s: code 0x%x, frame 0x%x, %q", when, strings.Join(types, "+"), code, frame.FrameType, frame.Reason), float64(c.Millis) + float64(d.Micros)/1000
	}

	return "none", -1
}

// cmpOr is a, or b if a is nil.
func cmpOr(a, b *quictrace.Frame) *quictrace.Frame {
	if a != nil {
		return a
	}

	return b
}

// blockedFrames lists the distinct *_BLOCKED frames the client sent on c,
// with their limits, in the order first sent.
func blockedFrames(c *quictrace.Conn) string {
	var out []string

	for _, d := range c.Datagrams {
		for _, pk := range d.Packets {
			for _, f := range pk.Frames {
				if !strings.HasSuffix(f.Type, "_BLOCKED") {
					continue
				}

				if s := fmt.Sprintf("%s %d", f.Type, f.Max); !slices.Contains(out, s) {
					out = append(out, s)
				}
			}
		}
	}

	return strings.Join(out, ", ")
}
