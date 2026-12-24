# Refresh of firefox-160-windows, 2026-12-24

firefox 160.0.1 on the Windows PC, quick mode: new profile, copied from firefox-159-windows. Made by `go run ./cmd/refresh` (staging `.refresh/p160`).

## Captures

Every capture names firefox-160-windows with one user agent, and the browser's version was 160.0.1 before and after the run.

User agent: `Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:160.0) Gecko/20100101 Firefox/160.0`

| Scenario | Samples | Measured | Estimated |
|---|---|---|---|
| page | 3 | 6s | 42s |
| http1 | 1 | 1s | 14s |
| kinds | 1 | 3s | 26s |
| kinds-http1 | 1 | 4s | 26s |
| kinds-plain | 1 | 3s | 26s |
| websocket | 1 | 3s | 2m6s |
| websocket-h2 | 1 | 5s | 2m6s |
| h3-discovery | 3 | 2m36s | 3m33s |
| h3-page | 3 | 29s | 1m48s |
| hrr | 3 | 11s | 1m3s |
| ech | 3 | 11s | 1m18s |
| h3-discovery.local-roots | 3 | 2m35s | 3m33s |
| h3-page.local-roots | 3 | 29s | 1m48s |
| ech-h3.local-roots | 3 | 10s | 1m3s |
| client-hints.local-roots | 3 | 59s | 3m18s |
| bodiless.local-roots | 3 | not captured | 1m18s |
| total | | 8m12s | 25m8s |

Wall time of the capture run (launches, copies and checks included): 8m21s.

## Inherited scenarios

Checked against these profiles' captures, version tokens rewritten (`capturesFrom`, decision 0035):

- client-cert-ec: firefox-159-windows
- client-cert-ec-tls12: firefox-159-windows
- client-cert-rsa: firefox-159-windows
- client-cert-rsa-tls12: firefox-159-windows
- connections: firefox-158-windows
- cookies: firefox-158-windows
- cookies-edge: firefox-158-windows
- cookies-edge2: firefox-158-windows
- cors: firefox-158-windows
- cors-edge: firefox-158-windows
- cors-edge-cookies: firefox-158-windows
- explicit-table: firefox-158-windows
- h2-upload: firefox-158-windows
- h3-blackhole: firefox-158-windows
- h3-broken: firefox-158-windows
- h3-download: firefox-158-windows
- h3-early: firefox-158-windows
- h3-resume-table: firefox-159-windows
- h3-streams-blocked: firefox-158-windows
- h3-too-early: firefox-158-windows
- h3-v2: firefox-158-windows
- h3-vn: firefox-158-windows
- headers-order: firefox-158-windows
- http1-upload: firefox-158-windows
- huge-table: firefox-158-windows
- large-settings: firefox-158-windows
- nav-redirect-click: firefox-158-windows
- nav-redirect-click-cookies: firefox-158-windows
- nav-redirect-cs: firefox-158-windows
- nav-redirect-cs-cookies: firefox-158-windows
- nav-redirect-form: firefox-158-windows
- nav-redirect-form-cookies: firefox-158-windows
- nav-redirect-http: firefox-158-windows
- nav-redirect-http-cookies: firefox-158-windows
- nav-redirect-page: firefox-158-windows
- nav-redirect-page-cookies: firefox-158-windows
- nav-redirect-so: firefox-158-windows
- nav-redirect-so-cookies: firefox-158-windows
- nav-redirect-ss: firefox-158-windows
- nav-redirect-ss-cookies: firefox-158-windows
- proxy-auth: firefox-158-windows
- proxy-connect: firefox-158-windows
- proxy-https: firefox-159-windows
- proxy-https-auth: firefox-159-windows
- proxy-https-h1: firefox-159-windows
- proxy-https-h1-auth: firefox-159-windows
- proxy-plain: firefox-158-windows
- proxy-plain-auth: firefox-158-windows
- proxy-socks4: firefox-159-windows
- proxy-socks4a: firefox-159-windows
- proxy-socks5: firefox-158-windows
- proxy-websocket: firefox-158-windows
- proxy-websocket-auth: firefox-158-windows
- proxy-websocket-socks5: firefox-158-windows
- redirects2: firefox-158-windows
- redirects2-cookies: firefox-158-windows
- replay-github.com: firefox-158-windows
- replay-nike.com: firefox-158-windows
- replay-nytimes.com: firefox-158-windows
- replay-ticketmaster.com: firefox-158-windows
- replay-walmart.com: firefox-158-windows
- replay-zillow.com: firefox-158-windows
- resume: firefox-158-windows
- resume-tls12: firefox-158-windows
- set-cookie: firefox-158-windows
- slow-idle: firefox-158-windows
- small-limits: firefox-158-windows
- urls: firefox-159-windows

## Changes from firefox-159-windows

Version strings and the navigation's accept-encoding, rewritten in the previous profile before comparing (`capture.NewRewriter`):

- user-agent: `Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:159.0) Gecko/20100101 Firefox/159.0` → `Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:160.0) Gecko/20100101 Firefox/160.0`
- accept-encoding: `gzip, deflate, br, zstd` → `gzip, deflate, br, zstd`

Lists the browser shuffles on every connection (the QUIC transport parameters, their shuffled versions) are compared as sets.

### Name, version, inheritance

- `capturesFrom.client-cert-ec`: (none) → `"firefox-159-windows"`
- `capturesFrom.client-cert-ec-tls12`: (none) → `"firefox-159-windows"`
- `capturesFrom.client-cert-rsa`: (none) → `"firefox-159-windows"`
- `capturesFrom.client-cert-rsa-tls12`: (none) → `"firefox-159-windows"`
- `capturesFrom.h3-resume-table`: (none) → `"firefox-159-windows"`
- `capturesFrom.proxy-https`: (none) → `"firefox-159-windows"`
- `capturesFrom.proxy-https-auth`: (none) → `"firefox-159-windows"`
- `capturesFrom.proxy-https-h1`: (none) → `"firefox-159-windows"`
- `capturesFrom.proxy-https-h1-auth`: (none) → `"firefox-159-windows"`
- `capturesFrom.proxy-socks4`: (none) → `"firefox-159-windows"`
- `capturesFrom.proxy-socks4a`: (none) → `"firefox-159-windows"`
- `capturesFrom.urls`: (none) → `"firefox-159-windows"`
- `name`: `"firefox-159-windows"` → `"firefox-160-windows"`
- `version`: `"159"` → `"160"`

### From the new captures (cmd/refresh: tls base, http2 preface, headers, http1.headers)

- `tls.realEch.altSvcIgnored`: (none) → `true`

### Generated (hellogen: the hello's shape, tls.websocketH1, tls.quic, tls.helloRetry, tls.x25519Reuse, tls.trailingDotSni, tls.clientAuth, http2.openingRecords, http2.goawayReply, http1.uploadRecords; h3gen: quic, http3; kindsgen: kinds, context, variants, emptyBody, clientHints, urls, http3 headers and priorities)

- `emptyBody`: (none) → `{"contentLength":["POST"],"data":true}`
- `http3.firstDataFrame`: `32228` → `32232`
- `kinds.fetch.emptyBody`: (none) → `{"contentLength":["POST","PUT"],"data":true,"last":true}`
- `kinds.fetch.variants[1].crossOriginRedirect`: `true` → (none)
- `kinds.fetch.variants[1].headers`: `[{"name":"user-agent","value":"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:160.0) Gecko/20100101 Firefox/160.0"},{"name":"accept","value":"*/*"},{"name":"accept-language","value":"en-US,en;q=0.9"},{"name":"accept-encoding","value":"gzip, deflate, br, zstd"},{"name":"origin"},{"name":"referer"},{"na…` → `[{"name":"user-agent","value":"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:160.0) Gecko/20100101 Firefox/160.0"},{"name":"accept","value":"*/*"},{"name":"accept-language","value":"en-US,en;q=0.9"},{"name":"accept-encoding","value":"gzip, deflate, br, zstd"},{"name":"referer"},{"name":"*"},{"name":"…`
- `kinds.fetch.variants[1].http1`: `[{"name":"Host"},{"name":"User-Agent","value":"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:160.0) Gecko/20100101 Firefox/160.0"},{"name":"Accept","value":"*/*"},{"name":"Accept-Language","value":"en-US,en;q=0.9"},{"name":"Accept-Encoding","value":"gzip, deflate, br, zstd"},{"name":"Origin"},{"name"…` → `[{"name":"Host"},{"name":"User-Agent","value":"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:160.0) Gecko/20100101 Firefox/160.0"},{"name":"Accept","value":"*/*"},{"name":"Accept-Language","value":"en-US,en;q=0.9"},{"name":"Accept-Encoding","value":"gzip, deflate, br, zstd"},{"name":"Referer"},{"name…`
- `kinds.fetch.variants[1].pageSet`: (none) → `true`
- `kinds.fetch.variants[1].redirected`: `true` → (none)
- `kinds.fetch.variants[2].crossOriginRedirect`: (none) → `true`
- `kinds.fetch.variants[2].headers`: `[{"name":"user-agent","value":"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:160.0) Gecko/20100101 Firefox/160.0"},{"name":"accept","value":"*/*"},{"name":"accept-language","value":"en-US,en;q=0.9"},{"name":"accept-encoding","value":"gzip, deflate, br, zstd"},{"name":"referer"},{"name":"*"},{"name":"…` → `[{"name":"user-agent","value":"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:160.0) Gecko/20100101 Firefox/160.0"},{"name":"accept","value":"*/*"},{"name":"accept-language","value":"en-US,en;q=0.9"},{"name":"accept-encoding","value":"gzip, deflate, br, zstd"},{"name":"origin"},{"name":"referer"},{"na…`
- `kinds.fetch.variants[2].http1`: `[{"name":"Host"},{"name":"User-Agent","value":"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:160.0) Gecko/20100101 Firefox/160.0"},{"name":"Accept","value":"*/*"},{"name":"Accept-Language","value":"en-US,en;q=0.9"},{"name":"Accept-Encoding","value":"gzip, deflate, br, zstd"},{"name":"Referer"},{"name…` → `[{"name":"Host"},{"name":"User-Agent","value":"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:160.0) Gecko/20100101 Firefox/160.0"},{"name":"Accept","value":"*/*"},{"name":"Accept-Language","value":"en-US,en;q=0.9"},{"name":"Accept-Encoding","value":"gzip, deflate, br, zstd"},{"name":"Origin"},{"name"…`
- `kinds.fetch.variants[2].pageSet`: `true` → (none)
- `kinds.fetch.variants[2].redirected`: (none) → `true`

### Hand-written, copied from the previous profile

No change.

## Deprecation

No firefox profile beyond the newest 5 supported ones; none deprecated.

## Verification

Tests: not run.

realcheck (`realcheck -browsers firefox -profiles firefox-160-windows (on the Windows PC)`, 1m18s): ran. Output: `.refresh/p160/firefox-windows/realcheck/compare.md`.

```
# Echo endpoints: browser vs mimicry

## browser-firefox-160-windows vs firefox-160-windows

| Endpoint | Browser proto (tries) | mimicry proto (tries) | Fields | Same | Random by design | Differ | One side only |
|---|---|---|---|---|---|---|---|
| peet | h2 (1) | h2 (1) | 56 | 56 | 0 | 0 | 0 |
| browserleaks-tls |  (1) |  (1) | 11 | 11 | 0 | 0 | 0 |
| browserleaks-h2 |  (1) |  (1) | 22 | 21 | 0 | 0 | 1 |
| impersonate-h2 | h2 (1) | h2 (1) | 49 | 49 | 0 | 0 | 0 |
| impersonate-h3 | h3 (2) | h3 (2) | 48 | 44 | 4 | 0 | 0 |

| Field | Browser | mimicry | |
|---|---|---|---|
| JA4 | `t13d1517h2_8daaf6152771_3cbfd9057e0d` | `t13d1517h2_8daaf6152771_3cbfd9057e0d` | ✓ |
| JA3 hash, extensions sorted (JA3N) | `f9c6a2c424206e61efb6c1a6325596b5` | `f9c6a2c424206e61efb6c1a6325596b5` | ✓ |
| JA3 hash, as sent | `9d42e90b0225e779f03141ddcd699df2` | `9d42e90b0225e779f03141ddcd699df2` | ✓ |
| peetprint hash | `a4bbbc7e3adf3db97d276fd0adb1efc4` | `a4bbbc7e3adf3db97d276fd0adb1efc4` | ✓ |
| Akamai HTTP/2 | `1:65536;2:0;4:131072;5:16384\|12517377\|0\|m,p,a,s` | `1:65536;2:0;4:131072;5:16384\|12517377\|0\|m,p,a,s` | ✓ |
| HTTP/2 header order | `:method,:path,:authority,:scheme,user-agent,accept,accept-language,accept-encoding,upgrade…` | `:method,:path,:authority,:scheme,user-agent,accept,accept-language,accept-encoding,upgrade…` | ✓ |
| HTTP/2 HEADERS flags and priority | `{"flags":["EndStream (0x1)","EndHeaders (0x4)","Priority (0x20)"],"priority":{"depends_on"…` | `{"flags":["EndStream (0x1)","EndHeaders (0x4)","Priority (0x20)"],"priority":{"depends_on"…` | ✓ |
| impersonate.pro /api/http3 protocol | `http3` | `http3` | ✓ |
| QUIC JA3N | `872c3d8d0635e4167234d6c87532fb0b` | `872c3d8d0635e4167234d6c87532fb0b` | ✓ |
| HTTP/3 fingerprint (perk, normalized) | `1:65536;7:20;727725890:0;16765559:1;51:1;8:1\|m,s,a,p\|1:30000;4:25165824;5:12582912;6:10485…` | `1:65536;7:20;727725890:0;16765559:1;51:1;8:1\|m,s,a,p\|1:30000;4:25165824;5:12582912;6:10485…` | ✓ |
| HTTP/3 header order | `:method,:scheme,:authority,:path,user-agent,accept,accept-language,accept-encoding,alt-use…` | `:method,:scheme,:authority,:path,user-agent,accept,accept-language,accept-encoding,alt-use…` | ✓ |

Random by design (the browser's value among the profile's choices):

- random first packet number: impersonate-h3 quic.initial_packet_number
- extension order, shuffled per connection: impersonate-h3 tls.ja3.text, impersonate-h3 tls.ja3.hash
- GREASE ECH cipher suite, one of 0x0001/0x0001, 0x0001/0x0003: impersonate-h3 ext ECH cipher suite

Differences:

- browserleaks-h2 `frame 3` (browser only): browser `{"id":8,"length":4,"name":"WINDOW_UPDATE","stream_id":3,"window_size_increment":12451840}`, mimicry –
```

## To do by hand

- Review the changes above; a hand-written section copied from the previous profile is unverified until the e2e tests pass against its inherited or new captures.
- `profiles/evidence/`: add the profile's notes to `profiles.md` (its column, or whose column to read, with inherited rows marked as decision 0035 says), and an entry in `gaps.md` for any new gap pinned.
- Gap tables keyed by profile name (generators' `sampleGaps`, the e2e tests' gap maps) apply to inherited scenarios through `capturesFrom`; a scenario recaptured for this version needs its own entry if the oddity recurs.
