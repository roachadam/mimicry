# Refresh of firefox-161-windows, 2026-12-24

firefox 161.0.1 on the Windows PC, quick mode: new profile, copied from firefox-159-windows. Made by `go run ./cmd/refresh` (staging `.refresh/ff161`).

## Captures

Every capture names firefox-161-windows with one user agent, and the browser's version was 161.0.1 before and after the run.

User agent: `Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:161.0) Gecko/20100101 Firefox/161.0`

| Scenario | Samples | Measured | Estimated |
|---|---|---|---|
| page | 3 | 5s | 42s |
| http1 | 1 | 1s | 14s |
| kinds | 1 | 4s | 26s |
| kinds-http1 | 1 | 4s | 26s |
| kinds-plain | 1 | 3s | 26s |
| websocket | 1 | 3s | 2m6s |
| websocket-h2 | 1 | 5s | 2m6s |
| h3-discovery | 3 | 2m36s | 3m33s |
| h3-page | 3 | 29s | 1m48s |
| hrr | 3 | 10s | 1m3s |
| ech | 3 | 11s | 1m18s |
| h3-discovery.local-roots | 3 | 2m35s | 3m33s |
| h3-page.local-roots | 3 | 29s | 1m48s |
| ech-h3.local-roots | 3 | 10s | 1m3s |
| client-hints.local-roots | 3 | 1m0s | 3m18s |
| total | | 8m13s | 23m50s |

Wall time of the capture run (launches, copies and checks included): 8m22s.

## Inherited scenarios

Checked against these profiles' captures, version tokens rewritten (`capturesFrom`, decision 0035):

- bodiless: firefox-160-windows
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

- user-agent: `Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:159.0) Gecko/20100101 Firefox/159.0` → `Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:161.0) Gecko/20100101 Firefox/161.0`
- accept-encoding: `gzip, deflate, br, zstd` → `gzip, deflate, br, zstd`

Lists the browser shuffles on every connection (the QUIC transport parameters, their shuffled versions) are compared as sets.

### Name, version, inheritance

- `capturesFrom.bodiless`: (none) → `"firefox-160-windows"`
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
- `name`: `"firefox-159-windows"` → `"firefox-161-windows"`
- `version`: `"159"` → `"161"`

### From the new captures (cmd/refresh: tls base, http2 preface, headers, http1.headers)

- `tls.realEch.altSvcIgnored`: (none) → `true`

### Generated (hellogen: the hello's shape, tls.websocketH1, tls.quic, tls.helloRetry, tls.x25519Reuse, tls.trailingDotSni, tls.clientAuth, http2.openingRecords, http2.goawayReply, http1.uploadRecords; h3gen: quic, http3; kindsgen: kinds, context, variants, emptyBody, clientHints, urls, http3 headers and priorities)

- `emptyBody`: (none) → `{"contentLength":["POST"],"data":true}`
- `http3.firstDataFrame`: `32228` → `32232`
- `kinds.fetch.emptyBody`: (none) → `{"contentLength":["POST","PUT"],"data":true,"last":true}`
- `kinds.fetch.variants[1].crossOriginRedirect`: `true` → (none)
- `kinds.fetch.variants[1].headers`: `[{"name":"user-agent","value":"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:161.0) Gecko/20100101 Firefox/161.0"},{"name":"accept","value":"*/*"},{"name":"accept-language","value":"en-US,en;q=0.9"},{"name":"accept-encoding","value":"gzip, deflate, br, zstd"},{"name":"origin"},{"name":"referer"},{"na…` → `[{"name":"user-agent","value":"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:161.0) Gecko/20100101 Firefox/161.0"},{"name":"accept","value":"*/*"},{"name":"accept-language","value":"en-US,en;q=0.9"},{"name":"accept-encoding","value":"gzip, deflate, br, zstd"},{"name":"referer"},{"name":"*"},{"name":"…`
- `kinds.fetch.variants[1].http1`: `[{"name":"Host"},{"name":"User-Agent","value":"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:161.0) Gecko/20100101 Firefox/161.0"},{"name":"Accept","value":"*/*"},{"name":"Accept-Language","value":"en-US,en;q=0.9"},{"name":"Accept-Encoding","value":"gzip, deflate, br, zstd"},{"name":"Origin"},{"name"…` → `[{"name":"Host"},{"name":"User-Agent","value":"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:161.0) Gecko/20100101 Firefox/161.0"},{"name":"Accept","value":"*/*"},{"name":"Accept-Language","value":"en-US,en;q=0.9"},{"name":"Accept-Encoding","value":"gzip, deflate, br, zstd"},{"name":"Referer"},{"name…`
- `kinds.fetch.variants[1].pageSet`: (none) → `true`
- `kinds.fetch.variants[1].redirected`: `true` → (none)
- `kinds.fetch.variants[2].crossOriginRedirect`: (none) → `true`
- `kinds.fetch.variants[2].headers`: `[{"name":"user-agent","value":"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:161.0) Gecko/20100101 Firefox/161.0"},{"name":"accept","value":"*/*"},{"name":"accept-language","value":"en-US,en;q=0.9"},{"name":"accept-encoding","value":"gzip, deflate, br, zstd"},{"name":"referer"},{"name":"*"},{"name":"…` → `[{"name":"user-agent","value":"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:161.0) Gecko/20100101 Firefox/161.0"},{"name":"accept","value":"*/*"},{"name":"accept-language","value":"en-US,en;q=0.9"},{"name":"accept-encoding","value":"gzip, deflate, br, zstd"},{"name":"origin"},{"name":"referer"},{"na…`
- `kinds.fetch.variants[2].http1`: `[{"name":"Host"},{"name":"User-Agent","value":"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:161.0) Gecko/20100101 Firefox/161.0"},{"name":"Accept","value":"*/*"},{"name":"Accept-Language","value":"en-US,en;q=0.9"},{"name":"Accept-Encoding","value":"gzip, deflate, br, zstd"},{"name":"Referer"},{"name…` → `[{"name":"Host"},{"name":"User-Agent","value":"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:161.0) Gecko/20100101 Firefox/161.0"},{"name":"Accept","value":"*/*"},{"name":"Accept-Language","value":"en-US,en;q=0.9"},{"name":"Accept-Encoding","value":"gzip, deflate, br, zstd"},{"name":"Origin"},{"name"…`
- `kinds.fetch.variants[2].pageSet`: `true` → (none)
- `kinds.fetch.variants[2].redirected`: (none) → `true`

### Hand-written, copied from the previous profile

No change.

## Deprecation

No firefox profile beyond the newest 5 supported ones; none deprecated.

## Verification

Tests (`MIMICRY_PROFILES=firefox-161-windows go test -count=1 ./e2e/ ./cmd/hellogen/ ./cmd/h3gen/ ./cmd/kindsgen/ (harness), go test -count=1 ./profiles/ ./cmd/profilegen/ (library)`, 3m35s): passed. Output: `.refresh/ff161/firefox-windows/tests.log`.

realcheck: not run.

## To do by hand

- Review the changes above; a hand-written section copied from the previous profile is unverified until the e2e tests pass against its inherited or new captures.
- `profiles/evidence/`: add the profile's notes to `profiles.md` (its column, or whose column to read, with inherited rows marked as decision 0035 says), and an entry in `gaps.md` for any new gap pinned.
- Gap tables keyed by profile name (generators' `sampleGaps`, the e2e tests' gap maps) apply to inherited scenarios through `capturesFrom`; a scenario recaptured for this version needs its own entry if the oddity recurs.
