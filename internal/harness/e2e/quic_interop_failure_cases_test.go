package e2e

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/roachadam/mimicry/internal/harness/internal/udprelay"
	"github.com/roachadam/mimicry/internal/quic"
)

// handshakeLossAttempts bounds how often handshake-loss retries a warm-up
// that an idle timeout ended on a new environment.
const handshakeLossAttempts = 3

var interopFailureCases = []interopCase{
	{
		name:  "handshake-loss",
		limit: 40 * time.Second,
		race:  true,
		run: func(e *interopEnv) {
			loss := udprelay.Impairment{
				Drop: 0.3,
			}
			e.relay.SetBoth(loss)

			var ok bool

			for attempt := 1; attempt <= handshakeLossAttempts; attempt++ {
				var err error

				ok, err = e.warmImpairedErr()
				if err == nil {
					break
				}

				if !errors.Is(err, quic.ErrIdleTimeout) {
					e.t.Fatal(err)
				}

				if attempt == handshakeLossAttempts {
					e.t.Fatalf("warming up failed with an idle timeout on all %d attempts: %v", attempt, err)
				}

				e.t.Logf("attempt %d (seed %d): %v; again on a new environment", attempt, e.seed, err)

				e = e.again(attempt + 1)
				e.relay.SetBoth(loss)
			}

			if !ok {
				return
			}

			e.relay.SetBoth(udprelay.Impairment{})
			e.download(256*kib, 15)
		},
	},
	{
		name:  "transfer-loss-5",
		limit: 40 * time.Second,
		run: func(e *interopEnv) {
			e.warm()
			e.relay.SetBoth(lossy(0.05))
			e.download(2*mib, 16)
			e.upload(1*mib, 17)
			e.parallel(10, func(i int) error {
				_, _, err := e.tryDownload(64*kib, uint64(200+i), -1, nil)
				return err
			})
		},
	},
	{
		name:  "transfer-loss-10",
		limit: 40 * time.Second,
		run: func(e *interopEnv) {
			e.warm()
			e.relay.SetBoth(lossy(0.10))
			e.download(1*mib, 18)
			e.upload(512*kib, 19)
		},
	},
	{
		name:  "handshake-corruption",
		limit: 30 * time.Second,
		race:  true,
		run: func(e *interopEnv) {
			e.relay.SetBoth(udprelay.Impairment{
				Corrupt: 0.2,
			})

			if !e.warmImpaired() {
				return
			}

			e.relay.SetBoth(udprelay.Impairment{})
			e.download(256*kib, 20)
		},
	},
	{
		name:  "handshake-ack-loss",
		limit: 15 * time.Second,
		race:  true,
		run: func(e *interopEnv) {
			// The client's second Initial datagram is lost, and so is
			// every handshake datagram of the server's that carries only
			// ACKs: the rest of the ClientHello must come with the PTO
			// probes, as loss detection would need those ACKs.
			e.relay.Set(udprelay.ToServer, udprelay.Impairment{
				DropAt: []int{
					1,
				},
			})
			e.relay.Set(udprelay.ToClient, udprelay.Impairment{
				MinSize: 100,
			})

			if !e.warmImpaired() {
				return
			}

			e.relay.SetBoth(udprelay.Impairment{})
			e.download(64*kib, 35)
		},
	},
	{
		name:  "transfer-corruption",
		limit: 40 * time.Second,
		run: func(e *interopEnv) {
			e.warm()
			e.relay.SetBoth(udprelay.Impairment{
				Corrupt: 0.05,
				Delay:   time.Millisecond,
			})
			e.download(1*mib, 21)
			e.upload(512*kib, 22)
		},
	},
	{
		name:  "blackhole",
		limit: 30 * time.Second,
		run: func(e *interopEnv) {
			e.warm()
			e.relay.SetBoth(udprelay.Impairment{
				Delay: 2 * time.Millisecond,
			})

			start := time.Now()

			// On the relay's count, not the reader's: under load the
			// client can buffer the whole body before its reader passes
			// 512 KiB, and the blackhole would then cut nothing.
			e.relay.AfterForwarded(udprelay.ToClient, 512*kib, func() {
				e.relay.SetBoth(udprelay.Impairment{
					Blackhole: true,
				})
				time.AfterFunc(2*time.Second, func() {
					e.relay.SetBoth(udprelay.Impairment{})
				})
			})
			e.download(4*mib, 23)

			if d := time.Since(start); d < 2*time.Second {
				e.t.Errorf("the download ended %v after it started, inside the blackhole", d)
			}

			e.download(64*kib, 24)
		},
	},
	{
		name:  "amplification",
		limit: 20 * time.Second,
		server: backendOpts{
			bigChain:    true,
			holdToLimit: true,
		},
		run: func(e *interopEnv) {
			e.warm()
			e.download(256*kib, 25)

			// The chain is over three times the client's first flight,
			// so the server stops at its limit (quic-go checks it before
			// each packet, so it may pass 3 by one packet) and the client
			// must keep the handshake going for the rest. The server's
			// flight is held until it is at its limit (limitGate): on
			// loopback the client's ACK could otherwise arrive while a
			// stalled server is still sending. Counted by the server: the
			// relay cannot tell when the server has taken in the packet
			// validating the address, and would stop counting while the
			// rest of the server's flight is still coming.
			e.server.mu.Lock()

			a := e.server.amplification
			e.server.mu.Unlock()

			if a < 2.5 {
				e.t.Errorf("the server sent %.2f times what it received before the address was validated: the chain did not reach the limit", a)
			}
		},
	},
	{
		name:  "small-mtu",
		limit: 30 * time.Second,
		run: func(e *interopEnv) {
			e.relay.SetBoth(udprelay.Impairment{
				MaxSize: 1280,
			})
			e.warm()
			e.download(1*mib, 26)
			e.upload(512*kib, 27)
		},
	},
	{
		name:  "port-rebinding",
		limit: 30 * time.Second,
		run: func(e *interopEnv) {
			e.rebinding(false)
		},
	},
	{
		name:  "address-rebinding",
		limit: 30 * time.Second,
		server: backendOpts{
			dualStack: true,
		},
		run: func(e *interopEnv) {
			e.rebinding(true)
		},
	},
	{
		name:  "rebinding-probe-loss",
		limit: 20 * time.Second,
		server: backendOpts{
			idle: 4 * time.Second,
		},
		run: func(e *interopEnv) {
			first := e.warm()
			delay := udprelay.Impairment{
				Delay: 2 * time.Millisecond,
			}
			e.relay.SetBoth(delay)
			// The server's PATH_CHALLENGE to the new port is lost, and it
			// probes again only when the new path brings it something:
			// the client, only receiving, must speak up before the idle
			// timeout (its keep-alive with a request outstanding).
			e.downloadWith(1*mib, 36, 256*kib, func() {
				e.relay.Set(udprelay.ToClient, udprelay.Impairment{
					Blackhole: true,
				})

				if err := e.relay.RebindPort(); err != nil {
					e.t.Error(err)
				}

				time.AfterFunc(300*time.Millisecond, func() {
					e.relay.Set(udprelay.ToClient, delay)
				})
			})

			if info := e.get("/info"); info.Conn != first.Conn {
				e.t.Error("the connection did not survive the rebinding")
			}
		},
	},
	{
		name:  "goaway",
		limit: 30 * time.Second,
		run: func(e *interopEnv) {
			e.warm()
			e.relay.SetBoth(udprelay.Impairment{
				Delay: 2 * time.Millisecond,
			})

			b := e.backend(backendOpts{
				name: "B",
			})
			info, _ := e.downloadWith(4*mib, 28, 512*kib, func() {
				e.relay.SetTarget(b.target)

				go e.server.shutdown()
			})

			if info.Backend != "A" {
				e.t.Errorf("the download in flight went to %s", info.Backend)
			}

			// Firefox sends the request after a GOAWAY over TCP and
			// races a QUIC connection beside it; the others dial QUIC.
			e.untilH3From("B")
		},
	},
	{
		name:  "idle-close",
		limit: 20 * time.Second,
		server: backendOpts{
			idle: time.Second,
		},
		run: func(e *interopEnv) {
			first := e.warm()

			time.Sleep(2 * time.Second)

			info, _ := e.download(64*kib, 29)
			if info.Conn == first.Conn {
				e.t.Error("the request after the idle timeout went on the timed-out connection")
			}
		},
	},
	{
		name:  "server-close",
		limit: 20 * time.Second,
		run: func(e *interopEnv) {
			first := e.warm()
			// The server's packets take 50 ms: its CONNECTION_CLOSE, sent
			// 50 ms after the response to /close, arrives once the next
			// request has gone out on the connection it closes.
			e.relay.Set(udprelay.ToClient, udprelay.Impairment{
				Delay: 50 * time.Millisecond,
			})
			e.get("/close")
			<-e.server.closed

			info, _ := e.download(64*kib, 30)
			if info.Conn == first.Conn {
				e.t.Error("the request after the server's CONNECTION_CLOSE went on the closed connection")
			}
		},
	},
	{
		name:  "stream-reset",
		limit: 20 * time.Second,
		run: func(e *interopEnv) {
			first := e.warm()

			resp, body, err := e.do(http.MethodGet, "/reset?n=300000", nil)
			if err == nil {
				e.t.Errorf("a response the server reset after %d bytes read as complete", len(body))
			} else if resp != nil && resp.StatusCode != http.StatusOK {
				e.t.Errorf("reset response: status %d", resp.StatusCode)
			}

			// The connection stays usable.
			info, _ := e.download(256*kib, 31)
			if info.Conn != first.Conn {
				e.t.Error("a stream reset cost the connection")
			}

			// H3_REQUEST_REJECTED: sent again, on a new connection.
			info = e.get("/reject")
			if info.Conn == first.Conn {
				e.t.Error("the rejected request was answered on the connection that rejected it")
			}
		},
	},
	{
		name:  "flow-control",
		limit: 40 * time.Second,
		server: backendOpts{
			tiny: true,
		},
		run: func(e *interopEnv) {
			e.warm()
			e.upload(2*mib, 32)
			e.download(1*mib, 33)
			e.parallel(20, func(i int) error {
				if i%2 == 0 {
					_, err := e.tryUpload(64*kib, uint64(300+i))
					return err
				}

				_, _, err := e.tryDownload(64*kib, uint64(300+i), -1, nil)

				return err
			})
		},
	},
	{
		// HTTP/3 through a proxy never sends a datagram to the server
		// directly (decision 0038). The proxies here forward no UDP; the
		// server's relay (e.relay) must see no client at all. With
		// HTTP3OverSOCKS5 off, and through an HTTP proxy, no UDP is sent
		// at all; with it on, the QUIC attempt's datagrams reach the
		// SOCKS5 proxy's relay, naming the host for the proxy to resolve.
		name:  "socks5-no-leak",
		limit: 20 * time.Second,
		run: func(e *interopEnv) {
			noLeak := func(what string) {
				if n := e.relay.Stats().Sessions; n != 0 {
					e.t.Fatalf("%s: %d clients sent the server datagrams directly", what, n)
				}
			}

			off := newSOCKSServer(e.t, false, "", "")
			for what, next := range map[string]*interopEnv{
				"through SOCKS5 with HTTP3OverSOCKS5 off": e.via(off.url("socks5h", nil), false, nil),
				"through an HTTP proxy":                   e.via(connectProxy(e.t), true, nil),
			} {
				for range 3 {
					next.onTCP("a request " + what)
				}

				settle(e.ctx)
				noLeak(what)
			}

			if a, d, _ := off.counts(); a != 0 || d != 0 {
				e.t.Errorf("with HTTP3OverSOCKS5 off the proxy had %d UDP ASSOCIATE requests and %d datagrams", a, d)
			}

			rec := newSOCKSServer(e.t, false, "", "")
			on := e.via(rec.url("socks5h", nil), true, nil)

			for {
				on.onTCP("a request through SOCKS5 with HTTP3OverSOCKS5 on")

				if _, d, _ := rec.counts(); d > 0 {
					break
				}

				select {
				case <-e.ctx.Done():
					e.t.Fatal("no datagram reached the SOCKS5 proxy's relay")
				case <-time.After(20 * time.Millisecond):
				}
			}

			settle(e.ctx)
			noLeak("through SOCKS5 with HTTP3OverSOCKS5 on")

			_, _, dsts := rec.counts()
			for _, dst := range dsts {
				if host, _, _ := net.SplitHostPort(dst); host != interopHost {
					e.t.Fatalf("a datagram to the relay named %s, not the host %s", dst, interopHost)
				}
			}
		},
	},
	{
		// HTTP/3 through a SOCKS5 proxy asking for credentials, socks5 and
		// socks5h alike: the host name goes to the proxy, the server
		// receives the client's first flight as it does without the proxy
		// (datagram sizes and count, through a tap in front of e.relay),
		// and downloads and, where the profile resumes, 0-RTT work.
		name:  "socks5",
		limit: 30 * time.Second,
		run: func(e *interopEnv) {
			tap := newUDPTap(e.t, e.relay.Addr())

			e.another(e.altSvcAt(tap.port())).untilH3("a request sent directly")

			direct := tap.firstFlights()[0]
			s := newSOCKSServer(e.t, true, "user", "pass")

			for i, scheme := range []string{"socks5", "socks5h"} {
				next := e.via(s.url(scheme, url.UserPassword("user", "pass")), true, e.altSvcAt(tap.port()))
				start := len(tap.firstFlights())

				next.untilH3("a request through " + scheme)

				if got := tap.firstFlights()[start]; !slices.Equal(got, direct) {
					e.t.Errorf("through %s the server received a first flight of %v bytes; directly %v", scheme, got, direct)
				}

				next.download(256*kib, uint64(40+i))

				if e.p.QUIC.ZeroRTT {
					next.newConnection()

					if info, _ := next.download(64*kib, uint64(42+i)); !info.Used0RTT {
						e.t.Errorf("through %s the resumed connection sent no 0-RTT: %+v", scheme, info)
					}
				}
			}

			_, d, dsts := s.counts()
			if d == 0 {
				e.t.Fatal("no datagram went through the SOCKS5 proxy")
			}

			for _, dst := range dsts {
				if host, _, _ := net.SplitHostPort(dst); host != interopHost {
					e.t.Fatalf("a datagram to the relay named %s, not the host %s", dst, interopHost)
				}
			}
		},
	},
	{
		// The proxy drops the association under a live HTTP/3 connection
		// (closes its control connection) and refuses new ones: the
		// connection ends with it, and the next request goes on TCP
		// through the proxy at once, not once the connection idles out.
		name:  "socks5-teardown",
		limit: 20 * time.Second,
		run: func(e *interopEnv) {
			s := newSOCKSServer(e.t, true, "", "")
			next := e.via(s.url("socks5h", nil), true, nil)

			next.warm()
			s.setRefuseUDP(true)
			s.dropAssociations()

			start := time.Now()

			next.onTCP("the request after the association ended")

			if d := time.Since(start); d > 2*time.Second {
				e.t.Errorf("the request after the association ended took %v", d)
			}
		},
	},
	{
		// A SOCKS5 proxy that refuses UDP ASSOCIATE is asked once:
		// requests to every origin through it go on TCP from then on.
		name:  "socks5-refused",
		limit: 20 * time.Second,
		run: func(e *interopEnv) {
			s := newSOCKSServer(e.t, true, "", "")
			s.setRefuseUDP(true)

			next := e.via(s.url("socks5h", nil), true, nil)
			for range 3 {
				next.onTCP("a request through a proxy refusing UDP")
			}

			e.waitFor("a UDP ASSOCIATE request", func() bool {
				a, _, _ := s.counts()
				return a > 0
			})
			settle(e.ctx)

			other := *next
			_, port, _ := net.SplitHostPort(e.altSvcServer())

			other.origin = "https://" + interopHost + ":" + port

			var err error
			if other.page, err = url.Parse(other.origin + "/"); err != nil {
				e.t.Fatal(err)
			}

			for range 3 {
				other.onTCP("a request to another origin through the proxy")
			}

			settle(e.ctx)

			if a, _, _ := s.counts(); a != 1 {
				e.t.Errorf("the proxy was asked for %d UDP associations, want 1", a)
			}
		},
	},
	{
		// HTTP/3 through an http proxy, carried by CONNECT-UDP to a proxy
		// over HTTP/3 (Config.ConnectUDPProxy, decision 0066) that asks
		// for credentials, given up front and, with BrowserProxyAuth,
		// after its 407: each request names the default URI template with
		// the capsule protocol; the server receives the client's first
		// flight as it does without the proxy (datagram sizes and count,
		// through a tap in front of e.relay), and only from the proxy's
		// relay sockets; downloads and, where the profile resumes, 0-RTT
		// work. A profile whose HTTP/3 has no datagrams (Safari) stays on
		// TCP and never reaches the proxy.
		name:  "connect-udp",
		limit: 40 * time.Second,
		run: func(e *interopEnv) {
			px := newConnectUDPProxy(e, true, "user", "pass")
			udp := px.url(url.UserPassword("user", "pass"))

			if !connectUDPProfile(e.p) {
				next := e.viaConnectUDP(connectProxy(e.t), udp, false, nil)
				for range 3 {
					next.onTCP("a request through the proxy with a profile without datagrams")
				}

				settle(e.ctx)

				if conns, _, _ := px.stats(); conns != 0 {
					e.t.Errorf("a profile without datagrams made %d connections to the CONNECT-UDP proxy", conns)
				}

				return
			}

			tap := newUDPTap(e.t, e.relay.Addr())

			e.another(e.altSvcAt(tap.port())).untilH3("a request sent directly")

			direct := tap.firstFlights()[0]

			for i, browserAuth := range []bool{false, true} {
				_, before, _ := px.stats()
				next := e.viaConnectUDP(connectProxy(e.t), udp, browserAuth, e.altSvcAt(tap.port()))
				start := len(tap.firstFlights())
				what := fmt.Sprintf("through the CONNECT-UDP proxy (BrowserProxyAuth %v)", browserAuth)

				next.untilH3("a request " + what)

				if got := tap.firstFlights()[start]; !slices.Equal(got, direct) {
					e.t.Errorf("%s the server received a first flight of %v bytes; directly %v", what, got, direct)
				}

				next.download(256*kib, uint64(50+i))

				if e.p.QUIC.ZeroRTT {
					next.newConnection()

					if info, _ := next.download(64*kib, uint64(52+i)); !info.Used0RTT {
						e.t.Errorf("%s the resumed connection sent no 0-RTT: %+v", what, info)
					}
				}

				_, reqs, _ := px.stats()

				reqs = reqs[len(before):]

				want := []connectUDPRequest{
					{
						auth:   true,
						status: http.StatusOK,
					},
				}
				if browserAuth {
					want = append([]connectUDPRequest{
						{
							status: http.StatusProxyAuthRequired,
						},
					}, want...)
				}

				for j, r := range reqs {
					if r.path != connectUDPPath(tap.port()) || r.capsule != "?1" {
						e.t.Errorf("%s CONNECT-UDP %d asked for %q with Capsule-Protocol %q", what, j, r.path, r.capsule)
					}

					if j < len(want) && (r.auth != want[j].auth || r.status != want[j].status) {
						e.t.Errorf("%s CONNECT-UDP %d carried credentials %v and was answered %d; want %v and %d", what, j, r.auth, r.status, want[j].auth, want[j].status)
					}
				}

				if len(reqs) < len(want) {
					e.t.Errorf("%s the proxy got %d CONNECT-UDP requests, want at least %d", what, len(reqs), len(want))
				}
			}

			_, _, relays := px.stats()
			for _, c := range tap.clients()[1:] {
				if !slices.Contains(relays, c) {
					e.t.Errorf("the server received datagrams from %v, not from the proxy's relay sockets %v", c, relays)
				}
			}
		},
	},
	{
		// A CONNECT-UDP proxy that cannot carry HTTP/3 (answering 501, or
		// its connection without HTTP/3 datagrams) leaves requests on TCP
		// through the http proxy at once, and is asked once whatever the
		// origin; one that never answers leaves them on TCP within the
		// race delay (decision 0066).
		name:  "connect-udp-refused",
		limit: 40 * time.Second,
		run: func(e *interopEnv) {
			if !connectUDPProfile(e.p) {
				e.t.Skip("the profile's HTTP/3 has no datagrams (the connect-udp row checks it stays on TCP)")
			}

			_, otherPort, _ := net.SplitHostPort(e.altSvcServer())
			refusing := newConnectUDPProxy(e, true, "", "")

			refusing.setRefuse(http.StatusNotImplemented)

			for what, px := range map[string]*connectUDPProxy{
				"answering 501":            refusing,
				"without HTTP/3 datagrams": newConnectUDPProxy(e, false, "", ""),
			} {
				next := e.viaConnectUDP(connectProxy(e.t), px.url(nil), false, e.altSvcAt(e.relay.Addr().Port()))
				for range 3 {
					start := time.Now()

					next.onTCP("a request through a CONNECT-UDP proxy " + what)

					if d := time.Since(start); d > 2*time.Second {
						e.t.Errorf("a request through a CONNECT-UDP proxy %s took %v", what, d)
					}
				}

				// The client remembers the refusal before it closes its
				// connection to the proxy: only then does another origin's
				// request come after it. One sent while the first attempt
				// still waits for the proxy's answer starts an attempt of
				// its own (decision 0066: the refusal counts from its
				// answer on).
				e.waitFor("the client closing its connection to the CONNECT-UDP proxy "+what, func() bool {
					return px.endedConns() > 0
				})

				other := *next

				other.origin = "https://" + interopHost + ":" + otherPort

				var err error
				if other.page, err = url.Parse(other.origin + "/"); err != nil {
					e.t.Fatal(err)
				}

				for range 3 {
					other.onTCP("a request to another origin through a CONNECT-UDP proxy " + what)
				}

				settle(e.ctx)

				if conns, reqs, _ := px.stats(); conns != 1 || px == refusing && len(reqs) != 1 {
					e.t.Errorf("the CONNECT-UDP proxy %s had %d connections and %d requests, want 1 (and 1)", what, conns, len(reqs))
				}
			}

			silent, err := net.ListenUDP("udp4", &net.UDPAddr{
				IP: net.IPv4(127, 0, 0, 1),
			})
			if err != nil {
				e.t.Fatal(err)
			}

			e.t.Cleanup(func() {
				_ = silent.Close()
			})

			nowhere := &url.URL{
				Scheme: "https",
				Host:   silent.LocalAddr().String(),
			}
			next := e.viaConnectUDP(connectProxy(e.t), nowhere, false, e.altSvcAt(e.relay.Addr().Port()))
			start := time.Now()

			next.onTCP("a request through a CONNECT-UDP proxy that never answers")

			if d, limit := time.Since(start), interopRaceDelay*time.Millisecond+2*time.Second; d > limit {
				e.t.Errorf("a request through a CONNECT-UDP proxy that never answers took %v, over %v", d, limit)
			}
		},
	},
	{
		// The CONNECT-UDP proxy ends the stream under a live HTTP/3
		// connection and refuses new ones: the connection ends with it,
		// and the next request goes on TCP through the http proxy at
		// once, not once the connection idles out.
		name:  "connect-udp-teardown",
		limit: 20 * time.Second,
		run: func(e *interopEnv) {
			if !connectUDPProfile(e.p) {
				e.t.Skip("the profile's HTTP/3 has no datagrams (the connect-udp row checks it stays on TCP)")
			}

			px := newConnectUDPProxy(e, true, "", "")
			next := e.viaConnectUDP(connectProxy(e.t), px.url(nil), false, nil)

			next.warm()
			px.setRefuse(http.StatusNotImplemented)
			px.dropStreams()

			start := time.Now()

			next.onTCP("the request after the CONNECT-UDP stream ended")

			if d := time.Since(start); d > 2*time.Second {
				e.t.Errorf("the request after the CONNECT-UDP stream ended took %v", d)
			}
		},
	},
}
