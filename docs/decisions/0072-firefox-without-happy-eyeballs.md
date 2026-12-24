# 0072: Mimicry does not model Firefox's Happy Eyeballs, and some pages are captured without it

- Status: Accepted
- Date: 2026-12-24

**Summary.** Desktop Firefox races a second QUIC connection beside nearly every
HTTP/3 request and drops it. Mimicry does not, which is a documented difference.
The capture tool turns it off on the pages that measure resumption and failed
connections, which cannot be measured with it on. Every other page has it on.

## Problem

The dropped connections send no request and close within 13 ms. The first to a
host takes its session, so the page's next connection cannot resume. Samples up
to November 2026 showed them now and then. On 2026-12-24 every sample did, of
Firefox 158 as of 160 to 162. So no capture could measure 0-RTT, resumed
attempts or the race after a server's close.

## Options

- **Model them.** Mimicry would open and drop a connection per request. When
  Firefox starts one, and why some samples had none, is not measured.
- **Capture Firefox as it comes** and keep what an older version measured. The
  first profile on a platform has no older version to keep.
- **Turn it off in every capture.** It also decides something a single connection
  shows: with it on, Firefox 162 sends a PRIORITY_UPDATE `u=4` for each 0-RTT
  request without a `priority` header; with it off, none.
- **Turn it off only where nothing can be measured with it on.**

## Decision

- Mimicry opens none: the maintainer's decision
  ([gaps](../../profiles/evidence/gaps.md)).
- The capture tool sets `network.http.happy_eyeballs_enabled` to false on
  `h3-early`, `h3-too-early`, `h3-resume-table`, `h3-broken`,
  `h3-streams-blocked`, `h3-v2` and `h3-vn`, and leaves it alone elsewhere
  (`Target.withoutHappyEyeballs`). The captures' `conditions` say so.
- `h3-discovery` keeps it on, though it shows a resumed connection too: its
  0-RTT request is where `http3.priorityUpdateEarly` is measured. So its race
  after a GOAWAY stays as last measured (`raceAfterGoaway`). With Happy Eyeballs
  off, Firefox 162 on Linux raced as the profile says.
- `firefox-158-linux` was captured earlier the same day with it off on every page
  that uses HTTP/3 with the capture CA. Its `conditions` do not say so. Firefox
  158 sends no PRIORITY_UPDATE without a header either way.
- It also sets `network.captive-portal-service.enabled` to false in every
  Firefox capture. At startup that check closes every open connection, which
  from 160 on happened in the middle of the page through a SOCKS proxy. It is
  the browser's own traffic, not the page's. The page captures' `conditions` name
  it, but for those taken on 2026-12-24, before the tool recorded it.

## Evidence

Firefox 162 on Linux, 2026-12-24, three samples each, dropped connections per
sample:

| Scenario | Default | Off |
|---|---|---|
| `h3-early` | 1 | 0 |
| `h3-too-early` | 1 | 0 |
| `h3-resume-table` | 1 | 0 |
| `h3-page` | 21 | 0 |

0-RTT requests without a `priority` header, Firefox 162 on Linux: a PRIORITY_UPDATE
`u=4` for 9 of 9 with it on, for 0 of 71 with it off. `h3-v2`: 6
connections with it on, 2 with it off.

`proxy-socks5`, Firefox 160, 161 and 162 on Linux: the page changed connection in
3 of 3 attempts each. Firefox's log shows the login-page request's
`DoShiftReloadConnectionCleanup` just before the page's connection closes. With
the check off, 162's three samples completed.

## Consequences

- A Firefox profile resumes and recovers as Firefox does with Happy Eyeballs off.
  A server that counts connections, or expects no resumption, can tell.
- `realcheck` runs Firefox with its defaults.
- Captures taken before this keep their dropped connections, which the
  generators and tests leave out (`capture.SideConnection`).

## Revisit when

Firefox drops the preference, or a site is found that checks for them.
