# Refresh of firefox-162-linux, 2026-12-24

firefox 162.0.2 on the Linux machine (WSL2 on the Windows PC), quick mode: new profile, copied from firefox-159-linux. Made by `go run ./cmd/refresh` (staging `.refresh/p162`).

## Captures

Every capture names firefox-162-linux with one user agent, and the browser's version was 162.0.2 before and after the run.

User agent: `Mozilla/5.0 (X11; Linux x86_64; rv:162.0) Gecko/20100101 Firefox/162.0`

| Scenario | Samples | Measured | Estimated |
|---|---|---|---|
| page | 3 | 4s | 42s |
| http1 | 1 | 1s | 14s |
| kinds | 1 | 3s | 26s |
| kinds-http1 | 1 | 3s | 26s |
| kinds-plain | 1 | 3s | 26s |
| websocket | 1 | 3s | 2m6s |
| websocket-h2 | 1 | 4s | 2m6s |
| h3-discovery | 3 | 2m33s | 3m33s |
| h3-page | 3 | 27s | 1m48s |
| hrr | 3 | 8s | 1m3s |
| ech | 3 | 9s | 1m18s |
| h3-discovery.local-roots | 3 | 2m33s | 3m33s |
| h3-page.local-roots | 3 | 27s | 1m48s |
| ech-h3.local-roots | 3 | 8s | 1m3s |
| client-hints.local-roots | 3 | 57s | 3m18s |
| redirects2 | 3 | not captured | 2m33s |
| redirects2-cookies | 3 | not captured | 2m33s |
| headers-order | 3 | not captured | 1m33s |
| cors | 3 | not captured | 1m48s |
| cors-edge | 3 | not captured | 1m18s |
| cors-edge-cookies | 3 | not captured | 1m18s |
| proxy-plain | 3 | not captured | 42s |
| proxy-websocket | 1 | not captured | 1m6s |
| proxy-websocket-auth | 1 | not captured | 1m6s |
| proxy-websocket-socks5 | 1 | not captured | 1m6s |
| bodiless.local-roots | 3 | not captured | 1m18s |
| total | | 7m52s | 40m11s |

Wall time of the capture run (launches, copies and checks included): 7m59s.

## Inherited scenarios

Checked against these profiles' captures, version tokens rewritten (`capturesFrom`, decision 0035):

- client-cert-ec: firefox-159-linux
- client-cert-ec-tls12: firefox-159-linux
- client-cert-rsa: firefox-159-linux
- client-cert-rsa-tls12: firefox-159-linux
- connections: firefox-159-linux
- cookies: firefox-159-linux
- cookies-edge: firefox-159-linux
- cookies-edge2: firefox-159-linux
- explicit-table: firefox-159-linux
- h2-upload: firefox-159-linux
- h3-blackhole: firefox-159-linux
- h3-broken: firefox-159-linux
- h3-download: firefox-159-linux
- h3-early: firefox-159-linux
- h3-resume-table: firefox-159-linux
- h3-streams-blocked: firefox-159-linux
- h3-too-early: firefox-159-linux
- h3-v2: firefox-159-linux
- h3-vn: firefox-159-linux
- http1-upload: firefox-159-linux
- huge-table: firefox-159-linux
- large-settings: firefox-159-linux
- nav-redirect-click: firefox-159-linux
- nav-redirect-click-cookies: firefox-159-linux
- nav-redirect-cs: firefox-159-linux
- nav-redirect-cs-cookies: firefox-159-linux
- nav-redirect-form: firefox-159-linux
- nav-redirect-form-cookies: firefox-159-linux
- nav-redirect-http: firefox-159-linux
- nav-redirect-http-cookies: firefox-159-linux
- nav-redirect-page: firefox-159-linux
- nav-redirect-page-cookies: firefox-159-linux
- nav-redirect-so: firefox-159-linux
- nav-redirect-so-cookies: firefox-159-linux
- nav-redirect-ss: firefox-159-linux
- nav-redirect-ss-cookies: firefox-159-linux
- proxy-auth: firefox-159-linux
- proxy-connect: firefox-159-linux
- proxy-https: firefox-159-linux
- proxy-https-auth: firefox-159-linux
- proxy-https-h1: firefox-159-linux
- proxy-https-h1-auth: firefox-159-linux
- proxy-plain-auth: firefox-159-linux
- proxy-socks4: firefox-159-linux
- proxy-socks4a: firefox-159-linux
- proxy-socks5: firefox-159-linux
- replay-github.com: firefox-159-linux
- replay-nike.com: firefox-159-linux
- replay-nytimes.com: firefox-159-linux
- replay-ticketmaster.com: firefox-159-linux
- replay-walmart.com: firefox-159-linux
- replay-zillow.com: firefox-159-linux
- resume: firefox-159-linux
- resume-tls12: firefox-159-linux
- set-cookie: firefox-159-linux
- slow-idle: firefox-159-linux
- small-limits: firefox-159-linux
- urls: firefox-159-linux

## Changes from firefox-159-linux

Version strings and the navigation's accept-encoding, rewritten in the previous profile before comparing (`capture.NewRewriter`):

- user-agent: `Mozilla/5.0 (X11; Linux x86_64; rv:159.0) Gecko/20100101 Firefox/159.0` → `Mozilla/5.0 (X11; Linux x86_64; rv:162.0) Gecko/20100101 Firefox/162.0`
- accept-encoding: `gzip, deflate, br, zstd` → `gzip, deflate, br, zstd`

Lists the browser shuffles on every connection (the QUIC transport parameters, their shuffled versions) are compared as sets.

### Name, version, inheritance

- `capturesFrom`: (none) → `{"client-cert-ec":"firefox-159-linux","client-cert-ec-tls12":"firefox-159-linux","client-cert-rsa":"firefox-159-linux","client-cert-rsa-tls12":"firefox-159-linux","connections":"firefox-159-linux","cookies":"firefox-159-linux","cookies-edge":"firefox-159-linux","cookies-edge2":"firefox-159-linux","e…`
- `name`: `"firefox-159-linux"` → `"firefox-162-linux"`
- `version`: `"159"` → `"162"`

### From the new captures (cmd/refresh: tls base, http2 preface, headers, http1.headers)

- `tls.realEch.altSvcIgnored`: (none) → `true`

### Generated (hellogen: the hello's shape, tls.websocketH1, tls.quic, tls.helloRetry, tls.x25519Reuse, tls.trailingDotSni, tls.clientAuth, http2.openingRecords, http2.goawayReply, http1.uploadRecords; h3gen: quic, http3; kindsgen: kinds, context, variants, emptyBody, clientHints, urls, http3 headers and priorities)

- `http3.firstDataFrame`: `32238` → `32253`
- `http3.priorityUpdate`: (none) → `true`
- `http3.priorityUpdateAfterHeaders`: (none) → `true`
- `http3.priorityUpdateCompact`: (none) → `true`
- `http3.priorityUpdateEarly`: (none) → `"u=4"`
- `kinds.fetch.headers[14].value`: `"u=4"` → (none)
- `kinds.fetch.high.priority`: (none) → `"u=2"`
- `kinds.fetch.http1[16].value`: `"u=4"` → (none)
- `kinds.fetch.low.priority`: `"u=5"` → `"u=4"`
- `kinds.fetch.variants[20].http1[8].value`: `"u=4"` → (none)
- `kinds.fetch.variants[23].http1[9].value`: `"u=4"` → (none)
- `kinds.fetch.variants[27].http1[8].value`: `"u=4"` → (none)

### Hand-written, copied from the previous profile

No change.

## Deprecation

No firefox profile beyond the newest 5 supported ones; none deprecated.

## Verification

Tests: not run.

realcheck (`realcheck -browsers firefox -profiles firefox-162-linux (on the Linux machine (WSL2 on the Windows PC))`, 1m20s): ran. Output: `.refresh/p162/firefox-linux/realcheck/compare.md`.

```
# Echo endpoints: browser vs mimicry

## browser-firefox-162-linux vs firefox-162-linux

| Endpoint | Browser proto (tries) | mimicry proto (tries) | Fields | Same | Random by design | Differ | One side only |
|---|---|---|---|---|---|---|---|
| peet | h2 (1) | h2 (1) | 56 | 54 | 0 | 2 | 0 |
| browserleaks-tls |  (1) |  (1) | 11 | 11 | 0 | 0 | 0 |
| browserleaks-h2 |  (1) |  (1) | 22 | 22 | 0 | 0 | 0 |
| impersonate-h2 | h2 (1) | h2 (1) | 49 | 48 | 1 | 0 | 0 |
| impersonate-h3 | h3 (2) | h3 (2) | 48 | 45 | 3 | 0 | 0 |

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

- GREASE ECH cipher suite, one of 0x0001/0x0001, 0x0001/0x0003: impersonate-h2 ext ECH cipher suite
- random first packet number: impersonate-h3 quic.initial_packet_number
- extension order, shuffled per connection: impersonate-h3 tls.ja3.text, impersonate-h3 tls.ja3.hash

Differences:

- peet `tcpip.p0f` (differs): browser `4:45+?:0:1240:64480,10:mss,sok,ts,nop,ws:df,id+:0`, mimicry `4:41+?:0:1240:64480,10:mss,sok,ts,nop,ws:df,id+:0`
- peet `tcpip.tcp_syn.ttl` (differs): browser `45`, mimicry `41`
```

## To do by hand

- Review the changes above; a hand-written section copied from the previous profile is unverified until the e2e tests pass against its inherited or new captures.
- `profiles/evidence/`: add the profile's notes to `profiles.md` (its column, or whose column to read, with inherited rows marked as decision 0035 says), and an entry in `gaps.md` for any new gap pinned.
- Gap tables keyed by profile name (generators' `sampleGaps`, the e2e tests' gap maps) apply to inherited scenarios through `capturesFrom`; a scenario recaptured for this version needs its own entry if the oddity recurs.
