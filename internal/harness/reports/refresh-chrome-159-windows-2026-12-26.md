# Refresh of chrome-159-windows, 2026-12-26

chrome 159.0.8154.113 on the Windows PC, quick mode: refreshed in place. Made by `go run ./cmd/refresh` (run `20261226-181819-79370`).

Full detail is in `report-local.md` in the run's staging directory `20261226-181819-79370`.

## Captures

Every capture names chrome-159-windows, and the browser's version was 159.0.8154.113 before and after the run.

| Scenario | Samples | Measured | Estimated |
|---|---|---|---|
| page | 3 | 19s | 57s |
| http1 | 1 | 6s | 19s |
| kinds | 1 | 7s | 31s |
| kinds-http1 | 1 | 7s | 31s |
| kinds-plain | 1 | 7s | 31s |
| websocket | 1 | 36s | 2m11s |
| websocket-h2 | 1 | 8s | 2m11s |
| h3-discovery | 3 | 2m48s | 3m48s |
| h3-page | 3 | 42s | 2m3s |
| hrr | 3 | 22s | 1m18s |
| ech | 3 | 22s | 1m33s |
| h3-discovery.local-roots | 3 | 2m47s | 3m48s |
| h3-page.local-roots | 3 | 41s | 2m3s |
| ech-h3.local-roots | 3 | 21s | 1m18s |
| client-hints.local-roots | 3 | 1m12s | 3m33s |
| total | | 10m52s | 26m35s |

Wall time of the capture run (launches, copies and checks included): 19m53s.

## Inherited scenarios

Checked against these profiles' captures, version tokens rewritten (`capturesFrom`, decision 0035):

- client-cert-ec: chrome-156-windows
- client-cert-ec-tls12: chrome-156-windows
- client-cert-rsa: chrome-156-windows
- client-cert-rsa-tls12: chrome-156-windows
- connections: chrome-156-windows
- cookies: chrome-156-windows
- cookies-edge: chrome-156-windows
- cookies-edge2: chrome-156-windows
- cors: chrome-156-windows
- cors-edge: chrome-156-windows
- cors-edge-cookies: chrome-156-windows
- explicit-table: chrome-156-windows
- h2-upload: chrome-156-windows
- h3-blackhole: chrome-156-windows
- h3-broken: chrome-156-windows
- h3-download: chrome-156-windows
- h3-early: chrome-156-windows
- h3-resume-table: chrome-156-windows
- h3-too-early: chrome-156-windows
- h3-v2: chrome-156-windows
- h3-vn: chrome-156-windows
- headers-order: chrome-156-windows
- http1-upload: chrome-156-windows
- huge-table: chrome-156-windows
- large-settings: chrome-156-windows
- nav-redirect-click: chrome-156-windows
- nav-redirect-click-cookies: chrome-156-windows
- nav-redirect-cs: chrome-156-windows
- nav-redirect-cs-cookies: chrome-156-windows
- nav-redirect-form: chrome-156-windows
- nav-redirect-form-cookies: chrome-156-windows
- nav-redirect-http: chrome-156-windows
- nav-redirect-http-cookies: chrome-156-windows
- nav-redirect-page: chrome-156-windows
- nav-redirect-page-cookies: chrome-156-windows
- nav-redirect-so: chrome-156-windows
- nav-redirect-so-cookies: chrome-156-windows
- nav-redirect-ss: chrome-156-windows
- nav-redirect-ss-cookies: chrome-156-windows
- proxy-auth: chrome-156-windows
- proxy-connect: chrome-156-windows
- proxy-https: chrome-156-windows
- proxy-https-auth: chrome-156-windows
- proxy-https-h1: chrome-156-windows
- proxy-https-h1-auth: chrome-156-windows
- proxy-plain: chrome-156-windows
- proxy-plain-auth: chrome-156-windows
- proxy-socks4: chrome-156-windows
- proxy-socks5: chrome-156-windows
- proxy-websocket: chrome-156-windows
- proxy-websocket-auth: chrome-156-windows
- proxy-websocket-socks5: chrome-156-windows
- redirects2: chrome-156-windows
- redirects2-cookies: chrome-156-windows
- replay-github.com: chrome-156-windows
- replay-nike.com: chrome-156-windows
- replay-nytimes.com: chrome-156-windows
- replay-ticketmaster.com: chrome-156-windows
- replay-walmart.com: chrome-156-windows
- replay-zillow.com: chrome-156-windows
- resume: chrome-156-windows
- resume-tls12: chrome-156-windows
- set-cookie: chrome-156-windows
- slow-idle: chrome-156-windows
- small-limits: chrome-156-windows
- urls: chrome-156-windows

## Changes from chrome-159-windows

Version strings and the navigation's accept-encoding, rewritten in the previous profile before comparing (`capture.NewRewriter`):

- user-agent: `Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/159.0.0.0 Safari/537.36` → `Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/159.0.0.0 Safari/537.36`
- sec-ch-ua: `"Google Chrome";v="159", "Not/A)Brand";v="8", "Chromium";v="159"` → `"Google Chrome";v="159", "Not/A)Brand";v="8", "Chromium";v="159"`
- accept-encoding: `gzip, deflate, br, zstd` → `gzip, deflate, br, zstd`

Lists the browser shuffles on every connection (the QUIC transport parameters, their shuffled versions) are compared as sets.

### Name, version, inheritance

No change.

### From the new captures (cmd/refresh: tls base, http2 preface, headers, http1.headers)

- `tls.realEch.inner.extensions[0].type`: `"0x0000"` → `"0x002b"`
- `tls.realEch.inner.extensions[0].versions`: (none) → `["GREASE","0x0304"]`
- `tls.realEch.inner.extensions[1].type`: `"0xfe0d"` → `"0x0000"`
- `tls.realEch.inner.extensions[2].type`: `"0x002b"` → `"0xfe0d"`
- `tls.realEch.inner.extensions[2].versions`: `["GREASE","0x0304"]` → (none)

### Generated (hellogen: the hello's shape, tls.websocketH1, tls.quic, tls.helloRetry, tls.x25519Reuse, tls.trailingDotSni, tls.clientAuth, http2.openingRecords, http2.goawayReply, http1.uploadRecords; h3gen: quic, http3; kindsgen: kinds, context, variants, emptyBody, clientHints, urls, http3 headers and priorities)

- `quic.crypto.addedFrames.min`: `2` → `1`
- `quic.crypto.head.min`: `55` → `56`

### Hand-written, copied from the previous profile

No change.

## Verification

Tests: tests passed (4m34s).

realcheck: realcheck ran (1m22s): 5 endpoints compared, 194 fields (179 same, 14 random, 1 differ, 0 one side only), 21 protected sites.

## To do by hand

- Review the changes above; a hand-written section copied from the previous profile is unverified until the e2e tests pass against its inherited or new captures.
- `profiles/evidence/`: add the profile's notes to `profiles.md` (its column, or whose column to read, with inherited rows marked as decision 0035 says), and an entry in `gaps.md` for any new gap pinned.
