# Refresh of firefox-162-macos, 2026-12-24

firefox 162.0.2 on the second Mac, quick mode: new profile, copied from firefox-159-macos. Made by `go run ./cmd/refresh` (staging `.refresh/ff162`).

## Captures

Every capture names firefox-162-macos with one user agent, and the browser's version was 162.0.2 before and after the run.

User agent: `Mozilla/5.0 (Macintosh; Intel Mac OS X 10.15; rv:162.0) Gecko/20100101 Firefox/162.0`

| Scenario | Samples | Measured | Estimated |
|---|---|---|---|
| page | 3 | 4s | 42s |
| http1 | 1 | 1s | 14s |
| kinds | 1 | 3s | 26s |
| kinds-http1 | 1 | 3s | 26s |
| kinds-plain | 1 | 3s | 26s |
| websocket | 1 | 3s | 2m6s |
| websocket-h2 | 1 | 5s | 2m6s |
| h3-discovery | 3 | 2m35s | 3m33s |
| h3-page | 3 | 29s | 1m48s |
| hrr | 3 | 9s | 1m3s |
| ech | 3 | 10s | 1m18s |
| h3-discovery.local-roots | 3 | 2m35s | 3m33s |
| h3-page.local-roots | 3 | 29s | 1m48s |
| ech-h3.local-roots | 3 | 9s | 1m3s |
| client-hints.local-roots | 3 | 59s | 3m18s |
| redirects2 | 3 | not captured | 2m33s |
| redirects2-cookies | 3 | not captured | 2m33s |
| headers-order | 3 | not captured | 1m33s |
| cors | 3 | not captured | 1m48s |
| cors-edge | 3 | not captured | 1m18s |
| cors-edge-cookies | 3 | not captured | 1m18s |
| proxy-plain | 3 | not captured | 42s |
| proxy-websocket | 1 | not captured | 1m6s |
| proxy-websocket-auth | 1 | not captured | 1m6s |
| proxy-websocket-socks5 | 1 | not captured | 1m6s |
| bodiless.local-roots | 3 | not captured | 1m18s |
| total | | 8m2s | 40m11s |

Wall time of the capture run (launches, copies and checks included): 8m6s.

## Inherited scenarios

Checked against these profiles' captures, version tokens rewritten (`capturesFrom`, decision 0035):

- client-cert-ec: firefox-159-macos
- client-cert-ec-tls12: firefox-159-macos
- client-cert-rsa: firefox-159-macos
- client-cert-rsa-tls12: firefox-159-macos
- connections: firefox-158-macos
- cookies: firefox-158-macos
- cookies-edge: firefox-158-macos
- cookies-edge2: firefox-158-macos
- explicit-table: firefox-158-macos
- h2-upload: firefox-158-macos
- h3-blackhole: firefox-158-macos
- h3-broken: firefox-158-macos
- h3-download: firefox-158-macos
- h3-early: firefox-158-macos
- h3-resume-table: firefox-159-macos
- h3-streams-blocked: firefox-158-macos
- h3-too-early: firefox-158-macos
- h3-v2: firefox-158-macos
- h3-vn: firefox-158-macos
- http1-upload: firefox-158-macos
- huge-table: firefox-158-macos
- large-settings: firefox-158-macos
- nav-redirect-click: firefox-158-macos
- nav-redirect-click-cookies: firefox-158-macos
- nav-redirect-cs: firefox-158-macos
- nav-redirect-cs-cookies: firefox-158-macos
- nav-redirect-form: firefox-158-macos
- nav-redirect-form-cookies: firefox-158-macos
- nav-redirect-http: firefox-158-macos
- nav-redirect-http-cookies: firefox-158-macos
- nav-redirect-page: firefox-158-macos
- nav-redirect-page-cookies: firefox-158-macos
- nav-redirect-so: firefox-158-macos
- nav-redirect-so-cookies: firefox-158-macos
- nav-redirect-ss: firefox-158-macos
- nav-redirect-ss-cookies: firefox-158-macos
- proxy-auth: firefox-158-macos
- proxy-connect: firefox-158-macos
- proxy-https: firefox-159-macos
- proxy-https-auth: firefox-159-macos
- proxy-https-h1: firefox-159-macos
- proxy-https-h1-auth: firefox-159-macos
- proxy-plain-auth: firefox-158-macos
- proxy-socks4: firefox-159-macos
- proxy-socks4a: firefox-159-macos
- proxy-socks5: firefox-158-macos
- replay-github.com: firefox-158-macos
- replay-nike.com: firefox-158-macos
- replay-nytimes.com: firefox-158-macos
- replay-ticketmaster.com: firefox-158-macos
- replay-walmart.com: firefox-158-macos
- replay-zillow.com: firefox-158-macos
- resume: firefox-158-macos
- resume-tls12: firefox-158-macos
- set-cookie: firefox-158-macos
- slow-idle: firefox-158-macos
- small-limits: firefox-158-macos
- urls: firefox-159-macos

## Changes from firefox-159-macos

Version strings and the navigation's accept-encoding, rewritten in the previous profile before comparing (`capture.NewRewriter`):

- user-agent: `Mozilla/5.0 (Macintosh; Intel Mac OS X 10.15; rv:159.0) Gecko/20100101 Firefox/159.0` → `Mozilla/5.0 (Macintosh; Intel Mac OS X 10.15; rv:162.0) Gecko/20100101 Firefox/162.0`
- accept-encoding: `gzip, deflate, br, zstd` → `gzip, deflate, br, zstd`

Lists the browser shuffles on every connection (the QUIC transport parameters, their shuffled versions) are compared as sets.

### Name, version, inheritance

- `capturesFrom.bodiless`: `"firefox-158-macos"` → (none)
- `capturesFrom.client-cert-ec`: (none) → `"firefox-159-macos"`
- `capturesFrom.client-cert-ec-tls12`: (none) → `"firefox-159-macos"`
- `capturesFrom.client-cert-rsa`: (none) → `"firefox-159-macos"`
- `capturesFrom.client-cert-rsa-tls12`: (none) → `"firefox-159-macos"`
- `capturesFrom.cors`: `"firefox-158-macos"` → (none)
- `capturesFrom.cors-edge`: `"firefox-158-macos"` → (none)
- `capturesFrom.cors-edge-cookies`: `"firefox-158-macos"` → (none)
- `capturesFrom.h3-resume-table`: (none) → `"firefox-159-macos"`
- `capturesFrom.headers-order`: `"firefox-158-macos"` → (none)
- `capturesFrom.proxy-https`: (none) → `"firefox-159-macos"`
- `capturesFrom.proxy-https-auth`: (none) → `"firefox-159-macos"`
- `capturesFrom.proxy-https-h1`: (none) → `"firefox-159-macos"`
- `capturesFrom.proxy-https-h1-auth`: (none) → `"firefox-159-macos"`
- `capturesFrom.proxy-plain`: `"firefox-158-macos"` → (none)
- `capturesFrom.proxy-socks4`: (none) → `"firefox-159-macos"`
- `capturesFrom.proxy-socks4a`: (none) → `"firefox-159-macos"`
- `capturesFrom.proxy-websocket`: `"firefox-158-macos"` → (none)
- `capturesFrom.proxy-websocket-auth`: `"firefox-158-macos"` → (none)
- `capturesFrom.proxy-websocket-socks5`: `"firefox-158-macos"` → (none)
- `capturesFrom.redirects2`: `"firefox-158-macos"` → (none)
- `capturesFrom.redirects2-cookies`: `"firefox-158-macos"` → (none)
- `capturesFrom.urls`: (none) → `"firefox-159-macos"`
- `name`: `"firefox-159-macos"` → `"firefox-162-macos"`
- `version`: `"159"` → `"162"`

### From the new captures (cmd/refresh: tls base, http2 preface, headers, http1.headers)

- `tls.realEch.retryResume`: (none) → `true`

### Generated (hellogen: the hello's shape, tls.websocketH1, tls.quic, tls.helloRetry, tls.x25519Reuse, tls.trailingDotSni, tls.clientAuth, http2.openingRecords, http2.goawayReply, http1.uploadRecords; h3gen: quic, http3; kindsgen: kinds, context, variants, emptyBody, clientHints, urls, http3 headers and priorities)

- `http3.firstDataFrame`: `32224` → `32239`
- `http3.priorityUpdate`: (none) → `true`
- `http3.priorityUpdateAfterHeaders`: (none) → `true`
- `http3.priorityUpdateCompact`: (none) → `true`
- `http3.priorityUpdateEarly`: (none) → `"u=4"`
- `kinds.fetch.headers[14].value`: `"u=4"` → (none)
- `kinds.fetch.high.priority`: (none) → `"u=2"`
- `kinds.fetch.http1[16].value`: `"u=4"` → (none)
- `kinds.fetch.low.priority`: `"u=5"` → `"u=4"`
- `kinds.fetch.variants[20].http1[8].value`: `"u=4"` → (none)
- `kinds.fetch.variants[23].http1[9].value`: `"u=4"` → (none)
- `kinds.fetch.variants[27].http1[8].value`: `"u=4"` → (none)

### Hand-written, copied from the previous profile

No change.

## Deprecation

No firefox profile beyond the newest 5 supported ones; none deprecated.

## Verification

Tests (`MIMICRY_PROFILES=firefox-162-macos go test -count=1 ./e2e/ ./cmd/hellogen/ ./cmd/h3gen/ ./cmd/kindsgen/ (harness), go test -count=1 ./profiles/ ./cmd/profilegen/ (library)`, 3m34s): passed. Output: `.refresh/ff162/firefox/tests.log`.

realcheck: not run.

## To do by hand

- Review the changes above; a hand-written section copied from the previous profile is unverified until the e2e tests pass against its inherited or new captures.
- `profiles/evidence/`: add the profile's notes to `profiles.md` (its column, or whose column to read, with inherited rows marked as decision 0035 says), and an entry in `gaps.md` for any new gap pinned.
- Gap tables keyed by profile name (generators' `sampleGaps`, the e2e tests' gap maps) apply to inherited scenarios through `capturesFrom`; a scenario recaptured for this version needs its own entry if the oddity recurs.
