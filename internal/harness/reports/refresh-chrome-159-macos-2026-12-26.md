# Refresh of chrome-159-macos, 2026-12-26

chrome 159.0.8154.113 on the second Mac, quick mode: refreshed in place. Made by `go run ./cmd/refresh` (run `20261226-171119-69838`).

Full detail is in `report-local.md` in the run's staging directory `20261226-171119-69838`.

## Captures

Every capture names chrome-159-macos, and the browser's version was 159.0.8154.113 before and after the run.

| Scenario | Samples | Measured | Estimated |
|---|---|---|---|
| page | 3 | 16s | 57s |
| http1 | 1 | 5s | 19s |
| kinds | 1 | 7s | 31s |
| kinds-http1 | 1 | 7s | 31s |
| kinds-plain | 1 | 7s | 31s |
| websocket | 1 | 35s | 2m11s |
| websocket-h2 | 1 | 7s | 2m11s |
| h3-discovery | 3 | 2m46s | 3m48s |
| h3-page | 3 | 40s | 2m3s |
| hrr | 3 | 20s | 1m18s |
| ech | 3 | 21s | 1m33s |
| h3-discovery.local-roots | 3 | 2m46s | 3m48s |
| h3-page.local-roots | 3 | 40s | 2m3s |
| ech-h3.local-roots | 3 | 20s | 1m18s |
| client-hints.local-roots | 3 | 1m11s | 3m33s |
| total | | 10m34s | 26m35s |

Wall time of the capture run (launches, copies and checks included): 10m58s.

## Inherited scenarios

Checked against these profiles' captures, version tokens rewritten (`capturesFrom`, decision 0035):

- bodiless: chrome-156-macos
- client-cert-ec: chrome-156-macos
- client-cert-ec-tls12: chrome-156-macos
- client-cert-rsa: chrome-156-macos
- client-cert-rsa-tls12: chrome-156-macos
- connections: chrome-155-macos
- cookies: chrome-155-macos
- cookies-edge: chrome-155-macos
- cookies-edge2: chrome-155-macos
- cors: chrome-155-macos
- cors-edge: chrome-155-macos
- cors-edge-cookies: chrome-156-macos
- explicit-table: chrome-155-macos
- h2-upload: chrome-156-macos
- h3-blackhole: chrome-155-macos
- h3-broken: chrome-155-macos
- h3-download: chrome-155-macos
- h3-early: chrome-155-macos
- h3-resume-table: chrome-156-macos
- h3-streams-blocked: chrome-156-macos
- h3-too-early: chrome-155-macos
- h3-v2: chrome-155-macos
- h3-vn: chrome-155-macos
- headers-order: chrome-155-macos
- http1-upload: chrome-156-macos
- huge-table: chrome-155-macos
- large-settings: chrome-155-macos
- nav-redirect-click: chrome-155-macos
- nav-redirect-click-cookies: chrome-156-macos
- nav-redirect-cs: chrome-155-macos
- nav-redirect-cs-cookies: chrome-156-macos
- nav-redirect-form: chrome-155-macos
- nav-redirect-form-cookies: chrome-156-macos
- nav-redirect-http: chrome-155-macos
- nav-redirect-http-cookies: chrome-156-macos
- nav-redirect-page: chrome-155-macos
- nav-redirect-page-cookies: chrome-156-macos
- nav-redirect-so: chrome-155-macos
- nav-redirect-so-cookies: chrome-156-macos
- nav-redirect-ss: chrome-155-macos
- nav-redirect-ss-cookies: chrome-156-macos
- proxy-auth: chrome-155-macos
- proxy-connect: chrome-155-macos
- proxy-https: chrome-156-macos
- proxy-https-auth: chrome-156-macos
- proxy-https-h1: chrome-156-macos
- proxy-https-h1-auth: chrome-156-macos
- proxy-plain: chrome-155-macos
- proxy-plain-auth: chrome-155-macos
- proxy-socks4: chrome-157-macos
- proxy-socks5: chrome-155-macos
- proxy-websocket: chrome-155-macos
- proxy-websocket-auth: chrome-155-macos
- proxy-websocket-socks5: chrome-155-macos
- redirects2: chrome-155-macos
- redirects2-cookies: chrome-156-macos
- replay-github.com: chrome-155-macos
- replay-nike.com: chrome-155-macos
- replay-nytimes.com: chrome-155-macos
- replay-ticketmaster.com: chrome-155-macos
- replay-walmart.com: chrome-155-macos
- replay-zillow.com: chrome-155-macos
- resume: chrome-156-macos
- resume-tls12: chrome-155-macos
- set-cookie: chrome-155-macos
- slow-idle: chrome-155-macos
- small-limits: chrome-155-macos
- urls: chrome-156-macos

## Changes from chrome-159-macos

Version strings and the navigation's accept-encoding, rewritten in the previous profile before comparing (`capture.NewRewriter`):

- user-agent: `Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/159.0.0.0 Safari/537.36` → `Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/159.0.0.0 Safari/537.36`
- sec-ch-ua: `"Google Chrome";v="159", "Not/A)Brand";v="8", "Chromium";v="159"` → `"Google Chrome";v="159", "Not/A)Brand";v="8", "Chromium";v="159"`
- accept-encoding: `gzip, deflate, br, zstd` → `gzip, deflate, br, zstd`

Lists the browser shuffles on every connection (the QUIC transport parameters, their shuffled versions) are compared as sets.

### Name, version, inheritance

No change.

### From the new captures (cmd/refresh: tls base, http2 preface, headers, http1.headers)

- `tls.realEch.inner.extensions[1].type`: `"0xfe0d"` → `"0x0000"`
- `tls.realEch.inner.extensions[2].type`: `"0x0000"` → `"0xfe0d"`

### Generated (hellogen: the hello's shape, tls.websocketH1, tls.quic, tls.helloRetry, tls.x25519Reuse, tls.trailingDotSni, tls.clientAuth, http2.openingRecords, http2.goawayReply, http1.uploadRecords; h3gen: quic, http3; kindsgen: kinds, context, variants, emptyBody, clientHints, urls, http3 headers and priorities)

- `clientHints.fullVersion`: `"159.0.8154.59"` → `"159.0.8154.113"`
- `clientHints.machine.platformVersion`: `"27.2.1"` → `"27.3.1"`
- `quic.crypto.head.max`: `85` → `86`

### Hand-written, copied from the previous profile

No change.

## Verification

Tests: not run.

realcheck: not run.

## To do by hand

- Review the changes above; a hand-written section copied from the previous profile is unverified until the e2e tests pass against its inherited or new captures.
- `profiles/evidence/`: add the profile's notes to `profiles.md` (its column, or whose column to read, with inherited rows marked as decision 0035 says), and an entry in `gaps.md` for any new gap pinned.
