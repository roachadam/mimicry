# Refresh of firefox-162-windows, 2026-12-26

firefox 162.0.2 on the Windows PC, quick mode: refreshed in place. Made by `go run ./cmd/refresh` (run `20261226-181819-79370`).

Full detail is in `report-local.md` in the run's staging directory `20261226-181819-79370`.

## Captures

Every capture names firefox-162-windows, and the browser's version was 162.0.2 before and after the run.

| Scenario | Samples | Measured | Estimated |
|---|---|---|---|
| page | 3 | 7s | 42s |
| http1 | 1 | 2s | 14s |
| kinds | 1 | 4s | 26s |
| kinds-http1 | 1 | 4s | 26s |
| kinds-plain | 1 | 4s | 26s |
| websocket | 1 | 4s | 2m6s |
| websocket-h2 | 1 | 5s | 2m6s |
| h3-discovery | 3 | 2m37s | 3m33s |
| h3-page | 3 | 30s | 1m48s |
| hrr | 3 | 11s | 1m3s |
| ech | 3 | 11s | 1m18s |
| h3-discovery.local-roots | 3 | 2m36s | 3m33s |
| h3-page.local-roots | 3 | 30s | 1m48s |
| ech-h3.local-roots | 3 | 9s | 1m3s |
| client-hints.local-roots | 3 | 1m0s | 3m18s |
| total | | 8m22s | 23m50s |

Wall time of the capture run (launches, copies and checks included): 16m22s.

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
- explicit-table: firefox-158-windows
- h2-upload: firefox-158-windows
- h3-blackhole: firefox-158-windows
- h3-broken: firefox-158-windows
- h3-download: firefox-158-windows
- h3-early: firefox-158-windows
- h3-resume-table: firefox-159-windows
- h3-streams-blocked: firefox-158-windows
- h3-too-early: firefox-158-windows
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
- proxy-plain-auth: firefox-158-windows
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

## Changes from firefox-162-windows

Version strings and the navigation's accept-encoding, rewritten in the previous profile before comparing (`capture.NewRewriter`):

- user-agent: `Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:162.0) Gecko/20100101 Firefox/162.0` → `Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:162.0) Gecko/20100101 Firefox/162.0`
- accept-encoding: `gzip, deflate, br, zstd` → `gzip, deflate, br, zstd`

Lists the browser shuffles on every connection (the QUIC transport parameters, their shuffled versions) are compared as sets.

### Name, version, inheritance

No change.

### From the new captures (cmd/refresh: tls base, http2 preface, headers, http1.headers)

No change.

### Generated (hellogen: the hello's shape, tls.websocketH1, tls.quic, tls.helloRetry, tls.x25519Reuse, tls.trailingDotSni, tls.clientAuth, http2.openingRecords, http2.goawayReply, http1.uploadRecords; h3gen: quic, http3; kindsgen: kinds, context, variants, emptyBody, clientHints, urls, http3 headers and priorities)

No change.

### Hand-written, copied from the previous profile

No change.

## Verification

Tests: tests failed (4m42s); failing tests: TestHTTP3MatchesBrowser; output is in the run's local log.

realcheck: realcheck ran (1m16s): 5 endpoints compared, 186 fields (178 same, 7 random, 0 differ, 1 one side only), 21 protected sites.

## To do by hand

- Review the changes above; a hand-written section copied from the previous profile is unverified until the e2e tests pass against its inherited or new captures.
- `profiles/evidence/`: add the profile's notes to `profiles.md` (its column, or whose column to read, with inherited rows marked as decision 0035 says), and an entry in `gaps.md` for any new gap pinned.
