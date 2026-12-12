# Refresh of brave-159-macos, 2026-12-12

brave 159.1.101.63 on the second Mac, quick mode: new profile, copied from brave-157-macos. Made by `go run ./cmd/refresh` (staging `.refresh/20261212-125211`).

## Captures

Every capture names brave-159-macos with one user agent, and the browser's version was 159.1.101.63 before and after the run.

User agent: `Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/159.0.0.0 Safari/537.36`

| Scenario | Samples | Measured | Estimated |
|---|---|---|---|
| page | 3 | 17s | 57s |
| http1 | 1 | 5s | 19s |
| kinds | 1 | 7s | 31s |
| kinds-http1 | 1 | 6s | 31s |
| kinds-plain | 1 | 7s | 31s |
| websocket | 1 | 36s | 2m11s |
| websocket-h2 | 1 | 7s | 2m11s |
| h3-discovery | 3 | 2m46s | 3m48s |
| h3-page | 3 | 40s | 2m3s |
| hrr | 3 | 20s | 1m18s |
| ech | 3 | 21s | 1m33s |
| h3-discovery.local-roots | 3 | 2m46s | 3m48s |
| h3-page.local-roots | 3 | 40s | 2m3s |
| ech-h3.local-roots | 3 | 20s | 1m18s |
| client-hints.local-roots | 3 | 1m12s | 3m33s |
| total | | 10m36s | 26m35s |

Wall time of the capture run (launches, copies and checks included): 10m41s.

## Inherited scenarios

Checked against these profiles' captures, version tokens rewritten (`capturesFrom`, decision 0035):

- bodiless: brave-157-macos
- client-cert-ec: brave-157-macos
- client-cert-ec-tls12: brave-157-macos
- client-cert-rsa: brave-157-macos
- client-cert-rsa-tls12: brave-157-macos
- connections: brave-157-macos
- cookies: brave-157-macos
- cookies-edge: brave-157-macos
- cookies-edge2: brave-157-macos
- cors: brave-157-macos
- cors-edge: brave-157-macos
- cors-edge-cookies: brave-157-macos
- explicit-table: brave-157-macos
- h2-upload: brave-157-macos
- h3-blackhole: brave-157-macos
- h3-broken: brave-157-macos
- h3-download: brave-157-macos
- h3-early: brave-157-macos
- h3-resume-table: brave-157-macos
- h3-streams-blocked: brave-157-macos
- h3-too-early: brave-157-macos
- h3-v2: brave-157-macos
- h3-vn: brave-157-macos
- headers-order: brave-157-macos
- http1-upload: brave-157-macos
- huge-table: brave-157-macos
- large-settings: brave-157-macos
- nav-redirect-click: brave-157-macos
- nav-redirect-click-cookies: brave-157-macos
- nav-redirect-cs: brave-157-macos
- nav-redirect-cs-cookies: brave-157-macos
- nav-redirect-form: brave-157-macos
- nav-redirect-form-cookies: brave-157-macos
- nav-redirect-http: brave-157-macos
- nav-redirect-http-cookies: brave-157-macos
- nav-redirect-page: brave-157-macos
- nav-redirect-page-cookies: brave-157-macos
- nav-redirect-so: brave-157-macos
- nav-redirect-so-cookies: brave-157-macos
- nav-redirect-ss: brave-157-macos
- nav-redirect-ss-cookies: brave-157-macos
- proxy-auth: brave-157-macos
- proxy-connect: brave-157-macos
- proxy-https: brave-157-macos
- proxy-https-auth: brave-157-macos
- proxy-https-h1: brave-157-macos
- proxy-https-h1-auth: brave-157-macos
- proxy-plain: brave-157-macos
- proxy-plain-auth: brave-157-macos
- proxy-socks4: brave-157-macos
- proxy-socks5: brave-157-macos
- proxy-websocket: brave-157-macos
- proxy-websocket-auth: brave-157-macos
- proxy-websocket-socks5: brave-157-macos
- redirects2: brave-157-macos
- redirects2-cookies: brave-157-macos
- replay-github.com: brave-157-macos
- replay-nike.com: brave-157-macos
- replay-nytimes.com: brave-157-macos
- replay-ticketmaster.com: brave-157-macos
- replay-walmart.com: brave-157-macos
- replay-zillow.com: brave-157-macos
- resume: brave-157-macos
- resume-tls12: brave-157-macos
- set-cookie: brave-157-macos
- slow-idle: brave-157-macos
- small-limits: brave-157-macos
- urls: brave-157-macos

## Changes from brave-157-macos

Version strings and the navigation's accept-encoding, rewritten in the previous profile before comparing (`capture.NewRewriter`):

- user-agent: `Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/157.0.0.0 Safari/537.36` → `Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/159.0.0.0 Safari/537.36`
- sec-ch-ua: `"Not-A.Brand";v="99", "Brave";v="157", "Chromium";v="157"` → `"Brave";v="159", "Not/A)Brand";v="8", "Chromium";v="159"`
- accept-encoding: `gzip, deflate, br, zstd` → `gzip, deflate, br, zstd`

Lists the browser shuffles on every connection (the QUIC transport parameters, their shuffled versions) are compared as sets.

### Name, version, inheritance

- `capturesFrom`: (none) → `{"bodiless":"brave-157-macos","client-cert-ec":"brave-157-macos","client-cert-ec-tls12":"brave-157-macos","client-cert-rsa":"brave-157-macos","client-cert-rsa-tls12":"brave-157-macos","connections":"brave-157-macos","cookies":"brave-157-macos","cookies-edge":"brave-157-macos","cookies-edge2":"brave-…`
- `name`: `"brave-157-macos"` → `"brave-159-macos"`
- `version`: `"157"` → `"159"`

### From the new captures (cmd/refresh: tls base, http2 preface, headers, http1.headers)

- `tls.realEch.altSvcIgnored`: (none) → `true`
- `tls.realEch.inner.extensions[0].type`: `"0x002b"` → `"0x0000"`
- `tls.realEch.inner.extensions[0].versions`: `["GREASE","0x0304"]` → (none)
- `tls.realEch.inner.extensions[1].type`: `"0x0000"` → `"0xfe0d"`
- `tls.realEch.inner.extensions[2].type`: `"0xfe0d"` → `"0x002b"`
- `tls.realEch.inner.extensions[2].versions`: (none) → `["GREASE","0x0304"]`

### Generated (hellogen: the hello's shape, tls.websocketH1, tls.quic, tls.helloRetry, tls.x25519Reuse, tls.trailingDotSni, tls.clientAuth, http2.openingRecords, http2.goawayReply, http1.uploadRecords; h3gen: quic, http3; kindsgen: kinds, context, variants, emptyBody, clientHints, urls, http3 headers and priorities)

- `clientHints.fullVersion`: `"157.0.0.0"` → `"159.0.0.0"`
- `clientHints.hints`: `["sec-ch-ua","sec-ch-ua-mobile","sec-ch-ua-arch","sec-ch-ua-platform","sec-ch-ua-platform-version","sec-ch-ua-model","sec-ch-ua-bitness","sec-ch-ua-wow64","sec-ch-ua-full-version-list"]` → `["sec-ch-viewport-width","sec-ch-viewport-height","sec-ch-ua","sec-ch-ua-mobile","sec-ch-ua-arch","sec-ch-ua-platform","sec-ch-ua-platform-version","sec-ch-ua-model","sec-ch-ua-bitness","sec-ch-ua-wow64","sec-ch-ua-full-version-list"]`
- `clientHints.machine.platformVersion`: `"26.2.0"` → `"27.2.1"`
- `clientHints.machine.viewportHeight`: `953` → `1207`
- `clientHints.tableOrder`: `["sec-ch-ua","sec-ch-ua-mobile","sec-ch-ua-arch","sec-ch-ua-platform","sec-ch-ua-platform-version","sec-ch-ua-model","sec-ch-ua-full-version-list","sec-ch-ua-bitness","sec-ch-ua-wow64"]` → `["sec-ch-ua","sec-ch-ua-mobile","sec-ch-ua-arch","sec-ch-ua-platform","sec-ch-ua-platform-version","sec-ch-ua-model","sec-ch-ua-full-version-list","sec-ch-ua-bitness","sec-ch-ua-wow64","sec-ch-viewport-width","sec-ch-viewport-height"]`
- `quic.crypto.head.max`: `86` → `85`
- `quic.crypto.head.min`: `55` → `56`

### Hand-written, copied from the previous profile

No change.

## Deprecation

No brave profile beyond the newest 5 supported ones; none deprecated.

## Verification

Tests (`MIMICRY_PROFILES=brave-159-macos go test -count=1 ./e2e/ ./cmd/hellogen/ ./cmd/h3gen/ ./cmd/kindsgen/ (harness), go test -count=1 ./profiles/ ./cmd/profilegen/ (library)`, 4m11s): failed: ./e2e/ ./cmd/hellogen/ ./cmd/h3gen/ ./cmd/kindsgen/: exit status 1. Output: `.refresh/20261212-125211/brave/tests.log`.

```
--- FAIL: TestClientHintsMatchesBrowser (0.00s)
--- FAIL: TestClientHintsMatchesBrowser (0.00s)
    --- FAIL: TestClientHintsMatchesBrowser/brave-159-macos (17.63s)
--- FAIL: TestClientHintsMatchesBrowser (0.00s)
    --- FAIL: TestClientHintsMatchesBrowser/brave-159-macos (17.63s)
        clienthints_test.go:41: plans checked against the wire: map[HTTP/1.1:6 HTTP/2.0:71 HTTP/3.0:7 restarts:6], 75 with the protocol decided before sending
        clienthints_test.go:44: /h3/b.nav #1: went h2 www.ch-b.test #2, browser h2 www.ch-b.test #4
        clienthints_test.go:44: /h3/b.fetch #1: went h2 www.ch-b.test #2, browser h2 www.ch-b.test #4
--- FAIL: TestHTTP3EdgeMatchesBrowser (0.07s)
--- FAIL: TestClientHintsMatchesBrowser (0.00s)
    --- FAIL: TestClientHintsMatchesBrowser/brave-159-macos (17.63s)
        clienthints_test.go:41: plans checked against the wire: map[HTTP/1.1:6 HTTP/2.0:71 HTTP/3.0:7 restarts:6], 75 with the protocol decided before sending
        clienthints_test.go:44: /h3/b.nav #1: went h2 www.ch-b.test #2, browser h2 www.ch-b.test #4
        clienthints_test.go:44: /h3/b.fetch #1: went h2 www.ch-b.test #2, browser h2 www.ch-b.test #4
--- FAIL: TestHTTP3EdgeMatchesBrowser (0.07s)
    --- FAIL: TestHTTP3EdgeMatchesBrowser/brave-159-macos/h3-broken/fast (72.06s)
        http3_edge_test.go:154: edge request /h3/silent6.so delay ms: 1 (browser 1..2)
        http3_edge_test.go:154: edge request /h3/warm.cs delay ms: 1 (browser 4..10)
        http3_edge_test.go:154: mimicry: QUIC www.h3-a.test (connection 1) moved to a new path 153.1 ms after its last request: 4.00 of its 38.3 ms PTOs (2 probes; RFC 9002 on its trace's RTT samples: at least 30.8 ms)
        http3_edge_test.go:154: browser sample 1: QUIC www.h3-a.test (connection 1) moved to a new path 122.3 ms after its last request: 3.48 of its 35.1 ms PTOs (2 probes; RFC 9002 on its trace's RTT samples: at least 27.6 ms); want 4
        http3_edge_test.go:154: browser sample 2: QUIC www.h3-a.test (connection 1) moved to a new path 127.1 ms after its last request: 3.41 of its 37.2 ms PTOs (2 probes; RFC 9002 on its trace's RTT samples: at least 27.6 ms); want 4
        http3_edge_test.go:154: browser sample 3: QUIC www.h3-a.test (connection 1) moved to a new path 119.1 ms after its last request: 3.72 of its 32.1 ms PTOs (2 probes; RFC 9002 on its trace's RTT samples: at least 27.6 ms)
    --- FAIL: TestHTTP3EdgeMatchesBrowser/brave-159-macos/h3-broken/browser (72.07s)
        http3_edge_test.go:154: edge request /h3/warm.cs delay ms: 1 (browser 4..10)
        http3_edge_test.go:154: mimicry: QUIC www.h3-a.test (connection 1) moved to a new path 142.0 ms after its last request: 4.00 of its 35.5 ms PTOs (2 probes; RFC 9002 on its trace's RTT samples: at least 29.3 ms)
        http3_edge_test.go:154: browser sample 1: QUIC www.h3-a.test (connection 1) moved to a new path 122.3 ms after its last request: 3.48 of its 35.1 ms PTOs (2 probes; RFC 9002 on its trace's RTT samples: at least 27.6 ms); want 4
        http3_edge_test.go:154: browser sample 2: QUIC www.h3-a.test (connection 1) moved to a new path 127.1 ms after its last request: 3.41 of its 37.2 ms PTOs (2 probes; RFC 9002 on its trace's RTT samples: at least 27.6 ms); want 4
        http3_edge_test.go:154: browser sample 3: QUIC www.h3-a.test (connection 1) moved to a new path 119.1 ms after its last request: 3.72 of its 32.1 ms PTOs (2 probes; RFC 9002 on its trace's RTT samples: at least 27.6 ms)
    http3_edge_test.go:75: brave-159-macos: the dials (resumed true): 25 with BrowserDialDelay, 19 without
--- FAIL: TestHTTP3MatchesBrowser (0.00s)
        http3_edge_test.go:154: mimicry: QUIC www.h3-a.test (connection 1) moved to a new path 142.0 ms after its last request: 4.00 of its 35.5 ms PTOs (2 probes; RFC 9002 on its trace's RTT samples: at least 29.3 ms)
        http3_edge_test.go:154: browser sample 1: QUIC www.h3-a.test (connection 1) moved to a new path 122.3 ms after its last request: 3.48 of its 35.1 ms PTOs (2 probes; RFC 9002 on its trace's RTT samples: at least 27.6 ms); want 4
        http3_edge_test.go:154: browser sample 2: QUIC www.h3-a.test (connection 1) moved to a new path 127.1 ms after its last request: 3.41 of its 37.2 ms PTOs (2 probes; RFC 9002 on its trace's RTT samples: at least 27.6 ms); want 4
        http3_edge_test.go:154: browser sample 3: QUIC www.h3-a.test (connection 1) moved to a new path 119.1 ms after its last request: 3.72 of its 32.1 ms PTOs (2 probes; RFC 9002 on its trace's RTT samples: at least 27.6 ms)
    http3_edge_test.go:75: brave-159-macos: the dials (resumed true): 25 with BrowserDialDelay, 19 without
--- FAIL: TestHTTP3MatchesBrowser (0.00s)
    --- FAIL: TestHTTP3MatchesBrowser/brave-159-macos/rules (0.03s)
        http3_edge_test.go:154: browser sample 2: QUIC www.h3-a.test (connection 1) moved to a new path 127.1 ms after its last request: 3.41 of its 37.2 ms PTOs (2 probes; RFC 9002 on its trace's RTT samples: at least 27.6 ms); want 4
        http3_edge_test.go:154: browser sample 3: QUIC www.h3-a.test (connection 1) moved to a new path 119.1 ms after its last request: 3.72 of its 32.1 ms PTOs (2 probes; RFC 9002 on its trace's RTT samples: at least 27.6 ms)
    http3_edge_test.go:75: brave-159-macos: the dials (resumed true): 25 with BrowserDialDelay, 19 without
--- FAIL: TestHTTP3MatchesBrowser (0.00s)
    --- FAIL: TestHTTP3MatchesBrowser/brave-159-macos/rules (0.03s)
        http3_test.go:73: h3-discovery.local-roots sample 3 connection 5 (www.h3-b.test): the profile's rule does not describe the browser: packet numbers: the second Initial's in 1 bytes, not 2
FAIL
        http3_edge_test.go:154: browser sample 3: QUIC www.h3-a.test (connection 1) moved to a new path 119.1 ms after its last request: 3.72 of its 32.1 ms PTOs (2 probes; RFC 9002 on its trace's RTT samples: at least 27.6 ms)
    http3_edge_test.go:75: brave-159-macos: the dials (resumed true): 25 with BrowserDialDelay, 19 without
--- FAIL: TestHTTP3MatchesBrowser (0.00s)
    --- FAIL: TestHTTP3MatchesBrowser/brave-159-macos/rules (0.03s)
        http3_test.go:73: h3-discovery.local-roots sample 3 connection 5 (www.h3-b.test): the profile's rule does not describe the browser: packet numbers: the second Initial's in 1 bytes, not 2
FAIL
FAIL	github.com/roachadam/mimicry/internal/harness/e2e	248.093s
        http3_test.go:73: h3-discovery.local-roots sample 3 connection 5 (www.h3-b.test): the profile's rule does not describe the browser: packet numbers: the second Initial's in 1 bytes, not 2
FAIL
FAIL	github.com/roachadam/mimicry/internal/harness/e2e	248.093s
ok  	github.com/roachadam/mimicry/internal/harness/cmd/hellogen	4.488s
ok  	github.com/roachadam/mimicry/internal/harness/cmd/h3gen	0.536s
ok  	github.com/roachadam/mimicry/internal/harness/cmd/kindsgen	0.971s
FAIL
```

realcheck (`realcheck -browsers brave -profiles brave-159-macos (on the second Mac)`, 1m23s): ran. Output: `.refresh/20261212-125211/brave/realcheck/compare.md`.

```
# Echo endpoints: browser vs mimicry

## browser-brave-159-macos vs brave-159-macos

| Endpoint | Browser proto (tries) | mimicry proto (tries) | Fields | Same | Random by design | Differ | One side only |
|---|---|---|---|---|---|---|---|
| peet | h2 (1) | h2 (1) | 60 | 57 | 2 | 1 | 0 |
| browserleaks-tls |  (1) |  (1) | 11 | 7 | 4 | 0 | 0 |
| browserleaks-h2 |  (1) |  (1) | 43 | 23 | 0 | 1 | 19 |
| impersonate-h2 | h2 (1) | h2 (1) | 53 | 49 | 3 | 1 | 0 |
| impersonate-h3 | h3 (2) | h3 (2) | 47 | 40 | 6 | 1 | 0 |

| Field | Browser | mimicry | |
|---|---|---|---|
| JA4 | `t13d1516h2_8daaf6152771_806a8c22fdea` | `t13d1516h2_8daaf6152771_806a8c22fdea` | ✓ |
| JA3 hash, extensions sorted (JA3N) | `8e19337e7524d2573be54efb2b0784c9` | `8e19337e7524d2573be54efb2b0784c9` | ✓ |
| JA3 hash, as sent | `a93365aaccace29d7f5c073403f5a7b8` | `fb2f6ef0914f0657ec95da1184f429c6` | ✓ random: extension order, shuffled per connection |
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
- GREASE ECH payload length, one of 144/176/208/240: impersonate-h2 ext ECH payload length, impersonate-h3 ext ECH payload length
- QUIC transport parameter order, shuffled per connection: impersonate-h3 http3.perk_hash, impersonate-h3 http3.perk_text, impersonate-h3 ext quic_transport_parameters order

Differences:

- peet `h2 header accept-language` (differs): browser `en-US,en;q=0.8`, mimicry `en-US,en;q=0.6`
- browserleaks-h2 `h2 header accept-language` (differs): browser `en-US,en;q=0.7`, mimicry `en-US,en;q=0.5`
- browserleaks-h2 `h2 #2 header order` (browser only): browser `:method,:authority,:scheme,:path,sec-ch-ua-platform,user-agent,sec-ch-ua,sec-ch-ua-mobile,accept,sec-gpc,sec-fetch-site,sec-fetch-mode,sec-fetch-dest,referer,accept-encoding,accept-language,priority`, mimicry –
- browserleaks-h2 `h2 #2 header :method` (browser only): browser `GET`, mimicry –
- browserleaks-h2 `h2 #2 header :authority` (browser only): browser `tls.browserleaks.com`, mimicry –
- browserleaks-h2 `h2 #2 header :scheme` (browser only): browser `https`, mimicry –
- browserleaks-h2 `h2 #2 header :path` (browser only): browser `/favicon.ico`, mimicry –
- browserleaks-h2 `h2 #2 header sec-ch-ua-platform` (browser only): browser `"macOS"`, mimicry –
- browserleaks-h2 `h2 #2 header user-agent` (browser only): browser `Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/<ip> Safari/537.36`, mimicry –
- browserleaks-h2 `h2 #2 header sec-ch-ua` (browser only): browser `"Brave";v="159", "Not/A)Brand";v="8", "Chromium";v="159"`, mimicry –
- browserleaks-h2 `h2 #2 header sec-ch-ua-mobile` (browser only): browser `?0`, mimicry –
- browserleaks-h2 `h2 #2 header accept` (browser only): browser `image/jxl,image/avif,image/webp,image/apng,image/svg+xml,image/*,*/*;q=0.8`, mimicry –
- browserleaks-h2 `h2 #2 header sec-gpc` (browser only): browser `1`, mimicry –
- browserleaks-h2 `h2 #2 header sec-fetch-site` (browser only): browser `same-origin`, mimicry –
- browserleaks-h2 `h2 #2 header sec-fetch-mode` (browser only): browser `no-cors`, mimicry –
- browserleaks-h2 `h2 #2 header sec-fetch-dest` (browser only): browser `image`, mimicry –
- browserleaks-h2 `h2 #2 header referer` (browser only): browser `https://tls.browserleaks.com/json`, mimicry –
- browserleaks-h2 `h2 #2 header accept-encoding` (browser only): browser `gzip, deflate, br, zstd`, mimicry –
- browserleaks-h2 `h2 #2 header accept-language` (browser only): browser `en-US,en;q=0.7`, mimicry –
- browserleaks-h2 `h2 #2 header priority` (browser only): browser `u=1, i`, mimicry –
- browserleaks-h2 `frame 3` (browser only): browser `{"flags":[{"id":1,"name":"END_STREAM"},{"id":4,"name":"END_HEADERS"},{"id":32,"name":"PRIORITY"}],"flags_raw":37,"id":1,"name":"HEADERS","priority":{"exclusive":1,"stream_dependency":1,"weight":220},"stream_id":3}`, mimicry –
- impersonate-h2 `http2 header accept-language` (differs): browser `en-US,en;q=0.8`, mimicry `en-US,en;q=0.9`
- impersonate-h3 `http3 header accept-language` (differs): browser `en-US,en;q=0.8`, mimicry `en-US,en;q=0.9`
```

## To do by hand

- Review the changes above; a hand-written section copied from the previous profile is unverified until the e2e tests pass against its inherited or new captures.
- `profiles/evidence/`: add the profile's notes to `profiles.md` (its column, or whose column to read, with inherited rows marked as decision 0035 says), and an entry in `gaps.md` for any new gap pinned.
- Gap tables keyed by profile name (generators' `sampleGaps`, the e2e tests' gap maps) apply to inherited scenarios through `capturesFrom`; a scenario recaptured for this version needs its own entry if the oddity recurs.
