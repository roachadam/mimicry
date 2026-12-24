# Refresh of brave-158-linux, 2026-12-24

brave 158.1.100.62 on the Linux machine (WSL2 on the Windows PC), quick mode: new profile, copied from brave-157-linux. Made by `go run ./cmd/refresh` (staging `.refresh/20261224-003626-5293`).

## Captures

Every capture names brave-158-linux with one user agent, and the browser's version was 158.1.100.62 before and after the run.

User agent: `Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36`

| Scenario | Samples | Measured | Estimated |
|---|---|---|---|
| page | 3 | 20s | 57s |
| http1 | 1 | 6s | 19s |
| kinds | 1 | 8s | 31s |
| kinds-http1 | 1 | 8s | 31s |
| kinds-plain | 1 | 8s | 31s |
| websocket | 1 | 36s | 2m11s |
| websocket-h2 | 1 | 8s | 2m11s |
| h3-discovery | 3 | 2m49s | 3m48s |
| h3-page | 3 | 43s | 2m3s |
| hrr | 3 | 25s | 1m18s |
| ech | 3 | 21s | 1m33s |
| h3-discovery.local-roots | 3 | 2m49s | 3m48s |
| h3-page.local-roots | 3 | 43s | 2m3s |
| ech-h3.local-roots | 3 | 20s | 1m18s |
| client-hints.local-roots | 3 | 1m13s | 3m33s |
| total | | 11m2s | 26m35s |

Wall time of the capture run (launches, copies and checks included): 11m20s.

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

- user-agent: `Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/157.0.0.0 Safari/537.36` → `Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36`
- sec-ch-ua: `"Not-A.Brand";v="99", "Brave";v="157", "Chromium";v="157"` → `"Chromium";v="158", "Not.A/Brand";v="24", "Brave";v="158"`
- accept-encoding: `gzip, deflate, br, zstd` → `gzip, deflate, br, zstd`

Lists the browser shuffles on every connection (the QUIC transport parameters, their shuffled versions) are compared as sets.

### Name, version, inheritance

- `capturesFrom`: (none) → `{"bodiless":"brave-157-linux","client-cert-ec":"brave-157-linux","client-cert-ec-tls12":"brave-157-linux","client-cert-rsa":"brave-157-linux","client-cert-rsa-tls12":"brave-157-linux","connections":"brave-157-linux","cookies":"brave-157-linux","cookies-edge":"brave-157-linux","cookies-edge2":"brave-…`
- `name`: `"brave-157-linux"` → `"brave-158-linux"`
- `version`: `"157"` → `"158"`

### From the new captures (cmd/refresh: tls base, http2 preface, headers, http1.headers)

- `tls.realEch.altSvcIgnored`: (none) → `true`
- `tls.realEch.inner.extensions[0].type`: `"0xfe0d"` → `"0x0000"`
- `tls.realEch.inner.extensions[1].type`: `"0x0000"` → `"0xfe0d"`

### Generated (hellogen: the hello's shape, tls.websocketH1, tls.quic, tls.helloRetry, tls.x25519Reuse, tls.trailingDotSni, tls.clientAuth, http2.openingRecords, http2.goawayReply, http1.uploadRecords; h3gen: quic, http3; kindsgen: kinds, context, variants, emptyBody, clientHints, urls, http3 headers and priorities)

- `clientHints.fullVersion`: `"157.0.0.0"` → `"158.0.0.0"`
- `clientHints.hints`: `["sec-ch-ua","sec-ch-ua-mobile","sec-ch-ua-arch","sec-ch-ua-platform","sec-ch-ua-platform-version","sec-ch-ua-model","sec-ch-ua-bitness","sec-ch-ua-wow64","sec-ch-ua-full-version-list"]` → `["sec-ch-viewport-width","sec-ch-viewport-height","sec-ch-ua","sec-ch-ua-mobile","sec-ch-ua-arch","sec-ch-ua-platform","sec-ch-ua-platform-version","sec-ch-ua-model","sec-ch-ua-bitness","sec-ch-ua-wow64","sec-ch-ua-full-version-list"]`
- `clientHints.machine.viewportHeight`: `953` → `979`
- `clientHints.machine.viewportWidth`: `1200` → `945`
- `clientHints.tableOrder`: `["sec-ch-ua","sec-ch-ua-mobile","sec-ch-ua-arch","sec-ch-ua-platform","sec-ch-ua-platform-version","sec-ch-ua-model","sec-ch-ua-full-version-list","sec-ch-ua-bitness","sec-ch-ua-wow64"]` → `["sec-ch-ua","sec-ch-ua-mobile","sec-ch-ua-arch","sec-ch-ua-platform","sec-ch-ua-platform-version","sec-ch-ua-model","sec-ch-ua-full-version-list","sec-ch-ua-bitness","sec-ch-ua-wow64","sec-ch-viewport-width","sec-ch-viewport-height"]`
- `quic.crypto.addedFrames.min`: `2` → `1`
- `quic.crypto.head.max`: `86` → `85`

### Hand-written, copied from the previous profile

No change.

## Deprecation

No brave profile beyond the newest 5 supported ones; none deprecated.

## Verification

Tests (`MIMICRY_PROFILES=brave-158-linux go test -count=1 ./e2e/ ./cmd/hellogen/ ./cmd/h3gen/ ./cmd/kindsgen/ (harness), go test -count=1 ./profiles/ ./cmd/profilegen/ (library)`, 4m40s): passed. Output: `.refresh/20261224-003626-5293/brave-linux/tests.log`.

realcheck (`realcheck -browsers brave -profiles brave-158-linux (on the Linux machine (WSL2 on the Windows PC))`, 1m30s): ran. Output: `.refresh/20261224-003626-5293/brave-linux/realcheck/compare.md`.

```
# Echo endpoints: browser vs mimicry

## browser-brave-158-linux vs brave-158-linux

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
| JA3 hash, as sent | `37035fc8a4975f068e7107ddf434eba9` | `0fc9bda5bdd90af3e0058c0da195695f` | ✓ random: extension order, shuffled per connection |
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

- peet `h2 header accept-language` (differs): browser `en-US,en;q=0.5`, mimicry `en-US,en;q=0.8`
- browserleaks-h2 `h2 header accept-language` (differs): browser `en-US,en;q=0.9`, mimicry `en-US,en;q=0.8`
- browserleaks-h2 `h2 #2 header order` (browser only): browser `:method,:authority,:scheme,:path,sec-ch-ua-platform,user-agent,sec-ch-ua,sec-ch-ua-mobile,accept,sec-gpc,sec-fetch-site,sec-fetch-mode,sec-fetch-dest,referer,accept-encoding,accept-language,priority`, mimicry –
- browserleaks-h2 `h2 #2 header :method` (browser only): browser `GET`, mimicry –
- browserleaks-h2 `h2 #2 header :authority` (browser only): browser `tls.browserleaks.com`, mimicry –
- browserleaks-h2 `h2 #2 header :scheme` (browser only): browser `https`, mimicry –
- browserleaks-h2 `h2 #2 header :path` (browser only): browser `/favicon.ico`, mimicry –
- browserleaks-h2 `h2 #2 header sec-ch-ua-platform` (browser only): browser `"Linux"`, mimicry –
- browserleaks-h2 `h2 #2 header user-agent` (browser only): browser `Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/<ip> Safari/537.36`, mimicry –
- browserleaks-h2 `h2 #2 header sec-ch-ua` (browser only): browser `"Chromium";v="158", "Not.A/Brand";v="24", "Brave";v="158"`, mimicry –
- browserleaks-h2 `h2 #2 header sec-ch-ua-mobile` (browser only): browser `?0`, mimicry –
- browserleaks-h2 `h2 #2 header accept` (browser only): browser `image/jxl,image/avif,image/webp,image/apng,image/svg+xml,image/*,*/*;q=0.8`, mimicry –
- browserleaks-h2 `h2 #2 header sec-gpc` (browser only): browser `1`, mimicry –
- browserleaks-h2 `h2 #2 header sec-fetch-site` (browser only): browser `same-origin`, mimicry –
- browserleaks-h2 `h2 #2 header sec-fetch-mode` (browser only): browser `no-cors`, mimicry –
- browserleaks-h2 `h2 #2 header sec-fetch-dest` (browser only): browser `image`, mimicry –
- browserleaks-h2 `h2 #2 header referer` (browser only): browser `https://tls.browserleaks.com/json`, mimicry –
- browserleaks-h2 `h2 #2 header accept-encoding` (browser only): browser `gzip, deflate, br, zstd`, mimicry –
- browserleaks-h2 `h2 #2 header accept-language` (browser only): browser `en-US,en;q=0.9`, mimicry –
- browserleaks-h2 `h2 #2 header priority` (browser only): browser `u=1, i`, mimicry –
- browserleaks-h2 `frame 3` (browser only): browser `{"flags":[{"id":1,"name":"END_STREAM"},{"id":4,"name":"END_HEADERS"},{"id":32,"name":"PRIORITY"}],"flags_raw":37,"id":1,"name":"HEADERS","priority":{"exclusive":1,"stream_dependency":1,"weight":220},"stream_id":3}`, mimicry –
- impersonate-h2 `http2 header accept-language` (differs): browser `en-US,en;q=0.5`, mimicry `en-US,en;q=0.7`
- impersonate-h3 `http3 header accept-language` (differs): browser `en-US,en;q=0.5`, mimicry `en-US,en;q=0.7`
```

## To do by hand

- Review the changes above; a hand-written section copied from the previous profile is unverified until the e2e tests pass against its inherited or new captures.
- `profiles/evidence/`: add the profile's notes to `profiles.md` (its column, or whose column to read, with inherited rows marked as decision 0035 says), and an entry in `gaps.md` for any new gap pinned.
- Gap tables keyed by profile name (generators' `sampleGaps`, the e2e tests' gap maps) apply to inherited scenarios through `capturesFrom`; a scenario recaptured for this version needs its own entry if the oddity recurs.
