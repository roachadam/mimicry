# Refresh of chrome-159-linux, 2026-12-26

chrome 159.0.8154.112 on the Linux machine (WSL2 on the Windows PC), quick mode: refreshed in place. Made by `go run ./cmd/refresh` (run `20261226-181819-79370`).

Full detail is in `report-local.md` in the run's staging directory `20261226-181819-79370`.

## Captures

Every capture names chrome-159-linux, and the browser's version was 159.0.8154.112 before and after the run.

| Scenario | Samples | Measured | Estimated |
|---|---|---|---|
| page | 3 | 16s | 57s |
| http1 | 1 | 5s | 19s |
| kinds | 1 | 7s | 31s |
| kinds-http1 | 1 | 7s | 31s |
| kinds-plain | 1 | 6s | 31s |
| websocket | 1 | 35s | 2m11s |
| websocket-h2 | 1 | 8s | 2m11s |
| h3-discovery | 3 | 2m46s | 3m48s |
| h3-page | 3 | 40s | 2m3s |
| hrr | 3 | 20s | 1m18s |
| ech | 3 | 21s | 1m33s |
| h3-discovery.local-roots | 3 | 2m45s | 3m48s |
| h3-page.local-roots | 3 | 39s | 2m3s |
| ech-h3.local-roots | 3 | 20s | 1m18s |
| client-hints.local-roots | 3 | 1m9s | 3m33s |
| total | | 10m32s | 26m35s |

Wall time of the capture run (launches, copies and checks included): 18m41s.

## Inherited scenarios

Checked against these profiles' captures, version tokens rewritten (`capturesFrom`, decision 0035):

- bodiless: chrome-157-linux
- client-cert-ec: chrome-157-linux
- client-cert-ec-tls12: chrome-157-linux
- client-cert-rsa: chrome-157-linux
- client-cert-rsa-tls12: chrome-157-linux
- connections: chrome-157-linux
- cookies: chrome-157-linux
- cookies-edge: chrome-157-linux
- cookies-edge2: chrome-157-linux
- cors: chrome-157-linux
- cors-edge: chrome-157-linux
- cors-edge-cookies: chrome-157-linux
- explicit-table: chrome-157-linux
- h2-upload: chrome-157-linux
- h3-blackhole: chrome-157-linux
- h3-broken: chrome-157-linux
- h3-download: chrome-157-linux
- h3-early: chrome-157-linux
- h3-resume-table: chrome-157-linux
- h3-streams-blocked: chrome-157-linux
- h3-too-early: chrome-157-linux
- h3-v2: chrome-157-linux
- h3-vn: chrome-157-linux
- headers-order: chrome-157-linux
- http1-upload: chrome-157-linux
- huge-table: chrome-157-linux
- large-settings: chrome-157-linux
- nav-redirect-click: chrome-157-linux
- nav-redirect-click-cookies: chrome-157-linux
- nav-redirect-cs: chrome-157-linux
- nav-redirect-cs-cookies: chrome-157-linux
- nav-redirect-form: chrome-157-linux
- nav-redirect-form-cookies: chrome-157-linux
- nav-redirect-http: chrome-157-linux
- nav-redirect-http-cookies: chrome-157-linux
- nav-redirect-page: chrome-157-linux
- nav-redirect-page-cookies: chrome-157-linux
- nav-redirect-so: chrome-157-linux
- nav-redirect-so-cookies: chrome-157-linux
- nav-redirect-ss: chrome-157-linux
- nav-redirect-ss-cookies: chrome-157-linux
- proxy-auth: chrome-157-linux
- proxy-connect: chrome-157-linux
- proxy-https: chrome-157-linux
- proxy-https-auth: chrome-157-linux
- proxy-https-h1: chrome-157-linux
- proxy-https-h1-auth: chrome-157-linux
- proxy-plain: chrome-157-linux
- proxy-plain-auth: chrome-157-linux
- proxy-socks4: chrome-157-linux
- proxy-socks5: chrome-157-linux
- proxy-websocket: chrome-157-linux
- proxy-websocket-auth: chrome-157-linux
- proxy-websocket-socks5: chrome-157-linux
- redirects2: chrome-157-linux
- redirects2-cookies: chrome-157-linux
- replay-github.com: chrome-157-linux
- replay-nike.com: chrome-157-linux
- replay-nytimes.com: chrome-157-linux
- replay-ticketmaster.com: chrome-157-linux
- replay-walmart.com: chrome-157-linux
- replay-zillow.com: chrome-157-linux
- resume: chrome-157-linux
- resume-tls12: chrome-157-linux
- set-cookie: chrome-157-linux
- slow-idle: chrome-157-linux
- small-limits: chrome-157-linux
- urls: chrome-157-linux

## Changes from chrome-159-linux

Version strings and the navigation's accept-encoding, rewritten in the previous profile before comparing (`capture.NewRewriter`):

- user-agent: `Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/159.0.0.0 Safari/537.36` → `Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/159.0.0.0 Safari/537.36`
- sec-ch-ua: `"Google Chrome";v="159", "Not/A)Brand";v="8", "Chromium";v="159"` → `"Google Chrome";v="159", "Not/A)Brand";v="8", "Chromium";v="159"`
- accept-encoding: `gzip, deflate, br, zstd` → `gzip, deflate, br, zstd`

Lists the browser shuffles on every connection (the QUIC transport parameters, their shuffled versions) are compared as sets.

### Name, version, inheritance

No change.

### From the new captures (cmd/refresh: tls base, http2 preface, headers, http1.headers)

- `tls.realEch.inner.extensions[0].type`: `"0xfe0d"` → `"0x0000"`
- `tls.realEch.inner.extensions[1].type`: `"0x0000"` → `"0xfe0d"`

### Generated (hellogen: the hello's shape, tls.websocketH1, tls.quic, tls.helloRetry, tls.x25519Reuse, tls.trailingDotSni, tls.clientAuth, http2.openingRecords, http2.goawayReply, http1.uploadRecords; h3gen: quic, http3; kindsgen: kinds, context, variants, emptyBody, clientHints, urls, http3 headers and priorities)

- `clientHints.machine.deviceMemory`: `32` → `16`
- `quic.crypto.head.min`: `56` → `55`

### Hand-written, copied from the previous profile

No change.

## Verification

Tests: tests passed (4m56s).

realcheck: realcheck ran (1m23s): 5 endpoints compared, 194 fields (179 same, 15 random, 0 differ, 0 one side only), 21 protected sites.

## To do by hand

- Review the changes above; a hand-written section copied from the previous profile is unverified until the e2e tests pass against its inherited or new captures.
- `profiles/evidence/`: add the profile's notes to `profiles.md` (its column, or whose column to read, with inherited rows marked as decision 0035 says), and an entry in `gaps.md` for any new gap pinned.
