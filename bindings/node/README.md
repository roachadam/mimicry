# mimicry for Node

[![License](https://img.shields.io/github/license/roachadam/mimicry)](https://github.com/roachadam/mimicry/blob/main/LICENSE)
[![CI](https://img.shields.io/github/actions/workflow/status/roachadam/mimicry/ci.yml?branch=main&label=CI&logo=github)](https://github.com/roachadam/mimicry/actions/workflows/ci.yml)
[![npm](https://img.shields.io/npm/v/mimicry-http?logo=npm)](https://www.npmjs.com/package/mimicry-http)
[![Node](https://img.shields.io/node/v/mimicry-http?logo=nodedotjs&logoColor=white)](https://www.npmjs.com/package/mimicry-http)

A browser's requests from Node, byte for byte: [mimicry](https://github.com/roachadam/mimicry)'s
Go client, reached through `mimicry-core`, a static binary this package
starts as a child of your process ([decision 0069](https://github.com/roachadam/mimicry/blob/main/docs/decisions/0069-language-bindings.md)).
The names are Go's, in Node's casing.

> Pre-release: the API may change before 1.0. Each version is published
> from this repository's release workflow with npm provenance; `npm audit
> signatures` checks it ([releasing](https://github.com/roachadam/mimicry/blob/main/docs/releasing.md#checking-a-release)).

```sh
npm install mimicry-http
```

```js
import { newClient, asKind, Kind } from "mimicry-http";

const client = await newClient({ profile: "chrome-159-macos" });

const page = await client.do({ url: "https://example.com/" });   // a typed navigation
console.log(page.statusCode, await page.text());

const api = await client.do(asKind({ url: "https://example.com/api" }, Kind.Fetch));
console.log(await api.json());

await client.close();
```

A client made with a deprecated profile (older than the newest three versions of its browser on its platform; Safari's newest only) still works, and Node prints a `DeprecationWarning` (code `MIMICRY_DEPRECATED_PROFILE`) once per profile: it is a snapshot that is no longer refreshed. `listProfiles()` returns the supported ones in `supported`.

- Node 22.12 or later (the current LTS lines: 22, 24, 26). ES modules with
  types; `require("mimicry-http")` works too, through Node's `require(esm)`.
- One dependency, `@bufbuild/protobuf`, plus the core for your platform,
  an optional dependency (`@mimicry-http/<platform>-<arch>`: macOS, Linux
  and Windows, x64 and arm64; one static Linux build serves glibc and
  musl). No install scripts and nothing downloaded at run time.
- HTTPS needs the system's root certificates: a slim image without them
  (`node:*-slim`, where `/etc/ssl/certs` is missing) needs the
  `ca-certificates` package.

## From Go to Node

| Go | Node |
|---|---|
| `mimicry.NewClient(cfg)` | `await newClient(config)` |
| `mimicry.NewTransport(cfg)` | `await newTransport(config)` |
| `client.Do(req)` | `await client.do(req)` |
| `transport.RoundTrip(req)` | `await transport.roundTrip(req)` |
| `Config{DialTimeout, DisableHTTP3, MaxConnsPerHost, HTTP3OverSOCKS5, …}` | `{dialTimeout, disableHTTP3, maxConnsPerHost, http3OverSOCKS5, …}` (durations in ms) |
| `mimicry.Navigate`, `Fetch`, `XHR`, … | `Kind.Navigate`, `Kind.Fetch`, `Kind.XHR`, … |
| `mimicry.As(req, k)` | `asKind(req, k)` |
| `mimicry.With(req, mimicry.Request{From: page, …})` | `withOptions(req, {page, …})` |
| `mimicry.Exact(req)`, `HeaderOrderKey` | `exact(req)`, `req.headerOrder` |
| `transport.Plan(req)` | `await client.plan(req)` / `transport.plan(req)` |
| `transport.DialWebSocket(ctx, url, WebSocketOptions{From, …})` | `await client.dialWebSocket(url, {page, protocols, header})` |
| `ws.ReadMessage`, `WriteMessage`, `Close(code, reason)` | `readMessage()`, `writeMessage(type, data)`, `close(code, reason)` |
| `Jar`, `TicketCache`, `AltSvcCache` `.WriteJSON(w)` / `.ReadJSON(r)` | `.writeJSON(pathOrStream)` / `.readJSON(pathOrBytesOrStream)` |
| `mimicry.NewTrafficMeter(TrafficOptions{ByHost: true})`, `meter.Snapshot()` / `Reset()` | `await newTrafficMeter({byHost: true})`, `await meter.snapshot()` / `reset()`: a `Traffic`, its `byHost` an array of `{peer, bytes}` |
| `context.Context` | `signal: AbortSignal` |
| `ErrNotMeasured`, `*CORSError`, `*ProxyError`, … | `NotMeasuredError`, `CORSError`, `ProxyError`, … |

A request is a plain object: `{method, url, header, body, contentLength,
signal, proxy}`; `asKind`, `withOptions` and `exact` return a copy with
`options`/`exact` set, as Go's return a shallow copy. A `Header` is Go's
`http.Header` (canonical names, every value); header values are
ByteStrings, one byte per character, so bytes that are not UTF-8 cross
intact.

Callbacks are data (a proxy URL, a DNS server, certificate files, a key
log path), except `verifyConnection`, an async function the core asks
before using each connection:

```js
const client = await newClient({
  profile: "firefox-162-windows",
  proxy: "http://user:pass@proxy:3128",
  verifyConnection: async (state) => {
    if (state.peerCertificates[0].issuer.includes("Evil CA")) {
      throw new Error("not this issuer");   // the request fails with VerifyError
    }
  },
});
```

## Use it with fetch or axios

`createFetch` returns a function with global `fetch`'s signature that returns
a WHATWG `Response`:

```js
import { createFetch, newClient, Kind } from "mimicry-http";

const client = await newClient({ profile: "chrome-159-macos" });
const fetch = createFetch(client);               // follows redirects, keeps cookies
const res = await fetch("https://example.com/api", {
  method: "POST",
  headers: { "content-type": "application/json" },
  body: JSON.stringify({ n: 1 }),
});
console.log(res.status, await res.json());

// A page load instead of an API call:
const pageFetch = createFetch(client, { kind: Kind.Navigate });
```

The init also accepts mimicry's `kind` (default `Kind.Fetch`), `page` and
`proxy`. Pass a `Transport` instead of a `Client` to get one hop with
redirects returned (`res.status === 302`). Request bodies stream
(`ReadableStream`, async iterables, `Blob`, `URLSearchParams`; `FormData`
as [FormData bodies](#formdata-bodies) says), `Response.body` streams as
mimicry receives it, and `Response.url` and
`redirected` are set. `init.redirect` is not consulted: a `Client` follows
and a `Transport` returns the redirect. Errors are `MimicryError`s; an
aborted `signal` rejects with the signal's reason, as fetch does.

The axios adapter is an optional peer dependency, exported from its own
subpath so `axios` is only loaded when you import it:

```js
import axios from "axios";
import { createAxiosAdapter } from "mimicry-http/axios";

const client = await newClient({ profile: "chrome-159-macos" });
const http = axios.create({ adapter: createAxiosAdapter(client), baseURL: "https://example.com" });
const { data } = await http.get("/api");

// A page load: createAxiosAdapter(client, { kind: Kind.Navigate })
```

It keeps axios's `baseURL` and `params` (including `paramsSerializer`),
headers (axios's default `Accept` is dropped so the browser's wins), JSON,
string, FormData and Node stream request bodies, `responseType` of `json`,
`text`, `arraybuffer`, `blob` and `stream`, `validateStatus`,
`maxContentLength` (buffered responses) and `timeout` (milliseconds; rejects
as an `AxiosError` with `ECONNABORTED`). axios's `timeout` bounds the whole
request, so it is mimicry's whole-call timeout as is, response body
included; `0` is none. `AbortSignal` cancellation rejects with `CanceledError`;
other failures are `AxiosError`s with the `MimicryError` as `cause`.

Gaps:

- **Proxy and redirects** come from mimicry: axios's `proxy` option is
  ignored (use `Config`'s `proxy` or `createFetch`/the adapter's `proxy`
  option), and `maxRedirects` is not applied (a `Client` follows mimicry's
  browser redirects; a `Transport` returns the 3xx).
- `onUploadProgress` / `onDownloadProgress` are not called; only
  `config.signal` cancels (not `cancelToken`); `responseEncoding` applies to
  buffered text responses.

### FormData bodies

`createFetch` and the axios adapter send a `FormData` as the client's
profile's browser writes it
([decision 0077](https://github.com/roachadam/mimicry/blob/main/docs/decisions/0077-multipart-form-data.md)).
The core writes the body (Go's `mimicry.NewMultipartWriter`):

- **Boundary:** the browser's (`----WebKitFormBoundary…` for Chrome, Edge,
  Brave and Safari; `----geckoformboundary…` for Firefox), in
  `Content-Type: multipart/form-data; boundary=…`. It replaces a
  `Content-Type` you set.
- **Parts:** the entries in order, encoded as every browser encodes them.
  A `Blob` appended without a file name is `blob`; a file without a type
  is `application/octet-stream`.
- **Length:** the body goes whole, with `Content-Length`, as a browser
  sends it. One over 32 MiB streams to the core with its length instead,
  so a 307 or 308 redirect is returned rather than followed.
- **Memory:** the body is held whole, in the core and in the SDK, where
  undici would stream it: about three times its size while it is written.
  The core holds at most 64 MiB of it.

WHATWG `Request` serializes the `FormData` instead (its
`----formdata-undici-…` boundary, streamed without `Content-Length`):

- when the profile has no multipart capture (a deprecated profile, iOS),
  or an entry is one no capture measured (a name with a control character
  other than CR and LF, an empty `FormData`): the core answers
  `NOT_MEASURED`;
- when the body is over 64 MiB, the core's bound: the entries' sizes
  alone (the core is not asked), or the body it writes (the core answers
  `TOO_LARGE`);
- with a `mimicry-core` older than protocol 1.2;
- for a `Request` input whose body is a `FormData`: `Request` has already
  serialized it.

## Bodies and cancellation

A response's `body` is a WHATWG `ReadableStream<Uint8Array>`, read as you
consume it: the core sends at most 256 KiB ahead of your reader, so a
body you do not read holds the server back instead of filling memory.
`bytes()`, `text()`, `json()` and `arrayBuffer()` read it whole. Read it
to its end or `cancel()` it; one that is garbage collected is cancelled.

A request body is a string, bytes, a `Blob` (sent whole; it can be sent
again for a redirect that keeps it) or a `ReadableStream` / async iterable
(streamed; set `contentLength` if you know it).

`signal` cancels the request at any point, its body included: the core
resets the request as Go's context would, and the call rejects with the
signal's reason (`AbortError`, or `TimeoutError` for
`AbortSignal.timeout(ms)`).

## Errors

Every error the core returns is a `MimicryError` with `code` (the most
specific) and `matches` (every code its Go error chain matches). Each code
has a class, and `instanceof` follows `matches`: a proxy failure at its
deadline is both a `ProxyError` and a `DeadlineError`.

| Code | Class | Fields |
|---|---|---|
| `NOT_MEASURED` | `NotMeasuredError` | |
| `CORS` | `CORSError` | `url`, `redirect`, `reason`, `status`, `header` |
| `PROXY` | `ProxyError` | `proxy`, `statusCode`, `header` |
| `PIN` | `PinError` | `host`, `presented` |
| `BLOCKED` | `BlockedError` | |
| `PLACEMENT` | `PlacementError` | |
| `CLOSE` | `CloseError` | `closeCode` (Go's `Code`), `reason` |
| `VALIDATION` | `ValidationError` | `problems` |
| `CANCELED` | `CanceledError` | |
| `DEADLINE` | `DeadlineError` | |
| `NET` | `NetError` | |
| `INVALID` | `InvalidError` | |
| `VERIFY` | `VerifyError` | |
| `TOO_LARGE` | `TooLargeError` | |
| `INTERNAL` | `InternalError` | |

A failed WebSocket handshake's error carries the server's response
(`error.response`). Two errors are not the core's: `CoreExited` (the core
died; `exitCode`, `signal` and the end of its `stderr`) and
`ProtocolError` (the connection to it broke the protocol; it is stopped).

## The core's lifetime

One core serves the process, started at the first call (5–10 ms) and
again after one dies. It is unref'd whenever no call waits on it, so it
never keeps Node running, and it exits when your process does. Objects
the core holds (clients, transports, jars, caches, WebSockets, parsed
profiles) are freed by `close()`, `await using` (Node 24+), or when they
are garbage collected.

Saved state is written with Go's serializations; a file path given to
`writeJSON` or `writeNetscape` is written 0600 (cookies and tickets are
credentials) and replaced whole.

`MIMICRY_CORE`, an absolute path, runs another core binary
(`bash bindings/build-core.sh --host <dir>` from the repository root,
for development); otherwise the one in the platform package is used,
never one found in `PATH`.

## Development

Bun (the version in `package.json`'s `packageManager`) installs the
dependencies and runs the scripts; the SDK and its tests run under Node,
which is what users run. Dependencies' install scripts stay off (Bun's
default; none needs one).

```sh
bun install --frozen-lockfile
bun run check    # tsc (strict), eslint, the generated code's drift check
bun run test     # builds .core/mimicry-core (../build-core.sh --host), then node --test
bun run gen      # regenerate src/gen from proto/ (buf, protoc-gen-es)
bash ../build-core.sh /tmp/core "v$(node -p 'require("./package.json").version')" && bun run pack:all --core /tmp/core
                 # build/packages/: the main package and one per platform
```

The tests run `src/` as it is (Node strips the types), so the sources use
only erasable TypeScript. `test/wire-vectors.test.ts` replays every
vector in `proto/testdata/wire/`; the harness's `TestNodeMatchesGo*`
(`internal/harness/e2e`) prove requests through this SDK are
byte-identical to the Go client's.
