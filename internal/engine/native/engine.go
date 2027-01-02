// Package native is the pure-Go engine: the one place that assembles the
// request path (pool, dial, handshake, then h1 or h2 by ALPN, or h3 over
// QUIC), routing each request to its pool key and retrying on another
// connection a request nothing of which was sent.
//
// HTTP/2 coalescing (when Config.Coalesce), HTTP/3 discovery and
// fallback, and WebSocket transports follow the profile's connections,
// http3 and websocket sections; see docs/concepts/http3.md,
// docs/concepts/websockets.md and decisions 0023, 0028 and 0037. Plan
// reuses RoundTrip's own steps and changes nothing (decision 0034).
package native

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/jonboulle/clockwork"
	"golang.org/x/net/http/httpguts"

	"github.com/roachadam/mimicry/internal/altsvc"
	"github.com/roachadam/mimicry/internal/dial"
	"github.com/roachadam/mimicry/internal/h1"
	"github.com/roachadam/mimicry/internal/h2"
	"github.com/roachadam/mimicry/internal/handshake"
	"github.com/roachadam/mimicry/internal/headerorder"
	"github.com/roachadam/mimicry/internal/httpsrr"
	"github.com/roachadam/mimicry/internal/pool"
	"github.com/roachadam/mimicry/internal/traffic"
	"github.com/roachadam/mimicry/profile"
)

// idleTimeout is how long an idle connection is kept unless
// Config.IdleConnTimeout says otherwise: HTTP/1.1 since its last response,
// HTTP/2 and HTTP/3 since their last request ended (decisions 0020 and
// 0040). Not measured in any browser. It is also how long the pool keeps
// what it learned about a host with no connections left.
const idleTimeout = 90 * time.Second

// defaultDialTimeout applies when Config.DialTimeout is zero.
const defaultDialTimeout = 30 * time.Second

// maxAttempts bounds how many connections one request tries.
const maxAttempts = 5

// Config configures the engine.
type Config struct {
	// Profile is the browser to imitate. New takes ownership: it must be
	// valid (profile.Parse or Validate) and never changed afterwards.
	Profile *profile.Spec
	RootCAs *x509.CertPool
	// DialTimeout bounds the connect (through a proxy: to the proxy, and the
	// proxy's handshake) and, separately, the TLS handshake, on top of the
	// request context's deadline. Zero means 30 seconds.
	DialTimeout time.Duration
	DialContext func(ctx context.Context, network, addr string) (net.Conn, error)
	// LocalAddrs are the local addresses the engine's sockets bind to
	// (dial.Dialer.LocalAddrs); checked by the caller.
	LocalAddrs []netip.Addr
	// Resolver looks host names up: for dials without DialContext, and to
	// find another host's HTTP/2 connection a request may take
	// (Coalesce, profile.CoalesceOnLookup). Nil uses
	// net.DefaultResolver. A profile with tls.realEch also looks up HTTPS
	// records through it (its Dial, else the system's nameservers);
	// with DialContext set and no Dial, none (startECHLookup).
	Resolver *net.Resolver
	// Proxy picks each request's proxy, as http.Transport's does; nil, or
	// a nil URL, connects directly.
	Proxy func(*http.Request) (*url.URL, error)
	// DisableHTTP3 keeps every request on TCP, whatever the profile's
	// http3 section and servers' Alt-Svc say.
	DisableHTTP3 bool
	// AltSvc keeps the origins' HTTP/3 alternatives, shared with every
	// engine given the same cache; nil gives the engine one of its own.
	AltSvc *altsvc.Cache
	// Tickets keeps the TLS and QUIC session tickets, shared with every
	// engine given the same store; nil gives the engine one of its own. A
	// store belongs to one browser (handshake.Store.Bind): another's is an
	// error. A swept proxy's tickets leave it too (forgetProxy).
	Tickets *handshake.Store
	// BrowserFallback keeps the browser's timing where QUIC fails: requests
	// wait on an unanswered 0-RTT connection until it gives up
	// (ZeroRTTHolds, Fallback.Hold), and on a failed attempt until the race
	// delay. Otherwise they go on TCP once the race delay (or, without
	// one, the first probe timeout) has passed with no answer, and at once
	// when the attempt failed.
	BrowserFallback bool
	// BrowserDialDelay holds a QUIC dial a request waits for back as the
	// browser does (http3.discovery.dialDelayMs, resumedDialDelayMs).
	// Otherwise it starts at once (decision 0050).
	BrowserDialDelay bool
	// Coalesce shares HTTP/2 connections between hosts as the profile says
	// (connections.coalesce). Otherwise each host has its own connection:
	// no lookup for another host's, and no connection opened and declined.
	// The root package decides the default (decision 0037).
	Coalesce bool
	// MaxConnsPerHost is the most HTTP/1.1 connections open at once to one
	// host; zero means the profile's connections.http1PerHost.
	MaxConnsPerHost int
	// IdleConnTimeout is how long an idle connection is kept (HTTP/1.1,
	// HTTP/2, HTTP/3); zero means 90 seconds, negative never closes one
	// for its idleness. Unused proxies' connections close early either
	// way (proxyUse).
	IdleConnTimeout time.Duration
	// MaxIdleProxies, when set, is how many of the most recently used
	// proxies keep their idle connections and their TLS sessions, 407s
	// and HTTP/3 state (forgetProxy), the others losing both as soon as
	// they fall out (proxyUse). Zero means keepProxies for connections
	// and rememberProxies for state, or any proxy used in the last
	// proxyUnused. Negative is an error.
	MaxIdleProxies int
	// HTTP3OverSOCKS5 lets requests through a socks5 or socks5h proxy use
	// HTTP/3, over a SOCKS5 UDP association with the proxy (ListenUDPVia),
	// as they would without the proxy. Otherwise, and through any other
	// proxy, they stay on TCP (browsers never use HTTP/3 through a proxy).
	HTTP3OverSOCKS5 bool
	// ConnectUDPProxy, when set, gives the CONNECT-UDP proxy (an https URL
	// reached over HTTP/3, RFC 9298) through which requests through an
	// http or https proxy use HTTP/3 (listenConnectUDP); a nil URL keeps
	// that proxy's requests on TCP, as without it.
	ConnectUDPProxy func(proxy *url.URL) (*url.URL, error)
	// HTTP3ReadBufferSize is the receive buffer QUIC sockets ask for: zero
	// asks for dial.DefaultHTTP3ReadBufferSize (Chrome's), negative keeps the
	// OS's default.
	HTTP3ReadBufferSize int
	// HTTP3ACKEvery, when set, is how many ack-eliciting packets a QUIC
	// connection acknowledges at once after the profile's warm-up, in place
	// of the profile's quic.ack.every; at least that, at most maxACKEvery
	// (decision 0043).
	HTTP3ACKEvery int
	// BrowserProxyAuth gives an HTTP proxy the URL's credentials as the
	// profile's browser does: only once the proxy has answered 407
	// (proxy.connectCredentials, forwardCredentials). Otherwise they go
	// from the first CONNECT or forwarded request, placed as the
	// browser places them unasked (decision 0039).
	BrowserProxyAuth bool
	// VerifyConnection, when set, checks a verified connection for host on
	// every TLS and QUIC handshake (resumed ones included) and before a request
	// coalesces onto another host's HTTP/2 connection. An error fails the
	// handshake or keeps the request off that connection.
	VerifyConnection func(host string, cs tls.ConnectionState) error
	// KeyLogWriter, when set, receives every TLS and QUIC handshake's
	// secrets (handshake.Config.KeyLogWriter).
	KeyLogWriter io.Writer
	// ClientCertificate, when set, answers a server's request for a client
	// certificate on a connection to host, TLS and QUIC alike
	// (handshake.Config.ClientCertificate).
	ClientCertificate func(host string, req *tls.CertificateRequestInfo) (*tls.Certificate, error)
	// OnConnect, when set, is told each TCP connect's duration
	// (dial.Dialer.OnConnect), which the rtt client hint estimates from.
	OnConnect func(time.Duration)
	// Traffic, when set, counts the bytes of every socket the engine
	// opens, by protocol and peer (decision 0070).
	Traffic *traffic.Meter
}

// Engine is the pure-Go engine: pooled connections, one dial path, uTLS
// handshakes and HTTP/1.1, HTTP/2 or HTTP/3 as the profile's browser
// chooses. It is safe for concurrent use.
type Engine struct {
	// compiled holds the plan and the HTTP/1.1 writer, shared with every
	// engine holding the same profile.
	*compiled
	profile *profile.Spec
	// quicProfile is what QUIC connections dial with: the profile's QUIC
	// section, or a copy with Config.HTTP3ACKEvery's ACK rate.
	quicProfile *profile.QUIC
	clock       clockwork.Clock
	rootCAs     *x509.CertPool
	keyLog      io.Writer
	clientCert  func(host string, req *tls.CertificateRequestInfo) (*tls.Certificate, error)
	// certRequested holds the host:port addresses whose servers asked
	// for a client certificate, as Chrome's SSLClientAuthCache remembers
	// its answer per host and port (tls.clientAuth.restart).
	certRequested sync.Map
	dialer        *dial.Dialer
	proxy         func(*http.Request) (*url.URL, error)
	// lookup returns a host's addresses, for coalescing on lookup.
	lookup func(ctx context.Context, host string) ([]netip.Addr, error)
	// verify is Config.VerifyConnection.
	verify func(host string, cs tls.ConnectionState) error
	// tickets keeps TLS session tickets when the profile resumes.
	tickets *handshake.Tickets
	// https looks up the HTTPS records whose ECH configs the profile's
	// browser encrypts to (tls.realEch); nil when the profile has none.
	https *httpsrr.Resolver
	// echPlain holds the ticket keys whose next connection goes without
	// real ECH, after one made with retry configs (tls.realEch.retryPlain).
	echPlain sync.Map
	pool     *pool.Pool[*shared, *h1.Conn]
	// proxyConns are the HTTP/2 connections to https proxies, each
	// carrying its proxy's tunnels as streams (proxyKey). Connections to
	// a proxy that picked HTTP/1.1 are their tunnels, never pooled here.
	proxyConns *pool.Pool[*proxyConn, noExclusive]
	// quic is the engine's HTTP/3; nil when the profile has none (or
	// Config.DisableHTTP3).
	quic *quicState
	// browserFallback is Config.BrowserFallback.
	browserFallback bool
	// browserDialDelay is Config.BrowserDialDelay.
	browserDialDelay bool
	// coalesce is the profile's connections.coalesce with Config.Coalesce,
	// else empty: never.
	coalesce profile.Coalescing
	// h3SOCKS5 is Config.HTTP3OverSOCKS5.
	h3SOCKS5 bool
	// connectUDP is Config.ConnectUDPProxy; connectUDPOK: the profile's
	// QUIC and HTTP/3 carry datagrams (connectUDPCapable).
	connectUDP   func(*url.URL) (*url.URL, error)
	connectUDPOK bool
	// expireGoAway: an idle HTTP/2 connection expires with GOAWAY, as
	// the profile's browser lets one go (http3.discovery.goawayTcp:
	// Firefox); otherwise with the close alone.
	expireGoAway bool
	// proxies are the proxies requests went through, for closing the
	// connections of those no longer used (proxies.go).
	proxies proxyUse
	// traffic is Config.Traffic; nil counts nothing.
	traffic *traffic.Meter
}

// New builds an engine for cfg.Profile, which it takes ownership of: the
// profile must not change afterwards, and engines given the same profile
// share what they compile from it.
func New(cfg Config) (*Engine, error) {
	return newEngine(cfg, clockwork.NewRealClock(), nil)
}

// newEngine is New with the clock and a hook for tests (pool.Config.OnWait).
func newEngine(cfg Config, clock clockwork.Clock, onWait func(string)) (*Engine, error) {
	p := cfg.Profile
	if p == nil {
		return nil, errors.New("mimicry: Config.Profile is required")
	}

	if p.Connections == nil {
		return nil, errors.New("mimicry: the profile has no connections section")
	}

	perHost := cfg.MaxConnsPerHost
	if perHost < 0 {
		return nil, fmt.Errorf("mimicry: Config.MaxConnsPerHost %d is negative", perHost)
	}

	if perHost == 0 {
		perHost = p.Connections.HTTP1PerHost
	}

	quicProfile, err := ackOverride(p.QUIC, cfg.HTTP3ACKEvery)
	if err != nil {
		return nil, err
	}

	var coalesce profile.Coalescing
	if cfg.Coalesce {
		coalesce = p.Connections.Coalesce
	}

	timeout := cfg.DialTimeout
	if timeout == 0 {
		timeout = defaultDialTimeout
	}

	idle := cfg.IdleConnTimeout
	if idle == 0 {
		idle = idleTimeout
	}

	if cfg.MaxIdleProxies < 0 {
		return nil, fmt.Errorf("mimicry: Config.MaxIdleProxies %d is negative", cfg.MaxIdleProxies)
	}

	// Before anything else is built: a store of another browser's tickets
	// fails NewTransport.
	if cfg.Tickets != nil {
		if err := cfg.Tickets.Bind(p.Browser); err != nil {
			return nil, fmt.Errorf("mimicry: Config.Tickets: %w", err)
		}
	}

	keep, remember, grace := keepProxies, rememberProxies, proxyUnused
	if cfg.MaxIdleProxies > 0 {
		keep, remember, grace = cfg.MaxIdleProxies, cfg.MaxIdleProxies, 0
	}

	c := compile(p)
	plan := c.plan
	e := &Engine{
		compiled:    c,
		profile:     p,
		quicProfile: quicProfile,
		clock:       clock,
		rootCAs:     cfg.RootCAs,
		keyLog:      cfg.KeyLogWriter,
		clientCert:  cfg.ClientCertificate,
		traffic:     cfg.Traffic,
		dialer: &dial.Dialer{
			Traffic:             cfg.Traffic,
			Timeout:             timeout,
			DialContext:         cfg.DialContext,
			Resolver:            cfg.Resolver,
			Proxy:               p.Proxy,
			UserAgent:           userAgent(p),
			BrowserAuth:         cfg.BrowserProxyAuth,
			HTTP3ReadBufferSize: cfg.HTTP3ReadBufferSize,
			LocalAddrs:          cfg.LocalAddrs,
			OnConnect:           cfg.OnConnect,
		},
		proxy:            cfg.Proxy,
		lookup:           lookupFunc(cfg.Resolver),
		verify:           cfg.VerifyConnection,
		browserFallback:  cfg.BrowserFallback,
		browserDialDelay: cfg.BrowserDialDelay,
		coalesce:         coalesce,
		h3SOCKS5:         cfg.HTTP3OverSOCKS5,
		connectUDP:       cfg.ConnectUDPProxy,
		connectUDPOK:     connectUDPCapable(p),
		expireGoAway:     p.HTTP3 != nil && p.HTTP3.Discovery.GoAwayTCP,
		proxies: proxyUse{
			keep:     keep,
			remember: remember,
			grace:    grace,
			byURL:    map[string]*proxyKeys{},
		},
		pool: pool.New[*shared, *h1.Conn](pool.Config{
			Clock:        clock,
			IdleTimeout:  idle,
			KeyTimeout:   idleTimeout,
			MaxExclusive: perHost,
			OnWait:       onWait,
		}),
		proxyConns: pool.New[*proxyConn, noExclusive](pool.Config{
			Clock:       clock,
			IdleTimeout: idle,
			KeyTimeout:  idleTimeout,
		}),
	}

	e.dialer.ProxyTLS = e.proxyHandshake

	store := cfg.Tickets
	if store == nil {
		store = handshake.NewStore()
	}

	if plan.Resumes() {
		e.tickets = store.Tickets(p.TLS.Resumption.TLS12, clock)
	}

	// A DialContext the lookups would bypass, with no Resolver.Dial to
	// send them its way, means no lookups: the GREASE extension, as
	// through a proxy.
	lookups := cfg.DialContext == nil || cfg.Resolver != nil && cfg.Resolver.Dial != nil

	if plan.RealECH() != nil && lookups {
		e.https = httpsrr.New(httpsrr.Config{
			Resolver: cfg.Resolver,
			Clock:    clock,
			Traffic:  cfg.Traffic,
		})
	}

	if p.HTTP3 != nil && p.QUIC != nil && !cfg.DisableHTTP3 {
		alts := cfg.AltSvc
		if alts == nil {
			alts = altsvc.New(clock)
		}

		e.quic = &quicState{
			origins:       map[string]*origin{},
			originSweepAt: maxOrigins,
			alts:          alts,
			pool: pool.New[*quicConn, noExclusive](pool.Config{
				Clock:       clock,
				IdleTimeout: idle,
				KeyTimeout:  idleTimeout,
			}),
			// QUIC sessions are TLS 1.3 only.
			tickets: store.Tickets("", clock),
		}
	}

	return e, nil
}

// Errors of an attempt that may be tried again on another connection.
var (
	// errNotSent: nothing of the request was sent, so it goes again as it
	// is, whatever its method and body.
	errNotSent = errors.New("request not sent")
	// errRetry: the request may have been sent in part on a connection the
	// server had closed; it goes again only with a fresh body.
	errRetry = errors.New("request failed on a reused connection")
)

// RoundTrip sends req on a pooled or new connection. It closes req.Body,
// on errors too.
func (e *Engine) RoundTrip(req *http.Request) (resp *http.Response, err error) {
	// Every copy of req sent below keeps its context.
	ctx := req.Context()
	defer func() {
		// req is the request last sent, or about to be: its body is the
		// one not closed yet.
		if err != nil && req.Body != nil {
			_ = req.Body.Close()
		}
	}()

	r, err := e.begin(req)
	if err != nil {
		return nil, err
	}

	// Before the proxy's 407 state is read: the sweep forgets no proxy
	// with a request in flight.
	e.usedProxy(r)
	defer e.doneProxy(r)

	req, unasked := e.withUnasked(req, r)

	answered := false
	for attempt := 1; ; attempt++ {
		resp, err := e.try(ctx, req, r)
		if err == nil && r.forward && !answered && unasked == "" && resp.StatusCode == http.StatusProxyAuthRequired && e.dialer.Challenged(r.proxy, resp.Header) {
			// As browsers do, answer the proxy's challenge once, on the
			// same connection: read to the end, it goes back to the pool
			// for the resent request to take.
			answered = true
			_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<20))
			_ = resp.Body.Close()

			if req, err = fresh(req); err != nil {
				return nil, err
			}

			req = withProxyAuth(context.WithValue(ctx, h1.ChallengeAnswered{}, true), req, dial.Credentials(r.proxy))

			continue
		}

		notSent := errors.Is(err, errNotSent)
		if !notSent && !errors.Is(err, errRetry) {
			if err == nil && r.forward && resp.StatusCode == http.StatusProxyAuthRequired {
				// The browser's credentials are spent (or it has none
				// to give): the proxy refused the request, which never
				// reached the server.
				_ = resp.Body.Close()

				return nil, &dial.ProxyError{
					Proxy:      r.proxy,
					StatusCode: resp.StatusCode,
					Header:     resp.Header,
					Err:        fmt.Errorf("answered %s with %s", req.Method, resp.Status),
				}
			}

			return resp, err
		}

		if errors.Is(err, errTCPOnly) {
			r.tcpOnly = true
		}

		if attempt == maxAttempts {
			return nil, fmt.Errorf("mimicry: no usable connection after %d attempts: %w", attempt, err)
		}

		if err := ctx.Err(); err != nil {
			return nil, err
		}

		if notSent {
			continue
		}

		// The failed attempt may have consumed the body: send a fresh copy.
		next, err := fresh(req)
		if err != nil {
			return nil, err
		}

		req = next
	}
}

// begin checks req's URL and picks its route. RoundTrip and Plan both
// start here, then add the proxy's credentials with withUnasked.
func (e *Engine) begin(req *http.Request) (route, error) {
	switch {
	case req.URL == nil || req.URL.Host == "":
		return route{}, errors.New("mimicry: request has no host")
	case req.URL.Scheme != "https" && req.URL.Scheme != "http":
		return route{}, fmt.Errorf("mimicry: unsupported scheme %q", req.URL.Scheme)
	case !httpguts.ValidHostHeader(req.URL.Host):
		return route{}, fmt.Errorf("mimicry: invalid host %q", req.URL.Host)
	}

	return e.route(req)
}

// withUnasked returns req as the connection writes it on r, with any proxy
// credentials the browser sends unasked, and those credentials.
func (e *Engine) withUnasked(req *http.Request, r route) (*http.Request, string) {
	if !r.forward {
		return req, ""
	}

	unasked := e.dialer.ForwardAuthorization(r.proxy)
	if unasked != "" {
		req = withProxyAuth(req.Context(), req, unasked)
	}

	return req, unasked
}

// tcpRefusal is the error of a request on TCP that its plan says was
// measured over HTTP/3 only, or nil.
func (e *Engine) tcpRefusal(ctx context.Context) error {
	if plan := headerorder.PlanFrom(ctx); plan != nil && plan.HTTP3Only {
		return fmt.Errorf("%w: profile %s measured this request over HTTP/3 only, and it would go on TCP", headerorder.ErrNotMeasured, e.profile.Name)
	}

	return nil
}

// fresh returns req ready to send again: with a new copy of its body, on a
// clone so the caller's request is not modified.
func fresh(req *http.Request) (*http.Request, error) {
	if req.Body == nil || req.Body == http.NoBody {
		return req, nil
	}

	if req.GetBody == nil {
		return nil, errors.New("mimicry: the request must be sent again and its body cannot be resent")
	}

	body, err := req.GetBody()
	if err != nil {
		return nil, err
	}

	req = req.Clone(req.Context())
	req.Body = body

	return req, nil
}

// withProxyAuth returns a clone of req, on ctx, carrying
// Proxy-Authorization, which the HTTP/1.1 writer places as the profile
// says.
func withProxyAuth(ctx context.Context, req *http.Request, auth string) *http.Request {
	req = req.Clone(ctx)
	req.Header.Set("Proxy-Authorization", auth)

	return req
}

// route is how a request reaches its server: the connection pool it
// belongs to, and the proxy it goes through.
type route struct {
	// key is the pool: scheme, host and port, partition, and proxy.
	key string
	// alt is the origin's key in the Alt-Svc cache: key without the
	// proxy. An origin advertises the same alternative whichever way it
	// is reached, and a proxy URL (its credentials) must never go in a
	// cache that is saved.
	alt string
	// addr is the server's host and port; host is the host alone.
	addr string
	host string
	// group is what another host's HTTP/2 connection must share for
	// coalescing. Zero when the request never coalesces: plain HTTP,
	// through a proxy, or a host ending in a dot whose browser sends no
	// SNI for it (tls.trailingDotSni omit).
	group group
	// proxy is nil for a direct connection; via is its URL as the key
	// names it.
	proxy *url.URL
	via   string
	// proxyKey, through an https proxy, is the key of the connections to
	// the proxy itself (proxyKey); empty otherwise.
	proxyKey string
	// udp, through an http or https proxy, is the CONNECT-UDP proxy that
	// carries its HTTP/3 (Config.ConnectUDPProxy); nil: none.
	udp *url.URL
	// forward sends plain-HTTP requests to an HTTP proxy whole, instead of
	// through a tunnel.
	forward bool
	// tcpOnly: the request's QUIC connection died with it pending, and it
	// goes again on TCP whatever HTTP/3 says (Fallback.PendingTCP).
	tcpOnly bool
	// omitSNI: the host ends in a dot and the profile's browser sends no
	// server_name for it (tls.trailingDotSni omit); otherwise the name
	// goes out with its dot.
	omitSNI bool
}

// group is what an https request shares with the HTTP/2 connections it
// may coalesce onto: port and partition.
type group struct {
	port      string
	partition string
}

// route picks req's proxy and pool. Connections and TLS sessions are
// never shared between proxies, or with direct connections.
func (e *Engine) route(req *http.Request) (route, error) {
	host, port := req.URL.Hostname(), req.URL.Port()
	if port == "" {
		port = "443"
		if req.URL.Scheme == "http" {
			port = "80"
		}
	}

	partition := pool.Partition(req.Context())
	key, addr := poolKey(req.URL.Scheme, host, port, partition)
	r := route{
		key:  key,
		alt:  key,
		addr: addr,
		host: host,
	}

	if req.URL.Scheme == "https" {
		r.group = group{
			port:      port,
			partition: partition,
		}

		omit, err := e.omitSNI(host)
		if err != nil {
			return r, err
		}

		if omit {
			// Safari opened a connection of its own with no server_name
			// for www.urls.test., fetched and navigated to, beside its
			// www.urls.test one (urls capture, h-dotpool): it never
			// coalesces.
			r.omitSNI, r.group = true, group{}
		}
	}

	if e.proxy == nil {
		return r, nil
	}

	p, err := e.proxy(req)
	if err != nil || p == nil {
		return r, err
	}

	if err := e.dialer.CheckProxy(p); err != nil {
		return r, err
	}

	tunnels := p.Scheme == dial.SchemeHTTP || p.Scheme == dial.SchemeHTTPS

	switch px := e.profile.Proxy; {
	case px == nil:
		return r, fmt.Errorf("%w: profile %s does not describe how its browser talks to proxies (proxy)", headerorder.ErrNotMeasured, e.profile.Name)
	case (p.Scheme == dial.SchemeSOCKS5 || p.Scheme == dial.SchemeSOCKS5H) && px.SOCKS5 == nil:
		return r, fmt.Errorf("%w: profile %s does not describe its browser's SOCKS5 handshake (proxy.socks5)", headerorder.ErrNotMeasured, e.profile.Name)
	case (p.Scheme == dial.SchemeSOCKS4 || p.Scheme == dial.SchemeSOCKS4A) && px.SOCKS4 == nil:
		return r, fmt.Errorf("%w: profile %s does not describe its browser's SOCKS4 request (proxy.socks4)", headerorder.ErrNotMeasured, e.profile.Name)
	case p.Scheme == dial.SchemeSOCKS4A && !px.SOCKS4.Hostname:
		return r, fmt.Errorf("%w: profile %s's browser sends no host name to a SOCKS4 proxy (proxy.socks4.hostname; Chrome has no SOCKS4A): use socks4://", headerorder.ErrNotMeasured, e.profile.Name)
	case p.Scheme == dial.SchemeSOCKS4 && px.SOCKS4.HostnameOnly:
		return r, fmt.Errorf("%w: profile %s's browser never looks a host up for a SOCKS4 proxy, it sends the host name (proxy.socks4.hostnameOnly; Safari): use socks4a://", headerorder.ErrNotMeasured, e.profile.Name)
	case p.Scheme == dial.SchemeHTTPS && px.HTTPS == nil:
		return r, fmt.Errorf("%w: profile %s does not describe how its browser talks to an https:// proxy (proxy.https)", headerorder.ErrNotMeasured, e.profile.Name)
	case p.Scheme == dial.SchemeHTTPS && req.URL.Scheme == "http":
		return r, fmt.Errorf("%w: no browser was measured sending a plain-HTTP request or ws:// socket through an https:// proxy", headerorder.ErrNotMeasured)
	case tunnels && p.User != nil && (px.ConnectAuth == nil || p.Scheme == dial.SchemeHTTPS && px.HTTPS.ConnectAuth == nil):
		return r, fmt.Errorf("%w: profile %s does not describe how its browser gives a proxy credentials (proxy.connectAuth, proxy.https.connectAuth)", headerorder.ErrNotMeasured, e.profile.Name)
	case tunnels && p.User != nil && e.dialer.BrowserAuth && px.ConnectCredentials == "":
		return r, fmt.Errorf("%w: profile %s does not describe how its browser answers a proxy's 407 (proxy.connectCredentials), which BrowserProxyAuth follows", headerorder.ErrNotMeasured, e.profile.Name)
	}

	r.proxy = p
	r.forward = p.Scheme == dial.SchemeHTTP && req.URL.Scheme == "http"

	r.via = p.String()
	if p.Scheme == dial.SchemeHTTPS {
		r.proxyKey = proxyKey(r.via)
	}

	r.key += " via " + r.via
	// Coalescing through a proxy was never captured; the proxy resolves
	// names, so the address condition cannot be checked either.
	r.group = group{}

	if tunnels && req.URL.Scheme == "https" && e.connectUDP != nil && e.quic != nil {
		u, err := e.connectUDP(p)
		if err != nil {
			return r, fmt.Errorf("mimicry: Config.ConnectUDPProxy: %w", err)
		}

		if u != nil && (u.Scheme != dial.SchemeHTTPS || u.Hostname() == "") {
			return r, fmt.Errorf("mimicry: Config.ConnectUDPProxy gave %q: a CONNECT-UDP proxy is an https:// URL with a host", u.Redacted())
		}

		r.udp = u
	}

	return r, nil
}

// poolKey is a direct request's pool key, "scheme://host:port", then a
// space and the partition if any, and addr, the host:port in it as
// net.JoinHostPort writes it: one string for both, built every request.
func poolKey(scheme, host, port, partition string) (key, addr string) {
	if strings.Contains(host, ":") {
		host = "[" + host + "]"
	}

	if partition == "" {
		key = scheme + "://" + host + ":" + port
	} else {
		key = scheme + "://" + host + ":" + port + " " + partition
	}

	start := len(scheme) + len("://")

	return key, key[start : start+len(host)+len(":")+len(port)]
}

// omitSNI reports whether a TLS connection to host sends no server_name:
// host ends in a dot, and the profile's browser sends none for such a host
// (tls.trailingDotSni omit; keep sends the name with its dot). Not
// measured, such a host is an error.
func (e *Engine) omitSNI(host string) (bool, error) {
	if !strings.HasSuffix(host, ".") {
		return false, nil
	}

	switch e.profile.TLS.TrailingDotSNI {
	case "":
		return false, fmt.Errorf("%w: profile %s does not describe the server_name its browser sends for a host ending in a dot (tls.trailingDotSni): %s", headerorder.ErrNotMeasured, e.profile.Name, host)
	case profile.TrailingDotOmit:
		return true, nil
	}

	return false, nil
}

// userAgent is the profile's User-Agent value.
func userAgent(p *profile.Spec) string {
	for _, h := range p.Headers {
		if h.Name == "user-agent" {
			return h.Value
		}
	}

	return ""
}

// try sends req once, over HTTP/3, the route's pooled or coalesced
// connection or a new one, and learns the response's Alt-Svc.
func (e *Engine) try(ctx context.Context, req *http.Request, r route) (*http.Response, error) {
	resp, err := e.tryOnce(ctx, req, r)
	if err == nil && e.quic != nil {
		e.learnAltSvc(req, r, resp)
	}

	return resp, err
}

func (e *Engine) tryOnce(ctx context.Context, req *http.Request, r route) (*http.Response, error) {
	resp, handled, race, err := e.tryH3(ctx, req, r)
	if handled {
		return resp, err
	}

	if race != nil {
		// The QUIC attempt racing this request starts no earlier than
		// its response on TCP.
		defer close(race)
	}

	if err := e.tcpRefusal(ctx); err != nil {
		return nil, err
	}

	got, err := e.pool.Get(ctx, r.key)
	if err != nil {
		return nil, err
	}

	switch got.Found {
	case pool.FoundShared:
		return e.roundTripH2(r.key, got.Shared, req)
	case pool.FoundExclusive:
		resp, err := got.Exclusive.RoundTrip(req)
		if err != nil && replayable(req) && ctx.Err() == nil {
			// The server may have closed the idle connection as the
			// request went out: try a new one.
			return nil, fmt.Errorf("%w: %w", errRetry, err)
		}

		return resp, err

	case pool.FoundDial:
		// Dialed below.
	}

	d := got.Dial
	if d.MayShare() && e.coalesce == profile.CoalesceOnLookup {
		if c := e.coalesceOnLookup(ctx, r); c != nil {
			return e.roundTripH2(r.key, d.Adopt(c), req)
		}
	}

	conn, proto, err := e.dial(ctx, req, r)
	if err != nil {
		d.Fail(err)

		return nil, err
	}

	if proto != "h2" {
		d.Exclusive()

		return e.pooled(r.key, e.newH1(conn, r)).RoundTrip(req)
	}

	if e.coalesce == profile.CoalesceOnConnect {
		if c := e.coalesceOnConnect(r, conn); c != nil {
			// The browser opens the connection, then lets it go.
			_ = h2.Decline(conn, e.profile)
			return e.roundTripH2(r.key, d.Adopt(c), req)
		}
	}

	hc, err := h2.New(conn, e.profile, e.clock)
	if err != nil {
		_ = conn.Close()

		d.Fail(err)

		return nil, err
	}

	c := newShared(hc, conn, r, e.expireGoAway)
	s := d.Shared(c)

	if s != c {
		return e.roundTripH2(r.key, s, req)
	}

	defer close(c.sent)

	e.goAwayIfReplaced(req, r, c)

	return e.roundTripH2(r.key, c, req)
}

// roundTripH2 sends req on c. A request c did not send (it is going away
// or failed) goes to another connection, and c leaves the pool, finishing
// what it has in flight. A refused stream (h2.ErrStreamRefused) is resent
// on c, which stays pooled, until the profile's RefusedStreamSends are
// spent; the last refusal fails the request.
func (e *Engine) roundTripH2(key string, c *shared, req *http.Request) (*http.Response, error) {
	for sends := uint32(1); ; sends++ {
		resp, err := c.RoundTrip(req)
		if errors.Is(err, h2.ErrConnUnusable) {
			e.pool.RemoveShared(key, c)

			return nil, fmt.Errorf("%w: %w", errNotSent, err)
		}

		// c left the body unread: resend it. A cancelled context stops
		// the resend at c's new stream; with the last refusal, RoundTrip
		// closes the body as on every error.
		if errors.Is(err, h2.ErrStreamRefused) && sends < e.profile.HTTP2.RefusedStreamSends {
			continue
		}

		if err == nil {
			resp.TLS = c.tls
		}

		return resp, err
	}
}

// newH1 wraps conn, which carries HTTP/1.1, for the route's requests.
func (e *Engine) newH1(conn net.Conn, r route) *h1.Conn {
	c := h1.New(conn, e.h1)
	c.SetTLS(handshake.ConnState(conn))

	if r.forward {
		c.Forward(e.profile.Proxy)
	}

	return c
}

// verifyFor is the handshake's VerifyConnection for a connection to host,
// or nil. The state's ServerName is host, as in verifyShared: a handshake
// that omits SNI (tls.trailingDotSni omit) reports none, and a callback
// checking the certificate against ServerName would check nothing.
func (e *Engine) verifyFor(host string) func(tls.ConnectionState) error {
	if e.verify == nil {
		return nil
	}

	return func(cs tls.ConnectionState) error {
		cs.ServerName = host

		return e.verify(host, cs)
	}
}

// clientCertFor is the handshake's ClientCertificate for a connection to
// host, or nil.
func (e *Engine) clientCertFor(host string) func(*tls.CertificateRequestInfo) (*tls.Certificate, error) {
	if e.clientCert == nil {
		return nil
	}

	return func(req *tls.CertificateRequestInfo) (*tls.Certificate, error) {
		return e.clientCert(host, req)
	}
}

// firstRequestFor is the handshake's FirstRequest for a connection to
// addr (host:port), or nil without Config.ClientCertificate: true once,
// for the first CertificateRequest from addr.
func (e *Engine) firstRequestFor(addr string) func() bool {
	if e.clientCert == nil {
		return nil
	}

	return func() bool {
		_, met := e.certRequested.LoadOrStore(addr, struct{}{})
		return !met
	}
}

// dial connects, through the route's proxy if it has one, and, for https,
// performs the profile's TLS handshake, bounded by the dial timeout. It
// returns the negotiated protocol ("h2", or HTTP/1.1 otherwise). A
// connection the browser drops at its host's first CertificateRequest
// (handshake.ErrRestart) is made again, as Chrome sends the request again
// once it has chosen a certificate. Its sockets count as the negotiated
// protocol (Config.Traffic).
func (e *Engine) dial(ctx context.Context, req *http.Request, r route) (net.Conn, string, error) {
	ctx, tag := e.trafficTag(ctx, traffic.Other, r.host, r.proxy)

	conn, proto, err := e.dialOnce(ctx, req, r)
	if errors.Is(err, handshake.ErrRestart) {
		conn, proto, err = e.dialOnce(ctx, req, r)
	}

	if err == nil {
		tag.SetProtocol(alpnProtocol(proto))
	}

	return conn, proto, err
}

func (e *Engine) dialOnce(ctx context.Context, req *http.Request, r route) (net.Conn, string, error) {
	// A dial that fails ends the lookup with it, rather than leaving it
	// waiting until the request context ends or the HTTPS query times out
	// (5 s by default); one that succeeds waits for the lookup's result
	// first.
	lctx, cancelLookup := context.WithCancel(ctx)
	defer cancelLookup()

	lookup := e.startECHLookup(lctx, req, r)

	conn, err := e.dialRoute(ctx, r)
	if err != nil {
		return nil, "", err
	}

	if req.URL.Scheme == "http" {
		return conn, "http/1.1", nil
	}

	ech, err := lookup.wait(ctx)
	if err != nil {
		_ = conn.Close()
		return nil, "", err
	}

	cfg := e.handshakeConfig(req, r)
	hello := e.plan.Hello()

	if e.resumes(r) {
		// Tickets are kept per connection pool, partition and proxy
		// included: a browser's credential-less connections do not resume
		// its others'.
		cfg.Tickets, cfg.TicketKey = e.tickets, ticketKey(r.key)
		if cfg.Ticket = e.tickets.Take(cfg.TicketKey); cfg.Ticket != nil && cfg.Ticket.TLS13() {
			// A TLS 1.2 ticket goes in the full hello's session_ticket.
			hello = e.plan.ResumedHello()
		}
	}

	if ech != nil && e.plan.RealECH().RetryPlain {
		if _, plain := e.echPlain.LoadAndDelete(ticketKey(r.key)); plain {
			// The connection after one made with retry configs: the
			// usual hello, offering that connection's session
			// (tls.realEch.retryPlain).
			ech = nil
		}
	}

	cfg.ECH = ech
	hello = e.echHello(hello, ech)

	hctx, cancel := context.WithTimeout(ctx, e.dialer.Timeout)

	defer cancel()

	c, proto, err := handshake.Client(hctx, conn, hello, cfg)
	if rejected, ok := errors.AsType[*handshake.ECHRejectedError](err); ok {
		return e.echRetry(ctx, req, r, rejected)
	}

	return c, proto, err
}

// dialRoute connects on route r: directly, to its forward proxy, or
// through its tunnel.
func (e *Engine) dialRoute(ctx context.Context, r route) (net.Conn, error) {
	switch {
	case r.proxy == nil:
		return e.dialer.Dial(ctx, r.addr)
	case r.forward:
		return e.dialer.DialProxy(ctx, r.proxy)
	default:
		return e.dialTunnel(ctx, r)
	}
}

// handshakeConfig is the TLS handshake's configuration for req on route
// r, without tickets or ECH.
func (e *Engine) handshakeConfig(req *http.Request, r route) handshake.Config {
	return handshake.Config{
		ServerName:        req.URL.Hostname(),
		OmitSNI:           r.omitSNI,
		RootCAs:           e.rootCAs,
		VerifyConnection:  e.verifyFor(req.URL.Hostname()),
		KeyLogWriter:      e.keyLog,
		ClientCertificate: e.clientCertFor(req.URL.Hostname()),
		ClientAuth:        e.profile.TLS.ClientAuth,
		FirstRequest:      e.firstRequestFor(r.addr),
	}
}

// echRetry connects again after the server rejected ECH, as the profile's
// browser does (profile.RealECH): once, with the server's retry configs,
// or with the usual hello when it sent none; either way a full handshake
// without the extensions the browser leaves out then
// (tls.realEch.retryDrop). A second rejection fails the request.
func (e *Engine) echRetry(ctx context.Context, req *http.Request, r route, rejected *handshake.ECHRejectedError) (net.Conn, string, error) {
	var config *handshake.ECHConfig

	if len(rejected.RetryConfigs) > 0 {
		var err error
		if config, err = e.selectECH(req.URL.Hostname(), rejected.RetryConfigs); err != nil {
			return nil, "", err
		}
	}

	conn, err := e.dialRoute(ctx, r)
	if err != nil {
		return nil, "", err
	}

	// A session from this connection is kept only where the browser
	// offers it later (tls.realEch.retryResume, retryPlain): Chrome and
	// Firefox over DoH do, Firefox over the system's resolver keeps none.
	ech := e.plan.RealECH()
	cfg := e.handshakeConfig(req, r)

	if e.resumes(r) && (ech.RetryResume || ech.RetryPlain) {
		cfg.Tickets, cfg.TicketKey = e.tickets, ticketKey(r.key)
	}

	cfg.ECH = config

	hello := e.echHello(e.plan.RetryHello(e.plan.Hello()), config)

	hctx, cancel := context.WithTimeout(ctx, e.dialer.Timeout)

	defer cancel()

	c, proto, err := handshake.Client(hctx, conn, hello, cfg)
	if _, again := errors.AsType[*handshake.ECHRejectedError](err); again {
		return nil, "", fmt.Errorf("mimicry: %s rejected ECH again, with the retry configs it sent: %w", req.URL.Hostname(), err)
	}

	if err == nil && config != nil && ech.RetryPlain {
		e.echPlain.Store(ticketKey(r.key), struct{}{})
	}

	return c, proto, err
}

// resumes reports whether TLS connections on route r resume sessions:
// the profile resumes some (TLS.Resumption), and none through a CONNECT
// tunnel (an http or https proxy's) where Proxy.ConnectNoResume says so.
func (e *Engine) resumes(r route) bool {
	if e.tickets == nil {
		return false
	}

	connect := r.proxy != nil && (r.proxy.Scheme == dial.SchemeHTTP || r.proxy.Scheme == dial.SchemeHTTPS)

	return !connect || !e.profile.Proxy.ConnectNoResume
}

// pooled makes c, which a dial for key made, go back to key's pool as each
// of its responses ends.
func (e *Engine) pooled(key string, c *h1.Conn) *h1.Conn {
	c.SetDone(func(reusable bool) {
		e.pool.Release(key, c, reusable)
	})

	return c
}

// Handshake connects to rawURL's host as a request would, with the
// profile's TLS hello, and returns the verified TLS state. It sends no
// request and closes the connection.
func (e *Engine) Handshake(ctx context.Context, rawURL string) (*tls.ConnectionState, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}

	if req.URL.Scheme != "https" || req.URL.Host == "" {
		return nil, fmt.Errorf("mimicry: %q is not an https URL", rawURL)
	}

	r, err := e.route(req)
	if err != nil {
		return nil, err
	}

	conn, _, err := e.dial(ctx, req, r)
	if err != nil {
		return nil, err
	}

	defer func() {
		_ = conn.Close()
	}()

	return handshake.ConnState(conn), nil
}

// CloseIdleConnections closes idle HTTP/1.1 connections, and HTTP/2 and
// HTTP/3 connections with no requests in flight; then the connections to
// https proxies left with no tunnel.
func (e *Engine) CloseIdleConnections() {
	e.pool.CloseIdle()

	if e.quic != nil {
		// Marked first: an attempt that pools its connection after the
		// mark closes it itself, one that pooled it before is swept.
		e.quic.closeIdleAttempts()
		e.quic.pool.CloseIdle()
	}

	e.proxyConns.CloseIdle()
}

// replayable reports whether req can be sent again on a new connection:
// idempotent, with no body or one that can be recreated.
func replayable(req *http.Request) bool {
	switch req.Method {
	case http.MethodGet, http.MethodHead, http.MethodOptions, http.MethodTrace, http.MethodPut, http.MethodDelete:
	default:
		return false
	}

	return req.Body == nil || req.Body == http.NoBody || req.GetBody != nil
}
