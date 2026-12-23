# Refresh of brave-159-windows, 2026-12-22

brave 159.1.101.68 on the Windows PC, quick mode: new profile, copied from brave-157-windows. Made by `go run ./cmd/refresh` (staging `.refresh/20261222-213115`).

## Captures

Every capture names brave-159-windows with one user agent, and the browser's version was 159.1.101.68 before and after the run.

User agent: `Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/159.0.0.0 Safari/537.36`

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
| total | | 10m44s | 26m35s |

Wall time of the capture run (launches, copies and checks included): 10m55s.

## Inherited scenarios

Checked against these profiles' captures, version tokens rewritten (`capturesFrom`, decision 0035):

- bodiless: brave-157-windows
- client-cert-ec: brave-157-windows
- client-cert-ec-tls12: brave-157-windows
- client-cert-rsa: brave-157-windows
- client-cert-rsa-tls12: brave-157-windows
- connections: brave-157-windows
- cookies: brave-157-windows
- cookies-edge: brave-157-windows
- cookies-edge2: brave-157-windows
- cors: brave-157-windows
- cors-edge: brave-157-windows
- cors-edge-cookies: brave-157-windows
- explicit-table: brave-157-windows
- h2-upload: brave-157-windows
- h3-blackhole: brave-157-windows
- h3-broken: brave-157-windows
- h3-download: brave-157-windows
- h3-early: brave-157-windows
- h3-resume-table: brave-157-windows
- h3-streams-blocked: brave-157-windows
- h3-too-early: brave-157-windows
- h3-v2: brave-157-windows
- h3-vn: brave-157-windows
- headers-order: brave-157-windows
- http1-upload: brave-157-windows
- huge-table: brave-157-windows
- large-settings: brave-157-windows
- nav-redirect-click: brave-157-windows
- nav-redirect-click-cookies: brave-157-windows
- nav-redirect-cs: brave-157-windows
- nav-redirect-cs-cookies: brave-157-windows
- nav-redirect-form: brave-157-windows
- nav-redirect-form-cookies: brave-157-windows
- nav-redirect-http: brave-157-windows
- nav-redirect-http-cookies: brave-157-windows
- nav-redirect-page: brave-157-windows
- nav-redirect-page-cookies: brave-157-windows
- nav-redirect-so: brave-157-windows
- nav-redirect-so-cookies: brave-157-windows
- nav-redirect-ss: brave-157-windows
- nav-redirect-ss-cookies: brave-157-windows
- proxy-auth: brave-157-windows
- proxy-connect: brave-157-windows
- proxy-https: brave-157-windows
- proxy-https-auth: brave-157-windows
- proxy-https-h1: brave-157-windows
- proxy-https-h1-auth: brave-157-windows
- proxy-plain: brave-157-windows
- proxy-plain-auth: brave-157-windows
- proxy-socks4: brave-157-windows
- proxy-socks5: brave-157-windows
- proxy-websocket: brave-157-windows
- proxy-websocket-auth: brave-157-windows
- proxy-websocket-socks5: brave-157-windows
- redirects2: brave-157-windows
- redirects2-cookies: brave-157-windows
- replay-github.com: brave-157-windows
- replay-nike.com: brave-157-windows
- replay-nytimes.com: brave-157-windows
- replay-ticketmaster.com: brave-157-windows
- replay-walmart.com: brave-157-windows
- replay-zillow.com: brave-157-windows
- resume: brave-157-windows
- resume-tls12: brave-157-windows
- set-cookie: brave-157-windows
- slow-idle: brave-157-windows
- small-limits: brave-157-windows
- urls: brave-157-windows

## Changes from brave-157-windows

Version strings and the navigation's accept-encoding, rewritten in the previous profile before comparing (`capture.NewRewriter`):

- user-agent: `Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/157.0.0.0 Safari/537.36` → `Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/159.0.0.0 Safari/537.36`
- sec-ch-ua: `"Not-A.Brand";v="99", "Brave";v="157", "Chromium";v="157"` → `"Brave";v="159", "Not/A)Brand";v="8", "Chromium";v="159"`
- accept-encoding: `gzip, deflate, br, zstd` → `gzip, deflate, br, zstd`

Lists the browser shuffles on every connection (the QUIC transport parameters, their shuffled versions) are compared as sets.

### Name, version, inheritance

- `capturesFrom`: (none) → `{"bodiless":"brave-157-windows","client-cert-ec":"brave-157-windows","client-cert-ec-tls12":"brave-157-windows","client-cert-rsa":"brave-157-windows","client-cert-rsa-tls12":"brave-157-windows","connections":"brave-157-windows","cookies":"brave-157-windows","cookies-edge":"brave-157-windows","cookie…`
- `name`: `"brave-157-windows"` → `"brave-159-windows"`
- `version`: `"157"` → `"159"`

### From the new captures (cmd/refresh: tls base, http2 preface, headers, http1.headers)

- `tls.realEch.altSvcIgnored`: (none) → `true`

### Generated (hellogen: the hello's shape, tls.websocketH1, tls.quic, tls.helloRetry, tls.x25519Reuse, tls.trailingDotSni, tls.clientAuth, http2.openingRecords, http2.goawayReply, http1.uploadRecords; h3gen: quic, http3; kindsgen: kinds, context, variants, emptyBody, clientHints, urls, http3 headers and priorities)

- `clientHints.fullVersion`: `"157.0.0.0"` → `"159.0.0.0"`
- `clientHints.hints`: `["sec-ch-ua","sec-ch-ua-mobile","sec-ch-ua-arch","sec-ch-ua-platform","sec-ch-ua-platform-version","sec-ch-ua-model","sec-ch-ua-bitness","sec-ch-ua-wow64","sec-ch-ua-full-version-list"]` → `["sec-ch-viewport-width","sec-ch-viewport-height","sec-ch-ua","sec-ch-ua-mobile","sec-ch-ua-arch","sec-ch-ua-platform","sec-ch-ua-platform-version","sec-ch-ua-model","sec-ch-ua-bitness","sec-ch-ua-wow64","sec-ch-ua-full-version-list"]`
- `clientHints.machine.viewportHeight`: `953` → `619`
- `clientHints.machine.viewportWidth`: `1200` → `988`
- `clientHints.tableOrder`: `["sec-ch-ua","sec-ch-ua-mobile","sec-ch-ua-arch","sec-ch-ua-platform","sec-ch-ua-platform-version","sec-ch-ua-model","sec-ch-ua-full-version-list","sec-ch-ua-bitness","sec-ch-ua-wow64"]` → `["sec-ch-ua","sec-ch-ua-mobile","sec-ch-ua-arch","sec-ch-ua-platform","sec-ch-ua-platform-version","sec-ch-ua-model","sec-ch-ua-full-version-list","sec-ch-ua-bitness","sec-ch-ua-wow64","sec-ch-viewport-width","sec-ch-viewport-height"]`
- `http3.greaseFrame.maxLength`: `2` → `3`
- `quic.crypto.head.max`: `84` → `85`
- `quic.transportParameters[13].maxLength`: `14` → `15`

### Hand-written, copied from the previous profile

No change.

## Deprecation

No brave profile beyond the newest 5 supported ones; none deprecated.

## Verification

Tests (`MIMICRY_PROFILES=brave-159-windows go test -count=1 ./e2e/ ./cmd/hellogen/ ./cmd/h3gen/ ./cmd/kindsgen/ (harness), go test -count=1 ./profiles/ ./cmd/profilegen/ (library)`, 4m12s): failed: ./e2e/ ./cmd/hellogen/ ./cmd/h3gen/ ./cmd/kindsgen/: exit status 1. Output: `.refresh/20261222-213115/brave-windows/tests.log`.

```
--- FAIL: TestClientHintsMatchesBrowser (0.00s)
--- FAIL: TestClientHintsMatchesBrowser (0.00s)
    --- FAIL: TestClientHintsMatchesBrowser/brave-159-windows (17.61s)
--- FAIL: TestClientHintsMatchesBrowser (0.00s)
    --- FAIL: TestClientHintsMatchesBrowser/brave-159-windows (17.61s)
        clienthints_test.go:41: plans checked against the wire: map[HTTP/1.1:6 HTTP/2.0:71 HTTP/3.0:7 restarts:6], 75 with the protocol decided before sending
        clienthints_test.go:44: /h3/b.nav #1: went h2 www.ch-b.test #2, browser h2 www.ch-b.test #4
        clienthints_test.go:44: /h3/b.fetch #1: went h2 www.ch-b.test #2, browser h2 www.ch-b.test #4
FAIL
--- FAIL: TestClientHintsMatchesBrowser (0.00s)
    --- FAIL: TestClientHintsMatchesBrowser/brave-159-windows (17.61s)
        clienthints_test.go:41: plans checked against the wire: map[HTTP/1.1:6 HTTP/2.0:71 HTTP/3.0:7 restarts:6], 75 with the protocol decided before sending
        clienthints_test.go:44: /h3/b.nav #1: went h2 www.ch-b.test #2, browser h2 www.ch-b.test #4
        clienthints_test.go:44: /h3/b.fetch #1: went h2 www.ch-b.test #2, browser h2 www.ch-b.test #4
FAIL
FAIL	github.com/roachadam/mimicry/internal/harness/e2e	248.599s
        clienthints_test.go:44: /h3/b.fetch #1: went h2 www.ch-b.test #2, browser h2 www.ch-b.test #4
FAIL
FAIL	github.com/roachadam/mimicry/internal/harness/e2e	248.599s
ok  	github.com/roachadam/mimicry/internal/harness/cmd/hellogen	4.529s
ok  	github.com/roachadam/mimicry/internal/harness/cmd/h3gen	0.558s
ok  	github.com/roachadam/mimicry/internal/harness/cmd/kindsgen	1.000s
FAIL
```

realcheck (`realcheck -browsers brave -profiles brave-159-windows (on the Windows PC)`, 1m27s): ran. Output: `.refresh/20261222-213115/brave-windows/realcheck/compare.md`.

```
# Echo endpoints: browser vs mimicry

## browser-brave-159-windows vs brave-159-windows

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
| JA3 hash, as sent | `d8cb0aec18e0c1071a48a34f1dd2af5c` | `0b43958c7754d5d21c3fd14b9c9e4326` | ✓ random: extension order, shuffled per connection |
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

- peet `h2 header accept-language` (differs): browser `en-US,en;q=0.5`, mimicry `en-US,en;q=0.6`
- browserleaks-h2 `h2 header accept-language` (differs): browser `en-US,en;q=0.8`, mimicry `en-US,en;q=0.6`
- browserleaks-h2 `h2 #2 header order` (browser only): browser `:method,:authority,:scheme,:path,sec-ch-ua-platform,user-agent,sec-ch-ua,sec-ch-ua-mobile,accept,sec-gpc,sec-fetch-site,sec-fetch-mode,sec-fetch-dest,referer,accept-encoding,accept-language,priority`, mimicry –
- browserleaks-h2 `h2 #2 header :method` (browser only): browser `GET`, mimicry –
- browserleaks-h2 `h2 #2 header :authority` (browser only): browser `tls.browserleaks.com`, mimicry –
- browserleaks-h2 `h2 #2 header :scheme` (browser only): browser `https`, mimicry –
- browserleaks-h2 `h2 #2 header :path` (browser only): browser `/favicon.ico`, mimicry –
- browserleaks-h2 `h2 #2 header sec-ch-ua-platform` (browser only): browser `"Windows"`, mimicry –
- browserleaks-h2 `h2 #2 header user-agent` (browser only): browser `Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/<ip> Safari/537.36`, mimicry –
- browserleaks-h2 `h2 #2 header sec-ch-ua` (browser only): browser `"Brave";v="159", "Not/A)Brand";v="8", "Chromium";v="159"`, mimicry –
- browserleaks-h2 `h2 #2 header sec-ch-ua-mobile` (browser only): browser `?0`, mimicry –
- browserleaks-h2 `h2 #2 header accept` (browser only): browser `image/jxl,image/avif,image/webp,image/apng,image/svg+xml,image/*,*/*;q=0.8`, mimicry –
- browserleaks-h2 `h2 #2 header sec-gpc` (browser only): browser `1`, mimicry –
- browserleaks-h2 `h2 #2 header sec-fetch-site` (browser only): browser `same-origin`, mimicry –
- browserleaks-h2 `h2 #2 header sec-fetch-mode` (browser only): browser `no-cors`, mimicry –
- browserleaks-h2 `h2 #2 header sec-fetch-dest` (browser only): browser `image`, mimicry –
- browserleaks-h2 `h2 #2 header referer` (browser only): browser `https://tls.browserleaks.com/json`, mimicry –
- browserleaks-h2 `h2 #2 header accept-encoding` (browser only): browser `gzip, deflate, br, zstd`, mimicry –
- browserleaks-h2 `h2 #2 header accept-language` (browser only): browser `en-US,en;q=0.8`, mimicry –
- browserleaks-h2 `h2 #2 header priority` (browser only): browser `u=1, i`, mimicry –
- browserleaks-h2 `frame 3` (browser only): browser `{"flags":[{"id":1,"name":"END_STREAM"},{"id":4,"name":"END_HEADERS"},{"id":32,"name":"PRIORITY"}],"flags_raw":37,"id":1,"name":"HEADERS","priority":{"exclusive":1,"stream_dependency":1,"weight":220},"stream_id":3}`, mimicry –
- impersonate-h2 `http2 header accept-language` (differs): browser `en-US,en;q=0.9`, mimicry `en-US,en;q=0.7`
- impersonate-h3 `http3 header accept-language` (differs): browser `en-US,en;q=0.9`, mimicry `en-US,en;q=0.7`
```

## To do by hand

- Review the changes above; a hand-written section copied from the previous profile is unverified until the e2e tests pass against its inherited or new captures.
- `profiles/evidence/`: add the profile's notes to `profiles.md` (its column, or whose column to read, with inherited rows marked as decision 0035 says), and an entry in `gaps.md` for any new gap pinned.
- Gap tables keyed by profile name (generators' `sampleGaps`, the e2e tests' gap maps) apply to inherited scenarios through `capturesFrom`; a scenario recaptured for this version needs its own entry if the oddity recurs.
