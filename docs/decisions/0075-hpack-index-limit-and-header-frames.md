# 0075: HPACK's indexing limit and header block frames per profile

- Status: Accepted; amended 2026-12-30 (rounding, tables of 0 and 64 KiB, oversized entries); amended 2026-12-31 (Windows and Linux); amended 2026-12-31 (Edge and Brave); amended 2026-12-31 (the iPhone)
- Date: 2026-12-30
- Commits: `90b4f1b`

**Summary.** Two HTTP/2 encoder choices are now profile data, measured
against the real browsers: the largest entry HPACK adds to its dynamic
table, as a share of the table (`http2.hpack.indexLimitPercent`), and the
longest HEADERS or CONTINUATION frame a header block is split into
(`http2.maxHeaderFrame`). mimicry indexed every entry that fit and split
at the server's MAX_FRAME_SIZE, which matches none of Chrome, Firefox and
Safari. A library user sees a difference only with header blocks of
kilobytes (large cookies, large page-set headers).

## Problem

hendrvx's *Fingerprinting the Encoder – Part II* (issues
[#253](https://github.com/roachadam/mimicry/issues/253) and
[#255](https://github.com/roachadam/mimicry/issues/255)) reported:

- Firefox does not index an entry larger than half its table, Safari
  (CFNetwork) larger than three quarters; Chromium has no limit.
- Chromium's first HEADERS payload of a long block is 16374 bytes;
  Firefox and Safari fill 16384.

A server sending a 2–4 KB header, or reading a 16 KB+ block, could tell
mimicry from the browser it claims. Neither was in our captures: no
scenario sent a header that large.

## Options

- **Fixed per-engine constants in `internal/hpack` and `internal/h2`**:
  no profile change, but a browser's behaviour hidden in code, unlike
  every other HPACK and framing rule (decision 0004).
- **An absolute byte limit for indexing**: wrong as soon as the server
  changes the table. The captures show a share.
- **Profile fields, measured by new scenarios**: chosen.

## Decision

- `http2.hpack.indexLimitPercent`: an entry (name, value, 32) larger than
  this share of the table in effect goes as a literal without indexing.
  Zero: no limit, and an entry larger than the table still enters it,
  emptying it (RFC 7541, 4.4), as before. Validated at most 100.
- `http2.maxHeaderFrame`: caps every HEADERS and CONTINUATION payload,
  HEADERS' priority fields included; the peer's MAX_FRAME_SIZE still wins
  if smaller. Zero: the peer's alone, as before. Validated to leave room
  beside the 5 priority bytes.
- Values: Chrome, Edge and Brave 16374 and no limit; desktop Firefox
  16384 and 50; Safari and the iPhone's Chrome and Firefox (WebKit)
  16384 and 75.
- They are set on every built-in profile: measured (W, F) on
  `chrome-159-macos`, `firefox-162-macos` and `safari-27-macos`, copied
  (C) to the others of each engine.
- Two scenarios measure them, `hpack-limits` (default settings) and
  `hpack-limits-2048` (a 2048-byte table, 64 KiB frames allowed). Their
  traces are gzipped (`Scenario.Gzipped`), and `h2trace.Load` reads
  gzipped traces, so the HPACK reproduction test replays them (and the
  `h2-upload` traces, which it skipped before).

## Evidence

`hpack-limits` and `hpack-limits-2048`, 3 samples each, 2026-12-30, macOS
27.3.1: Chrome 159.0.8154.113 and Firefox 162.0.2 (fetched builds,
decision 0071), Safari 27.3.1. Every sample agreed.

| Browser | Indexed at 4096 | Indexed at 2048 | Block frames (both scenarios) |
|---|---|---|---|
| Chrome 159 | every probe, 10240 too | every probe, 5120 too | 16374, 16374, rest |
| Firefox 162 | up to 2048 | up to 1024 | 16384, 16384, rest |
| Safari 27.3.1 | up to 3072 | up to 1536 | 16384, 16384, rest |

- Chrome caps CONTINUATION frames at 16374 too, which the post did not
  say. Every browser keeps its cap when the server allows 64 KiB frames,
  where mimicry sent the whole block in one frame for every profile.
- Over the limit, Firefox and Safari send a literal without indexing (not
  never-indexed).
- Before the change `TestHPACKReproducesBrowserBlocks` failed for Firefox
  and Safari (`/big-block`'s entries indexed), and
  `TestHPACKLimitsMatchBrowser` for all three (Chrome at 16384; every
  profile one frame under `hpack-limits-2048`). After it both pass, Chrome's
  replay unchanged.
- Ledger: [HTTP/2 connection](../../profiles/evidence/http2-http1.md)
  (`maxHeaderFrame`, `indexLimitPercent`).

## Consequences

Profiles of other platforms and older versions carry copied values until
their own captures pass both tests; the missing captures are listed in the
e2e suite (`withHPACKLimitsMissing`), so each refresh that captures them
must remove its entries. The captures add about 7 MB, gzipped.

## Revisit when

A capture of another platform or version disagrees, or a browser's limit
moves with something other than the table size.

## Amendment 2026-12-30: rounding, tables of 0 and 64 KiB, oversized entries

Five more scenarios (`hpack-limits-3000`, `hpack-limits-4095`,
`hpack-table-0`, `hpack-table-65536`, `hpack-evict`; issues
[#254](https://github.com/roachadam/mimicry/issues/254) and
[#256](https://github.com/roachadam/mimicry/issues/256)) checked the
rest of the post's claims about these fields. Same browsers, 3 samples
each, every sample agreeing. mimicry already re-encoded every block byte
for byte, so no behaviour or profile value changed.

- **Rounding:** the share is rounded down, and an entry of exactly the
  share is indexed. Firefox indexes 1500 and not 1501 at 3000, 2047 and
  not 2048 at 4095; Safari 2250 and 2251, 3071 and 3072. The existing
  `size*100 > table*percent` test is that.
- **A 64 KiB table:** Chrome and Firefox take it (Firefox indexes 32768
  and not 32769); Safari still announces and uses 4096 (`maxTableSize`).
- **A 0-byte table:** Firefox and Safari send literals without indexing;
  Chrome keeps sending literals with incremental indexing, each evicting
  itself. Both follow from the limit (none for Chrome) and the table in
  effect.
- **An entry larger than the table:** Chrome empties its table at that
  entry while it encodes the block, as `internal/hpack` does. Headers
  before it are referred to; those after it go as literals and re-enter
  the table. The post's "never empties fully" is these re-entered
  entries.

Each new scenario's replay fails when the code is broken the matching
way: emptying after the block, rounding up, a strict bound, ignoring
`maxTableSize`, indexing into a 0-byte table, or not indexing into it.

## Amendment 2026-12-31: Windows and Linux

The seven HPACK scenarios were captured on the Windows PC: on Windows 10,
and in WSL2 (Ubuntu 24.04). Chrome 159, Edge 159, Brave 159 (1.101.68)
and Firefox 162, 3 samples each, every sample agreeing.

- Each engine behaves as on macOS in every scenario: the same frame cap,
  the same limit and rounding, the 64 KiB and 0-byte tables, and Chrome's
  emptying at the oversized entry. Edge and Brave behave as Chrome.
- Both e2e tests pass for the eight profiles, with no code or profile
  value changed. Their `maxHeaderFrame` is now W, their
  `indexLimitPercent` F.
- The new captures are checked: without its limit, `firefox-162-windows`
  fails all 21 of its HPACK samples' replays; with a 16384 cap,
  `chrome-159-linux` fails `TestHPACKLimitsMatchBrowser`.

## Amendment 2026-12-31: Edge and Brave

Edge 159.0.4402.72 and Brave 1.101.63 (Chromium 159), fetched builds,
macOS 27.3.1, were captured on all seven HPACK scenarios, 3 samples
each, every sample agreeing. They behave as Chrome 159 on each: no
indexing limit, the same emptying at an oversized entry and against a
0-byte table, a 64 KiB table taken, and HEADERS and CONTINUATION capped
at 16374 whatever MAX_FRAME_SIZE allows. Their copied values were right,
so no profile changed; `edge-159-macos` and `brave-159-macos` are now
measured (W, F).

## Amendment 2026-12-31: the iPhone

Safari 27.3.1, Chrome 160.8195.43 and Firefox 162.1.1 on an iPhone 15 Pro
(iOS 27.3.1, over Wi-Fi) were captured on all seven HPACK scenarios, 3
samples each. All three are WebKit and behave as macOS Safari: a limit of
three quarters, HEADERS and CONTINUATION filled to 16384, the table capped
at 4096. Both e2e tests pass for `safari-27-ios`, `chrome-160-ios` and
`firefox-162-ios` with no profile changed, and `server.IOSScenarios` now
takes the seven scenarios so an iPhone refresh captures them.

The other profiles (older versions, Safari 26 and the older iPhone ones)
keep copied values.
