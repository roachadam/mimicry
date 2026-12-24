# Refresh of firefox-162-linux, 2026-12-24

firefox 162.0.2 on the Linux machine (WSL2 on the Windows PC), quick mode: new profile, copied from firefox-159-linux. Made by `go run ./cmd/refresh` (staging `.refresh/ff162`).

## Captures

Every capture names firefox-162-linux with one user agent, and the browser's version was 162.0.2 before and after the run.

User agent: `Mozilla/5.0 (X11; Linux x86_64; rv:162.0) Gecko/20100101 Firefox/162.0`

| Scenario | Samples | Measured | Estimated |
|---|---|---|---|
| page | 3 | 4s | 42s |
| http1 | 1 | 1s | 14s |
| kinds | 1 | 3s | 26s |
| kinds-http1 | 1 | 3s | 26s |
| kinds-plain | 1 | 3s | 26s |
| websocket | 1 | 3s | 2m6s |
| websocket-h2 | 1 | 4s | 2m6s |
| h3-discovery | 3 | 2m33s | 3m33s |
| h3-page | 3 | 27s | 1m48s |
| hrr | 3 | 8s | 1m3s |
| ech | 3 | 9s | 1m18s |
| h3-discovery.local-roots | 3 | 2m33s | 3m33s |
| h3-page.local-roots | 3 | 27s | 1m48s |
| ech-h3.local-roots | 3 | 8s | 1m3s |
| client-hints.local-roots | 3 | 57s | 3m18s |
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
| total | | 7m52s | 40m11s |

Wall time of the capture run (launches, copies and checks included): 7m59s.

## Inherited scenarios

Checked against these profiles' captures, version tokens rewritten (`capturesFrom`, decision 0035):

- client-cert-ec: firefox-159-linux
- client-cert-ec-tls12: firefox-159-linux
- client-cert-rsa: firefox-159-linux
- client-cert-rsa-tls12: firefox-159-linux
- connections: firefox-159-linux
- cookies: firefox-159-linux
- cookies-edge: firefox-159-linux
- cookies-edge2: firefox-159-linux
- explicit-table: firefox-159-linux
- h2-upload: firefox-159-linux
- h3-blackhole: firefox-159-linux
- h3-broken: firefox-159-linux
- h3-download: firefox-159-linux
- h3-early: firefox-159-linux
- h3-resume-table: firefox-159-linux
- h3-streams-blocked: firefox-159-linux
- h3-too-early: firefox-159-linux
- h3-v2: firefox-159-linux
- h3-vn: firefox-159-linux
- http1-upload: firefox-159-linux
- huge-table: firefox-159-linux
- large-settings: firefox-159-linux
- nav-redirect-click: firefox-159-linux
- nav-redirect-click-cookies: firefox-159-linux
- nav-redirect-cs: firefox-159-linux
- nav-redirect-cs-cookies: firefox-159-linux
- nav-redirect-form: firefox-159-linux
- nav-redirect-form-cookies: firefox-159-linux
- nav-redirect-http: firefox-159-linux
- nav-redirect-http-cookies: firefox-159-linux
- nav-redirect-page: firefox-159-linux
- nav-redirect-page-cookies: firefox-159-linux
- nav-redirect-so: firefox-159-linux
- nav-redirect-so-cookies: firefox-159-linux
- nav-redirect-ss: firefox-159-linux
- nav-redirect-ss-cookies: firefox-159-linux
- proxy-auth: firefox-159-linux
- proxy-connect: firefox-159-linux
- proxy-https: firefox-159-linux
- proxy-https-auth: firefox-159-linux
- proxy-https-h1: firefox-159-linux
- proxy-https-h1-auth: firefox-159-linux
- proxy-plain-auth: firefox-159-linux
- proxy-socks4: firefox-159-linux
- proxy-socks4a: firefox-159-linux
- proxy-socks5: firefox-159-linux
- replay-github.com: firefox-159-linux
- replay-nike.com: firefox-159-linux
- replay-nytimes.com: firefox-159-linux
- replay-ticketmaster.com: firefox-159-linux
- replay-walmart.com: firefox-159-linux
- replay-zillow.com: firefox-159-linux
- resume: firefox-159-linux
- resume-tls12: firefox-159-linux
- set-cookie: firefox-159-linux
- slow-idle: firefox-159-linux
- small-limits: firefox-159-linux
- urls: firefox-159-linux

## Changes from firefox-159-linux

Version strings and the navigation's accept-encoding, rewritten in the previous profile before comparing (`capture.NewRewriter`):

- user-agent: `Mozilla/5.0 (X11; Linux x86_64; rv:159.0) Gecko/20100101 Firefox/159.0` → `Mozilla/5.0 (X11; Linux x86_64; rv:162.0) Gecko/20100101 Firefox/162.0`
- accept-encoding: `gzip, deflate, br, zstd` → `gzip, deflate, br, zstd`

Lists the browser shuffles on every connection (the QUIC transport parameters, their shuffled versions) are compared as sets.

### Name, version, inheritance

- `capturesFrom`: (none) → `{"client-cert-ec":"firefox-159-linux","client-cert-ec-tls12":"firefox-159-linux","client-cert-rsa":"firefox-159-linux","client-cert-rsa-tls12":"firefox-159-linux","connections":"firefox-159-linux","cookies":"firefox-159-linux","cookies-edge":"firefox-159-linux","cookies-edge2":"firefox-159-linux","e…`
- `name`: `"firefox-159-linux"` → `"firefox-162-linux"`
- `version`: `"159"` → `"162"`

### From the new captures (cmd/refresh: tls base, http2 preface, headers, http1.headers)

- `tls.realEch.altSvcIgnored`: (none) → `true`

### Generated (hellogen: the hello's shape, tls.websocketH1, tls.quic, tls.helloRetry, tls.x25519Reuse, tls.trailingDotSni, tls.clientAuth, http2.openingRecords, http2.goawayReply, http1.uploadRecords; h3gen: quic, http3; kindsgen: kinds, context, variants, emptyBody, clientHints, urls, http3 headers and priorities)

- `http3.firstDataFrame`: `32238` → `32253`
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

Tests (`MIMICRY_PROFILES=firefox-162-linux go test -count=1 ./e2e/ ./cmd/hellogen/ ./cmd/h3gen/ ./cmd/kindsgen/ (harness), go test -count=1 ./profiles/ ./cmd/profilegen/ (library)`, 3m34s): passed. Output: `.refresh/ff162/firefox-linux/tests.log`.

realcheck: not run.

## To do by hand

- Review the changes above; a hand-written section copied from the previous profile is unverified until the e2e tests pass against its inherited or new captures.
- `profiles/evidence/`: add the profile's notes to `profiles.md` (its column, or whose column to read, with inherited rows marked as decision 0035 says), and an entry in `gaps.md` for any new gap pinned.
- Gap tables keyed by profile name (generators' `sampleGaps`, the e2e tests' gap maps) apply to inherited scenarios through `capturesFrom`; a scenario recaptured for this version needs its own entry if the oddity recurs.
