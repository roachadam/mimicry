# Refresh of firefox-160-macos, 2026-12-24

firefox 160.0.1 on the second Mac, quick mode: new profile, copied from firefox-159-macos. Made by `go run ./cmd/refresh` (staging `.refresh/ff160`).

## Captures

Every capture names firefox-160-macos with one user agent, and the browser's version was 160.0.1 before and after the run.

User agent: `Mozilla/5.0 (Macintosh; Intel Mac OS X 10.15; rv:160.0) Gecko/20100101 Firefox/160.0`

| Scenario | Samples | Measured | Estimated |
|---|---|---|---|
| page | 3 | 9s | 42s |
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
| total | | 8m7s | 23m50s |

Wall time of the capture run (launches, copies and checks included): 8m11s.

## Inherited scenarios

Checked against these profiles' captures, version tokens rewritten (`capturesFrom`, decision 0035):

- bodiless: firefox-158-macos
- client-cert-ec: firefox-159-macos
- client-cert-ec-tls12: firefox-159-macos
- client-cert-rsa: firefox-159-macos
- client-cert-rsa-tls12: firefox-159-macos
- connections: firefox-158-macos
- cookies: firefox-158-macos
- cookies-edge: firefox-158-macos
- cookies-edge2: firefox-158-macos
- cors: firefox-158-macos
- cors-edge: firefox-158-macos
- cors-edge-cookies: firefox-158-macos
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
- headers-order: firefox-158-macos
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
- proxy-plain: firefox-158-macos
- proxy-plain-auth: firefox-158-macos
- proxy-socks4: firefox-159-macos
- proxy-socks4a: firefox-159-macos
- proxy-socks5: firefox-158-macos
- proxy-websocket: firefox-158-macos
- proxy-websocket-auth: firefox-158-macos
- proxy-websocket-socks5: firefox-158-macos
- redirects2: firefox-158-macos
- redirects2-cookies: firefox-158-macos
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

- user-agent: `Mozilla/5.0 (Macintosh; Intel Mac OS X 10.15; rv:159.0) Gecko/20100101 Firefox/159.0` → `Mozilla/5.0 (Macintosh; Intel Mac OS X 10.15; rv:160.0) Gecko/20100101 Firefox/160.0`
- accept-encoding: `gzip, deflate, br, zstd` → `gzip, deflate, br, zstd`

Lists the browser shuffles on every connection (the QUIC transport parameters, their shuffled versions) are compared as sets.

### Name, version, inheritance

- `capturesFrom.client-cert-ec`: (none) → `"firefox-159-macos"`
- `capturesFrom.client-cert-ec-tls12`: (none) → `"firefox-159-macos"`
- `capturesFrom.client-cert-rsa`: (none) → `"firefox-159-macos"`
- `capturesFrom.client-cert-rsa-tls12`: (none) → `"firefox-159-macos"`
- `capturesFrom.h3-resume-table`: (none) → `"firefox-159-macos"`
- `capturesFrom.proxy-https`: (none) → `"firefox-159-macos"`
- `capturesFrom.proxy-https-auth`: (none) → `"firefox-159-macos"`
- `capturesFrom.proxy-https-h1`: (none) → `"firefox-159-macos"`
- `capturesFrom.proxy-https-h1-auth`: (none) → `"firefox-159-macos"`
- `capturesFrom.proxy-socks4`: (none) → `"firefox-159-macos"`
- `capturesFrom.proxy-socks4a`: (none) → `"firefox-159-macos"`
- `capturesFrom.urls`: (none) → `"firefox-159-macos"`
- `name`: `"firefox-159-macos"` → `"firefox-160-macos"`
- `version`: `"159"` → `"160"`

### From the new captures (cmd/refresh: tls base, http2 preface, headers, http1.headers)

- `tls.realEch.retryResume`: (none) → `true`

### Generated (hellogen: the hello's shape, tls.websocketH1, tls.quic, tls.helloRetry, tls.x25519Reuse, tls.trailingDotSni, tls.clientAuth, http2.openingRecords, http2.goawayReply, http1.uploadRecords; h3gen: quic, http3; kindsgen: kinds, context, variants, emptyBody, clientHints, urls, http3 headers and priorities)

- `kinds.async_script.variants[1].site`: (none) → `"cross-site"`
- `kinds.async_script.variants[2].site`: `"cross-site"` → (none)
- `kinds.defer_script.variants[1].site`: (none) → `"cross-site"`
- `kinds.defer_script.variants[2].site`: `"cross-site"` → (none)
- `kinds.injected_script.variants[1].site`: (none) → `"cross-site"`
- `kinds.injected_script.variants[2].site`: `"cross-site"` → (none)
- `kinds.preload_script.variants[1].site`: (none) → `"cross-site"`
- `kinds.preload_script.variants[2].site`: `"cross-site"` → (none)
- `kinds.script.variants[1].site`: (none) → `"cross-site"`
- `kinds.script.variants[2].site`: `"cross-site"` → (none)

### Hand-written, copied from the previous profile

No change.

## Deprecation

No firefox profile beyond the newest 5 supported ones; none deprecated.

## Verification

Tests (`MIMICRY_PROFILES=firefox-160-macos go test -count=1 ./e2e/ ./cmd/hellogen/ ./cmd/h3gen/ ./cmd/kindsgen/ (harness), go test -count=1 ./profiles/ ./cmd/profilegen/ (library)`, 3m35s): passed. Output: `.refresh/ff160/firefox/tests.log`.

realcheck: not run.

## To do by hand

- Review the changes above; a hand-written section copied from the previous profile is unverified until the e2e tests pass against its inherited or new captures.
- `profiles/evidence/`: add the profile's notes to `profiles.md` (its column, or whose column to read, with inherited rows marked as decision 0035 says), and an entry in `gaps.md` for any new gap pinned.
- Gap tables keyed by profile name (generators' `sampleGaps`, the e2e tests' gap maps) apply to inherited scenarios through `capturesFrom`; a scenario recaptured for this version needs its own entry if the oddity recurs.
