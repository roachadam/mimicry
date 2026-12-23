# Refresh of chrome-159-macos, 2026-12-12

chrome 159.0.8154.59 on the second Mac, quick mode: new profile, copied from chrome-157-macos. Made by `go run ./cmd/refresh` (staging `.refresh/20261212-125211`).

## Captures

Every capture names chrome-159-macos with one user agent, and the browser's version was 159.0.8154.59 before and after the run.

User agent: `Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/159.0.0.0 Safari/537.36`

| Scenario | Samples | Measured | Estimated |
|---|---|---|---|
| page | 3 | 17s | 57s |
| http1 | 1 | 5s | 19s |
| kinds | 1 | 7s | 31s |
| kinds-http1 | 1 | 7s | 31s |
| kinds-plain | 1 | 7s | 31s |
| websocket | 1 | 35s | 2m11s |
| websocket-h2 | 1 | 7s | 2m11s |
| h3-discovery | 3 | 2m46s | 3m48s |
| h3-page | 3 | 40s | 2m3s |
| hrr | 3 | 20s | 1m18s |
| ech | 3 | 21s | 1m33s |
| h3-discovery.local-roots | 3 | 2m46s | 3m48s |
| h3-page.local-roots | 3 | 40s | 2m3s |
| ech-h3.local-roots | 3 | 20s | 1m18s |
| client-hints.local-roots | 3 | 1m11s | 3m33s |
| total | | 10m36s | 26m35s |

Wall time of the capture run (launches, copies and checks included): 11m2s.

## Inherited scenarios

Checked against these profiles' captures, version tokens rewritten (`capturesFrom`, decision 0035):

- bodiless: chrome-156-macos
- client-cert-ec: chrome-156-macos
- client-cert-ec-tls12: chrome-156-macos
- client-cert-rsa: chrome-156-macos
- client-cert-rsa-tls12: chrome-156-macos
- connections: chrome-155-macos
- cookies: chrome-155-macos
- cookies-edge: chrome-155-macos
- cookies-edge2: chrome-155-macos
- cors: chrome-155-macos
- cors-edge: chrome-155-macos
- cors-edge-cookies: chrome-156-macos
- explicit-table: chrome-155-macos
- h2-upload: chrome-156-macos
- h3-blackhole: chrome-155-macos
- h3-broken: chrome-155-macos
- h3-download: chrome-155-macos
- h3-early: chrome-155-macos
- h3-resume-table: chrome-156-macos
- h3-streams-blocked: chrome-156-macos
- h3-too-early: chrome-155-macos
- h3-v2: chrome-155-macos
- h3-vn: chrome-155-macos
- headers-order: chrome-155-macos
- http1-upload: chrome-156-macos
- huge-table: chrome-155-macos
- large-settings: chrome-155-macos
- nav-redirect-click: chrome-155-macos
- nav-redirect-click-cookies: chrome-156-macos
- nav-redirect-cs: chrome-155-macos
- nav-redirect-cs-cookies: chrome-156-macos
- nav-redirect-form: chrome-155-macos
- nav-redirect-form-cookies: chrome-156-macos
- nav-redirect-http: chrome-155-macos
- nav-redirect-http-cookies: chrome-156-macos
- nav-redirect-page: chrome-155-macos
- nav-redirect-page-cookies: chrome-156-macos
- nav-redirect-so: chrome-155-macos
- nav-redirect-so-cookies: chrome-156-macos
- nav-redirect-ss: chrome-155-macos
- nav-redirect-ss-cookies: chrome-156-macos
- proxy-auth: chrome-155-macos
- proxy-connect: chrome-155-macos
- proxy-https: chrome-156-macos
- proxy-https-auth: chrome-156-macos
- proxy-https-h1: chrome-156-macos
- proxy-https-h1-auth: chrome-156-macos
- proxy-plain: chrome-155-macos
- proxy-plain-auth: chrome-155-macos
- proxy-socks4: chrome-157-macos
- proxy-socks5: chrome-155-macos
- proxy-websocket: chrome-155-macos
- proxy-websocket-auth: chrome-155-macos
- proxy-websocket-socks5: chrome-155-macos
- redirects2: chrome-155-macos
- redirects2-cookies: chrome-156-macos
- replay-github.com: chrome-155-macos
- replay-nike.com: chrome-155-macos
- replay-nytimes.com: chrome-155-macos
- replay-ticketmaster.com: chrome-155-macos
- replay-walmart.com: chrome-155-macos
- replay-zillow.com: chrome-155-macos
- resume: chrome-156-macos
- resume-tls12: chrome-155-macos
- set-cookie: chrome-155-macos
- slow-idle: chrome-155-macos
- small-limits: chrome-155-macos
- urls: chrome-156-macos

## Changes from chrome-157-macos

Version strings and the navigation's accept-encoding, rewritten in the previous profile before comparing (`capture.NewRewriter`):

- user-agent: `Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/157.0.0.0 Safari/537.36` → `Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/159.0.0.0 Safari/537.36`
- sec-ch-ua: `"Not-A.Brand";v="99", "Google Chrome";v="157", "Chromium";v="157"` → `"Google Chrome";v="159", "Not/A)Brand";v="8", "Chromium";v="159"`
- accept-encoding: `gzip, deflate, br, zstd` → `gzip, deflate, br, zstd`

Lists the browser shuffles on every connection (the QUIC transport parameters, their shuffled versions) are compared as sets.

### Name, version, inheritance

- `capturesFrom.proxy-socks4`: (none) → `"chrome-157-macos"`
- `name`: `"chrome-157-macos"` → `"chrome-159-macos"`
- `version`: `"157"` → `"159"`

### From the new captures (cmd/refresh: tls base, http2 preface, headers, http1.headers)

- `tls.realEch.inner.extensions[0].type`: `"0x0000"` → `"0x002b"`
- `tls.realEch.inner.extensions[0].versions`: (none) → `["GREASE","0x0304"]`
- `tls.realEch.inner.extensions[1].type`: `"0x002b"` → `"0xfe0d"`
- `tls.realEch.inner.extensions[1].versions`: `["GREASE","0x0304"]` → (none)
- `tls.realEch.inner.extensions[2].type`: `"0xfe0d"` → `"0x0000"`

### Generated (hellogen: the hello's shape, tls.websocketH1, tls.quic, tls.helloRetry, tls.x25519Reuse, tls.trailingDotSni, tls.clientAuth, http2.openingRecords, http2.goawayReply, http1.uploadRecords; h3gen: quic, http3; kindsgen: kinds, context, variants, emptyBody, clientHints, urls, http3 headers and priorities)

- `clientHints.fullVersion`: `"157.0.8103.39"` → `"159.0.8154.59"`
- `clientHints.machine.platformVersion`: `"26.2.0"` → `"27.2.1"`
- `clientHints.machine.viewportHeight`: `1195` → `1201`
- `quic.crypto.head.max`: `86` → `85`
- `quic.crypto.head.min`: `56` → `55`

### Hand-written, copied from the previous profile

No change.

## Deprecation

No chrome profile beyond the newest 5 supported ones; none deprecated.

## Verification

Tests (`MIMICRY_PROFILES=chrome-159-macos go test -count=1 ./e2e/ ./cmd/hellogen/ ./cmd/h3gen/ ./cmd/kindsgen/ (harness), go test -count=1 ./profiles/ ./cmd/profilegen/ (library)`, 4m9s): failed: ./e2e/ ./cmd/hellogen/ ./cmd/h3gen/ ./cmd/kindsgen/: exit status 1. Output: `.refresh/20261212-125211/chrome/tests.log`.

```
--- FAIL: TestClientHintsMatchesBrowser (0.00s)
--- FAIL: TestClientHintsMatchesBrowser (0.00s)
    --- FAIL: TestClientHintsMatchesBrowser/chrome-159-macos (17.59s)
        clienthints_test.go:41: plans checked against the wire: map[HTTP/1.1:6 HTTP/2.0:71 HTTP/3.0:7 restarts:6], 75 with the protocol decided before sending
        clienthints_test.go:44: /h3/next.width-img #1: header lines differ from every sample's; against the first that sent it:  line 4 of 33 (want 35):
             got device-memory: 16
            want width: 100
        clienthints_test.go:44: /h3/b.nav #1: went h2 www.ch-b.test #2, browser h2 www.ch-b.test #4
        clienthints_test.go:44: /h3/b.fetch #1: went h2 www.ch-b.test #2, browser h2 www.ch-b.test #4
--- FAIL: TestECHMatchesBrowser (0.03s)
        clienthints_test.go:44: /h3/next.width-img #1: header lines differ from every sample's; against the first that sent it:  line 4 of 33 (want 35):
             got device-memory: 16
            want width: 100
        clienthints_test.go:44: /h3/b.nav #1: went h2 www.ch-b.test #2, browser h2 www.ch-b.test #4
        clienthints_test.go:44: /h3/b.fetch #1: went h2 www.ch-b.test #2, browser h2 www.ch-b.test #4
--- FAIL: TestECHMatchesBrowser (0.03s)
    --- FAIL: TestECHMatchesBrowser/chrome-159-macos (0.03s)
              want null
               got ["4:0x0029"]
        ech_test.go:67: sample 3, connection 2 (www.ech.test): inner: tls.extensions[0x0029]:
              want (missing)
               got {"type":"0x0029"}
        ech_test.go:67: sample 3, connection 2 (www.ech.test): inner padding differs from the browser's
--- FAIL: TestHTTP3MatchesBrowser (0.00s)
               got ["4:0x0029"]
        ech_test.go:67: sample 3, connection 2 (www.ech.test): inner: tls.extensions[0x0029]:
              want (missing)
               got {"type":"0x0029"}
        ech_test.go:67: sample 3, connection 2 (www.ech.test): inner padding differs from the browser's
--- FAIL: TestHTTP3MatchesBrowser (0.00s)
    --- FAIL: TestHTTP3MatchesBrowser/chrome-159-macos/rules (0.03s)
              want (missing)
               got {"type":"0x0029"}
        ech_test.go:67: sample 3, connection 2 (www.ech.test): inner padding differs from the browser's
--- FAIL: TestHTTP3MatchesBrowser (0.00s)
    --- FAIL: TestHTTP3MatchesBrowser/chrome-159-macos/rules (0.03s)
        http3_test.go:73: h3-discovery.local-roots sample 2 connection 2 (www.h3-b.test): the profile's rule does not describe the browser: packet numbers: Handshake 3 after 5, not one rising counter from 1
FAIL
               got {"type":"0x0029"}
        ech_test.go:67: sample 3, connection 2 (www.ech.test): inner padding differs from the browser's
--- FAIL: TestHTTP3MatchesBrowser (0.00s)
    --- FAIL: TestHTTP3MatchesBrowser/chrome-159-macos/rules (0.03s)
        http3_test.go:73: h3-discovery.local-roots sample 2 connection 2 (www.h3-b.test): the profile's rule does not describe the browser: packet numbers: Handshake 3 after 5, not one rising counter from 1
FAIL
FAIL	github.com/roachadam/mimicry/internal/harness/e2e	246.803s
        http3_test.go:73: h3-discovery.local-roots sample 2 connection 2 (www.h3-b.test): the profile's rule does not describe the browser: packet numbers: Handshake 3 after 5, not one rising counter from 1
FAIL
FAIL	github.com/roachadam/mimicry/internal/harness/e2e	246.803s
ok  	github.com/roachadam/mimicry/internal/harness/cmd/hellogen	4.213s
ok  	github.com/roachadam/mimicry/internal/harness/cmd/h3gen	0.536s
ok  	github.com/roachadam/mimicry/internal/harness/cmd/kindsgen	0.354s
FAIL
```

realcheck (`realcheck -browsers chrome -profiles chrome-159-macos (on the second Mac)`, 1m25s): ran. Output: `.refresh/20261212-125211/chrome/realcheck/compare.md`.

```
# Echo endpoints: browser vs mimicry

## browser-chrome-159-macos vs chrome-159-macos

| Endpoint | Browser proto (tries) | mimicry proto (tries) | Fields | Same | Random by design | Differ | One side only |
|---|---|---|---|---|---|---|---|
| peet | h2 (1) | h2 (1) | 60 | 58 | 2 | 0 | 0 |
| browserleaks-tls |  (1) |  (1) | 11 | 7 | 4 | 0 | 0 |
| browserleaks-h2 |  (1) |  (1) | 41 | 23 | 0 | 0 | 18 |
| impersonate-h2 | h2 (1) | h2 (1) | 53 | 50 | 3 | 0 | 0 |
| impersonate-h3 | h3 (2) | h3 (2) | 47 | 42 | 5 | 0 | 0 |

| Field | Browser | mimicry | |
|---|---|---|---|
| JA4 | `t13d1517h2_8daaf6152771_cb7bf5808d99` | `t13d1517h2_8daaf6152771_cb7bf5808d99` | ✓ |
| JA3 hash, extensions sorted (JA3N) | `bd4930bd9b000ee684830e44bab76fdf` | `bd4930bd9b000ee684830e44bab76fdf` | ✓ |
| JA3 hash, as sent | `65fd6c42dd319ffeb480c8a8d3d4333d` | `7a3fee050a2e52fe65c0bd4efb7ca03d` | ✓ random: extension order, shuffled per connection |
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

- browserleaks-h2 `h2 #2 header order` (browser only): browser `:method,:authority,:scheme,:path,sec-ch-ua-platform,user-agent,sec-ch-ua,sec-ch-ua-mobile,accept,sec-fetch-site,sec-fetch-mode,sec-fetch-dest,referer,accept-encoding,accept-language,priority`, mimicry –
- browserleaks-h2 `h2 #2 header :method` (browser only): browser `GET`, mimicry –
- browserleaks-h2 `h2 #2 header :authority` (browser only): browser `tls.browserleaks.com`, mimicry –
- browserleaks-h2 `h2 #2 header :scheme` (browser only): browser `https`, mimicry –
- browserleaks-h2 `h2 #2 header :path` (browser only): browser `/favicon.ico`, mimicry –
- browserleaks-h2 `h2 #2 header sec-ch-ua-platform` (browser only): browser `"macOS"`, mimicry –
- browserleaks-h2 `h2 #2 header user-agent` (browser only): browser `Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/<ip> Safari/537.36`, mimicry –
- browserleaks-h2 `h2 #2 header sec-ch-ua` (browser only): browser `"Google Chrome";v="159", "Not/A)Brand";v="8", "Chromium";v="159"`, mimicry –
- browserleaks-h2 `h2 #2 header sec-ch-ua-mobile` (browser only): browser `?0`, mimicry –
- browserleaks-h2 `h2 #2 header accept` (browser only): browser `image/jxl,image/avif,image/webp,image/apng,image/svg+xml,image/*,*/*;q=0.8`, mimicry –
- browserleaks-h2 `h2 #2 header sec-fetch-site` (browser only): browser `same-origin`, mimicry –
- browserleaks-h2 `h2 #2 header sec-fetch-mode` (browser only): browser `no-cors`, mimicry –
- browserleaks-h2 `h2 #2 header sec-fetch-dest` (browser only): browser `image`, mimicry –
- browserleaks-h2 `h2 #2 header referer` (browser only): browser `https://tls.browserleaks.com/json`, mimicry –
- browserleaks-h2 `h2 #2 header accept-encoding` (browser only): browser `gzip, deflate, br, zstd`, mimicry –
- browserleaks-h2 `h2 #2 header accept-language` (browser only): browser `en-US,en;q=0.9`, mimicry –
- browserleaks-h2 `h2 #2 header priority` (browser only): browser `u=1, i`, mimicry –
- browserleaks-h2 `frame 3` (browser only): browser `{"flags":[{"id":1,"name":"END_STREAM"},{"id":4,"name":"END_HEADERS"},{"id":32,"name":"PRIORITY"}],"flags_raw":37,"id":1,"name":"HEADERS","priority":{"exclusive":1,"stream_dependency":1,"weight":220},"stream_id":3}`, mimicry –
```

## To do by hand

- Review the changes above; a hand-written section copied from the previous profile is unverified until the e2e tests pass against its inherited or new captures.
- `profiles/evidence/`: add the profile's notes to `profiles.md` (its column, or whose column to read, with inherited rows marked as decision 0035 says), and an entry in `gaps.md` for any new gap pinned.
- Gap tables keyed by profile name (generators' `sampleGaps`, the e2e tests' gap maps) apply to inherited scenarios through `capturesFrom`; a scenario recaptured for this version needs its own entry if the oddity recurs.
