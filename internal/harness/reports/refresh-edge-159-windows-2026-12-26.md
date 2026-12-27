# Refresh of edge-159-windows, 2026-12-26

edge 159.0.4402.78 on the Windows PC, quick mode: refreshed in place. Made by `go run ./cmd/refresh` (run `20261226-181819-79370`).

Full detail is in `report-local.md` in the run's staging directory `20261226-181819-79370`.

## Captures

Every capture names edge-159-windows, and the browser's version was 159.0.4402.78 before and after the run.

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

Wall time of the capture run (launches, copies and checks included): 19m23s.

## Inherited scenarios

Checked against these profiles' captures, version tokens rewritten (`capturesFrom`, decision 0035):

- bodiless: edge-157-windows
- client-cert-ec: edge-157-windows
- client-cert-ec-tls12: edge-157-windows
- client-cert-rsa: edge-157-windows
- client-cert-rsa-tls12: edge-157-windows
- connections: edge-157-windows
- cookies: edge-157-windows
- cookies-edge: edge-157-windows
- cookies-edge2: edge-157-windows
- cors: edge-157-windows
- cors-edge: edge-157-windows
- cors-edge-cookies: edge-157-windows
- explicit-table: edge-157-windows
- h2-upload: edge-157-windows
- h3-blackhole: edge-157-windows
- h3-broken: edge-157-windows
- h3-download: edge-157-windows
- h3-early: edge-157-windows
- h3-resume-table: edge-157-windows
- h3-streams-blocked: edge-157-windows
- h3-too-early: edge-157-windows
- h3-v2: edge-157-windows
- h3-vn: edge-157-windows
- headers-order: edge-157-windows
- http1-upload: edge-157-windows
- huge-table: edge-157-windows
- large-settings: edge-157-windows
- nav-redirect-click: edge-157-windows
- nav-redirect-click-cookies: edge-157-windows
- nav-redirect-cs: edge-157-windows
- nav-redirect-cs-cookies: edge-157-windows
- nav-redirect-form: edge-157-windows
- nav-redirect-form-cookies: edge-157-windows
- nav-redirect-http: edge-157-windows
- nav-redirect-http-cookies: edge-157-windows
- nav-redirect-page: edge-157-windows
- nav-redirect-page-cookies: edge-157-windows
- nav-redirect-so: edge-157-windows
- nav-redirect-so-cookies: edge-157-windows
- nav-redirect-ss: edge-157-windows
- nav-redirect-ss-cookies: edge-157-windows
- proxy-auth: edge-157-windows
- proxy-connect: edge-157-windows
- proxy-https: edge-157-windows
- proxy-https-auth: edge-157-windows
- proxy-https-h1: edge-157-windows
- proxy-https-h1-auth: edge-157-windows
- proxy-plain: edge-157-windows
- proxy-plain-auth: edge-157-windows
- proxy-socks4: edge-157-windows
- proxy-socks5: edge-157-windows
- proxy-websocket: edge-157-windows
- proxy-websocket-auth: edge-157-windows
- proxy-websocket-socks5: edge-157-windows
- redirects2: edge-157-windows
- redirects2-cookies: edge-157-windows
- replay-github.com: edge-157-windows
- replay-nike.com: edge-157-windows
- replay-nytimes.com: edge-157-windows
- replay-ticketmaster.com: edge-157-windows
- replay-walmart.com: edge-157-windows
- replay-zillow.com: edge-157-windows
- resume: edge-157-windows
- resume-tls12: edge-157-windows
- set-cookie: edge-157-windows
- slow-idle: edge-157-windows
- small-limits: edge-157-windows
- urls: edge-157-windows

## Changes from edge-159-windows

Version strings and the navigation's accept-encoding, rewritten in the previous profile before comparing (`capture.NewRewriter`):

- user-agent: `Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/159.0.0.0 Safari/537.36 Edg/159.0.0.0` → `Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/159.0.0.0 Safari/537.36 Edg/159.0.0.0`
- sec-ch-ua: `"Microsoft Edge";v="159", "Not/A)Brand";v="8", "Chromium";v="159"` → `"Microsoft Edge";v="159", "Not/A)Brand";v="8", "Chromium";v="159"`
- accept-encoding: `gzip, deflate, br, zstd` → `gzip, deflate, br, zstd`

Lists the browser shuffles on every connection (the QUIC transport parameters, their shuffled versions) are compared as sets.

### Name, version, inheritance

No change.

### From the new captures (cmd/refresh: tls base, http2 preface, headers, http1.headers)

- `tls.realEch.inner.extensions[1].type`: `"0xfe0d"` → `"0x002b"`
- `tls.realEch.inner.extensions[1].versions`: (none) → `["GREASE","0x0304"]`
- `tls.realEch.inner.extensions[2].type`: `"0x002b"` → `"0xfe0d"`
- `tls.realEch.inner.extensions[2].versions`: `["GREASE","0x0304"]` → (none)

### Generated (hellogen: the hello's shape, tls.websocketH1, tls.quic, tls.helloRetry, tls.x25519Reuse, tls.trailingDotSni, tls.clientAuth, http2.openingRecords, http2.goawayReply, http1.uploadRecords; h3gen: quic, http3; kindsgen: kinds, context, variants, emptyBody, clientHints, urls, http3 headers and priorities)

- `quic.crypto.head.min`: `57` → `55`

### Hand-written, copied from the previous profile

No change.

## Verification

Tests: tests passed (4m31s).

realcheck: realcheck ran (1m22s): 5 endpoints compared, 191 fields (177 same, 14 random, 0 differ, 0 one side only), 21 protected sites.

## To do by hand

- Review the changes above; a hand-written section copied from the previous profile is unverified until the e2e tests pass against its inherited or new captures.
- `profiles/evidence/`: add the profile's notes to `profiles.md` (its column, or whose column to read, with inherited rows marked as decision 0035 says), and an entry in `gaps.md` for any new gap pinned.
