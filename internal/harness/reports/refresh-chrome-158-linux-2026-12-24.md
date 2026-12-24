# Refresh of chrome-158-linux, 2026-12-24

chrome 158.0.8127.107 on the Linux machine (WSL2 on the Windows PC), quick mode: new profile, copied from chrome-157-linux. Made by `go run ./cmd/refresh` (staging `/Users/adamroach/checkouts/parity-b/internal/harness/.refresh/20261224-003749-6074`).

## Captures

Every capture names chrome-158-linux with one user agent, and the browser's version was 158.0.8127.107 before and after the run.

| Scenario | Samples | Measured | Estimated |
|---|---|---|---|
| page | 3 | not captured | 57s |
| http1 | 1 | not captured | 19s |
| kinds | 1 | not captured | 31s |
| kinds-http1 | 1 | not captured | 31s |
| kinds-plain | 1 | not captured | 31s |
| websocket | 1 | not captured | 2m11s |
| websocket-h2 | 1 | not captured | 2m11s |
| h3-discovery | 3 | not captured | 3m48s |
| h3-page | 3 | not captured | 2m3s |
| hrr | 3 | not captured | 1m18s |
| ech | 3 | not captured | 1m33s |
| h3-discovery.local-roots | 3 | not captured | 3m48s |
| h3-page.local-roots | 3 | not captured | 2m3s |
| ech-h3.local-roots | 3 | not captured | 1m18s |
| client-hints.local-roots | 3 | not captured | 3m33s |
| total | | 0s | 26m35s |

Wall time of the capture run (launches, copies and checks included): 10m49s.

## Inherited scenarios

Checked against these profiles' captures, version tokens rewritten (`capturesFrom`, decision 0035):

- bodiless: chrome-157-linux
- client-cert-ec: chrome-157-linux
- client-cert-ec-tls12: chrome-157-linux
- client-cert-rsa: chrome-157-linux
- client-cert-rsa-tls12: chrome-157-linux
- connections: chrome-157-linux
- cookies: chrome-157-linux
- cookies-edge: chrome-157-linux
- cookies-edge2: chrome-157-linux
- cors: chrome-157-linux
- cors-edge: chrome-157-linux
- cors-edge-cookies: chrome-157-linux
- explicit-table: chrome-157-linux
- h2-upload: chrome-157-linux
- h3-blackhole: chrome-157-linux
- h3-broken: chrome-157-linux
- h3-download: chrome-157-linux
- h3-early: chrome-157-linux
- h3-resume-table: chrome-157-linux
- h3-streams-blocked: chrome-157-linux
- h3-too-early: chrome-157-linux
- h3-v2: chrome-157-linux
- h3-vn: chrome-157-linux
- headers-order: chrome-157-linux
- http1-upload: chrome-157-linux
- huge-table: chrome-157-linux
- large-settings: chrome-157-linux
- nav-redirect-click: chrome-157-linux
- nav-redirect-click-cookies: chrome-157-linux
- nav-redirect-cs: chrome-157-linux
- nav-redirect-cs-cookies: chrome-157-linux
- nav-redirect-form: chrome-157-linux
- nav-redirect-form-cookies: chrome-157-linux
- nav-redirect-http: chrome-157-linux
- nav-redirect-http-cookies: chrome-157-linux
- nav-redirect-page: chrome-157-linux
- nav-redirect-page-cookies: chrome-157-linux
- nav-redirect-so: chrome-157-linux
- nav-redirect-so-cookies: chrome-157-linux
- nav-redirect-ss: chrome-157-linux
- nav-redirect-ss-cookies: chrome-157-linux
- proxy-auth: chrome-157-linux
- proxy-connect: chrome-157-linux
- proxy-https: chrome-157-linux
- proxy-https-auth: chrome-157-linux
- proxy-https-h1: chrome-157-linux
- proxy-https-h1-auth: chrome-157-linux
- proxy-plain: chrome-157-linux
- proxy-plain-auth: chrome-157-linux
- proxy-socks4: chrome-157-linux
- proxy-socks5: chrome-157-linux
- proxy-websocket: chrome-157-linux
- proxy-websocket-auth: chrome-157-linux
- proxy-websocket-socks5: chrome-157-linux
- redirects2: chrome-157-linux
- redirects2-cookies: chrome-157-linux
- replay-github.com: chrome-157-linux
- replay-nike.com: chrome-157-linux
- replay-nytimes.com: chrome-157-linux
- replay-ticketmaster.com: chrome-157-linux
- replay-walmart.com: chrome-157-linux
- replay-zillow.com: chrome-157-linux
- resume: chrome-157-linux
- resume-tls12: chrome-157-linux
- set-cookie: chrome-157-linux
- slow-idle: chrome-157-linux
- small-limits: chrome-157-linux
- urls: chrome-157-linux

## Changes from chrome-157-linux

Version strings and the navigation's accept-encoding, rewritten in the previous profile before comparing (`capture.NewRewriter`):

- user-agent: `Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/157.0.0.0 Safari/537.36` → `Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36`
- sec-ch-ua: `"Not-A.Brand";v="99", "Google Chrome";v="157", "Chromium";v="157"` → `"Chromium";v="158", "Not.A/Brand";v="24", "Google Chrome";v="158"`
- accept-encoding: `gzip, deflate, br, zstd` → `gzip, deflate, br, zstd`

Lists the browser shuffles on every connection (the QUIC transport parameters, their shuffled versions) are compared as sets.

### Name, version, inheritance

- `capturesFrom`: (none) → `{"bodiless":"chrome-157-linux","client-cert-ec":"chrome-157-linux","client-cert-ec-tls12":"chrome-157-linux","client-cert-rsa":"chrome-157-linux","client-cert-rsa-tls12":"chrome-157-linux","connections":"chrome-157-linux","cookies":"chrome-157-linux","cookies-edge":"chrome-157-linux","cookies-edge2"…`
- `name`: `"chrome-157-linux"` → `"chrome-158-linux"`
- `version`: `"157"` → `"158"`

### From the new captures (cmd/refresh: tls base, http2 preface, headers, http1.headers)

- `tls.realEch.altSvcIgnored`: (none) → `true`
- `tls.realEch.inner.extensions[1].type`: `"0x002b"` → `"0x0000"`
- `tls.realEch.inner.extensions[1].versions`: `["GREASE","0x0304"]` → (none)
- `tls.realEch.inner.extensions[2].type`: `"0x0000"` → `"0x002b"`
- `tls.realEch.inner.extensions[2].versions`: (none) → `["GREASE","0x0304"]`

### Generated (hellogen: the hello's shape, tls.websocketH1, tls.quic, tls.helloRetry, tls.x25519Reuse, tls.trailingDotSni, tls.clientAuth, http2.openingRecords, http2.goawayReply, http1.uploadRecords; h3gen: quic, http3; kindsgen: kinds, context, variants, emptyBody, clientHints, urls, http3 headers and priorities)

- `clientHints.fullVersion`: `"157.0.8103.38"` → `"158.0.8127.107"`
- `quic.crypto.addedFrames.min`: `1` → `2`
- `quic.crypto.head.max`: `86` → `85`

### Hand-written, copied from the previous profile

No change.

## Deprecation

No chrome profile beyond the newest 5 supported ones; none deprecated.

## Verification

Tests (`MIMICRY_PROFILES=chrome-158-linux go test -count=1 ./e2e/ ./cmd/hellogen/ ./cmd/h3gen/ ./cmd/kindsgen/ (harness), go test -count=1 ./profiles/ ./cmd/profilegen/ (library)`, 4m14s): passed. Output: `/Users/adamroach/checkouts/parity-b/internal/harness/.refresh/20261224-003749-6074/chrome-linux/tests.log`.

realcheck (`realcheck -browsers chrome -profiles chrome-158-linux (on the Linux machine (WSL2 on the Windows PC))`, 1m24s): ran. Output: `/Users/adamroach/checkouts/parity-b/internal/harness/.refresh/20261224-003749-6074/chrome-linux/realcheck/compare.md`.

```
# Echo endpoints: browser vs mimicry

## browser-chrome-158-linux vs chrome-158-linux

| Endpoint | Browser proto (tries) | mimicry proto (tries) | Fields | Same | Random by design | Differ | One side only |
|---|---|---|---|---|---|---|---|
| peet | h2 (1) | h2 (1) | 60 | 56 | 2 | 2 | 0 |
| browserleaks-tls |  (1) |  (1) | 11 | 7 | 4 | 0 | 0 |
| browserleaks-h2 |  (1) |  (1) | 41 | 23 | 0 | 0 | 18 |
| impersonate-h2 | h2 (1) | h2 (1) | 53 | 51 | 2 | 0 | 0 |
| impersonate-h3 | h3 (2) | h3 (2) | 47 | 41 | 6 | 0 | 0 |

| Field | Browser | mimicry | |
|---|---|---|---|
| JA4 | `t13d1517h2_8daaf6152771_cb7bf5808d99` | `t13d1517h2_8daaf6152771_cb7bf5808d99` | ✓ |
| JA3 hash, extensions sorted (JA3N) | `bd4930bd9b000ee684830e44bab76fdf` | `bd4930bd9b000ee684830e44bab76fdf` | ✓ |
| JA3 hash, as sent | `c94ff3264473a4f180b70496349ab6fb` | `c5443fd352656ac8d30edf3075203c14` | ✓ random: extension order, shuffled per connection |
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
- QUIC transport parameter order, shuffled per connection: impersonate-h3 http3.perk_hash, impersonate-h3 http3.perk_text, impersonate-h3 ext quic_transport_parameters order
- GREASE ECH payload length, one of 144/176/208/240: impersonate-h3 ext ECH payload length

Differences:

- peet `tcpip.p0f` (differs): browser `4:45+?:0:1240:64480,10:mss,sok,ts,nop,ws:df,id+:0`, mimicry `4:41+?:0:1240:64480,10:mss,sok,ts,nop,ws:df,id+:0`
- peet `tcpip.tcp_syn.ttl` (differs): browser `45`, mimicry `41`
- browserleaks-h2 `h2 #2 header order` (browser only): browser `:method,:authority,:scheme,:path,sec-ch-ua-platform,user-agent,sec-ch-ua,sec-ch-ua-mobile,accept,sec-fetch-site,sec-fetch-mode,sec-fetch-dest,referer,accept-encoding,accept-language,priority`, mimicry –
- browserleaks-h2 `h2 #2 header :method` (browser only): browser `GET`, mimicry –
- browserleaks-h2 `h2 #2 header :authority` (browser only): browser `tls.browserleaks.com`, mimicry –
- browserleaks-h2 `h2 #2 header :scheme` (browser only): browser `https`, mimicry –
- browserleaks-h2 `h2 #2 header :path` (browser only): browser `/favicon.ico`, mimicry –
- browserleaks-h2 `h2 #2 header sec-ch-ua-platform` (browser only): browser `"Linux"`, mimicry –
- browserleaks-h2 `h2 #2 header user-agent` (browser only): browser `Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/<ip> Safari/537.36`, mimicry –
- browserleaks-h2 `h2 #2 header sec-ch-ua` (browser only): browser `"Chromium";v="158", "Not.A/Brand";v="24", "Google Chrome";v="158"`, mimicry –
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
