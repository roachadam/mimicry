# Refresh of brave-159-windows, 2026-12-26

brave 159.1.101.68 on the Windows PC, quick mode: refreshed in place. Made by `go run ./cmd/refresh` (run `20261226-181819-79370`).

Full detail is in `report-local.md` in the run's staging directory `20261226-181819-79370`.

## Captures

Every capture names brave-159-windows, and the browser's version was 159.1.101.68 before and after the run.

| Scenario | Samples | Measured | Estimated |
|---|---|---|---|
| page | 3 | 28s | 57s |
| http1 | 1 | 9s | 19s |
| kinds | 1 | 10s | 31s |
| kinds-http1 | 1 | 17s | 31s |
| kinds-plain | 1 | 10s | 31s |
| websocket | 1 | 42s | 2m11s |
| websocket-h2 | 1 | 9s | 2m11s |
| h3-discovery | 3 | 2m54s | 3m48s |
| h3-page | 3 | 48s | 2m3s |
| hrr | 3 | 25s | 1m18s |
| ech | 3 | 22s | 1m33s |
| h3-discovery.local-roots | 3 | 2m52s | 3m48s |
| h3-page.local-roots | 3 | 46s | 2m3s |
| ech-h3.local-roots | 3 | 21s | 1m18s |
| client-hints.local-roots | 3 | 1m15s | 3m33s |
| total | | 11m53s | 26m35s |

Wall time of the capture run (launches, copies and checks included): 21m33s.

## Inherited scenarios

Checked against these profiles' captures, version tokens rewritten (`capturesFrom`, decision 0035):

- bodiless: brave-157-windows
- client-cert-ec: brave-157-windows
- client-cert-ec-tls12: brave-157-windows
- client-cert-rsa: brave-157-windows
- client-cert-rsa-tls12: brave-157-windows
- connections: brave-157-windows
- cookies: brave-157-windows
- cookies-edge: brave-157-windows
- cookies-edge2: brave-157-windows
- cors: brave-157-windows
- cors-edge: brave-157-windows
- cors-edge-cookies: brave-157-windows
- explicit-table: brave-157-windows
- h2-upload: brave-157-windows
- h3-blackhole: brave-157-windows
- h3-broken: brave-157-windows
- h3-download: brave-157-windows
- h3-early: brave-157-windows
- h3-resume-table: brave-157-windows
- h3-streams-blocked: brave-157-windows
- h3-too-early: brave-157-windows
- h3-v2: brave-157-windows
- h3-vn: brave-157-windows
- headers-order: brave-157-windows
- http1-upload: brave-157-windows
- huge-table: brave-157-windows
- large-settings: brave-157-windows
- nav-redirect-click: brave-157-windows
- nav-redirect-click-cookies: brave-157-windows
- nav-redirect-cs: brave-157-windows
- nav-redirect-cs-cookies: brave-157-windows
- nav-redirect-form: brave-157-windows
- nav-redirect-form-cookies: brave-157-windows
- nav-redirect-http: brave-157-windows
- nav-redirect-http-cookies: brave-157-windows
- nav-redirect-page: brave-157-windows
- nav-redirect-page-cookies: brave-157-windows
- nav-redirect-so: brave-157-windows
- nav-redirect-so-cookies: brave-157-windows
- nav-redirect-ss: brave-157-windows
- nav-redirect-ss-cookies: brave-157-windows
- proxy-auth: brave-157-windows
- proxy-connect: brave-157-windows
- proxy-https: brave-157-windows
- proxy-https-auth: brave-157-windows
- proxy-https-h1: brave-157-windows
- proxy-https-h1-auth: brave-157-windows
- proxy-plain: brave-157-windows
- proxy-plain-auth: brave-157-windows
- proxy-socks4: brave-157-windows
- proxy-socks5: brave-157-windows
- proxy-websocket: brave-157-windows
- proxy-websocket-auth: brave-157-windows
- proxy-websocket-socks5: brave-157-windows
- redirects2: brave-157-windows
- redirects2-cookies: brave-157-windows
- replay-github.com: brave-157-windows
- replay-nike.com: brave-157-windows
- replay-nytimes.com: brave-157-windows
- replay-ticketmaster.com: brave-157-windows
- replay-walmart.com: brave-157-windows
- replay-zillow.com: brave-157-windows
- resume: brave-157-windows
- resume-tls12: brave-157-windows
- set-cookie: brave-157-windows
- slow-idle: brave-157-windows
- small-limits: brave-157-windows
- urls: brave-157-windows

## Changes from brave-159-windows

Version strings and the navigation's accept-encoding, rewritten in the previous profile before comparing (`capture.NewRewriter`):

- user-agent: `Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/159.0.0.0 Safari/537.36` → `Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/159.0.0.0 Safari/537.36`
- sec-ch-ua: `"Brave";v="159", "Not/A)Brand";v="8", "Chromium";v="159"` → `"Brave";v="159", "Not/A)Brand";v="8", "Chromium";v="159"`
- accept-encoding: `gzip, deflate, br, zstd` → `gzip, deflate, br, zstd`

Lists the browser shuffles on every connection (the QUIC transport parameters, their shuffled versions) are compared as sets.

### Name, version, inheritance

No change.

### From the new captures (cmd/refresh: tls base, http2 preface, headers, http1.headers)

No change.

### Generated (hellogen: the hello's shape, tls.websocketH1, tls.quic, tls.helloRetry, tls.x25519Reuse, tls.trailingDotSni, tls.clientAuth, http2.openingRecords, http2.goawayReply, http1.uploadRecords; h3gen: quic, http3; kindsgen: kinds, context, variants, emptyBody, clientHints, urls, http3 headers and priorities)

- `quic.crypto.head.max`: `85` → `84`

### Hand-written, copied from the previous profile

No change.

## Verification

Tests: tests failed (5m15s); failing tests: TestClientHintsMatchesBrowser; output is in the run's local log.

realcheck: realcheck ran (1m22s): 5 endpoints compared, 214 fields (177 same, 13 random, 5 differ, 19 one side only), 21 protected sites.

## To do by hand

- Review the changes above; a hand-written section copied from the previous profile is unverified until the e2e tests pass against its inherited or new captures.
- `profiles/evidence/`: add the profile's notes to `profiles.md` (its column, or whose column to read, with inherited rows marked as decision 0035 says), and an entry in `gaps.md` for any new gap pinned.
