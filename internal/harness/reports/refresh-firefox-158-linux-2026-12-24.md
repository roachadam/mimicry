# Refresh of firefox-158-linux, 2026-12-24

firefox 158.0.1 on the Linux machine (WSL2 on the Windows PC), full set: new profile, copied from firefox-158-linux, the first firefox profile on linux (nothing inherited). Made by `go run ./cmd/refresh` (staging `.refresh/20261224-102740-15080`).

## Captures

Every capture names firefox-158-linux with one user agent, and the browser's version was 158.0.1 before and after the run.

User agent: `Mozilla/5.0 (X11; Linux x86_64; rv:158.0) Gecko/20100101 Firefox/158.0`

| Scenario | Samples | Measured | Estimated |
|---|---|---|---|
| page | 3 | 3s | 42s |
| set-cookie | 3 | 3s | 42s |
| large-settings | 3 | 3s | 42s |
| small-limits | 3 | 3s | 42s |
| huge-table | 3 | 3s | 42s |
| explicit-table | 3 | 3s | 42s |
| slow-idle | 3 | 1m20s | 1m48s |
| http1 | 3 | 3s | 42s |
| http1-upload | 3 | 5s | 42s |
| h2-upload | 3 | 3s | 42s |
| proxy-connect | 3 | 3s | 42s |
| proxy-socks5 | 3 | 3s | 42s |
| proxy-socks4 | 3 | 3s | 42s |
| proxy-socks4a | 3 | 3s | 42s |
| proxy-plain | 3 | 3s | 42s |
| proxy-auth | 3 | 13s | 1m18s |
| proxy-plain-auth | 3 | 4s | 42s |
| proxy-https | 3 | 4s | 42s |
| proxy-https-h1 | 3 | 3s | 42s |
| proxy-https-auth | 3 | 13s | 1m18s |
| proxy-https-h1-auth | 3 | 13s | 1m18s |
| kinds | 3 | 9s | 1m18s |
| kinds-http1 | 3 | 9s | 1m18s |
| kinds-plain | 3 | 9s | 1m18s |
| cors | 3 | 21s | 1m48s |
| cookies | 3 | 4s | 2m18s |
| resume | 3 | 12s | 1m18s |
| resume-tls12 | 3 | 12s | 1m18s |
| cookies-edge | 3 | 4s | 1m48s |
| cors-edge | 3 | 4s | 1m18s |
| cors-edge-cookies | 3 | 4s | 1m18s |
| connections | 3 | 14s | 1m3s |
| headers-order | 3 | 4s | 1m33s |
| cookies-edge2 | 3 | 5s | 1m48s |
| redirects2 | 3 | 37s | 2m33s |
| redirects2-cookies | 3 | 37s | 2m33s |
| nav-redirect-so | 3 | 3s | 48s |
| nav-redirect-ss | 3 | 3s | 48s |
| nav-redirect-cs | 3 | 3s | 48s |
| nav-redirect-http | 3 | 3s | 48s |
| nav-redirect-page | 3 | 5s | 1m18s |
| nav-redirect-form | 3 | 10s | 3m18s |
| nav-redirect-click | 3 | 21s | 6m18s |
| nav-redirect-so-cookies | 3 | 3s | 48s |
| nav-redirect-ss-cookies | 3 | 3s | 48s |
| nav-redirect-cs-cookies | 3 | 3s | 48s |
| nav-redirect-http-cookies | 3 | 3s | 48s |
| nav-redirect-page-cookies | 3 | 5s | 1m18s |
| nav-redirect-form-cookies | 3 | 10s | 3m18s |
| nav-redirect-click-cookies | 3 | 22s | 6m18s |
| websocket | 3 | 9s | 6m18s |
| websocket-h2 | 3 | 15s | 6m18s |
| proxy-websocket | 3 | 15s | 3m18s |
| proxy-websocket-auth | 3 | 14s | 3m18s |
| proxy-websocket-socks5 | 3 | 13s | 3m18s |
| h3-discovery | 3 | 2m33s | 3m33s |
| h3-page | 3 | 27s | 1m48s |
| h3-blackhole | 3 | 2m33s | 3m18s |
| hrr | 3 | 8s | 1m3s |
| ech | 3 | 8s | 1m18s |
| urls | 3 | 20s | 4m48s |
| client-cert-ec | 3 | 12s | 9m18s |
| client-cert-rsa | 3 | 13s | 9m18s |
| client-cert-ec-tls12 | 3 | 12s | 9m18s |
| client-cert-rsa-tls12 | 3 | 13s | 9m18s |
| replay-github.com | 3 | 40s | 40s |
| replay-nike.com | 3 | 1m12s | 1m11s |
| replay-nytimes.com | 3 | 1m19s | 1m18s |
| replay-ticketmaster.com | 3 | 1m17s | 1m16s |
| replay-walmart.com | 3 | 1m13s | 1m13s |
| replay-zillow.com | 3 | 59s | 59s |
| h3-discovery.local-roots | 3 | 2m33s | 3m33s |
| h3-page.local-roots | 3 | 27s | 1m48s |
| h3-broken.local-roots | 3 | 3m39s | 4m33s |
| h3-v2.local-roots | 3 | 2m12s | 2m48s |
| h3-vn.local-roots | 3 | 1m6s | 1m48s |
| h3-download.local-roots | 3 | 42s | 2m33s |
| h3-early.local-roots | 3 | 2m26s | 3m48s |
| h3-too-early.local-roots | 3 | 2m26s | 3m48s |
| h3-resume-table.local-roots | 3 | 1m44s | 2m33s |
| h3-streams-blocked.local-roots | 3 | 27s | 1m18s |
| bodiless.local-roots | 3 | 17s | 1m18s |
| ech-h3.local-roots | 3 | 8s | 1m3s |
| client-hints.local-roots | 3 | 56s | 3m18s |
| total | | 42m6s | 3h6m35s |

Wall time of the capture run (launches, copies and checks included): 42m14s.

## Inherited scenarios

None: the profile is checked against its own captures only.

## Changes from firefox-158-linux

Version strings and the navigation's accept-encoding, rewritten in the previous profile before comparing (`capture.NewRewriter`):

- user-agent: `Mozilla/5.0 (X11; Linux x86_64; rv:158.0) Gecko/20100101 Firefox/158.0` → `Mozilla/5.0 (X11; Linux x86_64; rv:158.0) Gecko/20100101 Firefox/158.0`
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

## Deprecation

No firefox profile beyond the newest 5 supported ones; none deprecated.

## Verification

Tests: not run.

realcheck (`realcheck -browsers firefox -profiles firefox-158-linux (on the Linux machine (WSL2 on the Windows PC))`, 1m23s): ran. Output: `.refresh/20261224-102740-15080/firefox-linux/realcheck/compare.md`.

```
# Echo endpoints: browser vs mimicry

## browser-firefox-158-linux vs firefox-158-linux

| Endpoint | Browser proto (tries) | mimicry proto (tries) | Fields | Same | Random by design | Differ | One side only |
|---|---|---|---|---|---|---|---|
| peet | h2 (1) | h2 (1) | 56 | 56 | 0 | 0 | 0 |
| browserleaks-tls |  (1) |  (1) | 11 | 11 | 0 | 0 | 0 |
| browserleaks-h2 |  (1) |  (1) | 22 | 22 | 0 | 0 | 0 |
| impersonate-h2 | h2 (1) | h2 (1) | 49 | 48 | 1 | 0 | 0 |
| impersonate-h3 | h3 (2) | h3 (2) | 48 | 44 | 4 | 0 | 0 |

| Field | Browser | mimicry | |
|---|---|---|---|
| JA4 | `t13d1517h2_8daaf6152771_3cbfd9057e0d` | `t13d1517h2_8daaf6152771_3cbfd9057e0d` | ✓ |
| JA3 hash, extensions sorted (JA3N) | `f9c6a2c424206e61efb6c1a6325596b5` | `f9c6a2c424206e61efb6c1a6325596b5` | ✓ |
| JA3 hash, as sent | `9d42e90b0225e779f03141ddcd699df2` | `9d42e90b0225e779f03141ddcd699df2` | ✓ |
| peetprint hash | `a4bbbc7e3adf3db97d276fd0adb1efc4` | `a4bbbc7e3adf3db97d276fd0adb1efc4` | ✓ |
| Akamai HTTP/2 | `1:65536;2:0;4:131072;5:16384\|12517377\|0\|m,p,a,s` | `1:65536;2:0;4:131072;5:16384\|12517377\|0\|m,p,a,s` | ✓ |
| HTTP/2 header order | `:method,:path,:authority,:scheme,user-agent,accept,accept-language,accept-encoding,upgrade…` | `:method,:path,:authority,:scheme,user-agent,accept,accept-language,accept-encoding,upgrade…` | ✓ |
| HTTP/2 HEADERS flags and priority | `{"flags":["EndStream (0x1)","EndHeaders (0x4)","Priority (0x20)"],"priority":{"depends_on"…` | `{"flags":["EndStream (0x1)","EndHeaders (0x4)","Priority (0x20)"],"priority":{"depends_on"…` | ✓ |
| impersonate.pro /api/http3 protocol | `http3` | `http3` | ✓ |
| QUIC JA3N | `872c3d8d0635e4167234d6c87532fb0b` | `872c3d8d0635e4167234d6c87532fb0b` | ✓ |
| HTTP/3 fingerprint (perk, normalized) | `1:65536;7:20;727725890:0;16765559:1;51:1;8:1\|m,s,a,p\|1:30000;4:25165824;5:12582912;6:10485…` | `1:65536;7:20;727725890:0;16765559:1;51:1;8:1\|m,s,a,p\|1:30000;4:25165824;5:12582912;6:10485…` | ✓ |
| HTTP/3 header order | `:method,:scheme,:authority,:path,user-agent,accept,accept-language,accept-encoding,alt-use…` | `:method,:scheme,:authority,:path,user-agent,accept,accept-language,accept-encoding,alt-use…` | ✓ |

Random by design (the browser's value among the profile's choices):

- GREASE ECH cipher suite, one of 0x0001/0x0001, 0x0001/0x0003: impersonate-h2 ext ECH cipher suite, impersonate-h3 ext ECH cipher suite
- random first packet number: impersonate-h3 quic.initial_packet_number
- extension order, shuffled per connection: impersonate-h3 tls.ja3.text, impersonate-h3 tls.ja3.hash

Differences:

- none
```

## To do by hand

- Review the changes above; a hand-written section copied from the previous profile is unverified until the e2e tests pass against its inherited or new captures.
- `profiles/evidence/`: add the profile's notes to `profiles.md` (its column, or whose column to read, with inherited rows marked as decision 0035 says), and an entry in `gaps.md` for any new gap pinned.
- Gap tables keyed by profile name (generators' `sampleGaps`, the e2e tests' gap maps) apply to inherited scenarios through `capturesFrom`; a scenario recaptured for this version needs its own entry if the oddity recurs.
