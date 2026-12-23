# Refresh of chrome-158-windows, 2026-12-22

chrome 158.0.8127.108 on the Windows PC, quick mode: new profile, copied from chrome-156-windows. Made by `go run ./cmd/refresh` (staging `.refresh/20261222-203714`).

## Captures

Every capture names chrome-158-windows with one user agent, and the browser's version was 158.0.8127.108 before and after the run.

User agent: `Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36`

| Scenario | Samples | Measured | Estimated |
|---|---|---|---|
| page | 3 | 17s | 57s |
| http1 | 1 | 5s | 19s |
| kinds | 1 | 7s | 31s |
| kinds-http1 | 1 | 7s | 31s |
| kinds-plain | 1 | 7s | 31s |
| websocket | 1 | 36s | 2m11s |
| websocket-h2 | 1 | 7s | 2m11s |
| h3-discovery | 3 | 2m47s | 3m48s |
| h3-page | 3 | 41s | 2m3s |
| hrr | 3 | 21s | 1m18s |
| ech | 3 | 22s | 1m33s |
| h3-discovery.local-roots | 3 | 2m47s | 3m48s |
| h3-page.local-roots | 3 | 41s | 2m3s |
| ech-h3.local-roots | 3 | 21s | 1m18s |
| client-hints.local-roots | 3 | 1m11s | 3m33s |
| total | | 10m45s | 26m35s |

Wall time of the capture run (launches, copies and checks included): 10m55s.

## Inherited scenarios

Checked against these profiles' captures, version tokens rewritten (`capturesFrom`, decision 0035):

- client-cert-ec: chrome-156-windows
- client-cert-ec-tls12: chrome-156-windows
- client-cert-rsa: chrome-156-windows
- client-cert-rsa-tls12: chrome-156-windows
- connections: chrome-156-windows
- cookies: chrome-156-windows
- cookies-edge: chrome-156-windows
- cookies-edge2: chrome-156-windows
- cors: chrome-156-windows
- cors-edge: chrome-156-windows
- cors-edge-cookies: chrome-156-windows
- explicit-table: chrome-156-windows
- h2-upload: chrome-156-windows
- h3-blackhole: chrome-156-windows
- h3-broken: chrome-156-windows
- h3-download: chrome-156-windows
- h3-early: chrome-156-windows
- h3-resume-table: chrome-156-windows
- h3-too-early: chrome-156-windows
- h3-v2: chrome-156-windows
- h3-vn: chrome-156-windows
- headers-order: chrome-156-windows
- http1-upload: chrome-156-windows
- huge-table: chrome-156-windows
- large-settings: chrome-156-windows
- nav-redirect-click: chrome-156-windows
- nav-redirect-click-cookies: chrome-156-windows
- nav-redirect-cs: chrome-156-windows
- nav-redirect-cs-cookies: chrome-156-windows
- nav-redirect-form: chrome-156-windows
- nav-redirect-form-cookies: chrome-156-windows
- nav-redirect-http: chrome-156-windows
- nav-redirect-http-cookies: chrome-156-windows
- nav-redirect-page: chrome-156-windows
- nav-redirect-page-cookies: chrome-156-windows
- nav-redirect-so: chrome-156-windows
- nav-redirect-so-cookies: chrome-156-windows
- nav-redirect-ss: chrome-156-windows
- nav-redirect-ss-cookies: chrome-156-windows
- proxy-auth: chrome-156-windows
- proxy-connect: chrome-156-windows
- proxy-https: chrome-156-windows
- proxy-https-auth: chrome-156-windows
- proxy-https-h1: chrome-156-windows
- proxy-https-h1-auth: chrome-156-windows
- proxy-plain: chrome-156-windows
- proxy-plain-auth: chrome-156-windows
- proxy-socks4: chrome-156-windows
- proxy-socks5: chrome-156-windows
- proxy-websocket: chrome-156-windows
- proxy-websocket-auth: chrome-156-windows
- proxy-websocket-socks5: chrome-156-windows
- redirects2: chrome-156-windows
- redirects2-cookies: chrome-156-windows
- replay-github.com: chrome-156-windows
- replay-nike.com: chrome-156-windows
- replay-nytimes.com: chrome-156-windows
- replay-ticketmaster.com: chrome-156-windows
- replay-walmart.com: chrome-156-windows
- replay-zillow.com: chrome-156-windows
- resume: chrome-156-windows
- resume-tls12: chrome-156-windows
- set-cookie: chrome-156-windows
- slow-idle: chrome-156-windows
- small-limits: chrome-156-windows
- urls: chrome-156-windows

## Changes from chrome-156-windows

Version strings and the navigation's accept-encoding, rewritten in the previous profile before comparing (`capture.NewRewriter`):

- user-agent: `Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/156.0.0.0 Safari/537.36` → `Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36`
- sec-ch-ua: `"Not:A-Brand";v="8", "Chromium";v="156", "Google Chrome";v="156"` → `"Chromium";v="158", "Not.A/Brand";v="24", "Google Chrome";v="158"`
- accept-encoding: `gzip, deflate, br, zstd` → `gzip, deflate, br, zstd`

Lists the browser shuffles on every connection (the QUIC transport parameters, their shuffled versions) are compared as sets.

### Name, version, inheritance

- `capturesFrom`: (none) → `{"client-cert-ec":"chrome-156-windows","client-cert-ec-tls12":"chrome-156-windows","client-cert-rsa":"chrome-156-windows","client-cert-rsa-tls12":"chrome-156-windows","connections":"chrome-156-windows","cookies":"chrome-156-windows","cookies-edge":"chrome-156-windows","cookies-edge2":"chrome-156-win…`
- `name`: `"chrome-156-windows"` → `"chrome-158-windows"`
- `version`: `"156"` → `"158"`

### From the new captures (cmd/refresh: tls base, http2 preface, headers, http1.headers)

- `tls.realEch`: (none) → `{"altSvcIgnored":true,"cipherSuites":[{"aead":"0x0001","kdf":"0x0001"},{"aead":"0x0002","kdf":"0x0001"},{"aead":"0x0003","kdf":"0x0001"}],"inner":{"cipherSuites":["GREASE","0x1301","0x1302","0x1303"],"drop":["0x000b","0x0017","0xff01","0x0023"],"extensionOrder":"shuffled","extensions":[{"type":"0x00…`

### Generated (hellogen: the hello's shape, tls.websocketH1, tls.quic, tls.helloRetry, tls.x25519Reuse, tls.trailingDotSni, tls.clientAuth, http2.openingRecords, http2.goawayReply, http1.uploadRecords; h3gen: quic, http3; kindsgen: kinds, context, variants, emptyBody, clientHints, urls, http3 headers and priorities)

- `clientHints.fullVersion`: `"156.0.8078.81"` → `"158.0.8127.108"`
- `clientHints.machine.viewportHeight`: `1285` → `613`
- `clientHints.machine.viewportWidth`: `1249` → `988`
- `clientHints.machine.wow64`: (none) → `true`
- `emptyBody`: (none) → `{"contentLength":["POST"]}`
- `kinds.fetch.emptyBody`: (none) → `{"contentLength":["POST","PUT"]}`
- `quic.crypto.addedFrames.max`: `10` → `9`
- `quic.streamsBlocked`: (none) → `{"afterRaise":"always","atRequest":"every_request"}`
- `quic.transportParameters[13].maxLength`: `14` → `15`
- `tls.helloRetry`: (none) → `{"cookieShuffled":true}`

### Hand-written, copied from the previous profile

No change.

## Deprecation

No chrome profile beyond the newest 5 supported ones; none deprecated.

## Verification

Tests (`MIMICRY_PROFILES=chrome-158-windows go test -count=1 ./e2e/ ./cmd/hellogen/ ./cmd/h3gen/ ./cmd/kindsgen/ (harness), go test -count=1 ./profiles/ ./cmd/profilegen/ (library)`, 4m10s): failed: ./e2e/ ./cmd/hellogen/ ./cmd/h3gen/ ./cmd/kindsgen/: exit status 1. Output: `.refresh/20261222-203714/chrome-windows/tests.log`.

```
--- FAIL: TestHTTP3EdgeMatchesBrowser (0.05s)
--- FAIL: TestHTTP3EdgeMatchesBrowser (0.05s)
    --- FAIL: TestHTTP3EdgeMatchesBrowser/chrome-158-windows/h3-streams-blocked/browser (8.06s)
        http3_edge_test.go:159: edge burst 2 wait 2 ms: 2 (browser 0..1)
        http3_edge_test.go:159: edge burst 2 wait 3 ms: 329 (browser 291..292)
        http3_edge_test.go:159: edge burst 2 wait 4 ms: 329 (browser 296..297)
        http3_edge_test.go:159: edge burst 2 wait 5 ms: 656 (browser 584..612)
        http3_edge_test.go:159: edge burst 2 wait 6 ms: 656 (browser 588..616)
        http3_edge_test.go:160: edge QUIC www.h3-a.test STREAMS_BLOCKED with streams: bidi 12 after stream 11, bidi 14 after stream 13, bidi 6 after stream 5, bidi 8 after stream 7
FAIL
        http3_edge_test.go:159: edge burst 2 wait 3 ms: 329 (browser 291..292)
        http3_edge_test.go:159: edge burst 2 wait 4 ms: 329 (browser 296..297)
        http3_edge_test.go:159: edge burst 2 wait 5 ms: 656 (browser 584..612)
        http3_edge_test.go:159: edge burst 2 wait 6 ms: 656 (browser 588..616)
        http3_edge_test.go:160: edge QUIC www.h3-a.test STREAMS_BLOCKED with streams: bidi 12 after stream 11, bidi 14 after stream 13, bidi 6 after stream 5, bidi 8 after stream 7
FAIL
FAIL	github.com/roachadam/mimicry/internal/harness/e2e	248.163s
        http3_edge_test.go:160: edge QUIC www.h3-a.test STREAMS_BLOCKED with streams: bidi 12 after stream 11, bidi 14 after stream 13, bidi 6 after stream 5, bidi 8 after stream 7
FAIL
FAIL	github.com/roachadam/mimicry/internal/harness/e2e	248.163s
ok  	github.com/roachadam/mimicry/internal/harness/cmd/hellogen	4.555s
ok  	github.com/roachadam/mimicry/internal/harness/cmd/h3gen	0.538s
ok  	github.com/roachadam/mimicry/internal/harness/cmd/kindsgen	0.367s
FAIL
```

realcheck (`realcheck -browsers chrome -profiles chrome-158-windows (on the Windows PC)`, 1m28s): ran. Output: `.refresh/20261222-203714/chrome-windows/realcheck/compare.md`.

```
# Echo endpoints: browser vs mimicry

## browser-chrome-158-windows vs chrome-158-windows

| Endpoint | Browser proto (tries) | mimicry proto (tries) | Fields | Same | Random by design | Differ | One side only |
|---|---|---|---|---|---|---|---|
| peet | h2 (1) | h2 (1) | 60 | 58 | 2 | 0 | 0 |
| browserleaks-tls |  (1) |  (1) | 11 | 7 | 4 | 0 | 0 |
| browserleaks-h2 |  (1) |  (1) | 23 | 23 | 0 | 0 | 0 |
| impersonate-h2 | h2 (1) | h2 (1) | 53 | 50 | 3 | 0 | 0 |
| impersonate-h3 | h3 (2) | h3 (2) | 47 | 42 | 5 | 0 | 0 |

| Field | Browser | mimicry | |
|---|---|---|---|
| JA4 | `t13d1517h2_8daaf6152771_cb7bf5808d99` | `t13d1517h2_8daaf6152771_cb7bf5808d99` | ✓ |
| JA3 hash, extensions sorted (JA3N) | `bd4930bd9b000ee684830e44bab76fdf` | `bd4930bd9b000ee684830e44bab76fdf` | ✓ |
| JA3 hash, as sent | `f213466072b19b67f092e20bd3ea54a5` | `09dbf1a0b34ead1fd958867109ed1d76` | ✓ random: extension order, shuffled per connection |
| peetprint hash | `fc97c1cdfb1409c9a9326c1b726d1dee` | `fc97c1cdfb1409c9a9326c1b726d1dee` | ✓ |
| Akamai HTTP/2 | `1:65536;2:0;4:6291456;6:262144\|15663105\|0\|m,a,s,p` | `1:65536;2:0;4:6291456;6:262144\|15663105\|0\|m,a,s,p` | ✓ |
| HTTP/2 header order | `:method,:authority,:scheme,:path,sec-ch-ua,sec-ch-ua-mobile,sec-ch-ua-platform,upgrade-ins…` | `:method,:authority,:scheme,:path,sec-ch-ua,sec-ch-ua-mobile,sec-ch-ua-platform,upgrade-ins…` | ✓ |
| HTTP/2 HEADERS flags and priority | `{"flags":["EndStream (0x1)","EndHeaders (0x4)","Priority (0x20)"],"priority":{"depends_on"…` | `{"flags":["EndStream (0x1)","EndHeaders (0x4)","Priority (0x20)"],"priority":{"depends_on"…` | ✓ |
| impersonate.pro /api/http3 protocol | `http3` | `http3` | ✓ |
| QUIC JA3N | `18555a4ad0bd66d5fd99e1a493aa9f70` | `18555a4ad0bd66d5fd99e1a493aa9f70` | ✓ |
| HTTP/3 fingerprint (perk, normalized) | `1:65536;6:262144;7:100;51:1;GREASE\|m,a,s,p\|1:30000;3:1472;4:15728640;5:6291456;6:6291456;7…` | `1:65536;6:262144;7:100;51:1;GREASE\|m,a,s,p\|1:30000;3:1472;4:15728640;5:6291456;6:6291456;7…` | ✓ |
| HTTP/3 header order | `:method,:authority,:scheme,:path,sec-ch-ua,sec-ch-ua-mobile,sec-ch-ua-platform,upgrade-ins…` | `:method,:authority,:scheme,:path,sec-ch-ua,sec-ch-ua-mobile,sec-ch-ua-platform,upgrade-ins…` | ✓ |

Random by design (the browser's value among the profile's choices):

- extension order, shuffled per connection: peet tls.ja3, peet tls.ja3_hash, browserleaks-tls ja4_o, browserleaks-tls ja4_ro, browserleaks-tls ja3_hash, browserleaks-tls ja3_text, impersonate-h2 tls.ja3.text, impersonate-h2 tls.ja3.hash, impersonate-h3 tls.ja3.text, impersonate-h3 tls.ja3.hash
- GREASE ECH payload length, one of 144/176/208/240: impersonate-h2 ext ECH payload length
- QUIC transport parameter order, shuffled per connection: impersonate-h3 http3.perk_hash, impersonate-h3 http3.perk_text, impersonate-h3 ext quic_transport_parameters order

Differences:

- none
```

## To do by hand

- Review the changes above; a hand-written section copied from the previous profile is unverified until the e2e tests pass against its inherited or new captures.
- `profiles/evidence/`: add the profile's notes to `profiles.md` (its column, or whose column to read, with inherited rows marked as decision 0035 says), and an entry in `gaps.md` for any new gap pinned.
- Gap tables keyed by profile name (generators' `sampleGaps`, the e2e tests' gap maps) apply to inherited scenarios through `capturesFrom`; a scenario recaptured for this version needs its own entry if the oddity recurs.
