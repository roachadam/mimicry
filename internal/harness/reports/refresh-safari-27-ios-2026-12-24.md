# Refresh of safari-27-ios, 2026-12-24

safari 27.3.1 on the iPhone, served from this Mac, ios set: refreshed in place, inheriting what it does not capture from macos safari's captures, whose network stack it shares (decision 0051). Made by `go run ./cmd/refresh` (staging `.refresh/20261224-152745-85876`).

## Captures

Every capture names safari-27-ios with one user agent, and the browser's version was 27.3.1 before and after the run.

User agent: `Mozilla/5.0 (iPhone; CPU iPhone OS 18_7 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.3.1 Mobile/15E148 Safari/604.1`

| Scenario | Samples | Driver | Measured | Estimated |
|---|---|---|---|---|
| page | 3 | devicectl | 6s | 1m9s |
| kinds | 3 | devicectl | 11s | 1m45s |
| kinds-http1 | 3 | devicectl | 12s | 1m45s |
| kinds-plain | 3 | devicectl | 14s | 1m45s |
| cookies | 3 | devicectl | 4s | 2m45s |
| cors | 3 | devicectl | 21s | 2m15s |
| cors-edge | 3 | devicectl | 4s | 1m45s |
| cors-edge-cookies | 3 | devicectl | 4s | 1m45s |
| redirects2 | 3 | devicectl | 41s | 3m0s |
| redirects2-cookies | 3 | devicectl | 42s | 3m0s |
| headers-order | 3 | devicectl | 7s | 2m0s |
| http1 | 3 | devicectl | 4s | 1m9s |
| http1-upload | 3 | devicectl | 16s | 1m9s |
| h2-upload | 3 | devicectl | 18s | 1m9s |
| h3-discovery | 3 | devicectl | 2m34s | 4m0s |
| h3-page | 3 | devicectl | 29s | 2m15s |
| resume | 3 | devicectl | 12s | 1m45s |
| websocket | 3 | devicectl | 39s | 6m45s |
| websocket-h2 | 3 | devicectl | 37s | 6m45s |
| h3-blackhole | 3 | devicectl | 2m32s | 3m45s |
| h3-broken | 3 | devicectl | 3m44s | 5m0s |
| proxy-connect | 3 | devicectl | 4s | 1m9s |
| proxy-plain | 3 | devicectl | 5s | 1m9s |
| cookies-edge2 | 3 |  | not captured | 2m15s |
| nav-redirect-cs | 3 |  | not captured | 1m15s |
| nav-redirect-cs-cookies | 3 |  | not captured | 1m15s |
| nav-redirect-http | 3 |  | not captured | 1m15s |
| nav-redirect-http-cookies | 3 |  | not captured | 1m15s |
| nav-redirect-so | 3 |  | not captured | 1m15s |
| nav-redirect-so-cookies | 3 |  | not captured | 1m15s |
| nav-redirect-ss | 3 |  | not captured | 1m15s |
| nav-redirect-ss-cookies | 3 |  | not captured | 1m15s |
| set-cookie | 3 |  | not captured | 1m9s |
| slow-idle | 3 |  | not captured | 2m15s |
| urls | 3 |  | not captured | 5m15s |
| total | | | 14m32s | 1h19m48s |

Wall time of the capture run (launches, copies and checks included): 15m11s.

## Inherited scenarios

Checked against these profiles' captures, version tokens rewritten (`capturesFrom`, decision 0035):

- cookies-edge: safari-27-macos

## Changes from safari-27-ios

Version strings and the navigation's accept-encoding, rewritten in the previous profile before comparing (`capture.NewRewriter`):

- user-agent: `Mozilla/5.0 (iPhone; CPU iPhone OS 18_7 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.3.1 Mobile/15E148 Safari/604.1` → `Mozilla/5.0 (iPhone; CPU iPhone OS 18_7 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.3.1 Mobile/15E148 Safari/604.1`
- accept-encoding: `gzip, deflate, br, zstd` → `gzip, deflate, br, zstd`

Lists the browser shuffles on every connection (the QUIC transport parameters, their shuffled versions) are compared as sets.

### Name, version, inheritance

- `capturesFrom.cookies-edge2`: `"safari-27-macos"` → (none)
- `capturesFrom.nav-redirect-cs`: `"safari-27-macos"` → (none)
- `capturesFrom.nav-redirect-cs-cookies`: `"safari-27-macos"` → (none)
- `capturesFrom.nav-redirect-http`: `"safari-27-macos"` → (none)
- `capturesFrom.nav-redirect-http-cookies`: `"safari-27-macos"` → (none)
- `capturesFrom.nav-redirect-so`: `"safari-27-macos"` → (none)
- `capturesFrom.nav-redirect-so-cookies`: `"safari-27-macos"` → (none)
- `capturesFrom.nav-redirect-ss`: `"safari-27-macos"` → (none)
- `capturesFrom.nav-redirect-ss-cookies`: `"safari-27-macos"` → (none)
- `capturesFrom.set-cookie`: `"safari-27-macos"` → (none)
- `capturesFrom.slow-idle`: `"safari-27-macos"` → (none)
- `capturesFrom.urls`: `"safari-27-macos"` → (none)

### From the new captures (cmd/refresh: tls base, http2 preface, headers, http1.headers)

No change.

### Generated (hellogen: the hello's shape, tls.websocketH1, tls.quic, tls.helloRetry, tls.x25519Reuse, tls.trailingDotSni, tls.clientAuth, http2.openingRecords, http2.goawayReply, http1.uploadRecords; h3gen: quic, http3; kindsgen: kinds, context, variants, emptyBody, clientHints, urls, http3 headers and priorities)

No change.

### Hand-written, copied from the previous profile

No change.

## Deprecation

No safari profile beyond the newest 5 supported ones; none deprecated.

## Verification

Tests: not run.

realcheck: not run.

## To do by hand

- Review the changes above; a hand-written section copied from the previous profile is unverified until the e2e tests pass against its inherited or new captures.
- `profiles/evidence/`: add the profile's notes to `profiles.md` (its column, or whose column to read, with inherited rows marked as decision 0035 says), and an entry in `gaps.md` for any new gap pinned.
