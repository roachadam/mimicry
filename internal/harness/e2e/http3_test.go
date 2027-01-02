package e2e

import (
	"encoding/hex"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/roachadam/mimicry"
	"github.com/roachadam/mimicry/internal/h3"
	"github.com/roachadam/mimicry/internal/harness/internal/capture"
	"github.com/roachadam/mimicry/internal/harness/internal/quictrace"
	"github.com/roachadam/mimicry/internal/harness/internal/server"
	"github.com/roachadam/mimicry/internal/qpack"
	"github.com/roachadam/mimicry/profile"
)

// Every request of the h3-discovery and h3-page pages through mimicry, with
// the browser's pauses (the 35 s idle included), against every sample
// (Chrome's and Firefox's -h3-local-roots captures, Safari's unforced):
//
//   - transport: HTTP/2 or HTTP/3, which connection, 0-RTT, the TCP/QUIC
//     start on Alt-Svc, GOAWAYs;
//   - per QUIC connection: first flight, ClientHello, transport parameters,
//     0-RTT packets, NEW_CONNECTION_IDs, credit frames, close;
//   - HTTP/3: streams, SETTINGS, control frames, QPACK instructions, and per
//     request field lines, frames, PRIORITY_UPDATE and end.
//
// Features the samples agree on must match; others are logged; numbers lie
// within the samples' range. Per-connection draws are held to the profile's
// rule instead (quicRuleViolations), and compareDraws catches a repeated draw.
func TestHTTP3MatchesBrowser(t *testing.T) {
	for _, name := range testProfiles(t) {
		t.Run(name+"/rules", func(t *testing.T) {
			t.Parallel()

			p, err := loadProfile(name)
			if err != nil {
				t.Fatal(err)
			}

			if p.QUIC == nil {
				t.Fatal("the profile has no quic section")
			}

			skips := map[string]func(string) bool{}

			var unused []func()

			for _, c := range capturedConns(t, p) {
				skip, ok := skips[c.source]
				if !ok {
					var u func()

					skip, u = gapsFor(t, c.source+"/rules")
					skips[c.source], unused = skip, append(unused, u)
				}

				for _, v := range quicRuleViolations(p, c.c, t.Logf) {
					if !skip(c.at + ": " + v) {
						t.Errorf("%s: the profile's rule does not describe the browser: %s", c.at, v)
					}
				}
			}

			for _, u := range unused {
				u()
			}
		})

		for _, sc := range []*server.Scenario{server.H3Discovery, server.H3Page} {
			t.Run(name+"/"+sc.Name, func(t *testing.T) {
				t.Parallel()

				p, err := loadProfile(name)
				if err != nil {
					t.Fatal(err)
				}

				if p.HTTP3 == nil || p.QUIC == nil {
					t.Fatal("the profile has no http3 or quic section")
				}

				want := h3Captures(t, p, sc)
				got := runH3Page(t, p, sc, want[0])
				skip, unused := gapsFor(t, capture.Source(p, sc.Name)+"/"+sc.Name)

				skip = sideGaps(t, p, sc, skip)
				compareH3Page(t, p, got, want, flightRefs(t, p), skip)
				unused()
			})
		}
	}
}

// markupLag is the pause TestHTTP3MarkupMatchesBrowserWhenSlow puts between
// a page's markup requests: far longer than a QUIC handshake on loopback,
// as a loaded machine may take between them.
const markupLag = 100 * time.Millisecond

// The h3-discovery page's markup requests through mimicry with markupLag
// between them, as a loaded machine may send them: each still goes over
// the protocol and connection the browser's did, Chrome's over HTTP/2
// though the first starts a QUIC connection beside it, and reaches the
// server at once (sendMarkup).
func TestHTTP3MarkupMatchesBrowserWhenSlow(t *testing.T) {
	for _, name := range testProfiles(t) {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			// Its markup's arrival times are held net of the process's
			// stalls (sendMarkup).
			stalls.watch()

			p, err := loadProfile(name)
			if err != nil {
				t.Fatal(err)
			}

			sc := server.H3Discovery
			want := h3Captures(t, p, sc)
			steps := h3Steps(t, sc)
			host := steps[0].Host
			s := startPage(t, p, sc)

			page, err := url.Parse(s.url(host, "/"))
			if err != nil {
				t.Fatal(err)
			}

			s.send(http.MethodGet, page.String(), mimicry.Request{}, nil, "")

			markup, _ := pageSteps(steps, "/", sentOrder(want[0]))
			headStart(s, want[0], steps, markup, page)
			sendMarkup(s, markup, page, markupLag)

			gotT := transports(finishH3Page(s, page))
			skip, _ := gapsFor(t, capture.Source(p, sc.Name)+"/"+sc.Name)

			for _, st := range markup {
				compareTransport(t, st.Path(), gotT, want, skip)
			}
		})
	}
}

// h3Captures loads the browser's capture of sc p is checked against: the
// -h3-local-roots one where it exists (Chrome, Firefox), else the unforced
// one (Safari), rewritten to p's version where inherited, without the
// browser's unused opening connection (dropUnusedOpenings). As
// loadSamples, it skips the test when the capture is one of
// missingCaptures.
func h3Captures(t *testing.T, p *profile.Spec, sc *server.Scenario) []*capture.Page {
	t.Helper()

	rest := ".local-roots.pagetrace.json.gz"
	if path, _, _ := capturePath(t, p, sc.Name, rest); !exists(path) {
		rest = ".pagetrace.json.gz"
	}

	pages, err := loadPages(t, p, sc.Name, rest)
	if err != nil {
		t.Fatal(err)
	}

	dropUnusedOpenings(p, sc.Name, pages)

	return pages
}

// exists reports whether the file at path exists.
func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// h3Steps are sc's steps; it fails t on a scenario h3StepsOf lacks.
func h3Steps(t testing.TB, sc *server.Scenario) []server.H3Step {
	t.Helper()

	steps, ok := h3StepsOf(sc)
	if !ok {
		t.Fatalf("no H3 steps for scenario %s", sc.Name)
	}

	return steps
}

// h3StepsOf are sc's steps; false for a scenario it does not list.
func h3StepsOf(sc *server.Scenario) ([]server.H3Step, bool) {
	switch sc {
	case server.H3Discovery:
		return server.H3DiscoverySteps(), true
	case server.H3Page:
		return server.H3PageSteps(), true
	case server.H3Blackhole:
		return server.H3BlackholeSteps(), true
	case server.H3Broken:
		return server.H3BrokenSteps(), true
	case server.H3VN:
		return server.H3VNSteps(), true
	case server.H3V2:
		return server.H3V2Steps(), true
	case server.H3Download:
		return server.H3DownloadSteps(), true
	case server.H3Early, server.H3TooEarly:
		return server.H3EarlySteps(), true
	case server.H3ResumeTable:
		return server.H3ResumeTableSteps(), true
	case server.H3StreamsBlocked:
		return server.H3StreamsBlockedSteps(), true
	case server.Bodiless:
		return server.BodilessSteps(), true
	case server.ClientHints:
		return server.ClientHintsSteps(), true
	case server.H3Quit:
		return server.H3QuitSteps(), true
	}

	if len(server.LoweredCases(sc)) > 0 {
		return server.H3LoweredSteps(sc), true
	}

	return nil, false
}

// firstPageDelay is how long after the first QUIC connection to host
// started the browser's page sent its first request over it: the page's
// parse and script start, which mimicry lacks. Waiting as long gives the
// Alt-Svc connection the browser's head start (headStart). Zero where it
// went on TCP.
func firstPageDelay(browser *capture.Page, host string, steps []server.H3Step) time.Duration {
	offset := map[string]int64{}

	var pauses int64

	for _, st := range steps {
		if st.Page != "/" {
			continue
		}

		if st.Tag == "" {
			pauses += int64(st.PauseMillis)
		}

		offset[st.Path()] = pauses
	}

	for _, c := range browser.QUIC {
		if c.Host != host {
			continue
		}

		least, found := int64(0), false
		if c.H3 != nil {
			for _, r := range c.H3.Requests {
				o, ok := offset[r.Path]
				if d := r.Millis - c.Millis - o; ok && (!found || d < least) {
					least, found = d, true
				}
			}
		}

		return time.Duration(max(least, 0)) * time.Millisecond
	}

	return 0
}

// quicUpWait bounds how long awaitH3 waits for mimicry's QUIC connection
// to come up: a handshake on loopback takes milliseconds, a second or two
// on a loaded machine. Past it the page goes on, and its comparison fails.
const quicUpWait = 10 * time.Second

// headStart gives the page at / the browser's head start before its first
// request, the first of next: firstPageDelay, then awaitH3.
func headStart(s *pageSession, browser *capture.Page, steps, next []server.H3Step, page *url.URL) {
	s.t.Helper()

	pause(s.t, firstPageDelay(browser, steps[0].Host, steps))

	if len(next) > 0 && transports(browser)[next[0].Path()].proto == "h3" {
		awaitH3(s, next[0], page)
	}
}

// awaitH3 holds st, the page's first request, which the browser sent over
// HTTP/3, as long as mimicry would send it over TCP (Transport.Plan; up to
// quicUpWait). The browser's connection was up long before: Firefox's,
// validated in the background after the Alt-Svc, sent its Finished 0–4 ms
// after it started and carried the page's first request 49–253 ms after
// (every h3-discovery and h3-page sample; 56–142 ms in h3-resume-table's).
// On a loaded machine mimicry's handshake can outlast that head start, and
// its requests then rightly go on TCP, as Firefox's would before
// validation: the comparison is of where requests go with the connection
// in the browser's state, not of how long a handshake takes on this
// machine.
func awaitH3(s *pageSession, st server.H3Step, page *url.URL) {
	t := s.t
	t.Helper()

	method, r, h := h3StepRequest(st, page)

	req, err := s.request(method, s.url(st.Host, st.Path()), r, h, st.Body)
	if err != nil {
		t.Fatal(err)
	}

	start := time.Now()

	for {
		plan, err := s.transport().Plan(req)
		if err != nil {
			t.Fatal(err)
		}

		// HTTP/3, or a race between QUIC and TCP that connecting decides.
		if plan.Protocol == "HTTP/3.0" || plan.Protocol == "" {
			return
		}

		if time.Since(start) > quicUpWait {
			t.Logf("%s: mimicry still sends it over %s %v after the browser's head start, where the browser's went over HTTP/3", st.Path(), plan.Protocol, quicUpWait)

			return
		}

		pause(t, time.Millisecond)
	}
}

// h3ScriptTurn stands for the browser's script turn before fetch('/done'),
// with margin.
const h3ScriptTurn = 10 * time.Millisecond

// runH3Page walks sc's pages through mimicry as profile p: the typed
// navigation to /, then each page's markup requests in the order browser
// sent them, then its script's steps after their pauses, a navigation
// ending a page, and fetch('/done') from the last page.
func runH3Page(t *testing.T, p *profile.Spec, sc *server.Scenario, browser *capture.Page) *capture.Page {
	t.Helper()

	return runH3PageWith(t, p, sc, browser, nil)
}

// runH3PageWith is runH3Page with the client's Config changed by config,
// when not nil.
func runH3PageWith(t *testing.T, p *profile.Spec, sc *server.Scenario, browser *capture.Page, config func(*mimicry.Config)) *capture.Page {
	t.Helper()
	// Its connections' ACK delays are held net of the process's stalls.
	stalls.watch()

	return driveH3Page(t, startPageWith(t, p, sc, config), sc, browser)
}

// driveH3Page loads sc's page on s as the browser did (runH3Page) and
// returns the server's capture of it.
func driveH3Page(t *testing.T, s *pageSession, sc *server.Scenario, browser *capture.Page) *capture.Page {
	t.Helper()

	s.planEvery()

	steps := h3Steps(t, sc)
	order := sentOrder(browser)
	host := steps[0].Host

	page, err := url.Parse(s.url(host, "/"))
	if err != nil {
		t.Fatal(err)
	}

	s.send(http.MethodGet, page.String(), mimicry.Request{}, nil, "")

	for path := "/"; path != ""; {
		markup, scripted := pageSteps(steps, path, order)
		if path == "/" {
			headStart(s, browser, steps, slices.Concat(markup, scripted), page)
		}

		sendMarkup(s, markup, page, 0)

		next := ""
		for _, st := range scripted {
			pause(t, time.Duration(st.PauseMillis)*time.Millisecond)

			sendScripted(s, browser, st, page)

			if st.Kind == "navigate" {
				// The page navigates by script, without user activation:
				// location.href, or a form's submit().
				target := s.url(st.Host, st.Path())

				// A redirect's next document is where it lands.
				next = st.Path()
				if i := slices.IndexFunc(steps, func(l server.H3Step) bool {
					return st.Redirect != "" && l.Label == st.Redirect
				}); i >= 0 {
					target, next = s.url(steps[i].Host, steps[i].Path()), steps[i].Path()
				}

				if page, err = url.Parse(target); err != nil {
					t.Fatal(err)
				}

				break
			}
		}

		path = next
	}

	return finishH3Page(s, page)
}

// pageSteps are the steps of the page at path: its markup's, in the order
// the browser sent them (sentOrder), and its script's.
func pageSteps(steps []server.H3Step, path string, order map[string]int) (markup, scripted []server.H3Step) {
	for _, st := range steps {
		switch {
		case st.Page != path:
		case st.Tag != "":
			markup = append(markup, st)
		default:
			scripted = append(scripted, st)
		}
	}

	slices.SortStableFunc(markup, func(a, b server.H3Step) int {
		return order[a.Path()] - order[b.Path()]
	})

	return markup, scripted
}

// pause waits d, failing t if its context ends first.
func pause(t *testing.T, d time.Duration) {
	t.Helper()

	select {
	case <-time.After(d):
	case <-t.Context().Done():
		t.Fatal(t.Context().Err())
	}
}

// markupArrival bounds how long a markup request may take to reach the
// server once made, net of the process's stalls (sendMarkup): one
// loopback trip on a loaded machine, well short of what a request waiting
// for the QUIC attempt beside it takes (Chrome's race delay,
// http3.discovery.fallback.tcpDelayMs 305–306). It does not keep the
// hold shorter than Chrome's first PTO (quic.loss.initialPtoMs 300): a
// held connection that probes is left out of packetFeatures.
const markupArrival = 150 * time.Millisecond

// sendMarkup makes a page's markup requests as the browser's parser does:
// each as soon as the one before reached the server, without waiting for
// its response, pausing between before each but the first. Chrome's
// h3-discovery markup went out 0–2 ms apart, all before the QUIC
// connection the first started beside them was up (its Finished 0–9 ms
// after the last, 6 of 6 samples on macOS and Windows), so over HTTP/2.
// On a loaded machine mimicry's handshake could beat a later one, which
// would then rightly go over HTTP/3, so the server answers no QUIC client
// that appears meanwhile until the server has received them all
// (quicHold). Each must reach the server within markupArrival: the hold
// would otherwise hide a request that waits for QUIC, which the browser's
// did not.
func sendMarkup(s *pageSession, markup []server.H3Step, page *url.URL, between time.Duration) {
	t := s.t
	t.Helper()
	s.quic.hold()

	defer s.quic.release()

	var wg sync.WaitGroup

	errs := make(chan error, len(markup))

	for i, st := range markup {
		if i > 0 {
			pause(t, between)
		}

		arrived := s.expect(st.Path())
		method, r, h := h3StepRequest(st, page)
		start := time.Now()

		wg.Go(func() {
			if err := s.do(method, s.url(st.Host, st.Path()), r, h, st.Body); err != nil {
				errs <- fmt.Errorf("%s: %w", st.Path(), err)
			}
		})

		select {
		case <-arrived:
		case err := <-errs:
			t.Fatal(err)
		case <-t.Context().Done():
			t.Fatal(t.Context().Err())
		}

		if d := time.Since(start) - stalls.stalled(start, time.Now()); d > markupArrival {
			t.Errorf("%s reached the server %v after it was made (net of stalls), more than %v: it waited (for QUIC?) where the browser's went at once", st.Path(), d.Round(time.Millisecond), markupArrival)
		}
	}

	s.quic.release()
	wg.Wait()
	close(errs)

	for err := range errs {
		t.Fatal(err)
	}
}

// Replaying a browser's HTTP/3 requests through the profile's http3.qpack
// encoder reproduces every field section and encoder instruction byte for
// byte, on every connection of every h3 capture, a connection resumed
// with 0-RTT as qpack.resumed says.
func TestQPACKReproducesBrowserSections(t *testing.T) {
	for _, name := range testProfiles(t) {
		t.Run(name, func(t *testing.T) {
			p, err := loadProfile(name)
			if err != nil {
				t.Fatal(err)
			}

			if p.HTTP3 == nil {
				t.Fatal("the profile has no http3 section")
			}

			for _, sc := range []*server.Scenario{server.H3Discovery, server.H3Page, server.H3ResumeTable} {
				for _, cond := range []string{"", ".local-roots"} {
					// As captured: the encoded bytes are compared. A
					// version no longer installable as the brand has its
					// testing build's capture instead: QPACK is the
					// network stack's (capture.TestingPages).
					path, _, _ := capturePath(t, p, sc.Name, cond+".pagetrace.json.gz")
					if !exists(path) {
						tp, err := capture.TestingPages(captureDir, p, sc.Name, cond)
						if err != nil {
							t.Fatal(err)
						}

						if tp == "" {
							continue
						}

						path = tp
					}

					pages, err := capture.LoadPages(path)
					if err != nil {
						t.Fatal(err)
					}

					for i, page := range pages {
						for j, c := range page.QUIC {
							if c.H3 == nil || len(c.H3.Requests) == 0 {
								continue
							}

							t.Run(fmt.Sprintf("%s%s sample %d connection %d", sc.Name, cond, i+1, j+1), func(t *testing.T) {
								reencode(t, p.HTTP3, sc, c)
							})
						}
					}
				}
			}
		})
	}
}

// reencode encodes c's requests' field lists in stream order and checks
// each section and the encoder stream against the browser's. A connection
// resumed with 0-RTT, under a profile with qpack.resumed, starts from the
// SETTINGS remembered from the same server, which arrive again before the
// first request whose HEADERS went in 1-RTT.
func reencode(t *testing.T, h *profile.HTTP3, sc *server.Scenario, c *quictrace.Conn) {
	t.Helper()

	enc := qpack.NewEncoder(h3.QPACKConfig(h))
	capacity, blocked := uint64(0), uint64(0)

	for _, st := range sc.H3Settings() {
		switch st[0] {
		case quictrace.SettingQPACKMaxTableCapacity:
			capacity = st[1]
		case quictrace.SettingQPACKBlockedStreams:
			blocked = st[1]
		}
	}

	// settings applies the server's SETTINGS as they arrive.
	settings := func() {
		enc.SetPeerSettings(capacity, blocked)
	}

	if h.QPACK.Resumed != "" && sentIn(c, quictrace.Packet0RTT) && capacity > 0 {
		enc.SetPeerSettings(capacity, blocked)

		settings = func() {
			enc.SetPeerSettings(capacity, blocked)

			if h.QPACK.Resumed == profile.QPACKResumedRepeat {
				enc.RepeatCapacity()
			}
		}
	} else {
		settings()

		settings = nil
	}

	var want []quictrace.EncoderInstruction
	for _, s := range c.H3.Streams {
		want = append(want, s.Encoder...)
	}

	decoded := quictrace.NewTable(capacity)

	var got []quictrace.EncoderInstruction

	reqs := slices.Clone(c.H3.Requests)
	slices.SortFunc(reqs, func(a, b quictrace.H3Request) int {
		return int(a.Stream) - int(b.Stream)
	})

	for _, r := range reqs {
		fields := make([]qpack.Field, 0, len(r.Section.Fields))
		for _, fl := range r.Section.Fields {
			fields = append(fields, qpack.Field{
				Name:  fl.Name,
				Value: fl.Value,
			})
		}

		if settings != nil && streamPacket(c, r.Stream) == quictrace.Packet1RTT {
			settings()

			settings = nil
		}

		ins, block := enc.Encode(r.Stream, fields)
		read, n, err := decoded.ReadEncoderStream(ins)

		if err != nil || n != len(ins) {
			t.Fatalf("%s: encoder stream unreadable (%d of %d bytes): %v", r.Path, n, len(ins), err)
		}

		got = append(got, read...)

		if hex.EncodeToString(block) != r.Block {
			sec, err := decoded.DecodeSection(block)
			t.Fatalf("%s: section differs (%v)\n got %+v\nwant %+v", r.Path, err, sec, r.Section)
		}

		if r.Section.RequiredInsertCount > 0 {
			if err := enc.OnDecoderStream(qpack.AppendSectionAck(nil, r.Stream)); err != nil {
				t.Fatal(err)
			}
		}
	}

	for i := range max(len(got), len(want)) {
		var g, w string
		if i < len(got) {
			g = fmt.Sprintf("%+v", got[i])
		}

		if i < len(want) {
			w = fmt.Sprintf("%+v", want[i])
		}

		if g != w {
			t.Fatalf("encoder instruction %d:\n got %s\nwant %s", i+1, g, w)
		}
	}
}

// sentIn reports whether the client sent c a packet of type typ.
func sentIn(c *quictrace.Conn, typ string) bool {
	for _, d := range c.Datagrams {
		for _, pk := range d.Packets {
			if pk.Type == typ {
				return true
			}
		}
	}

	return false
}

// streamPacket is the type of the packet that carried stream id's first
// STREAM frame on c, or "".
func streamPacket(c *quictrace.Conn, id uint64) string {
	for _, d := range c.Datagrams {
		for _, pk := range d.Packets {
			for _, fr := range pk.Frames {
				if fr.Type == quictrace.FrameStream && fr.Stream != nil && *fr.Stream == id {
					return pk.Type
				}
			}
		}
	}

	return ""
}

// Every scenario with an h3 page has steps in h3StepsOf, so none reaches
// its default; ech-h3 serves HTTP/3 with a page of its own (ECHH3Steps).
func TestH3StepsCoverScenarios(t *testing.T) {
	for _, sc := range server.Scenarios {
		if !sc.HTTP3() || sc == server.ECHH3 {
			continue
		}

		if _, ok := h3StepsOf(sc); !ok {
			t.Errorf("h3StepsOf lacks %s", sc.Name)
		}
	}
}
