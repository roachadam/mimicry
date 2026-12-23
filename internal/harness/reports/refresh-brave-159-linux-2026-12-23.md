# Refresh of brave-159-linux, 2026-12-23

brave 159.1.101.68 on the Linux machine, quick mode: new profile, copied from brave-157-linux. Made by `go run ./cmd/refresh` (staging `.refresh/20261223-083612`).

## Captures

Every capture names brave-159-linux with one user agent, and the browser's version was 159.1.101.68 before and after the run.

User agent: `Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/159.0.0.0 Safari/537.36`

| Scenario | Samples | Measured | Estimated |
|---|---|---|---|
| page | 3 | 31s | 57s |
| http1 | 1 | 10s | 19s |
| kinds | 1 | 12s | 31s |
| kinds-http1 | 1 | 12s | 31s |
| kinds-plain | 1 | 12s | 31s |
| websocket | 1 | 40s | 2m11s |
| websocket-h2 | 1 | 13s | 2m11s |
| h3-discovery | 3 | 2m58s | 3m48s |
| h3-page | 3 | 49s | 2m3s |
| hrr | 3 | 33s | 1m18s |
| ech | 3 | 22s | 1m33s |
| h3-discovery.local-roots | 3 | 3m1s | 3m48s |
| h3-page.local-roots | 3 | 55s | 2m3s |
| ech-h3.local-roots | 3 | 20s | 1m18s |
| client-hints.local-roots | 3 | 1m28s | 3m33s |
| total | | 12m43s | 26m35s |

Wall time of the capture run (launches, copies and checks included): 12m49s.

## Inherited scenarios

Checked against these profiles' captures, version tokens rewritten (`capturesFrom`, decision 0035):

- bodiless: brave-157-linux
- client-cert-ec: brave-157-linux
- client-cert-ec-tls12: brave-157-linux
- client-cert-rsa: brave-157-linux
- client-cert-rsa-tls12: brave-157-linux
- connections: brave-157-linux
- cookies: brave-157-linux
- cookies-edge: brave-157-linux
- cookies-edge2: brave-157-linux
- cors: brave-157-linux
- cors-edge: brave-157-linux
- cors-edge-cookies: brave-157-linux
- explicit-table: brave-157-linux
- h2-upload: brave-157-linux
- h3-blackhole: brave-157-linux
- h3-broken: brave-157-linux
- h3-download: brave-157-linux
- h3-early: brave-157-linux
- h3-resume-table: brave-157-linux
- h3-streams-blocked: brave-157-linux
- h3-too-early: brave-157-linux
- h3-v2: brave-157-linux
- h3-vn: brave-157-linux
- headers-order: brave-157-linux
- http1-upload: brave-157-linux
- huge-table: brave-157-linux
- large-settings: brave-157-linux
- nav-redirect-click: brave-157-linux
- nav-redirect-click-cookies: brave-157-linux
- nav-redirect-cs: brave-157-linux
- nav-redirect-cs-cookies: brave-157-linux
- nav-redirect-form: brave-157-linux
- nav-redirect-form-cookies: brave-157-linux
- nav-redirect-http: brave-157-linux
- nav-redirect-http-cookies: brave-157-linux
- nav-redirect-page: brave-157-linux
- nav-redirect-page-cookies: brave-157-linux
- nav-redirect-so: brave-157-linux
- nav-redirect-so-cookies: brave-157-linux
- nav-redirect-ss: brave-157-linux
- nav-redirect-ss-cookies: brave-157-linux
- proxy-auth: brave-157-linux
- proxy-connect: brave-157-linux
- proxy-https: brave-157-linux
- proxy-https-auth: brave-157-linux
- proxy-https-h1: brave-157-linux
- proxy-https-h1-auth: brave-157-linux
- proxy-plain: brave-157-linux
- proxy-plain-auth: brave-157-linux
- proxy-socks4: brave-157-linux
- proxy-socks5: brave-157-linux
- proxy-websocket: brave-157-linux
- proxy-websocket-auth: brave-157-linux
- proxy-websocket-socks5: brave-157-linux
- redirects2: brave-157-linux
- redirects2-cookies: brave-157-linux
- replay-github.com: brave-157-linux
- replay-nike.com: brave-157-linux
- replay-nytimes.com: brave-157-linux
- replay-ticketmaster.com: brave-157-linux
- replay-walmart.com: brave-157-linux
- replay-zillow.com: brave-157-linux
- resume: brave-157-linux
- resume-tls12: brave-157-linux
- set-cookie: brave-157-linux
- slow-idle: brave-157-linux
- small-limits: brave-157-linux
- urls: brave-157-linux

## Changes from brave-157-linux

Version strings and the navigation's accept-encoding, rewritten in the previous profile before comparing (`capture.NewRewriter`):

- user-agent: `Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/157.0.0.0 Safari/537.36` → `Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/159.0.0.0 Safari/537.36`
- sec-ch-ua: `"Not-A.Brand";v="99", "Brave";v="157", "Chromium";v="157"` → `"Brave";v="159", "Not/A)Brand";v="8", "Chromium";v="159"`
- accept-encoding: `gzip, deflate, br, zstd` → `gzip, deflate, br, zstd`

Lists the browser shuffles on every connection (the QUIC transport parameters, their shuffled versions) are compared as sets.

### Name, version, inheritance

- `capturesFrom`: (none) → `{"bodiless":"brave-157-linux","client-cert-ec":"brave-157-linux","client-cert-ec-tls12":"brave-157-linux","client-cert-rsa":"brave-157-linux","client-cert-rsa-tls12":"brave-157-linux","connections":"brave-157-linux","cookies":"brave-157-linux","cookies-edge":"brave-157-linux","cookies-edge2":"brave-…`
- `name`: `"brave-157-linux"` → `"brave-159-linux"`
- `version`: `"157"` → `"159"`

### From the new captures (cmd/refresh: tls base, http2 preface, headers, http1.headers)

- `tls.realEch.altSvcIgnored`: (none) → `true`

### Generated (hellogen: the hello's shape, tls.websocketH1, tls.quic, tls.helloRetry, tls.x25519Reuse, tls.trailingDotSni, tls.clientAuth, http2.openingRecords, http2.goawayReply, http1.uploadRecords; h3gen: quic, http3; kindsgen: kinds, context, variants, emptyBody, clientHints, urls, http3 headers and priorities)

- `clientHints.fullVersion`: `"157.0.0.0"` → `"159.0.0.0"`
- `clientHints.hints`: `["sec-ch-ua","sec-ch-ua-mobile","sec-ch-ua-arch","sec-ch-ua-platform","sec-ch-ua-platform-version","sec-ch-ua-model","sec-ch-ua-bitness","sec-ch-ua-wow64","sec-ch-ua-full-version-list"]` → `["sec-ch-viewport-width","sec-ch-viewport-height","sec-ch-ua","sec-ch-ua-mobile","sec-ch-ua-arch","sec-ch-ua-platform","sec-ch-ua-platform-version","sec-ch-ua-model","sec-ch-ua-bitness","sec-ch-ua-wow64","sec-ch-ua-full-version-list"]`
- `clientHints.machine.viewportHeight`: `953` → `979`
- `clientHints.machine.viewportWidth`: `1200` → `945`
- `clientHints.tableOrder`: `["sec-ch-ua","sec-ch-ua-mobile","sec-ch-ua-arch","sec-ch-ua-platform","sec-ch-ua-platform-version","sec-ch-ua-model","sec-ch-ua-full-version-list","sec-ch-ua-bitness","sec-ch-ua-wow64"]` → `["sec-ch-ua","sec-ch-ua-mobile","sec-ch-ua-arch","sec-ch-ua-platform","sec-ch-ua-platform-version","sec-ch-ua-model","sec-ch-ua-full-version-list","sec-ch-ua-bitness","sec-ch-ua-wow64","sec-ch-viewport-width","sec-ch-viewport-height"]`
- `quic.crypto.head.max`: `86` → `85`

### Hand-written, copied from the previous profile

No change.

## Deprecation

No brave profile beyond the newest 5 supported ones; none deprecated.

## Verification

Tests (`MIMICRY_PROFILES=brave-159-linux go test -count=1 ./e2e/ ./cmd/hellogen/ ./cmd/h3gen/ ./cmd/kindsgen/ (harness), go test -count=1 ./profiles/ ./cmd/profilegen/ (library)`, 4m13s): failed: ./e2e/ ./cmd/hellogen/ ./cmd/h3gen/ ./cmd/kindsgen/: exit status 1. Output: `.refresh/20261223-083612/brave-linux/tests.log`.

```
--- FAIL: TestClientHintsMatchesBrowser (0.00s)
--- FAIL: TestClientHintsMatchesBrowser (0.00s)
    --- FAIL: TestClientHintsMatchesBrowser/brave-159-linux (17.63s)
--- FAIL: TestClientHintsMatchesBrowser (0.00s)
    --- FAIL: TestClientHintsMatchesBrowser/brave-159-linux (17.63s)
        clienthints_test.go:41: plans checked against the wire: map[HTTP/1.1:6 HTTP/2.0:71 HTTP/3.0:7 restarts:6], 75 with the protocol decided before sending
        clienthints_test.go:44: /h3/b.nav #1: went h2 www.ch-b.test #2, browser h2 www.ch-b.test #4
        clienthints_test.go:44: /h3/b.fetch #1: went h2 www.ch-b.test #2, browser h2 www.ch-b.test #4
--- FAIL: TestHTTP3MatchesBrowser (0.00s)
--- FAIL: TestClientHintsMatchesBrowser (0.00s)
    --- FAIL: TestClientHintsMatchesBrowser/brave-159-linux (17.63s)
        clienthints_test.go:41: plans checked against the wire: map[HTTP/1.1:6 HTTP/2.0:71 HTTP/3.0:7 restarts:6], 75 with the protocol decided before sending
        clienthints_test.go:44: /h3/b.nav #1: went h2 www.ch-b.test #2, browser h2 www.ch-b.test #4
        clienthints_test.go:44: /h3/b.fetch #1: went h2 www.ch-b.test #2, browser h2 www.ch-b.test #4
--- FAIL: TestHTTP3MatchesBrowser (0.00s)
    --- FAIL: TestHTTP3MatchesBrowser/brave-159-linux/h3-discovery (50.14s)
        clienthints_test.go:44: /h3/b.fetch #1: went h2 www.ch-b.test #2, browser h2 www.ch-b.test #4
--- FAIL: TestHTTP3MatchesBrowser (0.00s)
    --- FAIL: TestHTTP3MatchesBrowser/brave-159-linux/h3-discovery (50.14s)
        http3_test.go:97: plans checked against the wire: map[HTTP/2.0:6 HTTP/3.0:14], 15 with the protocol decided before sending
        http3_test.go:99: /h3/markup-script.so: went h2 www.h3-a.test #1, browser h3 www.h3-a.test #1
        http3_test.go:99: /h3/markup-image.so: went h2 www.h3-a.test #1, browser h3 www.h3-a.test #1
        --- FAIL: TestHTTP3MatchesBrowser/brave-159-linux/h3-discovery/www.h3-a.test#1 (0.00s)
            http3_test.go:924: HTTP/3 /h3/markup-script.so section prefix:
                 got <none>
                want ric=0 sign=false delta=0
            http3_test.go:924: HTTP/3 requests:
                 got /h3/fetch1.so /h3/image1.so /h3/script1.so /h3/post1.so /h3/fetch2.so /h3/second.so /h3/markup-image2.so /h3/fetch3.so /h3/goaway.so
                want /h3/markup-script.so /h3/markup-image.so /h3/fetch1.so /h3/image1.so /h3/script1.so /h3/post1.so /h3/fetch2.so /h3/second.so /h3/markup-image2.so /h3/fetch3.so /h3/goaway.so
--- FAIL: TestHTTP3MarkupMatchesBrowserWhenSlow (0.00s)
                 got <none>
                want ric=0 sign=false delta=0
            http3_test.go:924: HTTP/3 requests:
                 got /h3/fetch1.so /h3/image1.so /h3/script1.so /h3/post1.so /h3/fetch2.so /h3/second.so /h3/markup-image2.so /h3/fetch3.so /h3/goaway.so
                want /h3/markup-script.so /h3/markup-image.so /h3/fetch1.so /h3/image1.so /h3/script1.so /h3/post1.so /h3/fetch2.so /h3/second.so /h3/markup-image2.so /h3/fetch3.so /h3/goaway.so
--- FAIL: TestHTTP3MarkupMatchesBrowserWhenSlow (0.00s)
    --- FAIL: TestHTTP3MarkupMatchesBrowserWhenSlow/brave-159-linux (0.24s)
                 got /h3/fetch1.so /h3/image1.so /h3/script1.so /h3/post1.so /h3/fetch2.so /h3/second.so /h3/markup-image2.so /h3/fetch3.so /h3/goaway.so
                want /h3/markup-script.so /h3/markup-image.so /h3/fetch1.so /h3/image1.so /h3/script1.so /h3/post1.so /h3/fetch2.so /h3/second.so /h3/markup-image2.so /h3/fetch3.so /h3/goaway.so
--- FAIL: TestHTTP3MarkupMatchesBrowserWhenSlow (0.00s)
    --- FAIL: TestHTTP3MarkupMatchesBrowserWhenSlow/brave-159-linux (0.24s)
        http3_test.go:150: /h3/markup-script.so: went h2 www.h3-a.test #1, browser h3 www.h3-a.test #1
        http3_test.go:150: /h3/markup-image.so: went h2 www.h3-a.test #1, browser h3 www.h3-a.test #1
FAIL
                want /h3/markup-script.so /h3/markup-image.so /h3/fetch1.so /h3/image1.so /h3/script1.so /h3/post1.so /h3/fetch2.so /h3/second.so /h3/markup-image2.so /h3/fetch3.so /h3/goaway.so
--- FAIL: TestHTTP3MarkupMatchesBrowserWhenSlow (0.00s)
    --- FAIL: TestHTTP3MarkupMatchesBrowserWhenSlow/brave-159-linux (0.24s)
        http3_test.go:150: /h3/markup-script.so: went h2 www.h3-a.test #1, browser h3 www.h3-a.test #1
        http3_test.go:150: /h3/markup-image.so: went h2 www.h3-a.test #1, browser h3 www.h3-a.test #1
FAIL
FAIL	github.com/roachadam/mimicry/internal/harness/e2e	249.234s
        http3_test.go:150: /h3/markup-image.so: went h2 www.h3-a.test #1, browser h3 www.h3-a.test #1
FAIL
FAIL	github.com/roachadam/mimicry/internal/harness/e2e	249.234s
ok  	github.com/roachadam/mimicry/internal/harness/cmd/hellogen	4.436s
ok  	github.com/roachadam/mimicry/internal/harness/cmd/h3gen	0.573s
ok  	github.com/roachadam/mimicry/internal/harness/cmd/kindsgen	1.010s
FAIL
```

realcheck (`realcheck -browsers brave -profiles brave-159-linux (on the Linux machine)`, 1m31s): ran. Output: `.refresh/20261223-083612/brave-linux/realcheck/compare.md`.

```
# Echo endpoints: browser vs mimicry

## browser-brave-159-linux vs brave-159-linux

| Endpoint | Browser proto (tries) | mimicry proto (tries) | Fields | Same | Random by design | Differ | One side only |
|---|---|---|---|---|---|---|---|
| peet | h2 (1) | h2 (1) | 60 | 57 | 2 | 1 | 0 |
| browserleaks-tls |  (1) |  (1) | 11 | 7 | 4 | 0 | 0 |
| browserleaks-h2 |  (1) |  (1) | 24 | 23 | 0 | 1 | 0 |
| impersonate-h2 | h2 (1) | h2 (1) | 53 | 49 | 3 | 1 | 0 |
| impersonate-h3 | h3 (2) | h3 (2) | 47 | 41 | 5 | 1 | 0 |

| Field | Browser | mimicry | |
|---|---|---|---|
| JA4 | `t13d1516h2_8daaf6152771_806a8c22fdea` | `t13d1516h2_8daaf6152771_806a8c22fdea` | ✓ |
| JA3 hash, extensions sorted (JA3N) | `8e19337e7524d2573be54efb2b0784c9` | `8e19337e7524d2573be54efb2b0784c9` | ✓ |
| JA3 hash, as sent | `295fb33866e6afc8ee5b5bec4f3afe27` | `014e7008f2f03b3a6b74b22a20518df0` | ✓ random: extension order, shuffled per connection |
| peetprint hash | `8f568b2a409b82d0ec24cb84bf3bc3fc` | `8f568b2a409b82d0ec24cb84bf3bc3fc` | ✓ |
| Akamai HTTP/2 | `1:65536;2:0;4:6291456;6:262144\|15663105\|0\|m,a,s,p` | `1:65536;2:0;4:6291456;6:262144\|15663105\|0\|m,a,s,p` | ✓ |
| HTTP/2 header order | `:method,:authority,:scheme,:path,sec-ch-ua,sec-ch-ua-mobile,sec-ch-ua-platform,upgrade-ins…` | `:method,:authority,:scheme,:path,sec-ch-ua,sec-ch-ua-mobile,sec-ch-ua-platform,upgrade-ins…` | ✓ |
| HTTP/2 HEADERS flags and priority | `{"flags":["EndStream (0x1)","EndHeaders (0x4)","Priority (0x20)"],"priority":{"depends_on"…` | `{"flags":["EndStream (0x1)","EndHeaders (0x4)","Priority (0x20)"],"priority":{"depends_on"…` | ✓ |
| impersonate.pro /api/http3 protocol | `http3` | `http3` | ✓ |
| QUIC JA3N | `36b3da67265214a919829c5e959f7425` | `36b3da67265214a919829c5e959f7425` | ✓ |
| HTTP/3 fingerprint (perk, normalized) | `1:65536;6:262144;7:100;51:1;GREASE\|m,a,s,p\|1:30000;3:1472;4:15728640;5:6291456;6:6291456;7…` | `1:65536;6:262144;7:100;51:1;GREASE\|m,a,s,p\|1:30000;3:1472;4:15728640;5:6291456;6:6291456;7…` | ✓ |
| HTTP/3 header order | `:method,:authority,:scheme,:path,sec-ch-ua,sec-ch-ua-mobile,sec-ch-ua-platform,upgrade-ins…` | `:method,:authority,:scheme,:path,sec-ch-ua,sec-ch-ua-mobile,sec-ch-ua-platform,upgrade-ins…` | ✓ |

Random by design (the browser's value among the profile's choices):

- extension order, shuffled per connection: peet tls.ja3, peet tls.ja3_hash, browserleaks-tls ja4_o, browserleaks-tls ja4_ro, browserleaks-tls ja3_hash, browserleaks-tls ja3_text, impersonate-h2 tls.ja3.text, impersonate-h2 tls.ja3.hash, impersonate-h3 tls.ja3.text, impersonate-h3 tls.ja3.hash
- GREASE ECH payload length, one of 144/176/208/240: impersonate-h2 ext ECH payload length
- QUIC transport parameter order, shuffled per connection: impersonate-h3 http3.perk_hash, impersonate-h3 http3.perk_text, impersonate-h3 ext quic_transport_parameters order

Differences:

- peet `h2 header accept-language` (differs): browser `en-US,en;q=0.7`, mimicry `en-US,en;q=0.5`
- browserleaks-h2 `h2 header accept-language` (differs): browser `en-US,en;q=0.8`, mimicry `en-US,en;q=0.5`
- impersonate-h2 `http2 header accept-language` (differs): browser `en-US,en;q=0.9`, mimicry `en-US,en;q=0.5`
- impersonate-h3 `http3 header accept-language` (differs): browser `en-US,en;q=0.9`, mimicry `en-US,en;q=0.5`
```

## To do by hand

- Review the changes above; a hand-written section copied from the previous profile is unverified until the e2e tests pass against its inherited or new captures.
- `profiles/evidence/`: add the profile's notes to `profiles.md` (its column, or whose column to read, with inherited rows marked as decision 0035 says), and an entry in `gaps.md` for any new gap pinned.
- Gap tables keyed by profile name (generators' `sampleGaps`, the e2e tests' gap maps) apply to inherited scenarios through `capturesFrom`; a scenario recaptured for this version needs its own entry if the oddity recurs.
