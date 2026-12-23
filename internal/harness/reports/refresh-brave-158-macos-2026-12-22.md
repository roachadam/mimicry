# Refresh of brave-158-macos, 2026-12-22

brave 158.1.100.62 on the second Mac, quick mode: new profile, copied from brave-157-macos. Made by `go run ./cmd/refresh` (staging `.refresh/20261222-142614`).

## Captures

Every capture names brave-158-macos with one user agent, and the browser's version was 158.1.100.62 before and after the run.

User agent: `Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36`

| Scenario | Samples | Measured | Estimated |
|---|---|---|---|
| page | 3 | 25s | 57s |
| http1 | 1 | 5s | 19s |
| kinds | 1 | 7s | 31s |
| kinds-http1 | 1 | 7s | 31s |
| kinds-plain | 1 | 7s | 31s |
| websocket | 1 | 36s | 2m11s |
| websocket-h2 | 1 | 7s | 2m11s |
| h3-discovery | 3 | 2m46s | 3m48s |
| h3-page | 3 | 40s | 2m3s |
| hrr | 3 | 20s | 1m18s |
| ech | 3 | 21s | 1m33s |
| h3-discovery.local-roots | 3 | 2m46s | 3m48s |
| h3-page.local-roots | 3 | 40s | 2m3s |
| ech-h3.local-roots | 3 | 20s | 1m18s |
| client-hints.local-roots | 3 | 1m12s | 3m33s |
| total | | 10m45s | 26m35s |

Wall time of the capture run (launches, copies and checks included): 11m11s.

## Inherited scenarios

Checked against these profiles' captures, version tokens rewritten (`capturesFrom`, decision 0035):

- bodiless: brave-157-macos
- client-cert-ec: brave-157-macos
- client-cert-ec-tls12: brave-157-macos
- client-cert-rsa: brave-157-macos
- client-cert-rsa-tls12: brave-157-macos
- connections: brave-157-macos
- cookies: brave-157-macos
- cookies-edge: brave-157-macos
- cookies-edge2: brave-157-macos
- cors: brave-157-macos
- cors-edge: brave-157-macos
- cors-edge-cookies: brave-157-macos
- explicit-table: brave-157-macos
- h2-upload: brave-157-macos
- h3-blackhole: brave-157-macos
- h3-broken: brave-157-macos
- h3-download: brave-157-macos
- h3-early: brave-157-macos
- h3-resume-table: brave-157-macos
- h3-streams-blocked: brave-157-macos
- h3-too-early: brave-157-macos
- h3-v2: brave-157-macos
- h3-vn: brave-157-macos
- headers-order: brave-157-macos
- http1-upload: brave-157-macos
- huge-table: brave-157-macos
- large-settings: brave-157-macos
- nav-redirect-click: brave-157-macos
- nav-redirect-click-cookies: brave-157-macos
- nav-redirect-cs: brave-157-macos
- nav-redirect-cs-cookies: brave-157-macos
- nav-redirect-form: brave-157-macos
- nav-redirect-form-cookies: brave-157-macos
- nav-redirect-http: brave-157-macos
- nav-redirect-http-cookies: brave-157-macos
- nav-redirect-page: brave-157-macos
- nav-redirect-page-cookies: brave-157-macos
- nav-redirect-so: brave-157-macos
- nav-redirect-so-cookies: brave-157-macos
- nav-redirect-ss: brave-157-macos
- nav-redirect-ss-cookies: brave-157-macos
- proxy-auth: brave-157-macos
- proxy-connect: brave-157-macos
- proxy-https: brave-157-macos
- proxy-https-auth: brave-157-macos
- proxy-https-h1: brave-157-macos
- proxy-https-h1-auth: brave-157-macos
- proxy-plain: brave-157-macos
- proxy-plain-auth: brave-157-macos
- proxy-socks4: brave-157-macos
- proxy-socks5: brave-157-macos
- proxy-websocket: brave-157-macos
- proxy-websocket-auth: brave-157-macos
- proxy-websocket-socks5: brave-157-macos
- redirects2: brave-157-macos
- redirects2-cookies: brave-157-macos
- replay-github.com: brave-157-macos
- replay-nike.com: brave-157-macos
- replay-nytimes.com: brave-157-macos
- replay-ticketmaster.com: brave-157-macos
- replay-walmart.com: brave-157-macos
- replay-zillow.com: brave-157-macos
- resume: brave-157-macos
- resume-tls12: brave-157-macos
- set-cookie: brave-157-macos
- slow-idle: brave-157-macos
- small-limits: brave-157-macos
- urls: brave-157-macos

## Changes from brave-157-macos

Version strings and the navigation's accept-encoding, rewritten in the previous profile before comparing (`capture.NewRewriter`):

- user-agent: `Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/157.0.0.0 Safari/537.36` → `Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36`
- sec-ch-ua: `"Not-A.Brand";v="99", "Brave";v="157", "Chromium";v="157"` → `"Chromium";v="158", "Not.A/Brand";v="24", "Brave";v="158"`
- accept-encoding: `gzip, deflate, br, zstd` → `gzip, deflate, br, zstd`

Lists the browser shuffles on every connection (the QUIC transport parameters, their shuffled versions) are compared as sets.

### Name, version, inheritance

- `capturesFrom`: (none) → `{"bodiless":"brave-157-macos","client-cert-ec":"brave-157-macos","client-cert-ec-tls12":"brave-157-macos","client-cert-rsa":"brave-157-macos","client-cert-rsa-tls12":"brave-157-macos","connections":"brave-157-macos","cookies":"brave-157-macos","cookies-edge":"brave-157-macos","cookies-edge2":"brave-…`
- `name`: `"brave-157-macos"` → `"brave-158-macos"`
- `version`: `"157"` → `"158"`

### From the new captures (cmd/refresh: tls base, http2 preface, headers, http1.headers)

- `tls.realEch.altSvcIgnored`: (none) → `true`
- `tls.realEch.inner.extensions[0].type`: `"0x002b"` → `"0xfe0d"`
- `tls.realEch.inner.extensions[0].versions`: `["GREASE","0x0304"]` → (none)
- `tls.realEch.inner.extensions[1].type`: `"0x0000"` → `"0x002b"`
- `tls.realEch.inner.extensions[1].versions`: (none) → `["GREASE","0x0304"]`
- `tls.realEch.inner.extensions[2].type`: `"0xfe0d"` → `"0x0000"`

### Generated (hellogen: the hello's shape, tls.websocketH1, tls.quic, tls.helloRetry, tls.x25519Reuse, tls.trailingDotSni, tls.clientAuth, http2.openingRecords, http2.goawayReply, http1.uploadRecords; h3gen: quic, http3; kindsgen: kinds, context, variants, emptyBody, clientHints, urls, http3 headers and priorities)

- `clientHints.fullVersion`: `"157.0.0.0"` → `"158.0.0.0"`
- `clientHints.hints`: `["sec-ch-ua","sec-ch-ua-mobile","sec-ch-ua-arch","sec-ch-ua-platform","sec-ch-ua-platform-version","sec-ch-ua-model","sec-ch-ua-bitness","sec-ch-ua-wow64","sec-ch-ua-full-version-list"]` → `["sec-ch-viewport-width","sec-ch-viewport-height","sec-ch-ua","sec-ch-ua-mobile","sec-ch-ua-arch","sec-ch-ua-platform","sec-ch-ua-platform-version","sec-ch-ua-model","sec-ch-ua-bitness","sec-ch-ua-wow64","sec-ch-ua-full-version-list"]`
- `clientHints.machine.platformVersion`: `"26.2.0"` → `"27.2.1"`
- `clientHints.machine.viewportHeight`: `953` → `1207`
- `clientHints.tableOrder`: `["sec-ch-ua","sec-ch-ua-mobile","sec-ch-ua-arch","sec-ch-ua-platform","sec-ch-ua-platform-version","sec-ch-ua-model","sec-ch-ua-full-version-list","sec-ch-ua-bitness","sec-ch-ua-wow64"]` → `["sec-ch-ua","sec-ch-ua-mobile","sec-ch-ua-arch","sec-ch-ua-platform","sec-ch-ua-platform-version","sec-ch-ua-model","sec-ch-ua-full-version-list","sec-ch-ua-bitness","sec-ch-ua-wow64","sec-ch-viewport-width","sec-ch-viewport-height"]`
- `quic.crypto.head.min`: `55` → `56`

### Hand-written, copied from the previous profile

No change.

## Deprecation

No brave profile beyond the newest 5 supported ones; none deprecated.

## Verification

Tests (`MIMICRY_PROFILES=brave-158-macos go test -count=1 ./e2e/ ./cmd/hellogen/ ./cmd/h3gen/ ./cmd/kindsgen/ (harness), go test -count=1 ./profiles/ ./cmd/profilegen/ (library)`, 4m12s): passed. Output: `.refresh/20261222-142614/brave/tests.log`.

realcheck (`realcheck -browsers brave -profiles brave-158-macos (on the second Mac)`, 1m51s): ran. Output: `.refresh/20261222-142614/brave/realcheck/compare.md`.

```
# Echo endpoints: browser vs mimicry

## browser-brave-158-macos vs brave-158-macos

| Endpoint | Browser proto (tries) | mimicry proto (tries) | Fields | Same | Random by design | Differ | One side only |
|---|---|---|---|---|---|---|---|
| peet | h2 (1) | h2 (1) | 60 | 50 | 2 | 0 | 8 |
| browserleaks-tls |  (1) |  (1) | 11 | 7 | 4 | 0 | 0 |
| browserleaks-h2 |  (1) |  (1) | 24 | 24 | 0 | 0 | 0 |
| impersonate-h2 | h2 (1) | h2 (1) | 53 | 49 | 3 | 1 | 0 |
| impersonate-h3 | h3 (2) | h3 (2) | 47 | 41 | 5 | 1 | 0 |

| Field | Browser | mimicry | |
|---|---|---|---|
| JA4 | `t13d1516h2_8daaf6152771_806a8c22fdea` | `t13d1516h2_8daaf6152771_806a8c22fdea` | ✓ |
| JA3 hash, extensions sorted (JA3N) | `8e19337e7524d2573be54efb2b0784c9` | `8e19337e7524d2573be54efb2b0784c9` | ✓ |
| JA3 hash, as sent | `89a888710d7a1c397709086b4014f4ae` | `44412fcdf2a13795fc5c50603b96e8ed` | ✓ random: extension order, shuffled per connection |
| peetprint hash | `8f568b2a409b82d0ec24cb84bf3bc3fc` | `8f568b2a409b82d0ec24cb84bf3bc3fc` | ✓ |
| Akamai HTTP/2 | `1:65536;2:0;4:6291456;6:262144\|15663105\|0\|m,a,s,p` | `1:65536;2:0;4:6291456;6:262144\|15663105\|0\|m,a,s,p` | ✓ |
| HTTP/2 header order | `:method,:authority,:scheme,:path,sec-ch-ua,sec-ch-ua-mobile,sec-ch-ua-platform,upgrade-ins…` | `:method,:authority,:scheme,:path,sec-ch-ua,sec-ch-ua-mobile,sec-ch-ua-platform,upgrade-ins…` | ✓ |
| HTTP/2 HEADERS flags and priority | `{"flags":["EndStream (0x1)","EndHeaders (0x4)","Priority (0x20)"],"priority":{"depends_on"…` | `{"flags":["EndStream (0x1)","EndHeaders (0x4)","Priority (0x20)"],"priority":{"depends_on"…` | ✓ |
| impersonate.pro /api/http3 protocol | `http3` | `http3` | ✓ |
| QUIC JA3N | `36b3da67265214a919829c5e959f7425` | `36b3da67265214a919829c5e959f7425` | ✓ |
| HTTP/3 fingerprint (perk, normalized) | `1:65536;6:262144;7:100;51:1;GREASE\|m,a,s,p\|1:30000;3:1472;4:15728640;5:6291456;6:6291456;7…` | `1:65536;6:262144;7:100;51:1;GREASE\|m,a,s,p\|1:30000;3:1472;4:15728640;5:6291456;6:6291456;7…` | ✓ |
| HTTP/3 header order | `:method,:authority,:scheme,:path,sec-ch-ua,sec-ch-ua-mobile,sec-ch-ua-platform,upgrade-ins…` | `:method,:authority,:scheme,:path,sec-ch-ua,sec-ch-ua-mobile,sec-ch-ua-platform,upgrade-ins…` | ✓ |

Random by design (the browser's value among the profile's choices):

- extension order, shuffled per connection: peet tls.ja3, peet tls.ja3_hash, browserleaks-tls ja4_o, browserleaks-tls ja4_ro, browserleaks-tls ja3_hash, browserleaks-tls ja3_text, impersonate-h2 tls.ja3.text, impersonate-h2 tls.ja3.hash, impersonate-h3 tls.ja3.text, impersonate-h3 tls.ja3.hash
- GREASE ECH payload length, one of 144/176/208/240: impersonate-h2 ext ECH payload length
- QUIC transport parameter order, shuffled per connection: impersonate-h3 http3.perk_hash, impersonate-h3 http3.perk_text, impersonate-h3 ext quic_transport_parameters order

Differences:

- peet `tcpip.p0f` (browser only): browser `4:46+?:0:1460:65535,6:mss,nop,ws,nop,nop,ts,sok,eol+1:id-,ecn:0`, mimicry –
- peet `tcpip.tcp_syn.window` (browser only): browser `65535`, mimicry –
- peet `tcpip.tcp_syn.mss` (browser only): browser `1460`, mimicry –
- peet `tcpip.tcp_syn.window_scale` (browser only): browser `6`, mimicry –
- peet `tcpip.tcp_syn.option_order` (browser only): browser `mss,nop,wscale,nop,nop,timestamp,sackOK,eol`, mimicry –
- peet `tcpip.tcp_syn.ttl` (browser only): browser `46`, mimicry –
- peet `tcpip.tcp_syn.df` (browser only): browser `false`, mimicry –
- peet `tcpip.tcp_syn.ecn` (browser only): browser `true`, mimicry –
- impersonate-h2 `http2 header accept-language` (differs): browser `en-US,en;q=0.7`, mimicry `en-US,en;q=0.6`
- impersonate-h3 `http3 header accept-language` (differs): browser `en-US,en;q=0.7`, mimicry `en-US,en;q=0.6`
```

## To do by hand

- Review the changes above; a hand-written section copied from the previous profile is unverified until the e2e tests pass against its inherited or new captures.
- `profiles/evidence/`: add the profile's notes to `profiles.md` (its column, or whose column to read, with inherited rows marked as decision 0035 says), and an entry in `gaps.md` for any new gap pinned.
- Gap tables keyed by profile name (generators' `sampleGaps`, the e2e tests' gap maps) apply to inherited scenarios through `capturesFrom`; a scenario recaptured for this version needs its own entry if the oddity recurs.
