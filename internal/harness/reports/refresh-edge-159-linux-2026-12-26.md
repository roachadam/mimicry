# Refresh of edge-159-linux, 2026-12-26

edge 159.0.4402.72 on the Linux machine (WSL2 on the Windows PC), quick mode: refreshed in place. Made by `go run ./cmd/refresh` (run `20261226-181819-79370`).

Full detail is in `report-local.md` in the run's staging directory `20261226-181819-79370`.

## Captures

Every capture names edge-159-linux, and the browser's version was 159.0.4402.72 before and after the run.

| Scenario | Samples | Measured | Estimated |
|---|---|---|---|
| page | 3 | 31s | 57s |
| http1 | 1 | 10s | 19s |
| kinds | 1 | 7s | 31s |
| kinds-http1 | 1 | 7s | 31s |
| kinds-plain | 1 | 12s | 31s |
| websocket | 1 | 36s | 2m11s |
| websocket-h2 | 1 | 8s | 2m11s |
| h3-discovery | 3 | 2m47s | 3m48s |
| h3-page | 3 | 40s | 2m3s |
| hrr | 3 | 20s | 1m18s |
| ech | 3 | 21s | 1m33s |
| h3-discovery.local-roots | 3 | 2m46s | 3m48s |
| h3-page.local-roots | 3 | 39s | 2m3s |
| ech-h3.local-roots | 3 | 20s | 1m18s |
| client-hints.local-roots | 3 | 1m10s | 3m33s |
| total | | 11m0s | 26m35s |

Wall time of the capture run (launches, copies and checks included): 20m18s.

## Inherited scenarios

Checked against these profiles' captures, version tokens rewritten (`capturesFrom`, decision 0035):

- bodiless: edge-157-linux
- client-cert-ec: edge-157-linux
- client-cert-ec-tls12: edge-157-linux
- client-cert-rsa: edge-157-linux
- client-cert-rsa-tls12: edge-157-linux
- connections: edge-157-linux
- cookies: edge-157-linux
- cookies-edge: edge-157-linux
- cookies-edge2: edge-157-linux
- cors: edge-157-linux
- cors-edge: edge-157-linux
- cors-edge-cookies: edge-157-linux
- explicit-table: edge-157-linux
- h2-upload: edge-157-linux
- h3-blackhole: edge-157-linux
- h3-broken: edge-157-linux
- h3-download: edge-157-linux
- h3-early: edge-157-linux
- h3-resume-table: edge-157-linux
- h3-streams-blocked: edge-157-linux
- h3-too-early: edge-157-linux
- h3-v2: edge-157-linux
- h3-vn: edge-157-linux
- headers-order: edge-157-linux
- http1-upload: edge-157-linux
- huge-table: edge-157-linux
- large-settings: edge-157-linux
- nav-redirect-click: edge-157-linux
- nav-redirect-click-cookies: edge-157-linux
- nav-redirect-cs: edge-157-linux
- nav-redirect-cs-cookies: edge-157-linux
- nav-redirect-form: edge-157-linux
- nav-redirect-form-cookies: edge-157-linux
- nav-redirect-http: edge-157-linux
- nav-redirect-http-cookies: edge-157-linux
- nav-redirect-page: edge-157-linux
- nav-redirect-page-cookies: edge-157-linux
- nav-redirect-so: edge-157-linux
- nav-redirect-so-cookies: edge-157-linux
- nav-redirect-ss: edge-157-linux
- nav-redirect-ss-cookies: edge-157-linux
- proxy-auth: edge-157-linux
- proxy-connect: edge-157-linux
- proxy-https: edge-157-linux
- proxy-https-auth: edge-157-linux
- proxy-https-h1: edge-157-linux
- proxy-https-h1-auth: edge-157-linux
- proxy-plain: edge-157-linux
- proxy-plain-auth: edge-157-linux
- proxy-socks4: edge-157-linux
- proxy-socks5: edge-157-linux
- proxy-websocket: edge-157-linux
- proxy-websocket-auth: edge-157-linux
- proxy-websocket-socks5: edge-157-linux
- redirects2: edge-157-linux
- redirects2-cookies: edge-157-linux
- replay-github.com: edge-157-linux
- replay-nike.com: edge-157-linux
- replay-nytimes.com: edge-157-linux
- replay-ticketmaster.com: edge-157-linux
- replay-walmart.com: edge-157-linux
- replay-zillow.com: edge-157-linux
- resume: edge-157-linux
- resume-tls12: edge-157-linux
- set-cookie: edge-157-linux
- slow-idle: edge-157-linux
- small-limits: edge-157-linux
- urls: edge-157-linux

## Changes from edge-159-linux

Version strings and the navigation's accept-encoding, rewritten in the previous profile before comparing (`capture.NewRewriter`):

- user-agent: `Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/159.0.0.0 Safari/537.36 Edg/159.0.0.0` → `Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/159.0.0.0 Safari/537.36 Edg/159.0.0.0`
- sec-ch-ua: `"Microsoft Edge";v="159", "Not/A)Brand";v="8", "Chromium";v="159"` → `"Microsoft Edge";v="159", "Not/A)Brand";v="8", "Chromium";v="159"`
- accept-encoding: `gzip, deflate, br, zstd` → `gzip, deflate, br, zstd`

Lists the browser shuffles on every connection (the QUIC transport parameters, their shuffled versions) are compared as sets.

### Name, version, inheritance

No change.

### From the new captures (cmd/refresh: tls base, http2 preface, headers, http1.headers)

- `tls.realEch.inner.extensions[1].type`: `"0x002b"` → `"0xfe0d"`
- `tls.realEch.inner.extensions[1].versions`: `["GREASE","0x0304"]` → (none)
- `tls.realEch.inner.extensions[2].type`: `"0xfe0d"` → `"0x002b"`
- `tls.realEch.inner.extensions[2].versions`: (none) → `["GREASE","0x0304"]`

### Generated (hellogen: the hello's shape, tls.websocketH1, tls.quic, tls.helloRetry, tls.x25519Reuse, tls.trailingDotSni, tls.clientAuth, http2.openingRecords, http2.goawayReply, http1.uploadRecords; h3gen: quic, http3; kindsgen: kinds, context, variants, emptyBody, clientHints, urls, http3 headers and priorities)

- `quic.crypto.head.min`: `56` → `55`

### Hand-written, copied from the previous profile

No change.

## Verification

Tests: tests passed (4m55s).

realcheck: realcheck ran (1m25s): 5 endpoints compared, 191 fields (177 same, 14 random, 0 differ, 0 one side only), 21 protected sites.

## To do by hand

- Review the changes above; a hand-written section copied from the previous profile is unverified until the e2e tests pass against its inherited or new captures.
- `profiles/evidence/`: add the profile's notes to `profiles.md` (its column, or whose column to read, with inherited rows marked as decision 0035 says), and an entry in `gaps.md` for any new gap pinned.
