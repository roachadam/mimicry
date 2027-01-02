# mimicry documentation

## Using mimicry

- [What mimicry does on the wire](concepts/what-mimicry-does.md)
- [How a request is built](concepts/how-a-request-is-built.md)
- [Cookies](concepts/cookies.md)
- [Client hints](concepts/client-hints.md)
- [Saving an identity](concepts/sessions.md)
- [Proxies](concepts/proxies.md)
- [CORS preflights](concepts/cors-preflights.md)
- [WebSockets](concepts/websockets.md)
- [HTTP/3](concepts/http3.md)
- [Client certificates](concepts/client-certificates.md)
- [Traffic](concepts/traffic.md)
- [Coming from tls-client](concepts/coming-from-tls-client.md)
- [With your HTTP library](concepts/third-party-clients.md)

## Evaluating it

- [Performance](performance.md): speed and memory compared with `net/http` and other clients.
- [Profile evidence](../profiles/EVIDENCE.md): what each built-in profile claims, and the test that checks it.
- [Licence](../README.md#licence): mimicry is MIT; code copied from other projects keeps its licence.

## Contributing

- [Refreshing profiles](refreshing-profiles.md): updating profiles for a new browser version.
- [Releasing](releasing.md): tagging a release, and how the Python and Node SDKs are built and published.
- [Capturing](capturing.md): capturing browsers and the harness tools.
- [CI](ci.md): the checks on pull requests and main, harness test tiers and shards, linting other platforms, vulnerabilities and dependencies.
- [Benchmarks](../internal/bench/README.md) and [measurement reports](../internal/harness/reports/).
- [AGENTS.md](../AGENTS.md): working conventions.
- Decisions, below. New records copy [`decisions/template.md`](decisions/template.md).

## Decisions

Each record explains why mimicry works the way it does, and what would reopen the question. Read the record before changing behaviour that looks odd.

### Design and API

| # | Decision | Status |
|---|---|---|
| [0001](decisions/0001-own-http-stack-thin-utls-fork.md) | Own HTTP/1.1 and HTTP/2 stack; uTLS as a thin fork | Amended by 0027 |
| [0002](decisions/0002-net-http-types.md) | `net/http` types in the API, no forked `net/http` | Accepted |
| [0018](decisions/0018-no-public-engine.md) | No public Engine interface | Amended by 0044 |
| [0019](decisions/0019-transport-is-one-browsing-entity.md) | A Transport is one browsing entity | Amended by 0040, 0044 |
| [0020](decisions/0020-connection-pool-package.md) | The connection pool is its own package | Amended by 0040 |
| [0029](decisions/0029-scope-what-gets-modelled.md) | Model what anti-bot systems check or users notice | Amended by 0036, 0037 |
| [0034](decisions/0034-request-plans.md) | Request plans: RoundTrip's path, without sending | Amended |
| [0041](decisions/0041-default-request-timeout.md) | `NewClient` times requests out after 30 s | Accepted |
| [0046](decisions/0046-response-decompression.md) | Responses are decoded whoever set `Accept-Encoding` | Accepted |
| [0069](decisions/0069-language-bindings.md) | Python and Node bindings through a per-process `mimicry-core` child: framed, multiplexed protocol with protobuf messages over a socketpair (anonymous pipes on Windows); Go's names in each SDK; callbacks as data plus `VerifyConnection`; no in-process cgo, daemon or local proxy | Amended (wire protocol, schema, Node and Python SDKs, release pipeline) |
| [0070](decisions/0070-traffic-meter.md) | `Config.Traffic`: bytes mimicry's sockets send and receive, by protocol, a counter per socket summed on read; per-host totals opt-in (a coalesced connection counts under the host it was dialed for); no per-request counts | Accepted |

### Profiles and evidence

| # | Decision | Status |
|---|---|---|
| [0003](decisions/0003-evidence-rule.md) | Browser wire captures are the evidence | Amended by 0035 |
| [0004](decisions/0004-complete-profile-files.md) | One complete profile file per browser version | Amended by 0035 |
| [0008](decisions/0008-unmeasured-is-an-error.md) | Asking for what was never measured is an error | Accepted |
| [0024](decisions/0024-clienthello-shape-in-profiles.md) | The ClientHello's whole shape is profile data | Amended |
| [0035](decisions/0035-version-policy-and-capture-inheritance.md) | Newest-version accessors, inherited captures; newest three supported (Safari: newest one), older deprecated | Amended by 0047, 0051, 0053, 2026-12-24, 2027-01-01 |
| [0044](decisions/0044-profile-fingerprint.md) | Transports find a shared profile by a hash of its content; profiles are read-only values, checked once per edit | Amended |
| [0047](decisions/0047-windows-profiles.md) | Windows profiles: `<browser>-<major>-windows`, `ChromeWindows()` and `FirefoxWindows()` | Amended by 0051; amended (Firefox on Windows) |
| [0051](decisions/0051-ios-safari-over-the-network.md) | Safari on an iPhone: the fingerprint captured on the iPhone, from the Mac; inherited from macOS Safari only where no difference shows | Amended by 0053 (the iPhone's header order is Safari's, not the platform's) |
| [0053](decisions/0053-chrome-on-ios.md) | Chrome on an iPhone: its own iPhone captures; inherited from Safari of its WebKit only where no difference shows | Amended (Firefox on an iPhone; `abandonOnTcp` derived) |
| [0058](decisions/0058-linux-profiles.md) | Linux profiles: Google's Chrome and Mozilla's Firefox, one profile each for every distribution, captured in WSL2 on Xvfb | Accepted |
| [0059](decisions/0059-edge-profiles.md) | Edge profiles: captured on their own, seeded from Chrome's, nothing inherited; `chromiumFullVersion` and `shared_second_long` for where Edge differs | Accepted |
| [0067](decisions/0067-brave-profiles.md) | Brave profiles: captured on their own, nothing inherited; Shields modelled: farbled Accept-Language (`context.acceptLanguageQ`), third-party cookies kept per site, no cross-site beacons (`context.blocksCrossSiteBeacons`) | Amended (path move after 4 PTOs, as Chrome's) |
| [0071](decisions/0071-fetched-browser-builds.md) | Refreshes capture each vendor's own build, fetched by version (newest stable by default), checked against its SHA-256 and code signature and pinned, not the installed browser; macOS Safari on the second Mac | Accepted |
| [0072](decisions/0072-firefox-without-happy-eyeballs.md) | Mimicry does not model the QUIC connections Firefox's Happy Eyeballs opens and drops; the pages that measure resumption and recovery are captured with it off | Accepted |

### Requests and headers

| # | Decision | Status |
|---|---|---|
| [0005](decisions/0005-request-kinds-api.md) | Request kinds: defaults exact, deviations visible | Amended by 0036, 0039 |
| [0006](decisions/0006-header-order-variants.md) | Header order: a default per kind plus measured variants | Amended by 0021, 0076 |
| [0007](decisions/0007-navigation-stays-top-level.md) | The navigation stays the profile's top-level request | Accepted |
| [0015](decisions/0015-non-secure-origins.md) | Requests to non-secure origins as captured | Accepted |
| [0016](decisions/0016-literal-urls-no-https-upgrade.md) | Requests go to the URL given; no HTTPS upgrades or HSTS by default | Accepted |
| [0017](decisions/0017-cors-preflights.md) | CORS preflights as the browser sends them | Accepted |
| [0021](decisions/0021-page-headers-hash-table-order.md) | Page-set headers in the browser's hash-table order | Amended (no API for the page's header order) |
| [0022](decisions/0022-redirects-as-the-browser-follows-them.md) | Redirects follow the browser's rules, inside the Transport | Amended |
| [0030](decisions/0030-header-placement.md) | Header placement: move one header, keep the browser's order | Accepted |
| [0048](decisions/0048-cookie-twins.md) | Cookie twins of the redirect scenarios measure each hop's `cookie` slot | Accepted |
| [0054](decisions/0054-empty-request-bodies.md) | Requests without a body: `content-length: 0` and the stream's end from a measured `emptyBody`, as before where none is measured | Accepted |
| [0055](decisions/0055-client-hints-opt-in.md) | Chrome's client hints opt-in: `Accept-CH` stored per origin, the `Critical-CH` restart, `Clear-Site-Data`, captured machines' values, delegation stated per request | Accepted |
| [0057](decisions/0057-url-parsing-measured.md) | URLs take the form the `urls` capture measures (`'` in a query, paths, IPv4 forms); browser differences in the profile's `urls` | Amended |
| [0076](decisions/0076-range-requests.md) | A fetch() or XHR carrying `Range` takes its kind's Range variant (`range` capture): `Accept-Encoding: identity`, `Range` where the browser puts it; none measured is `ErrNotMeasured`, but on a deprecated profile | Accepted |
| [0077](decisions/0077-multipart-form-data.md) | `NewMultipartWriter` writes a multipart/form-data body as the browser does: the boundary from the profile's `multipart` (`multipart` capture), the parts as the HTML standard encodes them; the SDKs encode FormData with it; none measured is `ErrNotMeasured` (Go) or the runtime's encoding (SDKs) | Accepted |

### Cookies

| # | Decision | Status |
|---|---|---|
| [0009](decisions/0009-own-cookie-jar.md) | mimicry's own cookie jar, driven by the transport | Accepted |
| [0012](decisions/0012-cookie-rules-in-profiles.md) | Browser cookie rules as a profile section | Amended by 0048 |
| [0031](decisions/0031-cookies-for-any-site.md) | Seeding cookies from strings, and cookies for any site | Accepted |

### Connections and TLS

| # | Decision | Status |
|---|---|---|
| [0010](decisions/0010-dial-context.md) | `Config.DialContext` for the TCP connection | Accepted |
| [0011](decisions/0011-connection-partitioning.md) | Partition connections only where a rule is measured | Amended by 0029; amended (top-level-site partitioning measured; the Alt-Svc cache) |
| [0013](decisions/0013-tls-resumption.md) | TLS session resumption as the browser does it | Amended by 0062 |
| [0023](decisions/0023-connection-limits-and-coalescing.md) | Per-host HTTP/1.1 limit and HTTP/2 coalescing, per browser | Amended by 0037, 0064 |
| [0032](decisions/0032-certificate-pinning.md) | Certificate pinning and VerifyConnection on every handshake | Accepted |
| [0037](decisions/0037-coalescing-opt-out.md) | Options to disable HTTP/2 coalescing and change the per-host limit | Accepted |
| [0040](decisions/0040-idle-connection-cleanup.md) | Idle connections close after a timeout | Amended |
| [0042](decisions/0042-http2-opening-records.md) | The HTTP/2 opening is grouped into TLS records as the browser does | Amended (preconnected connections kept not planned) |
| [0052](decisions/0052-http1-upload-records.md) | HTTP/1.1 requests are cut into TLS records as the browser does; no dynamic record sizing | Accepted |
| [0056](decisions/0056-local-addresses.md) | `Config.LocalAddrs` binds TCP, HTTP/3 and SOCKS5 relays to one address per family | Accepted |
| [0061](decisions/0061-tls-key-log.md) | `Config.KeyLogWriter` writes TLS secrets on request; `SSLKEYLOGFILE` is never read | Accepted |
| [0062](decisions/0062-saved-tls-tickets.md) | Session tickets shared and saved on request (`Config.Tickets`), one browser per cache; proxies named by a hash, swept proxies' tickets dropped | Accepted |
| [0064](decisions/0064-client-certificates.md) | Client certificates as each browser sends them: `tls.clientAuth` (schemes, resumption, Chrome's dropped first connection), unmeasured is `ErrNotMeasured` | Accepted |
| [0068](decisions/0068-real-ech.md) | Real ECH from DNS HTTPS records, as each browser sends it (`tls.realEch`, hellogen from the `ech` capture): the browser's config, suite, inner hello and reconnection; GREASE over QUIC, through proxies and where not measured | Accepted |
| [0074](decisions/0074-bounded-per-origin-state.md) | Per-origin state of a long-lived Transport is bounded (4,096 origins, least recently used out; in-use entries kept; Brave q hashed, not stored) | Accepted |
| [0075](decisions/0075-hpack-index-limit-and-header-frames.md) | HPACK's indexing limit (`http2.hpack.indexLimitPercent`, a share of the table, rounded down) and the longest HEADERS or CONTINUATION frame (`http2.maxHeaderFrame`) are profile data, measured by the HPACK scenarios | Amended (rounding and table sizes; Windows, Linux, Edge, Brave, the iPhone) |

### Proxies and WebSockets

| # | Decision | Status |
|---|---|---|
| [0014](decisions/0014-proxies.md) | Proxies as the browser uses them | Amended by 0038, 0039, 0040, 0063, 0065, 0066 |
| [0025](decisions/0025-websockets.md) | WebSockets as each browser opens and frames them | Amended |
| [0033](decisions/0033-proxy-errors.md) | Proxy failures are a `*ProxyError` | Amended by 0039 |
| [0038](decisions/0038-http3-over-socks5.md) | HTTP/3 through SOCKS5 on request; never a datagram around a proxy | Amended by 0066 |
| [0039](decisions/0039-proxy-credentials-up-front.md) | Proxy credentials sent up front by default | Accepted |
| [0063](decisions/0063-socks4-proxies.md) | SOCKS4 and SOCKS4A proxies as Chrome, Firefox and Safari send them (`proxy.socks4`, hellogen); Safari's through a hidden system setting; captured profiles only | Accepted |
| [0065](decisions/0065-https-proxies.md) | `https://` proxies: the profile's hello to the proxy, CONNECT over HTTP/2 streams or HTTP/1.1 as the proxy picks (`proxy.https`, hellogen), unmeasured is `ErrNotMeasured` | Amended by 0066 |
| [0066](decisions/0066-http3-over-connect-udp.md) | HTTP/3 through HTTP proxies on request (`Config.ConnectUDPProxy`): CONNECT-UDP to a proxy over HTTP/3 with QUIC DATAGRAM frames, as the MASQUE services offer it; the site's QUIC unchanged | Accepted |

### HTTP/3 and QUIC

| # | Decision | Status |
|---|---|---|
| [0026](decisions/0026-http3-capture.md) | HTTP/3 is captured from the client's own packets | Accepted |
| [0027](decisions/0027-quic-base.md) | QUIC from a copy of x/net/quic; HTTP/3 and QPACK written for mimicry | Amended by 0073; amended (fix the copy) |
| [0028](decisions/0028-quic-failure-model.md) | QUIC and HTTP/3 fail as each browser's do | Amended by 0036; amended (a server that disables migration; what counts as an abandoned attempt) |
| [0036](decisions/0036-fast-quic-fallback.md) | Fast QUIC fallback by default, the browser's timing on request | Amended (fast mode only where it can differ) |
| [0043](decisions/0043-http3-ack-rate-opt-in.md) | HTTP/3 keeps Chrome's ACK rate unless configured | Amended (Firefox's ACK after a quiet spell; out-of-order ACKs not counted) |
| [0045](decisions/0045-udp-receive-buffer-default.md) | QUIC sockets ask for Chrome's 1 MB receive buffer by default | Accepted |
| [0049](decisions/0049-streams-blocked.md) | STREAMS_BLOCKED as each browser sends it | Amended (frames beyond the browser's, by burst) |
| [0050](decisions/0050-quic-resumption-and-dial-delays.md) | QUIC resumption by `quic.zeroRtt` alone; dial delays per kind; close on GOAWAY | Amended by 0058 |
| [0060](decisions/0060-qpack-remembered-settings.md) | QPACK on a resumed connection uses the SETTINGS remembered with its ticket; `http3.qpack.resumed` | Amended (a late fetch; older versions measured) |
| [0073](decisions/0073-cubic-and-send-pacing.md) | Uploads over HTTP/3 back off by CUBIC and are paced as Chromium paces; the stream buffer follows the window | Accepted |
| [0078](decisions/0078-lowered-limits-after-0rtt.md) | A server that lowers its limits after accepting 0-RTT: each browser's close (`quic.loweredLimits`, `h3-lowered` captures), the request again over TCP; not measured keeps the larger limits | Accepted |
