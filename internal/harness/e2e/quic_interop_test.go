package e2e

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"io"
	mrand "math/rand/v2"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/roachadam/mimicry"
	"github.com/roachadam/mimicry/internal/harness/internal/udprelay"
	"github.com/roachadam/mimicry/profile"
)

// TestQUICInterop runs every profile's QUIC and HTTP/3 against quic-go's
// server through a seeded impairing relay (udprelay), via the public
// Transport so dial, pool and retry paths are exercised. Each case checks
// responses byte for byte, HTTP/3 use and its time limit. It covers the
// failures no browser capture reaches. Only the cases that check the race
// between QUIC and TCP keep the profile's race delay (interopCase.race).
func TestQUICInterop(t *testing.T) {
	pki := newInteropPKI(t)
	for _, name := range testProfiles(t) {
		p, err := loadProfile(name)
		if err != nil {
			t.Fatal(err)
		}

		if p.QUIC == nil || p.HTTP3 == nil {
			continue
		}

		for _, c := range slices.Concat(interopCases, interopFailureCases) {
			t.Run(name+"/"+c.name, func(t *testing.T) {
				t.Parallel()

				if c.zeroRTT && !p.QUIC.ZeroRTT {
					t.Skip("the profile never resumes QUIC (0-RTT not measured)")
				}

				p, err := loadProfile(name)
				if err != nil {
					t.Fatal(err)
				}

				e := newInteropEnv(t, p, pki, c)
				start := time.Now()

				c.run(e)

				if d := time.Since(start); d > c.limit {
					t.Errorf("took %v, over the case's limit of %v", d, c.limit)
				}
			})
		}
	}
}

// interopHost is the origin's name; the stub resolver maps it to the
// loopback address, where the TCP server and the relay listen.
const interopHost = "interop.test"

// interopCase is one row of TestQUICInterop.
type interopCase struct {
	name string
	// limit bounds the whole case; every request carries it as a
	// deadline.
	limit time.Duration
	// zeroRTT: the case needs a profile that resumes QUIC with 0-RTT.
	zeroRTT bool
	// race: the case checks how a request races QUIC against TCP under
	// its impairment (warmImpaired), at the profile's race delay. Every
	// other case gives the profile interopRaceDelay instead: what they
	// check needs the QUIC connection, and a handshake slowed by a
	// loaded machine must not lose it to TCP (Safari then drops the
	// attempt, and two such losses break the origin).
	race bool
	// server configures the first backend, the one the relay starts
	// with.
	server backendOpts
	// config, when set, changes the client's Config.
	config func(cfg *mimicry.Config)
	run    func(e *interopEnv)
}

const (
	kib = 1 << 10
	mib = 1 << 20
	// interopRaceDelay is the race delay, in ms, of every case that does
	// not check the race (interopCase.race): no handshake loses it.
	interopRaceDelay = 5000
)

// lossy is the transfer-loss impairment at drop probability p: reordering,
// duplication and a few milliseconds of delay besides.
func lossy(p float64) udprelay.Impairment {
	return udprelay.Impairment{
		Drop:      p,
		Duplicate: 0.02,
		Reorder:   0.05,
		ReorderBy: 8 * time.Millisecond,
		Delay:     2 * time.Millisecond,
	}
}

// interopEnv is one case's world: a backend behind the relay, the TCP
// server that advertises it, and a mimicry client.
type interopEnv struct {
	t      *testing.T
	ctx    context.Context
	p      *profile.Spec
	pki    *interopPKI
	relay  *udprelay.Relay
	server *backend
	client *http.Client
	tr     *mimicry.Transport
	origin string
	// page is the origin's page, every request's fetch() caller.
	page *url.URL
	seed uint64
	// backends are the case's backends, server first.
	backends []*backend
	// cfg is the client's Config; tcpConns counts the TCP server's
	// connections, tcpBytes their bytes.
	cfg     mimicry.Config
	tickets *mimicry.TicketCache
	// zeroRTT: the case resumes QUIC (interopCase.zeroRTT).
	zeroRTT  bool
	tcpConns *atomic.Int64
	tcpBytes *wireBytes
	// c is the case this environment runs, for again.
	c interopCase
	// closeOnce runs close's teardown once; closers and transports hold
	// what close releases.
	closeOnce  *sync.Once
	closers    []func()
	transports []*mimicry.Transport
	cancel     context.CancelFunc
}

// onClose registers f to run when the environment closes.
func (e *interopEnv) onClose(f func()) {
	e.closers = append(e.closers, f)
}

// close ends the environment: its context, transports, backends, TCP
// server and relay, once. A retry closes a failed attempt's environment
// before starting the next.
func (e *interopEnv) close() {
	if e.closeOnce == nil {
		return
	}

	e.closeOnce.Do(func() {
		if e.cancel != nil {
			e.cancel()
		}

		for _, tr := range e.transports {
			tr.CloseIdleConnections()
		}

		for _, f := range slices.Backward(e.closers) {
			f()
		}
	})
}

func newInteropEnv(t *testing.T, p *profile.Spec, pki *interopPKI, c interopCase) *interopEnv {
	t.Helper()

	ctx, cancel := context.WithTimeout(t.Context(), c.limit)

	h := fnv.New64a()

	_, _ = h.Write([]byte(p.Name + "/" + c.name))

	if fb := &p.HTTP3.Discovery.Fallback; !c.race && fb.TCPDelayMillis != nil {
		fb.TCPDelayMillis = &profile.Range{
			Min: interopRaceDelay,
			Max: interopRaceDelay,
		}
	}

	e := &interopEnv{
		t:         t,
		ctx:       ctx,
		p:         p,
		pki:       pki,
		seed:      h.Sum64(),
		tcpConns:  &atomic.Int64{},
		tcpBytes:  &wireBytes{},
		zeroRTT:   c.zeroRTT,
		c:         c,
		cancel:    cancel,
		closeOnce: &sync.Once{},
	}
	t.Cleanup(e.close)

	opts := c.server

	opts.name = "A"
	e.server = e.backend(opts)

	relay, err := udprelay.New(e.server.target, e.seed)
	if err != nil {
		t.Fatal(err)
	}

	e.relay = relay
	e.onClose(func() {
		_ = relay.Close()
	})
	t.Cleanup(func() {
		if !t.Failed() {
			return
		}

		t.Logf("relay: %+v", relay.Stats())

		for _, b := range e.backends {
			b.mu.Lock()
			t.Logf("backend %s: %d connections, ended: %q", b.name, b.conns.Load(), b.ends)
			b.mu.Unlock()
		}
	})

	tcp := e.altSvcServer()
	cfg := mimicry.Config{
		Profile:     checked(p),
		RootCAs:     pki.roots,
		DialTimeout: c.limit,
		DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, network, tcp)
		},
		Resolver: stubResolver(t),
	}

	if c.config != nil {
		c.config(&cfg)
	}

	e.cfg = cfg
	e.setTransport(cfg)

	_, port, _ := net.SplitHostPort(tcp)

	e.origin = "https://" + interopHost + ":" + port

	if e.page, err = url.Parse(e.origin + "/"); err != nil {
		t.Fatal(err)
	}

	return e
}

// again closes e and returns a new environment of its case, with its own
// relay, server and client. Attempt numbers above 1 seed the relay
// differently, so a retry uses another loss schedule and a failure tied to
// the first one shows only in the log.
func (e *interopEnv) again(attempt int) *interopEnv {
	e.close()

	c := e.c
	if attempt > 1 {
		c.name = fmt.Sprintf("%s/attempt%d", c.name, attempt)
	}

	return newInteropEnv(e.t, e.p, e.pki, c)
}

// setTransport gives e a new Transport built from cfg.
func (e *interopEnv) setTransport(cfg mimicry.Config) {
	// The Transport's own, which newConnection can look into.
	if cfg.Tickets == nil {
		cfg.Tickets = mimicry.NewTicketCache()
	}

	e.tickets = cfg.Tickets

	tr, err := mimicry.NewTransport(cfg)
	if err != nil {
		e.t.Fatal(err)
	}

	e.transports = append(e.transports, tr)

	// Also as a cleanup of its own, which runs before those registered
	// earlier: a case's proxy waits for its connections, which an idle
	// Transport keeps for 90 s, and close runs last.
	e.t.Cleanup(tr.CloseIdleConnections)

	e.tr = tr
	e.client = &http.Client{
		Transport: tr,
	}
}

// another returns e with a new Transport of its Config but for cache, as
// another tab or a restarted browser would be.
func (e *interopEnv) another(cache *mimicry.AltSvcCache) *interopEnv {
	next := *e

	next.closeOnce = &sync.Once{}
	next.closers = nil
	next.transports = nil
	next.cancel = nil

	next.cfg.AltSvc = cache
	next.setTransport(next.cfg)

	return &next
}

// altSvcServer starts the origin's TCP server (HTTP/1.1, so no profile
// keeps an HTTP/2 connection instead of moving), whose every response but
// those to a ?noalt request advertises the relay as the origin's HTTP/3,
// and returns its address.
func (e *interopEnv) altSvcServer() string {
	t := e.t

	ln, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	ln = &countingListener{
		Listener: ln,
		n:        e.tcpBytes,
	}

	alt := fmt.Sprintf(`h3=":%d"; ma=86400`, e.relay.Addr().Port())
	h := interopHandler(nil)
	srv := &http.Server{
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !r.URL.Query().Has("noalt") {
				w.Header().Set("Alt-Svc", alt)
			}

			h.ServeHTTP(w, r)
		}),
		ConnState: func(_ net.Conn, s http.ConnState) {
			if s == http.StateNew {
				e.tcpConns.Add(1)
			}
		},
		TLSConfig: &tls.Config{
			Certificates: []tls.Certificate{
				e.pki.leaf,
			},
			NextProtos: []string{
				"http/1.1",
			},
			MinVersion: tls.VersionTLS12,
		},
		ReadHeaderTimeout: 10 * time.Second,
	}
	done := make(chan error, 1)

	go func() {
		done <- srv.ServeTLS(ln, "", "")
	}()

	e.onClose(func() {
		_ = srv.Close()

		if err := <-done; err != nil && !errors.Is(err, http.ErrServerClosed) {
			t.Error(err)
		}
	})

	return ln.Addr().String()
}

// connInfo is what a backend tells about the connection a response went
// on (the X-Info header).
type connInfo struct {
	Backend string `json:"backend"`
	// Conn numbers the backend's connections.
	Conn     int64 `json:"conn"`
	Resumed  bool  `json:"resumed"`
	Used0RTT bool  `json:"used0Rtt"`
	// Early: the request's first bytes arrived in a 0-RTT packet.
	Early  bool   `json:"early"`
	Cipher uint16 `json:"cipher"`
	Remote string `json:"remote"`
}

// send sends req as a fetch() from the origin's page.
func (e *interopEnv) send(req *http.Request) (*http.Response, error) {
	return e.client.Do(mimicry.With(req, mimicry.Request{
		Kind: mimicry.Fetch,
		From: e.page,
	}))
}

// do sends a request with the case's deadline and reads the whole body.
func (e *interopEnv) do(method, path string, body []byte) (*http.Response, []byte, error) {
	var rd io.Reader
	if body != nil {
		rd = bytes.NewReader(body)
	}

	req, err := http.NewRequestWithContext(e.ctx, method, e.origin+path, rd)
	if err != nil {
		return nil, nil, err
	}

	resp, err := e.send(req)
	if err != nil {
		return nil, nil, err
	}

	defer func() {
		_ = resp.Body.Close()
	}()

	b, err := io.ReadAll(resp.Body)

	return resp, b, err
}

// h3 checks resp came over HTTP/3, from a backend, and returns its
// connection.
func (e *interopEnv) h3(resp *http.Response, what string) connInfo {
	e.t.Helper()

	info, err := h3Info(resp, what)
	if err != nil {
		e.t.Fatal(err)
	}

	return info
}

// h3Info is h3 returning its failure.
func h3Info(resp *http.Response, what string) (connInfo, error) {
	if resp.ProtoMajor != 3 {
		return connInfo{}, fmt.Errorf("%s went over %s, not HTTP/3", what, resp.Proto)
	}

	var info connInfo
	if err := json.Unmarshal([]byte(resp.Header.Get("X-Info")), &info); err != nil {
		return connInfo{}, fmt.Errorf("%s: X-Info: %w", what, err)
	}

	return info, nil
}

// get sends GET path, which must succeed over HTTP/3.
func (e *interopEnv) get(path string) connInfo {
	e.t.Helper()

	resp, _, err := e.do(http.MethodGet, path, nil)
	if err != nil {
		e.t.Fatalf("GET %s: %v", path, err)
	}

	if resp.StatusCode != http.StatusOK {
		e.t.Fatalf("GET %s: status %d", path, resp.StatusCode)
	}

	return e.h3(resp, "GET "+path)
}

// warm asks over TCP until a response comes over HTTP/3, matching how each
// browser moves to the Alt-Svc connection.
func (e *interopEnv) warm() connInfo {
	e.t.Helper()

	info, err := e.warmErr()
	if err != nil {
		e.t.Fatal(err)
	}

	return info
}

// warmErr is warm returning its failure.
func (e *interopEnv) warmErr() (connInfo, error) {
	e.t.Helper()

	for {
		resp, _, err := e.do(http.MethodGet, "/info", nil)
		if err != nil {
			return connInfo{}, fmt.Errorf("warming up: %w", err)
		}

		if resp.ProtoMajor == 3 {
			return e.h3(resp, "GET /info"), nil
		}

		select {
		case <-e.ctx.Done():
			return connInfo{}, errors.New("the origin never moved to HTTP/3")
		case <-time.After(20 * time.Millisecond):
		}
	}
}

// warmImpaired is warm for a case that impairs the handshake. A profile
// with Fallback.AbandonOnTCP (Safari) loses the race whenever the handshake
// needs a probe and gives up after BrokenAfter attempts that reached the
// relay (one dropped before its first datagram does not count): then every
// request must go over TCP and it returns false. Otherwise it returns true.
func (e *interopEnv) warmImpaired() bool {
	e.t.Helper()

	ok, err := e.warmImpairedErr()
	if err != nil {
		e.t.Fatal(err)
	}

	return ok
}

// warmImpairedErr is warmImpaired returning its warm-up failure.
func (e *interopEnv) warmImpairedErr() (bool, error) {
	e.t.Helper()

	fb := e.p.HTTP3.Discovery.Fallback
	if !fb.AbandonOnTCP {
		_, err := e.warmErr()

		return err == nil, err
	}

	// The race, and the TCP handshake after it, net of this process's
	// stalls.
	limit := time.Duration(fb.TCPDelayMillis.Max)*time.Millisecond + 500*time.Millisecond

	stalls.watch()

	for e.relay.Stats().Sessions < fb.BrokenAfter {
		start := time.Now()

		resp, _, err := e.do(http.MethodGet, "/info", nil)
		if err != nil {
			return false, fmt.Errorf("warming up: %w", err)
		}

		if resp.ProtoMajor == 3 {
			e.h3(resp, "GET /info")

			return true, nil
		}

		end := time.Now()

		d, stalled := end.Sub(start), stalls.stalled(start, end)
		if d-stalled > limit {
			e.t.Errorf("a request took %v over TCP, %v of it with the process stalled: it waited past the race (%v)", d, stalled, limit)
		}

		select {
		case <-e.ctx.Done():
			return false, errors.New("no QUIC attempt")
		case <-time.After(20 * time.Millisecond):
		}
	}

	for i := range 5 {
		resp, _, err := e.do(http.MethodGet, "/info", nil)
		if err != nil {
			return false, fmt.Errorf("request %d after the attempts: %w", i, err)
		}

		if resp.ProtoMajor == 3 {
			// The last attempt won its race after all.
			e.h3(resp, "GET /info")

			return true, nil
		}
	}

	e.t.Logf("every QUIC attempt lost the race to TCP; the origin is broken after %d", fb.BrokenAfter)

	if st := e.relay.Stats(); st.Sessions != fb.BrokenAfter {
		e.t.Errorf("%d QUIC attempts; the origin is broken after %d", st.Sessions, fb.BrokenAfter)
	}

	return false, nil
}

// untilH3From asks until a response comes over HTTP/3 from backend name;
// every response must be the backend's or the TCP server's.
func (e *interopEnv) untilH3From(name string) {
	e.t.Helper()

	for {
		resp, body, err := e.do(http.MethodGet, "/bytes?n=1000&seed=7", nil)
		if err != nil {
			e.t.Fatalf("waiting for HTTP/3 from %s: %v", name, err)
		}

		if !bytes.Equal(body, interopBytes(1000, 7)) {
			e.t.Fatalf("waiting for HTTP/3 from %s: wrong body over %s", name, resp.Proto)
		}

		if resp.ProtoMajor == 3 {
			if info := e.h3(resp, "GET"); info.Backend == name {
				return
			}
		}

		select {
		case <-e.ctx.Done():
			e.t.Fatalf("no response over HTTP/3 from %s", name)
		case <-time.After(20 * time.Millisecond):
		}
	}
}

// newConnection closes the client's idle connections, so the next request
// dials a new one (resumed where the profile resumes).
func (e *interopEnv) newConnection() {
	// A connection's first response may come before its session ticket is
	// stored: after one more request round trip, wait until it is, on a
	// loaded machine too. A server that sends none leaves nothing to wait
	// for; the next connection then resumes nothing.
	e.get("/info")

	if e.zeroRTT {
		for end := time.Now().Add(ticketWait); !e.hasQUICTicket() && time.Now().Before(end); {
			time.Sleep(time.Millisecond)
		}
	}

	e.tr.CloseIdleConnections()
}

// ticketWait bounds newConnection's wait for a session ticket.
const ticketWait = 2 * time.Second

// pathWait bounds rebinding's wait for the server to validate the new path.
const pathWait = 2 * time.Second

// hasQUICTicket reports whether the client holds an HTTP/3 session ticket.
func (e *interopEnv) hasQUICTicket() bool {
	e.t.Helper()

	var saved bytes.Buffer
	if err := e.tickets.WriteJSON(&saved); err != nil {
		e.t.Fatal(err)
	}

	var tickets []struct {
		QUIC bool `json:"quic"`
	}

	if err := json.Unmarshal(saved.Bytes(), &tickets); err != nil {
		e.t.Fatal(err)
	}

	for _, t := range tickets {
		if t.QUIC {
			return true
		}
	}

	return false
}

// download fetches n bytes of seed's stream over HTTP/3 and checks them.
func (e *interopEnv) download(n int, seed uint64) (connInfo, []byte) {
	e.t.Helper()

	return e.downloadWith(n, seed, -1, nil)
}

// downloadWith is download, calling fn once the body has reached at bytes.
func (e *interopEnv) downloadWith(n int, seed uint64, at int, fn func()) (connInfo, []byte) {
	e.t.Helper()

	info, got, err := e.tryDownload(n, seed, at, fn)
	if err != nil {
		e.t.Fatal(err)
	}

	return info, got
}

// tryDownload is downloadWith returning its failure.
func (e *interopEnv) tryDownload(n int, seed uint64, at int, fn func()) (connInfo, []byte, error) {
	what := fmt.Sprintf("download of %d bytes", n)

	req, err := http.NewRequestWithContext(e.ctx, http.MethodGet, fmt.Sprintf("%s/bytes?n=%d&seed=%d", e.origin, n, seed), nil)
	if err != nil {
		return connInfo{}, nil, err
	}

	resp, err := e.send(req)
	if err != nil {
		return connInfo{}, nil, fmt.Errorf("%s: %w", what, err)
	}

	defer func() {
		_ = resp.Body.Close()
	}()

	info, err := h3Info(resp, what)
	if err != nil {
		return connInfo{}, nil, err
	}

	var r io.Reader = resp.Body

	if fn != nil {
		r = &trigger{
			r:  resp.Body,
			at: at,
			fn: fn,
		}
	}

	got, err := io.ReadAll(r)
	if err != nil {
		return connInfo{}, nil, fmt.Errorf("%s: after %d bytes: %w", what, len(got), err)
	}

	if want := interopBytes(n, seed); !bytes.Equal(got, want) {
		return connInfo{}, nil, fmt.Errorf("%s: got %d bytes, %s", what, len(got), firstDiff(got, want))
	}

	return info, got, nil
}

// upload posts n bytes of seed's stream and checks the server's digest.
func (e *interopEnv) upload(n int, seed uint64) connInfo {
	e.t.Helper()

	info, err := e.tryUpload(n, seed)
	if err != nil {
		e.t.Fatal(err)
	}

	return info
}

// tryUpload is upload returning its failure.
func (e *interopEnv) tryUpload(n int, seed uint64) (connInfo, error) {
	what := fmt.Sprintf("upload of %d bytes", n)
	data := interopBytes(n, seed)

	resp, body, err := e.do(http.MethodPost, "/upload", data)
	if err != nil {
		return connInfo{}, fmt.Errorf("%s: %w", what, err)
	}

	info, err := h3Info(resp, what)
	if err != nil {
		return connInfo{}, err
	}

	sum := sha256.Sum256(data)

	if want := fmt.Sprintf("%d %x", n, sum); string(body) != want {
		return connInfo{}, fmt.Errorf("%s: the server read %q, want %q", what, body, want)
	}

	return info, nil
}

// parallel runs fn for 0 to n-1 at once, on goroutines of their own, and
// fails the test with each error they return once all have. Not parallel
// subtests: those wait for a -parallel slot (GOMAXPROCS of them) behind
// every other case of the test, so on a small machine they would start
// neither at once nor before the case's deadline.
func (e *interopEnv) parallel(n int, fn func(i int) error) {
	e.t.Helper()

	errs := make([]error, n)

	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() {
			errs[i] = fn(i)
		})
	}

	wg.Wait()

	for i, err := range errs {
		if err != nil {
			e.t.Errorf("request %d: %v", i, err)
		}
	}
}

// rebinding moves the client's apparent port (or address) in the middle of
// a download: the server validates the new path with PATH_CHALLENGE, and
// moves to it only once the client answered.
func (e *interopEnv) rebinding(address bool) {
	e.t.Helper()

	first := e.warm()
	e.relay.SetBoth(udprelay.Impairment{
		Delay: 2 * time.Millisecond,
	})
	e.downloadWith(2*mib, 34, 512*kib, func() {
		var err error
		if address {
			err = e.relay.RebindAddress()
		} else {
			err = e.relay.RebindPort()
		}

		if err != nil {
			e.t.Error(err)
		}
	})

	want := "127.0.0.1"
	if address {
		want = "::1"
	}

	onWant := func(info connInfo) bool {
		ap, err := netip.ParseAddrPort(info.Remote)

		return err == nil && ap.Addr().Unmap().String() == want
	}

	// The server moves to the new path only once it validates it, which on a
	// loaded machine can finish after the download does, and it may pass
	// through another path of the old family first: ask until it is on a new
	// path of the family wanted.
	info := e.get("/info")

	for end := time.Now().Add(pathWait); info.Conn == first.Conn && (info.Remote == first.Remote || !onWant(info)) && time.Now().Before(end); {
		time.Sleep(10 * time.Millisecond)

		info = e.get("/info")
	}

	if info.Conn != first.Conn {
		e.t.Fatal("the connection did not survive the rebinding")
	}

	if info.Remote == first.Remote {
		e.t.Fatalf("the server still sends to %s: the new path was never validated", info.Remote)
	}

	if !onWant(info) {
		e.t.Fatalf("the server's path is %s, want an address %s", info.Remote, want)
	}
}

// trigger calls fn once its reader has passed at bytes.
type trigger struct {
	r    io.Reader
	at   int
	n    int
	fn   func()
	done bool
}

func (t *trigger) Read(p []byte) (int, error) {
	n, err := t.r.Read(p)

	t.n += n

	if !t.done && t.n >= t.at {
		t.done = true
		t.fn()
	}

	return n, err
}

// interopBytes is n bytes of a stream seeded with seed.
func interopBytes(n int, seed uint64) []byte {
	var key [32]byte
	binary.LittleEndian.PutUint64(key[:8], seed)

	b := make([]byte, n)

	_, _ = mrand.NewChaCha8(key).Read(b)

	return b
}

func firstDiff(got, want []byte) string {
	for i := range min(len(got), len(want)) {
		if got[i] != want[i] {
			return fmt.Sprintf("first difference at byte %d of %d", i, len(want))
		}
	}

	return fmt.Sprintf("want %d", len(want))
}
