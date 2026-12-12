# Refresh of edge-159-macos, 2026-12-12

edge 159.0.4402.55 on the second Mac, quick mode: new profile, copied from edge-157-macos. Made by `go run ./cmd/refresh` (staging `.refresh/20261212-125211`).

## Captures

Every capture names edge-159-macos with one user agent, and the browser's version was 159.0.4402.55 before and after the run.

User agent: `Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/159.0.0.0 Safari/537.36 Edg/159.0.0.0`

| Scenario | Samples | Measured | Estimated |
|---|---|---|---|
| page | 3 | 17s | 57s |
| http1 | 1 | 5s | 19s |
| kinds | 1 | 7s | 31s |
| kinds-http1 | 1 | 7s | 31s |
| kinds-plain | 1 | 7s | 31s |
| websocket | 1 | 36s | 2m11s |
| websocket-h2 | 1 | 8s | 2m11s |
| h3-discovery | 3 | 2m46s | 3m48s |
| h3-page | 3 | 40s | 2m3s |
| hrr | 3 | 20s | 1m18s |
| ech | 3 | 21s | 1m33s |
| h3-discovery.local-roots | 3 | 2m46s | 3m48s |
| h3-page.local-roots | 3 | 40s | 2m3s |
| ech-h3.local-roots | 3 | 20s | 1m18s |
| client-hints.local-roots | 3 | 1m11s | 3m33s |
| total | | 10m38s | 26m35s |

Wall time of the capture run (launches, copies and checks included): 11m25s.

## Inherited scenarios

Checked against these profiles' captures, version tokens rewritten (`capturesFrom`, decision 0035):

- bodiless: edge-157-macos
- client-cert-ec: edge-157-macos
- client-cert-ec-tls12: edge-157-macos
- client-cert-rsa: edge-157-macos
- client-cert-rsa-tls12: edge-157-macos
- connections: edge-157-macos
- cookies: edge-157-macos
- cookies-edge: edge-157-macos
- cookies-edge2: edge-157-macos
- cors: edge-157-macos
- cors-edge: edge-157-macos
- cors-edge-cookies: edge-157-macos
- explicit-table: edge-157-macos
- h2-upload: edge-157-macos
- h3-blackhole: edge-157-macos
- h3-broken: edge-157-macos
- h3-download: edge-157-macos
- h3-early: edge-157-macos
- h3-resume-table: edge-157-macos
- h3-streams-blocked: edge-157-macos
- h3-too-early: edge-157-macos
- h3-v2: edge-157-macos
- h3-vn: edge-157-macos
- headers-order: edge-157-macos
- http1-upload: edge-157-macos
- huge-table: edge-157-macos
- large-settings: edge-157-macos
- nav-redirect-click: edge-157-macos
- nav-redirect-click-cookies: edge-157-macos
- nav-redirect-cs: edge-157-macos
- nav-redirect-cs-cookies: edge-157-macos
- nav-redirect-form: edge-157-macos
- nav-redirect-form-cookies: edge-157-macos
- nav-redirect-http: edge-157-macos
- nav-redirect-http-cookies: edge-157-macos
- nav-redirect-page: edge-157-macos
- nav-redirect-page-cookies: edge-157-macos
- nav-redirect-so: edge-157-macos
- nav-redirect-so-cookies: edge-157-macos
- nav-redirect-ss: edge-157-macos
- nav-redirect-ss-cookies: edge-157-macos
- proxy-auth: edge-157-macos
- proxy-connect: edge-157-macos
- proxy-https: edge-157-macos
- proxy-https-auth: edge-157-macos
- proxy-https-h1: edge-157-macos
- proxy-https-h1-auth: edge-157-macos
- proxy-plain: edge-157-macos
- proxy-plain-auth: edge-157-macos
- proxy-socks4: edge-157-macos
- proxy-socks5: edge-157-macos
- proxy-websocket: edge-157-macos
- proxy-websocket-auth: edge-157-macos
- proxy-websocket-socks5: edge-157-macos
- redirects2: edge-157-macos
- redirects2-cookies: edge-157-macos
- replay-github.com: edge-157-macos
- replay-nike.com: edge-157-macos
- replay-nytimes.com: edge-157-macos
- replay-ticketmaster.com: edge-157-macos
- replay-walmart.com: edge-157-macos
- replay-zillow.com: edge-157-macos
- resume: edge-157-macos
- resume-tls12: edge-157-macos
- set-cookie: edge-157-macos
- slow-idle: edge-157-macos
- small-limits: edge-157-macos
- urls: edge-157-macos

## Changes from edge-157-macos

Version strings and the navigation's accept-encoding, rewritten in the previous profile before comparing (`capture.NewRewriter`):

- user-agent: `Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/157.0.0.0 Safari/537.36 Edg/157.0.0.0` → `Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/159.0.0.0 Safari/537.36 Edg/159.0.0.0`
- sec-ch-ua: `"Not-A.Brand";v="99", "Microsoft Edge";v="157", "Chromium";v="157"` → `"Microsoft Edge";v="159", "Not/A)Brand";v="8", "Chromium";v="159"`
- accept-encoding: `gzip, deflate, br, zstd` → `gzip, deflate, br, zstd`

Lists the browser shuffles on every connection (the QUIC transport parameters, their shuffled versions) are compared as sets.

### Name, version, inheritance

- `capturesFrom`: (none) → `{"bodiless":"edge-157-macos","client-cert-ec":"edge-157-macos","client-cert-ec-tls12":"edge-157-macos","client-cert-rsa":"edge-157-macos","client-cert-rsa-tls12":"edge-157-macos","connections":"edge-157-macos","cookies":"edge-157-macos","cookies-edge":"edge-157-macos","cookies-edge2":"edge-157-macos…`
- `name`: `"edge-157-macos"` → `"edge-159-macos"`
- `version`: `"157"` → `"159"`

### From the new captures (cmd/refresh: tls base, http2 preface, headers, http1.headers)

- `tls.realEch.altSvcIgnored`: (none) → `true`
- `tls.realEch.inner.extensions[0].type`: `"0xfe0d"` → `"0x0000"`
- `tls.realEch.inner.extensions[1].type`: `"0x002b"` → `"0xfe0d"`
- `tls.realEch.inner.extensions[1].versions`: `["GREASE","0x0304"]` → (none)
- `tls.realEch.inner.extensions[2].type`: `"0x0000"` → `"0x002b"`
- `tls.realEch.inner.extensions[2].versions`: (none) → `["GREASE","0x0304"]`

### Generated (hellogen: the hello's shape, tls.websocketH1, tls.quic, tls.helloRetry, tls.x25519Reuse, tls.trailingDotSni, tls.clientAuth, http2.openingRecords, http2.goawayReply, http1.uploadRecords; h3gen: quic, http3; kindsgen: kinds, context, variants, emptyBody, clientHints, urls, http3 headers and priorities)

- `clientHints.chromiumFullVersion`: `"157.0.8103.39"` → `"159.0.8154.59"`
- `clientHints.fullVersion`: `"157.0.4341.42"` → `"159.0.4402.55"`
- `clientHints.machine.platformVersion`: `"26.2.0"` → `"27.2.1"`
- `clientHints.machine.viewportHeight`: `1198` → `1204`

### Hand-written, copied from the previous profile

No change.

## Deprecation

No edge profile beyond the newest 5 supported ones; none deprecated.

## Verification

Tests (`MIMICRY_PROFILES=edge-159-macos go test -count=1 ./e2e/ ./cmd/hellogen/ ./cmd/h3gen/ ./cmd/kindsgen/ (harness), go test -count=1 ./profiles/ ./cmd/profilegen/ (library)`, 4m10s): failed: ./e2e/ ./cmd/hellogen/ ./cmd/h3gen/ ./cmd/kindsgen/: exit status 1. Output: `.refresh/20261212-125211/edge/tests.log`.

```
--- FAIL: TestClientHintsMatchesBrowser (0.00s)
--- FAIL: TestClientHintsMatchesBrowser (0.00s)
    --- FAIL: TestClientHintsMatchesBrowser/edge-159-macos (17.63s)
        clienthints_test.go:41: plans checked against the wire: map[HTTP/1.1:6 HTTP/2.0:71 HTTP/3.0:7 restarts:6], 75 with the protocol decided before sending
        clienthints_test.go:44: /h3/next.width-img #1: header lines differ from every sample's; against the first that sent it:  line 4 of 33 (want 35):
             got device-memory: 16
            want width: 100
        clienthints_test.go:44: /h3/b.nav #1: went h2 www.ch-b.test #2, browser h2 www.ch-b.test #4
        clienthints_test.go:44: /h3/b.fetch #1: went h2 www.ch-b.test #2, browser h2 www.ch-b.test #4
--- FAIL: TestHTTP3MatchesBrowser (0.00s)
        clienthints_test.go:44: /h3/next.width-img #1: header lines differ from every sample's; against the first that sent it:  line 4 of 33 (want 35):
             got device-memory: 16
            want width: 100
        clienthints_test.go:44: /h3/b.nav #1: went h2 www.ch-b.test #2, browser h2 www.ch-b.test #4
        clienthints_test.go:44: /h3/b.fetch #1: went h2 www.ch-b.test #2, browser h2 www.ch-b.test #4
--- FAIL: TestHTTP3MatchesBrowser (0.00s)
    --- FAIL: TestHTTP3MatchesBrowser/edge-159-macos/rules (0.03s)
        clienthints_test.go:44: /h3/b.nav #1: went h2 www.ch-b.test #2, browser h2 www.ch-b.test #4
        clienthints_test.go:44: /h3/b.fetch #1: went h2 www.ch-b.test #2, browser h2 www.ch-b.test #4
--- FAIL: TestHTTP3MatchesBrowser (0.00s)
    --- FAIL: TestHTTP3MatchesBrowser/edge-159-macos/rules (0.03s)
        http3_test.go:73: h3-discovery.local-roots sample 3 connection 1 (www.h3-a.test): the profile's rule does not describe the browser: packet numbers: Handshake 3 after 5, not one rising counter from 1
        http3_test.go:73: h3-page.local-roots sample 1 connection 2 (www.h3-b.test): the profile's rule does not describe the browser: packet numbers: Handshake 3 after 5, not one rising counter from 1
FAIL
        clienthints_test.go:44: /h3/b.fetch #1: went h2 www.ch-b.test #2, browser h2 www.ch-b.test #4
--- FAIL: TestHTTP3MatchesBrowser (0.00s)
    --- FAIL: TestHTTP3MatchesBrowser/edge-159-macos/rules (0.03s)
        http3_test.go:73: h3-discovery.local-roots sample 3 connection 1 (www.h3-a.test): the profile's rule does not describe the browser: packet numbers: Handshake 3 after 5, not one rising counter from 1
        http3_test.go:73: h3-page.local-roots sample 1 connection 2 (www.h3-b.test): the profile's rule does not describe the browser: packet numbers: Handshake 3 after 5, not one rising counter from 1
FAIL
FAIL	github.com/roachadam/mimicry/internal/harness/e2e	247.247s
        http3_test.go:73: h3-page.local-roots sample 1 connection 2 (www.h3-b.test): the profile's rule does not describe the browser: packet numbers: Handshake 3 after 5, not one rising counter from 1
FAIL
FAIL	github.com/roachadam/mimicry/internal/harness/e2e	247.247s
ok  	github.com/roachadam/mimicry/internal/harness/cmd/hellogen	4.449s
ok  	github.com/roachadam/mimicry/internal/harness/cmd/h3gen	0.543s
ok  	github.com/roachadam/mimicry/internal/harness/cmd/kindsgen	0.384s
FAIL
```

realcheck (`realcheck -browsers edge -profiles edge-159-macos (on the second Mac)`, 1m24s): ran. Output: `.refresh/20261212-125211/edge/realcheck/compare.md`.

```
# Echo endpoints: browser vs mimicry

## browser-edge-159-macos vs edge-159-macos

| Endpoint | Browser proto (tries) | mimicry proto (tries) | Fields | Same | Random by design | Differ | One side only |
|---|---|---|---|---|---|---|---|
| peet | h2 (1) | h2 (1) | 59 | 57 | 2 | 0 | 0 |
| browserleaks-tls |  (1) |  (1) | 11 | 7 | 4 | 0 | 0 |
| browserleaks-h2 |  (1) |  (1) | 23 | 23 | 0 | 0 | 0 |
| impersonate-h2 | h2 (1) | h2 (1) | 52 | 49 | 3 | 0 | 0 |
| impersonate-h3 | h3 (2) | h3 (2) | 46 | 41 | 5 | 0 | 0 |

| Field | Browser | mimicry | |
|---|---|---|---|
| JA4 | `t13d1516h2_8daaf6152771_806a8c22fdea` | `t13d1516h2_8daaf6152771_806a8c22fdea` | ✓ |
| JA3 hash, extensions sorted (JA3N) | `8e19337e7524d2573be54efb2b0784c9` | `8e19337e7524d2573be54efb2b0784c9` | ✓ |
| JA3 hash, as sent | `6ba3f49a643390c95130b189d18362f3` | `6d5209b7020024e8c2f593b3a53cf4cc` | ✓ random: extension order, shuffled per connection |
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

- none
```

## To do by hand

- Review the changes above; a hand-written section copied from the previous profile is unverified until the e2e tests pass against its inherited or new captures.
- `profiles/evidence/`: add the profile's notes to `profiles.md` (its column, or whose column to read, with inherited rows marked as decision 0035 says), and an entry in `gaps.md` for any new gap pinned.
- Gap tables keyed by profile name (generators' `sampleGaps`, the e2e tests' gap maps) apply to inherited scenarios through `capturesFrom`; a scenario recaptured for this version needs its own entry if the oddity recurs.
