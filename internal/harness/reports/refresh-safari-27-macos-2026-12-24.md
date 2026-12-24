# Refresh of safari-27-macos, 2026-12-24

safari 27.2 on the second Mac, quick mode: refreshed in place. Made by `go run ./cmd/refresh` (staging `.refresh/20261224-020351-31710`).

## Captures

Every capture names safari-27-macos with one user agent, and the browser's version was 27.2 before and after the run.

User agent: `Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15`

| Scenario | Samples | Measured | Estimated |
|---|---|---|---|
| bodiless | 3 | 15s | 1m18s |
| client-hints | 3 | 56s | 3m18s |
| connections | 3 | 11s | 1m3s |
| cookies | 3 | 1s | 2m18s |
| cookies-edge | 3 | 1s | 1m48s |
| cookies-edge2 | 3 | 1s | 1m48s |
| cors | 3 | 19s | 1m48s |
| cors-edge | 3 | 0s | 1m18s |
| cors-edge-cookies | 3 | 0s | 1m18s |
| ech | 3 | 7s | 1m18s |
| explicit-table | 3 | 1s | 42s |
| h2-upload | 3 | 1s | 42s |
| h3-blackhole | 3 | 2m31s | 3m18s |
| h3-broken | 3 | 3m37s | 4m33s |
| h3-discovery | 3 | 2m31s | 3m33s |
| h3-download | 3 | 39s | 2m33s |
| h3-early | 3 | 2m23s | 3m48s |
| h3-page | 3 | 26s | 1m48s |
| h3-resume-table | 3 | 1m41s | 2m33s |
| h3-streams-blocked | 3 | 25s | 1m18s |
| h3-too-early | 3 | 2m23s | 3m48s |
| h3-v2 | 3 | 2m10s | 2m48s |
| h3-vn | 3 | 1m4s | 1m48s |
| headers-order | 3 | 1s | 1m33s |
| hrr | 3 | 5s | 1m3s |
| http1 | 3 | 0s | 42s |
| http1-upload | 3 | 1s | 42s |
| huge-table | 3 | 0s | 42s |
| kinds | 3 | 6s | 1m18s |
| kinds-http1 | 3 | 6s | 1m18s |
| kinds-plain | 3 | 6s | 1m18s |
| large-settings | 3 | 0s | 42s |
| nav-redirect-cs | 3 | 1s | 48s |
| nav-redirect-cs-cookies | 3 | 0s | 48s |
| nav-redirect-form | 3 | 8s | 3m18s |
| nav-redirect-form-cookies | 3 | 6s | 3m18s |
| nav-redirect-http | 3 | 1s | 48s |
| nav-redirect-http-cookies | 3 | 1s | 48s |
| nav-redirect-page | 3 | 2s | 1m18s |
| nav-redirect-page-cookies | 3 | 2s | 1m18s |
| nav-redirect-so | 3 | 0s | 48s |
| nav-redirect-so-cookies | 3 | 0s | 48s |
| nav-redirect-ss | 3 | 0s | 48s |
| nav-redirect-ss-cookies | 3 | 1s | 48s |
| page | 3 | 1s | 42s |
| redirects2 | 3 | 33s | 2m33s |
| redirects2-cookies | 3 | 33s | 2m33s |
| replay-github.com | 3 | 37s | 40s |
| replay-nike.com | 3 | 1m9s | 1m11s |
| replay-nytimes.com | 3 | 1m17s | 1m18s |
| replay-ticketmaster.com | 3 | 1m14s | 1m16s |
| replay-walmart.com | 3 | 1m11s | 1m13s |
| replay-zillow.com | 3 | 56s | 59s |
| resume | 3 | 10s | 1m18s |
| resume-tls12 | 3 | 10s | 1m18s |
| set-cookie | 3 | 1s | 42s |
| slow-idle | 3 | 1m18s | 1m48s |
| small-limits | 3 | 1s | 42s |
| urls | 3 | 2s | 4m48s |
| websocket | 3 | 32s | 6m18s |
| websocket-h2 | 3 | 32s | 6m18s |
| total | | 33m17s | 1h50m59s |

Wall time of the capture run (launches, copies and checks included): 33m19s.

## Inherited scenarios

None: the profile is checked against its own captures only.

## Changes from safari-27-macos

Version strings and the navigation's accept-encoding, rewritten in the previous profile before comparing (`capture.NewRewriter`):

- user-agent: `Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15` → `Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15`
- accept-encoding: `gzip, deflate, br, zstd` → `gzip, deflate, br, zstd`

Lists the browser shuffles on every connection (the QUIC transport parameters, their shuffled versions) are compared as sets.

### Name, version, inheritance

No change.

### From the new captures (cmd/refresh: tls base, http2 preface, headers, http1.headers)

- `headers[1].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `http1.headers[2].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`

### Generated (hellogen: the hello's shape, tls.websocketH1, tls.quic, tls.helloRetry, tls.x25519Reuse, tls.trailingDotSni, tls.clientAuth, http2.openingRecords, http2.goawayReply, http1.uploadRecords; h3gen: quic, http3; kindsgen: kinds, context, variants, emptyBody, clientHints, urls, http3 headers and priorities)

- `context.anonymousConnections`: (none) → `true`
- `http3.discovery.dialDelayMs[0]`: `3` → `1`
- `http3.discovery.dialDelayMs[1]`: `4` → `5`
- `http3.discovery.dialDelayMs[2]`: `4` → `6`
- `http3.discovery.dialDelayMs[3]`: `4` → `7`
- `http3.discovery.dialDelayMs[4]`: `5` → `7`
- `http3.discovery.dialDelayMs[5]`: `6` → `8`
- `http3.discovery.dialDelayMs[6]`: `6` → `8`
- `http3.discovery.dialDelayMs[7]`: `6` → `8`
- `http3.discovery.dialDelayMs[8]`: `6` → `9`
- `http3.discovery.dialDelayMs[9]`: `6` → `9`
- `http3.discovery.dialDelayMs[10]`: `7` → `9`
- `http3.discovery.dialDelayMs[11]`: `7` → `9`
- `http3.discovery.dialDelayMs[12]`: `7` → `10`
- `http3.discovery.dialDelayMs[13]`: `7` → `10`
- `http3.discovery.dialDelayMs[14]`: `7` → `10`
- `http3.discovery.dialDelayMs[15]`: `7` → `10`
- `http3.discovery.dialDelayMs[16]`: `7` → `10`
- `http3.discovery.dialDelayMs[17]`: `8` → `10`
- `http3.discovery.dialDelayMs[18]`: `8` → `10`
- `http3.discovery.dialDelayMs[19]`: `8` → `10`
- `http3.discovery.dialDelayMs[20]`: `8` → `10`
- `http3.discovery.dialDelayMs[21]`: `8` → `10`
- `http3.discovery.dialDelayMs[22]`: `8` → `11`
- `http3.discovery.dialDelayMs[23]`: `9` → `11`
- `http3.discovery.dialDelayMs[24]`: `9` → `11`
- `http3.discovery.dialDelayMs[25]`: `9` → `11`
- `http3.discovery.dialDelayMs[26]`: `10` → `11`
- `http3.discovery.dialDelayMs[27]`: `10` → `12`
- `http3.discovery.dialDelayMs[28]`: `10` → `12`
- `http3.discovery.dialDelayMs[29]`: `10` → `12`
- `http3.discovery.fallback.reconnectMs.max`: `15` → `12`
- `http3.discovery.fallback.reconnectMs.min`: `10` → `11`
- `http3.discovery.fallback.tcpDelayMs.max`: `129` → `111`
- `http3.discovery.fallback.tcpDelayMs.min`: `100` → `101`
- `http3.discovery.resumedDialDelayMs[0]`: `5` → `4`
- `http3.discovery.resumedDialDelayMs[3]`: `6` → `7`
- `http3.discovery.resumedDialDelayMs[5]`: `7` → `8`
- `http3.discovery.resumedDialDelayMs[6]`: `7` → `8`
- `http3.discovery.resumedDialDelayMs[7]`: `7` → `8`
- `http3.discovery.resumedDialDelayMs[8]`: `7` → `8`
- `http3.discovery.resumedDialDelayMs[9]`: `7` → `8`
- `http3.discovery.resumedDialDelayMs[12]`: `8` → `9`
- `http3.discovery.resumedDialDelayMs[13]`: `8` → `9`
- `http3.discovery.resumedDialDelayMs[14]`: `8` → `9`
- `http3.discovery.resumedDialDelayMs[15]`: `8` → `9`
- `http3.discovery.resumedDialDelayMs[16]`: `8` → `9`
- `http3.discovery.resumedDialDelayMs[17]`: `8` → `9`
- `http3.discovery.resumedDialDelayMs[18]`: `8` → `9`
- `http3.discovery.resumedDialDelayMs[19]`: `8` → `9`
- `http3.discovery.resumedDialDelayMs[20]`: `8` → `9`
- `http3.discovery.resumedDialDelayMs[22]`: `9` → `10`
- `http3.discovery.resumedDialDelayMs[23]`: `9` → `10`
- `http3.discovery.resumedDialDelayMs[24]`: `9` → `10`
- `http3.discovery.resumedDialDelayMs[25]`: `9` → `10`
- `http3.discovery.resumedDialDelayMs[26]`: `9` → `10`
- `http3.discovery.resumedDialDelayMs[27]`: `9` → `10`
- `http3.discovery.resumedDialDelayMs[28]`: `9` → `10`
- `http3.discovery.resumedDialDelayMs[29]`: `9` → `10`
- `http3.discovery.resumedDialDelayMs[30]`: `9` → `10`
- `http3.discovery.resumedDialDelayMs[31]`: `9` → `10`
- `http3.discovery.resumedDialDelayMs[32]`: `9` → `11`
- `http3.discovery.resumedDialDelayMs[33]`: `9` → `11`
- `http3.discovery.resumedDialDelayMs[34]`: `9` → `11`
- `http3.discovery.resumedDialDelayMs[35]`: `9` → `11`
- `http3.discovery.resumedDialDelayMs[36]`: `9` → `11`
- `http3.discovery.resumedDialDelayMs[37]`: `9` → `11`
- `http3.discovery.resumedDialDelayMs[38]`: `9` → `11`
- `http3.discovery.resumedDialDelayMs[39]`: `10` → `11`
- `http3.discovery.resumedDialDelayMs[40]`: `10` → `11`
- `http3.discovery.resumedDialDelayMs[41]`: `10` → `11`
- `http3.discovery.resumedDialDelayMs[42]`: `10` → `11`
- `http3.discovery.resumedDialDelayMs[43]`: `10` → `12`
- `http3.discovery.resumedDialDelayMs[44]`: `10` → `12`
- `http3.discovery.resumedDialDelayMs[45]`: `10` → `12`
- `http3.discovery.resumedDialDelayMs[46]`: `10` → `12`
- `http3.discovery.resumedDialDelayMs[47]`: `11` → `12`
- `http3.discovery.resumedDialDelayMs[48]`: `11` → `12`
- `http3.discovery.resumedDialDelayMs[49]`: `11` → `12`
- `http3.discovery.resumedDialDelayMs[50]`: `22` → `18`
- `http3.qpack.huffman`: `"always"` → `"shorter"`
- `http3.uniStreams`: `[{"open":"handshake","type":"control"}]` → `[{"open":"handshake","type":"control"},{"open":"settings","type":"qpack_encoder"}]`
- `kinds.async_script.headers[1].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.async_script.http1[2].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.async_script.variants[0].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.async_script.variants[0].http1[5].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.async_script.variants[1].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.async_script.variants[1].http1[5].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.async_script.variants[2].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.async_script.variants[2].http1[5].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.async_script.variants[3].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.async_script.variants[4].http1[3].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.async_script.variants[5].http1[3].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.async_script.variants[6].http1[1].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.async_script.variants[7].http1[3].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.async_script.variants[8].http1[1].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.async_script.variants[9].http1[1].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.beacon.headers[6].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.beacon.http1[7].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.beacon.variants[0].headers[6].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.beacon.variants[0].http1[7].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.beacon.variants[1].http1[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.beacon.variants[2].http1[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.beacon.variants[3].http1[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.defer_script.headers[1].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.defer_script.http1[2].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.defer_script.variants[0].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.defer_script.variants[0].http1[5].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.defer_script.variants[1].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.defer_script.variants[1].http1[5].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.defer_script.variants[2].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.defer_script.variants[2].http1[5].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.defer_script.variants[3].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.defer_script.variants[4].http1[3].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.defer_script.variants[5].http1[3].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.defer_script.variants[6].http1[1].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.defer_script.variants[7].http1[3].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.defer_script.variants[8].http1[1].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.defer_script.variants[9].http1[1].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.fetch.headers[1].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.fetch.http1[2].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.fetch.variants[0].headers[5].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.fetch.variants[0].http1[6].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.fetch.variants[1].headers[0].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.fetch.variants[1].http1[1].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.fetch.variants[2].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.fetch.variants[2].http1[5].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.fetch.variants[3].crossOriginRedirect`: (none) → `true`
- `kinds.fetch.variants[3].headers`: `[{"name":"accept","value":"*/*"},{"name":"content-type"},{"name":"sec-fetch-site"},{"name":"origin"},{"name":"sec-fetch-mode","value":"cors"},{"name":"user-agent","value":"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"},{"name…` → `[{"name":"user-agent","value":"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"},{"name":"accept","value":"*/*"},{"name":"referer"},{"name":"origin"},{"name":"accept-encoding","value":"gzip, deflate, br, zstd"},{"name":"cookie"}]`
- `kinds.fetch.variants[3].http1`: `[{"name":"Host"},{"name":"Accept","value":"*/*"},{"name":"Content-Type"},{"name":"Sec-Fetch-Site"},{"name":"Origin"},{"name":"Sec-Fetch-Mode","value":"cors"},{"name":"User-Agent","value":"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/6…` → `[{"name":"Host"},{"name":"User-Agent","value":"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"},{"name":"Accept","value":"*/*"},{"name":"Referer"},{"name":"Origin"},{"name":"Accept-Encoding","value":"gzip, deflate, br, zstd"},{"n…`
- `kinds.fetch.variants[3].method`: `"POST"` → (none)
- `kinds.fetch.variants[3].redirected`: (none) → `true`
- `kinds.fetch.variants[4].crossOriginRedirect`: `true` → (none)
- `kinds.fetch.variants[4].headers`: `[{"name":"user-agent","value":"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"},{"name":"accept","value":"*/*"},{"name":"referer"},{"name":"origin"},{"name":"accept-encoding","value":"gzip, deflate, br, zstd"},{"name":"cookie"}…` → `[{"name":"sec-fetch-site"},{"name":"accept","value":"*/*"},{"name":"origin"},{"name":"sec-fetch-mode","value":"cors"},{"name":"user-agent","value":"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"},{"name":"referer"},{"name":"sec-…`
- `kinds.fetch.variants[4].http1`: `[{"name":"Host"},{"name":"User-Agent","value":"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"},{"name":"Accept","value":"*/*"},{"name":"Referer"},{"name":"Origin"},{"name":"Accept-Encoding","value":"gzip, deflate, br, zstd"},{…` → `[{"name":"Host"},{"name":"Sec-Fetch-Site"},{"name":"Accept","value":"*/*"},{"name":"Origin"},{"name":"Sec-Fetch-Mode","value":"cors"},{"name":"User-Agent","value":"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"},{"name":"Referer…`
- `kinds.fetch.variants[4].redirected`: `true` → (none)
- `kinds.fetch.variants[4].site`: `"cross-site"` → `"same-site"`
- `kinds.fetch.variants[5].headers`: `[{"name":"sec-fetch-site"},{"name":"accept","value":"*/*"},{"name":"origin"},{"name":"sec-fetch-mode","value":"cors"},{"name":"user-agent","value":"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"},{"name":"referer"},{"name":"se…` → `[{"name":"accept","value":"*/*"},{"name":"content-type"},{"name":"sec-fetch-site"},{"name":"origin"},{"name":"sec-fetch-mode","value":"cors"},{"name":"user-agent","value":"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"},{"name":…`
- `kinds.fetch.variants[5].http1`: `[{"name":"Host"},{"name":"Sec-Fetch-Site"},{"name":"Accept","value":"*/*"},{"name":"Origin"},{"name":"Sec-Fetch-Mode","value":"cors"},{"name":"User-Agent","value":"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"},{"name":"Refer…` → `[{"name":"Host"},{"name":"Accept","value":"*/*"},{"name":"Content-Type"},{"name":"Sec-Fetch-Site"},{"name":"Origin"},{"name":"Sec-Fetch-Mode","value":"cors"},{"name":"User-Agent","value":"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605…`
- `kinds.fetch.variants[5].method`: (none) → `"POST"`
- `kinds.fetch.variants[6].headers[5].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.fetch.variants[6].http1[6].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.fetch.variants[6].site`: `"same-site"` → `"cross-site"`
- `kinds.fetch.variants[7].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.fetch.variants[8].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.fetch.variants[9].headers[5].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.fetch.variants[10].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.fetch.variants[11].headers[8].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.fetch.variants[12].headers[5].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.fetch.variants[13].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.fetch.variants[14].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.fetch.variants[15].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.fetch.variants[16].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.fetch.variants[17].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.fetch.variants[18].headers[5].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.fetch.variants[19].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.fetch.variants[20].headers`: `[{"name":"accept","value":"*/*"},{"name":"origin"},{"name":"sec-fetch-site"},{"name":"sec-fetch-mode","value":"cors"},{"name":"user-agent","value":"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"},{"name":"referer"},{"name":"se…` → `[{"name":"accept","value":"*/*"},{"name":"content-type"},{"name":"sec-fetch-site"},{"name":"origin"},{"name":"sec-fetch-mode","value":"cors"},{"name":"user-agent","value":"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"},{"name":…`
- `kinds.fetch.variants[20].method`: (none) → `"POST"`
- `kinds.fetch.variants[20].site`: `"same-site"` → `"cross-site"`
- `kinds.fetch.variants[21].headers`: `[{"name":"accept","value":"*/*"},{"name":"content-type"},{"name":"sec-fetch-site"},{"name":"origin"},{"name":"sec-fetch-mode","value":"cors"},{"name":"user-agent","value":"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"},{"name…` → `[{"name":"accept","value":"*/*"},{"name":"content-type"},{"name":"sec-fetch-site"},{"name":"origin"},{"name":"sec-fetch-mode","value":"cors"},{"name":"user-agent","value":"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"},{"name":…`
- `kinds.fetch.variants[21].method`: `"POST"` → `"PATCH"`
- `kinds.fetch.variants[21].originBeforeRedirect`: `true` → (none)
- `kinds.fetch.variants[21].redirected`: `true` → (none)
- `kinds.fetch.variants[22].headers`: `[{"name":"accept","value":"*/*"},{"name":"content-type"},{"name":"sec-fetch-site"},{"name":"origin"},{"name":"sec-fetch-mode","value":"cors"},{"name":"user-agent","value":"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"},{"name…` → `[{"name":"accept","value":"*/*"},{"name":"content-type"},{"name":"sec-fetch-site"},{"name":"origin"},{"name":"sec-fetch-mode","value":"cors"},{"name":"user-agent","value":"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"},{"name":…`
- `kinds.fetch.variants[22].originBeforeRedirect`: (none) → `true`
- `kinds.fetch.variants[22].redirected`: (none) → `true`
- `kinds.fetch.variants[23].headers`: `[{"name":"accept","value":"*/*"},{"name":"content-type"},{"name":"sec-fetch-site"},{"name":"origin"},{"name":"sec-fetch-mode","value":"cors"},{"name":"user-agent","value":"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"},{"name…` → `[{"name":"accept","value":"*/*"},{"name":"sec-fetch-site"},{"name":"origin"},{"name":"sec-fetch-mode","value":"cors"},{"name":"user-agent","value":"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"},{"name":"referer"},{"name":"sec-…`
- `kinds.fetch.variants[23].method`: `"PATCH"` → (none)
- `kinds.fetch.variants[23].methodChangedByRedirect`: (none) → `true`
- `kinds.fetch.variants[24].headers[1].name`: `"sec-fetch-site"` → `"origin"`
- `kinds.fetch.variants[24].headers[2].name`: `"origin"` → `"sec-fetch-site"`
- `kinds.fetch.variants[24].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.fetch.variants[24].methodChangedByRedirect`: `true` → (none)
- `kinds.fetch.variants[24].site`: `"cross-site"` → `"same-site"`
- `kinds.fetch.variants[25].headers[0].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.fetch.variants[26].http1[3].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.fetch.variants[27].http1[1].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.fetch.variants[28].http1[1].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.fetch.variants[29].http1[3].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.fetch.variants[30].http1[1].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.fetch.variants[31].http1[1].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.fetch.variants[32].http1[3].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.fetch.variants[33].http1[1].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.fetch.variants[34].http1[1].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.fetch.variants[35].http1[1].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.font.headers[1].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.font.http1[2].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.font.variants[0].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.font.variants[0].http1[5].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.font.variants[1].http1[1].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.font.variants[2].http1[3].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.font.variants[3].http1[3].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.font.variants[4].http1[3].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.frame.headers[1].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.frame.http1[2].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.frame.variants[0].http1[1].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.frame.variants[1].http1[1].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.frame.variants[2].http1[1].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.image.headers[1].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.image.http1[2].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.image.variants[0].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.image.variants[0].http1[5].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.image.variants[1].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.image.variants[1].http1[5].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.image.variants[2].corsChecked`: `true` → (none)
- `kinds.image.variants[2].crossOriginRedirect`: (none) → `true`
- `kinds.image.variants[2].headers[0].name`: `"sec-fetch-site"` → `"accept"`
- `kinds.image.variants[2].headers[0].value`: (none) → `"image/webp,image/avif,image/jxl,image/heic,image/heic-sequence,video/*;q=0.8,image/png,image/svg+xml,image/*;q=0.8,*/*;q=0.5"`
- `kinds.image.variants[2].headers[1].name`: `"accept"` → `"sec-fetch-site"`
- `kinds.image.variants[2].headers[1].value`: `"image/webp,image/avif,image/jxl,image/heic,image/heic-sequence,video/*;q=0.8,image/png,image/svg+xml,image/*;q=0.8,*/*;q=0.5"` → (none)
- `kinds.image.variants[2].headers[2].name`: `"origin"` → `"priority"`
- `kinds.image.variants[2].headers[2].value`: (none) → `"u=5, i"`
- `kinds.image.variants[2].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.image.variants[2].headers[5].name`: `"referer"` → `"accept-language"`
- `kinds.image.variants[2].headers[5].value`: (none) → `"en-US,en;q=0.9"`
- `kinds.image.variants[2].headers[7].name`: `"accept-language"` → `"referer"`
- `kinds.image.variants[2].headers[7].value`: `"en-US,en;q=0.9"` → (none)
- `kinds.image.variants[2].headers[8].name`: `"priority"` → `"accept-encoding"`
- `kinds.image.variants[2].headers[8].value`: `"u=5, i"` → `"gzip, deflate, br, zstd"`
- `kinds.image.variants[2].headers[9].name`: `"accept-encoding"` → `"cookie"`
- `kinds.image.variants[2].headers[9].value`: `"gzip, deflate, br, zstd"` → (none)
- `kinds.image.variants[2].http1[1].name`: `"Sec-Fetch-Site"` → `"Accept"`
- `kinds.image.variants[2].http1[1].value`: (none) → `"image/webp,image/avif,image/jxl,image/heic,image/heic-sequence,video/*;q=0.8,image/png,image/svg+xml,image/*;q=0.8,*/*;q=0.5"`
- `kinds.image.variants[2].http1[2].name`: `"Accept"` → `"Sec-Fetch-Site"`
- `kinds.image.variants[2].http1[2].value`: `"image/webp,image/avif,image/jxl,image/heic,image/heic-sequence,video/*;q=0.8,image/png,image/svg+xml,image/*;q=0.8,*/*;q=0.5"` → (none)
- `kinds.image.variants[2].http1[3].name`: `"Origin"` → `"Priority"`
- `kinds.image.variants[2].http1[3].value`: (none) → `"u=5, i"`
- `kinds.image.variants[2].http1[5].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.image.variants[2].http1[6].name`: `"Referer"` → `"Accept-Language"`
- `kinds.image.variants[2].http1[6].value`: (none) → `"en-US,en;q=0.9"`
- `kinds.image.variants[2].http1[8].name`: `"Accept-Language"` → `"Referer"`
- `kinds.image.variants[2].http1[8].value`: `"en-US,en;q=0.9"` → (none)
- `kinds.image.variants[2].http1[9].name`: `"Priority"` → `"Accept-Encoding"`
- `kinds.image.variants[2].http1[9].value`: `"u=5, i"` → `"gzip, deflate, br, zstd"`
- `kinds.image.variants[2].http1[10].name`: `"Accept-Encoding"` → `"Cookie"`
- `kinds.image.variants[2].http1[10].value`: `"gzip, deflate, br, zstd"` → (none)
- `kinds.image.variants[2].redirected`: (none) → `true`
- `kinds.image.variants[3].corsChecked`: (none) → `true`
- `kinds.image.variants[3].crossOriginRedirect`: `true` → (none)
- `kinds.image.variants[3].headers[0].name`: `"accept"` → `"sec-fetch-site"`
- `kinds.image.variants[3].headers[0].value`: `"image/webp,image/avif,image/jxl,image/heic,image/heic-sequence,video/*;q=0.8,image/png,image/svg+xml,image/*;q=0.8,*/*;q=0.5"` → (none)
- `kinds.image.variants[3].headers[1].name`: `"sec-fetch-site"` → `"accept"`
- `kinds.image.variants[3].headers[1].value`: (none) → `"image/webp,image/avif,image/jxl,image/heic,image/heic-sequence,video/*;q=0.8,image/png,image/svg+xml,image/*;q=0.8,*/*;q=0.5"`
- `kinds.image.variants[3].headers[2].name`: `"priority"` → `"origin"`
- `kinds.image.variants[3].headers[2].value`: `"u=5, i"` → (none)
- `kinds.image.variants[3].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.image.variants[3].headers[5].name`: `"accept-language"` → `"referer"`
- `kinds.image.variants[3].headers[5].value`: `"en-US,en;q=0.9"` → (none)
- `kinds.image.variants[3].headers[7].name`: `"referer"` → `"accept-language"`
- `kinds.image.variants[3].headers[7].value`: (none) → `"en-US,en;q=0.9"`
- `kinds.image.variants[3].headers[8].name`: `"accept-encoding"` → `"priority"`
- `kinds.image.variants[3].headers[8].value`: `"gzip, deflate, br, zstd"` → `"u=5, i"`
- `kinds.image.variants[3].headers[9].name`: `"cookie"` → `"accept-encoding"`
- `kinds.image.variants[3].headers[9].value`: (none) → `"gzip, deflate, br, zstd"`
- `kinds.image.variants[3].http1[1].name`: `"Accept"` → `"Sec-Fetch-Site"`
- `kinds.image.variants[3].http1[1].value`: `"image/webp,image/avif,image/jxl,image/heic,image/heic-sequence,video/*;q=0.8,image/png,image/svg+xml,image/*;q=0.8,*/*;q=0.5"` → (none)
- `kinds.image.variants[3].http1[2].name`: `"Sec-Fetch-Site"` → `"Accept"`
- `kinds.image.variants[3].http1[2].value`: (none) → `"image/webp,image/avif,image/jxl,image/heic,image/heic-sequence,video/*;q=0.8,image/png,image/svg+xml,image/*;q=0.8,*/*;q=0.5"`
- `kinds.image.variants[3].http1[3].name`: `"Priority"` → `"Origin"`
- `kinds.image.variants[3].http1[3].value`: `"u=5, i"` → (none)
- `kinds.image.variants[3].http1[5].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.image.variants[3].http1[6].name`: `"Accept-Language"` → `"Referer"`
- `kinds.image.variants[3].http1[6].value`: `"en-US,en;q=0.9"` → (none)
- `kinds.image.variants[3].http1[8].name`: `"Referer"` → `"Accept-Language"`
- `kinds.image.variants[3].http1[8].value`: (none) → `"en-US,en;q=0.9"`
- `kinds.image.variants[3].http1[9].name`: `"Accept-Encoding"` → `"Priority"`
- `kinds.image.variants[3].http1[9].value`: `"gzip, deflate, br, zstd"` → `"u=5, i"`
- `kinds.image.variants[3].http1[10].name`: `"Cookie"` → `"Accept-Encoding"`
- `kinds.image.variants[3].http1[10].value`: (none) → `"gzip, deflate, br, zstd"`
- `kinds.image.variants[3].redirected`: `true` → (none)
- `kinds.image.variants[3].site`: `"cross-site"` → `"same-site"`
- `kinds.image.variants[4].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.image.variants[4].http1[5].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.image.variants[4].site`: `"same-site"` → `"cross-site"`
- `kinds.image.variants[5].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.image.variants[6].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.image.variants[7].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.image.variants[8].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.image.variants[9].http1[3].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.image.variants[10].http1[3].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.image.variants[11].http1[1].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.image.variants[12].http1[3].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.image.variants[13].http1[1].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.image.variants[14].http1[1].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.image.variants[15].http1[1].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.image.variants[16].http1[1].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.injected_image.headers[1].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.injected_image.http1[2].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.injected_image.variants[0].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.injected_image.variants[0].http1[5].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.injected_image.variants[1].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.injected_image.variants[1].http1[5].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.injected_image.variants[2].corsChecked`: `true` → (none)
- `kinds.injected_image.variants[2].crossOriginRedirect`: (none) → `true`
- `kinds.injected_image.variants[2].headers[0].name`: `"sec-fetch-site"` → `"accept"`
- `kinds.injected_image.variants[2].headers[0].value`: (none) → `"image/webp,image/avif,image/jxl,image/heic,image/heic-sequence,video/*;q=0.8,image/png,image/svg+xml,image/*;q=0.8,*/*;q=0.5"`
- `kinds.injected_image.variants[2].headers[1].name`: `"accept"` → `"sec-fetch-site"`
- `kinds.injected_image.variants[2].headers[1].value`: `"image/webp,image/avif,image/jxl,image/heic,image/heic-sequence,video/*;q=0.8,image/png,image/svg+xml,image/*;q=0.8,*/*;q=0.5"` → (none)
- `kinds.injected_image.variants[2].headers[2].name`: `"origin"` → `"priority"`
- `kinds.injected_image.variants[2].headers[2].value`: (none) → `"u=5, i"`
- `kinds.injected_image.variants[2].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.injected_image.variants[2].headers[5].name`: `"referer"` → `"accept-language"`
- `kinds.injected_image.variants[2].headers[5].value`: (none) → `"en-US,en;q=0.9"`
- `kinds.injected_image.variants[2].headers[7].name`: `"accept-language"` → `"referer"`
- `kinds.injected_image.variants[2].headers[7].value`: `"en-US,en;q=0.9"` → (none)
- `kinds.injected_image.variants[2].headers[8].name`: `"priority"` → `"accept-encoding"`
- `kinds.injected_image.variants[2].headers[8].value`: `"u=5, i"` → `"gzip, deflate, br, zstd"`
- `kinds.injected_image.variants[2].headers[9].name`: `"accept-encoding"` → `"cookie"`
- `kinds.injected_image.variants[2].headers[9].value`: `"gzip, deflate, br, zstd"` → (none)
- `kinds.injected_image.variants[2].http1[1].name`: `"Sec-Fetch-Site"` → `"Accept"`
- `kinds.injected_image.variants[2].http1[1].value`: (none) → `"image/webp,image/avif,image/jxl,image/heic,image/heic-sequence,video/*;q=0.8,image/png,image/svg+xml,image/*;q=0.8,*/*;q=0.5"`
- `kinds.injected_image.variants[2].http1[2].name`: `"Accept"` → `"Sec-Fetch-Site"`
- `kinds.injected_image.variants[2].http1[2].value`: `"image/webp,image/avif,image/jxl,image/heic,image/heic-sequence,video/*;q=0.8,image/png,image/svg+xml,image/*;q=0.8,*/*;q=0.5"` → (none)
- `kinds.injected_image.variants[2].http1[3].name`: `"Origin"` → `"Priority"`
- `kinds.injected_image.variants[2].http1[3].value`: (none) → `"u=5, i"`
- `kinds.injected_image.variants[2].http1[5].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.injected_image.variants[2].http1[6].name`: `"Referer"` → `"Accept-Language"`
- `kinds.injected_image.variants[2].http1[6].value`: (none) → `"en-US,en;q=0.9"`
- `kinds.injected_image.variants[2].http1[8].name`: `"Accept-Language"` → `"Referer"`
- `kinds.injected_image.variants[2].http1[8].value`: `"en-US,en;q=0.9"` → (none)
- `kinds.injected_image.variants[2].http1[9].name`: `"Priority"` → `"Accept-Encoding"`
- `kinds.injected_image.variants[2].http1[9].value`: `"u=5, i"` → `"gzip, deflate, br, zstd"`
- `kinds.injected_image.variants[2].http1[10].name`: `"Accept-Encoding"` → `"Cookie"`
- `kinds.injected_image.variants[2].http1[10].value`: `"gzip, deflate, br, zstd"` → (none)
- `kinds.injected_image.variants[2].redirected`: (none) → `true`
- `kinds.injected_image.variants[3].corsChecked`: (none) → `true`
- `kinds.injected_image.variants[3].crossOriginRedirect`: `true` → (none)
- `kinds.injected_image.variants[3].headers[0].name`: `"accept"` → `"sec-fetch-site"`
- `kinds.injected_image.variants[3].headers[0].value`: `"image/webp,image/avif,image/jxl,image/heic,image/heic-sequence,video/*;q=0.8,image/png,image/svg+xml,image/*;q=0.8,*/*;q=0.5"` → (none)
- `kinds.injected_image.variants[3].headers[1].name`: `"sec-fetch-site"` → `"accept"`
- `kinds.injected_image.variants[3].headers[1].value`: (none) → `"image/webp,image/avif,image/jxl,image/heic,image/heic-sequence,video/*;q=0.8,image/png,image/svg+xml,image/*;q=0.8,*/*;q=0.5"`
- `kinds.injected_image.variants[3].headers[2].name`: `"priority"` → `"origin"`
- `kinds.injected_image.variants[3].headers[2].value`: `"u=5, i"` → (none)
- `kinds.injected_image.variants[3].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.injected_image.variants[3].headers[5].name`: `"accept-language"` → `"referer"`
- `kinds.injected_image.variants[3].headers[5].value`: `"en-US,en;q=0.9"` → (none)
- `kinds.injected_image.variants[3].headers[7].name`: `"referer"` → `"accept-language"`
- `kinds.injected_image.variants[3].headers[7].value`: (none) → `"en-US,en;q=0.9"`
- `kinds.injected_image.variants[3].headers[8].name`: `"accept-encoding"` → `"priority"`
- `kinds.injected_image.variants[3].headers[8].value`: `"gzip, deflate, br, zstd"` → `"u=5, i"`
- `kinds.injected_image.variants[3].headers[9].name`: `"cookie"` → `"accept-encoding"`
- `kinds.injected_image.variants[3].headers[9].value`: (none) → `"gzip, deflate, br, zstd"`
- `kinds.injected_image.variants[3].http1[1].name`: `"Accept"` → `"Sec-Fetch-Site"`
- `kinds.injected_image.variants[3].http1[1].value`: `"image/webp,image/avif,image/jxl,image/heic,image/heic-sequence,video/*;q=0.8,image/png,image/svg+xml,image/*;q=0.8,*/*;q=0.5"` → (none)
- `kinds.injected_image.variants[3].http1[2].name`: `"Sec-Fetch-Site"` → `"Accept"`
- `kinds.injected_image.variants[3].http1[2].value`: (none) → `"image/webp,image/avif,image/jxl,image/heic,image/heic-sequence,video/*;q=0.8,image/png,image/svg+xml,image/*;q=0.8,*/*;q=0.5"`
- `kinds.injected_image.variants[3].http1[3].name`: `"Priority"` → `"Origin"`
- `kinds.injected_image.variants[3].http1[3].value`: `"u=5, i"` → (none)
- `kinds.injected_image.variants[3].http1[5].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.injected_image.variants[3].http1[6].name`: `"Accept-Language"` → `"Referer"`
- `kinds.injected_image.variants[3].http1[6].value`: `"en-US,en;q=0.9"` → (none)
- `kinds.injected_image.variants[3].http1[8].name`: `"Referer"` → `"Accept-Language"`
- `kinds.injected_image.variants[3].http1[8].value`: (none) → `"en-US,en;q=0.9"`
- `kinds.injected_image.variants[3].http1[9].name`: `"Accept-Encoding"` → `"Priority"`
- `kinds.injected_image.variants[3].http1[9].value`: `"gzip, deflate, br, zstd"` → `"u=5, i"`
- `kinds.injected_image.variants[3].http1[10].name`: `"Cookie"` → `"Accept-Encoding"`
- `kinds.injected_image.variants[3].http1[10].value`: (none) → `"gzip, deflate, br, zstd"`
- `kinds.injected_image.variants[3].redirected`: `true` → (none)
- `kinds.injected_image.variants[3].site`: `"cross-site"` → `"same-site"`
- `kinds.injected_image.variants[4].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.injected_image.variants[4].http1[5].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.injected_image.variants[4].site`: `"same-site"` → `"cross-site"`
- `kinds.injected_image.variants[5].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.injected_image.variants[6].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.injected_image.variants[7].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.injected_image.variants[8].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.injected_image.variants[9].http1[3].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.injected_image.variants[10].http1[3].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.injected_image.variants[11].http1[1].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.injected_image.variants[12].http1[3].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.injected_image.variants[13].http1[1].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.injected_image.variants[14].http1[1].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.injected_image.variants[15].http1[1].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.injected_image.variants[16].http1[1].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.injected_script.headers[1].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.injected_script.http1[2].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.injected_script.variants[0].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.injected_script.variants[0].http1[5].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.injected_script.variants[1].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.injected_script.variants[1].http1[5].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.injected_script.variants[2].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.injected_script.variants[2].http1[5].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.injected_script.variants[3].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.injected_script.variants[4].http1[3].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.injected_script.variants[5].http1[3].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.injected_script.variants[6].http1[1].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.injected_script.variants[7].http1[3].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.injected_script.variants[8].http1[1].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.injected_script.variants[9].http1[1].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.preflight.headers[5].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.preflight.http1[6].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.preflight.variants[0].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.preflight.variants[1].http1[2].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.preflight.variants[2].http1[2].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.preload_font.headers[1].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.preload_font.http1[2].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.preload_font.variants[0].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.preload_font.variants[0].http1[5].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.preload_font.variants[1].http1[1].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.preload_font.variants[2].http1[3].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.preload_font.variants[3].http1[3].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.preload_font.variants[4].http1[3].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.preload_script.headers[1].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.preload_script.http1[2].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.preload_script.variants[0].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.preload_script.variants[0].http1[5].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.preload_script.variants[1].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.preload_script.variants[1].http1[5].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.preload_script.variants[2].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.preload_script.variants[2].http1[5].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.preload_script.variants[3].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.preload_script.variants[4].http1[3].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.preload_script.variants[5].http1[3].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.preload_script.variants[6].http1[1].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.preload_script.variants[7].http1[3].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.preload_script.variants[8].http1[1].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.preload_script.variants[9].http1[1].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.script.headers[1].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.script.http1[2].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.script.variants[0].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.script.variants[0].http1[5].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.script.variants[1].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.script.variants[1].http1[5].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.script.variants[2].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.script.variants[2].http1[5].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.script.variants[3].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.script.variants[4].http1[3].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.script.variants[5].http1[3].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.script.variants[6].http1[1].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.script.variants[7].http1[3].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.script.variants[8].http1[1].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.script.variants[9].http1[1].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.style.headers[1].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.style.http1[2].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.style.variants[0].http1[3].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.style.variants[1].http1[3].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.style.variants[2].http1[3].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.websocket.headers[6].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.websocket.http1[7].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.websocket.variants[0].http1[1].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.xhr.headers[1].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.xhr.http1[2].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.xhr.variants[0].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.xhr.variants[0].http1[5].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.xhr.variants[0].site`: `"cross-site"` → `"same-site"`
- `kinds.xhr.variants[1].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.xhr.variants[1].http1[5].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.xhr.variants[1].site`: `"same-site"` → `"cross-site"`
- `kinds.xhr.variants[2].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.xhr.variants[3].http1[3].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.xhr.variants[4].http1[1].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.xhr.variants[5].http1[1].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `kinds.xhr.variants[6].headers[5].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `quic.ackDelayConstant.max`: `29` → `24`
- `quic.ackDelayConstant.min`: `27` → `9`
- `quic.transportParameters`: `[{"id":"0x01","value":300000},{"id":"0x04","value":16777216},{"id":"0x05","value":2097152},{"id":"0x06","value":2097152},{"id":"0x07","value":2097152},{"id":"0x09","value":8},{"id":"0x0e","value":64},{"id":"0x0f"}]` → `[{"id":"0x01","value":300000},{"id":"0x04","value":16777216},{"id":"0x05","value":2097152},{"id":"0x06","value":2097152},{"id":"0x07","value":2097152},{"id":"0x09","value":8},{"id":"0x0e","value":64},{"id":"0x0f"},{"data":"09","id":"0xff080808","last":true}]`
- `variants[0].headers[5].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `variants[0].http1[6].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `variants[1].headers[5].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `variants[2].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `variants[3].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `variants[4].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `variants[5].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `variants[6].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `variants[7].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `variants[8].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `variants[9].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `variants[10].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `variants[11].headers[8].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `variants[12].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `variants[13].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `variants[14].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `variants[15].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `variants[16].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `variants[17].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `variants[18].headers[5].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `variants[19].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `variants[20].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `variants[21].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `variants[22].headers[8].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `variants[23].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `variants[24].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `variants[25].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `variants[26].headers[4].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `variants[27].headers[8].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `variants[28].headers[3].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `variants[29].headers[5].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `variants[30].headers[3].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `variants[31].headers[3].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `variants[32].http1[1].name`: `"User-Agent"` → `"Upgrade-Insecure-Requests"`
- `variants[32].http1[1].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"1"`
- `variants[32].http1[2].name`: `"Upgrade-Insecure-Requests"` → `"Accept"`
- `variants[32].http1[2].value`: `"1"` → `"text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8"`
- `variants[32].http1[3].name`: `"Accept"` → `"User-Agent"`
- `variants[32].http1[3].value`: `"text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `variants[33].http1[5].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`
- `variants[34].http1[1].name`: `"User-Agent"` → `"Upgrade-Insecure-Requests"`
- `variants[34].http1[1].value`: `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15"` → `"1"`
- `variants[34].http1[2].name`: `"Upgrade-Insecure-Requests"` → `"Accept"`
- `variants[34].http1[2].value`: `"1"` → `"text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8"`
- `variants[34].http1[3].name`: `"Accept"` → `"User-Agent"`
- `variants[34].http1[3].value`: `"text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8"` → `"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"`

### Hand-written, copied from the previous profile

No change.

## Deprecation

No safari profile beyond the newest 5 supported ones; none deprecated.

## Verification

Tests (`MIMICRY_PROFILES=safari-27-macos go test -count=1 ./e2e/ ./cmd/hellogen/ ./cmd/h3gen/ ./cmd/kindsgen/ (harness), go test -count=1 ./profiles/ ./cmd/profilegen/ (library)`, 4m21s): failed: ./e2e/ ./cmd/hellogen/ ./cmd/h3gen/ ./cmd/kindsgen/: exit status 1; again alone: signal: terminated. Output: `.refresh/20261224-020351-31710/safari-mini/tests.log`.

```
--- FAIL: TestHTTP3EdgeMatchesBrowser (0.04s)
--- FAIL: TestHTTP3EdgeMatchesBrowser (0.04s)
    --- FAIL: TestHTTP3EdgeMatchesBrowser/safari-27-macos/h3-resume-table/browser (0.00s)
--- FAIL: TestHTTP3EdgeMatchesBrowser (0.04s)
    --- FAIL: TestHTTP3EdgeMatchesBrowser/safari-27-macos/h3-resume-table/browser (0.00s)
        http3_edge_test.go:124: capture safari-27-macos.h3-resume-table.pagetrace.json.gz exists but is listed missing (h3-resume-table measures QPACK's table on resumption, which Safari never uses)
    http3_edge_test.go:76: safari-27-macos: the dials (resumed false): 9 with BrowserDialDelay, 8 without
    http3_edge_test.go:76: safari-27-macos: the dials (resumed true): 17 with BrowserDialDelay, 17 without
--- FAIL: TestHTTP3MatchesBrowser (0.00s)
--- FAIL: TestHTTP3EdgeMatchesBrowser (0.04s)
    --- FAIL: TestHTTP3EdgeMatchesBrowser/safari-27-macos/h3-resume-table/browser (0.00s)
        http3_edge_test.go:124: capture safari-27-macos.h3-resume-table.pagetrace.json.gz exists but is listed missing (h3-resume-table measures QPACK's table on resumption, which Safari never uses)
    http3_edge_test.go:76: safari-27-macos: the dials (resumed false): 9 with BrowserDialDelay, 8 without
    http3_edge_test.go:76: safari-27-macos: the dials (resumed true): 17 with BrowserDialDelay, 17 without
--- FAIL: TestHTTP3MatchesBrowser (0.00s)
    --- FAIL: TestHTTP3MatchesBrowser/safari-27-macos/h3-page (8.48s)
             got <none>
            want false
        http3_test.go:100: QUIC www.h3-a.test connections:
             got <none>
            want 1
        http3_test.go:1082: listed gap "safari-27-macos/h3-page TCP www.h3-a.test #2 goaway" no longer appears
--- FAIL: TestKindsMatchBrowserTraces (0.06s)
            want false
        http3_test.go:100: QUIC www.h3-a.test connections:
             got <none>
            want 1
        http3_test.go:1082: listed gap "safari-27-macos/h3-page TCP www.h3-a.test #2 goaway" no longer appears
--- FAIL: TestKindsMatchBrowserTraces (0.06s)
    --- FAIL: TestKindsMatchBrowserTraces/safari-27-macos (0.06s)
        http3_test.go:100: QUIC www.h3-a.test connections:
             got <none>
            want 1
        http3_test.go:1082: listed gap "safari-27-macos/h3-page TCP www.h3-a.test #2 goaway" no longer appears
--- FAIL: TestKindsMatchBrowserTraces (0.06s)
    --- FAIL: TestKindsMatchBrowserTraces/safari-27-macos (0.06s)
        --- FAIL: TestKindsMatchBrowserTraces/safari-27-macos/kinds (0.03s)
            kinds_test.go:79: connections, sample 2: beacon.so: mimicry with style-head.so, browser with fetch-omit.so
            kinds_test.go:79: connections, sample 2: beacon.ss: mimicry with script.ss, browser with script-cors.ss
            kinds_test.go:79: connections, sample 2: beacon.cs: mimicry with script-async.cs, browser with script-cors.cs
            kinds_test.go:79: connections, sample 3: beacon.so: mimicry with style-head.so, browser with fetch-omit.so
            kinds_test.go:79: connections, sample 3: beacon.ss: mimicry with script.ss, browser with script-cors.ss
            kinds_test.go:79: connections, sample 3: beacon.cs: mimicry with script-async.cs, browser with script-cors.cs
--- FAIL: TestNavRedirectsMatchBrowser (0.00s)
            kinds_test.go:79: connections, sample 2: beacon.ss: mimicry with script.ss, browser with script-cors.ss
            kinds_test.go:79: connections, sample 2: beacon.cs: mimicry with script-async.cs, browser with script-cors.cs
            kinds_test.go:79: connections, sample 3: beacon.so: mimicry with style-head.so, browser with fetch-omit.so
            kinds_test.go:79: connections, sample 3: beacon.ss: mimicry with script.ss, browser with script-cors.ss
            kinds_test.go:79: connections, sample 3: beacon.cs: mimicry with script-async.cs, browser with script-cors.cs
--- FAIL: TestNavRedirectsMatchBrowser (0.00s)
    --- FAIL: TestNavRedirectsMatchBrowser/safari-27-macos/nav-redirect-click-cookies (0.05s)
        redirects2_test.go:468: /s/submit-308.ss:
             got ["sec-fetch-dest: document" "user-agent: Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15" "accept: text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8" "referer: https://static.navr-a.test:PORT/" "sec-fetch-site: same-site" "sec-fetch-mode: navigate" "accept-language: en-US,en;q=0.9" "priority: u=0, i" "accept-encoding: gzip, deflate, br, zstd" "cookie: rc_navr-a=1"] weight 0
            want ["sec-fetch-dest: document" "user-agent: Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15" "accept: text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8" "referer: https://static.navr-a.test:PORT/" "sec-fetch-site: same-site" "sec-fetch-mode: navigate" "accept-language: en-US,en;q=0.9" "priority: u=0, i" "accept-encoding: gzip, deflate, br, zstd" "cookie: rc_navr-a=1"] weight 0
        redirects2_test.go:468: /s/submit-308.ss-so:
             got ["sec-fetch-dest: document" "user-agent: Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15" "accept: text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8" "referer: https://www.navr-a.test:PORT/p/submit-307.ss-so.hop1" "sec-fetch-site: same-origin" "sec-fetch-mode: navigate" "accept-language: en-US,en;q=0.9" "priority: u=0, i" "accept-encoding: gzip, deflate, br, zstd" "cookie: rc_navr-a=1"] weight 0
            want ["sec-fetch-dest: document" "user-agent: Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15" "accept: text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8" "referer: https://www.navr-a.test:PORT/p/submit-307.ss-so.hop1" "sec-fetch-site: same-origin" "sec-fetch-mode: navigate" "accept-language: en-US,en;q=0.9" "priority: u=0, i" "accept-encoding: gzip, deflate, br, zstd" "cookie: rc_navr-a=1"] weight 0
    --- FAIL: TestNavRedirectsMatchBrowser/safari-27-macos/nav-redirect-click (0.04s)
        redirects2_test.go:468: /s/submit-308.ss:
             got ["sec-fetch-dest: document" "user-agent: Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15" "accept: text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8" "referer: https://static.navr-a.test:PORT/" "sec-fetch-site: same-site" "sec-fetch-mode: navigate" "accept-language: en-US,en;q=0.9" "priority: u=0, i" "accept-encoding: gzip, deflate, br, zstd"] weight 0
            want ["sec-fetch-dest: document" "user-agent: Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15" "accept: text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8" "referer: https://static.navr-a.test:PORT/" "sec-fetch-site: same-site" "sec-fetch-mode: navigate" "accept-language: en-US,en;q=0.9" "priority: u=0, i" "accept-encoding: gzip, deflate, br, zstd"] weight 0
        redirects2_test.go:468: /s/submit-308.ss-so:
             got ["sec-fetch-dest: document" "user-agent: Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15" "accept: text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8" "referer: https://www.navr-a.test:PORT/p/submit-307.ss-so.hop1" "sec-fetch-site: same-origin" "sec-fetch-mode: navigate" "accept-language: en-US,en;q=0.9" "priority: u=0, i" "accept-encoding: gzip, deflate, br, zstd"] weight 0
            want ["sec-fetch-dest: document" "user-agent: Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15" "accept: text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8" "referer: https://www.navr-a.test:PORT/p/submit-307.ss-so.hop1" "sec-fetch-site: same-origin" "sec-fetch-mode: navigate" "accept-language: en-US,en;q=0.9" "priority: u=0, i" "accept-encoding: gzip, deflate, br, zstd"] weight 0
--- FAIL: TestConnectionMatchesBrowserTrace (0.04s)
             got ["sec-fetch-dest: document" "user-agent: Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15" "accept: text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8" "referer: https://static.navr-a.test:PORT/" "sec-fetch-site: same-site" "sec-fetch-mode: navigate" "accept-language: en-US,en;q=0.9" "priority: u=0, i" "accept-encoding: gzip, deflate, br, zstd"] weight 0
            want ["sec-fetch-dest: document" "user-agent: Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15" "accept: text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8" "referer: https://static.navr-a.test:PORT/" "sec-fetch-site: same-site" "sec-fetch-mode: navigate" "accept-language: en-US,en;q=0.9" "priority: u=0, i" "accept-encoding: gzip, deflate, br, zstd"] weight 0
        redirects2_test.go:468: /s/submit-308.ss-so:
             got ["sec-fetch-dest: document" "user-agent: Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15" "accept: text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8" "referer: https://www.navr-a.test:PORT/p/submit-307.ss-so.hop1" "sec-fetch-site: same-origin" "sec-fetch-mode: navigate" "accept-language: en-US,en;q=0.9" "priority: u=0, i" "accept-encoding: gzip, deflate, br, zstd"] weight 0
            want ["sec-fetch-dest: document" "user-agent: Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15" "accept: text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8" "referer: https://www.navr-a.test:PORT/p/submit-307.ss-so.hop1" "sec-fetch-site: same-origin" "sec-fetch-mode: navigate" "accept-language: en-US,en;q=0.9" "priority: u=0, i" "accept-encoding: gzip, deflate, br, zstd"] weight 0
--- FAIL: TestConnectionMatchesBrowserTrace (0.04s)
    --- FAIL: TestConnectionMatchesBrowserTrace/safari-27-macos (0.04s)
            want ["sec-fetch-dest: document" "user-agent: Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0.1 Safari/605.1.15" "accept: text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8" "referer: https://www.navr-a.test:PORT/p/submit-307.ss-so.hop1" "sec-fetch-site: same-origin" "sec-fetch-mode: navigate" "accept-language: en-US,en;q=0.9" "priority: u=0, i" "accept-encoding: gzip, deflate, br, zstd"] weight 0
--- FAIL: TestConnectionMatchesBrowserTrace (0.04s)
    --- FAIL: TestConnectionMatchesBrowserTrace/safari-27-macos (0.04s)
        trace_test.go:150: conn credit increment 5243150, outside the browser's 5275639..5963758 (± one frame)
        trace_test.go:150: conn credit increment 5242880, outside the browser's 5275639..5963758 (± one frame)
        trace_test.go:150: conn credit increment 5242880, outside the browser's 5275639..5963758 (± one frame)
--- FAIL: TestWebSocketsMatchBrowser (0.00s)
--- FAIL: TestConnectionMatchesBrowserTrace (0.04s)
    --- FAIL: TestConnectionMatchesBrowserTrace/safari-27-macos (0.04s)
        trace_test.go:150: conn credit increment 5243150, outside the browser's 5275639..5963758 (± one frame)
        trace_test.go:150: conn credit increment 5242880, outside the browser's 5275639..5963758 (± one frame)
        trace_test.go:150: conn credit increment 5242880, outside the browser's 5275639..5963758 (± one frame)
--- FAIL: TestWebSocketsMatchBrowser (0.00s)
    --- FAIL: TestWebSocketsMatchBrowser/safari-27-macos/proxy-websocket-auth/upfront (0.01s)
    --- FAIL: TestConnectionMatchesBrowserTrace/safari-27-macos (0.04s)
        trace_test.go:150: conn credit increment 5243150, outside the browser's 5275639..5963758 (± one frame)
        trace_test.go:150: conn credit increment 5242880, outside the browser's 5275639..5963758 (± one frame)
        trace_test.go:150: conn credit increment 5242880, outside the browser's 5275639..5963758 (± one frame)
--- FAIL: TestWebSocketsMatchBrowser (0.00s)
    --- FAIL: TestWebSocketsMatchBrowser/safari-27-macos/proxy-websocket-auth/upfront (0.01s)
        --- FAIL: TestWebSocketsMatchBrowser/safari-27-macos/proxy-websocket-auth/upfront/px-h2 (0.00s)
                accept: */*
                accept-language: en-US,en;q=0.9
                priority: u=3, i
                accept-encoding: gzip, deflate, br, zstd
                proxy-authorization: Basic bWltaWNyeTpjYXB0dXJl
                HEADERS flags 0x4
        --- FAIL: TestWebSocketsMatchBrowser/safari-27-macos/proxy-websocket-auth/upfront/px-h1 (0.00s)
                Priority: u=3, i
                Accept-Encoding: gzip, deflate, br, zstd
                Proxy-Authorization: Basic bWltaWNyeTpjYXB0dXJl
                Sec-WebSocket-Key: <key>
                Connection: Upgrade
                Upgrade: websocket
        --- FAIL: TestWebSocketsMatchBrowser/safari-27-macos/proxy-websocket-auth/upfront/px-h1-again (0.00s)
                Priority: u=3, i
                Accept-Encoding: gzip, deflate, br, zstd
                Proxy-Authorization: Basic bWltaWNyeTpjYXB0dXJl
                Sec-WebSocket-Key: <key>
                Connection: Upgrade
                Upgrade: websocket
        --- FAIL: TestWebSocketsMatchBrowser/safari-27-macos/proxy-websocket-auth/upfront/px-plain (0.00s)
                Priority: u=3, i
                Accept-Encoding: gzip, deflate
                Proxy-Authorization: Basic bWltaWNyeTpjYXB0dXJl
                Sec-WebSocket-Key: <key>
                Connection: Upgrade
                Upgrade: websocket
    --- FAIL: TestWebSocketsMatchBrowser/safari-27-macos/proxy-websocket-auth (0.02s)
                Accept-Encoding: gzip, deflate
                Proxy-Authorization: Basic bWltaWNyeTpjYXB0dXJl
                Sec-WebSocket-Key: <key>
                Connection: Upgrade
                Upgrade: websocket
    --- FAIL: TestWebSocketsMatchBrowser/safari-27-macos/proxy-websocket-auth (0.02s)
        --- FAIL: TestWebSocketsMatchBrowser/safari-27-macos/proxy-websocket-auth/px-h2 (0.00s)
                accept: */*
                accept-language: en-US,en;q=0.9
                priority: u=3, i
                accept-encoding: gzip, deflate, br, zstd
                proxy-authorization: Basic bWltaWNyeTpjYXB0dXJl
                HEADERS flags 0x4
        --- FAIL: TestWebSocketsMatchBrowser/safari-27-macos/proxy-websocket-auth/px-h1 (0.00s)
                Priority: u=3, i
                Accept-Encoding: gzip, deflate, br, zstd
                Proxy-Authorization: Basic bWltaWNyeTpjYXB0dXJl
                Sec-WebSocket-Key: <key>
                Connection: Upgrade
                Upgrade: websocket
        --- FAIL: TestWebSocketsMatchBrowser/safari-27-macos/proxy-websocket-auth/px-h1-again (0.00s)
                Priority: u=3, i
                Accept-Encoding: gzip, deflate, br, zstd
                Proxy-Authorization: Basic bWltaWNyeTpjYXB0dXJl
                Sec-WebSocket-Key: <key>
                Connection: Upgrade
                Upgrade: websocket
        --- FAIL: TestWebSocketsMatchBrowser/safari-27-macos/proxy-websocket-auth/px-plain (0.00s)
                Priority: u=3, i
                Accept-Encoding: gzip, deflate
                Proxy-Authorization: Basic bWltaWNyeTpjYXB0dXJl
                Sec-WebSocket-Key: <key>
                Connection: Upgrade
                Upgrade: websocket
FAIL
                Accept-Encoding: gzip, deflate
                Proxy-Authorization: Basic bWltaWNyeTpjYXB0dXJl
                Sec-WebSocket-Key: <key>
                Connection: Upgrade
                Upgrade: websocket
FAIL
FAIL	github.com/roachadam/mimicry/internal/harness/e2e	189.571s
                Upgrade: websocket
FAIL
FAIL	github.com/roachadam/mimicry/internal/harness/e2e	189.571s
ok  	github.com/roachadam/mimicry/internal/harness/cmd/hellogen	11.224s
ok  	github.com/roachadam/mimicry/internal/harness/cmd/h3gen	3.341s
ok  	github.com/roachadam/mimicry/internal/harness/cmd/kindsgen	1.150s
FAIL
again, alone:
```

realcheck (`realcheck -browsers safari -profiles safari-27-macos (on the second Mac)`, 2m11s): ran. Output: `.refresh/20261224-020351-31710/safari-mini/realcheck/compare.md`.

```
# Echo endpoints: browser vs mimicry

## browser-safari-27-macos vs safari-27-macos

| Endpoint | Browser proto (tries) | mimicry proto (tries) | Fields | Same | Random by design | Differ | One side only |
|---|---|---|---|---|---|---|---|
| peet | h2 (1) | h2 (1) | 51 | 49 | 0 | 2 | 0 |
| browserleaks-tls |  (1) |  (1) | 11 | 11 | 0 | 0 | 0 |
| browserleaks-h2 |  (1) |  (1) | 18 | 18 | 0 | 0 | 0 |
| impersonate-h2 | h2 (1) | h2 (1) | 42 | 42 | 0 | 0 | 0 |
| impersonate-h3 | h2 (5) `the echo reported h2, not h3` | h3 (2) | not compared: different protocols | | | | |

| Field | Browser | mimicry | |
|---|---|---|---|
| JA4 | `t13d2013h2_a09f3c656075_7f0f34a4126d` | `t13d2013h2_a09f3c656075_7f0f34a4126d` | ✓ |
| JA3 hash, extensions sorted (JA3N) | `63eaa93caec132011d68ceb96955c1ee` | `63eaa93caec132011d68ceb96955c1ee` | ✓ |
| JA3 hash, as sent | `ecdf4f49dd59effc439639da29186671` | `ecdf4f49dd59effc439639da29186671` | ✓ |
| peetprint hash | `62b834de729e78a9f0ebd1dd099314a7` | `62b834de729e78a9f0ebd1dd099314a7` | ✓ |
| Akamai HTTP/2 | `2:0;3:100;4:2097152;9:1\|10420225\|0\|m,s,a,p` | `2:0;3:100;4:2097152;9:1\|10420225\|0\|m,s,a,p` | ✓ |
| HTTP/2 header order | `:method,:scheme,:authority,:path,sec-fetch-dest,user-agent,accept,sec-fetch-site,sec-fetch…` | `:method,:scheme,:authority,:path,sec-fetch-dest,user-agent,accept,sec-fetch-site,sec-fetch…` | ✓ |
| HTTP/2 HEADERS flags and priority | `{"flags":["EndStream (0x1)","EndHeaders (0x4)"]}` | `{"flags":["EndStream (0x1)","EndHeaders (0x4)"]}` | ✓ |

Random by design (the browser's value among the profile's choices):


Differences:

- peet `tcpip.p0f` (differs): browser `4:46+?:0:1460:65535,6:mss,nop,ws,nop,nop,ts,sok,eol+1:df,ecn:0`, mimicry `4:46+?:0:1460:65535,6:mss,nop,ws,nop,nop,ts,sok,eol+1:id-,ecn:0`
- peet `tcpip.tcp_syn.df` (differs): browser `true`, mimicry `false`
```

## To do by hand

- Review the changes above; a hand-written section copied from the previous profile is unverified until the e2e tests pass against its inherited or new captures.
- `profiles/evidence/`: add the profile's notes to `profiles.md` (its column, or whose column to read, with inherited rows marked as decision 0035 says), and an entry in `gaps.md` for any new gap pinned.
