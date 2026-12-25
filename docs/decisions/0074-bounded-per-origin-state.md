# 0074: Per-origin state of a long-lived Transport is bounded

- Status: Accepted
- Date: 2026-12-25

**Summary.** A Transport that visits many sites keeps a few records per
origin for its life: network client hint values, Brave's Accept-Language q,
the default client hint store's opt-ins, HTTP/3 alternatives and the
engine's per-origin HTTP/3 state. Each is now bounded to 4,096 origins,
with expired and stateless entries dropped first and the least recently
used after that, so a long-lived client does not grow without bound while a
browser session still keeps the entries it uses.

## Problem

Issue #207. A Transport visiting 100,000 origins kept all of them, at the
measured per-origin live heap (this Mac, Go 1.27.5, arm64; a throwaway test
inserting 100,000 entries per structure and reading `HeapAlloc` after
`runtime.GC`):

| State | Owner | Bytes per origin at 100,000 | What it holds |
|---|---|---:|---|
| `netHints` | `Transport` | 158 | a host's rtt and downlink noise |
| `languageQs` | `Transport` | 158 | a top-level page origin's Accept-Language q |
| `hintStore.origins` | `MemoryClientHintStore` | 126 | an origin's opted-in hints |
| `quicState.origins` | `Engine` | 211 | HTTP/3 attempt history, broken mark, token, RTT |
| `altsvc.Cache.alts` | `AltSvcCache` | 105 | an origin's advertised HTTP/3 port and expiry |

Together about 758 bytes per origin, or 76 MB at 100,000 origins (more
with longer host names and larger hint or token slices). None was ever
forgotten except when a site cleared its hints, a swept proxy dropped its
origins, or the same Alt-Svc key was read again after expiry.

## Options

- **Keep them for the Transport's life**, as a browser session does: a
  browser remembers a site's hints and Alt-Svc for the session, and its
  farbled values are part of the fingerprint (decisions
  0019 and 0055). Unbounded under many origins, which a long-running client
  or a crawl reaches.
- **Expire by time**: costs a returning site its remembered state whatever
  the memory; no browser expiry is captured for hints or q.
- **A generous count with least-recently-used eviction, expired and
  stateless entries first** (chosen): what the repo already does for
  proxies (decision 0040: a count of 1,024 recent proxies, connections kept
  for 16 recent or 10 s) and tickets (decision 0062: sweep expired when the
  store grows). A browser session under 4,096 origins sees no eviction; a
  client over many origins stays bounded at about 3.1 MB for the four
  per-Transport stores and 0.43 MB for the shared Alt-Svc cache.

## Decision

- **4,096 origins each.** `Transport.netHints`, `Transport.languageQs`,
  `MemoryClientHintStore.origins`, `Engine`'s `quicState.origins` and
  `altsvc.Cache.alts` keep at most 4,096 entries, trimmed to 3,072 (three
  quarters) when a new entry pushes them over, so sweeps are amortised.
  - `netHints` and `languageQs` use a concurrent `boundedMap`: a hit takes
    no lock and updates only an atomic last-use sequence number; a miss
    allocates its entry as before. A sweep sorts the entries by last use
    and deletes the oldest with `sync.Map.CompareAndDelete`, never one
    whose last use changed. No global lock or per-request allocation is
    added to the hot path.
  - `MemoryClientHintStore` records each origin's last read or set and
    sweeps the least recently used under its existing mutex; a read
    refreshes recency.
  - `quicState.origins` records each origin's last request in
    `originState` under the existing `quicState` mutex. A sweep drops
    stateless origins first, then the least recently used normal ones, and
    a broken or client-certificate mark only when nothing else is left.
    Origins with an open HTTP/3 connection, a running attempt, or a
    pending `reconnect` are never dropped. The bounded state changes
    nothing on the wire while an origin is under the cap.
  - `altsvc.Cache` sweeps on insert when it reaches the cap: expired
    entries first, then the soonest-expiring down to 3,072. `Get` no longer
    deletes an expired entry, keeping reads (including `Plan`) free of
    state changes; a sweep or `Clear` does.
- `Plan` settles the farbled q and network hints (decision 0034's
  amendment) through these bounded maps, so the plan shows the value the
  next request sends as before.

## Evidence

- The measurement table above, from a throwaway test in each package at
  commit `4d17e372`: live heap delta after inserting 100,000 entries and
  forcing garbage collection.
- `TestBoundedMapStaysBoundedAndKeepsRecent`,
  `TestTransportHintStateStaysBounded`, `TestMemoryClientHintStoreBounded`
  (root): two times the cap inserted, size at most 4,096, and a recently
  used entry survives.
- `TestCacheIsBounded` (`internal/altsvc`): two times the cap inserted, an
  unexpired later-expiring entry survives; `TestCacheSweepDropsExpired`:
  expired entries go first when a sweep runs.
- `TestOriginStateStaysBounded` (`internal/engine/native`): two times the
  cap inserted, an origin with an open connection and a broken mark
  survive.

## Consequences

- A Transport over many origins stays within about 3 MB of per-origin
  state, and its shared Alt-Svc cache within 0.43 MB, where before both
  grew by about 758 bytes per origin.
- Beyond 4,096 origins a browser session's least recently used farbled q,
  network hints, opted-in hints, Alt-Svc alternatives (soonest-expiring
  ones) or HTTP/3 state are forgotten; a returning origin draws a new q
  and hints and may retry QUIC where a broken mark was evicted. That is a
  fingerprint change only past the cap.
- A broken-QUIC mark or open connection delays eviction; an engine whose
  every origin is broken or in use can exceed the cap until those lapses.

## Revisit when

- A capture or deployment shows over 4,096 origins per browser session
  needing remembered state, or users ask for `Config` options for the
  caps.
