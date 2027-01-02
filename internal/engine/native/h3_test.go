package native

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"weak"

	"github.com/jonboulle/clockwork"
	utls "github.com/roachadam/utls"
	"golang.org/x/net/http2"
	"golang.org/x/net/http2/hpack"

	"github.com/roachadam/mimicry/internal/quic"
	"github.com/roachadam/mimicry/profiles"
)

// quicServer accepts h3 connections on every local address and answers
// nothing; with goAway it sends SETTINGS and GOAWAY on each. It returns its
// port and a channel signalled per accepted connection.
func quicServer(t *testing.T, goAway bool) (uint16, <-chan struct{}) {
	t.Helper()

	pc, err := (&net.ListenConfig{}).ListenPacket(t.Context(), "udp", ":0")
	if err != nil {
		t.Fatal(err)
	}

	cert := serverCert.Load()

	ep, err := quic.NewEndpoint(pc, &quic.Config{
		TLSConfig: &utls.Config{
			Certificates: []utls.Certificate{{
				Certificate: cert.Certificate,
				PrivateKey:  cert.PrivateKey,
			}},
			NextProtos: []string{"h3"},
			MinVersion: utls.VersionTLS13,
		},
	})
	if err != nil {
		_ = pc.Close()

		t.Fatal(err)
	}

	t.Cleanup(func() {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_ = ep.Close(ctx)
	})

	accepted := make(chan struct{}, 16)

	go func() {
		for {
			c, err := ep.Accept(context.Background())
			if err != nil {
				return
			}

			accepted <- struct{}{}

			if !goAway {
				continue
			}

			s, err := c.NewSendOnlyStream(context.Background())
			if err != nil {
				continue
			}

			// Stream type control, an empty SETTINGS, GOAWAY with ID 0.
			_, _ = s.Write([]byte{0x00, 0x04, 0x00, 0x07, 0x01, 0x00})
			_ = s.Flush()
		}
	}()

	return ep.LocalAddr().Port(), accepted
}

// answerThenWatchGoAway answers the first request once hold closes,
// failing if the client's GOAWAY comes first (within settle), then closes
// goaway when the client's GOAWAY arrives.
func answerThenWatchGoAway(headers, goaway chan<- struct{}, hold <-chan struct{}, settle time.Duration) func(context.Context, net.Conn) error {
	return func(ctx context.Context, conn net.Conn) error {
		tc, err := tlsServer(ctx, conn)
		if err != nil {
			return err
		}

		if _, err := io.ReadFull(tc, make([]byte, len(http2.ClientPreface))); err != nil {
			return err
		}

		out := make(chan []byte, 64)

		defer close(out)

		go func() {
			for b := range out {
				_, _ = tc.Write(b)
			}
		}()

		fr := http2.NewFramer(queueWriter(out), tc)

		fr.ReadMetaHeaders = hpack.NewDecoder(4096, nil)

		if err := fr.WriteSettings(); err != nil {
			return err
		}

		frames := make(chan http2.Frame, 64)

		go func() {
			defer close(frames)

			for {
				f, err := fr.ReadFrame()
				if err != nil {
					return
				}

				frames <- f
			}
		}()

		answered := false
		for f := range frames {
			switch f := f.(type) {
			case *http2.SettingsFrame:
				if !f.IsAck() {
					if err := fr.WriteSettingsAck(); err != nil {
						return err
					}
				}

			case *http2.MetaHeadersFrame:
				close(headers)

				if hold != nil {
					<-hold
				}

				// A GOAWAY sent with the request in flight arrives
				// before the answer.
				timer := time.NewTimer(settle)

			settling:
				for {
					select {
					case g, ok := <-frames:
						if !ok {
							break settling
						}

						if _, ok := g.(*http2.GoAwayFrame); ok {
							timer.Stop()

							return errGoAwayBeforeAnswer
						}

					case <-timer.C:
						break settling
					}
				}

				if err := writeOK(fr, f.StreamID); err != nil {
					return err
				}

				answered = true

			case *http2.GoAwayFrame:
				if !answered {
					return errGoAwayBeforeAnswer
				}

				close(goaway)

				return nil
			}
		}

		return nil
	}
}

var errGoAwayBeforeAnswer = errors.New("the client's GOAWAY came before the answer to its request")

// An HTTP/2 connection pooled after the origin's QUIC connection came up
// still gets GOAWAY after its response (Firefox's goawayTcp; h3-broken
// capture). The TCP dial is held until QUIC is pooled.
func TestGoAwayReachesTCPConnectionEstablishedAfterQUIC(t *testing.T) {
	headers, goaway := make(chan struct{}), make(chan struct{})
	n := newFakeNet(t, answerThenWatchGoAway(headers, goaway, nil, 50*time.Millisecond))
	dial, dialing, release := blockingDial(n, nil)
	e := newTestEngine(t, options{
		profile: profiles.FirefoxMacOS().Spec(),
		dial:    dial,
	})
	port, _ := quicServer(t, false)

	const target = "https://localhost/closed1.cs"

	done := make(chan error, 1)

	go func() {
		resp, err := get(t, e, target)
		if err == nil {
			_, err = io.Copy(io.Discard, resp.Body)
			_ = resp.Body.Close()
		}

		done <- err
	}()

	// The request goes on TCP (no Alt-Svc yet) and dials; the origin's
	// QUIC connection comes up meanwhile.
	<-dialing

	r, a := dialQUIC(t, e, target, port)
	if a.conn == nil {
		t.Fatal("the QUIC attempt failed")
	}

	close(release)

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("request on the TCP connection: %v", err)
		}

	case <-time.After(5 * time.Second):
		// Refused by an early GOAWAY, it went on the QUIC connection,
		// which the server never answers.
		t.Fatal("no response to the request on the TCP connection")
	}

	select {
	case <-headers:
	default:
		t.Fatal("the request did not go on the TCP connection it opened")
	}

	select {
	case <-goaway:
	case <-time.After(5 * time.Second):
		t.Fatal("no GOAWAY on the TCP connection established after the QUIC connection came up")
	}

	if _, ok := e.pool.Shared(r.key); ok {
		t.Fatal("the replaced TCP connection is still pooled")
	}
}

// dialQUIC gives target's origin an alternative on port and dials it
// there, outside any request; it returns the origin's route and the
// attempt, ended.
func dialQUIC(t *testing.T, e *Engine, target string, port uint16) (route, *attempt) {
	t.Helper()

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, target, nil)
	if err != nil {
		t.Fatal(err)
	}

	r, err := e.route(req)
	if err != nil {
		t.Fatal(err)
	}

	q := e.quic
	q.alts.Learn(r.alt, r.host, []string{fmt.Sprintf(`h3=":%d"; ma=3600`, port)})
	q.mu.Lock()

	o := e.originState(r)

	o.known = true

	a := e.startAttempt(o, r, dialSpec{
		port: port,
	})
	q.mu.Unlock()
	<-a.done

	return r, a
}

// A QUIC connection still dialling when CloseIdleConnections runs, with no
// request waiting for it, closes once up instead of staying pooled and
// idle: a browser quitting closes the connection it had just opened
// (h3-quit). It came up after the call, so the pool's sweep missed it.
func TestCloseIdleClosesAttemptInFlight(t *testing.T) {
	e := newTestEngine(t, options{})
	port, _ := quicServer(t, false)

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "https://localhost/", nil)
	if err != nil {
		t.Fatal(err)
	}

	r, err := e.route(req)
	if err != nil {
		t.Fatal(err)
	}

	q := e.quic
	q.alts.Learn(r.alt, r.host, []string{fmt.Sprintf(`h3=":%d"; ma=3600`, port)})

	gate := make(chan struct{})

	q.mu.Lock()

	o := e.originState(r)

	o.known = true

	a := e.startAttempt(o, r, dialSpec{
		port:  port,
		after: gate,
	})
	q.mu.Unlock()

	e.CloseIdleConnections()
	close(gate)
	<-a.done

	if a.conn == nil {
		t.Fatal("the QUIC attempt failed")
	}

	select {
	case <-a.conn.qc.Done():
	case <-time.After(5 * time.Second):
		t.Fatal("the connection dialled across CloseIdleConnections is still open")
	}

	if _, ok := q.pool.Shared(h3Key(r)); ok {
		t.Fatal("the closed connection is still pooled")
	}
}

// A request for the origin after CloseIdleConnections, while the attempt
// still dials, wants its connection: once up, it stays pooled and open.
func TestCloseIdleKeepsAttemptARequestCameFor(t *testing.T) {
	e := newTestEngine(t, options{})
	port, _ := quicServer(t, false)

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "https://localhost/", nil)
	if err != nil {
		t.Fatal(err)
	}

	r, err := e.route(req)
	if err != nil {
		t.Fatal(err)
	}

	q := e.quic
	q.alts.Learn(r.alt, r.host, []string{fmt.Sprintf(`h3=":%d"; ma=3600`, port)})

	gate := make(chan struct{})

	q.mu.Lock()

	o := e.originState(r)

	o.known = true

	a := e.startAttempt(o, r, dialSpec{
		port:  port,
		after: gate,
	})
	q.mu.Unlock()

	e.CloseIdleConnections()

	// The request may wait for the attempt or go on TCP; either way it
	// has reached the origin before the dial completes.
	asked := make(chan struct{})

	go func() {
		defer close(asked)

		_, _, _ = e.quicFor(t.Context(), r)
	}()

	for {
		q.mu.Lock()

		cleared := !a.closeIdle

		q.mu.Unlock()

		if cleared {
			break
		}

		select {
		case <-asked:
			t.Fatal("the request left without clearing the mark")
		case <-time.After(time.Millisecond):
		}
	}

	close(gate)
	<-a.done
	<-asked

	if a.conn == nil {
		t.Fatal("the QUIC attempt failed")
	}

	select {
	case <-a.conn.qc.Done():
		t.Fatal("the connection a request came for was closed")
	case <-time.After(300 * time.Millisecond):
	}

	if got, ok := q.pool.Shared(h3Key(r)); !ok || got != a.conn {
		t.Fatal("the connection a request came for is not pooled")
	}
}

// An origin keeps whether its last HTTP/3 connection went away, not the
// connection: once closed, the connection (about 100 KB with its buffers)
// is freed, however many origins, or proxies, a Transport has used.
func TestOriginLetsItsClosedConnectionGo(t *testing.T) {
	e := newTestEngine(t, options{})
	port, conns := quicServerConns(t, nil)

	conn := func() weak.Pointer[quicConn] {
		_, a := dialQUIC(t, e, "https://localhost/", port)
		if a.conn == nil {
			t.Fatal("the QUIC attempt failed")
		}

		return weak.Make(a.conn)
	}()

	next(t, conns, "QUIC connection at the server")
	e.CloseIdleConnections()

	deadline := time.Now().Add(5 * time.Second)

	for conn.Value() != nil {
		if time.Now().After(deadline) {
			t.Fatal("the closed HTTP/3 connection is still reachable")
		}

		runtime.GC()
		time.Sleep(10 * time.Millisecond)
	}
}

// After the server's GOAWAY, Firefox's next request goes on TCP and the
// resumed QUIC attempt waits for its response however long (raceAfterGoaway;
// h3-broken and h3-discovery captures).
func TestRaceAfterGoAwayWaitsForTheTCPResponse(t *testing.T) {
	headers, goaway, hold := make(chan struct{}), make(chan struct{}), make(chan struct{})

	var releaseHold sync.Once

	answer := func() {
		releaseHold.Do(func() {
			close(hold)
		})
	}
	n := newFakeNet(t, answerThenWatchGoAway(headers, goaway, hold, 50*time.Millisecond))
	// Registered after newFakeNet's, so it runs before that waits for the
	// server.
	t.Cleanup(answer)

	e := newTestEngine(t, options{
		profile: profiles.FirefoxMacOS().Spec(),
		dial:    n.dial,
	})
	port, accepted := quicServer(t, true)

	const target = "https://localhost/closed1.cs"

	_, first := dialQUIC(t, e, target, port)

	if first.conn == nil {
		t.Fatal("the first QUIC attempt failed")
	}

	<-accepted

	for deadline := time.Now().Add(5 * time.Second); !first.conn.GoneAway(); time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the server's HTTP/3 GOAWAY never arrived")
		}
	}

	done := make(chan error, 1)

	go func() {
		resp, err := get(t, e, target)
		if err == nil {
			_, err = io.Copy(io.Discard, resp.Body)
			_ = resp.Body.Close()
		}

		done <- err
	}()

	<-headers

	select {
	case <-accepted:
		t.Fatal("the racing QUIC connection started before the TCP request's response")
	case <-time.After(10 * time.Duration(e.profile.HTTP3.Discovery.RaceDelayMillis.Max) * time.Millisecond):
	}

	answer()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("request on the TCP connection: %v", err)
		}

	case <-time.After(5 * time.Second):
		t.Fatal("no response to the request on the TCP connection")
	}

	select {
	case <-accepted:
	case <-time.After(5 * time.Second):
		t.Fatal("no QUIC connection followed the TCP request")
	}

	select {
	case <-goaway:
	case <-time.After(5 * time.Second):
		t.Fatal("no GOAWAY on the race's TCP connection")
	}
}

// A QUIC attempt dropped before its first datagram (a loaded process's race
// over before the hello was built) counts toward Fallback.BrokenAfter as
// nothing: it put nothing on the network. One dropped after its first
// datagram counts as before (decision 0028's amendment). Safari: dropped
// attempts, broken after 2.
func TestQUICAttemptCountsOnlyOnceItSent(t *testing.T) {
	e := newTestEngine(t, options{
		profile: profiles.SafariMacOS().Spec(),
	})

	pc, err := (&net.ListenConfig{}).ListenPacket(t.Context(), "udp", ":0")
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		_ = pc.Close()
	})

	port := uint16(pc.LocalAddr().(*net.UDPAddr).Port) //nolint:forcetypeassert // a UDP socket

	const target = "https://localhost/"

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, target, nil)
	if err != nil {
		t.Fatal(err)
	}

	r, err := e.route(req)
	if err != nil {
		t.Fatal(err)
	}

	q := e.quic
	q.alts.Learn(r.alt, r.host, []string{fmt.Sprintf(`h3=":%d"; ma=3600`, port)})

	attempt := func(spec dialSpec) *attempt {
		q.mu.Lock()
		defer q.mu.Unlock()

		spec.port = port

		return e.startAttempt(e.originState(r), r, spec)
	}
	failures := func() (int, bool) {
		q.mu.Lock()
		defer q.mu.Unlock()

		o := e.originState(r)

		return o.failures, o.broken
	}

	// Dropped while held back, before its dial starts: nothing sent, as
	// often as BrokenAfter.
	never := make(chan struct{})
	for range e.profile.HTTP3.Discovery.Fallback.BrokenAfter {
		a := attempt(dialSpec{
			after: never,
		})
		a.cancel()
		<-a.done
	}

	if n, broken := failures(); n != 0 || broken {
		t.Fatalf("after attempts that sent nothing: %d failures, broken %v; want none", n, broken)
	}

	// Dropped once its first datagram reached the server: one failure.
	a := attempt(dialSpec{})

	if _, _, err := pc.ReadFrom(make([]byte, 2048)); err != nil {
		t.Fatal(err)
	}

	a.cancel()
	<-a.done

	if n, broken := failures(); n != 1 || broken {
		t.Fatalf("after an attempt that sent its hello: %d failures, broken %v; want 1, not broken", n, broken)
	}
}

// A QUIC server asking for a client certificate while one is configured
// (no browser was captured answering over QUIC) ends the attempt without
// asking Config.ClientCertificate and keeps the origin's requests on TCP,
// where the certificate goes out as measured, but is no failure toward
// Fallback.BrokenAfter (decision 0064).
func TestQUICClientCertificateRequestStaysOnTCP(t *testing.T) {
	var asked atomic.Int32

	e := newTestEngine(t, options{
		clientCert: func(string, *tls.CertificateRequestInfo) (*tls.Certificate, error) {
			asked.Add(1)

			return &tls.Certificate{}, nil
		},
	})

	pc, err := (&net.ListenConfig{}).ListenPacket(t.Context(), "udp", ":0")
	if err != nil {
		t.Fatal(err)
	}

	cert := serverCert.Load()

	ep, err := quic.NewEndpoint(pc, &quic.Config{
		TLSConfig: &utls.Config{
			Certificates: []utls.Certificate{{
				Certificate: cert.Certificate,
				PrivateKey:  cert.PrivateKey,
			}},
			NextProtos: []string{"h3"},
			MinVersion: utls.VersionTLS13,
			ClientAuth: utls.RequestClientCert,
		},
	})
	if err != nil {
		_ = pc.Close()

		t.Fatal(err)
	}

	t.Cleanup(func() {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_ = ep.Close(ctx)
	})

	go func() {
		for {
			if _, err := ep.Accept(context.Background()); err != nil {
				return
			}
		}
	}()

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "https://localhost/", nil)
	if err != nil {
		t.Fatal(err)
	}

	r, err := e.route(req)
	if err != nil {
		t.Fatal(err)
	}

	q := e.quic
	port := ep.LocalAddr().Port()
	q.alts.Learn(r.alt, r.host, []string{fmt.Sprintf(`h3=":%d"; ma=3600`, port)})

	q.mu.Lock()

	a := e.startAttempt(e.originState(r), r, dialSpec{
		port: port,
	})

	q.mu.Unlock()

	<-a.done

	q.mu.Lock()

	o := e.originState(r)
	failures, broken, clientAuth := o.failures, o.broken, o.clientAuth
	_, h3 := e.alternative(o, r)

	q.mu.Unlock()

	if a.conn != nil || !clientAuth || h3 {
		t.Errorf("connected %v, clientAuth %v, HTTP/3 still tried %v; want no connection and the origin on TCP", a.conn != nil, clientAuth, h3)
	}

	if failures != 0 || broken {
		t.Errorf("%d failures, broken %v; want none: the path works", failures, broken)
	}

	if n := asked.Load(); n != 0 {
		t.Errorf("Config.ClientCertificate asked %d times over QUIC; want never", n)
	}
}

// With Config.BrowserDialDelay a dial a request waits for is held back
// one of the profile's measured delays, fresh or resumed, except the
// reconnection after a dead connection, whose own wait (reconnectMs) is
// the whole of it while it lasts: a dial long after it is an ordinary one
// again. By default no dial is held back (decision 0050). Safari: fresh
// and resumed delays above 0.
func TestDialDelayAfterReconnect(t *testing.T) {
	clock := clockwork.NewFakeClockAt(time.Now())
	engine := func(browser bool) *Engine {
		return newTestEngine(t, options{
			profile:          profiles.SafariMacOS().Spec(),
			clock:            clock,
			browserDialDelay: browser,
		})
	}
	browser, fast := engine(true), engine(false)
	d := browser.profile.HTTP3.Discovery

	for _, tc := range []struct {
		name string
		e    *Engine
		// reconnect is origin.reconnect relative to now; zero for none.
		reconnect time.Duration
		resumed   bool
		want      []int
	}{
		{
			name: "fresh",
			e:    browser,
			want: d.DialDelayMillis,
		},
		{
			name:    "resumed",
			e:       browser,
			resumed: true,
			want:    d.ResumedDialDelayMillis,
		},
		{
			name:      "the reconnection, at its time",
			e:         browser,
			reconnect: -time.Millisecond,
			resumed:   true,
		},
		{
			name:      "long after a reconnect time no dial took",
			e:         browser,
			reconnect: -time.Minute,
			resumed:   true,
			want:      d.ResumedDialDelayMillis,
		},
		{
			name:    "by default",
			e:       fast,
			resumed: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			o := &origin{}
			if tc.reconnect != 0 {
				o.reconnect = clock.Now().Add(tc.reconnect)
			}

			got := tc.e.dialDelay(o, tc.resumed)

			switch {
			case len(tc.want) == 0 && got != 0:
				t.Errorf("held back %v, want none", got)
			case len(tc.want) > 0 && !slices.Contains(tc.want, int(got/time.Millisecond)):
				t.Errorf("held back %v, want one of %v ms", got, tc.want)
			}
		})
	}
}
