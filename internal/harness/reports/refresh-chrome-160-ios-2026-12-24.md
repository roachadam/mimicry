# Refresh of chrome-160-ios, 2026-12-24

chrome 160.8195.43 on the iPhone, served from this Mac, quick mode: new profile, copied from chrome-157-ios. Made by `go run ./cmd/refresh` (staging `.refresh/20261224-151302-83452`).

## Captures

Every capture names chrome-160-ios with one user agent, and the browser's version was 160.8195.43 before and after the run.

User agent: `Mozilla/5.0 (iPhone; CPU iPhone OS 27_3_1 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) CriOS/160.0.8195.43 Mobile/15E148 Safari/604.1`

| Scenario | Samples | Driver | Measured | Estimated |
|---|---|---|---|---|
| page | 3 | devicectl | 7s | 1m9s |
| http1 | 1 | devicectl | 2s | 23s |
| kinds | 1 | devicectl | 4s | 35s |
| kinds-http1 | 1 | devicectl | 4s | 35s |
| websocket | 1 | devicectl | 12s | 2m15s |
| websocket-h2 | 1 | devicectl | 12s | 2m15s |
| h3-discovery | 3 | devicectl | 2m34s | 4m0s |
| h3-page | 3 | devicectl | 28s | 2m15s |
| total | | | 10m34s | 13m27s |

Wall time of the capture run (launches, copies and checks included): 10m35s.

## Inherited scenarios

Checked against these profiles' captures, version tokens rewritten (`capturesFrom`, decision 0035):

- cookies: chrome-157-ios
- cookies-edge: safari-27-macos
- cookies-edge2: safari-27-ios
- cors: chrome-157-ios
- cors-edge: chrome-157-ios
- cors-edge-cookies: chrome-157-ios
- h2-upload: chrome-157-ios
- h3-blackhole: chrome-157-ios
- h3-broken: chrome-157-ios
- headers-order: chrome-157-ios
- http1-upload: chrome-157-ios
- kinds-plain: chrome-157-ios
- nav-redirect-cs: safari-27-ios
- nav-redirect-cs-cookies: safari-27-ios
- nav-redirect-http: safari-27-ios
- nav-redirect-http-cookies: safari-27-ios
- nav-redirect-so: safari-27-ios
- nav-redirect-so-cookies: safari-27-ios
- nav-redirect-ss: safari-27-ios
- nav-redirect-ss-cookies: safari-27-ios
- proxy-connect: chrome-157-ios
- proxy-plain: chrome-157-ios
- redirects2: chrome-157-ios
- redirects2-cookies: chrome-157-ios
- resume: chrome-157-ios
- set-cookie: safari-27-ios
- slow-idle: safari-27-ios
- urls: safari-27-ios

## Changes from chrome-157-ios

Version strings and the navigation's accept-encoding, rewritten in the previous profile before comparing (`capture.NewRewriter`):

- user-agent: `Mozilla/5.0 (iPhone; CPU iPhone OS 27_2_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) CriOS/157.0.8103.24 Mobile/15E148 Safari/604.1` → `Mozilla/5.0 (iPhone; CPU iPhone OS 27_3_1 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) CriOS/160.0.8195.43 Mobile/15E148 Safari/604.1`
- accept-encoding: `gzip, deflate, br, zstd` → `gzip, deflate, br, zstd`

Lists the browser shuffles on every connection (the QUIC transport parameters, their shuffled versions) are compared as sets.

### Name, version, inheritance

- `capturesFrom.cookies`: (none) → `"chrome-157-ios"`
- `capturesFrom.cors`: (none) → `"chrome-157-ios"`
- `capturesFrom.cors-edge`: (none) → `"chrome-157-ios"`
- `capturesFrom.cors-edge-cookies`: (none) → `"chrome-157-ios"`
- `capturesFrom.h2-upload`: (none) → `"chrome-157-ios"`
- `capturesFrom.h3-blackhole`: (none) → `"chrome-157-ios"`
- `capturesFrom.h3-broken`: (none) → `"chrome-157-ios"`
- `capturesFrom.headers-order`: (none) → `"chrome-157-ios"`
- `capturesFrom.http1-upload`: (none) → `"chrome-157-ios"`
- `capturesFrom.kinds-plain`: (none) → `"chrome-157-ios"`
- `capturesFrom.proxy-connect`: (none) → `"chrome-157-ios"`
- `capturesFrom.proxy-plain`: (none) → `"chrome-157-ios"`
- `capturesFrom.redirects2`: (none) → `"chrome-157-ios"`
- `capturesFrom.redirects2-cookies`: (none) → `"chrome-157-ios"`
- `capturesFrom.resume`: (none) → `"chrome-157-ios"`
- `name`: `"chrome-157-ios"` → `"chrome-160-ios"`
- `version`: `"157"` → `"160"`

### From the new captures (cmd/refresh: tls base, http2 preface, headers, http1.headers)

No change.

### Generated (hellogen: the hello's shape, tls.websocketH1, tls.quic, tls.helloRetry, tls.x25519Reuse, tls.trailingDotSni, tls.clientAuth, http2.openingRecords, http2.goawayReply, http1.uploadRecords; h3gen: quic, http3; kindsgen: kinds, context, variants, emptyBody, clientHints, urls, http3 headers and priorities)

- `quic.ackDelayConstant.max`: `38` → `30`
- `quic.ackDelayConstant.min`: `25` → `27`

### Hand-written, copied from the previous profile

No change.

## Deprecation

No chrome profile beyond the newest 5 supported ones; none deprecated.

## Verification

Tests: not run.

realcheck: not run.

## To do by hand

- Review the changes above; a hand-written section copied from the previous profile is unverified until the e2e tests pass against its inherited or new captures.
- `profiles/evidence/`: add the profile's notes to `profiles.md` (its column, or whose column to read, with inherited rows marked as decision 0035 says), and an entry in `gaps.md` for any new gap pinned.
- Gap tables keyed by profile name (generators' `sampleGaps`, the e2e tests' gap maps) apply to inherited scenarios through `capturesFrom`; a scenario recaptured for this version needs its own entry if the oddity recurs.
