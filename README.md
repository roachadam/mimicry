# mimicry

[![License](https://img.shields.io/github/license/roachadam/mimicry)](LICENSE)
[![CI](https://img.shields.io/github/actions/workflow/status/roachadam/mimicry/ci.yml?branch=main&label=CI&logo=github)](https://github.com/roachadam/mimicry/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/roachadam/mimicry.svg)](https://pkg.go.dev/github.com/roachadam/mimicry)
[![PyPI](https://img.shields.io/pypi/v/mimicry-http?logo=pypi&logoColor=white)](https://pypi.org/project/mimicry-http/)
[![Python](https://img.shields.io/badge/python-%3E%3D3.11-blue?logo=python&logoColor=white)](bindings/python)
[![npm](https://img.shields.io/npm/v/mimicry-http?logo=npm)](https://www.npmjs.com/package/mimicry-http)
[![Node](https://img.shields.io/node/v/mimicry-http?logo=nodedotjs&logoColor=white)](bindings/node)

A Go HTTP client, with Python and Node SDKs, that sends requests the way Chrome, Firefox, Safari, Edge and Brave do: the TLS handshake, HTTP/2 and HTTP/3, the headers and their order, cookies and redirects.

> [!WARNING]
> Pre-release. The API may change before 1.0. Pin a version and test it on your own workload.

```sh
go get github.com/roachadam/mimicry   # Go 1.27.5 or later
```

```go
client, err := mimicry.NewClient(mimicry.Config{
	Profile: profiles.ChromeMacOS(),
})
if err != nil {
	log.Fatal(err)
}

// A plain request is a page load, as if typed into the address bar.
page, _ := http.NewRequest("GET", "https://www.shop.example/p/42", nil)
resp, err := client.Do(page)

// A fetch() from that page: Origin, Referer, sec-fetch-* and cookies follow.
api, _ := http.NewRequest("GET", "https://www.shop.example/api/stock/42", nil)
resp, err = client.Do(mimicry.As(api, mimicry.Fetch))
```

[Coming from tls-client](docs/concepts/coming-from-tls-client.md) · [What it sends](docs/concepts/what-mimicry-does.md) · [Performance](docs/performance.md) · [All docs](docs/README.md)

## Python and Node

The same client from Python and Node: each starts mimicry built as a small static program (`mimicry-core`) shipped in the package, with no cgo, no install scripts and nothing downloaded at run time. Requests are byte-identical to the Go client's, and CI checks it.

```sh
pip install mimicry-http   # Python 3.11 or later; import mimicry
npm install mimicry-http   # Node 22.12+ or 24+
```

Linux (glibc and musl), macOS 13+ and Windows, x64 and arm64. Each version is published from this repository's release workflow with provenance ([checking a release](docs/releasing.md#checking-a-release)). Usage: [Python](bindings/python/README.md) · [Node](bindings/node/README.md)

## Integrations

Keep the HTTP library you already use and send its requests through mimicry:

- **Python:** `mimicry-http[requests]` and `mimicry-http[httpx]` extras add
  `MimicryAdapter` (`requests.Session.mount`), `MimicryTransport` and
  `AsyncMimicryTransport` (`httpx.Client` / `httpx.AsyncClient`). See
  [Python adapters](bindings/python/README.md#use-it-with-requests-or-httpx).
- **Node:** `createFetch(client)` returns a global `fetch`-compatible
  function; `mimicry-http/axios` exports `createAxiosAdapter`. See
  [Node adapters](bindings/node/README.md#use-it-with-fetch-or-axios).
- **Go:** `mimicry.Transport` is an `http.RoundTripper` for any library that
  accepts one, such as Colly and resty. See
  [With your HTTP library](docs/concepts/third-party-clients.md).

## Why mimicry

- **The whole browser, not just the TLS hello.** You say what a request is (a page load, a `fetch()`, an image) and mimicry sends what the browser would.
- **Built from real browsers.** Every profile comes from captures of the real browser, and the tests replay those captures on every change.
- **Fast.** Over HTTP/2 it serves 49% more requests per second than tls-client, with 28% less CPU, and a client costs about 1 µs to build. It's a plain `*http.Client`.

## Browsers

| Platform | Browser | Newest | Pinned versions |
|---|---|---|---|
| macOS | Chrome | `profiles.ChromeMacOS()` | `Chrome159MacOS()`, `Chrome158MacOS()`, `Chrome157MacOS()`, `Chrome156MacOS()`, `Chrome155MacOS()` |
| | Firefox | `profiles.FirefoxMacOS()` | `Firefox162MacOS()`, `Firefox161MacOS()`, `Firefox160MacOS()`, `Firefox159MacOS()`, `Firefox158MacOS()` |
| | Safari | `profiles.SafariMacOS()` | `Safari27MacOS()`, `Safari26MacOS()` |
| | Edge | `profiles.EdgeMacOS()` | `Edge159MacOS()`, `Edge158MacOS()`, `Edge157MacOS()` |
| | Brave | `profiles.BraveMacOS()` | `Brave159MacOS()`, `Brave158MacOS()`, `Brave157MacOS()` |
| Windows | Chrome | `profiles.ChromeWindows()` | `Chrome159Windows()`, `Chrome158Windows()`, `Chrome157Windows()`, `Chrome156Windows()` |
| | Firefox | `profiles.FirefoxWindows()` | `Firefox162Windows()`, `Firefox161Windows()`, `Firefox160Windows()`, `Firefox159Windows()`, `Firefox158Windows()` |
| | Edge | `profiles.EdgeWindows()` | `Edge159Windows()`, `Edge158Windows()`, `Edge157Windows()` |
| | Brave | `profiles.BraveWindows()` | `Brave159Windows()`, `Brave158Windows()`, `Brave157Windows()` |
| Linux | Chrome | `profiles.ChromeLinux()` | `Chrome159Linux()`, `Chrome158Linux()`, `Chrome157Linux()` |
| | Firefox | `profiles.FirefoxLinux()` | `Firefox162Linux()`, `Firefox161Linux()`, `Firefox160Linux()`, `Firefox159Linux()`, `Firefox158Linux()` |
| | Edge | `profiles.EdgeLinux()` | `Edge159Linux()`, `Edge158Linux()`, `Edge157Linux()` |
| | Brave | `profiles.BraveLinux()` | `Brave159Linux()`, `Brave158Linux()`, `Brave157Linux()` |
| iPhone | Chrome | `profiles.ChromeIOS()` | `Chrome160IOS()`, `Chrome157IOS()` |
| | Firefox | `profiles.FirefoxIOS()` | `Firefox162IOS()`, `Firefox159IOS()` |
| | Safari | `profiles.SafariIOS()` | `Safari27IOS()`, `Safari26IOS()` |

The newest three versions of each browser and platform are supported; Safari is supported only at its newest version. Older profiles stay in the repo marked deprecated: they keep working, but are snapshots that may drift from the real browser and do not get fixes that need new captures. What each profile covers, and where it falls short, is in [`profiles/EVIDENCE.md`](profiles/EVIDENCE.md).

Profiles are named for the browser's version, not the operating system's. Where the operating system builds the connection (Safari, and Chrome and Firefox on iPhone, which use Apple's WebKit and network stack), a profile matches the OS it was captured on: `chrome-160-ios` and `firefox-162-ios` were captured on iOS 27.3.1, `chrome-157-ios` and `firefox-159-ios` on iOS 27.2 (Firefox's user agent says Safari's frozen `18_7`, so it doesn't show). Changing a profile's user agent to a newer Chrome or Firefox is safe; changing its iOS version is safe within the same major version only, since iOS 26 and 27 differ over QUIC.

To customise a profile, edit a copy once and reuse it:

```go
german := profiles.ChromeMacOS().With(func(s *profile.Spec) {
	// change anything in s
})
```

Headers that differ per client, like `Accept-Language`, go in `Config.Header` instead. Runnable examples: [`profile/example_test.go`](profile/example_test.go).

## Common tasks

Runnable examples are in [`example_test.go`](example_test.go).

- **Other request kinds:** `Script`, `Style`, `Image`, `XHR` and more work like `Fetch`. `mimicry.With` sets the page a request comes from.
- **Cookies:** each client has a jar with the browser's rules. [Cookies](docs/concepts/cookies.md)
- **Saving an identity:** cookies, Alt-Svc, client hints and TLS session tickets (`Config.Tickets`) save and load as JSON, to carry an identity to another process. [Saving an identity](docs/concepts/sessions.md)
- **Client hints:** Chrome profiles honour a site's `Accept-CH`, `Critical-CH` and `Clear-Site-Data` as Chrome does, with no setup. `Config.ClientHintStore` keeps (and saves) each site's opt-in, `Config.ClientHints` picks the machine the hints describe (`profiles.RandomMachine("windows")`), and `Request.ClientHints` says when a page delegates its hints to another origin. [Client hints](docs/concepts/client-hints.md)
- **Proxies:** `http`, `https`, `socks5`, `socks5h`, `socks4` and `socks4a` (each for the profiles captured with it), chosen per request with `Config.Proxy`. [Proxies](docs/concepts/proxies.md)
- **Bandwidth:** `Config.Traffic` counts the bytes sent and received, by protocol and optionally by host and proxy, HTTP/3 and the traffic mimicry makes on its own included. [Traffic](docs/concepts/traffic.md)
- **Your own headers:** they go where a page's script would put them. [How a request is built](docs/concepts/how-a-request-is-built.md)
- **Form uploads:** `mimicry.NewMultipartWriter` writes a multipart/form-data body with the profile's browser's boundary and escapes, where `mime/multipart` writes Go's; the Node and Python SDKs use it for FormData and file uploads. [A form's body](docs/concepts/how-a-request-is-built.md#a-forms-body-multipartform-data)
- **Certificate pins:** `go run github.com/roachadam/mimicry/cmd/pins https://example.com/`, then `Config.Pins`.
- **Client certificates (mutual TLS):** `Config.GetClientCertificate` answers a server that asks, signed and resumed as the profile's browser does (Chrome and Edge also drop the first connection a host asks on, as the browsers do). [Client certificates](docs/concepts/client-certificates.md)
- **WebSockets and HTTP/3** need no setup. [WebSockets](docs/concepts/websockets.md) · [HTTP/3](docs/concepts/http3.md)
- **Encrypted Client Hello** needs no setup either: desktop Chrome, Edge and Brave from 157 and desktop Firefox from 159 (158 on Linux) look up each host's DNS HTTPS record (through `Config.Resolver`) and, where it carries an ECH config, send real ECH as the browser does; other hosts, and connections through proxies or over HTTP/3, get GREASE ECH. [Encrypted Client Hello](docs/concepts/what-mimicry-does.md#encrypted-client-hello)

A request the profile can't describe fails with `mimicry.ErrNotMeasured` before anything is sent, rather than guessing.

## Deviations from the browser

By default mimicry behaves like the browser, except for six defaults that save time or memory:

| Default | To get the browser's behaviour |
|---|---|
| Falls back to TCP soon when QUIC fails; browsers can wait 4–5 s ([0036](docs/decisions/0036-fast-quic-fallback.md)) | `Config.BrowserQUICFallback` |
| Opens a QUIC connection at once; Safari and Firefox wait a few ms first ([0050](docs/decisions/0050-quic-resumption-and-dial-delays.md)) | `Config.BrowserDialDelay` |
| Sends proxy credentials with the first request; only the proxy sees it ([0039](docs/decisions/0039-proxy-credentials-up-front.md)) | `Config.BrowserProxyAuth` |
| A 30 s timeout per request ([0041](docs/decisions/0041-default-request-timeout.md)) | `Config.Timeout` |
| Closes connections idle for 90 s ([0040](docs/decisions/0040-idle-connection-cleanup.md)) | `Config.IdleConnTimeout` |
| Forgets proxies beyond the 1,024 most recently used ([0040](docs/decisions/0040-idle-connection-cleanup.md)) | None; `Config.MaxIdleProxies` keeps fewer |

These options do what no browser does, and are off by default:

| Option | What it does | What a server can see |
|---|---|---|
| `Config.DisableCoalescing` | One HTTP/2 connection per host ([0037](docs/decisions/0037-coalescing-opt-out.md)) | More connections than a browser opens |
| `Config.MaxConnsPerHost` | More than 6 HTTP/1.1 connections per host ([0037](docs/decisions/0037-coalescing-opt-out.md)) | More connections than a browser opens |
| `Config.HTTP3OverSOCKS5` | HTTP/3 through SOCKS5 proxies ([0038](docs/decisions/0038-http3-over-socks5.md)) | HTTP/3 from a proxy address |
| `Config.ConnectUDPProxy` | HTTP/3 through HTTP proxies, by CONNECT-UDP (MASQUE) to a proxy over HTTP/3 ([0066](docs/decisions/0066-http3-over-connect-udp.md)) | HTTP/3 from a proxy address; the proxy sees the target and larger QUIC packets than the browser's |
| `Config.HTTP3ACKEvery` | Fewer QUIC acknowledgements, for bulk downloads ([0043](docs/decisions/0043-http3-ack-rate-opt-in.md)) | An unusual ACK rate |

mimicry sends what a browser sends around your requests (redirects, CORS preflights, connection reuse and resumption) but never loads a page's images or scripts or runs JavaScript. [What mimicry does](docs/concepts/what-mimicry-does.md)

## Limits

- No iPad or Android profiles yet. Windows profiles are from Windows 10 x64. Linux profiles are Google's Chrome, Mozilla's Firefox, Microsoft's Edge and Brave's browser on x86-64; a distribution's own build of any (Fedora's Firefox, Debian's ESR, a packaged Chromium) is a different browser.
- The TCP/IP fingerprint is your machine's (or your proxy's), not the browser's.
- Encrypted Client Hello needs mimicry's own DNS HTTPS lookup, in plain DNS to the system's nameservers (or `Config.Resolver`'s `Dial`), never `Config.DialContext`. It is never sent over HTTP/3, and HTTPS records never move a site to HTTP/3, where Chrome and Firefox go to QUIC at once for a record naming `h3`.
- One `Transport` acts as one browser tab: give parallel tasks and different sites one each. They can share a cookie jar.
- HTTP/3 ignores `Config.DialContext`; bind it with `Config.LocalAddrs`, which sets the local address of TCP and HTTP/3 alike. Proxied requests use HTTP/1.1 or HTTP/2, as in browsers. `https://` proxies take `https://` URLs only (Chrome, Edge and Firefox profiles; Safari's refuse them), and never HTTP/3.
- Headers you set are sent as set, even ones a page couldn't set, which can make a request look less like the browser's.

## Performance

On a Linux host (Intel Core i5-13500), against `net/http`, tls-client, httpcloak and azuretls:

- Against tls-client: 49% more requests per second over HTTP/2 with 28% less CPU, and 9% more over HTTP/1.1 with 15% less CPU.
- Against `net/http` over HTTP/2: 8% more requests per second, with 11% less CPU.
- 100 clients, each through its own proxy: 38 KB of memory per client over HTTP/2, against tls-client's 66 KB.

![Requests per second for each client at every load point, per protocol, mimicry highlighted](docs/perf/throughput.svg)

Details, method, and where mimicry is slower: [docs/performance.md](docs/performance.md).

## Contributing

See [`CONTRIBUTING.md`](CONTRIBUTING.md). [`AGENTS.md`](AGENTS.md) has the conventions and commands, [`docs/refreshing-profiles.md`](docs/refreshing-profiles.md) how profiles are captured, [`docs/releasing.md`](docs/releasing.md) how a release is built and published, and [`docs/README.md`](docs/README.md) indexes everything else.

## Licence

MIT, see [`LICENSE`](LICENSE). Some code is copied from other projects and keeps its own licence:

| Path | From | Licence |
|---|---|---|
| `internal/quic/` | `golang.org/x/net` v0.61.0, modified ([`UPSTREAM.md`](internal/quic/UPSTREAM.md)) | BSD-3-Clause and patent grant: [`LICENSE`](internal/quic/LICENSE), [`PATENTS`](internal/quic/PATENTS) |
| `internal/zdeflate/` | zlib 1.3.1, Chromium's zlib and zlib-rs 0.6.3, ported to Go and altered | zlib licence and BSD-3-Clause: [`LICENSE-zlib`](internal/zdeflate/LICENSE-zlib), [`LICENSE-chromium`](internal/zdeflate/LICENSE-chromium), [`LICENSE-zlib-rs`](internal/zdeflate/LICENSE-zlib-rs) |
| `internal/harness/cmd/releasewatch/testdata/root_store-152.0.7977.85.textproto` | Chromium's `net/data/ssl/chrome_root_store/root_store.textproto` at 152.0.7977.85, a test fixture, unmodified | BSD-3-Clause: [`LICENSE-chromium`](internal/harness/cmd/releasewatch/testdata/LICENSE-chromium) |

Every Go dependency is under a permissive licence (MIT, BSD-3-Clause or Apache-2.0).

Thanks to [tls-client](https://github.com/bogdanfinn/tls-client), [uTLS](https://github.com/refraction-networking/utls), [httpcloak](https://github.com/sardanioss/httpcloak) and [azuretls-client](https://github.com/Noooste/azuretls-client) for the ideas and groundwork.
