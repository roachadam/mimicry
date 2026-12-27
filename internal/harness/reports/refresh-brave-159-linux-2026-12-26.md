# Refresh of brave-159-linux, 2026-12-26

brave 159.1.101.68 on the Linux machine (WSL2 on the Windows PC), quick mode: refreshed in place. Made by `go run ./cmd/refresh` (run `20261226-181819-79370`).

Full detail is in `report-local.md` in the run's staging directory `20261226-181819-79370`.

## Captures

Every capture names brave-159-linux, and the browser's version was 159.1.101.68 before and after the run.

| Scenario | Samples | Measured | Estimated |
|---|---|---|---|
| page | 3 | 22s | 57s |
| http1 | 1 | 7s | 19s |
| kinds | 1 | 8s | 31s |
| kinds-http1 | 1 | 8s | 31s |
| kinds-plain | 1 | 9s | 31s |
| websocket | 1 | 38s | 2m11s |
| websocket-h2 | 1 | 9s | 2m11s |
| h3-discovery | 3 | 2m52s | 3m48s |
| h3-page | 3 | 43s | 2m3s |
| hrr | 3 | 24s | 1m18s |
| ech | 3 | 21s | 1m33s |
| h3-discovery.local-roots | 3 | 2m49s | 3m48s |
| h3-page.local-roots | 3 | 43s | 2m3s |
| ech-h3.local-roots | 3 | 20s | 1m18s |
| client-hints.local-roots | 3 | 1m14s | 3m33s |
| total | | 11m14s | 26m35s |

Wall time of the capture run (launches, copies and checks included): 20m51s.

## Inherited scenarios

Checked against these profiles' captures, version tokens rewritten (`capturesFrom`, decision 0035):

- bodiless: brave-157-linux
- client-cert-ec: brave-157-linux
- client-cert-ec-tls12: brave-157-linux
- client-cert-rsa: brave-157-linux
- client-cert-rsa-tls12: brave-157-linux
- connections: brave-157-linux
- cookies: brave-157-linux
- cookies-edge: brave-157-linux
- cookies-edge2: brave-157-linux
- cors: brave-157-linux
- cors-edge: brave-157-linux
- cors-edge-cookies: brave-157-linux
- explicit-table: brave-157-linux
- h2-upload: brave-157-linux
- h3-blackhole: brave-157-linux
- h3-broken: brave-157-linux
- h3-download: brave-157-linux
- h3-early: brave-157-linux
- h3-resume-table: brave-157-linux
- h3-streams-blocked: brave-157-linux
- h3-too-early: brave-157-linux
- h3-v2: brave-157-linux
- h3-vn: brave-157-linux
- headers-order: brave-157-linux
- http1-upload: brave-157-linux
- huge-table: brave-157-linux
- large-settings: brave-157-linux
- nav-redirect-click: brave-157-linux
- nav-redirect-click-cookies: brave-157-linux
- nav-redirect-cs: brave-157-linux
- nav-redirect-cs-cookies: brave-157-linux
- nav-redirect-form: brave-157-linux
- nav-redirect-form-cookies: brave-157-linux
- nav-redirect-http: brave-157-linux
- nav-redirect-http-cookies: brave-157-linux
- nav-redirect-page: brave-157-linux
- nav-redirect-page-cookies: brave-157-linux
- nav-redirect-so: brave-157-linux
- nav-redirect-so-cookies: brave-157-linux
- nav-redirect-ss: brave-157-linux
- nav-redirect-ss-cookies: brave-157-linux
- proxy-auth: brave-157-linux
- proxy-connect: brave-157-linux
- proxy-https: brave-157-linux
- proxy-https-auth: brave-157-linux
- proxy-https-h1: brave-157-linux
- proxy-https-h1-auth: brave-157-linux
- proxy-plain: brave-157-linux
- proxy-plain-auth: brave-157-linux
- proxy-socks4: brave-157-linux
- proxy-socks5: brave-157-linux
- proxy-websocket: brave-157-linux
- proxy-websocket-auth: brave-157-linux
- proxy-websocket-socks5: brave-157-linux
- redirects2: brave-157-linux
- redirects2-cookies: brave-157-linux
- replay-github.com: brave-157-linux
- replay-nike.com: brave-157-linux
- replay-nytimes.com: brave-157-linux
- replay-ticketmaster.com: brave-157-linux
- replay-walmart.com: brave-157-linux
- replay-zillow.com: brave-157-linux
- resume: brave-157-linux
- resume-tls12: brave-157-linux
- set-cookie: brave-157-linux
- slow-idle: brave-157-linux
- small-limits: brave-157-linux
- urls: brave-157-linux

## Changes from brave-159-linux

Version strings and the navigation's accept-encoding, rewritten in the previous profile before comparing (`capture.NewRewriter`):

- user-agent: `Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/159.0.0.0 Safari/537.36` → `Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/159.0.0.0 Safari/537.36`
- sec-ch-ua: `"Brave";v="159", "Not/A)Brand";v="8", "Chromium";v="159"` → `"Brave";v="159", "Not/A)Brand";v="8", "Chromium";v="159"`
- accept-encoding: `gzip, deflate, br, zstd` → `gzip, deflate, br, zstd`

Lists the browser shuffles on every connection (the QUIC transport parameters, their shuffled versions) are compared as sets.

### Name, version, inheritance

No change.

### From the new captures (cmd/refresh: tls base, http2 preface, headers, http1.headers)

- `tls.realEch.inner.extensions[0].type`: `"0xfe0d"` → `"0x002b"`
- `tls.realEch.inner.extensions[0].versions`: (none) → `["GREASE","0x0304"]`
- `tls.realEch.inner.extensions[1].type`: `"0x0000"` → `"0xfe0d"`
- `tls.realEch.inner.extensions[2].type`: `"0x002b"` → `"0x0000"`
- `tls.realEch.inner.extensions[2].versions`: `["GREASE","0x0304"]` → (none)

### Generated (hellogen: the hello's shape, tls.websocketH1, tls.quic, tls.helloRetry, tls.x25519Reuse, tls.trailingDotSni, tls.clientAuth, http2.openingRecords, http2.goawayReply, http1.uploadRecords; h3gen: quic, http3; kindsgen: kinds, context, variants, emptyBody, clientHints, urls, http3 headers and priorities)

- `quic.crypto.head.max`: `85` → `86`
- `quic.crypto.head.min`: `55` → `56`

### Hand-written, copied from the previous profile

No change.

## Verification

Tests: tests passed (4m56s).

realcheck: realcheck ran (1m22s): 5 endpoints compared, 214 fields (179 same, 14 random, 2 differ, 19 one side only), 21 protected sites.

## To do by hand

- Review the changes above; a hand-written section copied from the previous profile is unverified until the e2e tests pass against its inherited or new captures.
- `profiles/evidence/`: add the profile's notes to `profiles.md` (its column, or whose column to read, with inherited rows marked as decision 0035 says), and an entry in `gaps.md` for any new gap pinned.
