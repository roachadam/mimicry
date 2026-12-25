package e2e

import (
	"bytes"
	"crypto/tls"
	"net/http"
	"slices"
	"time"

	"github.com/quic-go/quic-go"

	"github.com/roachadam/mimicry"
	"github.com/roachadam/mimicry/profile"
)

var interopCases = []interopCase{
	{
		name:  "handshake",
		limit: 15 * time.Second,
		run: func(e *interopEnv) {
			info := e.warm()
			if info.Cipher != tls.TLS_AES_128_GCM_SHA256 {
				e.t.Errorf("cipher suite %#04x, want TLS_AES_128_GCM_SHA256", info.Cipher)
			}

			e.download(64*kib, 1)
		},
	},
	{
		// A browser's tabs share what servers advertised, and a browser
		// keeps it across restarts: a new Transport sharing the cache, or
		// loading a saved one, knows the origin's HTTP/3 before any
		// response (?noalt: none carries Alt-Svc). Chrome and Safari send
		// its first request over QUIC, opening no TCP connection; Firefox
		// sends it on TCP and validates QUIC beside it, which takes the
		// requests after.
		name:  "shared-altsvc-cache",
		limit: 20 * time.Second,
		config: func(cfg *mimicry.Config) {
			cfg.AltSvc = mimicry.NewAltSvcCache()
		},
		run: func(e *interopEnv) {
			e.warm()

			var saved bytes.Buffer
			if err := e.cfg.AltSvc.WriteJSON(&saved); err != nil {
				e.t.Fatal(err)
			}

			loaded := mimicry.NewAltSvcCache()
			if err := loaded.ReadJSON(&saved); err != nil {
				e.t.Fatal(err)
			}

			for what, cache := range map[string]*mimicry.AltSvcCache{
				"sharing the cache": e.cfg.AltSvc,
				"loading it saved":  loaded,
			} {
				next := e.another(cache)
				tcp := e.tcpConns.Load()

				resp, _, err := next.do(http.MethodGet, "/info?noalt", nil)
				if err != nil {
					e.t.Fatalf("a new Transport %s: %v", what, err)
				}

				if e.p.HTTP3.Discovery.Fallback.Mode == profile.FallbackRace {
					next.h3(resp, "the first request of a new Transport "+what)

					if n := e.tcpConns.Load() - tcp; n != 0 {
						e.t.Errorf("a new Transport %s opened %d TCP connections", what, n)
					}

					continue
				}

				if resp.ProtoMajor == 3 {
					e.t.Errorf("the first request of a new Transport %s went over HTTP/3; Firefox sends it on TCP", what)
				}

				for {
					resp, _, err := next.do(http.MethodGet, "/info?noalt", nil)
					if err != nil {
						e.t.Fatalf("a new Transport %s: %v", what, err)
					}

					if resp.ProtoMajor == 3 {
						break
					}

					select {
					case <-e.ctx.Done():
						e.t.Fatalf("a new Transport %s never moved to HTTP/3", what)
					case <-time.After(20 * time.Millisecond):
					}
				}
			}
		},
	},
	{
		name:  "download-10MB",
		limit: 60 * time.Second,
		run: func(e *interopEnv) {
			e.warm()
			e.download(10*mib, 2)
		},
	},
	{
		name:  "upload-2MB",
		limit: 40 * time.Second,
		run: func(e *interopEnv) {
			e.warm()
			e.upload(2*mib, 3)
		},
	},
	{
		name:  "concurrent-20",
		limit: 30 * time.Second,
		run: func(e *interopEnv) {
			e.warm()
			e.parallel(20, func(i int) error {
				_, _, err := e.tryDownload(256*kib, uint64(100+i), -1, nil)
				return err
			})
		},
	},
	{
		name:  "retry",
		limit: 15 * time.Second,
		server: backendOpts{
			retry: true,
		},
		run: func(e *interopEnv) {
			e.warm()
			e.download(256*kib, 4)

			if n := e.relay.Stats().Retries; n == 0 {
				e.t.Error("the server sent no Retry")
			}
		},
	},
	{
		name:    "resumption",
		limit:   15 * time.Second,
		zeroRTT: true,
		run: func(e *interopEnv) {
			first := e.warm()
			e.newConnection()

			info, _ := e.download(64*kib, 5)
			if !info.Resumed {
				e.t.Error("the second connection did not resume the first's session")
			}

			if info.Conn == first.Conn {
				e.t.Error("the request after CloseIdleConnections went on the first connection")
			}
		},
	},
	{
		name:    "0rtt-accepted",
		limit:   15 * time.Second,
		zeroRTT: true,
		run: func(e *interopEnv) {
			e.warm()
			e.newConnection()

			info, _ := e.download(256*kib, 6)
			// The loopback handshake can finish before a paused client's
			// request goes out (missedEarly): a client that never sends
			// it in 0-RTT fails every time.
			for run := 1; run < edgeRuns && !info.Early; run++ {
				e.t.Logf("run %d: the request came after the handshake; again on a new connection", run)
				e.newConnection()

				info, _ = e.download(256*kib, 6)
			}

			if !info.Used0RTT || !info.Early {
				e.t.Errorf("the request on the resumed connection was not sent in 0-RTT (accepted %t, arrived in 0-RTT packets %t)", info.Used0RTT, info.Early)
			}

			e.upload(256*kib, 7)
			// Requests that find the connection while its handshake is
			// still in progress, from goroutines of their own.
			e.newConnection()
			e.parallel(8, func(i int) error {
				_, _, err := e.tryDownload(16*kib, uint64(400+i), -1, nil)
				return err
			})
		},
	},
	{
		// A browser offers early_data only with a ticket that allows
		// 0-RTT (max_early_data_size above 0): BoringSSL's
		// should_offer_early_data, NSS's tls13_ClientAllow0Rtt, RFC 8446
		// section 4.2.10. A's tickets allow none; B's, under the same
		// ticket keys, do.
		name:    "0rtt-offer-follows-ticket",
		limit:   15 * time.Second,
		zeroRTT: true,
		server: backendOpts{
			no0RTT: true,
		},
		run: func(e *interopEnv) {
			e.warm()
			e.newConnection()

			info := e.get("/info")
			if !info.Resumed || info.Used0RTT {
				e.t.Fatalf("want A to resume without 0-RTT, got %+v", info)
			}

			without := e.backends[0].lastHello(e.t)

			e.relay.SetTarget(e.backend(backendOpts{
				name: "B",
			}).target)
			e.newConnection()

			// A's ticket resumed at B, which issues one allowing 0-RTT.
			if info := e.get("/info"); info.Backend != "B" || !info.Resumed || info.Used0RTT {
				e.t.Fatalf("want B to resume A's ticket without 0-RTT, got %+v", info)
			}

			if got := e.backends[1].lastHello(e.t); slices.Contains(got, extEarlyData) {
				e.t.Errorf("hello resuming A's ticket at B offers early_data: %v", got)
			}

			e.newConnection()

			info = e.get("/info")
			if info.Backend != "B" || !info.Resumed || !info.Used0RTT {
				e.t.Fatalf("want B to resume with 0-RTT, got %+v", info)
			}

			with := e.backends[1].lastHello(e.t)

			if slices.Contains(without, extEarlyData) || !slices.Contains(without, extPreSharedKey) {
				e.t.Errorf("hello resuming a ticket without 0-RTT: %v, want pre_shared_key and no early_data", without)
			}

			if !slices.Contains(with, extEarlyData) || !slices.Contains(with, extPreSharedKey) {
				e.t.Errorf("hello resuming a ticket allowing 0-RTT: %v, want pre_shared_key and early_data", with)
			}

			// Otherwise the resumed layout: the same order where the
			// profile fixes it.
			rest := slices.DeleteFunc(slices.Clone(with), func(t uint16) bool {
				return t == extEarlyData
			})
			same := slices.Equal(rest, without)

			if e.p.TLS.QUIC.ExtensionOrder == profile.ExtensionOrderShuffled {
				same = sameSet(rest, without)
			}

			if !same {
				e.t.Errorf("hellos differ by more than early_data: %v and %v", without, with)
			}
		},
	},
	{
		name:    "0rtt-rejected",
		limit:   15 * time.Second,
		zeroRTT: true,
		run: func(e *interopEnv) {
			e.warm()
			// The same certificate and ticket keys, without 0-RTT: the
			// session resumes and its early data is rejected.
			e.relay.SetTarget(e.backend(backendOpts{
				name:   "B",
				no0RTT: true,
			}).target)
			e.newConnection()

			info, _ := e.download(256*kib, 8)
			if info.Backend != "B" || !info.Resumed || info.Used0RTT || info.Early {
				e.t.Errorf("want B to resume without 0-RTT, got %+v", info)
			}

			e.upload(256*kib, 9)
		},
	},
	{
		// The server answers the request it received in 0-RTT with 425
		// Too Early (RFC 8470): the client sends it again on the same
		// connection, in 1-RTT, where its profile retries
		// (http3.earlyData.retryTooEarly), and returns the 425
		// otherwise.
		name:    "0rtt-too-early",
		limit:   15 * time.Second,
		zeroRTT: true,
		run: func(e *interopEnv) {
			e.warm()
			e.newConnection()

			b := e.backends[0]

			var (
				conns int64
				resp  *http.Response
				info  connInfo
			)

			// Again on a new connection when the request came after the
			// handshake, as in 0rtt-accepted.
			for run := 1; run <= edgeRuns; run++ {
				if run > 1 {
					e.t.Logf("run %d: the request came after the handshake; again on a new connection", run-1)
					e.newConnection()
				}

				conns = b.conns.Load()

				var err error

				resp, _, err = e.do(http.MethodGet, "/too-early", nil)
				if err != nil {
					e.t.Fatalf("GET /too-early: %v", err)
				}

				info = e.h3(resp, "GET /too-early")

				if b.tooEarly.Load() > 0 {
					break
				}
			}

			if n := b.tooEarly.Load(); n != 1 {
				e.t.Fatalf("the server answered %d requests 425, want the one in 0-RTT (%+v)", n, info)
			}

			if ed := e.p.HTTP3.EarlyData; ed == nil || !ed.RetryTooEarly {
				if resp.StatusCode != http.StatusTooEarly {
					e.t.Errorf("status %d; the profile does not retry, want 425", resp.StatusCode)
				}

				return
			}

			if resp.StatusCode != http.StatusOK || info.Early || !info.Used0RTT {
				e.t.Errorf("want a 200 on the resumed connection, sent again in 1-RTT; got status %d, %+v", resp.StatusCode, info)
			}

			if n := b.conns.Load() - conns; n != 1 {
				e.t.Errorf("%d new connections; the retry belongs on the one that got the 425", n)
			}
		},
	},
	{
		// A stream opened in 0-RTT, on the remembered 16 KB stream
		// window, takes B's larger one when its transport parameters
		// arrive (RFC 9000, section 7.4.1): blocked at 16 KB in 0-RTT
		// packets at most, never in 1-RTT ones.
		name:    "0rtt-window-grows",
		limit:   15 * time.Second,
		zeroRTT: true,
		server: backendOpts{
			streamWindow: 16 * kib,
			connWindow:   64 * kib,
		},
		run: func(e *interopEnv) {
			e.warm()

			b := e.backend(backendOpts{
				name: "B",
			})
			e.relay.SetTarget(b.target)
			e.newConnection()

			info := e.upload(256*kib, 34)
			if info.Backend != "B" || !info.Used0RTT {
				e.t.Errorf("want B to accept 0-RTT, got %+v", info)
			}

			if n := b.streamBlocked.Load(); n != 0 {
				e.t.Errorf("B received %d STREAM_DATA_BLOCKED frames in 1-RTT: the stream kept the remembered window", n)
			}
		},
	},
	{
		// 0-RTT rejected by B, whose windows are smaller than the
		// remembered ones: what the client sends again in 1-RTT keeps
		// to B's (RFC 9001, section 4.6.2), or B closes the connection
		// with FLOW_CONTROL_ERROR.
		name:    "0rtt-rejected-smaller-windows",
		limit:   20 * time.Second,
		zeroRTT: true,
		run: func(e *interopEnv) {
			e.warm()
			e.relay.SetTarget(e.backend(backendOpts{
				name:         "B",
				no0RTT:       true,
				streamWindow: 8 * kib,
				connWindow:   16 * kib,
			}).target)
			e.newConnection()

			info := e.upload(256*kib, 35)
			if info.Backend != "B" || !info.Resumed || info.Used0RTT {
				e.t.Errorf("want B to resume without 0-RTT, got %+v", info)
			}
		},
	},
	{
		// A server speaking v2 only answers every profile's version 1
		// Initial with a Version Negotiation packet (RFC 9000, section
		// 6): the dial fails at once and the requests go over TCP,
		// none waiting for a handshake timeout.
		name:  "version-negotiation",
		limit: 10 * time.Second,
		server: backendOpts{
			versions: []quic.Version{quic.Version2},
		},
		run: func(e *interopEnv) {
			for i := range 6 {
				start := time.Now()

				resp, _, err := e.do(http.MethodGet, "/info", nil)
				if err != nil {
					e.t.Fatalf("request %d: %v", i, err)
				}

				if resp.ProtoMajor == 3 {
					e.t.Fatalf("request %d went over HTTP/3 to a v2-only server", i)
				}

				if d := time.Since(start); d > time.Second {
					e.t.Errorf("request %d took %v: it waited for the QUIC dial", i, d)
				}

				time.Sleep(50 * time.Millisecond)
			}

			if st := e.relay.Stats(); st.Forwarded[1] == 0 {
				e.t.Errorf("the server never answered the client's Initial: %+v", st)
			}
		},
	},
	{
		name:  "chacha20",
		limit: 20 * time.Second,
		server: backendOpts{
			chacha: true,
		},
		run: func(e *interopEnv) {
			info := e.warm()
			if info.Cipher != tls.TLS_CHACHA20_POLY1305_SHA256 {
				e.t.Fatalf("cipher suite %#04x, want TLS_CHACHA20_POLY1305_SHA256", info.Cipher)
			}

			e.download(2*mib, 10)
			e.upload(512*kib, 11)
		},
	},
	{
		name:  "key-update",
		limit: 20 * time.Second,
		run: func(e *interopEnv) {
			e.warm()
			// quic-go updates its keys after 100 packets.
			e.download(2*mib, 12)

			if e.server.keyUpdates.Load() == 0 {
				e.t.Fatal("the server never updated its keys")
			}

			e.download(1*mib, 13)
			e.upload(512*kib, 14)
		},
	},
}
