# Refresh of edge-158-linux, 2026-12-24

edge 158.0.4370.61 on the Linux machine (WSL2 on the Windows PC), quick mode: new profile, copied from edge-157-linux. Made by `go run ./cmd/refresh` (staging `.refresh/20261224-042647-63864`).

## Captures

Every capture names edge-158-linux with one user agent, and the browser's version was 158.0.4370.61 before and after the run.

User agent: `Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36 Edg/158.0.0.0`

| Scenario | Samples | Measured | Estimated |
|---|---|---|---|
| page | 3 | 30s | 57s |
| http1 | 1 | 10s | 19s |
| kinds | 1 | 11s | 31s |
| kinds-http1 | 1 | 11s | 31s |
| kinds-plain | 1 | 6s | 31s |
| websocket | 1 | 35s | 2m11s |
| websocket-h2 | 1 | 12s | 2m11s |
| h3-discovery | 3 | 2m46s | 3m48s |
| h3-page | 3 | 39s | 2m3s |
| hrr | 3 | 20s | 1m18s |
| ech | 3 | 21s | 1m33s |
| h3-discovery.local-roots | 3 | 2m46s | 3m48s |
| h3-page.local-roots | 3 | 39s | 2m3s |
| ech-h3.local-roots | 3 | 20s | 1m18s |
| client-hints.local-roots | 3 | 1m10s | 3m33s |
| total | | 11m4s | 26m35s |

Wall time of the capture run (launches, copies and checks included): 11m11s.

## Inherited scenarios

Checked against these profiles' captures, version tokens rewritten (`capturesFrom`, decision 0035):

- bodiless: edge-157-linux
- client-cert-ec: edge-157-linux
- client-cert-ec-tls12: edge-157-linux
- client-cert-rsa: edge-157-linux
- client-cert-rsa-tls12: edge-157-linux
- connections: edge-157-linux
- cookies: edge-157-linux
- cookies-edge: edge-157-linux
- cookies-edge2: edge-157-linux
- cors: edge-157-linux
- cors-edge: edge-157-linux
- cors-edge-cookies: edge-157-linux
- explicit-table: edge-157-linux
- h2-upload: edge-157-linux
- h3-blackhole: edge-157-linux
- h3-broken: edge-157-linux
- h3-download: edge-157-linux
- h3-early: edge-157-linux
- h3-resume-table: edge-157-linux
- h3-streams-blocked: edge-157-linux
- h3-too-early: edge-157-linux
- h3-v2: edge-157-linux
- h3-vn: edge-157-linux
- headers-order: edge-157-linux
- http1-upload: edge-157-linux
- huge-table: edge-157-linux
- large-settings: edge-157-linux
- nav-redirect-click: edge-157-linux
- nav-redirect-click-cookies: edge-157-linux
- nav-redirect-cs: edge-157-linux
- nav-redirect-cs-cookies: edge-157-linux
- nav-redirect-form: edge-157-linux
- nav-redirect-form-cookies: edge-157-linux
- nav-redirect-http: edge-157-linux
- nav-redirect-http-cookies: edge-157-linux
- nav-redirect-page: edge-157-linux
- nav-redirect-page-cookies: edge-157-linux
- nav-redirect-so: edge-157-linux
- nav-redirect-so-cookies: edge-157-linux
- nav-redirect-ss: edge-157-linux
- nav-redirect-ss-cookies: edge-157-linux
- proxy-auth: edge-157-linux
- proxy-connect: edge-157-linux
- proxy-https: edge-157-linux
- proxy-https-auth: edge-157-linux
- proxy-https-h1: edge-157-linux
- proxy-https-h1-auth: edge-157-linux
- proxy-plain: edge-157-linux
- proxy-plain-auth: edge-157-linux
- proxy-socks4: edge-157-linux
- proxy-socks5: edge-157-linux
- proxy-websocket: edge-157-linux
- proxy-websocket-auth: edge-157-linux
- proxy-websocket-socks5: edge-157-linux
- redirects2: edge-157-linux
- redirects2-cookies: edge-157-linux
- replay-github.com: edge-157-linux
- replay-nike.com: edge-157-linux
- replay-nytimes.com: edge-157-linux
- replay-ticketmaster.com: edge-157-linux
- replay-walmart.com: edge-157-linux
- replay-zillow.com: edge-157-linux
- resume: edge-157-linux
- resume-tls12: edge-157-linux
- set-cookie: edge-157-linux
- slow-idle: edge-157-linux
- small-limits: edge-157-linux
- urls: edge-157-linux

## Changes from edge-157-linux

Version strings and the navigation's accept-encoding, rewritten in the previous profile before comparing (`capture.NewRewriter`):

- user-agent: `Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/157.0.0.0 Safari/537.36 Edg/157.0.0.0` → `Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36 Edg/158.0.0.0`
- sec-ch-ua: `"Not-A.Brand";v="99", "Microsoft Edge";v="157", "Chromium";v="157"` → `"Chromium";v="158", "Not.A/Brand";v="24", "Microsoft Edge";v="158"`
- accept-encoding: `gzip, deflate, br, zstd` → `gzip, deflate, br, zstd`

Lists the browser shuffles on every connection (the QUIC transport parameters, their shuffled versions) are compared as sets.

### Name, version, inheritance

- `capturesFrom`: (none) → `{"bodiless":"edge-157-linux","client-cert-ec":"edge-157-linux","client-cert-ec-tls12":"edge-157-linux","client-cert-rsa":"edge-157-linux","client-cert-rsa-tls12":"edge-157-linux","connections":"edge-157-linux","cookies":"edge-157-linux","cookies-edge":"edge-157-linux","cookies-edge2":"edge-157-linux…`
- `name`: `"edge-157-linux"` → `"edge-158-linux"`
- `version`: `"157"` → `"158"`

### From the new captures (cmd/refresh: tls base, http2 preface, headers, http1.headers)

- `tls.realEch.inner.extensions[0].type`: `"0x0000"` → `"0x002b"`
- `tls.realEch.inner.extensions[0].versions`: (none) → `["GREASE","0x0304"]`
- `tls.realEch.inner.extensions[1].type`: `"0x002b"` → `"0xfe0d"`
- `tls.realEch.inner.extensions[1].versions`: `["GREASE","0x0304"]` → (none)
- `tls.realEch.inner.extensions[2].type`: `"0xfe0d"` → `"0x0000"`

### Generated (hellogen: the hello's shape, tls.websocketH1, tls.quic, tls.helloRetry, tls.x25519Reuse, tls.trailingDotSni, tls.clientAuth, http2.openingRecords, http2.goawayReply, http1.uploadRecords; h3gen: quic, http3; kindsgen: kinds, context, variants, emptyBody, clientHints, urls, http3 headers and priorities)

- `clientHints.chromiumFullVersion`: `"157.0.8103.80"` → `"158.0.8127.108"`
- `clientHints.fullVersion`: `"157.0.4341.60"` → `"158.0.4370.61"`
- `quic.crypto.head.max`: `84` → `86`
- `quic.crypto.head.min`: `55` → `56`

### Hand-written, copied from the previous profile

No change.

## Deprecation

No edge profile beyond the newest 5 supported ones; none deprecated.

## Verification

Tests (`MIMICRY_PROFILES=edge-158-linux go test -count=1 ./e2e/ ./cmd/hellogen/ ./cmd/h3gen/ ./cmd/kindsgen/ (harness), go test -count=1 ./profiles/ ./cmd/profilegen/ (library)`, 4m13s): passed. Output: `.refresh/20261224-042647-63864/edge-linux/tests.log`.

realcheck (`realcheck -browsers edge -profiles edge-158-linux (on the Linux machine (WSL2 on the Windows PC))`, 1m22s): ran. Output: `.refresh/20261224-042647-63864/edge-linux/realcheck/compare.md`.

```
# Echo endpoints: browser vs mimicry

## browser-edge-158-linux vs edge-158-linux

| Endpoint | Browser proto (tries) | mimicry proto (tries) | Fields | Same | Random by design | Differ | One side only |
|---|---|---|---|---|---|---|---|
| peet | h2 (1) | h2 (1) | 59 | 57 | 2 | 0 | 0 |
| browserleaks-tls |  (1) |  (1) | 11 | 7 | 4 | 0 | 0 |
| browserleaks-h2 |  (1) |  (1) | 44 | 13 | 0 | 8 | 23 |
| impersonate-h2 | h2 (1) | h2 (1) | 52 | 49 | 3 | 0 | 0 |
| impersonate-h3 | h3 (2) | h3 (2) | 46 | 40 | 6 | 0 | 0 |

| Field | Browser | mimicry | |
|---|---|---|---|
| JA4 | `t13d1516h2_8daaf6152771_806a8c22fdea` | `t13d1516h2_8daaf6152771_806a8c22fdea` | ✓ |
| JA3 hash, extensions sorted (JA3N) | `8e19337e7524d2573be54efb2b0784c9` | `8e19337e7524d2573be54efb2b0784c9` | ✓ |
| JA3 hash, as sent | `afd481cecae1710c71f09fbd75f6fb36` | `bf01c105b606330674ad5579939e511b` | ✓ random: extension order, shuffled per connection |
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

- browserleaks-h2 `frame 2` (differs): browser `{"flags":[{"id":1,"name":"ACK"}],"flags_raw":1,"id":4,"length":0,"name":"SETTINGS","stream_id":0}`, mimicry `{"flags":[{"id":1,"name":"END_STREAM"},{"id":4,"name":"END_HEADERS"},{"id":32,"name":"PRIORITY"}],"flags_raw":37,"id":1,"name":"HEADERS","priority":{"exclusive":1,"stream_dependency":0,"weight":0},"stream_id":1}`
- browserleaks-h2 `h2 header order` (differs): browser `:method,:authority,:scheme,:path,sec-ch-ua-platform,user-agent,sec-ch-ua,sec-ch-ua-mobile,accept,sec-fetch-site,sec-fetch-mode,sec-fetch-dest,referer,accept-encoding,accept-language,priority`, mimicry `:method,:authority,:scheme,:path,sec-ch-ua,sec-ch-ua-mobile,sec-ch-ua-platform,upgrade-insecure-requests,user-agent,accept,sec-fetch-site,sec-fetch-mode,sec-fetch-user,sec-fetch-dest,accept-encoding,accept-language,priority`
- browserleaks-h2 `h2 header :path` (differs): browser `/favicon.ico`, mimicry `/http2`
- browserleaks-h2 `h2 header accept` (differs): browser `image/avif,image/webp,image/apng,image/svg+xml,image/*,*/*;q=0.8`, mimicry `text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.7`
- browserleaks-h2 `h2 header sec-fetch-site` (differs): browser `same-origin`, mimicry `none`
- browserleaks-h2 `h2 header sec-fetch-mode` (differs): browser `no-cors`, mimicry `navigate`
- browserleaks-h2 `h2 header sec-fetch-dest` (differs): browser `image`, mimicry `document`
- browserleaks-h2 `h2 header referer` (browser only): browser `https://tls.browserleaks.com/json`, mimicry –
- browserleaks-h2 `h2 header priority` (differs): browser `u=1, i`, mimicry `u=0, i`
- browserleaks-h2 `frame 3` (browser only): browser `{"flags":[{"id":1,"name":"END_STREAM"},{"id":4,"name":"END_HEADERS"},{"id":32,"name":"PRIORITY"}],"flags_raw":37,"id":1,"name":"HEADERS","priority":{"exclusive":1,"stream_dependency":0,"weight":220},"stream_id":1}`, mimicry –
- browserleaks-h2 `h2 #2 header order` (browser only): browser `:method,:authority,:scheme,:path,sec-ch-ua,sec-ch-ua-mobile,sec-ch-ua-platform,upgrade-insecure-requests,user-agent,accept,sec-fetch-site,sec-fetch-mode,sec-fetch-user,sec-fetch-dest,accept-encoding,accept-language,priority`, mimicry –
- browserleaks-h2 `h2 #2 header :method` (browser only): browser `GET`, mimicry –
- browserleaks-h2 `h2 #2 header :authority` (browser only): browser `tls.browserleaks.com`, mimicry –
- browserleaks-h2 `h2 #2 header :scheme` (browser only): browser `https`, mimicry –
- browserleaks-h2 `h2 #2 header :path` (browser only): browser `/http2`, mimicry –
- browserleaks-h2 `h2 #2 header sec-ch-ua` (browser only): browser `"Chromium";v="158", "Not.A/Brand";v="24", "Microsoft Edge";v="158"`, mimicry –
- browserleaks-h2 `h2 #2 header sec-ch-ua-mobile` (browser only): browser `?0`, mimicry –
- browserleaks-h2 `h2 #2 header sec-ch-ua-platform` (browser only): browser `"Linux"`, mimicry –
- browserleaks-h2 `h2 #2 header upgrade-insecure-requests` (browser only): browser `1`, mimicry –
- browserleaks-h2 `h2 #2 header user-agent` (browser only): browser `Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/<ip> Safari/537.36 Edg/<ip>`, mimicry –
- browserleaks-h2 `h2 #2 header accept` (browser only): browser `text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.7`, mimicry –
- browserleaks-h2 `h2 #2 header sec-fetch-site` (browser only): browser `none`, mimicry –
- browserleaks-h2 `h2 #2 header sec-fetch-mode` (browser only): browser `navigate`, mimicry –
- browserleaks-h2 `h2 #2 header sec-fetch-user` (browser only): browser `?1`, mimicry –
- browserleaks-h2 `h2 #2 header sec-fetch-dest` (browser only): browser `document`, mimicry –
- browserleaks-h2 `h2 #2 header accept-encoding` (browser only): browser `gzip, deflate, br, zstd`, mimicry –
- browserleaks-h2 `h2 #2 header accept-language` (browser only): browser `en-US,en;q=0.9`, mimicry –
- browserleaks-h2 `h2 #2 header priority` (browser only): browser `u=0, i`, mimicry –
- browserleaks-h2 `frame 4` (browser only): browser `{"flags":[{"id":1,"name":"END_STREAM"},{"id":4,"name":"END_HEADERS"},{"id":32,"name":"PRIORITY"}],"flags_raw":37,"id":1,"name":"HEADERS","priority":{"exclusive":1,"stream_dependency":0,"weight":0},"stream_id":3}`, mimicry –
- browserleaks-h2 `h2 header upgrade-insecure-requests` (mimicry only): browser –, mimicry `1`
- browserleaks-h2 `h2 header sec-fetch-user` (mimicry only): browser –, mimicry `?1`
```

## To do by hand

- Review the changes above; a hand-written section copied from the previous profile is unverified until the e2e tests pass against its inherited or new captures.
- `profiles/evidence/`: add the profile's notes to `profiles.md` (its column, or whose column to read, with inherited rows marked as decision 0035 says), and an entry in `gaps.md` for any new gap pinned.
- Gap tables keyed by profile name (generators' `sampleGaps`, the e2e tests' gap maps) apply to inherited scenarios through `capturesFrom`; a scenario recaptured for this version needs its own entry if the oddity recurs.
