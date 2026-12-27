# Refresh of firefox-162-linux, 2026-12-26

firefox 162.0.2 on the Linux machine (WSL2 on the Windows PC), quick mode: refreshed in place. Made by `go run ./cmd/refresh` (run `20261226-181819-79370`).

Full detail is in `report-local.md` in the run's staging directory `20261226-181819-79370`.

## Captures

Every capture names firefox-162-linux, and the browser's version was 162.0.2 before and after the run.

| Scenario | Samples | Measured | Estimated |
|---|---|---|---|
| page | 3 | 6s | 42s |
| http1 | 1 | 1s | 14s |
| kinds | 1 | 4s | 26s |
| kinds-http1 | 1 | 4s | 26s |
| kinds-plain | 1 | 4s | 26s |
| websocket | 1 | 3s | 2m6s |
| websocket-h2 | 1 | 5s | 2m6s |
| h3-discovery | 3 | 2m36s | 3m33s |
| h3-page | 3 | 27s | 1m48s |
| hrr | 3 | 8s | 1m3s |
| ech | 3 | 9s | 1m18s |
| h3-discovery.local-roots | 3 | 2m37s | 3m33s |
| h3-page.local-roots | 3 | 29s | 1m48s |
| ech-h3.local-roots | 3 | 9s | 1m3s |
| client-hints.local-roots | 3 | 1m1s | 3m18s |
| total | | 8m11s | 23m50s |

Wall time of the capture run (launches, copies and checks included): 12m7s.

## Inherited scenarios

None: the profile is checked against its own captures only.

## Changes from firefox-162-linux

Version strings and the navigation's accept-encoding, rewritten in the previous profile before comparing (`capture.NewRewriter`):

- user-agent: `Mozilla/5.0 (X11; Linux x86_64; rv:162.0) Gecko/20100101 Firefox/162.0` → `Mozilla/5.0 (X11; Linux x86_64; rv:162.0) Gecko/20100101 Firefox/162.0`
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

Tests: tests passed (5m48s); passed when run alone: TestHTTP3EdgeMatchesBrowser.

realcheck: realcheck ran (1m22s): 5 endpoints compared, 186 fields (179 same, 7 random, 0 differ, 0 one side only), 21 protected sites.

## To do by hand

- Review the changes above; a hand-written section copied from the previous profile is unverified until the e2e tests pass against its inherited or new captures.
- `profiles/evidence/`: add the profile's notes to `profiles.md` (its column, or whose column to read, with inherited rows marked as decision 0035 says), and an entry in `gaps.md` for any new gap pinned.
