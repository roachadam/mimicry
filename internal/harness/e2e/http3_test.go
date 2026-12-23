package e2e

import (
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"net"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/roachadam/mimicry"
	"github.com/roachadam/mimicry/internal/h3"
	"github.com/roachadam/mimicry/internal/harness/internal/capture"
	"github.com/roachadam/mimicry/internal/harness/internal/diff"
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
			steps := h3Steps(sc)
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

// h3Steps are sc's steps.
func h3Steps(sc *server.Scenario) []server.H3Step {
	switch sc {
	case server.H3Page:
		return server.H3PageSteps()
	case server.H3Blackhole:
		return server.H3BlackholeSteps()
	case server.H3Broken:
		return server.H3BrokenSteps()
	case server.H3VN:
		return server.H3VNSteps()
	case server.H3V2:
		return server.H3V2Steps()
	case server.H3Download:
		return server.H3DownloadSteps()
	case server.H3Early, server.H3TooEarly:
		return server.H3EarlySteps()
	case server.H3ResumeTable:
		return server.H3ResumeTableSteps()
	case server.H3StreamsBlocked:
		return server.H3StreamsBlockedSteps()
	case server.Bodiless:
		return server.BodilessSteps()
	case server.ClientHints:
		return server.ClientHintsSteps()
	}

	return server.H3DiscoverySteps()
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

	s := startPageWith(t, p, sc, config)
	s.planEvery()

	steps := h3Steps(sc)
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

// quicHold is a page session's QUIC server socket. While it holds, what the
// server sends a client whose first datagram came meanwhile waits until
// release, so no QUIC connection started meanwhile completes its
// handshake; clients from before go on as usual.
type quicHold struct {
	net.PacketConn

	mu      sync.Mutex
	holding bool
	// known are the clients that sent anything; fresh those whose first
	// datagram came while holding.
	known map[string]bool
	fresh map[string]bool
	held  []heldDatagram
}

// heldDatagram is a datagram quicHold holds and its destination.
type heldDatagram struct {
	b    []byte
	addr net.Addr
}

func newQUICHold(pc net.PacketConn) *quicHold {
	return &quicHold{
		PacketConn: pc,
		known:      map[string]bool{},
		fresh:      map[string]bool{},
	}
}

func (h *quicHold) hold() {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.holding = true
}

// release sends what h held, in order, and holds nothing more.
func (h *quicHold) release() {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.holding = false
	for _, d := range h.held {
		// One lost is QUIC's to recover, as any on the wire.
		_, _ = h.PacketConn.WriteTo(d.b, d.addr)
	}

	h.held = nil
	clear(h.fresh)
}

func (h *quicHold) ReadFrom(p []byte) (int, net.Addr, error) {
	n, addr, err := h.PacketConn.ReadFrom(p)
	if err != nil {
		return n, addr, err
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	if k := addr.String(); !h.known[k] {
		h.known[k] = true
		h.fresh[k] = h.holding
	}

	return n, addr, nil
}

func (h *quicHold) WriteTo(p []byte, addr net.Addr) (int, error) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.holding && h.fresh[addr.String()] {
		h.held = append(h.held, heldDatagram{
			b:    slices.Clone(p),
			addr: addr,
		})

		return len(p), nil
	}

	return h.PacketConn.WriteTo(p, addr)
}

// SetReadBuffer, SetWriteBuffer and SyscallConn are the socket's, so the
// server sets h up as it would the socket.
func (h *quicHold) SetReadBuffer(n int) error {
	c, ok := h.PacketConn.(interface{ SetReadBuffer(n int) error })
	if !ok {
		return errors.New("socket has no read buffer to set")
	}

	return c.SetReadBuffer(n)
}

func (h *quicHold) SetWriteBuffer(n int) error {
	c, ok := h.PacketConn.(interface{ SetWriteBuffer(n int) error })
	if !ok {
		return errors.New("socket has no write buffer to set")
	}

	return c.SetWriteBuffer(n)
}

func (h *quicHold) SyscallConn() (syscall.RawConn, error) {
	c, ok := h.PacketConn.(syscall.Conn)
	if !ok {
		return nil, errors.New("socket has no syscall connection")
	}

	return c.SyscallConn()
}

// finishH3Page ends s's h3 page at page as its script does, with
// fetch('/done'), and returns the page's capture, having checked the plans
// of its requests where s plans them (planEvery).
func finishH3Page(s *pageSession, page *url.URL) *capture.Page {
	s.t.Helper()
	// The page's script asks for /done a few milliseconds after the last
	// response (2–3 ms in the captures); mimicry has no script turn, and
	// the server snapshots every connection when /done arrives, so a
	// connection answered in 0.5-RTT would lose its last packets
	// (Firefox's fourth NEW_CONNECTION_ID, sent once the server retires
	// the first connection ID after the handshake).
	time.Sleep(h3ScriptTurn)
	s.send(http.MethodGet, s.url(page.Hostname(), "/done"), mimicry.Request{
		Kind: mimicry.Fetch,
		From: page,
	}, nil, "")

	for {
		select {
		case c := <-s.captures:
			if c.Finished && c.Page != nil {
				if s.planning != nil {
					s.checkPlans(c.Page)
				}

				return c.Page
			}

		case <-time.After(10 * time.Second):
			s.t.Fatal("no page capture")
		}
	}
}

// sentOrder numbers each path by when browser sent it: by connection
// (TCP ones first, in order), then within it.
func sentOrder(browser *capture.Page) map[string]int {
	out := map[string]int{}
	n := 0

	for _, tr := range browser.H2 {
		for _, r := range tr.Requests {
			if _, ok := out[r.Path]; !ok {
				out[r.Path] = n
			}

			n++
		}
	}

	for _, c := range browser.QUIC {
		if c.H3 == nil {
			continue
		}

		reqs := slices.Clone(c.H3.Requests)
		slices.SortFunc(reqs, func(a, b quictrace.H3Request) int {
			return int(a.Stream) - int(b.Stream)
		})

		for _, r := range reqs {
			if _, ok := out[r.Path]; !ok {
				out[r.Path] = n
			}

			n++
		}
	}

	return out
}

// earlyArrival bounds how long sendScripted holds the server's answer to a
// new QUIC connection for a 0-RTT request to arrive: far longer than a
// loaded machine takes to write it. Only a request that waits for the
// handshake meets it; it then goes in 1-RTT, and the comparison fails.
const earlyArrival = 5 * time.Second

// sendScripted makes st's request through mimicry from page, as the page's
// script makes it. Where the browser sent it in its connection's 0-RTT
// flight (sentEarly), the server answers no QUIC client that appears
// meanwhile (quicHold) until the request has reached it, for up to
// earlyArrival. Across a network the server's handshake comes after a
// client's first flight (Chrome's request left 0.1–0.4 ms after its
// control stream, chrome-157-linux h3-discovery); on loopback it comes
// within milliseconds, and mimicry writes the request on the request's
// goroutine once the dial has sent the connection's first packets (well
// under 2 ms later here), which on a loaded machine can wait longer for a
// CPU than the server takes to answer: the request then rightly goes in
// 1-RTT, as a client sends nothing in 0-RTT once its handshake is done.
func sendScripted(s *pageSession, browser *capture.Page, st server.H3Step, page *url.URL) {
	t := s.t
	t.Helper()

	method, r, h := h3StepRequest(st, page)
	target := s.url(st.Host, st.Path())

	if !sentEarly(browser, st.Path()) {
		s.send(method, target, r, h, st.Body)

		return
	}

	s.quic.hold()

	defer s.quic.release()

	arrived := s.expect(st.Path())
	done := make(chan error, 1)

	go func() {
		done <- s.do(method, target, r, h, st.Body)
	}()

	select {
	case <-arrived:
	case err := <-done:
		// Answered or failed, the server's notice aside: as below.
		done <- err
	case <-time.After(earlyArrival):
	case <-t.Context().Done():
		t.Fatal(t.Context().Err())
	}

	s.quic.release()

	if err := <-done; err != nil {
		t.Fatalf("%s: %v", st.Path(), err)
	}
}

// sentEarly reports whether browser sent its HTTP/3 request for path in a
// 0-RTT packet.
func sentEarly(browser *capture.Page, path string) bool {
	for _, c := range browser.QUIC {
		if c.H3 == nil {
			continue
		}

		for _, r := range c.H3.Requests {
			if r.Path == path {
				return streamPacket(c, r.Stream) == quictrace.Packet0RTT
			}
		}
	}

	return false
}

// h3StepRequest is how the page at page makes st's request: its method,
// how mimicry sends it (kind, page, credentials, mode, priority, whether
// the page delegates its client hints: server.ClientHintsDelegation), and
// the page's own headers.
func h3StepRequest(st server.H3Step, page *url.URL) (string, mimicry.Request, http.Header) {
	kinds := map[string]mimicry.Kind{
		"script": mimicry.InjectedScript,
		"style":  mimicry.Style,
		"image":  mimicry.InjectedImage,
		"iframe": mimicry.Frame,
		"font":   mimicry.Font,
		"fetch":  mimicry.Fetch,
		"xhr":    mimicry.XHR,
		"beacon": mimicry.Beacon,
	}
	kind := kinds[st.Kind]

	if st.Tag != "" {
		kind = map[string]mimicry.Kind{
			"script": mimicry.Script,
			"style":  mimicry.Style,
			"image":  mimicry.Image,
		}[st.Kind]
		if strings.Contains(st.Tag, " async ") {
			kind = mimicry.AsyncScript
		}
	}

	method := http.MethodGet
	if st.Method != "" {
		method = st.Method
	}

	h := http.Header{}
	for k, v := range st.Headers {
		h[k] = []string{v}
	}

	switch {
	case st.Kind == "navigate":
		// The page's script navigates, without user activation; a POST
		// submits a form.
		kind = mimicry.Navigate
		h["Sec-Fetch-User"] = nil

		if st.Method == http.MethodPost {
			// A form's enctype, with no field too.
			h.Set("Content-Type", "application/x-www-form-urlencoded")
		}

	case st.Kind == "beacon":
		// sendBeacon's string body: the browser sets the type.
		method = http.MethodPost

		h.Set("Content-Type", "text/plain;charset=UTF-8")

	case st.Body != "" && !slices.ContainsFunc(slices.Collect(maps.Keys(h)), func(k string) bool {
		return strings.EqualFold(k, "Content-Type")
	}):
		// fetch() and XHR send a string body as text (the Fetch
		// standard's extract a body).
		h.Set("Content-Type", "text/plain;charset=UTF-8")
	}

	return method, mimicry.Request{
		Kind:        kind,
		From:        page,
		Credentials: map[string]mimicry.Credentials{"": mimicry.CredentialsSameOrigin, "include": mimicry.CredentialsInclude, "omit": mimicry.CredentialsOmit}[st.Credentials],
		NoCORS:      st.Mode == "no-cors",
		Priority:    map[string]mimicry.Priority{"": mimicry.PriorityAuto, "high": mimicry.PriorityHigh, "low": mimicry.PriorityLow}[st.Priority],
		ClientHints: map[string]mimicry.HintDelegation{"": mimicry.HintsDefault, "delegated": mimicry.HintsDelegated, "withheld": mimicry.HintsWithheld}[server.ClientHintsDelegation(st)],
	}, h
}

// h3Transport is how one request went: protocol, host, the connection of
// that host's (TCP and QUIC counted apart, in order) and whether in 0-RTT.
type h3Transport struct {
	proto string
	host  string
	conn  int
	early bool
}

func (x h3Transport) String() string {
	s := fmt.Sprintf("%s %s #%d", x.proto, x.host, x.conn+1)
	if x.early {
		s += " 0-RTT"
	}

	return s
}

// transports maps each path (at its first sending, wireRequests' order) to
// how it went.
func transports(page *capture.Page) map[string]h3Transport {
	out := map[string]h3Transport{}

	for _, w := range wireRequests(page) {
		if _, ok := out[w.path]; !ok {
			out[w.path] = w.via
		}
	}

	return out
}

// quicConn is a page's QUIC connection by host and its place among that
// host's, or nil.
func quicConn(page *capture.Page, host string, n int) *quictrace.Conn {
	for _, c := range page.QUIC {
		if c.Host != host {
			continue
		}

		if n == 0 {
			return c
		}

		n--
	}

	return nil
}

// compareH3Page compares mimicry's page with every browser sample.
func compareH3Page(t *testing.T, p *profile.Spec, got *capture.Page, want []*capture.Page, flights map[bool][]*quictrace.Conn, skip func(string) bool) {
	t.Helper()

	gotT := transports(got)
	for path := range transports(want[0]) {
		compareTransport(t, path, gotT, want, skip)
	}

	for path := range gotT {
		if _, ok := transports(want[0])[path]; !ok {
			t.Errorf("%s: sent, the browser did not", path)
		}
	}

	compareFeatures(t, "TCP", tcpFeatures(got), mapEach(want, tcpFeatures), skip)
	compareFeatures(t, "QUIC", quicHosts(got), mapEach(want, quicHosts), skip)

	seen := map[string]int{}
	for _, c := range got.QUIC {
		n := seen[c.Host]
		seen[c.Host]++

		label := fmt.Sprintf("QUIC %s #%d", c.Host, n+1)

		var refs []*quictrace.Conn

		for _, sample := range want {
			if w := quicConn(sample, c.Host, n); w != nil {
				refs = append(refs, w)
			}
		}

		if len(refs) == 0 {
			t.Errorf("%s: the browser opened no such connection", label)

			continue
		}

		t.Run(fmt.Sprintf("%s#%d", c.Host, n+1), func(t *testing.T) {
			compareQUICConn(t, p, c, refs, flights[c.Resumed], skip)
		})
	}

	compareDraws(t, p, got)
}

// compareTransport holds how path went in mimicry's page (gotT, its
// transports) to how it went in the browser's samples (want).
func compareTransport(t *testing.T, path string, gotT map[string]h3Transport, want []*capture.Page, skip func(string) bool) {
	t.Helper()

	var forms []string
	for _, sample := range want {
		if x, ok := transports(sample)[path]; ok && !slices.Contains(forms, x.String()) {
			forms = append(forms, x.String())
		}
	}

	g, ok := gotT[path]
	switch {
	case (!ok || !slices.Contains(forms, g.String())) && skip("transport "+path):
	case !ok:
		t.Errorf("%s: not sent (browser: %s)", path, strings.Join(forms, " or "))
	case !slices.Contains(forms, g.String()):
		t.Errorf("%s: went %s, browser %s", path, g, strings.Join(forms, " or "))
	}
}

// compareDraws: what the profile draws per connection from so many values
// that two connections alike by chance is rarer than once in 10^9 (Chrome's
// shuffled transport parameters, its CRYPTO layout) differs between
// mimicry's connections of a page. The rules hold each draw to the
// profile's range; this catches the same draw on every connection.
func compareDraws(t *testing.T, p *profile.Spec, page *capture.Page) {
	t.Helper()

	draws := map[string][]string{}
	for _, c := range page.QUIC {
		// A resumed hello and its parameters differ from a full one's.
		group := fmt.Sprintf(" (resumed %v)", c.Resumed)
		if p.QUIC.TransportParameterOrder == profile.TransportParameterOrderShuffled {
			order := make([]string, 0, len(c.TransportParameters))
			for _, tp := range c.TransportParameters {
				order = append(order, tpName(tp.ID, tp.Grease))
			}

			k := "transport parameter order" + group

			draws[k] = append(draws[k], strings.Join(order, " "))
		}

		if p.QUIC.Crypto.Split == profile.CryptoSplitShuffle {
			var layout []string
			for _, d := range firstFlight(c) {
				for _, pk := range d.Packets {
					for _, f := range pk.Frames {
						if pk.Type == quictrace.PacketInitial {
							layout = append(layout, fmt.Sprintf("%s %d+%d", f.Type, f.Offset, f.Length))
						}
					}
				}
			}

			k := "CRYPTO layout" + group

			draws[k] = append(draws[k], strings.Join(layout, ", "))
		}
	}

	for what, vs := range draws {
		if len(vs) >= 2 && !slices.ContainsFunc(vs, func(v string) bool {
			return v != vs[0]
		}) {
			t.Errorf("%s: the same on all %d QUIC connections, which the profile draws per connection", what, len(vs))
		}
	}
}

// mapEach is f of each of in.
func mapEach[S, T any](in []S, f func(S) T) []T {
	out := make([]T, len(in))
	for i, s := range in {
		out[i] = f(s)
	}

	return out
}

// h3Gaps are known differences, by profile and feature (as compareFeatures
// labels it): the feature is not compared. A listed gap that no longer
// appears fails.
var h3Gaps = map[string]string{
	"firefox-158-macos/h3-page HTTP/3 /h3/font.so header list":                                                                                   firefoxFont,
	"firefox-158-macos/h3-page HTTP/3 /h3/font.so field lines":                                                                                   "as its header list",
	"firefox-158-windows/h3-page HTTP/3 /h3/font.so header list":                                                                                 firefoxFont,
	"firefox-158-windows/h3-page HTTP/3 /h3/font.so field lines":                                                                                 "as its header list",
	"firefox-159-macos/h3-page HTTP/3 /h3/font.so header list":                                                                                   firefoxFont,
	"firefox-159-macos/h3-page HTTP/3 /h3/font.so field lines":                                                                                   "as its header list",
	"firefox-159-windows/h3-page HTTP/3 /h3/font.so header list":                                                                                 firefoxFont,
	"firefox-159-windows/h3-page HTTP/3 /h3/font.so field lines":                                                                                 "as its header list",
	"firefox-159-linux/h3-page HTTP/3 /h3/font.so header list":                                                                                   firefoxFont,
	"firefox-159-linux/h3-page HTTP/3 /h3/font.so field lines":                                                                                   "as its header list",
	"firefox-159-windows/h3-discovery transport /h3/after-goaway.so":                                                                             "in 2 of 3 samples Firefox's burst of side connections (h3gen's sampleGaps) left no TCP race after the server's close and this fetch went on a fresh QUIC connection; in the third, as in all of firefox-158-windows's, on the raced TCP connection (#3, behind the unused opening connection); mimicry races as the profile says, on TCP #2",
	"firefox-158-macos/h3-discovery HTTP/3 /h3/markup-image2.so header list":                                                                     "Firefox gave the second page's only image u=4, i (its kind's u=5, i): a layout-driven image priority, pinned in kindsgen's h3PriorityGaps too",
	"firefox-158-macos/h3-discovery HTTP/3 /h3/markup-image2.so field lines":                                                                     "as its header list",
	"firefox-159-linux/h3-discovery HTTP/3 /h3/markup-image2.so header list":                                                                     "as firefox-158-macos's: Firefox 159 on Linux gave the second page's only image u=4, i in 3 of 3 samples (its kind's u=5, i): a layout-driven image priority, pinned in kindsgen's h3PriorityGaps too",
	"firefox-159-linux/h3-discovery HTTP/3 /h3/markup-image2.so field lines":                                                                     "as its header list",
	"safari-27-macos/h3-page TCP www.h3-a.test #2 goaway":                                                                                        "not the page's traffic: a second TCP connection repeating GET /h3/kinds.so with another user agent (Mac OS X 10_11_1), no referer and sec-fetch-site none, another system client (report http3-2026-10-25, section 4)",
	"firefox-159-ios/rules h3-page sample 1 connection 1 (www.h3-a.test): padding: datagram 3 carries an Initial packet in 1038 bytes, not 1200": "the iPhone's Initial probe (iosProbes): the server's first flight reached Firefox over Wi-Fi too late, so 35 ms in it resent its ClientHello as a 1038-byte unpadded datagram and a 1200-byte one; every other Initial of its h3-discovery and h3-page samples is 1200 bytes (h3gen's sampleGaps pins the same datagram)",
	// Edge's second Initial in 1 byte (h3gen's sampleGaps, secondInitialLength).
	"edge-157-macos/rules h3-discovery.local-roots sample 1 connection 3 (www.h3-a.test): packet numbers: the second Initial's in 1 bytes, not 2":               "Edge sent this resumed connection's second Initial (with its NEW_TOKEN token) with its packet number in 1 byte, as Chrome does with a token; Edge put it in 2 bytes in 115 of 123 connections, token or not, so quic.packetNumbers is shared_second_long; what decides is not on the wire (h3gen's sampleGaps pins the same connection as secondInitialLength)",
	"edge-158-macos/rules h3-discovery.local-roots sample 2 connection 4 (www.h3-a.test): packet numbers: the second Initial's in 1 bytes, not 2":               "as edge-157-macos's: Edge sent this resumed connection's second Initial (with its NEW_TOKEN token) with its packet number in 1 byte where most take 2, so quic.packetNumbers is shared_second_long (h3gen's sampleGaps pins the same connection as secondInitialLength)",
	"edge-158-macos/rules h3-page.local-roots sample 1 connection 2 (www.h3-b.test): packet numbers: Handshake 3 after 5, not one rising counter from 1":        "Edge's late ACK of the server's Initial went as Initial packet 5 at the head of the datagram carrying Handshake 3 and 1-RTT 4: numbered when built, put first as an Initial must be (h3gen's sampleGaps pins the same connection as coalescedOrder)",
	"edge-158-macos/rules h3-page.local-roots sample 2 connection 2 (www.h3-b.test): packet numbers: Handshake 3 after 5, not one rising counter from 1":        "as sample 1 connection 2",
	"brave-158-macos/rules h3-discovery.local-roots sample 2 connection 2 (www.h3-b.test): packet numbers: Handshake 3 after 5, not one rising counter from 1":  "as brave-157-macos's: Brave's late ACK of the server's Initial went as Initial packet 5 at the head of the datagram carrying Handshake 3 and 1-RTT 4: numbered when built, put first as an Initial must be (h3gen's sampleGaps pins the same connection as coalescedOrder)",
	"brave-158-windows/rules h3-discovery.local-roots sample 1 connection 4 (www.h3-a.test): packet numbers: the second Initial's in 1 bytes, not 2":            "as brave-157-windows's: Brave sent this resumed connection's second Initial (with its NEW_TOKEN token) with its packet number in 1 byte where most take 2, so quic.packetNumbers is shared_second_long (h3gen's sampleGaps pins the same connection as secondInitialLength)",
	"edge-158-windows/rules h3-discovery.local-roots sample 3 connection 4 (www.h3-a.test): packet numbers: the second Initial's in 1 bytes, not 2":             "as edge-157-windows's: Edge sent this resumed connection's second Initial (with its NEW_TOKEN token) with its packet number in 1 byte where most take 2, so quic.packetNumbers is shared_second_long; what decides is not on the wire (h3gen's sampleGaps pins the same connection as secondInitialLength)",
	"edge-157-windows/rules h3-discovery.local-roots sample 2 connection 5 (www.h3-b.test): packet numbers: the second Initial's in 1 bytes, not 2":             "as edge-157-macos's: Edge on Windows sent this resumed connection's second Initial (with its NEW_TOKEN token) with its packet number in 1 byte, as Chrome does with a token; it put it in 2 bytes in 114 of 123 connections, token or not (1 byte in 9, all with a token), so quic.packetNumbers is shared_second_long; what decides is not on the wire (h3gen's sampleGaps pins the same connection as secondInitialLength)",
	"chrome-159-macos/rules h3-discovery.local-roots sample 2 connection 2 (www.h3-b.test): packet numbers: Handshake 3 after 5, not one rising counter from 1": "as brave-157-macos's: Chrome's late ACK of the server's Initial went as Initial packet 5 at the head of the datagram carrying Handshake 3 and 1-RTT 4: numbered when built, put first as an Initial must be (h3gen's sampleGaps pins the same connection as coalescedOrder)",
	"edge-159-macos/rules h3-discovery.local-roots sample 3 connection 1 (www.h3-a.test): packet numbers: Handshake 3 after 5, not one rising counter from 1":   "as chrome-159-macos's: Edge's late ACK of the server's Initial, numbered after the Handshake and 1-RTT packets it leads in their datagram (h3gen's sampleGaps pins the same connection as coalescedOrder)",
	"edge-159-macos/rules h3-page.local-roots sample 1 connection 2 (www.h3-b.test): packet numbers: Handshake 3 after 5, not one rising counter from 1":        "as h3-discovery.local-roots sample 3 connection 1",
	"brave-159-macos/rules h3-discovery.local-roots sample 3 connection 5 (www.h3-b.test): packet numbers: the second Initial's in 1 bytes, not 2":              "as brave-157-macos's: Brave sent this resumed connection's second Initial (with its NEW_TOKEN token) with its packet number in 1 byte where most take 2, so quic.packetNumbers is shared_second_long (h3gen's sampleGaps pins the same connection as secondInitialLength)",
	"edge-159-windows/rules h3-discovery.local-roots sample 1 connection 4 (www.h3-a.test): packet numbers: the second Initial's in 1 bytes, not 2":             "as edge-157-windows's: Edge sent this resumed connection's second Initial (with its NEW_TOKEN token) with its packet number in 1 byte where most take 2, so quic.packetNumbers is shared_second_long; what decides is not on the wire (h3gen's sampleGaps pins the same connection as secondInitialLength)",
	// Brave's, as Edge's (h3gen's sampleGaps, secondInitialLength and
	// coalescedOrder).
	"brave-157-macos/rules h3-discovery.local-roots sample 2 connection 3 (www.h3-a.test): packet numbers: the second Initial's in 1 bytes, not 2":             "as edge-157-macos's: Brave sent this resumed connection's second Initial (with its NEW_TOKEN token) with its packet number in 1 byte; it put it in 2 bytes in 143 of 150 connections, token or not (all 7 one-byte ones with a token), so quic.packetNumbers is shared_second_long (h3gen's sampleGaps pins the same connection as secondInitialLength)",
	"brave-157-macos/rules h3-discovery.local-roots sample 2 connection 1 (www.h3-a.test): packet numbers: Handshake 3 after 5, not one rising counter from 1": "the late ACK of the server's Initial went as Initial packet 5 at the head of the datagram with Handshake packet 3 and 1-RTT packet 4: numbered when built, after them; the one connection of the 21 that acknowledged an Initial (h3gen's sampleGaps pins it as coalescedOrder and ackInitial)",
	"brave-157-windows/rules h3-discovery.local-roots sample 1 connection 5 (www.h3-b.test): packet numbers: the second Initial's in 1 bytes, not 2":           "as brave-157-macos's: Brave on Windows sent this resumed connection's second Initial (with its NEW_TOKEN token) with its packet number in 1 byte; it put it in 2 bytes in 138 of 150 connections, token or not (all 12 one-byte ones with a token), so quic.packetNumbers is shared_second_long (h3gen's sampleGaps pins the same connection as secondInitialLength)",
	"brave-157-linux/rules h3-discovery.local-roots sample 1 connection 5 (www.h3-b.test): packet numbers: the second Initial's in 1 bytes, not 2":             "as brave-157-macos's: Brave on Linux sent this resumed connection's second Initial (with its NEW_TOKEN token) with its packet number in 1 byte; it put it in 2 bytes in 148 of 156 connections, token or not (all 8 one-byte ones with a token), so quic.packetNumbers is shared_second_long (h3gen's sampleGaps pins the same connection as secondInitialLength)",
	// Safari's kinds over HTTP/3 are measured for fetch() only.
	"safari-27-ios/h3-page transport /h3/beacon.so":                                     iosBeacon,
	"safari-27-ios/h3-page QUIC www.h3-a.test QUIC #1 starts with its TCP connection":   iosBeacon,
	"safari-27-ios/h3-page QUIC www.h3-a.test connections":                              iosBeacon,
	"chrome-157-ios/h3-page transport /h3/beacon.so":                                    iosBeacon,
	"chrome-157-ios/h3-page QUIC www.h3-a.test QUIC #1 starts with its TCP connection":  iosBeacon,
	"chrome-157-ios/h3-page QUIC www.h3-a.test connections":                             iosBeacon,
	"firefox-159-ios/h3-page transport /h3/beacon.so":                                   iosBeacon,
	"firefox-159-ios/h3-page QUIC www.h3-a.test QUIC #1 starts with its TCP connection": iosBeacon,
	"firefox-159-ios/h3-page QUIC www.h3-a.test connections":                            iosBeacon,
	// The client-hints page (TestClientHintsMatchesBrowser).
	"chrome-156-macos/client-hints transport /h3/b.nav #1":                     noSitePartition,
	"chrome-156-macos/client-hints transport /h3/b.fetch #1":                   noSitePartition,
	"chrome-156-windows/client-hints transport /h3/b.nav #1":                   noSitePartition,
	"chrome-156-windows/client-hints transport /h3/b.fetch #1":                 noSitePartition,
	"chrome-157-linux/client-hints transport /h3/b.nav #1":                     noSitePartition,
	"chrome-157-linux/client-hints transport /h3/b.fetch #1":                   noSitePartition,
	"chrome-159-windows/client-hints transport /h3/b.nav #1":                   noSitePartition,
	"chrome-159-windows/client-hints transport /h3/b.fetch #1":                 noSitePartition,
	"chrome-159-windows/ech sample 1 connection 2: no session offered":         echEarlySpare,
	"chrome-159-windows/ech sample 2 connection 2: no session offered":         echEarlySpare,
	"brave-159-windows/client-hints transport /h3/b.nav #1":                    noSitePartition,
	"brave-159-windows/client-hints transport /h3/b.fetch #1":                  noSitePartition,
	"edge-159-windows/client-hints transport /h3/b.nav #1":                     noSitePartition,
	"edge-159-windows/client-hints transport /h3/b.fetch #1":                   noSitePartition,
	"brave-159-linux/client-hints transport /h3/b.nav #1":                      noSitePartition,
	"brave-159-linux/client-hints transport /h3/b.fetch #1":                    noSitePartition,
	"brave-159-linux/h3-discovery transport /h3/markup-script.so":              braveLinuxLateMarkup,
	"brave-159-linux/h3-discovery transport /h3/markup-image.so":               braveLinuxLateMarkup,
	"brave-159-linux/h3-discovery HTTP/3 requests":                             "markup-script and markup-image lead the browser's list: as their transport",
	"brave-159-linux/h3-discovery HTTP/3 /h3/markup-script.so PRIORITY_UPDATE": "as its transport",
	"brave-159-linux/h3-discovery HTTP/3 /h3/markup-script.so end":             "as its transport",
	"brave-159-linux/h3-discovery HTTP/3 /h3/markup-script.so field lines":     "as its transport",
	"brave-159-linux/h3-discovery HTTP/3 /h3/markup-script.so frames":          "as its transport",
	"brave-159-linux/h3-discovery HTTP/3 /h3/markup-script.so header list":     "as its transport",
	"brave-159-linux/h3-discovery HTTP/3 /h3/markup-script.so section prefix":  "as its transport",
	"brave-159-linux/h3-discovery HTTP/3 /h3/markup-image.so PRIORITY_UPDATE":  "as its transport",
	"brave-159-linux/h3-discovery HTTP/3 /h3/markup-image.so end":              "as its transport",
	"brave-159-linux/h3-discovery HTTP/3 /h3/markup-image.so field lines":      "as its transport",
	"brave-159-linux/h3-discovery HTTP/3 /h3/markup-image.so frames":           "as its transport",
	"brave-159-linux/h3-discovery HTTP/3 /h3/markup-image.so header list":      "as its transport",
	"brave-159-linux/h3-discovery HTTP/3 /h3/markup-image.so section prefix":   "as its transport",
	"chrome-159-linux/client-hints transport /h3/b.nav #1":                     noSitePartition,
	"chrome-159-linux/client-hints transport /h3/b.fetch #1":                   noSitePartition,
	"chrome-159-linux/ech sample 2 connection 2: no session offered":           echEarlySpare,
	"chrome-159-linux/ech sample 3 connection 2: no session offered":           echEarlySpare,
	"chrome-157-macos/client-hints transport /h3/b.nav #1":                     noSitePartition,
	"chrome-157-macos/client-hints transport /h3/b.fetch #1":                   noSitePartition,
	"edge-157-macos/client-hints transport /h3/b.nav #1":                       noSitePartition,
	"edge-157-macos/client-hints transport /h3/b.fetch #1":                     noSitePartition,
	"chrome-158-macos/client-hints transport /h3/b.nav #1":                     noSitePartition,
	"chrome-158-macos/client-hints transport /h3/b.fetch #1":                   noSitePartition,
	"edge-158-macos/client-hints transport /h3/b.nav #1":                       noSitePartition,
	"edge-158-macos/client-hints transport /h3/b.fetch #1":                     noSitePartition,
	"chrome-158-macos/ech sample 1 connection 2: no session offered":           echEarlySpare,
	"brave-158-macos/client-hints transport /h3/b.nav #1":                      noSitePartition,
	"brave-158-macos/client-hints transport /h3/b.fetch #1":                    noSitePartition,
	"brave-158-windows/client-hints transport /h3/b.nav #1":                    noSitePartition,
	"brave-158-windows/client-hints transport /h3/b.fetch #1":                  noSitePartition,
	"chrome-158-windows/client-hints transport /h3/b.nav #1":                   noSitePartition,
	"chrome-158-windows/client-hints transport /h3/b.fetch #1":                 noSitePartition,
	"edge-158-windows/client-hints transport /h3/b.nav #1":                     noSitePartition,
	"edge-158-windows/client-hints transport /h3/b.fetch #1":                   noSitePartition,
	"chrome-158-windows/ech sample 2 connection 2: no session offered":         echEarlySpare,
	"chrome-158-windows/ech sample 3 connection 2: no session offered":         echEarlySpare,
	"chrome-159-macos/client-hints transport /h3/b.nav #1":                     noSitePartition,
	"chrome-159-macos/client-hints transport /h3/b.fetch #1":                   noSitePartition,
	"edge-159-macos/client-hints transport /h3/b.nav #1":                       noSitePartition,
	"edge-159-macos/client-hints transport /h3/b.fetch #1":                     noSitePartition,
	"brave-159-macos/client-hints transport /h3/b.nav #1":                      noSitePartition,
	"brave-159-macos/client-hints transport /h3/b.fetch #1":                    noSitePartition,
	"chrome-159-macos/ech sample 1 connection 2: no session offered":           echEarlySpare,
	"chrome-159-macos/ech sample 2 connection 2: no session offered":           echEarlySpare,
	"chrome-159-macos/ech sample 3 connection 2: no session offered":           echEarlySpare,
	"edge-157-windows/client-hints transport /h3/b.nav #1":                     noSitePartition,
	"edge-157-windows/client-hints transport /h3/b.fetch #1":                   noSitePartition,
	"brave-157-macos/client-hints transport /h3/b.nav #1":                      noSitePartition,
	"brave-157-macos/client-hints transport /h3/b.fetch #1":                    noSitePartition,
	"brave-157-windows/client-hints transport /h3/b.nav #1":                    noSitePartition,
	"brave-157-windows/client-hints transport /h3/b.fetch #1":                  noSitePartition,
	"brave-157-linux/client-hints transport /h3/b.nav #1":                      noSitePartition,
	"brave-157-linux/client-hints transport /h3/b.fetch #1":                    noSitePartition,
	"firefox-159-macos/client-hints transport /h3/b.nav #1":                    noSitePartition,
	"firefox-159-macos/client-hints transport /h3/b.fetch #1":                  noSitePartition,
	"firefox-159-linux/client-hints transport /h3/b.nav #1":                    noSitePartition,
	"firefox-159-linux/client-hints transport /h3/b.fetch #1":                  noSitePartition,
	"safari-27-macos/client-hints transport /h3/b.nav #1":                      noSitePartition,
	"safari-27-macos/client-hints transport /h3/b.fetch #1":                    noSitePartition,
	"chrome-156-macos/client-hints header list /h3/next.width-img #1":          noWidth,
	"chrome-156-windows/client-hints header list /h3/next.width-img #1":        noWidth,
	"chrome-157-linux/client-hints header list /h3/next.width-img #1":          noWidth,
	"chrome-159-linux/client-hints header list /h3/next.width-img #1":          noWidth,
	"edge-159-windows/client-hints header list /h3/next.width-img #1":          noWidth,
	"chrome-159-windows/client-hints header list /h3/next.width-img #1":        noWidth,
	"chrome-157-macos/client-hints header list /h3/next.width-img #1":          noWidth,
	"edge-157-macos/client-hints header list /h3/next.width-img #1":            noWidth,
	"chrome-158-macos/client-hints header list /h3/next.width-img #1":          noWidth,
	"edge-158-macos/client-hints header list /h3/next.width-img #1":            noWidth,
	"chrome-158-windows/client-hints header list /h3/next.width-img #1":        noWidth,
	"edge-158-windows/client-hints header list /h3/next.width-img #1":          noWidth,
	"chrome-159-macos/client-hints header list /h3/next.width-img #1":          noWidth,
	"edge-159-macos/client-hints header list /h3/next.width-img #1":            noWidth,
	"edge-157-windows/client-hints header list /h3/next.width-img #1":          noWidth,
}

// iosBeacon is the iPhone's beacon gap (h3Gaps).
const iosBeacon = "the iPhone sent the beacon over HTTP/3, on a QUIC connection of its own beside the page's HTTP/2 one (3 of 3); Safari's kinds other than fetch() are not measured over HTTP/3, so mimicry keeps it on TCP"

// braveLinuxLateMarkup: Brave 159 in the Linux capture container sent the
// page's first subresources 34-87 ms after its request for the page, where
// Chrome 159 in the same container, Brave 157 on Linux and Brave 159 on macOS
// (with its Shields lists loaded too) take 15-18 ms; by then its QUIC
// connection was up, so markup-script and markup-image went over HTTP/3.
const braveLinuxLateMarkup = "in all 3 samples Brave in the Linux capture container dispatched the page's first subresources 34-87 ms after the page (15-18 ms for Chrome in the same container and for Brave elsewhere), late enough for its QUIC connection to be up, so these went over HTTP/3; a slow first page in a fresh profile on that machine, not a protocol choice; mimicry sends them on the TCP connection as every other Chromium capture did"

// noSitePartition is the client-hints page's top-level navigation to the
// third party's gap (h3Gaps), in every browser.
const noSitePartition = "the top-level navigation to www.ch-b.test (and its page's fetch) went on a connection of its own in every sample, partitioned by top-level site; mimicry has no top-level-site partition and reuses the connection the third party's subresources from www.ch-a.test went on (EVIDENCE.md: No top-level-site partition; decision 0011)"

// echEarlySpare is Chrome's ECH gap (h3Gaps), from Chrome 158 on.
const echEarlySpare = "Chrome opened its second connection to www.ech.test 4-46 ms after its first with no session in its inner hello (158 macOS 1 of 3 samples, 158 Windows 2 of 3; 159 macOS 3 of 3, Linux 2 of 3, Windows 2 of 3); every other connection to it resumes, Edge and Brave's included; mimicry dials at the next fetch, 300 ms on, with the ticket, so it resumes: a behavior mimicry does not model (profiles/evidence/gaps.md: Chrome's early ECH reconnection)"

// noWidth is Chrome's Width gap on the client-hints page (h3Gaps), Edge's
// too: its header list is otherwise the browser's (compareHintRequests).
const noWidth = "Chrome sent width and sec-ch-width (the image's layout width from its sizes, 100 on macOS, 50 on Windows and Linux; 3 of 3 samples each; Edge on macOS 100, 3 of 3) on the <img srcset sizes> of an origin that opted in; mimicry has no sizes or layout width, so sends neither, and the rest of the header list is Chrome's"

// firefoxFont is Firefox's FontFace gap (h3Gaps), on macOS, Windows and Linux.
const firefoxFont = "FontFace loads are no request kind of mimicry's (the kinds test skips them too): its Font kind is a stylesheet's @font-face load, which Firefox sends with accept-encoding identity"

// gapsFor returns the check compareFeatures skips known gaps with, and a
// function that fails the test for each of the profile's gaps not seen.
func gapsFor(t *testing.T, name string) (skip func(key string) bool, unused func()) {
	t.Helper()

	var mu sync.Mutex

	seen := map[string]bool{}

	skip = func(key string) bool {
		k := name + " " + key
		if _, ok := h3Gaps[k]; !ok {
			return false
		}

		mu.Lock()

		seen[k] = true
		mu.Unlock()
		t.Logf("known gap: %s: %s", key, h3Gaps[k])

		return true
	}
	unused = func() {
		for k := range h3Gaps {
			if strings.HasPrefix(k, name+" ") && !seen[k] {
				t.Errorf("listed gap %q no longer appears", k)
			}
		}
	}

	return skip, unused
}

// features are categorical features (compared exactly where the
// browser's samples agree) and numbers (within the samples' range).
type features struct {
	cat map[string]string
	num map[string]int
}

func newFeatures() features {
	return features{
		cat: map[string]string{},
		num: map[string]int{},
	}
}

// compareFeatures holds got to refs: a categorical feature every ref has
// alike must be that (absent included); one they differ on is logged
// when got's is none of theirs; a number must lie within the refs'
// range, and be absent where every ref lacks it.
func compareFeatures(t *testing.T, label string, got features, refs []features, skip func(string) bool) {
	t.Helper()

	keys := map[string]bool{}
	for k := range got.cat {
		keys[k] = true
	}

	for _, r := range refs {
		for k := range r.cat {
			keys[k] = true
		}
	}

	for _, k := range slices.Sorted(maps.Keys(keys)) {
		var values []string
		for _, r := range refs {
			v, ok := r.cat[k]
			if !ok {
				v = "<none>"
			}

			if !slices.Contains(values, v) {
				values = append(values, v)
			}
		}

		g, ok := got.cat[k]
		if !ok {
			g = "<none>"
		}

		switch {
		case len(values) == 1 && g != values[0] && !skip(label+" "+k):
			t.Errorf("%s %s:\n%s", label, k, firstDifference(g, values[0]))
		case len(values) > 1 && !slices.Contains(values, g):
			t.Logf("%s %s varies in the browser's samples (%d forms); mimicry's is none of them", label, k, len(values))
		}
	}

	nums := map[string]bool{}
	for k := range got.num {
		nums[k] = true
	}

	for _, r := range refs {
		for k := range r.num {
			nums[k] = true
		}
	}

	for _, k := range slices.Sorted(maps.Keys(nums)) {
		lo, hi, in := 0, 0, 0
		for _, r := range refs {
			v, ok := r.num[k]
			if !ok {
				continue
			}

			if in == 0 || v < lo {
				lo = v
			}

			if in == 0 || v > hi {
				hi = v
			}

			in++
		}

		g, ok := got.num[k]
		switch {
		case (in == 0 || !ok && in == len(refs) || ok && (g < lo || g > hi)) && skip(label+" "+k):
		case in == 0:
			t.Errorf("%s %s: %d, the browser has none", label, k, g)
		case !ok && in == len(refs):
			t.Errorf("%s %s: none, the browser's %d..%d", label, k, lo, hi)
		case ok && (g < lo || g > hi):
			t.Errorf("%s %s: %d, the browser's %d..%d", label, k, g, lo, hi)
		}
	}
}

// firstDifference shows got and want, or for values of several lines the
// first line that differs.
func firstDifference(got, want string) string {
	g, w := strings.Split(got, "\n"), strings.Split(want, "\n")
	if len(g) == 1 && len(w) == 1 {
		return " got " + got + "\nwant " + want
	}

	for i := range max(len(g), len(w)) {
		var gl, wl string
		if i < len(g) {
			gl = g[i]
		}

		if i < len(w) {
			wl = w[i]
		}

		if gl != wl {
			return fmt.Sprintf(" line %d of %d (want %d):\n got %s\nwant %s", i+1, len(g), len(w), gl, wl)
		}
	}

	return ""
}

// tcpFeatures: per host's TCP connection that carried requests, whether
// the client sent GOAWAY on it.
func tcpFeatures(page *capture.Page) features {
	f := newFeatures()
	seen := map[string]int{}

	for _, tr := range page.H2 {
		if len(tr.Requests) == 0 {
			continue
		}

		n := seen[tr.Host]
		seen[tr.Host]++

		goaway := "no"

		for _, fr := range tr.Frames {
			if fr.Type == "GOAWAY" {
				goaway = fr.ErrCode
			}
		}

		f.cat[fmt.Sprintf("%s #%d goaway", tr.Host, n+1)] = goaway
	}

	return f
}

// quicWithTCP is how soon after a host's first TCP ClientHello its first
// QUIC connection must start to count as started with it: Firefox's (on
// the response carrying Alt-Svc, 3–85 ms) and Chrome's to the page's host
// (beside the first request after it, 28–45 ms) do; one started by a
// request after a script's pause (1 s or more) does not.
const quicWithTCP = 500 * time.Millisecond

// quicHosts: how many QUIC connections each host had, and whether the
// first started with the host's first TCP connection (quicWithTCP).
func quicHosts(page *capture.Page) features {
	f := newFeatures()
	n := map[string]int{}

	for _, c := range page.QUIC {
		if n[c.Host] == 0 {
			tcp := int64(-1)
			for _, tc := range page.Connections {
				if tc.Host == c.Host && (tcp < 0 || tc.Millis < tcp) {
					tcp = tc.Millis
				}
			}

			f.cat[c.Host+" QUIC #1 starts with its TCP connection"] = strconv.FormatBool(tcp >= 0 && time.Duration(c.Millis-tcp)*time.Millisecond <= quicWithTCP)
		}

		n[c.Host]++
	}

	for h, k := range n {
		f.cat[h+" connections"] = strconv.Itoa(k)
	}

	return f
}

// capturedConn is a QUIC connection of a browser's capture, with where it
// is and the profile that took it (the key of its h3Gaps).
type capturedConn struct {
	at     string
	source string
	c      *quictrace.Conn
}

// capturedConns are every QUIC connection of the h3 captures p is checked
// against, unforced and -h3-local-roots, failed handshakes included,
// rewritten to p's version where inherited.
func capturedConns(t *testing.T, p *profile.Spec) []capturedConn {
	t.Helper()

	var out []capturedConn
	for _, sc := range []string{"h3-discovery", "h3-page"} {
		for _, cond := range []string{"", ".local-roots"} {
			if path, _, _ := capturePath(t, p, sc, cond+".pagetrace.json.gz"); !exists(path) {
				continue
			}

			pages, err := loadPages(t, p, sc, cond+".pagetrace.json.gz")
			if err != nil {
				t.Fatal(err)
			}

			source := capture.Source(p, sc)
			for i, page := range pages {
				for j, c := range page.QUIC {
					out = append(out, capturedConn{
						at:     fmt.Sprintf("%s%s sample %d connection %d (%s)", sc, cond, i+1, j+1, c.Host),
						source: source,
						c:      c,
					})
				}
			}
		}
	}

	return out
}

// flightRefs are every QUIC connection of the profile's h3 captures, by
// whether it resumed: what the first flight is held to.
func flightRefs(t *testing.T, p *profile.Spec) map[bool][]*quictrace.Conn {
	t.Helper()

	out := map[bool][]*quictrace.Conn{}
	for _, c := range capturedConns(t, p) {
		out[c.c.Resumed] = append(out[c.c.Resumed], c.c)
	}

	return out
}

// compareQUICConn compares one of mimicry's QUIC connections with the
// browser's at the same place (refs), its first flight with flights, and
// holds it to the profile's rules.
func compareQUICConn(t *testing.T, p *profile.Spec, got *quictrace.Conn, refs, flights []*quictrace.Conn, skip func(string) bool) {
	t.Helper()

	for _, v := range quicRuleViolations(p, got, t.Logf) {
		t.Errorf("rule: %s", v)
	}

	if len(flights) == 0 {
		t.Errorf("the browser has no connection resumed %v", got.Resumed)
	} else {
		compareFeatures(t, "first flight", flightFeatures(got), mapConns(flights, flightFeatures), skip)
		compareFeatures(t, "transport parameters", paramFeatures(got), mapConns(flights, paramFeatures), skip)
		compareFeatures(t, "packets", packetFeatures(got), mapConns(flights, packetFeatures), skip)
		compareHello(t, p, got, flights)
	}

	compareFeatures(t, "connection", connFeatures(got), mapConns(refs, connFeatures), skip)

	if got.H3 == nil {
		if refs[0].H3 != nil {
			t.Error("no HTTP/3: the handshake did not complete")
		}

		return
	}

	var h3refs []*quictrace.Conn
	for _, r := range refs {
		if r.H3 != nil {
			h3refs = append(h3refs, r)
		}
	}

	compareFeatures(t, "HTTP/3", h3Features(got), mapConns(h3refs, h3Features), skip)
}

func mapConns(conns []*quictrace.Conn, f func(*quictrace.Conn) features) []features {
	out := make([]features, len(conns))
	for i, c := range conns {
		out[i] = f(c)
	}

	return out
}

// firstFlight is the client's datagrams before it heard from the server or
// its first PTO expired. A trace has no timers, so the PTO shows as the first
// probe, which brings nothing new (RFC 9002, 6.2.4): the flight ends at the
// first datagram with an ACK, with data already sent (sentData), or with only
// PINGs and PADDING. A loaded machine's late server leaves mimicry's probes
// out, as it would the browser's.
func firstFlight(c *quictrace.Conn) []quictrace.Datagram {
	var sent sentData
	for i := range c.Datagrams {
		d := &c.Datagrams[i]
		pings, fresh := false, false

		for pi := range d.Packets {
			pk := &d.Packets[pi]
			for fi := range pk.Frames {
				f := &pk.Frames[fi]
				switch {
				case f.Type == quictrace.FrameAck, sent.repeats(pk, f):
					return c.Datagrams[:i]
				case f.Type == quictrace.FramePing:
					pings = true
				case f.Type != quictrace.FramePadding:
					fresh = true
				}
			}
		}

		if pings && !fresh {
			return c.Datagrams[:i]
		}

		for pi := range d.Packets {
			sent.addPacket(&d.Packets[pi])
		}
	}

	return c.Datagrams
}

// sentData is what a client's frames carried so far, to tell data sent
// again (a probe's, or loss recovery's) from new: CRYPTO and STREAM bytes,
// by packet number space and stream, and NEW_CONNECTION_ID sequence
// numbers.
type sentData struct {
	spans []sentSpan
	ncids map[uint64]bool
}

// sentSpan is the bytes [start, end) of a CRYPTO frame's packet number
// space or of a STREAM frame's stream.
type sentSpan struct {
	space      string
	stream     uint64
	start, end uint64
}

// frameSpan is the bytes f carries in pk; false for a frame without.
func frameSpan(pk *quictrace.Packet, f *quictrace.Frame) (sentSpan, bool) {
	switch {
	case f.Type == quictrace.FrameCrypto:
		return sentSpan{space: pnSpace(pk.Type), start: f.Offset, end: f.Offset + f.Length}, true
	case f.Type == quictrace.FrameStream && f.Stream != nil:
		return sentSpan{stream: *f.Stream, start: f.Offset, end: f.Offset + f.Length}, true
	}

	return sentSpan{}, false
}

// repeats reports whether f, in pk, carries something already sent.
func (s *sentData) repeats(pk *quictrace.Packet, f *quictrace.Frame) bool {
	if f.Type == quictrace.FrameNewConnectionID {
		return s.ncids[f.Sequence]
	}

	x, ok := frameSpan(pk, f)

	return ok && slices.ContainsFunc(s.spans, func(y sentSpan) bool {
		return y.space == x.space && y.stream == x.stream && y.start < x.end && x.start < y.end
	})
}

// addPacket records what pk's frames carry.
func (s *sentData) addPacket(pk *quictrace.Packet) {
	for i := range pk.Frames {
		f := &pk.Frames[i]
		if f.Type == quictrace.FrameNewConnectionID {
			if s.ncids == nil {
				s.ncids = map[uint64]bool{}
			}

			s.ncids[f.Sequence] = true
		} else if x, ok := frameSpan(pk, f); ok {
			s.spans = append(s.spans, x)
		}
	}
}

// flightFeatures describe the datagrams of the first flight that carry
// Initial packets, and those packets' headers. Their packet numbers, DCID
// lengths and how the ClientHello is cut into them (with the byte a cut
// can leave unused, cryptoLeftover) are random per connection in some
// browsers: quicRuleViolations checks those.
func flightFeatures(c *quictrace.Conn) features {
	f := newFeatures()
	initials := 0
	dgrams := 0

	for _, d := range firstFlight(c) {
		types := make([]string, 0, len(d.Packets))
		hasInitial := false

		for _, pk := range d.Packets {
			types = append(types, pk.Type)
			hasInitial = hasInitial || pk.Type == quictrace.PacketInitial
		}

		if !hasInitial {
			continue
		}

		dp := fmt.Sprintf("datagram %d", dgrams+1)
		dgrams++

		f.num[dp+" size"] = d.Size
		f.cat[dp+" packets"] = strings.Join(types, "+")
		f.cat[dp+" trailing padding"] = strconv.FormatBool(d.Trailing > 0 && !cryptoLeftover(&d))

		for _, pk := range d.Packets {
			if pk.Type != quictrace.PacketInitial {
				continue
			}

			ip := fmt.Sprintf("Initial %d", initials+1)
			initials++
			// The low bits are the packet number's length.
			f.cat[ip+" first byte"] = fmt.Sprintf("0x%02x", pk.FirstByte&^0x03)
			if pk.SCIDLength != nil {
				f.cat[ip+" scid length"] = strconv.Itoa(*pk.SCIDLength)
			}

			// Whether a token is sent is the client's; its length is the
			// server's: quic-go's tokens carry its RTT estimate as an
			// ASN.1 integer, 89 or 90 B on loopback by the RTT measured.
			if pk.TokenLength != nil {
				f.cat[ip+" token"] = strconv.FormatBool(*pk.TokenLength > 0)
			}
		}
	}

	f.num["datagrams with Initials"] = dgrams

	return f
}

// paramFeatures describe the transport parameters: which, with what
// values, how many GREASE ones. Their order, GREASE lengths,
// version_information's order and initial_rtt's value are random per
// connection in some browsers: quicRuleViolations checks those.
func paramFeatures(c *quictrace.Conn) features {
	f := newFeatures()

	var ids []string

	grease := 0

	for _, tp := range c.TransportParameters {
		if tp.Grease {
			grease++
			continue
		}

		id := fmt.Sprintf("0x%x", tp.ID)

		ids = append(ids, id)

		v := tp.Hex

		switch {
		case tp.ID == uint64(profile.TPInitialRTT):
			v = "the cached RTT"
		case tp.Value != nil:
			v = strconv.FormatUint(*tp.Value, 10)
		case tp.Versions != nil:
			rest := slices.Clone(tp.Versions[1:])
			for i, ver := range rest {
				if n, err := strconv.ParseUint(ver, 16, 32); err == nil && profile.IsGREASEVersion(uint32(n)) {
					rest[i] = "G"
				}
			}

			slices.Sort(rest)

			v = tp.Versions[0] + " " + strings.Join(rest, ",")

		case tp.Name == "initial_source_connection_id":
			v = "length " + strconv.Itoa(tp.Length)
		}

		f.cat[id] = v
	}

	slices.Sort(ids)

	f.cat["set"] = strings.Join(ids, " ")
	f.num["GREASE parameters"] = grease

	return f
}

// packetFeatures describe the packets after the first flight: frame
// types sent at all and credit values. ACK delays and the spin bit are
// random per connection or timing, and so is whether PADDING is sent at
// all (where a datagram's padding goes): quicRuleViolations checks those.
// The first flight is flightFeatures', connFeatures' (0-RTT) and the
// rules': whether its Initials carry a PING at all is chance, none where
// the CRYPTO cuts use up a packet's padding (CryptoSplitShuffle), as in an
// Initial of Chrome's own (chrome-155-macos h3-discovery.local-roots
// sample 1, chrome-156-windows h3-early.local-roots sample 2). A probe in
// an Initial or Handshake packet, one bringing nothing new (only PING,
// PADDING and data already sent: RFC 9002, 6.2.4), is left out too: it
// says the server answered the handshake late, which on a loaded machine
// (or with the markup's hold, sendMarkup) is timing, as firstFlight leaves
// it out. 1-RTT ones count: a PING there is a keep-alive or a probe after
// the handshake, which the browser's samples show or not.
func packetFeatures(c *quictrace.Conn) features {
	f := newFeatures()
	types := map[string]bool{}
	flight := len(firstFlight(c))

	var sent sentData

	for di := range c.Datagrams {
		for pi := range c.Datagrams[di].Packets {
			pk := &c.Datagrams[di].Packets[pi]
			handshake := pk.Type == quictrace.PacketInitial || pk.Type == quictrace.PacketHandshake
			probe := di >= flight && handshake && !bringsNew(pk, &sent)

			sent.addPacket(pk)

			if di < flight || probe {
				continue
			}

			for _, fr := range pk.Frames {
				types[fr.Type] = true
				switch fr.Type {
				case quictrace.FrameMaxData, quictrace.FrameMaxStreamData, quictrace.FrameMaxStreams:
					// Credit: only values the browser sent.
					f.cat[fmt.Sprintf("sends %s %d", fr.Type, fr.Max)] = "yes"
				}
			}
		}
	}

	delete(types, quictrace.FramePadding)

	for typ := range types {
		f.cat["sends "+typ] = "yes"
	}

	return f
}

// bringsNew reports whether pk carries a frame other than PING and PADDING
// that sent has not seen.
func bringsNew(pk *quictrace.Packet, sent *sentData) bool {
	for fi := range pk.Frames {
		fr := &pk.Frames[fi]
		if fr.Type != quictrace.FramePing && fr.Type != quictrace.FramePadding && !sent.repeats(pk, fr) {
			return true
		}
	}

	return false
}

// connFeatures describe a connection against the browser's at its place:
// 0-RTT, its 0-RTT packets' frames, NEW_CONNECTION_IDs and how it ended.
// Data sent again counts once (sentData), and a 0-RTT probe with nothing new
// not at all.
func connFeatures(c *quictrace.Conn) features {
	f := newFeatures()

	f.cat["resumed"] = strconv.FormatBool(c.Resumed)
	f.cat["0-RTT"] = strconv.FormatBool(c.EarlyData)

	var early []string

	ncids := 0
	closes := "none"

	var sent sentData

	for di := range c.Datagrams {
		for pi := range c.Datagrams[di].Packets {
			pk := &c.Datagrams[di].Packets[pi]

			var frames []string

			fresh := len(pk.Frames) == 0

			for fi := range pk.Frames {
				fr := &pk.Frames[fi]
				repeat := sent.repeats(pk, fr)

				switch fr.Type {
				case quictrace.FrameNewConnectionID:
					if !repeat {
						ncids++
					}

				case quictrace.FrameConnectionClose:
					closes = fmt.Sprintf("0x%x frame 0x%x", derefCode(fr.ErrorCode), fr.FrameType)
				}

				fresh = fresh || !repeat && fr.Type != quictrace.FramePadding && fr.Type != quictrace.FramePing
				if pk.Type == quictrace.Packet0RTT && fr.Type != quictrace.FramePadding {
					s := fr.Type
					if fr.Stream != nil {
						s += fmt.Sprintf("(%d)", *fr.Stream)
					}

					frames = append(frames, s)
				}
			}

			sent.addPacket(pk)

			if pk.Type == quictrace.Packet0RTT && fresh {
				early = append(early, strings.Join(frames, " "))
			}
		}
	}

	f.cat["0-RTT packets"] = strings.Join(early, " | ")
	f.num["NEW_CONNECTION_IDs"] = ncids
	f.cat["client CONNECTION_CLOSE"] = closes

	if c.Close != nil {
		f.cat["ended by"] = c.Close.By
	}

	return f
}

func derefCode(c *uint64) uint64 {
	if c == nil {
		return 0
	}

	return *c
}

// compareHello compares the connection's ClientHello with the browser's
// (diff.Compare as the profile's QUIC hello orders extensions; the
// transport parameters are compared apart): it must have no differences
// from at least one of them, and reuse its X25519 key across key shares
// as theirs with both shares do (read from the hellos' bytes).
func compareHello(t *testing.T, p *profile.Spec, got *quictrace.Conn, flights []*quictrace.Conn) {
	t.Helper()

	if got.Hello == nil {
		t.Errorf("ClientHello not parsed: %s", got.HelloError)

		return
	}

	if reused, both := x25519Reuse(got.ClientHelloBytes()); both {
		for _, w := range flights {
			if r, wb := x25519Reuse(w.ClientHelloBytes()); wb && r != reused {
				t.Errorf("ClientHello reuses the X25519 key across key shares: %v, the browser's %v", reused, r)

				break
			}
		}
	}

	g := profile.Spec{
		TLS: helloWithoutParams(got.Hello, p),
	}

	var first []diff.Difference

	for _, w := range flights {
		if w.Hello == nil {
			continue
		}

		want := profile.Spec{
			TLS: helloWithoutParams(w.Hello, p),
		}
		d := diff.Compare(&want, &g)

		if len(d) == 0 {
			return
		}

		if first == nil {
			first = d
		}
	}

	for _, d := range first {
		t.Errorf("ClientHello: %s", d)
	}
}

// helloWithoutParams is h with quic_transport_parameters' body and GREASE
// ECH's cipher suite and payload length left out (picked per connection;
// quicRuleViolations holds them to the profile's), and the extension
// order the profile's QUIC hello has.
func helloWithoutParams(h *profile.TLS, p *profile.Spec) profile.TLS {
	out := *h

	out.Extensions = slices.Clone(h.Extensions)

	for i := range out.Extensions {
		e := &out.Extensions[i]
		switch {
		case e.Type == profile.ExtQUICTransportParameters:
			*e = profile.Extension{
				Type: profile.ExtQUICTransportParameters,
			}

		case e.ECH != nil:
			ech := *e.ECH

			ech.CipherSuites, ech.PayloadLengths = nil, nil
			e.ECH = &ech
		}
	}

	out.ExtensionOrder = p.TLS.QUIC.ExtensionOrder

	return out
}

// h3Features describe the HTTP/3 layer: unidirectional streams,
// SETTINGS, control stream frames, QPACK instructions, and per request
// its field lines, frames, PRIORITY_UPDATE and end.
func h3Features(c *quictrace.Conn) features {
	f := newFeatures()
	uni := make([]string, 0, len(c.H3.Streams))

	var control []string

	priority := map[uint64]string{}

	for _, s := range c.H3.Streams {
		uni = append(uni, fmt.Sprintf("%d:%s", s.ID, s.Name))
		switch s.Type {
		case quictrace.StreamControl:
			for _, fr := range s.Frames {
				name := fr.Name
				switch {
				case fr.Grease:
					name = "GREASE"
				case fr.Type == quictrace.FrameH3PriorityUpdateRequest:
					if fr.ID != nil {
						priority[*fr.ID] = fr.Priority
					}

					continue
				}

				control = append(control, name)

				var settings []string

				greaseSettings := 0

				for _, st := range fr.Settings {
					if st.Grease {
						greaseSettings++
						continue
					}

					settings = append(settings, fmt.Sprintf("0x%x=%d", st.ID, st.Value))
				}

				if fr.Type == quictrace.FrameH3Settings {
					f.cat["SETTINGS"] = strings.Join(settings, " ")
					f.cat["GREASE settings"] = strconv.Itoa(greaseSettings)
				}
			}

		case quictrace.StreamQPACKEncoder:
			var ins []string
			for _, in := range s.Encoder {
				ins = append(ins, normalisePort(fmt.Sprintf("%+v", in)))
			}

			f.cat["encoder stream"] = strings.Join(ins, "\n")

		case quictrace.StreamQPACKDecoder:
			var ins []string
			for _, in := range s.Decoder {
				ins = append(ins, fmt.Sprintf("%+v", in))
			}

			f.cat["decoder stream"] = strings.Join(ins, " ")
		}
	}

	f.cat["unidirectional streams"] = strings.Join(uni, " ")
	f.cat["control stream"] = strings.Join(control, " ")

	paths := make([]string, 0, len(c.H3.Requests))

	for _, r := range c.H3.Requests {
		paths = append(paths, r.Path)

		rp := r.Path + " "

		var lines, reps []string

		for _, fl := range r.Section.Fields {
			lines = append(lines, normalisePort(fl.Name+": "+fl.Value))
			reps = append(reps, normalisePort(fmt.Sprintf("%s static=%v index=%d %s: %s", fl.Rep, fl.Static, fl.Index, fl.Name, fl.Value)))
		}

		f.cat[rp+"header list"] = strings.Join(lines, "\n")
		f.cat[rp+"field lines"] = strings.Join(reps, "\n")
		f.cat[rp+"section prefix"] = fmt.Sprintf("ric=%d sign=%v delta=%d", r.Section.RequiredInsertCount, r.Section.Sign, r.Section.DeltaBase)

		var frames []string

		for _, fr := range r.Frames {
			s := fr.Name
			if fr.Type == quictrace.FrameH3Data {
				s += fmt.Sprintf("(%d)", fr.Length)
			}

			frames = append(frames, s)
		}

		f.cat[rp+"frames"] = strings.Join(frames, " ")
		f.cat[rp+"PRIORITY_UPDATE"] = priority[r.Stream]
		f.cat[rp+"end"] = r.End
	}

	f.cat["requests"] = strings.Join(paths, " ")

	return f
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
