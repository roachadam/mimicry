# HTTP/2 connection

## Short claims

| Claim (`http2.…`) | Chrome 155 | Firefox 158 | Safari 27 / 26 | Checked by |
|---|---|---|---|---|
| `settings` (ids, values, order) | W+ | W+ | W+ | `TestProfilesMatchCaptures` |
| `windowUpdate` [1] | W+ | W+ | W+ | `TestProfilesMatchCaptures` |
| `priorities` [2] | W: none | W: none | W: none | `TestProfilesMatchCaptures` |
| `headersPriority` | W: exclusive, weight 255 | W: weight 41 | W: none | `TestProfilesMatchCaptures` |
| `pseudoHeaderOrder` | W+ | W+ | W+ | `TestProfilesMatchCaptures` |
| `firstStreamId`, `streamWindowUpdate` | — (1, none) | W+: stream 3, 12451840 per stream | — | `TestProfilesMatchCaptures` |
| `maxDataFrame` [3] | W+: 16375 | W+: 16000 | W+: 16374 | [4] |
| `maxHeaderFrame` [12] | W: 16374 | W: 16384 | W: 16384 (26: C) | [13] |
| `streamUpdateThreshold`, `connectionUpdateThreshold` | W | W | W | [5] |
| `windowUpdateIntervalMs` [6] | W (`slow-idle`) | — | — | `TestWindowUpdateInterval` [7] |
| `idlePingMs` [8] | W (`slow-idle`) | — (never pings) | — (never pings) | `TestIdlePing` [7] |
| `goawayReply` [9] | W: none (72 connections) | W: NO_ERROR [10] | W: none (27: 78, 26: 60) | [11] |
| `splitCookie` (one HPACK field per cookie) | W+ | W+ | W+ | `TestCookiesMatchBrowserTrace` |

Notes:

1. `windowUpdate`: connection credit after the preface.
2. `priorities`: PRIORITY frames at connection start.
3. `maxDataFrame`: the upload DATA cap.
   - The browsers keep their cap when the server allows larger frames (`large-settings`).
   - No mimicry test raises the server's MAX_FRAME_SIZE.
4. `TestConnectionMatchesBrowserTrace`: largest frame equal, under the capture server's default SETTINGS.
   - `TestDataFrameCap`: frame sizes, END_STREAM on the last DATA frame.
5. `TestConnectionMatchesBrowserTrace`: every increment within the browser's own observed range ± one frame.
   - Firefox's `streamUpdateThreshold` is range-checked only. Its stream credit follows the page's reads, and the range it spans is too wide to pin the threshold.
   - Safari's connection overshoot is timing-driven; only the range is matched.
6. `windowUpdateIntervalMs`: credit returned after 5 s however little.
7. Unit test, fake clock.
8. `idlePingMs`: PING after 10 s idle, close if unanswered.
9. `goawayReply`: a GOAWAY sent at once on the server's.
   - `hellogen` derives it from every HTTP/2 connection the capture server sent GOAWAY on: `h3-*`, `resume`, `resume-tls12`, `proxy-auth`.
10. Firefox: 60 of 60, no debug data.
    - 48 on pages without HTTP/3, so not `goawayTcp`.
    - The trace keeps no last stream ID; mimicry sends 0.
11. `TestHTTP3EdgeMatchesBrowser`: the GOAWAY on each TCP connection of the h3 pages.
    - `TestGoAwayReply` (unit: idle, stream in flight, none).
12. `maxHeaderFrame`: the payload of every HEADERS and CONTINUATION frame of a header block but its last, HEADERS' priority fields included.
    - Captures: `hpack-limits` and `hpack-limits-2048`, 3 samples each, 2026-12-30, macOS 27.3.1: Chrome 159.0.8154.113, Firefox 162.0.2, Safari 27.3.1. A 39–40 KB block: HEADERS, CONTINUATION, CONTINUATION.
    - 2026-12-31, Windows 10 and Linux (WSL2, Ubuntu 24.04): these two and the other five HPACK scenarios, 3 samples each. Chrome 159.0.8154.113 and 159.0.8154.112, Edge 159.0.4402.78 and 159.0.4402.72, Brave 1.101.68, Firefox 162.0.2. Chrome, Edge and Brave split as Chrome on macOS, Firefox as on macOS.
    - Chrome caps CONTINUATION at 16374 too, so its HEADERS carries 16369 bytes of block.
    - Every browser keeps its cap when the server allows 64 KiB frames (`hpack-limits-2048`).
    - Edge 159.0.4402.72 and Brave 1.101.63 (Chromium 159) on macOS: the same, every sample of both scenarios, 2026-12-31, macOS 27.3.1 (fetched builds).
    - iPhone 15 Pro, iOS 27.3.1, over Wi-Fi, 2026-12-31: Safari 27.3.1, Chrome 160.8195.43 and Firefox 162.1.1 each split at 16384, as macOS Safari.
    - W for `chrome-159-macos`, `edge-159-macos`, `brave-159-macos`, `firefox-162-macos`, `safari-27-macos`, `chrome-159-windows`, `edge-159-windows`, `brave-159-windows`, `firefox-162-windows`, `chrome-159-linux`, `edge-159-linux`, `brave-159-linux`, `firefox-162-linux`, `safari-27-ios`, `chrome-160-ios` and `firefox-162-ios`. Every other profile: C from its engine's (Chrome, Edge and Brave from Chrome; desktop Firefox from Firefox; Safari and the iPhone's Chrome and Firefox from Safari).
13. `TestHPACKLimitsMatchBrowser`: the frames of mimicry's 48 KB block but its last, against every sample of both scenarios.
    - `TestHeadersSplit` (unit: a 43 KB block against a peer allowing 64 KiB frames).

## Long claims

Each claim below gives the same labels in this order: **Chrome**, **Firefox**, **Safari 27 / 26**, **Checked by**.

### `openingRecords`

How the preface, SETTINGS, WINDOW_UPDATE and the first request's frames are cut into TLS records, when the request is waiting as the connection opens.

- **Chrome:** Chrome 155 and 156 alike: `[preface SETTINGS WINDOW_UPDATE] [HEADERS]`.
  - Chrome 155: W, from chrome-155: Chrome for Testing 155.0.8059.84, same network stack as branded.
  - Chrome 155's other fields come from branded captures.
  - Chrome 155 source: `resume` 2026-10-28, 2 samples, all 14 connections.
  - File: `chrome-155-macos.resume.chrome-for-testing.pagetrace.json.gz`, which feeds this field alone.
  - Chrome 156: W (`resume` 2026-10-28, 2 samples, all 14 HTTP/2 connections, fresh and resumed, several opened while the page's was live): the same.
- **Firefox:** W (`resume`, 2 samples: 7 connections): `[preface SETTINGS WINDOW_UPDATE] [HEADERS WINDOW_UPDATE]`.
  - 2 more end mid-record at the page's `/done`, which stops the trace.
  - Later requests' HEADERS and stream WINDOW_UPDATE share a record too.
- **Safari 27 / 26:** W, both: `[preface SETTINGS WINDOW_UPDATE HEADERS]`, one record.
  - `resume` 2026-10-28, 2 samples each, 12 connections each; Safari 27.0.1 on macOS 27.
- **Checked by:**
  - Generated by `hellogen` (`capture.OpeningRecords`) from every HTTP/2 trace that kept its records.
  - The capture server reads the record stream under TLS since 2026-10-28: `records`, TLS 1.3 only.
  - It skips connections whose SETTINGS ACK went before the first HEADERS. The browser opened them ahead of the request, which mimicry never does.
  - Firefox: 5 of 14 skipped, the same cut with the ACK alone between.
  - Safari 27 and 26: the tab's first connection, 2 of 14 each, skipped: the opening alone, HEADERS after the ACK.
  - It refuses connections that disagree.
  - Testing-build captures (`<name>.<scenario>.chrome-for-testing.pagetrace.json.gz`, taken with `cmd/capture -app chrome=<path>`) are no scenario's capture.
  - `capture.Files` and `ScenarioOf` skip them, so only this field reads them.
  - `TestConnectionMatchesBrowserTrace` compares mimicry's cut with it.
  - A request's frames go out in one write (`internal/h2`).
  - Firefox's HEADERS and stream WINDOW_UPDATE share a record on every request captured.
  - The records of a header block long enough for CONTINUATION are not captured: the `hpack-limits` block comes after a connection's first 16 records.
  - Decision 0042.

### `chainPriorities`

Each request depends exclusively on the newest stream still open at the nearest weight at or above its own (Chromium's lists). A stream leaves them at the peer's END_STREAM or a reset, whether or not its body was read.

- **Chrome:** W (every Chrome HTTP/2 trace, replays included).
  - 3006 of 11795 HEADERS of Chrome 155 and 156 depend on a stream, never one of lower weight.
  - Every connection fits the rule.
  - The newest open stream regardless of weight cannot fit 9 of Chrome 155's 1622 connections.
  - A stream is still a parent after 3 MB of its response arrived (`replay-nike.com`), so not at its response headers.
  - None is once the page has the whole response.
  - That the moment is its END_STREAM, not the body's reading, is Chromium's code, `SpdyStream::OnDataReceived`: [INFERENCE].
- **Firefox:** W: never (stream 0, not exclusive).
- **Safari 27 / 26:** W: never (no priority).
- **Checked by:**
  - `TestChainedPrioritiesMatchBrowserTraces`: every trace's requests sent again, each stream ended after the last that depends on it, half with their bodies unread.
  - `TestEndedStreamLeavesChainBeforeDelivery` (unit: a stream leaves the chain before its end reaches the caller).

### `refusedStreamSends`

A refused stream is resent on the same connection, which stays usable and pooled. The last refusal fails the request.

- **Chrome:** Chrome 156: 3 sends. Not **W**: a live run, not a capture ([#55](https://github.com/roachadam/mimicry/issues/55)).
  - Headless Chrome 156 with a temp profile on this Mac, against a raw `x/net/http2` server.
  - Refused once: resent on the same connection and answered.
  - Refused always: streams 13, 15, 17 on one connection, then `Failed to fetch`, the connection serving the next requests.
  - `chrome-156-windows`: **C** from macOS.
  - Chrome 155: unmeasured, none (a refusal retires the connection).
- **Firefox:** 10 sends. Not **W**: the same live run ([#55](https://github.com/roachadam/mimicry/issues/55)).
  - Firefox 158: refused always, streams 15..33 on one connection, then `NetworkError`, the connection kept in use.
  - `firefox-158-windows`: **C** from macOS.
- **Safari 27 / 26:** unmeasured, none (a refusal retires the connection).
- **Checked by:**
  - `TestRefusedStreamResentOnTheConnection` (raw peer: refused always, refused once, one connection, still pooled).
  - `TestGoAwayReply` (unit: the unmeasured path drains).

## HTTP/1.1 uploads and TLS records

- **Decision:** [Decision 0052](../../docs/decisions/0052-http1-upload-records.md).
- **Captures:** `http1-upload` and `h2-upload`, 3 samples each, 2026-11-01, every profile its own:
  - this Mac: Chrome 156, Firefox 158, Safari 27;
  - Chrome for Testing 155.0.8059.84 for Chrome 155 (`chrome-155-macos.http1-upload.chrome-for-testing.h1trace.json.gz`, which feeds this field alone, as in 0042);
  - the Windows 10 PC: Chrome 156 and Firefox 158;
  - the second Mac: Safari 26.2;
  - the two iPhones: Safari 27.2 and 26.
- **Generation:** `hellogen` derives `http1.uploadRecords` from them (`capture.UploadRecords`).

| Claim | Chrome 155, 156 (macOS, Windows) | Firefox 158 (macOS, Windows) | Safari 27 / 26 (macOS, iOS) | Checked by |
|---|---|---|---|---|
| `http1.uploadRecords.headApart` [1] | W: true [2] | W: false [3] | W: true, from a 1-byte body up | [4] |
| `http1.uploadRecords.joinUpTo` [5] | W: 1400 [6] | — (one stream: up to 16384) | — (never) | `TestUploadRecordsMatchBrowser` |
| No dynamic record sizing [7] | W: 16384 [8] | W [9] | W: as Chrome | `TestUploadRecordsMatchBrowser` [10] |

Notes:

1. `headApart`: the head in a record of its own; every record 16384 bytes but the head's or the body's last.
2. Every upload over 1400 B: 10 MiB on a new connection and reused, Blob, FormData, form POST.
3. Head and body one stream: 16384-byte records from the head's first byte, the last the remainder.
4. `TestUploadRecordsMatchBrowser`, `TestRegenerateReproducesProfiles`.
5. `joinUpTo`: head and body together in one record up to this size.
6. 1400 joined, 1401 apart, in 1-byte steps. Blob and File bodies never joined: Not covered.
7. Full records from a connection's first byte. Code: `internal/handshake`.
8. 16384 from the first body byte: HTTP/1.1 on a new connection, and HTTP/2 under 1 KB in.
9. HTTP/1.1 the same. HTTP/2 records follow its 16000-byte DATA frames.
10. The test fails with sizing on.

## HPACK

All rows **F**, checked by `TestHPACKReproducesBrowserBlocks`.

- It covers every header block of every sample of every scenario.
- It also covers every connection of the six replayed pages for every profile (4249 connections).
- Each block is re-encoded byte for byte.
- `TestHPACKRequestsMatchBrowser` sends the seven `hpack-*` pages through mimicry's own connection and compares, against every sample: the navigation's fields (where the browser sent it before acknowledging the server's SETTINGS), and for every request the table size updates sent so far and its page-set headers. The replay sets the table size where the browser acknowledged; this checks mimicry's connection gets there at the same point.

| Claim (`http2.hpack.…`) | Chrome 155 | Firefox 158 | Safari 27 | Safari 26 |
|---|---|---|---|---|
| `withoutIndexing` | `:path`; `:method` [1]; `:protocol` [2] | `:path` | `:path`, `content-length` | as Safari 27 [3] |
| `neverIndexed` | — | `authorization` (replays) | `authorization` [4] | `authorization` [5] |
| `neverIndexBelow` | — (indexes every cookie) | `cookie` under 20 bytes [6] | same | same |
| `literalOnExactMatch` | — | yes | — | — |
| `indexLimitPercent` | — (none) [8] | 50 [9] | 75 [9] | C (75) |
| `nameMatch` | static first | highest index | static first | static first |
| `huffman` | when shorter | always | when shorter | when shorter |
| `maxTableSize` | server's [10] | server's [10] | 4096 (`huge-table`, `hpack-table-65536` [10]) | 4096 |
| `sizeUpdates` | on change [7] | always | always | always |

Notes:

1. `:method` is seen only on `OPTIONS` preflights in replays. GET and POST are exact static-table matches, so the rule cannot show for them.
2. `:protocol`: the `websocket-h2` extended CONNECTs.
3. Verified on Safari 26's own scenarios and replays.
4. Replays: nytimes 3, zillow 9.
5. Its own replays: nytimes 3, zillow 9, as Safari 27.
6. 19 never, 20 indexed.
7. `huge-table`, `explicit-table`.
8. Chrome 159 indexes every probe, up to two and a half tables (10240 bytes at 4096): an entry larger than the table empties it.
   - It empties the table at that entry, as it encodes it (`hpack-evict`, 3 samples, 2026-12-30). Headers before it in the block are referred to. Those after it, already in the table, go as literals with incremental indexing and re-enter it. The oversized literal's name refers to the entry of the same name it is about to evict.
   - Against a 0-byte table (`hpack-table-0`, 3 samples) it keeps sending every field but `:path` and static matches as a literal with incremental indexing, on every request after the first. Each evicts itself. Its first request goes before it acknowledges the server's SETTINGS, so it indexes into 4096 bytes.
   - Both follow from no limit and RFC 7541 4.4 emptying.
   - Chrome, Edge and Brave 159 on Windows and Linux (2026-12-31, captures as in the short claims' note 12) do the same in all seven HPACK scenarios. Brave sends one more field in each request, `sec-gpc`.
   - Edge 159.0.4402.72 and Brave 1.101.63 on macOS, all seven HPACK scenarios, 3 samples each, 2026-12-31: every header Chrome sends has Chrome's representation and kind of reference, request by request. Brave's one extra header, `sec-gpc`, changes none of them.
   - F for `chrome-159-macos`, `edge-159-macos`, `brave-159-macos` and the Chrome, Edge and Brave 159 profiles of Windows and Linux. Every other Chromium profile: C.
9. `hpack-limits` (4096-byte table) and `hpack-limits-2048` (2048), 3 samples each, 2026-12-30 (captures as in the short claims' note 12).
   - Firefox 162: 2048 indexed and 2049 without indexing at 4096; 1024 and 1025 at 2048.
   - Safari 27.3.1: 3072 and 3073 at 4096; 1536 and 1537 at 2048.
   - An entry is its name, value and 32 bytes. Probes every 64 bytes (32 at 2048) from a quarter of the table to a quarter past it, and every byte within 2 of a half, three quarters and all of it: one change each.
   - Rounding (`hpack-limits-3000`, `hpack-limits-4095`, 3 samples each, 2026-12-30): the share is rounded down, and an entry of exactly the share is indexed. Firefox 1500 and 1501 at 3000, 2047 and 2048 at 4095. Safari 2250 and 2251 at 3000, 3071 and 3072 at 4095.
   - At 65536 (`hpack-table-65536`): Firefox 32768 and 32769. Safari holds 4096 bytes, so 3072 and 3073 [10].
   - Against a 0-byte table (`hpack-table-0`, 3 samples), every entry is over the limit: Firefox and Safari send every field not matched in the static table as a literal without indexing, from their first request, which goes after they acknowledge the server's SETTINGS.
   - Firefox 162 on Windows and Linux (2026-12-31, captures as in the short claims' note 12): the same as on macOS at every table size, 0 and 65536 included.
   - The iPhone's Safari 27.3.1, Chrome 160 and Firefox 162 (all WebKit; iPhone 15 Pro, iOS 27.3.1, over Wi-Fi, 2026-12-31): all seven `hpack-*` scenarios, 3 samples each, every block re-encoded byte for byte at 75.
   - F for `firefox-162-macos`, `firefox-162-windows`, `firefox-162-linux`, `safari-27-macos`, `safari-27-ios`, `chrome-160-ios` and `firefox-162-ios`. Every other Firefox, Safari and iPhone profile: C.
10. `hpack-table-65536`: the server allows a 64 KiB table, 3 samples each, 2026-12-30.
    - Chrome 159 and Firefox 162 announce 65536, and refer to all 12 of the 24 KB of entries the page sends twice.
    - Safari 27.3.1 announces 4096 and refers to none of them the second time.
    - Chrome, Edge and Brave 159 and Firefox 162 on Windows and Linux (2026-12-31) announce 65536 and refer to all 12 too.
