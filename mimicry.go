// Package mimicry is an HTTP client that looks like a real browser on the
// network: the same TLS handshake, HTTP/2 and HTTP/3 settings, and headers
// in the same order. Use it to automate user actions on sites that check
// them.
//
//	client, err := mimicry.NewClient(mimicry.Config{
//		Profile: profiles.ChromeMacOS(),
//	})
//	if err != nil {
//		return err
//	}
//	resp, err := client.Get("https://shop.example/") // a page load
//
// A request is a page load, as if typed into the address bar, unless you
// say otherwise. To send it as a script on the last page would (fetch, XHR,
// an image), wrap it with As or With:
//
//	req, _ := http.NewRequest("GET", "https://shop.example/api/cart", nil)
//	resp, err = client.Do(mimicry.As(req, mimicry.Fetch))
//
// Defaults match the browser; Config fields that change that say so. A
// profile holds only what was recorded from the real browser: asking for
// anything else fails with ErrNotMeasured instead of guessing. Built-in
// profiles are in package profiles: Chrome, Firefox and Safari on macOS and
// the iPhone, Edge on macOS, Windows and Linux, Brave on macOS, Windows and Linux,
// Chrome and Firefox on Windows and Linux (profiles.ChromeLinux,
// profiles.EdgeWindows, profiles.BraveMacOS, ...). Guides are in
// the repository's docs directory.
package mimicry

import (
	"bufio"
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"hash/maphash"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jonboulle/clockwork"
	"github.com/klauspost/compress/flate"
	"github.com/klauspost/compress/gzip"
	"github.com/klauspost/compress/zlib"
	"github.com/klauspost/compress/zstd"
	brrr "github.com/molecule-man/go-brrr"

	"github.com/roachadam/mimicry/cookies"
	"github.com/roachadam/mimicry/internal/checked"
	"github.com/roachadam/mimicry/internal/cors"
	"github.com/roachadam/mimicry/internal/engine/native"
	"github.com/roachadam/mimicry/internal/headerorder"
	"github.com/roachadam/mimicry/internal/pins"
	"github.com/roachadam/mimicry/internal/pool"
	"github.com/roachadam/mimicry/profile"
)

// checkLocalAddrs checks Config.LocalAddrs: host addresses, at most one per
// family.
func checkLocalAddrs(addrs []netip.Addr) error {
	var v4, v6 bool

	for _, a := range addrs {
		a = a.Unmap()

		switch {
		case !a.IsValid() || a.IsUnspecified() || a.IsMulticast():
			return fmt.Errorf("mimicry: Config.LocalAddrs: %v is no address of this host's to send from", a)
		case a.Is6() && v6, a.Is4() && v4:
			return fmt.Errorf("mimicry: Config.LocalAddrs: two addresses of %v's family; give at most one IPv4 and one IPv6", a)
		}

		v4, v6 = v4 || a.Is4(), v6 || a.Is6()
	}

	return nil
}

// engine sends requests: the pure-Go engine, or a test's fake.
type engine interface {
	RoundTrip(req *http.Request) (*http.Response, error)
	CloseIdleConnections()
}

// Config configures a Transport.
type Config struct {
	// Essentials and network.

	// Profile is the browser to impersonate, such as profiles.ChromeMacOS(), or
	// an edited copy of one (Profile.With). Required. A Profile is
	// checked once and read-only, so building a Transport from one copies
	// nothing: reuse it for every Transport. An edit With found invalid is
	// NewTransport's error, a *profile.ValidationError.
	Profile profile.Profile
	// RootCAs verifies servers. Nil, the default, uses the system roots.
	RootCAs *x509.CertPool
	// DialTimeout bounds each TCP connect and TLS handshake. Zero means
	// 30 seconds.
	DialTimeout time.Duration
	// Timeout is the Timeout of the client NewClient returns. It covers the
	// whole request, redirects and body included. Zero means 30 seconds;
	// negative means none. Raise it for large downloads or slow proxies.
	// NewTransport ignores it: set your own http.Client's Timeout instead.
	Timeout time.Duration
	// DialContext opens TCP connections, to the proxy if there is one, as
	// in http.Transport. TLS stays the browser's. Nil uses net.Dialer.
	// HTTP/3's UDP sockets never go through it: bind them with LocalAddrs.
	// With DialContext set and no Resolver with a Dial of its own, no DNS
	// HTTPS record is looked up, and every server gets the GREASE ECH
	// extension, as through a proxy: the lookup would bypass it. For the
	// same reason a socks4 proxy's target host name is then refused (use
	// socks4a, or such a Resolver).
	DialContext func(ctx context.Context, network, addr string) (net.Conn, error)
	// LocalAddrs are the local addresses mimicry's connections leave from,
	// at most one IPv4 and one IPv6: TCP (unless DialContext opens it),
	// HTTP/3's UDP sockets and SOCKS5 UDP relays, so a multi-address host
	// sends one identity's TCP and QUIC from the same address, as a
	// browser does. A server only reachable over a family with none is an
	// error. With both, IPv6 and IPv4 race as without LocalAddrs (Happy
	// Eyeballs), each from its own address. Nil, the default, leaves the
	// choice to the system. NewTransport rejects two of one
	// family, or an address that is not a host's (unspecified, multicast).
	LocalAddrs []netip.Addr
	// Resolver looks up host names. Nil uses net.DefaultResolver. Set it
	// alongside DialContext when DialContext sends hosts to addresses DNS
	// does not give, so connection sharing between hosts stays correct.
	// A profile that sends real ECH (tls.realEch) also looks up the DNS
	// HTTPS record of each host it connects to directly: through
	// Resolver's Dial when it has one (to the system's nameserver
	// address), otherwise over UDP and TCP to the system's nameservers
	// (/etc/resolv.conf; on Windows, the adapters' DNS servers); with
	// DialContext set, only through Resolver's Dial.
	Resolver *net.Resolver
	// Proxy picks the proxy for each request, as in http.Transport. Nil,
	// the default, connects directly. Supported schemes are "http",
	// "https" (TLS to the proxy with the profile's hello, CONNECT over
	// the HTTP/2 or HTTP/1.1 it picks; https:// requests only, and
	// profiles without proxy.https, Safari's among them, refuse it),
	// "socks5", "socks5h", "socks4" (the host looked up here, as the
	// browser does, with Resolver, which needs a Dial of its own when
	// DialContext is set; not for Safari profiles, whose browser never
	// does) and "socks4a" (the host name sent; not for Chrome, Edge or
	// Brave profiles); profiles without proxy.socks4 refuse socks4 and
	// socks4a. A failed proxy returns a *ProxyError; a target SOCKS4
	// cannot carry, or a socks4 lookup that fails or would bypass
	// DialContext, does not (no proxy was asked). RootCAs, Pins,
	// VerifyConnection and KeyLogWriter apply to an https proxy's TLS too,
	// for its host; GetClientCertificate does not. See
	// docs/concepts/proxies.md.
	Proxy func(*http.Request) (*url.URL, error)

	// Headers and cookies.

	// Header holds your own headers, such as an API key, added to every
	// request where the browser places headers a page sets. They override
	// the browser's defaults; the request's own headers override them. A
	// key with no values removes a default. Content-Length, Connection and
	// Transfer-Encoding are built from the request, except that
	// Connection: close is honoured over HTTP/1.1. Default: none. Headers
	// that differ between the clients of one profile (an Accept-Language,
	// a user agent) belong here, not in a profile edited per client. A
	// User-Agent set here does not reach an HTTP proxy, whose CONNECT
	// carries the profile's; edit the profile (Profile.With) to change
	// both.
	Header http.Header
	// HeaderPlacement moves headers within the browser's order on every
	// request you send, redirect hops included. CORS preflights and
	// WebSocket handshakes keep the browser's order; Exact and
	// HeaderOrderKey requests keep their own. Default: none. NewTransport rejects an invalid Place with ErrPlacement.
	HeaderPlacement []Place
	// Cookies is the cookie jar requests use. When nil, NewClient creates
	// one and NewTransport sends no cookies. Set it to share or seed
	// cookies.
	Cookies *cookies.Jar
	// ClientHintStore keeps the client hints each origin opted in to
	// (Accept-CH), which later requests then send as the browser does, a
	// Critical-CH restart included. Nil, the default, keeps one per
	// Transport. Set it, as Cookies, to share or save an identity's
	// (NewClientHintStore). Profiles of browsers that ignore the opt-in
	// (Firefox, Safari) never use it. See docs/concepts/client-hints.md.
	ClientHintStore ClientHintStore
	// ClientHints is the machine the client hints describe once a site
	// opts in: its system version, CPU, screen and preferences. Nil, the
	// default, is the profile's captured machine; profiles.Machines and
	// profiles.RandomMachine give the other captured ones. Keep one per
	// identity: a machine that changes is a tell. NewTransport rejects an
	// invalid one with a *profile.ValidationError; profiles that send no
	// opted-in hints ignore it.
	ClientHints *profile.Machine

	// Responses.

	// DisableDecompression returns bodies exactly as the server sent them.
	// By default gzip, deflate, br and zstd bodies are decoded, and
	// Content-Encoding and Content-Length removed. Other or stacked
	// encodings always come back raw.
	DisableDecompression bool

	// HTTP/3 and connections. Each of these defaults to what the browser
	// does, except BrowserQUICFallback, BrowserDialDelay and
	// BrowserProxyAuth, where the default is faster and setting the field
	// restores the browser, and IdleConnTimeout's 90 seconds.

	// DisableHTTP3 keeps every request on TCP. By default a request moves
	// to HTTP/3 when the browser would, falling back to TCP if QUIC fails.
	// Note that QUIC ignores DialContext (LocalAddrs binds it). See
	// docs/concepts/http3.md.
	DisableHTTP3 bool
	// AltSvc stores the HTTP/3 servers have advertised, shared by every
	// Transport given the same cache, like a browser's tabs. Save and load
	// it to keep it across runs. Nil, the default, keeps one per Transport.
	AltSvc *AltSvcCache
	// Tickets keeps TLS session tickets, shared by every Transport given
	// the same cache, like a browser's tabs. Save and load it to carry an
	// identity's sessions to another process, so its first connections
	// resume; see TicketCache for what that models. A cache belongs to one
	// browser: NewTransport refuses a profile of another. Proxies swept
	// as MaxIdleProxies says lose their tickets from it too. Nil, the
	// default, keeps one per Transport, lost with it.
	Tickets *TicketCache
	// Traffic, if set, counts the bytes this Transport's sockets send and
	// receive, by protocol (and by host with TrafficOptions.ByHost),
	// traffic mimicry makes beyond the caller's requests included. Several
	// Transports may share one meter. Nil, the default, counts nothing.
	// See docs/concepts/traffic.md.
	Traffic *TrafficMeter
	// BrowserQUICFallback copies the browser's slow fallback when QUIC
	// stalls or fails: requests wait as long as the browser's do. By
	// default they move to TCP after the browser's race delay, or at once
	// on failure. Connections that work are the same either way.
	BrowserQUICFallback bool
	// BrowserDialDelay holds a new QUIC connection a request waits for
	// back before its first packet, as the browser does: Safari's 3–10 ms
	// (resumed 5–11, rarely more), Firefox's resumed 4–9 ms. By default it
	// starts at once; the packets are the same, only sent sooner.
	BrowserDialDelay bool
	// BrowserProxyAuth sends an http proxy the URL's credentials only after
	// it answers 407, as browsers do. By default the first request sends
	// them, saving a round trip per new proxy. Only the proxy sees the
	// difference. A profile that did not measure the 407 flow
	// (safari-27-ios: the iPhone never answers one) makes a request
	// through a proxy with credentials ErrNotMeasured.
	BrowserProxyAuth bool
	// DisableCoalescing gives every host its own HTTP/2 connection. By
	// default a host shares another host's connection when the browser
	// would. Sharing is faster on clean networks; set this on lossy ones.
	DisableCoalescing bool
	// MaxConnsPerHost limits open HTTP/1.1 connections to one host; extra
	// requests wait their turn. Zero means the browser's limit, 6. A higher
	// value does not look like a browser. Negative is an error.
	MaxConnsPerHost int
	// IdleConnTimeout is how long an unused connection stays open. Zero
	// means 90 seconds; negative means mimicry never closes idle
	// connections itself. Longer reuses more connections at the cost of
	// memory.
	IdleConnTimeout time.Duration
	// MaxIdleProxies is how many recently used proxies keep their idle
	// connections. Zero means the 16 most recent, plus any used in the last
	// 10 seconds; what mimicry learned through a proxy (its TLS sessions,
	// a 407, a refused UDP relay) is then kept for the 1,024 most recent.
	// Set 1 to close a proxy's connections as soon as you switch away from
	// it: with a count, a proxy pushed out loses its connections and what
	// it taught at once, and used again starts like a new proxy. Negative
	// is an error.
	MaxIdleProxies int
	// HTTP3OverSOCKS5 lets requests through a SOCKS5 proxy use HTTP/3.
	// Browsers never use HTTP/3 through a proxy, so by default those
	// requests stay on TCP. A proxy that refuses UDP keeps them on TCP.
	HTTP3OverSOCKS5 bool
	// ConnectUDPProxy lets requests through an http:// or https:// proxy
	// use HTTP/3, carried by CONNECT-UDP (RFC 9298, MASQUE). It is given
	// such a request's proxy and returns the CONNECT-UDP proxy for it: an
	// https:// URL (port 443 by default) reached over HTTP/3, its
	// credentials (as user:password) given as the proxy's are. Return the
	// provider's MASQUE endpoint (https://user:pass@masque.oxylabs.io:50000
	// beside http://user:pass@pr.oxylabs.io:7777), the proxy itself where it
	// also serves HTTP/3, or nil to keep that proxy's requests on TCP; it
	// must not change its argument. Browsers never use HTTP/3 through a
	// proxy, so by default (nil) those requests stay on TCP. A CONNECT-UDP
	// proxy that refuses it keeps them on TCP, as do Safari profiles (their
	// HTTP/3 has no datagrams). See docs/concepts/proxies.md.
	ConnectUDPProxy func(proxy *url.URL) (*url.URL, error)
	// HTTP3ReadBufferSize is the receive buffer, in bytes, each HTTP/3
	// connection asks the OS for. Zero asks for 1 MB, as Chrome does;
	// negative keeps the OS default. The OS may grant less. Raise it for
	// fast, long or lossy paths; nothing changes on the wire.
	HTTP3ReadBufferSize int
	// HTTP3ACKEvery acknowledges every Nth QUIC packet instead of the
	// browser's rate, such as Chrome's every 10th. Zero, the default, keeps
	// the browser's. It must be between the browser's rate and 64. Fewer
	// ACKs help a busy server, but the server can see the difference.
	HTTP3ACKEvery int

	// Certificate checks.

	// Pins pins hosts to public keys: a request to a pinned host fails
	// with a *PinError unless the certificate chain matches. Default: none.
	// FetchPins lists a site's pins.
	Pins []Pin
	// VerifyConnection, when set, checks each connection after certificate
	// verification and Pins, as crypto/tls's VerifyConnection does. The
	// state's ServerName is the request's host, also when the profile
	// sends no SNI for it (tls.trailingDotSni omit). An error fails the
	// request before anything is sent. Default: none.
	VerifyConnection func(tls.ConnectionState) error
	// GetClientCertificate, when set, answers a server that asks for a
	// client certificate (mutual TLS) on a connection to host, as
	// crypto/tls's GetClientCertificate does: a nil certificate, or one
	// with no chain, sends none. req.Context() is nil. Browsers send their
	// certificate alone, without its CA; mimicry sends the chain given.
	// It is signed as the profile's browser signs (tls.clientAuth), and a
	// session it was sent in is resumed only where the browser resumes
	// one. Where the browser drops the connection on which a host and port
	// first asks and sends the request again on a new one (Chrome, Edge),
	// so does the Transport, once per host and port, and
	// GetClientCertificate is called for the new one. A connection that
	// carries a certificate, sent or resumed, takes no other host's
	// requests (no HTTP/2 coalescing). A profile without tls.clientAuth,
	// a key type it did not measure, or a server whose request does not
	// allow the browser's signature scheme makes a certificate
	// ErrNotMeasured. A server asking over HTTP/3 makes that request, and
	// the origin's later ones, go over TCP, where the certificate is sent
	// as measured; it is not asked for over HTTP/3. Default: none, and a
	// server asking gets an empty certificate list, as from a browser
	// with none. See docs/concepts/client-certificates.md.
	GetClientCertificate func(host string, req *tls.CertificateRequestInfo) (*tls.Certificate, error)

	// Debugging.

	// KeyLogWriter, when set, receives the TLS secrets of every connection
	// (TCP and QUIC, WebSockets included) in NSS key log format, so a
	// packet capture can be decrypted in Wireshark, as Chrome and Firefox
	// write them to SSLKEYLOGFILE. Nothing on the wire changes. Anyone
	// with the log can read the traffic: use it for debugging only.
	// mimicry never reads SSLKEYLOGFILE itself. Default: none.
	KeyLogWriter io.Writer

	// engine replaces the pure-Go engine (tests only).
	engine engine
}

// Transport is an http.RoundTripper that sends requests as the profile's
// browser. It is safe for concurrent use.
//
// A Transport is one browsing entity, like a browser tab: non-navigation
// requests come from its last navigation unless they set Request.From.
// Parallel tasks should each use their own Transport, or set Request.From.
//
// Call CloseIdleConnections when you discard a Transport, or the client
// built on it. Otherwise idle connections close after
// Config.IdleConnTimeout, and those of an unreachable Transport close when
// it is garbage collected. A proxy no longer used loses its idle
// connections early; see Config.MaxIdleProxies.
type Transport struct {
	engine  engine
	profile *profile.Spec
	// headers are Config.Header, keys canonical; preflightHeaders those
	// of them CORS preflights get (cors.PreflightHeaders).
	headers          http.Header
	preflightHeaders http.Header
	jar              *cookies.Jar
	// placements are Config.HeaderPlacement, lowercase.
	placements []headerorder.Placement
	// pins are Config.Pins by host, in an allocation of their own: the
	// engine's verifier reads them without holding t.
	pins *pins.Set
	// raw is Config.DisableDecompression.
	raw bool
	// lastNav is the URL of the last navigation sent: the page other kinds
	// come from by default.
	lastNav atomic.Pointer[url.URL]
	// lastPage holds the client hints the last navigation's page loaded
	// with, which its subresources send (pageHints).
	lastPage atomic.Pointer[pageHints]
	// preflights remembers successful CORS preflights; clock times them.
	preflights cors.Cache
	clock      clockwork.Clock
	// hintStore and machine are Config.ClientHintStore (or the
	// Transport's own) and Config.ClientHints (or the profile's), set
	// when the profile sends opted-in client hints (profile.ClientHints).
	hintStore ClientHintStore
	machine   *profile.Machine
	// connectRTT is the last TCP connect's duration, in nanoseconds:
	// the rtt client hint's estimate. Its own allocation: the engine
	// writes it without referring to t.
	connectRTT *atomic.Int64
	// seed fixes this Transport's farbled Accept-Language q values and
	// network hint noise: maphash of the origin or host, constant for the
	// Transport's life and needing no map (languageQ, networkHint).
	seed maphash.Seed
	// netHints holds each noiseKey's network hint values (netHints), bounded
	// to maxBoundedOrigins entries.
	netHints netHintStore
}

// specOf returns the checked, read-only Spec a profile.Profile holds, or
// the problems Profile.With found in it (internal/checked). It is resolved
// at package initialisation, which panics if the two packages ever disagree
// on its type, so no build with a mismatch gets past its first test.
var specOf = func() func(profile.Profile) (*profile.Spec, error) {
	f, ok := checked.Spec.(func(profile.Profile) (*profile.Spec, error))
	if !ok {
		panic("mimicry: internal/checked.Spec has an unexpected type")
	}

	return f
}()

// NewTransport builds a Transport from cfg. It shares the profile and
// copies nothing of it, about a microsecond; but a Transport is one
// browsing entity, with its own connections, sessions and cookies: build
// one per identity or proxy and reuse it, rather than one per request.
func NewTransport(cfg Config) (*Transport, error) {
	if cfg.Profile == (profile.Profile{}) {
		return nil, errors.New("mimicry: Config.Profile is required")
	}

	// The checked, read-only Spec cfg.Profile holds, shared with the
	// engine and with every Transport built from an equal profile.
	p, err := specOf(cfg.Profile)
	if err != nil {
		return nil, err
	}

	headers := make(http.Header, len(cfg.Header))
	for k, v := range cfg.Header {
		k = http.CanonicalHeaderKey(k)
		// A copy, and a key with no values stays present: it suppresses.
		headers[k] = append(headers[k], v...)
	}

	places, err := placements("Config.HeaderPlacement", cfg.HeaderPlacement)
	if err != nil {
		return nil, err
	}

	pinned, err := parsePins(cfg.Pins)
	if err != nil {
		return nil, err
	}

	if err := checkLocalAddrs(cfg.LocalAddrs); err != nil {
		return nil, err
	}

	t := &Transport{
		engine:           cfg.engine,
		profile:          p,
		headers:          headers,
		preflightHeaders: cors.PreflightHeaders(p, headers),
		jar:              cfg.Cookies,
		placements:       places,
		pins:             &pinned,
		raw:              cfg.DisableDecompression,
		clock:            clockwork.NewRealClock(),
		connectRTT:       new(atomic.Int64),
		seed:             maphash.MakeSeed(),
	}
	if ch := p.ClientHints; ch != nil {
		t.hintStore, t.machine = cfg.ClientHintStore, &ch.Machine
		if t.hintStore == nil {
			t.hintStore = NewClientHintStore()
		}

		if m := cfg.ClientHints; m != nil {
			if err := m.Validate(); err != nil {
				return nil, err
			}

			if err := profile.CheckPlatformVersion(p.Platform, m); err != nil {
				return nil, err
			}

			own := *m

			own.FormFactors = slices.Clone(m.FormFactors)
			t.machine = &own
		}
	}

	if t.engine == nil {
		rtt := t.connectRTT
		ncfg := native.Config{
			Profile:             p,
			RootCAs:             cfg.RootCAs,
			DialTimeout:         cfg.DialTimeout,
			DialContext:         cfg.DialContext,
			LocalAddrs:          slices.Clone(cfg.LocalAddrs),
			Resolver:            cfg.Resolver,
			Proxy:               cfg.Proxy,
			DisableHTTP3:        cfg.DisableHTTP3,
			BrowserFallback:     cfg.BrowserQUICFallback,
			BrowserDialDelay:    cfg.BrowserDialDelay,
			Coalesce:            !cfg.DisableCoalescing,
			MaxConnsPerHost:     cfg.MaxConnsPerHost,
			IdleConnTimeout:     cfg.IdleConnTimeout,
			MaxIdleProxies:      cfg.MaxIdleProxies,
			HTTP3OverSOCKS5:     cfg.HTTP3OverSOCKS5,
			ConnectUDPProxy:     cfg.ConnectUDPProxy,
			HTTP3ReadBufferSize: cfg.HTTP3ReadBufferSize,
			HTTP3ACKEvery:       cfg.HTTP3ACKEvery,
			BrowserProxyAuth:    cfg.BrowserProxyAuth,
			VerifyConnection:    t.verifier(cfg.VerifyConnection),
			KeyLogWriter:        cfg.KeyLogWriter,
			ClientCertificate:   cfg.GetClientCertificate,
			OnConnect: func(d time.Duration) {
				rtt.Store(int64(d))
			},
		}

		if cfg.AltSvc != nil {
			ncfg.AltSvc = cfg.AltSvc.c
		}

		if cfg.Tickets != nil {
			ncfg.Tickets = cfg.Tickets.s
		}

		if cfg.Traffic != nil {
			ncfg.Traffic = cfg.Traffic.m
		}

		e, err := native.New(ncfg)
		if err != nil {
			return nil, err
		}

		t.engine = e
	}

	// Nothing the engine holds refers to t (its connections' goroutines
	// keep the engine reachable, never t), so t can become unreachable
	// while connections are open: they close then.
	runtime.AddCleanup(t, closeIdle, t.engine)

	return t, nil
}

// closeIdle closes a collected Transport's idle connections. A cleanup
// must not block the others: the closes run on their own goroutine.
func closeIdle(e engine) {
	go e.CloseIdleConnections()
}

// NewClient returns an *http.Client using a new Transport and, unless
// cfg.Cookies is set, a new jar with the profile's cookie rules (see
// Transport.Cookies). The jar is the transport's, not the client's Jar,
// because it needs the page, kind and redirects. The client follows
// redirects as far as the browser does (20, or the profile's
// redirects.navigationLimit for navigations); a custom CheckRedirect
// sees hops as http.Client built them. Its Timeout is Config.Timeout's
// (30 s by default). It costs what NewTransport does: build one per
// identity or proxy and reuse it.
func NewClient(cfg Config) (*http.Client, error) {
	t, err := NewTransport(cfg)
	if err != nil {
		return nil, err
	}

	if t.jar == nil {
		jar, err := cookies.New(cookies.Config{
			Rules: t.profile.Cookies,
		})
		if err != nil {
			return nil, err
		}

		t.jar = jar
	}

	timeout := cfg.Timeout
	switch {
	case timeout == 0:
		timeout = defaultClientTimeout
	case timeout < 0:
		timeout = 0
	}

	return &http.Client{
		Transport:     t,
		CheckRedirect: followRedirects,
		Timeout:       timeout,
	}, nil
}

// defaultClientTimeout is NewClient's http.Client.Timeout when
// Config.Timeout is zero.
const defaultClientTimeout = 30 * time.Second

// followRedirects is NewClient's CheckRedirect: the Transport stops a chain
// where the browser does (browserHop), not http.Client's default of 10.
func followRedirects(*http.Request, []*http.Request) error {
	return nil
}

// RoundTrip implements http.RoundTripper. It sends req as its kind (As,
// With; a navigation by default) from its page, with Config.Header added.
// A gzip, deflate, br or zstd body is decoded and Content-Encoding and
// Content-Length removed, unless Config.DisableDecompression.
// Response.TLS is the connection's state.
//
// Redirects go out as the browser sends them: 301/302 keep a PUT, DELETE
// or PATCH method and body, and chains stop after the browser's limit. A
// cross-origin CORS request whose redirect does not allow its origin
// returns a *CORSError instead, unless Request.IgnoreCORS.
//
// A navigation's response records its origin's client hints opt-in
// (Config.ClientHintStore) where the browser does; one whose Critical-CH
// names a hint the navigation did not send is sent again with it, once,
// as Chrome restarts it, and only the second response is returned.
func (t *Transport) RoundTrip(req *http.Request) (*http.Response, error) {
	orig := req
	r, exact := madeAs(req)
	req, o, err := t.outgoing(req, r, exact, toSend)

	if err == nil && o.preflight != nil {
		err = t.sendPreflight(o.preflight, r.IgnoreCORS)
	}

	if err != nil {
		// The RoundTripper contract: the body is closed, even on errors.
		if req.Body != nil && req.Body != http.NoBody {
			_ = req.Body.Close()
		}

		return nil, err
	}

	req = t.ready(req, o, toSend)

	resp, err := t.engine.RoundTrip(req)

	err = publicError(err)

	s := o.s

	if err == nil && t.jar != nil && s.credentialed {
		t.jar.SetCookies(s.cookies, resp.Header.Values("Set-Cookie"))
	}

	if err == nil && !exact {
		t.clearHints(req, resp)
	}

	if err == nil && r.Kind == Navigate && !exact && t.learnHints(req, resp, s) {
		// Critical-CH: the browser drops this response, a redirect's
		// too, and asks again, on the same connection once the body is
		// read.
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
		_ = resp.Body.Close()

		return t.RoundTrip(orig.WithContext(context.WithValue(orig.Context(), criticalRestartKey{}, true)))
	}

	if err == nil && !r.IgnoreCORS {
		if cerr := refusedRedirect(req, resp, s); cerr != nil {
			return nil, cerr
		}
	}

	return t.finish(req, r, exact, resp, err)
}

// out is how a request goes out: how it was resolved, its header
// placements, and the CORS preflight to send before it (nil when it
// needs none or a cached answer allows it).
type out struct {
	s         *sending
	places    []headerorder.Placement
	preflight *preflightSend
}

// outgoing works out how req goes out, up to its preflight: req with its
// URL as the browser's parser leaves it (canonicalURL), and r's page and
// stylesheet; the browser's hop for a redirect (returned in req's place,
// even with an error), its placements, and how it is resolved. It sends
// nothing.
func (t *Transport) outgoing(req *http.Request, r Request, exact bool, u use) (*http.Request, out, error) {
	req, err := canonicalRequest(req, t.profile)
	if err != nil {
		return req, out{}, err
	}

	if r.From, err = canonicalURL(r.From, t.profile); err != nil {
		return req, out{}, err
	}

	if r.Stylesheet, err = canonicalURL(r.Stylesheet, t.profile); err != nil {
		return req, out{}, err
	}

	if req.Response != nil {
		next, err := browserHop(t.profile, req, exact || r.Kind == Navigate, u)
		if err != nil {
			return req, out{}, err
		}

		req = next
	}

	places, err := t.placementsFor(req, r, exact)
	if err != nil {
		return req, out{}, err
	}

	s, pf, err := t.prepare(req, r, exact, u)
	if err != nil {
		return req, out{}, err
	}

	return req, out{
		s:         s,
		places:    places,
		preflight: pf,
	}, nil
}

// placementsFor returns Config.HeaderPlacement then the request's own. A
// request that sets its own order takes none, and is an error if it has
// placements of its own.
func (t *Transport) placementsFor(req *http.Request, r Request, exact bool) ([]headerorder.Placement, error) {
	if exact || setsOrder(req.Header) || setsOrder(t.headers) {
		if len(r.HeaderPlacement) > 0 {
			return nil, fmt.Errorf("%w: Request.HeaderPlacement on a request that sets its own order (Exact or HeaderOrderKey)", ErrPlacement)
		}

		return nil, nil
	}

	if len(r.HeaderPlacement) == 0 {
		return t.placements, nil
	}

	own, err := placements("Request.HeaderPlacement", r.HeaderPlacement)
	if err != nil {
		return nil, err
	}

	return append(slices.Clip(t.placements), own...), nil
}

// ready returns req as the engine sends it, made as o says: on a context
// carrying its partition, plan, placements and whether it was
// preflighted, with its headers and the jar's cookies (read without
// changing the jar when only planning).
func (t *Transport) ready(req *http.Request, o out, u use) *http.Request {
	s := o.s
	h := s.header
	ctx := pool.WithPartition(req.Context(), s.partition)

	if s.plan != nil {
		ctx = headerorder.WithPlan(ctx, s.plan)
	}

	if s.preflighted {
		// The next hop's preflight may depend on it (hopPreflight): it
		// sees this request as its Response's.
		ctx = context.WithValue(ctx, preflightedKey{}, true)
	}

	if len(o.places) > 0 {
		// The caller's request only: its preflight goes without.
		ctx = headerorder.WithPlacements(ctx, o.places)
	}

	if line := t.cookieLine(s, u); line != "" {
		h.Set("Cookie", line)
	}

	// A clone without the caller's headers, which h replaces.
	shallow := *req

	shallow.Header = nil
	req = shallow.Clone(ctx)
	req.Header = h

	return req
}

// preflightedKey marks a request sent after a CORS preflight it needed, in
// its context, which a redirect's next hop sees as req.Response.Request.
type preflightedKey struct{}

// cookieLine is the Cookie line the jar adds to a request resolved as s:
// "" without a jar, credentials, or cookies, or when the request sets
// its own. Only to send does reading it update the jar (Cookies; Peek
// otherwise).
func (t *Transport) cookieLine(s *sending, u use) string {
	if t.jar == nil || !s.credentialed || hasHeader(s.header, "Cookie") {
		return ""
	}

	if u == toPlan {
		return cookies.Header(t.jar.Peek(s.cookies))
	}

	return cookies.Header(t.jar.Cookies(s.cookies))
}

// pageFor is the page a request to target is sent from when the caller
// names none: the last navigation, or target's origin root before one.
func (t *Transport) pageFor(target *url.URL) *url.URL {
	if from := t.lastNav.Load(); from != nil {
		return from
	}

	return &url.URL{
		Scheme: target.Scheme,
		Host:   target.Host,
		Path:   "/",
	}
}

// prepare returns how to send req, made as r describes (or Exact), and
// its CORS preflight when it needs one that no cached answer spares.
func (t *Transport) prepare(req *http.Request, r Request, exact bool, u use) (*sending, *preflightSend, error) {
	if exact {
		return exactSending(req, r.From, t.headers), nil, nil
	}

	if r.Kind == Preflight {
		// The transport's own: it sends one when the request needs it.
		return nil, nil, errors.New("mimicry: a request cannot be sent as a Preflight: the transport sends preflights itself")
	}

	if r.Kind == kindWebSocket {
		// DialWebSocket's own: callers never make one.
		return nil, nil, fmt.Errorf("mimicry: unknown request kind %d", int(r.Kind))
	}

	from := r.From
	if from == nil && r.Kind != Navigate {
		from = t.pageFor(req.URL)
	}

	s, err := resolve(t.profile, req, r, from, t.headers, t.hintsFor(req, r, from, u), t.languageQ(topPage(req, r, from)))
	if err != nil {
		return nil, nil, err
	}

	needed, pf, err := t.preflightFor(req, r, from, s.credentialed, s.header)
	if err != nil {
		return nil, nil, err
	}

	s.preflighted = needed

	return s, pf, nil
}

// preflightSend is a CORS preflight to send before a request: what it
// asks for, the preflight request ready for the engine, how it was
// resolved, and the profile's cache rule.
type preflightSend struct {
	need *cors.Need
	req  *http.Request
	s    *sending
	rule string
}

// preflightFor returns req's CORS preflight unless none is needed or a
// cached answer allows req, and whether one was needed at all. It changes
// nothing; RoundTrip sends pf, Plan only plans it.
func (t *Transport) preflightFor(req *http.Request, r Request, from *url.URL, credentialed bool, h http.Header) (needed bool, pf *preflightSend, err error) {
	origin := preflightOrigin(req, r, from)

	need := cors.Preflight(req, origin, credentialed, h, false)
	if need == nil {
		forced := cors.Preflight(req, origin, credentialed, h, true)
		inherit, err := t.hopPreflight(req, forced != nil)

		if err != nil || !inherit {
			return false, nil, err
		}

		need = forced
	}

	var rule string
	if t.profile.Context != nil {
		rule = t.profile.Context.PreflightCache
	}

	if rule == "" {
		return true, nil, fmt.Errorf("%w: profile %s has no CORS preflight cache rule", ErrNotMeasured, t.profile.Name)
	}

	if t.preflights.Allows(need, t.clock.Now()) {
		return true, nil, nil
	}

	ctx := req.Context()
	// The same URL and redirect chain (Response, which decides the
	// Origin), with nothing of the request's own.
	pre := req.Clone(ctx)

	pre.Method = http.MethodOptions
	pre.Header = http.Header{}
	pre.Body, pre.GetBody, pre.ContentLength = http.NoBody, nil, 0
	pre.TransferEncoding, pre.Trailer = nil, nil
	pre.Header.Set("Access-Control-Request-Method", need.Method)

	if len(need.Headers) > 0 {
		pre.Header.Set("Access-Control-Request-Headers", strings.Join(need.Headers, ","))
	}

	s, err := resolve(t.profile, pre, Request{
		Kind: Preflight,
	}, from, t.preflightHeaders, nil, "")
	if err != nil {
		return true, nil, err
	}

	pctx := pool.WithPartition(ctx, s.partition)
	if s.plan != nil {
		pctx = headerorder.WithPlan(pctx, s.plan)
	}

	pre = pre.WithContext(pctx)
	pre.Header = s.header

	return true, &preflightSend{
		need: need,
		req:  pre,
		s:    s,
		rule: rule,
	}, nil
}

// sendPreflight sends pf and checks its answer: a *CORSError when it
// does not allow the request, unless ignore (Request.IgnoreCORS); a
// successful answer is cached.
func (t *Transport) sendPreflight(pf *preflightSend, ignore bool) error {
	resp, err := t.engine.RoundTrip(pf.req)
	if err != nil {
		return publicError(err)
	}

	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
	_ = resp.Body.Close()

	if reason := cors.CheckPreflight(resp, pf.need); reason != "" {
		if ignore {
			return nil
		}

		return &CORSError{
			URL:    pf.req.URL,
			Reason: reason,
			Status: resp.StatusCode,
			Header: resp.Header,
		}
	}

	t.preflights.Store(pf.need, resp.Header, pf.rule == profile.PreflightCacheReplace, t.clock.Now())

	return nil
}

// hopPreflight reports whether a redirect hop that could be preflighted
// is, because the request before it was (redirects.hopPreflight inherit:
// Firefox and Safari, not Chrome). Without the rule it is not measured.
func (t *Transport) hopPreflight(req *http.Request, could bool) (bool, error) {
	if !could || req.Response == nil || req.Response.Request == nil {
		return false, nil
	}

	if before, _ := req.Response.Request.Context().Value(preflightedKey{}).(bool); !before {
		return false, nil
	}

	if t.profile.Redirects == nil {
		return false, fmt.Errorf("%w: profile %s has no redirects rules, for a hop after a CORS preflight", ErrNotMeasured, t.profile.Name)
	}

	return t.profile.Redirects.HopPreflight == profile.RedirectPreflightInherit, nil
}

// finish records the last navigation (and its page's client hints) and
// decodes the body, as RoundTrip describes.
func (t *Transport) finish(req *http.Request, r Request, exact bool, resp *http.Response, err error) (*http.Response, error) {
	if err == nil && r.Kind == Navigate && !exact {
		// A copy: the caller may reuse or change its request once
		// RoundTrip returns.
		u := *req.URL
		t.lastNav.Store(&u)

		if t.hintStore != nil {
			t.lastPage.Store(&pageHints{
				url:   req.URL.String(),
				hints: t.hintStore.ClientHints(origin(req.URL)),
			})
		}
	}

	if err != nil || t.raw || !hasBody(req, resp) {
		return resp, err
	}

	// Several encodings, on one line or several, are not decoded.
	encs := resp.Header.Values("Content-Encoding")
	if len(encs) != 1 {
		return resp, nil
	}

	enc := strings.ToLower(strings.TrimSpace(encs[0]))

	var open func(io.Reader) (io.ReadCloser, error)

	switch enc {
	case "gzip", "x-gzip":
		open = func(r io.Reader) (io.ReadCloser, error) {
			zr, err := gzip.NewReader(r)
			if err != nil {
				// Not zr: a nil *gzip.Reader in a non-nil interface.
				return nil, err
			}

			return zr, nil
		}

	case "deflate":
		open = openDeflate
	case "br":
		open = func(r io.Reader) (io.ReadCloser, error) {
			return brrr.NewReader(r), nil
		}

	case "zstd":
		open = func(r io.Reader) (io.ReadCloser, error) {
			d, err := zstd.NewReader(r, zstd.WithDecoderConcurrency(1))
			if err != nil {
				return nil, err
			}

			return d.IOReadCloser(), nil
		}

	default:
		return resp, nil
	}

	resp.Body = &decoder{
		src:  resp.Body,
		open: open,
	}
	resp.Header.Del("Content-Encoding")
	resp.Header.Del("Content-Length")

	resp.ContentLength = -1
	resp.Uncompressed = true

	return resp, nil
}

// hasBody reports whether resp to req can have a body to decode: not a
// HEAD request, not a 204 or 304, not a declared empty one.
func hasBody(req *http.Request, resp *http.Response) bool {
	switch {
	case req.Method == http.MethodHead:
		return false
	case resp.StatusCode == http.StatusNoContent || resp.StatusCode == http.StatusNotModified:
		return false
	}

	return resp.ContentLength != 0
}

// CloseIdleConnections closes connections with no requests in flight.
func (t *Transport) CloseIdleConnections() {
	t.engine.CloseIdleConnections()
}

// Cookies returns the transport's cookie jar: Config.Cookies, or the one
// NewClient made; nil when it has none.
func (t *Transport) Cookies() *cookies.Jar {
	return t.jar
}

// openDeflate opens a Content-Encoding: deflate body as the browsers do:
// zlib-wrapped (RFC 1950) when its first two bytes are a zlib header (CM 8,
// CINFO at most 7, FCHECK), raw DEFLATE (RFC 1951) otherwise, which some
// servers send under that name.
func openDeflate(r io.Reader) (io.ReadCloser, error) {
	br := bufio.NewReader(r)

	hdr, err := br.Peek(2)
	if len(hdr) == 2 && hdr[0]&0x0f == 8 && hdr[0]>>4 <= 7 && (uint16(hdr[0])<<8|uint16(hdr[1]))%31 == 0 {
		return zlib.NewReader(br)
	}

	if err != nil && !errors.Is(err, io.EOF) {
		return nil, err
	}

	return flate.NewReader(br), nil
}

// A decoder closed after its compressed stream ended drains the rest of
// the body in the background before closing it: Brotli and zlib stop at
// the stream's end, often before the transport has seen the response's
// (HTTP/2 END_STREAM in a later empty DATA frame, HTTP/1.1's terminal
// chunk), and closing it there would cost an HTTP/2 RST_STREAM or the
// HTTP/1.1 connection, which browsers never spend on a finished response.
// The drain reads at most maxTrailing bytes and lasts at most drainTimeout;
// past either, the body is closed unfinished, as before.
//
// drainTimeout is short: a server that splits the end from the data sends
// it as its handler returns, milliseconds later, and a second covers that
// over a slow link while keeping the goroutine and the stream's buffers
// short-lived. A server that never ends the response is reset (HTTP/2,
// HTTP/3) or loses the connection (HTTP/1.1) a second after Close.
const (
	maxTrailing  = 4 << 10
	drainTimeout = time.Second
)

// decoder opens its decompressor on first Read, so RoundTrip never blocks
// on the body.
type decoder struct {
	src  io.ReadCloser
	open func(io.Reader) (io.ReadCloser, error)
	dec  io.ReadCloser
	err  error
	// ended: the compressed stream ended, the body may have more.
	ended  bool
	closed bool
	// drained is closed when Close's background drain has closed src; nil
	// when Close closed src itself.
	drained chan struct{}
}

func (d *decoder) Read(p []byte) (int, error) {
	if d.dec == nil && d.err == nil {
		dec, err := d.open(d.src)
		if err != nil {
			d.err = err
		} else {
			d.dec = dec
		}
	}

	if d.err != nil {
		return 0, d.err
	}

	n, err := d.dec.Read(p)
	if errors.Is(err, io.EOF) {
		d.ended = true
	}

	return n, err
}

// Close closes the body at once, unless the compressed stream ended: then
// it returns at once and drains the body in the background.
func (d *decoder) Close() error {
	if d.closed {
		return nil
	}

	d.closed = true

	if d.dec != nil {
		_ = d.dec.Close()
	}

	if !d.ended {
		return d.src.Close()
	}

	d.drained = make(chan struct{})

	go d.drain()

	return nil
}

// drain reads src to its end, maxTrailing bytes or drainTimeout, whichever
// comes first, and closes it. The timer's Close unblocks a Read waiting on
// a server that never ends the response.
func (d *decoder) drain() {
	defer close(d.drained)

	closeSrc := sync.OnceFunc(func() {
		_ = d.src.Close()
	})
	timer := time.AfterFunc(drainTimeout, closeSrc)

	_, _ = io.CopyN(io.Discard, d.src, maxTrailing)

	timer.Stop()
	closeSrc()
}
