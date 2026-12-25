# 0074: Per-origin state of a long-lived Transport is bounded

- Status: Accepted
- Date: 2026-12-25

**Summary.** A Transport that visits many sites keeps a few records per
origin for its life: network client hint values, the default client hint
store's opt-ins, HTTP/3 alternatives and the engine's per-origin HTTP/3
state. Each is bounded to 4,096 origins, with expired and stateless entries
dropped first and the least recently used after that, so a long-lived client
does not grow without bound while a browser session still keeps the entries
it uses. Brave's Accept-Language q needs no stored state at all: it is
`maphash` of the page origin under a per-Transport seed.

## Problem

Issue #207. A Transport visiting 100,000 origins kept all of them, at the
measured per-origin live heap (this Mac, Go 1.27.5, arm64; a throwaway test
inserting 100,000 entries per structure and reading `HeapAlloc` after
`runtime.GC`):

| State | Owner | Bytes per origin at 100,000 | What it holds |
|---|---|---:|---|
| `netHints` | `Transport` | 158 | a host's rtt and downlink noise |
| `hintStore.origins` | `MemoryClientHintStore` | 126 | an origin's opted-in hints |
| `quicState.origins` | `Engine` | 211 | HTTP/3 attempt history, broken mark, token, RTT |
| `altsvc.Cache.alts` | `AltSvcCache` | 105 | an origin's advertised HTTP/3 port and expiry |

`languageQs` was measured at 158 bytes per origin too (Accept-Language q
values); the separate review of #212 replaced that map with a
per-Transport `maphash` seed, for no per-origin storage. The remaining four
are about 600 bytes per origin, or 60 MB at 100,000 origins (more with
longer host names and larger hint or token slices). None was ever forgotten
except when a site cleared its hints, a swept proxy dropped its origins, or
the same Alt-Svc key was read again after expiry.

## Options

- **Keep them for the Transport's life**, as a browser session does: a
  browser remembers a site's hints and Alt-Svc for the session, and its
  farbled values are part of the fingerprint (decisions 0019 and 0055).
  Unbounded under many origins, which a long-running client or a crawl
  reaches.
- **Expire by time**: costs a returning site its remembered state whatever
  the memory; no browser expiry is captured for hints or q.
- **A generous count with least-recently-used eviction, expired and
  stateless entries first** (chosen): what the repo already does for
  proxies (decision 0040: a count of 1,024 recent proxies, connections kept
  for 16 recent or 10 s) and tickets (decision 0062: sweep expired when the
  store grows). A browser session under 4,096 origins sees no eviction; a
  client over many origins stays bounded at about 2.1 MB for the
  per-Transport stores and 0.43 MB for the shared Alt-Svc cache.

## Decision

- **4,096 origins each.** `Transport.netHints`,
  `MemoryClientHintStore.origins`, `quicState.origins` and
  `altsvc.Cache.alts` keep at most 4,096 entries, trimmed to 3,072 (three
  quarters) when a new entry pushes them over the cap (`len > max`), so
  sweeps are amortised. A sweep that cannot get under the cap (origins
  still in use) sets the next sweep threshold to twice the current size, so
  a long-lived map past the cap does not sort on every request. That
  doubled threshold stays after those in-use origins are released, so the
  map can then hold up to twice the in-use count until the next sweep.
- **Network hints.** `Transport.netHints` is a plain mutex-guarded map: one
  lock covers the lookup, the recency update and eviction, so a value a
  request just read cannot be evicted out from under a concurrent request.
  The noise factor is `maphash` of the host (and whether a navigation) under
  the Transport's seed, in its own hash domain, so a value recomputed after
  eviction has the same noise; only the first-use RTT/downlink result is
  stored. The critical section is a map lookup; no global lock is added to
  other paths and no per-request allocation.
- **Language q.** `Transport.languageQ` is `maphash` of the page origin
  under the Transport's seed, constant for the Transport and origin without
  a map, a race or eviction. `Plan` therefore changes nothing for it.
- **Client hint store.** `MemoryClientHintStore` records each origin's last
  read or set under its existing mutex and sweeps the least recently used.
  Its type documents the bound, and an export of up to 4,096 origins writes
  and reads back in full. A plan reads it with `peek`, which neither
  records a use nor changes the eviction order; `Plan` reads `netHints`
  without touching recency either, and reads Alt-Svc with `Peek`.
- **Alt-Svc.** `Cache` records each entry's last use (learn or `Get`).
  A sweep drops expired entries first, then the least recently used down to
  3,072, never the entry just learnt. `Get` deletes an expired entry on
  read, as before, so a clock stepping back cannot return it.
- **HTTP/3 origins.** `quicState.origins` records each origin's last request
  in `originState` under the existing mutex. A sweep drops stateless origins
  first, then the least recently used normal ones down to 3,072. It never
  drops the origin `originState` is returning, and keeps an origin with an
  open connection, a running attempt, a pending revalidate or together
  mark, a future reconnect, or a broken/client-certificate mark still in
  force. Every goroutine that holds an `*origin` across an unlock is
  protected:
  - `runAttempt` holds `o` while dialling; `o.attempt` points at its
    attempt until the same lock that clears the attempt sets `o.last` or
    ends it.
  - `watchHandshake` holds `o` until the handshake finishes; `o.watchers`
    counts it from before the goroutine starts to its final lock.
  - `watchH3` holds `o` for its connection's life; `o.last` holds the open
    connection and `o.watchers` covers its launch and the end after
    `o.last` is cleared.
  - `OnToken` (the QUIC dial config callback) holds `o` for the
    connection's life too: `o.attempt` protects the dial and `o.last` the
    open connection.
- **Cookie events.** `cookies.Event.URL` is a copy of the request's URL,
  not the caller's own `*url.URL` that `s.cookies` was built from before
  `ready` clones the request.

## Evidence

- The measurement table above, from a throwaway test in each package at
  commit `4d17e372`: live heap delta after inserting 100,000 entries and
  forcing garbage collection.
- `TestNetHintStoreStaysBoundedAndKeepsRecent`,
  `TestTransportHintStateStaysBounded`, `TestMemoryClientHintStoreBounded`,
  `TestMemoryClientHintStorePeekDoesNotTouchOrder`,
  `TestMemoryClientHintStoreExactCapRoundTrip` (root): two times the cap
  inserted, size at most 4,096, an entry in use survives, an exact-cap
  export round-trips, and a peek leaves the eviction order alone.
- `TestConcurrentNetworkHintsAgree` (root, `-race`): one host keeps one
  network hint value while other goroutines insert many hosts.
- `TestLanguageQIsConstantHashOfOrigin` (root): Brave's q is constant per
  origin from the seed.
- `TestCacheIsBounded` and `TestCacheSweepDropsExpired`
  (`internal/altsvc`): two times the cap inserted, an in-use entry
  survives, expired entries go first; `TestShortLivedAltSvcSurvivesOwnInsert`:
  a just-learnt short-lived entry is not evicted by its own insert's sweep.
- `TestOriginStateStaysBounded` (`internal/engine/native`): two times the
  cap inserted, an open connection and a broken mark survive;
  `TestOriginReturnedIsNotEvicted`: the 4,097th new origin keeps state
  written after `originState` returns;
  `TestAllInUseOriginMapDoesNotSweepEveryCall`: an all-in-use map past the
  cap backs off instead of sweeping per call.
- `TestCookieEventURLIsNotCallers` (root): an OnSetCookie event's URL is
  not the caller's `*url.URL` and does not change when the caller's does.
- `TestPlanLeavesAltSvcAndOriginsUnchanged` (`internal/engine/native`):
  Plan with a valid and an expired Alt-Svc entry leaves the cache's entries,
  recency and the origins map unchanged (both subtests failed on `8711a887`).
- Each of the issue #212 review tests failed on branch head `23dd7580`
  before this change, and passes after.

## Consequences

- A Transport over many origins stays within about 2.1 MB of per-origin
  state, and its shared Alt-Svc cache within 0.43 MB, where before both
  grew with every origin visited.
- Beyond 4,096 origins a browser session's least recently used network
  hints, opted-in hints, HTTP/3 alternatives or normal HTTP/3 state are
  forgotten; a returning origin keeps its farbled q (hash, not state) and
  network noise, redraws its first-use RTT estimate, and may retry QUIC
  where HTTP/3 state was evicted. That is a fingerprint change only past
  the cap.
- Broken/client-certificate marks and other in-use origins delay eviction;
  an engine whose origins are all in use can exceed the cap and sweeps
  there only at twice its size.
- One mutex now serialises network hint lookups and recency updates; the
  critical section is a map lookup, and no other hot path gained a lock.

## Revisit when

- A capture or deployment shows over 4,096 origins per browser session
  needing remembered state, or users ask for `Config` options for the
  caps.
