package e2e

import (
	"errors"
	"fmt"
	"maps"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/roachadam/mimicry"
	"github.com/roachadam/mimicry/internal/harness/internal/capture"
	"github.com/roachadam/mimicry/internal/harness/internal/gaprule"
	"github.com/roachadam/mimicry/internal/harness/internal/h3gap"
	"github.com/roachadam/mimicry/internal/harness/internal/quictrace"
	"github.com/roachadam/mimicry/internal/harness/internal/server"
	"github.com/roachadam/mimicry/profile"
)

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
var h3Gaps = func() map[string]string {
	gaps := map[string]string{
		"firefox-158-linux/client-hints transport /h3/sub.nav #1":        firefoxSubSplit,
		"firefox-158-linux/client-hints transport /h3/sub.fetch #1":      firefoxSubSplit,
		"firefox-158-linux/client-hints transport /h3/r-xhop.nav #1":     firefoxSubSplit,
		"firefox-158-linux/client-hints transport /h3/r-ach-hop.nav #1":  firefoxSubSplit,
		"firefox-158-linux/client-hints transport /h3/r-ach-land.nav #1": firefoxSubSplit,
		"firefox-158-linux/client-hints transport /h3/r-ach.fetch #1":    firefoxSubSplit,
		// Safari's kinds over HTTP/3 are measured for fetch() only.
		"safari-27-macos/h3-page TCP www.h3-a.test #2 goaway": safariSecondLoad,
	}
	maps.Copy(gaps, h3gap.E2EPins())

	return gaps
}()

// firefoxSubSplit is Firefox's client-hints gap (h3Gaps).
const firefoxSubSplit = "Firefox sent the navigation to sub.ch-a.test, and what followed it there, on a second HTTP/2 connection, 1.6 s after the first, which carried the page's subresource fetches (3 of 3 samples; 1 of firefox-159-linux's 3); mimicry reuses the first. Which requests Firefox groups on a connection is a known gap (decision 0011)"

// safariSecondLoad is Safari 27's page loaded twice (h3Gaps).
const safariSecondLoad = "Safari 27 also requested the page it navigated to on a second HTTP/2 connection (macOS 27.2: 2 of 3 samples, 27.3.1: 3 of 3; iOS 27.3.1: 1 of 3; Safari 26: none), not captured why; mimicry requests it once (profiles/evidence/gaps.md: Safari's page loaded twice)"

// iosBeacon is Safari 27.2's beacon gap (h3Gaps), on iOS and macOS.
const iosBeacon = "Safari 27.2 sent the beacon over HTTP/3, on a QUIC connection of its own beside the page's HTTP/2 one (3 of 3 on iOS and macOS); Safari's kinds other than fetch() are not measured over HTTP/3, so mimicry keeps it on TCP"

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

// sideFreshKeys are the h3-discovery features Firefox's side connections
// change (capture.SideConnection): the first takes the host's session
// ticket, so after the server's close Firefox races no TCP and dials a fresh
// QUIC connection, and after the idle one more, neither resumed. Mimicry
// opens no side connections, so it races TCP, which the fetch after the
// close then takes, and resumes, as Firefox does in the samples without them.
var sideFreshKeys = []string{
	"transport /h3/after-goaway.so", "transport /h3/after-idle.so", "transport /done",
	"TCP www.h3-a.test #2 goaway",
	"connection 0-RTT", "connection 0-RTT packets", "connection resumed", "packets sends STREAM",
	"HTTP/3 requests", "HTTP/3 /h3/after-goaway.so *", "HTTP/3 /h3/after-idle.so PRIORITY_UPDATE",
}

// sideGaps is skip, and sideFreshKeys' features too where a sample of p's
// capture of sc has side connections to the page's host.
func sideGaps(t *testing.T, p *profile.Spec, sc *server.Scenario, skip func(string) bool) func(string) bool {
	t.Helper()

	path, _, _ := capturePath(t, p, sc.Name, ".local-roots.pagetrace.json.gz")
	if sc != server.H3Discovery || p.Browser != "firefox" || !exists(path) {
		return skip
	}

	pages, err := capture.LoadPages(path)
	if err != nil {
		t.Fatal(err)
	}

	host := h3Steps(sc)[0].Host
	if !slices.ContainsFunc(pages, func(page *capture.Page) bool {
		return capture.HasSideConnection(p, page, host)
	}) {
		return skip
	}

	return func(key string) bool {
		if slices.ContainsFunc(sideFreshKeys, func(k string) bool {
			return gaprule.Match(k, key)
		}) {
			t.Logf("known gap (Firefox's side connections): %s", key)

			return true
		}

		return skip(key)
	}
}

// firefoxFont is Firefox's FontFace gap (h3Gaps), on macOS, Windows and Linux.
const firefoxFont = "FontFace loads are no request kind of mimicry's (the kinds test skips them too): its Font kind is a stylesheet's @font-face load, which Firefox sends with accept-encoding identity"

// gapsFor returns the check compareFeatures skips known gaps with, and a
// function that fails the test for each of the profile's gaps not seen.
// Version-independent rules (h3GapRules) apply too, bounded per profile.
func gapsFor(t *testing.T, name string) (skip func(key string) bool, unused func()) {
	t.Helper()

	var mu sync.Mutex

	seen := map[string]bool{}
	rules := gaprule.New(nil, slices.Concat(h3GapRules, h3ExtendedGapRules))
	page := gapPage(h3Gaps, name)

	skip = func(key string) bool {
		k := name + " " + key
		if why, ok := h3Gaps[page+" "+key]; ok {
			mu.Lock()

			seen[k] = true
			mu.Unlock()
			t.Logf("known gap: %s: %s", key, why)

			return true
		}

		if why, ok := rules.Lookup(k); ok {
			t.Logf("known gap (rule): %s: %s", key, why)

			return true
		}

		return false
	}
	unused = func() {
		for k := range h3Gaps {
			if strings.HasPrefix(k, name+" ") && !seen[k] {
				t.Errorf("listed gap %q no longer appears", k)
			}
		}

		source, _, _ := strings.Cut(name, "/")
		for _, err := range rules.ViolationsFor(name, []string{source}) {
			t.Error(err)
		}
	}

	return skip, unused
}
