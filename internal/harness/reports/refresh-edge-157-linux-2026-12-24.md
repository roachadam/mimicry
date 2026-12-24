# Refresh of edge-157-linux, 2026-12-24

edge 157.0.4341.60 on the Linux machine (WSL2 on the Windows PC), full set: new profile, copied from edge-157-macos, the first edge profile on linux (nothing inherited). Made by `go run ./cmd/refresh` (staging `.refresh/20261224-024143-38913`).

## Captures

Every capture names edge-157-linux with one user agent, and the browser's version was 157.0.4341.60 before and after the run.

User agent: `Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/157.0.0.0 Safari/537.36 Edg/157.0.0.0`

| Scenario | Samples | Measured | Estimated |
|---|---|---|---|
| page | 3 | 30s | 57s |
| set-cookie | 3 | 30s | 57s |
| large-settings | 3 | 30s | 57s |
| small-limits | 3 | 30s | 57s |
| huge-table | 3 | 30s | 57s |
| explicit-table | 3 | 30s | 57s |
| slow-idle | 3 | 1m33s | 2m3s |
| http1 | 3 | 30s | 57s |
| http1-upload | 3 | 31s | 57s |
| h2-upload | 3 | 30s | 57s |
| proxy-connect | 3 | 16s | 57s |
| proxy-socks5 | 3 | 16s | 57s |
| proxy-socks4 | 3 | 16s | 57s |
| proxy-plain | 3 | 15s | 57s |
| proxy-auth | 3 | 25s | 1m33s |
| proxy-plain-auth | 3 | 17s | 57s |
| proxy-https | 3 | 16s | 57s |
| proxy-https-h1 | 3 | 16s | 57s |
| proxy-https-auth | 3 | 25s | 1m33s |
| proxy-https-h1-auth | 3 | 25s | 1m33s |
| kinds | 3 | 30s | 1m33s |
| kinds-http1 | 3 | 21s | 1m33s |
| kinds-plain | 3 | 25s | 1m33s |
| cors | 3 | 34s | 2m3s |
| cookies | 3 | 30s | 2m33s |
| resume | 3 | 24s | 1m33s |
| resume-tls12 | 3 | 24s | 1m33s |
| cookies-edge | 3 | 31s | 2m3s |
| cors-edge | 3 | 30s | 1m33s |
| cors-edge-cookies | 3 | 30s | 1m33s |
| connections | 3 | 26s | 1m18s |
| headers-order | 3 | 31s | 1m48s |
| cookies-edge2 | 3 | 30s | 2m3s |
| redirects2 | 3 | 30s | 2m48s |
| redirects2-cookies | 3 | 25s | 2m48s |
| nav-redirect-so | 3 | 30s | 1m3s |
| nav-redirect-ss | 3 | 30s | 1m3s |
| nav-redirect-cs | 3 | 30s | 1m3s |
| nav-redirect-http | 3 | 30s | 1m3s |
| nav-redirect-page | 3 | 31s | 1m33s |
| nav-redirect-form | 3 | 22s | 3m33s |
| nav-redirect-click | 3 | 32s | 6m33s |
| nav-redirect-so-cookies | 3 | 30s | 1m3s |
| nav-redirect-ss-cookies | 3 | 30s | 1m3s |
| nav-redirect-cs-cookies | 3 | 30s | 1m3s |
| nav-redirect-http-cookies | 3 | 30s | 1m3s |
| nav-redirect-page-cookies | 3 | 31s | 1m33s |
| nav-redirect-form-cookies | 3 | 22s | 3m33s |
| nav-redirect-click-cookies | 3 | 32s | 6m33s |
| websocket | 3 | 1m56s | 6m33s |
| websocket-h2 | 3 | 27s | 6m33s |
| proxy-websocket | 3 | 34s | 3m33s |
| proxy-websocket-auth | 3 | 35s | 3m33s |
| proxy-websocket-socks5 | 3 | 27s | 3m33s |
| h3-discovery | 3 | 2m46s | 3m48s |
| h3-page | 3 | 39s | 2m3s |
| h3-blackhole | 3 | 2m45s | 3m33s |
| hrr | 3 | 20s | 1m18s |
| ech | 3 | 21s | 1m33s |
| urls | 3 | 32s | 5m3s |
| client-cert-ec | 3 | 25s | 9m33s |
| client-cert-rsa | 3 | 25s | 9m33s |
| client-cert-ec-tls12 | 3 | 25s | 9m33s |
| client-cert-rsa-tls12 | 3 | 25s | 9m33s |
| replay-github.com | 3 | 52s | 55s |
| replay-nike.com | 3 | 1m24s | 1m26s |
| replay-nytimes.com | 3 | 1m32s | 1m33s |
| replay-ticketmaster.com | 3 | 1m29s | 1m31s |
| replay-walmart.com | 3 | 1m26s | 1m28s |
| replay-zillow.com | 3 | 1m11s | 1m14s |
| h3-discovery.local-roots | 3 | 2m46s | 3m48s |
| h3-page.local-roots | 3 | 39s | 2m3s |
| h3-broken.local-roots | 3 | 3m52s | 4m48s |
| h3-v2.local-roots | 3 | 2m25s | 3m3s |
| h3-vn.local-roots | 3 | 1m18s | 2m3s |
| h3-download.local-roots | 3 | 54s | 2m48s |
| h3-early.local-roots | 3 | 2m48s | 4m3s |
| h3-too-early.local-roots | 3 | 2m53s | 4m3s |
| h3-resume-table.local-roots | 3 | 2m6s | 2m48s |
| h3-streams-blocked.local-roots | 3 | 40s | 1m33s |
| bodiless.local-roots | 3 | 40s | 1m33s |
| ech-h3.local-roots | 3 | 20s | 1m18s |
| client-hints.local-roots | 3 | 1m10s | 3m33s |
| total | | 1h7m11s | 3h26m38s |

Wall time of the capture run (launches, copies and checks included): 1h7m21s.

## Inherited scenarios

None: the profile is checked against its own captures only.

## Changes from edge-157-macos

Version strings and the navigation's accept-encoding, rewritten in the previous profile before comparing (`capture.NewRewriter`):

- user-agent: `Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/157.0.0.0 Safari/537.36 Edg/157.0.0.0` → `Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/157.0.0.0 Safari/537.36 Edg/157.0.0.0`
- sec-ch-ua: `"Not-A.Brand";v="99", "Microsoft Edge";v="157", "Chromium";v="157"` → `"Not-A.Brand";v="99", "Microsoft Edge";v="157", "Chromium";v="157"`
- accept-encoding: `gzip, deflate, br, zstd` → `gzip, deflate, br, zstd`

Lists the browser shuffles on every connection (the QUIC transport parameters, their shuffled versions) are compared as sets.

### Name, version, inheritance

- `name`: `"edge-157-macos"` → `"edge-157-linux"`
- `platform`: `"macos"` → `"linux"`

### From the new captures (cmd/refresh: tls base, http2 preface, headers, http1.headers)

- `headers[3].value`: `"\"macOS\""` → `"\"Linux\""`
- `http1.headers[5].value`: `"\"macOS\""` → `"\"Linux\""`
- `tls.realEch.altSvcIgnored`: (none) → `true`
- `tls.realEch.inner.extensions[0].type`: `"0xfe0d"` → `"0x0000"`
- `tls.realEch.inner.extensions[2].type`: `"0x0000"` → `"0xfe0d"`

### Generated (hellogen: the hello's shape, tls.websocketH1, tls.quic, tls.helloRetry, tls.x25519Reuse, tls.trailingDotSni, tls.clientAuth, http2.openingRecords, http2.goawayReply, http1.uploadRecords; h3gen: quic, http3; kindsgen: kinds, context, variants, emptyBody, clientHints, urls, http3 headers and priorities)

- `clientHints.chromiumFullVersion`: `"157.0.8103.39"` → `"157.0.8103.80"`
- `clientHints.fullVersion`: `"157.0.4341.42"` → `"157.0.4341.60"`
- `clientHints.machine.arch`: `"arm"` → `"x86"`
- `clientHints.machine.colorScheme`: `"dark"` → `"light"`
- `clientHints.machine.downlink`: `1.6` → `1.55`
- `clientHints.machine.dpr`: `2` → `1`
- `clientHints.machine.platformVersion`: `"26.2.0"` → `""`
- `clientHints.machine.reducedMotion`: `"reduce"` → `"no-preference"`
- `clientHints.machine.reducedTransparency`: `"reduce"` → `"no-preference"`
- `clientHints.machine.viewportHeight`: `1198` → `976`
- `clientHints.machine.viewportWidth`: `1192` → `937`
- `http3.discovery.fallback.tcpDelayMs.max`: `315` → `303`
- `http3.discovery.fallback.tcpDelayMs.min`: `313` → `302`
- `http3.discovery.resumedDialDelayMs`: (none) → `[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,2,2,2,2,13]`
- `kinds.async_script.headers[1].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.async_script.http1[3].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.async_script.variants[0].headers[1].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.beacon.headers[1].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.beacon.http1[3].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.defer_script.headers[1].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.defer_script.http1[3].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.defer_script.variants[0].headers[1].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.fetch.headers[1].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.fetch.http1[3].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.fetch.variants[0].headers[0].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.fetch.variants[0].http1[2].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.fetch.variants[1].headers[0].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.fetch.variants[1].http1[2].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.fetch.variants[2].headers[1].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.fetch.variants[3].headers[0].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.fetch.variants[4].headers[1].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.fetch.variants[5].headers[0].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.fetch.variants[6].headers[0].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.fetch.variants[7].headers[1].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.fetch.variants[8].headers[0].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.fetch.variants[9].headers[1].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.fetch.variants[10].headers[1].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.fetch.variants[11].headers[1].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.fetch.variants[12].headers[0].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.fetch.variants[13].headers[0].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.fetch.variants[14].headers[0].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.font.headers[1].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.font.http1[3].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.frame.headers[2].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.frame.http1[4].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.image.headers[1].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.image.http1[3].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.image.variants[0].headers[0].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.image.variants[0].http1[2].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.image.variants[1].headers[0].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.image.variants[1].http1[2].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.image.variants[2].headers[0].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.image.variants[3].headers[0].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.image.variants[4].headers[0].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.image.variants[5].headers[1].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.injected_image.headers[1].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.injected_image.http1[3].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.injected_image.variants[0].headers[0].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.injected_image.variants[0].http1[2].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.injected_image.variants[1].headers[0].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.injected_image.variants[1].http1[2].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.injected_image.variants[2].headers[0].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.injected_image.variants[3].headers[0].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.injected_image.variants[4].headers[0].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.injected_image.variants[5].headers[1].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.injected_script.headers[1].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.injected_script.http1[3].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.injected_script.variants[0].headers[1].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.preload_font.headers[1].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.preload_font.http1[3].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.preload_script.headers[1].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.preload_script.http1[3].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.preload_script.variants[0].headers[1].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.script.headers[1].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.script.http1[3].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.script.variants[0].headers[1].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.style.headers[0].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.style.http1[2].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.xhr.headers[0].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.xhr.http1[2].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.xhr.variants[0].headers[0].value`: `"\"macOS\""` → `"\"Linux\""`
- `kinds.xhr.variants[4].headers[1].value`: `"\"macOS\""` → `"\"Linux\""`
- `quic.crypto.head.max`: `86` → `84`
- `variants[0].headers[4].value`: `"\"macOS\""` → `"\"Linux\""`
- `variants[0].http1[6].value`: `"\"macOS\""` → `"\"Linux\""`
- `variants[1].headers[4].value`: `"\"macOS\""` → `"\"Linux\""`
- `variants[2].headers[10].value`: `"\"macOS\""` → `"\"Linux\""`
- `variants[3].headers[13].value`: `"\"macOS\""` → `"\"Linux\""`
- `variants[4].headers[9].value`: `"\"macOS\""` → `"\"Linux\""`
- `variants[5].headers[10].value`: `"\"macOS\""` → `"\"Linux\""`
- `variants[6].headers[13].value`: `"\"macOS\""` → `"\"Linux\""`
- `variants[7].headers[9].value`: `"\"macOS\""` → `"\"Linux\""`
- `variants[8].headers[10].value`: `"\"macOS\""` → `"\"Linux\""`
- `variants[9].headers[13].value`: `"\"macOS\""` → `"\"Linux\""`
- `variants[10].headers[10].value`: `"\"macOS\""` → `"\"Linux\""`
- `variants[11].headers[13].value`: `"\"macOS\""` → `"\"Linux\""`
- `variants[12].headers[9].value`: `"\"macOS\""` → `"\"Linux\""`
- `variants[13].headers[9].value`: `"\"macOS\""` → `"\"Linux\""`
- `variants[14].headers[9].value`: `"\"macOS\""` → `"\"Linux\""`
- `variants[15].headers[9].value`: `"\"macOS\""` → `"\"Linux\""`
- `variants[16].headers[10].value`: `"\"macOS\""` → `"\"Linux\""`
- `variants[17].headers[13].value`: `"\"macOS\""` → `"\"Linux\""`
- `variants[18].headers[4].value`: `"\"macOS\""` → `"\"Linux\""`
- `variants[19].headers[10].value`: `"\"macOS\""` → `"\"Linux\""`
- `variants[20].headers[13].value`: `"\"macOS\""` → `"\"Linux\""`
- `variants[21].headers[10].value`: `"\"macOS\""` → `"\"Linux\""`
- `variants[22].headers[13].value`: `"\"macOS\""` → `"\"Linux\""`
- `variants[23].headers[9].value`: `"\"macOS\""` → `"\"Linux\""`
- `variants[24].headers[9].value`: `"\"macOS\""` → `"\"Linux\""`
- `variants[25].headers[9].value`: `"\"macOS\""` → `"\"Linux\""`
- `variants[26].headers[10].value`: `"\"macOS\""` → `"\"Linux\""`
- `variants[27].headers[13].value`: `"\"macOS\""` → `"\"Linux\""`
- `variants[28].headers[9].value`: `"\"macOS\""` → `"\"Linux\""`
- `variants[29].headers[9].value`: `"\"macOS\""` → `"\"Linux\""`
- `variants[30].headers[9].value`: `"\"macOS\""` → `"\"Linux\""`
- `variants[31].headers[9].value`: `"\"macOS\""` → `"\"Linux\""`

### Hand-written, copied from the previous profile

No change.

## Deprecation

No edge profile beyond the newest 5 supported ones; none deprecated.

## Verification

Tests (`MIMICRY_PROFILES=edge-157-linux go test -count=1 ./e2e/ ./cmd/hellogen/ ./cmd/h3gen/ ./cmd/kindsgen/ (harness), go test -count=1 ./profiles/ ./cmd/profilegen/ (library)`, 5m39s): failed: ./e2e/ ./cmd/hellogen/ ./cmd/h3gen/ ./cmd/kindsgen/: exit status 1; again alone: exit status 1. Output: `.refresh/20261224-024143-38913/edge-linux/tests.log`.

```
--- FAIL: TestHeadersOrderMatchesBrowser (0.03s)
--- FAIL: TestHeadersOrderMatchesBrowser (0.03s)
    --- FAIL: TestHeadersOrderMatchesBrowser/edge-157-linux (0.03s)
        headersorder_test.go:161: letters-rev.xhr.h1:
             got ["Host: h1.kinds-a.test:PORT" "Connection: keep-alive" "sec-ch-ua-platform: \"Linux\"" "j: 1" "o: 1" "e: 1" "d: 1" "k: 1" "b: 1" "sec-ch-ua: \"Not-A.Brand\";v=\"99\", \"Microsoft Edge\";v=\"157\", \"Chromium\";v=\"157\"" "p: 1" "sec-ch-ua-mobile: ?0" "f: 1" "v: 1" "u: 1" "z: 1" "w: 1" "a: 1" "q: 1" "l: 1" "r: 1" "s: 1" "c: 1" "x: 1" "y: 1" "i: 1" "m: 1" "n: 1" "g: 1" "User-Agent: Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/157.0.0.0 Safari/537.36 Edg/157.0.0.0" "t: 1" "h: 1" "Accept: */*" "Origin: https://www.kinds-a.test:PORT" "Sec-Fetch-Site: same-site" "Sec-Fetch-Mode: cors" "Sec-Fetch-Dest: empty" "Referer: https://www.kinds-a.test:PORT/" "Accept-Encoding: gzip, deflate, br, zstd" "Accept-Language: en-US,en;q=0.9"]
            want ["Host: h1.kinds-a.test:PORT" "Connection: keep-alive" "sec-ch-ua-platform: \"Linux\"" "j: 1" "o: 1" "p: 1" "e: 1" "k: 1" "b: 1" "d: 1" "sec-ch-ua: \"Not-A.Brand\";v=\"99\", \"Microsoft Edge\";v=\"157\", \"Chromium\";v=\"157\"" "sec-ch-ua-mobile: ?0" "f: 1" "v: 1" "u: 1" "z: 1" "w: 1" "a: 1" "q: 1" "l: 1" "s: 1" "r: 1" "c: 1" "x: 1" "y: 1" "i: 1" "m: 1" "n: 1" "g: 1" "User-Agent: Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/157.0.0.0 Safari/537.36 Edg/157.0.0.0" "t: 1" "h: 1" "Accept: */*" "Origin: https://www.kinds-a.test:PORT" "Sec-Fetch-Site: same-site" "Sec-Fetch-Mode: cors" "Sec-Fetch-Dest: empty" "Referer: https://www.kinds-a.test:PORT/" "Accept-Encoding: gzip, deflate, br, zstd" "Accept-Language: en-US,en;q=0.9"]
        headersorder_test.go:161: around-rev.xhr.h1:
             got ["Host: h1.kinds-a.test:PORT" "Connection: keep-alive" "content-m: 1" "hostz: 1" "o: 1" "p: 1" "sec-ch-ua: \"Not-A.Brand\";v=\"99\", \"Microsoft Edge\";v=\"157\", \"Chromium\";v=\"157\"" "sec-ch-ua-mobile: ?0" "v: 1" "originz: 1" "pragmaz: 1" "accept-f: 1" "content-z: 1" "r: 1" "0: 1" "s: 1" "co: 1" "connectionz: 1" "accept-a: 1" "secz: 1" "t: 1" "user-agentz: 1" "sec-ch-ua-platform: \"Linux\"" "b: 1" "zzz: 1" "u: 1" "sec: 1" "a: 1" "refererz: 1" "x: 1" "tez: 1" "priorityz: 1" "cache-controlz: 1" "cookiez: 1" "User-Agent: Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/157.0.0.0 Safari/537.36 Edg/157.0.0.0" "accept-m: 1" "h: 1" "Accept: */*" "Origin: https://www.kinds-a.test:PORT" "Sec-Fetch-Site: same-site" "Sec-Fetch-Mode: cors" "Sec-Fetch-Dest: empty" "Referer: https://www.kinds-a.test:PORT/" "Accept-Encoding: gzip, deflate, br, zstd" "Accept-Language: en-US,en;q=0.9"]
            want ["Host: h1.kinds-a.test:PORT" "Connection: keep-alive" "content-m: 1" "hostz: 1" "o: 1" "p: 1" "sec-ch-ua: \"Not-A.Brand\";v=\"99\", \"Microsoft Edge\";v=\"157\", \"Chromium\";v=\"157\"" "sec-ch-ua-mobile: ?0" "v: 1" "originz: 1" "pragmaz: 1" "accept-f: 1" "s: 1" "r: 1" "0: 1" "content-z: 1" "co: 1" "connectionz: 1" "secz: 1" "accept-a: 1" "t: 1" "user-agentz: 1" "sec-ch-ua-platform: \"Linux\"" "b: 1" "zzz: 1" "u: 1" "sec: 1" "a: 1" "refererz: 1" "x: 1" "tez: 1" "priorityz: 1" "cookiez: 1" "cache-controlz: 1" "User-Agent: Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/157.0.0.0 Safari/537.36 Edg/157.0.0.0" "accept-m: 1" "h: 1" "Accept: */*" "Origin: https://www.kinds-a.test:PORT" "Sec-Fetch-Site: same-site" "Sec-Fetch-Mode: cors" "Sec-Fetch-Dest: empty" "Referer: https://www.kinds-a.test:PORT/" "Accept-Encoding: gzip, deflate, br, zstd" "Accept-Language: en-US,en;q=0.9"]
--- FAIL: TestHTTP3DownloadMatchesBrowser (0.00s)
             got ["Host: h1.kinds-a.test:PORT" "Connection: keep-alive" "sec-ch-ua-platform: \"Linux\"" "j: 1" "o: 1" "e: 1" "d: 1" "k: 1" "b: 1" "sec-ch-ua: \"Not-A.Brand\";v=\"99\", \"Microsoft Edge\";v=\"157\", \"Chromium\";v=\"157\"" "p: 1" "sec-ch-ua-mobile: ?0" "f: 1" "v: 1" "u: 1" "z: 1" "w: 1" "a: 1" "q: 1" "l: 1" "r: 1" "s: 1" "c: 1" "x: 1" "y: 1" "i: 1" "m: 1" "n: 1" "g: 1" "User-Agent: Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/157.0.0.0 Safari/537.36 Edg/157.0.0.0" "t: 1" "h: 1" "Accept: */*" "Origin: https://www.kinds-a.test:PORT" "Sec-Fetch-Site: same-site" "Sec-Fetch-Mode: cors" "Sec-Fetch-Dest: empty" "Referer: https://www.kinds-a.test:PORT/" "Accept-Encoding: gzip, deflate, br, zstd" "Accept-Language: en-US,en;q=0.9"]
            want ["Host: h1.kinds-a.test:PORT" "Connection: keep-alive" "sec-ch-ua-platform: \"Linux\"" "j: 1" "o: 1" "p: 1" "e: 1" "k: 1" "b: 1" "d: 1" "sec-ch-ua: \"Not-A.Brand\";v=\"99\", \"Microsoft Edge\";v=\"157\", \"Chromium\";v=\"157\"" "sec-ch-ua-mobile: ?0" "f: 1" "v: 1" "u: 1" "z: 1" "w: 1" "a: 1" "q: 1" "l: 1" "s: 1" "r: 1" "c: 1" "x: 1" "y: 1" "i: 1" "m: 1" "n: 1" "g: 1" "User-Agent: Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/157.0.0.0 Safari/537.36 Edg/157.0.0.0" "t: 1" "h: 1" "Accept: */*" "Origin: https://www.kinds-a.test:PORT" "Sec-Fetch-Site: same-site" "Sec-Fetch-Mode: cors" "Sec-Fetch-Dest: empty" "Referer: https://www.kinds-a.test:PORT/" "Accept-Encoding: gzip, deflate, br, zstd" "Accept-Language: en-US,en;q=0.9"]
        headersorder_test.go:161: around-rev.xhr.h1:
             got ["Host: h1.kinds-a.test:PORT" "Connection: keep-alive" "content-m: 1" "hostz: 1" "o: 1" "p: 1" "sec-ch-ua: \"Not-A.Brand\";v=\"99\", \"Microsoft Edge\";v=\"157\", \"Chromium\";v=\"157\"" "sec-ch-ua-mobile: ?0" "v: 1" "originz: 1" "pragmaz: 1" "accept-f: 1" "content-z: 1" "r: 1" "0: 1" "s: 1" "co: 1" "connectionz: 1" "accept-a: 1" "secz: 1" "t: 1" "user-agentz: 1" "sec-ch-ua-platform: \"Linux\"" "b: 1" "zzz: 1" "u: 1" "sec: 1" "a: 1" "refererz: 1" "x: 1" "tez: 1" "priorityz: 1" "cache-controlz: 1" "cookiez: 1" "User-Agent: Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/157.0.0.0 Safari/537.36 Edg/157.0.0.0" "accept-m: 1" "h: 1" "Accept: */*" "Origin: https://www.kinds-a.test:PORT" "Sec-Fetch-Site: same-site" "Sec-Fetch-Mode: cors" "Sec-Fetch-Dest: empty" "Referer: https://www.kinds-a.test:PORT/" "Accept-Encoding: gzip, deflate, br, zstd" "Accept-Language: en-US,en;q=0.9"]
            want ["Host: h1.kinds-a.test:PORT" "Connection: keep-alive" "content-m: 1" "hostz: 1" "o: 1" "p: 1" "sec-ch-ua: \"Not-A.Brand\";v=\"99\", \"Microsoft Edge\";v=\"157\", \"Chromium\";v=\"157\"" "sec-ch-ua-mobile: ?0" "v: 1" "originz: 1" "pragmaz: 1" "accept-f: 1" "s: 1" "r: 1" "0: 1" "content-z: 1" "co: 1" "connectionz: 1" "secz: 1" "accept-a: 1" "t: 1" "user-agentz: 1" "sec-ch-ua-platform: \"Linux\"" "b: 1" "zzz: 1" "u: 1" "sec: 1" "a: 1" "refererz: 1" "x: 1" "tez: 1" "priorityz: 1" "cookiez: 1" "cache-controlz: 1" "User-Agent: Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/157.0.0.0 Safari/537.36 Edg/157.0.0.0" "accept-m: 1" "h: 1" "Accept: */*" "Origin: https://www.kinds-a.test:PORT" "Sec-Fetch-Site: same-site" "Sec-Fetch-Mode: cors" "Sec-Fetch-Dest: empty" "Referer: https://www.kinds-a.test:PORT/" "Accept-Encoding: gzip, deflate, br, zstd" "Accept-Language: en-US,en;q=0.9"]
--- FAIL: TestHTTP3DownloadMatchesBrowser (0.00s)
    --- FAIL: TestHTTP3DownloadMatchesBrowser/edge-157-linux (12.52s)
        http3_download_test.go:66: plans checked against the wire: map[HTTP/2.0:2 HTTP/3.0:7], 8 with the protocol decided before sending
        http3_download_test.go:80: mimicry: 3672 of 3689 ACKs during the bulk receive acknowledge every 10 new packets (99.5%), 9.98 on average, 6 out of order at 6 gaps left out; the server updated its keys 1 times, the client 1
        http3_download_test.go:81: MAX_STREAM_DATA: mimicry's increase 1 of 16 is 3146070; the browser's are 3147696–3203320
        http3_download_test.go:81: MAX_STREAM_DATA: mimicry raised it 16 times by 3146070–3146590 (median 3146280); the browser 48 times over 3 samples, by 3147696–3203320
        http3_download_test.go:84: MAX_DATA: mimicry's increase 1 of 6 is 7864461; the browser's are 7866710–7919914
        http3_download_test.go:84: MAX_DATA: mimicry raised it 6 times by 7864461–7865706 (median 7865700); the browser 18 times over 3 samples, by 7866710–7919914
--- FAIL: TestHTTP3EdgeMatchesBrowser (0.06s)
        http3_download_test.go:80: mimicry: 3672 of 3689 ACKs during the bulk receive acknowledge every 10 new packets (99.5%), 9.98 on average, 6 out of order at 6 gaps left out; the server updated its keys 1 times, the client 1
        http3_download_test.go:81: MAX_STREAM_DATA: mimicry's increase 1 of 16 is 3146070; the browser's are 3147696–3203320
        http3_download_test.go:81: MAX_STREAM_DATA: mimicry raised it 16 times by 3146070–3146590 (median 3146280); the browser 48 times over 3 samples, by 3147696–3203320
        http3_download_test.go:84: MAX_DATA: mimicry's increase 1 of 6 is 7864461; the browser's are 7866710–7919914
        http3_download_test.go:84: MAX_DATA: mimicry raised it 6 times by 7864461–7865706 (median 7865700); the browser 18 times over 3 samples, by 7866710–7919914
--- FAIL: TestHTTP3EdgeMatchesBrowser (0.06s)
    --- FAIL: TestHTTP3EdgeMatchesBrowser/edge-157-linux/h3-resume-table/browser (33.56s)
        http3_edge_test.go:155: edge request /h3/pair-a.so delay ms: 9 (browser 0..2)
        http3_edge_test.go:155: edge request /h3/pair-b.so delay ms: 9 (browser 0..1)
        http3_edge_test.go:155: edge request /h3/resume1.so delay ms: 7 (browser 1..2)
        http3_edge_test.go:155: edge request /h3/resume2.so delay ms: 7 (browser 1..2)
        http3_edge_test.go:155: edge request /h3/warm.so delay ms: 0 (browser 0..2)
        http3_edge_test.go:155: edge request /h3/xhr.so delay ms: 6 (browser 1..2)
    --- FAIL: TestHTTP3EdgeMatchesBrowser/edge-157-linux/h3-broken/browser (72.05s)
        http3_edge_test.go:155: edge request /h3/silent6.so delay ms: 2 (browser 1..2)
        http3_edge_test.go:155: edge request /h3/warm.cs delay ms: 3 (browser 7..7)
        http3_edge_test.go:155: mimicry: QUIC www.h3-a.test (connection 1) moved to a new path 148.9 ms after its last request: 3.99 of its 37.3 ms PTOs (2 probes; RFC 9002 on its trace's RTT samples: at least 28.7 ms)
        http3_edge_test.go:155: browser sample 1: QUIC www.h3-a.test (connection 1) moved to a new path 111.5 ms after its last request: 3.97 of its 28.1 ms PTOs (2 probes; RFC 9002 on its trace's RTT samples: at least 27.2 ms)
        http3_edge_test.go:155: browser sample 2: QUIC www.h3-a.test (connection 1) moved to a new path 111.5 ms after its last request: 3.97 of its 28.1 ms PTOs (2 probes; RFC 9002 on its trace's RTT samples: at least 27.3 ms)
        http3_edge_test.go:155: browser sample 3: QUIC www.h3-a.test (connection 1) moved to a new path 114.5 ms after its last request: 3.93 of its 29.1 ms PTOs (2 probes; RFC 9002 on its trace's RTT samples: at least 27.2 ms)
    --- FAIL: TestHTTP3EdgeMatchesBrowser/edge-157-linux/h3-broken/fast (72.05s)
        http3_edge_test.go:155: edge request /h3/warm.cs delay ms: 5 (browser 7..7)
        http3_edge_test.go:155: mimicry: QUIC www.h3-a.test (connection 1) moved to a new path 146.2 ms after its last request: 4.00 of its 36.6 ms PTOs (2 probes; RFC 9002 on its trace's RTT samples: at least 30.4 ms)
        http3_edge_test.go:155: browser sample 1: QUIC www.h3-a.test (connection 1) moved to a new path 111.5 ms after its last request: 3.97 of its 28.1 ms PTOs (2 probes; RFC 9002 on its trace's RTT samples: at least 27.2 ms)
        http3_edge_test.go:155: browser sample 2: QUIC www.h3-a.test (connection 1) moved to a new path 111.5 ms after its last request: 3.97 of its 28.1 ms PTOs (2 probes; RFC 9002 on its trace's RTT samples: at least 27.3 ms)
        http3_edge_test.go:155: browser sample 3: QUIC www.h3-a.test (connection 1) moved to a new path 114.5 ms after its last request: 3.93 of its 29.1 ms PTOs (2 probes; RFC 9002 on its trace's RTT samples: at least 27.2 ms)
    http3_edge_test.go:76: edge-157-linux: the dials (resumed true): 25 with BrowserDialDelay, 19 without
--- FAIL: TestProxyMatchesBrowser (0.08s)
        http3_edge_test.go:155: mimicry: QUIC www.h3-a.test (connection 1) moved to a new path 146.2 ms after its last request: 4.00 of its 36.6 ms PTOs (2 probes; RFC 9002 on its trace's RTT samples: at least 30.4 ms)
        http3_edge_test.go:155: browser sample 1: QUIC www.h3-a.test (connection 1) moved to a new path 111.5 ms after its last request: 3.97 of its 28.1 ms PTOs (2 probes; RFC 9002 on its trace's RTT samples: at least 27.2 ms)
        http3_edge_test.go:155: browser sample 2: QUIC www.h3-a.test (connection 1) moved to a new path 111.5 ms after its last request: 3.97 of its 28.1 ms PTOs (2 probes; RFC 9002 on its trace's RTT samples: at least 27.3 ms)
        http3_edge_test.go:155: browser sample 3: QUIC www.h3-a.test (connection 1) moved to a new path 114.5 ms after its last request: 3.93 of its 29.1 ms PTOs (2 probes; RFC 9002 on its trace's RTT samples: at least 27.2 ms)
    http3_edge_test.go:76: edge-157-linux: the dials (resumed true): 25 with BrowserDialDelay, 19 without
--- FAIL: TestProxyMatchesBrowser (0.08s)
    --- FAIL: TestProxyMatchesBrowser/edge-157-linux (0.08s)
        http3_edge_test.go:155: browser sample 1: QUIC www.h3-a.test (connection 1) moved to a new path 111.5 ms after its last request: 3.97 of its 28.1 ms PTOs (2 probes; RFC 9002 on its trace's RTT samples: at least 27.2 ms)
        http3_edge_test.go:155: browser sample 2: QUIC www.h3-a.test (connection 1) moved to a new path 111.5 ms after its last request: 3.97 of its 28.1 ms PTOs (2 probes; RFC 9002 on its trace's RTT samples: at least 27.3 ms)
        http3_edge_test.go:155: browser sample 3: QUIC www.h3-a.test (connection 1) moved to a new path 114.5 ms after its last request: 3.93 of its 29.1 ms PTOs (2 probes; RFC 9002 on its trace's RTT samples: at least 27.2 ms)
    http3_edge_test.go:76: edge-157-linux: the dials (resumed true): 25 with BrowserDialDelay, 19 without
--- FAIL: TestProxyMatchesBrowser (0.08s)
    --- FAIL: TestProxyMatchesBrowser/edge-157-linux (0.08s)
        --- FAIL: TestProxyMatchesBrowser/edge-157-linux/plain (0.02s)
--- FAIL: TestProxyMatchesBrowser (0.08s)
    --- FAIL: TestProxyMatchesBrowser/edge-157-linux (0.08s)
        --- FAIL: TestProxyMatchesBrowser/edge-157-linux/plain (0.02s)
            proxy_test.go:226: forwarded request:
                 got ["GET http://capture.mimicry.test:PORT/nav HTTP/1.1" "Host: capture.mimicry.test:PORT" "Proxy-Connection: keep-alive" "Upgrade-Insecure-Requests: 1" "User-Agent: Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/157.0.0.0 Safari/537.36 Edg/157.0.0.0" "Accept: text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.7" "Accept-Encoding: gzip, deflate" "Accept-Language: en-US,en;q=0.9" "Cookie: mimicry_a=1; mimicry_b=2"]
                want ["GET http://capture.mimicry.test:PORT/nav HTTP/1.1" "Host: capture.mimicry.test:PORT" "Proxy-Connection: keep-alive" "Upgrade-Insecure-Requests: 1" "User-Agent: Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/157.0.0.0 Safari/537.36 Edg/157.0.0.0" "Accept: text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.7" "Referer: http://capture.mimicry.test:PORT/" "Accept-Encoding: gzip, deflate" "Accept-Language: en-US,en;q=0.9" "Cookie: mimicry_a=1; mimicry_b=2"]
--- FAIL: TestRedirects2MatchesBrowser (0.00s)
    --- FAIL: TestProxyMatchesBrowser/edge-157-linux (0.08s)
        --- FAIL: TestProxyMatchesBrowser/edge-157-linux/plain (0.02s)
            proxy_test.go:226: forwarded request:
                 got ["GET http://capture.mimicry.test:PORT/nav HTTP/1.1" "Host: capture.mimicry.test:PORT" "Proxy-Connection: keep-alive" "Upgrade-Insecure-Requests: 1" "User-Agent: Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/157.0.0.0 Safari/537.36 Edg/157.0.0.0" "Accept: text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.7" "Accept-Encoding: gzip, deflate" "Accept-Language: en-US,en;q=0.9" "Cookie: mimicry_a=1; mimicry_b=2"]
                want ["GET http://capture.mimicry.test:PORT/nav HTTP/1.1" "Host: capture.mimicry.test:PORT" "Proxy-Connection: keep-alive" "Upgrade-Insecure-Requests: 1" "User-Agent: Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/157.0.0.0 Safari/537.36 Edg/157.0.0.0" "Accept: text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.7" "Referer: http://capture.mimicry.test:PORT/" "Accept-Encoding: gzip, deflate" "Accept-Language: en-US,en;q=0.9" "Cookie: mimicry_a=1; mimicry_b=2"]
--- FAIL: TestRedirects2MatchesBrowser (0.00s)
    --- FAIL: TestRedirects2MatchesBrowser/edge-157-linux/redirects2 (0.07s)
        redirects2_test.go:68: /p/nav-chain.so.hop20: mimicry sent no request
        redirects2_test.go:68: /p/nav-chain.so.hop21: mimicry sent no request
        redirects2_test.go:68: /p/nav-chain.so.hop22: mimicry sent no request
        redirects2_test.go:68: /p/nav-chain.so.hop23: mimicry sent no request
        redirects2_test.go:68: /p/nav-chain.so.hop24: mimicry sent no request
        redirects2_test.go:68: /p/nav-chain.so.hop25: mimicry sent no request
    --- FAIL: TestRedirects2MatchesBrowser/edge-157-linux/redirects2-cookies (0.07s)
        redirects2_test.go:68: /p/nav-chain.so.hop20: mimicry sent no request
        redirects2_test.go:68: /p/nav-chain.so.hop21: mimicry sent no request
        redirects2_test.go:68: /p/nav-chain.so.hop22: mimicry sent no request
        redirects2_test.go:68: /p/nav-chain.so.hop23: mimicry sent no request
        redirects2_test.go:68: /p/nav-chain.so.hop24: mimicry sent no request
        redirects2_test.go:68: /p/nav-chain.so.hop25: mimicry sent no request
--- FAIL: TestURLsMatchBrowser (0.00s)
        redirects2_test.go:68: /p/nav-chain.so.hop21: mimicry sent no request
        redirects2_test.go:68: /p/nav-chain.so.hop22: mimicry sent no request
        redirects2_test.go:68: /p/nav-chain.so.hop23: mimicry sent no request
        redirects2_test.go:68: /p/nav-chain.so.hop24: mimicry sent no request
        redirects2_test.go:68: /p/nav-chain.so.hop25: mimicry sent no request
--- FAIL: TestURLsMatchBrowser (0.00s)
    --- FAIL: TestURLsMatchBrowser/edge-157-linux (0.03s)
              browser nothing sent, hello refused: sni=www.urls.test.
              mimicry GET / host=www.urls.test.:{tls} sni=www.urls.test
        urls_test.go:65: the page reports failing: f-h-dot
        urls_test.go:78: sample 2, n-h-dotpool https://www.urls.test.:{tls}{c}:
              browser nothing sent, hello refused: sni=www.urls.test.
              mimicry GET / host=www.urls.test.:{tls} sni=www.urls.test
FAIL
              mimicry GET / host=www.urls.test.:{tls} sni=www.urls.test
        urls_test.go:65: the page reports failing: f-h-dot
        urls_test.go:78: sample 2, n-h-dotpool https://www.urls.test.:{tls}{c}:
              browser nothing sent, hello refused: sni=www.urls.test.
              mimicry GET / host=www.urls.test.:{tls} sni=www.urls.test
FAIL
FAIL	github.com/roachadam/mimicry/internal/harness/e2e	248.514s
              mimicry GET / host=www.urls.test.:{tls} sni=www.urls.test
FAIL
FAIL	github.com/roachadam/mimicry/internal/harness/e2e	248.514s
ok  	github.com/roachadam/mimicry/internal/harness/cmd/hellogen	11.836s
ok  	github.com/roachadam/mimicry/internal/harness/cmd/h3gen	1.376s
ok  	github.com/roachadam/mimicry/internal/harness/cmd/kindsgen	1.326s
FAIL
again, alone:
--- FAIL: TestHeadersOrderMatchesBrowser (0.04s)
--- FAIL: TestHeadersOrderMatchesBrowser (0.04s)
    --- FAIL: TestHeadersOrderMatchesBrowser/edge-157-linux (0.04s)
        headersorder_test.go:161: letters-rev.xhr.h1:
             got ["Host: h1.kinds-a.test:PORT" "Connection: keep-alive" "sec-ch-ua-platform: \"Linux\"" "j: 1" "o: 1" "e: 1" "d: 1" "k: 1" "b: 1" "sec-ch-ua: \"Not-A.Brand\";v=\"99\", \"Microsoft Edge\";v=\"157\", \"Chromium\";v=\"157\"" "p: 1" "sec-ch-ua-mobile: ?0" "f: 1" "v: 1" "u: 1" "z: 1" "w: 1" "a: 1" "q: 1" "l: 1" "r: 1" "s: 1" "c: 1" "x: 1" "y: 1" "i: 1" "m: 1" "n: 1" "g: 1" "User-Agent: Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/157.0.0.0 Safari/537.36 Edg/157.0.0.0" "t: 1" "h: 1" "Accept: */*" "Origin: https://www.kinds-a.test:PORT" "Sec-Fetch-Site: same-site" "Sec-Fetch-Mode: cors" "Sec-Fetch-Dest: empty" "Referer: https://www.kinds-a.test:PORT/" "Accept-Encoding: gzip, deflate, br, zstd" "Accept-Language: en-US,en;q=0.9"]
            want ["Host: h1.kinds-a.test:PORT" "Connection: keep-alive" "sec-ch-ua-platform: \"Linux\"" "j: 1" "o: 1" "p: 1" "e: 1" "k: 1" "b: 1" "d: 1" "sec-ch-ua: \"Not-A.Brand\";v=\"99\", \"Microsoft Edge\";v=\"157\", \"Chromium\";v=\"157\"" "sec-ch-ua-mobile: ?0" "f: 1" "v: 1" "u: 1" "z: 1" "w: 1" "a: 1" "q: 1" "l: 1" "s: 1" "r: 1" "c: 1" "x: 1" "y: 1" "i: 1" "m: 1" "n: 1" "g: 1" "User-Agent: Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/157.0.0.0 Safari/537.36 Edg/157.0.0.0" "t: 1" "h: 1" "Accept: */*" "Origin: https://www.kinds-a.test:PORT" "Sec-Fetch-Site: same-site" "Sec-Fetch-Mode: cors" "Sec-Fetch-Dest: empty" "Referer: https://www.kinds-a.test:PORT/" "Accept-Encoding: gzip, deflate, br, zstd" "Accept-Language: en-US,en;q=0.9"]
        headersorder_test.go:161: around-rev.xhr.h1:
             got ["Host: h1.kinds-a.test:PORT" "Connection: keep-alive" "content-m: 1" "hostz: 1" "o: 1" "p: 1" "sec-ch-ua: \"Not-A.Brand\";v=\"99\", \"Microsoft Edge\";v=\"157\", \"Chromium\";v=\"157\"" "sec-ch-ua-mobile: ?0" "v: 1" "originz: 1" "pragmaz: 1" "accept-f: 1" "content-z: 1" "r: 1" "0: 1" "s: 1" "co: 1" "connectionz: 1" "accept-a: 1" "secz: 1" "t: 1" "user-agentz: 1" "sec-ch-ua-platform: \"Linux\"" "b: 1" "zzz: 1" "u: 1" "sec: 1" "a: 1" "refererz: 1" "x: 1" "tez: 1" "priorityz: 1" "cache-controlz: 1" "cookiez: 1" "User-Agent: Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/157.0.0.0 Safari/537.36 Edg/157.0.0.0" "accept-m: 1" "h: 1" "Accept: */*" "Origin: https://www.kinds-a.test:PORT" "Sec-Fetch-Site: same-site" "Sec-Fetch-Mode: cors" "Sec-Fetch-Dest: empty" "Referer: https://www.kinds-a.test:PORT/" "Accept-Encoding: gzip, deflate, br, zstd" "Accept-Language: en-US,en;q=0.9"]
            want ["Host: h1.kinds-a.test:PORT" "Connection: keep-alive" "content-m: 1" "hostz: 1" "o: 1" "p: 1" "sec-ch-ua: \"Not-A.Brand\";v=\"99\", \"Microsoft Edge\";v=\"157\", \"Chromium\";v=\"157\"" "sec-ch-ua-mobile: ?0" "v: 1" "originz: 1" "pragmaz: 1" "accept-f: 1" "s: 1" "r: 1" "0: 1" "content-z: 1" "co: 1" "connectionz: 1" "secz: 1" "accept-a: 1" "t: 1" "user-agentz: 1" "sec-ch-ua-platform: \"Linux\"" "b: 1" "zzz: 1" "u: 1" "sec: 1" "a: 1" "refererz: 1" "x: 1" "tez: 1" "priorityz: 1" "cookiez: 1" "cache-controlz: 1" "User-Agent: Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/157.0.0.0 Safari/537.36 Edg/157.0.0.0" "accept-m: 1" "h: 1" "Accept: */*" "Origin: https://www.kinds-a.test:PORT" "Sec-Fetch-Site: same-site" "Sec-Fetch-Mode: cors" "Sec-Fetch-Dest: empty" "Referer: https://www.kinds-a.test:PORT/" "Accept-Encoding: gzip, deflate, br, zstd" "Accept-Language: en-US,en;q=0.9"]
--- FAIL: TestHTTP3DownloadMatchesBrowser (0.00s)
             got ["Host: h1.kinds-a.test:PORT" "Connection: keep-alive" "sec-ch-ua-platform: \"Linux\"" "j: 1" "o: 1" "e: 1" "d: 1" "k: 1" "b: 1" "sec-ch-ua: \"Not-A.Brand\";v=\"99\", \"Microsoft Edge\";v=\"157\", \"Chromium\";v=\"157\"" "p: 1" "sec-ch-ua-mobile: ?0" "f: 1" "v: 1" "u: 1" "z: 1" "w: 1" "a: 1" "q: 1" "l: 1" "r: 1" "s: 1" "c: 1" "x: 1" "y: 1" "i: 1" "m: 1" "n: 1" "g: 1" "User-Agent: Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/157.0.0.0 Safari/537.36 Edg/157.0.0.0" "t: 1" "h: 1" "Accept: */*" "Origin: https://www.kinds-a.test:PORT" "Sec-Fetch-Site: same-site" "Sec-Fetch-Mode: cors" "Sec-Fetch-Dest: empty" "Referer: https://www.kinds-a.test:PORT/" "Accept-Encoding: gzip, deflate, br, zstd" "Accept-Language: en-US,en;q=0.9"]
            want ["Host: h1.kinds-a.test:PORT" "Connection: keep-alive" "sec-ch-ua-platform: \"Linux\"" "j: 1" "o: 1" "p: 1" "e: 1" "k: 1" "b: 1" "d: 1" "sec-ch-ua: \"Not-A.Brand\";v=\"99\", \"Microsoft Edge\";v=\"157\", \"Chromium\";v=\"157\"" "sec-ch-ua-mobile: ?0" "f: 1" "v: 1" "u: 1" "z: 1" "w: 1" "a: 1" "q: 1" "l: 1" "s: 1" "r: 1" "c: 1" "x: 1" "y: 1" "i: 1" "m: 1" "n: 1" "g: 1" "User-Agent: Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/157.0.0.0 Safari/537.36 Edg/157.0.0.0" "t: 1" "h: 1" "Accept: */*" "Origin: https://www.kinds-a.test:PORT" "Sec-Fetch-Site: same-site" "Sec-Fetch-Mode: cors" "Sec-Fetch-Dest: empty" "Referer: https://www.kinds-a.test:PORT/" "Accept-Encoding: gzip, deflate, br, zstd" "Accept-Language: en-US,en;q=0.9"]
        headersorder_test.go:161: around-rev.xhr.h1:
             got ["Host: h1.kinds-a.test:PORT" "Connection: keep-alive" "content-m: 1" "hostz: 1" "o: 1" "p: 1" "sec-ch-ua: \"Not-A.Brand\";v=\"99\", \"Microsoft Edge\";v=\"157\", \"Chromium\";v=\"157\"" "sec-ch-ua-mobile: ?0" "v: 1" "originz: 1" "pragmaz: 1" "accept-f: 1" "content-z: 1" "r: 1" "0: 1" "s: 1" "co: 1" "connectionz: 1" "accept-a: 1" "secz: 1" "t: 1" "user-agentz: 1" "sec-ch-ua-platform: \"Linux\"" "b: 1" "zzz: 1" "u: 1" "sec: 1" "a: 1" "refererz: 1" "x: 1" "tez: 1" "priorityz: 1" "cache-controlz: 1" "cookiez: 1" "User-Agent: Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/157.0.0.0 Safari/537.36 Edg/157.0.0.0" "accept-m: 1" "h: 1" "Accept: */*" "Origin: https://www.kinds-a.test:PORT" "Sec-Fetch-Site: same-site" "Sec-Fetch-Mode: cors" "Sec-Fetch-Dest: empty" "Referer: https://www.kinds-a.test:PORT/" "Accept-Encoding: gzip, deflate, br, zstd" "Accept-Language: en-US,en;q=0.9"]
            want ["Host: h1.kinds-a.test:PORT" "Connection: keep-alive" "content-m: 1" "hostz: 1" "o: 1" "p: 1" "sec-ch-ua: \"Not-A.Brand\";v=\"99\", \"Microsoft Edge\";v=\"157\", \"Chromium\";v=\"157\"" "sec-ch-ua-mobile: ?0" "v: 1" "originz: 1" "pragmaz: 1" "accept-f: 1" "s: 1" "r: 1" "0: 1" "content-z: 1" "co: 1" "connectionz: 1" "secz: 1" "accept-a: 1" "t: 1" "user-agentz: 1" "sec-ch-ua-platform: \"Linux\"" "b: 1" "zzz: 1" "u: 1" "sec: 1" "a: 1" "refererz: 1" "x: 1" "tez: 1" "priorityz: 1" "cookiez: 1" "cache-controlz: 1" "User-Agent: Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/157.0.0.0 Safari/537.36 Edg/157.0.0.0" "accept-m: 1" "h: 1" "Accept: */*" "Origin: https://www.kinds-a.test:PORT" "Sec-Fetch-Site: same-site" "Sec-Fetch-Mode: cors" "Sec-Fetch-Dest: empty" "Referer: https://www.kinds-a.test:PORT/" "Accept-Encoding: gzip, deflate, br, zstd" "Accept-Language: en-US,en;q=0.9"]
--- FAIL: TestHTTP3DownloadMatchesBrowser (0.00s)
    --- FAIL: TestHTTP3DownloadMatchesBrowser/edge-157-linux (12.50s)
        http3_download_test.go:61: sample 3: 3667 of 3706 ACKs during the bulk receive acknowledge every 10 new packets (98.9%), 9.93 on average, 6 out of order at 6 gaps left out; the server updated its keys 1 times, the client 1
        http3_download_test.go:66: plans checked against the wire: map[HTTP/2.0:2 HTTP/3.0:7], 8 with the protocol decided before sending
        http3_download_test.go:80: mimicry: 3670 of 3690 ACKs during the bulk receive acknowledge every 10 new packets (99.5%), 9.97 on average, 7 out of order at 7 gaps left out; the server updated its keys 1 times, the client 1
        http3_download_test.go:81: MAX_STREAM_DATA: mimicry raised it 16 times by 3146274–3146374 (median 3146280); the browser 48 times over 3 samples, by 3147696–3203320
        http3_download_test.go:84: MAX_DATA: mimicry's increase 1 of 6 is 7864461; the browser's are 7866710–7919914
        http3_download_test.go:84: MAX_DATA: mimicry raised it 6 times by 7864461–7865712 (median 7865700); the browser 18 times over 3 samples, by 7866710–7919914
--- FAIL: TestHTTP3EdgeMatchesBrowser (0.07s)
        http3_download_test.go:66: plans checked against the wire: map[HTTP/2.0:2 HTTP/3.0:7], 8 with the protocol decided before sending
        http3_download_test.go:80: mimicry: 3670 of 3690 ACKs during the bulk receive acknowledge every 10 new packets (99.5%), 9.97 on average, 7 out of order at 7 gaps left out; the server updated its keys 1 times, the client 1
        http3_download_test.go:81: MAX_STREAM_DATA: mimicry raised it 16 times by 3146274–3146374 (median 3146280); the browser 48 times over 3 samples, by 3147696–3203320
        http3_download_test.go:84: MAX_DATA: mimicry's increase 1 of 6 is 7864461; the browser's are 7866710–7919914
        http3_download_test.go:84: MAX_DATA: mimicry raised it 6 times by 7864461–7865712 (median 7865700); the browser 18 times over 3 samples, by 7866710–7919914
--- FAIL: TestHTTP3EdgeMatchesBrowser (0.07s)
    --- FAIL: TestHTTP3EdgeMatchesBrowser/edge-157-linux/h3-resume-table/browser (33.56s)
        http3_edge_test.go:155: edge request /h3/pair-a.so delay ms: 4 (browser 0..2)
        http3_edge_test.go:155: edge request /h3/pair-b.so delay ms: 4 (browser 0..1)
        http3_edge_test.go:155: edge request /h3/resume1.so delay ms: 4 (browser 1..2)
        http3_edge_test.go:155: edge request /h3/resume2.so delay ms: 6 (browser 1..2)
        http3_edge_test.go:155: edge request /h3/warm.so delay ms: 0 (browser 0..2)
        http3_edge_test.go:155: edge request /h3/xhr.so delay ms: 7 (browser 1..2)
    --- FAIL: TestHTTP3EdgeMatchesBrowser/edge-157-linux/h3-broken/browser (72.05s)
        http3_edge_test.go:155: edge request /h3/silent6.so delay ms: 1 (browser 1..2)
        http3_edge_test.go:155: edge request /h3/warm.cs delay ms: 1 (browser 7..7)
        http3_edge_test.go:155: mimicry: QUIC www.h3-a.test (connection 1) moved to a new path 147.0 ms after its last request: 4.01 of its 36.6 ms PTOs (2 probes; RFC 9002 on its trace's RTT samples: at least 30.6 ms)
        http3_edge_test.go:155: browser sample 1: QUIC www.h3-a.test (connection 1) moved to a new path 111.5 ms after its last request: 3.97 of its 28.1 ms PTOs (2 probes; RFC 9002 on its trace's RTT samples: at least 27.2 ms)
        http3_edge_test.go:155: browser sample 2: QUIC www.h3-a.test (connection 1) moved to a new path 111.5 ms after its last request: 3.97 of its 28.1 ms PTOs (2 probes; RFC 9002 on its trace's RTT samples: at least 27.3 ms)
        http3_edge_test.go:155: browser sample 3: QUIC www.h3-a.test (connection 1) moved to a new path 114.5 ms after its last request: 3.93 of its 29.1 ms PTOs (2 probes; RFC 9002 on its trace's RTT samples: at least 27.2 ms)
    --- FAIL: TestHTTP3EdgeMatchesBrowser/edge-157-linux/h3-broken/fast (72.05s)
        http3_edge_test.go:155: edge request /h3/warm.cs delay ms: 2 (browser 7..7)
        http3_edge_test.go:155: mimicry: QUIC www.h3-a.test (connection 1) moved to a new path 146.9 ms after its last request: 4.01 of its 36.6 ms PTOs (2 probes; RFC 9002 on its trace's RTT samples: at least 30.6 ms)
        http3_edge_test.go:155: browser sample 1: QUIC www.h3-a.test (connection 1) moved to a new path 111.5 ms after its last request: 3.97 of its 28.1 ms PTOs (2 probes; RFC 9002 on its trace's RTT samples: at least 27.2 ms)
        http3_edge_test.go:155: browser sample 2: QUIC www.h3-a.test (connection 1) moved to a new path 111.5 ms after its last request: 3.97 of its 28.1 ms PTOs (2 probes; RFC 9002 on its trace's RTT samples: at least 27.3 ms)
        http3_edge_test.go:155: browser sample 3: QUIC www.h3-a.test (connection 1) moved to a new path 114.5 ms after its last request: 3.93 of its 29.1 ms PTOs (2 probes; RFC 9002 on its trace's RTT samples: at least 27.2 ms)
    http3_edge_test.go:76: edge-157-linux: the dials (resumed true): 25 with BrowserDialDelay, 19 without
--- FAIL: TestProxyMatchesBrowser (0.20s)
        http3_edge_test.go:155: mimicry: QUIC www.h3-a.test (connection 1) moved to a new path 146.9 ms after its last request: 4.01 of its 36.6 ms PTOs (2 probes; RFC 9002 on its trace's RTT samples: at least 30.6 ms)
        http3_edge_test.go:155: browser sample 1: QUIC www.h3-a.test (connection 1) moved to a new path 111.5 ms after its last request: 3.97 of its 28.1 ms PTOs (2 probes; RFC 9002 on its trace's RTT samples: at least 27.2 ms)
        http3_edge_test.go:155: browser sample 2: QUIC www.h3-a.test (connection 1) moved to a new path 111.5 ms after its last request: 3.97 of its 28.1 ms PTOs (2 probes; RFC 9002 on its trace's RTT samples: at least 27.3 ms)
        http3_edge_test.go:155: browser sample 3: QUIC www.h3-a.test (connection 1) moved to a new path 114.5 ms after its last request: 3.93 of its 29.1 ms PTOs (2 probes; RFC 9002 on its trace's RTT samples: at least 27.2 ms)
    http3_edge_test.go:76: edge-157-linux: the dials (resumed true): 25 with BrowserDialDelay, 19 without
--- FAIL: TestProxyMatchesBrowser (0.20s)
    --- FAIL: TestProxyMatchesBrowser/edge-157-linux (0.20s)
        http3_edge_test.go:155: browser sample 1: QUIC www.h3-a.test (connection 1) moved to a new path 111.5 ms after its last request: 3.97 of its 28.1 ms PTOs (2 probes; RFC 9002 on its trace's RTT samples: at least 27.2 ms)
        http3_edge_test.go:155: browser sample 2: QUIC www.h3-a.test (connection 1) moved to a new path 111.5 ms after its last request: 3.97 of its 28.1 ms PTOs (2 probes; RFC 9002 on its trace's RTT samples: at least 27.3 ms)
        http3_edge_test.go:155: browser sample 3: QUIC www.h3-a.test (connection 1) moved to a new path 114.5 ms after its last request: 3.93 of its 29.1 ms PTOs (2 probes; RFC 9002 on its trace's RTT samples: at least 27.2 ms)
    http3_edge_test.go:76: edge-157-linux: the dials (resumed true): 25 with BrowserDialDelay, 19 without
--- FAIL: TestProxyMatchesBrowser (0.20s)
    --- FAIL: TestProxyMatchesBrowser/edge-157-linux (0.20s)
        --- FAIL: TestProxyMatchesBrowser/edge-157-linux/plain (0.02s)
--- FAIL: TestProxyMatchesBrowser (0.20s)
    --- FAIL: TestProxyMatchesBrowser/edge-157-linux (0.20s)
        --- FAIL: TestProxyMatchesBrowser/edge-157-linux/plain (0.02s)
            proxy_test.go:226: forwarded request:
                 got ["GET http://capture.mimicry.test:PORT/nav HTTP/1.1" "Host: capture.mimicry.test:PORT" "Proxy-Connection: keep-alive" "Upgrade-Insecure-Requests: 1" "User-Agent: Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/157.0.0.0 Safari/537.36 Edg/157.0.0.0" "Accept: text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.7" "Accept-Encoding: gzip, deflate" "Accept-Language: en-US,en;q=0.9" "Cookie: mimicry_a=1; mimicry_b=2"]
                want ["GET http://capture.mimicry.test:PORT/nav HTTP/1.1" "Host: capture.mimicry.test:PORT" "Proxy-Connection: keep-alive" "Upgrade-Insecure-Requests: 1" "User-Agent: Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/157.0.0.0 Safari/537.36 Edg/157.0.0.0" "Accept: text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.7" "Referer: http://capture.mimicry.test:PORT/" "Accept-Encoding: gzip, deflate" "Accept-Language: en-US,en;q=0.9" "Cookie: mimicry_a=1; mimicry_b=2"]
--- FAIL: TestRedirects2MatchesBrowser (0.00s)
    --- FAIL: TestProxyMatchesBrowser/edge-157-linux (0.20s)
        --- FAIL: TestProxyMatchesBrowser/edge-157-linux/plain (0.02s)
            proxy_test.go:226: forwarded request:
                 got ["GET http://capture.mimicry.test:PORT/nav HTTP/1.1" "Host: capture.mimicry.test:PORT" "Proxy-Connection: keep-alive" "Upgrade-Insecure-Requests: 1" "User-Agent: Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/157.0.0.0 Safari/537.36 Edg/157.0.0.0" "Accept: text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.7" "Accept-Encoding: gzip, deflate" "Accept-Language: en-US,en;q=0.9" "Cookie: mimicry_a=1; mimicry_b=2"]
                want ["GET http://capture.mimicry.test:PORT/nav HTTP/1.1" "Host: capture.mimicry.test:PORT" "Proxy-Connection: keep-alive" "Upgrade-Insecure-Requests: 1" "User-Agent: Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/157.0.0.0 Safari/537.36 Edg/157.0.0.0" "Accept: text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.7" "Referer: http://capture.mimicry.test:PORT/" "Accept-Encoding: gzip, deflate" "Accept-Language: en-US,en;q=0.9" "Cookie: mimicry_a=1; mimicry_b=2"]
--- FAIL: TestRedirects2MatchesBrowser (0.00s)
    --- FAIL: TestRedirects2MatchesBrowser/edge-157-linux/redirects2 (0.05s)
        redirects2_test.go:68: /p/nav-chain.so.hop20: mimicry sent no request
        redirects2_test.go:68: /p/nav-chain.so.hop21: mimicry sent no request
        redirects2_test.go:68: /p/nav-chain.so.hop22: mimicry sent no request
        redirects2_test.go:68: /p/nav-chain.so.hop23: mimicry sent no request
        redirects2_test.go:68: /p/nav-chain.so.hop24: mimicry sent no request
        redirects2_test.go:68: /p/nav-chain.so.hop25: mimicry sent no request
    --- FAIL: TestRedirects2MatchesBrowser/edge-157-linux/redirects2-cookies (0.05s)
        redirects2_test.go:68: /p/nav-chain.so.hop20: mimicry sent no request
        redirects2_test.go:68: /p/nav-chain.so.hop21: mimicry sent no request
        redirects2_test.go:68: /p/nav-chain.so.hop22: mimicry sent no request
        redirects2_test.go:68: /p/nav-chain.so.hop23: mimicry sent no request
        redirects2_test.go:68: /p/nav-chain.so.hop24: mimicry sent no request
        redirects2_test.go:68: /p/nav-chain.so.hop25: mimicry sent no request
--- FAIL: TestURLsMatchBrowser (0.00s)
        redirects2_test.go:68: /p/nav-chain.so.hop21: mimicry sent no request
        redirects2_test.go:68: /p/nav-chain.so.hop22: mimicry sent no request
        redirects2_test.go:68: /p/nav-chain.so.hop23: mimicry sent no request
        redirects2_test.go:68: /p/nav-chain.so.hop24: mimicry sent no request
        redirects2_test.go:68: /p/nav-chain.so.hop25: mimicry sent no request
--- FAIL: TestURLsMatchBrowser (0.00s)
    --- FAIL: TestURLsMatchBrowser/edge-157-linux (0.02s)
              browser nothing sent, hello refused: sni=www.urls.test.
              mimicry GET / host=www.urls.test.:{tls} sni=www.urls.test
        urls_test.go:65: the page reports failing: f-h-dot
        urls_test.go:78: sample 2, n-h-dotpool https://www.urls.test.:{tls}{c}:
              browser nothing sent, hello refused: sni=www.urls.test.
              mimicry GET / host=www.urls.test.:{tls} sni=www.urls.test
FAIL
              mimicry GET / host=www.urls.test.:{tls} sni=www.urls.test
        urls_test.go:65: the page reports failing: f-h-dot
        urls_test.go:78: sample 2, n-h-dotpool https://www.urls.test.:{tls}{c}:
              browser nothing sent, hello refused: sni=www.urls.test.
              mimicry GET / host=www.urls.test.:{tls} sni=www.urls.test
FAIL
FAIL	github.com/roachadam/mimicry/internal/harness/e2e	85.272s
        urls_test.go:65: the page reports failing: f-h-dot
        urls_test.go:78: sample 2, n-h-dotpool https://www.urls.test.:{tls}{c}:
              browser nothing sent, hello refused: sni=www.urls.test.
              mimicry GET / host=www.urls.test.:{tls} sni=www.urls.test
FAIL
FAIL	github.com/roachadam/mimicry/internal/harness/e2e	85.272s
FAIL
```

realcheck (`realcheck -browsers edge -profiles edge-157-linux (on the Linux machine (WSL2 on the Windows PC))`, 1m22s): ran. Output: `.refresh/20261224-024143-38913/edge-linux/realcheck/compare.md`.

```
# Echo endpoints: browser vs mimicry

## browser-edge-157-linux vs edge-157-linux

| Endpoint | Browser proto (tries) | mimicry proto (tries) | Fields | Same | Random by design | Differ | One side only |
|---|---|---|---|---|---|---|---|
| peet | h2 (1) | h2 (1) | 59 | 57 | 2 | 0 | 0 |
| browserleaks-tls |  (1) |  (1) | 11 | 7 | 4 | 0 | 0 |
| browserleaks-h2 |  (1) |  (1) | 41 | 23 | 0 | 0 | 18 |
| impersonate-h2 | h2 (1) | h2 (1) | 52 | 49 | 3 | 0 | 0 |
| impersonate-h3 | h3 (2) | h3 (2) | 46 | 40 | 6 | 0 | 0 |

| Field | Browser | mimicry | |
|---|---|---|---|
| JA4 | `t13d1516h2_8daaf6152771_806a8c22fdea` | `t13d1516h2_8daaf6152771_806a8c22fdea` | ✓ |
| JA3 hash, extensions sorted (JA3N) | `8e19337e7524d2573be54efb2b0784c9` | `8e19337e7524d2573be54efb2b0784c9` | ✓ |
| JA3 hash, as sent | `bf178f17b53dedc92b8954b0df1bfaac` | `92a77a1f279495b32c38c738d065537d` | ✓ random: extension order, shuffled per connection |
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
- GREASE ECH payload length, one of 144/176/208/240: impersonate-h2 ext ECH payload length, impersonate-h3 ext ECH payload length
- QUIC transport parameter order, shuffled per connection: impersonate-h3 http3.perk_hash, impersonate-h3 http3.perk_text, impersonate-h3 ext quic_transport_parameters order

Differences:

- browserleaks-h2 `h2 #2 header order` (browser only): browser `:method,:authority,:scheme,:path,sec-ch-ua-platform,user-agent,sec-ch-ua,sec-ch-ua-mobile,accept,sec-fetch-site,sec-fetch-mode,sec-fetch-dest,referer,accept-encoding,accept-language,priority`, mimicry –
- browserleaks-h2 `h2 #2 header :method` (browser only): browser `GET`, mimicry –
- browserleaks-h2 `h2 #2 header :authority` (browser only): browser `tls.browserleaks.com`, mimicry –
- browserleaks-h2 `h2 #2 header :scheme` (browser only): browser `https`, mimicry –
- browserleaks-h2 `h2 #2 header :path` (browser only): browser `/favicon.ico`, mimicry –
- browserleaks-h2 `h2 #2 header sec-ch-ua-platform` (browser only): browser `"Linux"`, mimicry –
- browserleaks-h2 `h2 #2 header user-agent` (browser only): browser `Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/<ip> Safari/537.36 Edg/<ip>`, mimicry –
- browserleaks-h2 `h2 #2 header sec-ch-ua` (browser only): browser `"Not-A.Brand";v="99", "Microsoft Edge";v="157", "Chromium";v="157"`, mimicry –
- browserleaks-h2 `h2 #2 header sec-ch-ua-mobile` (browser only): browser `?0`, mimicry –
- browserleaks-h2 `h2 #2 header accept` (browser only): browser `image/avif,image/webp,image/apng,image/svg+xml,image/*,*/*;q=0.8`, mimicry –
- browserleaks-h2 `h2 #2 header sec-fetch-site` (browser only): browser `same-origin`, mimicry –
- browserleaks-h2 `h2 #2 header sec-fetch-mode` (browser only): browser `no-cors`, mimicry –
- browserleaks-h2 `h2 #2 header sec-fetch-dest` (browser only): browser `image`, mimicry –
- browserleaks-h2 `h2 #2 header referer` (browser only): browser `https://tls.browserleaks.com/json`, mimicry –
- browserleaks-h2 `h2 #2 header accept-encoding` (browser only): browser `gzip, deflate, br, zstd`, mimicry –
- browserleaks-h2 `h2 #2 header accept-language` (browser only): browser `en-US,en;q=0.9`, mimicry –
- browserleaks-h2 `h2 #2 header priority` (browser only): browser `u=1, i`, mimicry –
- browserleaks-h2 `frame 3` (browser only): browser `{"flags":[{"id":1,"name":"END_STREAM"},{"id":4,"name":"END_HEADERS"},{"id":32,"name":"PRIORITY"}],"flags_raw":37,"id":1,"name":"HEADERS","priority":{"exclusive":1,"stream_dependency":1,"weight":220},"stream_id":3}`, mimicry –
```

## To do by hand

- Review the changes above; a hand-written section copied from the previous profile is unverified until the e2e tests pass against its inherited or new captures.
- `profiles/evidence/`: add the profile's notes to `profiles.md` (its column, or whose column to read, with inherited rows marked as decision 0035 says), and an entry in `gaps.md` for any new gap pinned.
- Gap tables keyed by profile name (generators' `sampleGaps`, the e2e tests' gap maps) apply to inherited scenarios through `capturesFrom`; a scenario recaptured for this version needs its own entry if the oddity recurs.
