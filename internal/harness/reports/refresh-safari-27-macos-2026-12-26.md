# Refresh of safari-27-macos, 2026-12-26

safari 27.3.1 on the second Mac, quick mode: refreshed in place. Made by `go run ./cmd/refresh` (run `20261226-171119-69838`).

Full detail is in `report-local.md` in the run's staging directory `20261226-171119-69838`.

## Captures

Every capture names safari-27-macos, and the browser's version was 27.3.1 before and after the run.

| Scenario | Samples | Measured | Estimated |
|---|---|---|---|
| page | 3 | 1s | 42s |
| http1 | 1 | 0s | 14s |
| kinds | 1 | 2s | 26s |
| kinds-http1 | 1 | 2s | 26s |
| kinds-plain | 1 | 2s | 26s |
| websocket | 1 | 11s | 2m6s |
| websocket-h2 | 1 | 11s | 2m6s |
| h3-discovery | 3 | 2m31s | 3m33s |
| h3-page | 3 | 26s | 1m48s |
| hrr | 3 | 5s | 1m3s |
| ech | 3 | 7s | 1m18s |
| client-hints | 3 | 57s | 3m18s |
| total | | 4m40s | 17m26s |

Wall time of the capture run (launches, copies and checks included): 4m42s.

## Inherited scenarios

None: the profile is checked against its own captures only.

## Changes from safari-27-macos

Version strings and the navigation's accept-encoding, rewritten in the previous profile before comparing (`capture.NewRewriter`):

- user-agent: `Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.3.1 Safari/605.1.15` → `Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.3.1 Safari/605.1.15`
- accept-encoding: `gzip, deflate, br, zstd` → `gzip, deflate, br, zstd`

Lists the browser shuffles on every connection (the QUIC transport parameters, their shuffled versions) are compared as sets.

### Name, version, inheritance

No change.

### From the new captures (cmd/refresh: tls base, http2 preface, headers, http1.headers)

No change.

### Generated (hellogen: the hello's shape, tls.websocketH1, tls.quic, tls.helloRetry, tls.x25519Reuse, tls.trailingDotSni, tls.clientAuth, http2.openingRecords, http2.goawayReply, http1.uploadRecords; h3gen: quic, http3; kindsgen: kinds, context, variants, emptyBody, clientHints, urls, http3 headers and priorities)

- `quic.ackDelayConstant.max`: `32` → `21`
- `quic.ackDelayConstant.min`: `18` → `17`

### Hand-written, copied from the previous profile

No change.

## Verification

Tests: not run.

realcheck: not run.

## To do by hand

- Review the changes above; a hand-written section copied from the previous profile is unverified until the e2e tests pass against its inherited or new captures.
- `profiles/evidence/`: add the profile's notes to `profiles.md` (its column, or whose column to read, with inherited rows marked as decision 0035 says), and an entry in `gaps.md` for any new gap pinned.
