# mimicry for Python

[![License](https://img.shields.io/github/license/roachadam/mimicry)](https://github.com/roachadam/mimicry/blob/main/LICENSE)
[![CI](https://img.shields.io/github/actions/workflow/status/roachadam/mimicry/ci.yml?branch=main&label=CI&logo=github)](https://github.com/roachadam/mimicry/actions/workflows/ci.yml)
[![PyPI](https://img.shields.io/pypi/v/mimicry-http?logo=pypi&logoColor=white)](https://pypi.org/project/mimicry-http/)
[![Python](https://img.shields.io/badge/python-%3E%3D3.11-blue?logo=python&logoColor=white)](https://pypi.org/project/mimicry-http/)

HTTP requests the way Chrome, Firefox, Safari, Edge and Brave send them (the TLS handshake, HTTP/2 and HTTP/3, the headers and their order, cookies and redirects), from Python. This is the Python SDK of [mimicry](https://github.com/roachadam/mimicry), a Go library: each Python process starts its own `mimicry-core`, mimicry built as a small static program shipped inside the wheel, and talks to it over a socketpair (two anonymous pipes on Windows). Why it is built this way, and what was measured, is in [decision 0069](https://github.com/roachadam/mimicry/blob/main/docs/decisions/0069-language-bindings.md).

> [!WARNING]
> Pre-release: the API may change before 1.0. The distribution is `mimicry-http`, the import name `mimicry`. Each version is published from this repository's release workflow with PyPI attestations ([releasing](https://github.com/roachadam/mimicry/blob/main/docs/releasing.md#checking-a-release)).

Python 3.11 or later, on Linux (glibc or musl), macOS 13 or later, and Windows; x86-64 and arm64. The one dependency is `protobuf` (6.30 or later). HTTPS needs the system's root certificates: a slim container image without them (`/etc/ssl/certs` missing) needs the `ca-certificates` package.

```sh
pip install mimicry-http
```

## Quick start

```python
import mimicry
from mimicry import Config, Kind, Request, profiles

client = mimicry.new_client(Config(profile=profiles.chrome_macos()))

# A plain request is a page load, as if typed into the address bar.
page = client.do(Request("GET", "https://www.shop.example/p/42"))
html = page.read()

# A fetch() from that page: Origin, Referer, sec-fetch-* and cookies follow.
api = Request("GET", "https://www.shop.example/api/stock/42")
resp = client.do(mimicry.as_kind(api, Kind.FETCH))
```

The same with asyncio, from `mimicry.aio` (every name is the same; the calls are awaited):

```python
from mimicry import Config, Kind, Request, aio, as_kind, profiles


async def main() -> None:
    async with await aio.new_client(Config(profile=profiles.chrome_macos())) as client:
        page = await client.do(Request("GET", "https://www.shop.example/p/42"))
        html = await page.read()
        resp = await client.do(as_kind(Request("GET", "https://www.shop.example/api/stock/42"), Kind.FETCH))
        async for chunk in resp.aiter_bytes():
            ...
```

A request the profile can't describe fails with `NotMeasuredError` before anything is sent, rather than guessing.

A client made with a deprecated profile (older than the newest three versions of its browser on its platform; Safari's newest only) still works, and warns once per profile with `mimicry.DeprecatedProfileWarning`: the profile is a snapshot that is no longer refreshed. `list_profiles().supported` lists the rest.

## Go's names

The SDK uses mimicry's Go names in Python casing, so [the Go guides](https://github.com/roachadam/mimicry/blob/main/docs/README.md) apply as they are. Three Go names are Python keywords or clash, and change:

| Go | Python |
|---|---|
| `mimicry.NewClient(cfg)`, `NewTransport(cfg)` | `mimicry.new_client(config)`, `new_transport(config)` |
| `client.Do(req)`, `transport.RoundTrip(req)` | `client.do(req)`, `transport.round_trip(req)` |
| `mimicry.Config{DialTimeout: 10 * time.Second, DisableHTTP3: true}` | `Config(dial_timeout=10, disable_http3=True)` (durations in seconds or `timedelta`) |
| `profiles.ChromeMacOS()`, `profiles.ByName("chrome-159-macos")` | `profiles.chrome_macos()` (the newest the core has), `"chrome-159-macos"` |
| `mimicry.Fetch`, `AsyncScript`, ... | `Kind.FETCH`, `Kind.ASYNC_SCRIPT`, ... |
| `mimicry.As(req, k)` | `as_kind(req, k)` |
| `mimicry.With(req, mimicry.Request{From: page, Kind: k})` | `with_options(req, Options(page=page, kind=k))` |
| `mimicry.Exact(req)`, `HeaderOrderKey` | `exact(req)`, `Request(..., header_order=[...])` |
| `Transport.Plan(req)` | `client.plan(req)` / `transport.plan(req)`: what would be sent, `str()` is Go's `Plan.String()` |
| `Transport.DialWebSocket(ctx, url, WebSocketOptions{From, Protocols})` | `client.dial_websocket(url, WebSocketOptions(page=, protocols=))` |
| `ws.ReadMessage`, `WriteMessage`, `Close(code, reason)` | `ws.read_message()`, `write_message(MessageType.TEXT, data)`, `close(code, reason)` |
| `jar.WriteJSON(w)` / `ReadJSON(r)` (`cookies.Jar`, `TicketCache`, `AltSvcCache`, `ClientHintStore`) | `write_json(path_or_file)` / `read_json(path_or_file)` |
| `mimicry.NewTrafficMeter(TrafficOptions{ByHost: true})`, `meter.Snapshot()` / `Reset()` | `new_traffic_meter(by_host=True)`, `meter.snapshot()` / `reset()`: a `Traffic`, its `by_host` a `dict[Peer, Bytes]` |
| `mimicry.NewMultipartWriter(w, p)`, `WriteField`, `CreateFormFile` | `encode_multipart(profile, [MultipartField(name, value), MultipartFile(name, filename, content, content_type)])`: the `Content-Type` and the body |
| `context.Context` | `Request(timeout=...)`, and asyncio cancellation |

A `Request` is `Request(method, url, headers=, body=, ...)`; `headers` is a mapping or `(name, value)` pairs, a value of `None` removing a header the profile would send (as an empty Go `Header` entry does). A `body` of bytes is sent whole and sent again on a redirect that keeps it; an iterable of bytes (an async iterable in the async API) is streamed, and cannot be.

`encode_multipart(profile, parts)` writes a multipart/form-data body as the profile's browser writes FormData ([decision 0077](https://github.com/roachadam/mimicry/blob/main/docs/decisions/0077-multipart-form-data.md)):

- A `MultipartFile`'s content is bytes, or a binary file read from where it is: `size` bytes, or to its end. A file that cannot seek (a pipe) needs `size`; without it, `ValueError`.
- A profile without the multipart capture raises `NotMeasuredError`.
- A body over 64 MiB, the core's bound, raises `TooLargeError`: before any file is read when the text and file sizes alone pass it.
- A core older than protocol 1.2 raises `InvalidError`. `Core.protocol_minor` is the core's.

Callbacks are data, as decision 0069 lists: `proxy=` (a URL, per client or per `Request`), `connect_udp_proxy=`, `client_certificates=` (PEM bytes per host), `key_log_file=`, `dns_server=`, `follow_redirects=`/`max_redirects=` on `new_client`. Two are callables:

- `Config(verify_connection=fn)`: `fn(state: ConnectionState)` sees each verified TLS connection; raising rejects it (the request fails with `VerifyError`). In the async API it may be a coroutine function. `fetch_pins` ignores it (and `pins`), as Go's `FetchPins` does.
- `new_jar(on_set_cookie=fn)`: `fn(event: SetCookieEvent)` for each Set-Cookie line the jar receives.

In the sync API both run on worker threads (never the SDK's own), so they may block and call the SDK.

## Use it with requests or httpx

Adapters let existing code keep its library and send through mimicry. The
adapter's dependency is an optional extra, imported only when its module is:

```sh
pip install "mimicry-http[requests]"   # or "mimicry-http[httpx]"
```

`MimicryAdapter` is a `requests.adapters.BaseAdapter`; mount it on a
`Session` for both schemes:

```python
import mimicry
import requests
from mimicry import Config, Kind, profiles
from mimicry.requests_adapter import MimicryAdapter

transport = mimicry.new_transport(Config(profile=profiles.chrome_macos()))
session = requests.Session()
adapter = MimicryAdapter(transport)
session.mount("https://", adapter)
session.mount("http://", adapter)
resp = session.get("https://www.shop.example/api/stock/42")
```

`MimicryTransport` and `AsyncMimicryTransport` are `httpx.BaseTransport` and
`httpx.AsyncBaseTransport`:

```python
import httpx
from mimicry import Config, profiles
from mimicry.httpx_adapter import AsyncMimicryTransport, MimicryTransport

with httpx.Client(transport=MimicryTransport(Config(profile=profiles.chrome_macos()))) as client:
    resp = client.get("https://www.shop.example/api/stock/42")

async with httpx.AsyncClient(transport=AsyncMimicryTransport(Config(profile=profiles.chrome_macos()))) as client:
    resp = await client.get("https://www.shop.example/api/stock/42")
```

Both take a `mimicry.Transport` (`aio.AsyncTransport` for the async one) or a
`Config` to make one from, and close the transport when the library closes
them. Requests are sent as `Kind.FETCH`, like an API call; pass
`kind=Kind.NAVIGATE` to the adapter or transport for a page load.

What is kept:

- **Cookies and redirects** stay with `requests.Session` / `httpx.Client`:
  the adapter sends one hop and returns the response, and the library's jar
  and redirect rules run as usual (mimicry's `Config.cookies` is not used).
- **Streaming bodies** both ways: a file-like or iterable request body
  (httpx's `ByteStream` or streaming stream) and response `iter_content` /
  `iter_bytes` / `aiter_bytes` stream through without buffering.
- **Headers:** the library's own defaults (`User-Agent`, `Accept`,
  `Accept-Encoding`, `Connection`) are not forwarded, so the profile's
  browser headers win; headers you set pass through. `Host` comes from the
  URL, not the library's header.
- **Timeouts:** both libraries bound each phase; mimicry bounds the whole
  call, request and response bodies included. Both adapters give mimicry
  `connect + read`:
  - a request that connects within `connect` and is done, request and
    response bodies included, within `read` of that is never cut; long
    uploads or downloads need a larger timeout;
  - a `requests` number is both phases, so `timeout=5` is 10 s; so is
    httpx's `timeout=5`, and httpx's default (`Timeout(5)`) is therefore
    10 s;
  - `connect=None` is mimicry's dial timeout (`Config.dial_timeout`,
    30 s by default); `read=None` leaves the call unbounded;
  - httpx's `write` and `pool` are not used.
- **Proxies:** a `requests` `proxies` dict picks the request's proxy;
  `Config(proxy=...)` is the default proxy.

Gaps:

- **TLS verification is mimicry's.** `verify=False`, `cert=...` and httpx
  proxy mounts / `verify=` are not honoured; set `Config(root_cas=...)`,
  `Config(client_certificates=...)` and `Config(proxy=...)` instead.
- **Exceptions are mimicry's** (`MimicryError` subclasses; `DeadlineError`
  is a `TimeoutError`), not `requests.exceptions.RequestException` or
  `httpx.HTTPError`. A timeout raises `mimicry.DeadlineError`.
- httpx has no per-request proxy; use the client's `Config(proxy=...)`.

### Multipart uploads

A multipart/form-data body the library encoded (`files=`) is written again as the profile's browser writes FormData ([decision 0077](https://github.com/roachadam/mimicry/blob/main/docs/decisions/0077-multipart-form-data.md)), by both adapters:

- the browser's boundary: `----WebKitFormBoundary` and 16 letters and digits for Chrome, Edge, Brave and Safari, `----geckoformboundary` and hex for Firefox;
- each part as the HTML standard encodes it: `"` in a name or file name as `%22`, a lone CR or LF in a name or text value as CRLF;
- `Content-Type` and `Content-Length` replaced to match. Other headers are kept.
- a 307 or 308 redirect sends the same bytes again, as a browser does. With requests, the prepared request holds the re-encoded body and its headers (`response.request.body`).

A file's type:

- **requests:** the type you gave. A file without one is `application/octet-stream`, as a browser sends a File without a type (requests sends no `Content-Type` for it).
- **httpx:** the type you gave, or the one httpx guessed from the file name with `mimetypes` when you gave none. httpx keeps no trace of which it was, so the guess is sent. A browser never guesses when it writes the body: pass `""` or `application/octet-stream` for a file without a type.

A part without a file name (`(None, value)`) is sent as a text field, as both libraries write it.

The library's own body goes out unchanged when:

- **the profile has no multipart capture:** the core answers `NotMeasuredError` (deprecated profiles such as `chrome-156-macos`, iOS profiles). So does a form no capture covers: no parts, or a name with a control character other than CR and LF.
- **the core is older than protocol 1.2:** it has no `EncodeMultipart` call.
- **the body is over 64 MiB,** the core's bound: the parts' sizes alone (the core is not asked), or the body it writes (`TooLargeError`).
- **requests runs on urllib3 1.x:** it escapes a name or file name otherwise (a backslash doubled, other control characters as `%XX`), so its body cannot be read back exactly. The `requests` extra requires urllib3 2; this covers an environment that pins 1.x anyway.
- **the form holds what a browser's cannot:** part headers of your own (a 4-tuple), a type on a part without a file name, a text value that is not UTF-8, a type that is not printable ASCII, or an httpx file of unknown length.
- **you set the boundary:** a `Content-Type` header of your own.

Any other error of the core is raised, as for any request.

Limits:

- **requests:** the adapter gets the encoded body and reads the parts back from it. A field name holding `%0D` or `%0A` keeps requests' body. urllib3 writes a CR or LF in a name as `%0D` or `%0A`, and a name's own `%0D` as it is. The two cannot be told apart, and a browser writes them differently.
- **Memory:** a re-encoded body is held whole, in the core and in the SDK, where httpx would stream its own: about three times its size while it is written. The core holds at most 64 MiB of it.

## Errors

Every exception is a `MimicryError`, with one class per kind of Go error: `NotMeasuredError`, `CORSError`, `ProxyError`, `PinError`, `BlockedError`, `PlacementError`, `CloseError`, `ValidationError`, `CanceledError`, `DeadlineError`, `NetError`, `InvalidError`, `VerifyError`, `TooLargeError`, `InternalError`. Each carries `code`, `message` and `matches`, every kind its Go error chain matches (`errors.Is`/`errors.As`); the exception is an instance of each of them. A proxy that times out raises an error both `except ProxyError` and `except DeadlineError` catch. `DeadlineError` is also a `TimeoutError`, `NetError` a `ConnectionError` and `InvalidError` a `ValueError`. The typed fields are attributes: `ProxyError.status_code`, `CORSError.reason`, `CloseError.close_code`, `PinError.host`, `ValidationError.problems`.

If `mimicry-core` dies, every call on it raises `CoreExited`, with its exit status (`returncode`, negative for the signal that ended it) and the last of its stderr; its objects are gone. The next client made without an explicit core starts a new one. A broken connection with the core still running raises `ProtocolError` (and the core is stopped).

## Processes, threads and asyncio

- **One core per process.** The sync API's objects share one core, started on first use and driven by one background thread running an event loop; any number of threads may call them. The async API's objects use their event loop's core. A `mimicry.Core` / `aio.AsyncCore` you start yourself can be passed as `core=`.
- **fork.** A forked child never touches its parent's core: the SDK drops the inherited connection in the child (`os.register_at_fork`), and the child's first new object starts the child's own core. Objects made before the fork (a client made at import in a gunicorn `--preload` app, say) raise `MimicryError` in the child: their state (cookies, tickets) lives in the parent's core. Make clients after the fork, or save state in the parent and load it in each child. In the child, use the async API from a new event loop (`asyncio.run`), as asyncio requires after a fork anyway.
- **Event loops.** An async object belongs to the loop it was made on.
- **Cancellation.** Canceling a call (`task.cancel()`, a timeout) resets it in the core. A WebSocket read canceled part way loses nothing (the next read returns the message), and a write canceled part way still sends its message whole.
- **Windows.** The core's stdin and stdout are anonymous pipes driven by two threads, not `socket.socketpair()` (loopback TCP on Windows; decision 0069). Any event loop works.
- **Closing.** `close()` (or `with` / `async with`) frees an object in the core; one collected unclosed is freed in the background, and a response collected unread cancels its request. Closing the core, or the process exiting, ends the core.

## Saving an identity

Cookies, TLS session tickets, Alt-Svc records and client hints save and load as JSON, to carry an identity to another process ([sessions](https://github.com/roachadam/mimicry/blob/main/docs/concepts/sessions.md)):

```python
jar = mimicry.new_jar(rules=profiles.chrome_macos())
tickets = mimicry.new_ticket_cache()
client = mimicry.new_client(Config(profile=profiles.chrome_macos(), cookies=jar, tickets=tickets))
...
jar.write_json("cookies.json")
tickets.write_json("tickets.json")
```

Cookies and tickets are credentials: a path given to `write_json` (and `write_netscape`) is written with mode 0600 and replaces the old file atomically. A file object you pass is written as you opened it. Load tickets into one process at a time.

## Development

From the repository root, with Go and [uv](https://docs.astral.sh/uv/):

```sh
moon run python:test python:lint   # builds the core into src/mimicry/_bin, then pytest; ruff and mypy
moon run python:proto              # after editing proto/: regenerates src/mimicry/_pb (buf, pinned)
bash bindings/python/build-wheels.sh dist   # every platform's wheel, its core cross-compiled
```

Without moon: `CGO_ENABLED=0 go build -o bindings/python/src/mimicry/_bin/ ./cmd/mimicry-core` (PowerShell: `$env:CGO_ENABLED=0` first; with a directory for `-o`, Go names the binary, `mimicry-core.exe` on Windows), then `uv run pytest` in `bindings/python`. `MIMICRY_CORE` (an absolute path) runs another core build. The tests replay the wire protocol's vectors (`proto/testdata/wire`), check the generated code against the schema, and run the SDK against a local TLS and WebSocket server; `internal/harness/e2e/python_test.go` checks that requests through the SDK are the Go client's on the wire (`MIMICRY_PYTHON=bindings/python/.venv/bin/python go test -run TestPythonSDK ./e2e` in `internal/harness`; a relative path there is the repository root's).
