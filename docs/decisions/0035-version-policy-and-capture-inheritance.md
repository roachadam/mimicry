# 0035: Newest-version accessors, five supported versions, inherited captures

- Status: Accepted; amended 2026-10-29 by [0047](0047-windows-profiles.md) (accessors and version count per platform); amended 2026-10-30 (no guide to making profiles yet); amended 2026-11-01 by [0051](0051-ios-safari-over-the-network.md) (inheritance from the platform sharing the network stack); amended 2026-11-02 by [0053](0053-chrome-on-ios.md) (Chrome on iOS from Safari of its WebKit); amended 2026-11-03 by 0053's amendment (Firefox on iOS too); amended 2026-12-24 (no version is retired); amended 2027-01-01 (a three-version support window; Safari newest only)
- Date: 2026-10-26
- Commits: `2c913bf`

**Summary.** `profiles.Chrome()`, `Firefox()` and `Safari()` return the
newest built-in version; the newest three versions per browser and platform
are supported (Safari: only its newest version on each platform), and older
ones are deprecated (until 2026-12-24 only the newest five were supported,
from 2026-12-24 to 2027-01-01 none was retired). Deprecated profiles keep
working: they are snapshots that may drift from the real browser and do not
get fixes that need new captures. A new version
recaptures only the fingerprint layer and inherits other scenarios'
captures by reference (`capturesFrom`), with version strings rewritten in
comparisons, so profiles can ship each release instead of going stale. For
a library user, the unversioned accessors track new versions, while a
rule changed inside an inherited scenario can go unseen until the next
full refresh.

## Problem

Chrome and Firefox ship a new major version about every four weeks, and
Safari one with each macOS. Until now each new version needed:

- a full recapture: 47 scenarios, 3 samples each, about 1.5–2 h of screen
  takeover per browser (the refresh plan's estimate, not measured);
- a rename of `profiles.Chrome155MacOS()` in about 25 files of examples,
  docs and tests;
- one more full run of the e2e suite, which took over four minutes without
  `-race` with the four profiles of the time.

kindsgen refuses a profile without all ten of its captures, and every e2e
test fails on a missing capture. So a profile could not ship until its
browser had been recaptured completely. Most of what those captures pin
(cookie rules, CORS, redirects, proxies, the HTTP/3 failure model,
connection reuse, resumption) rarely changes between consecutive versions.
The fingerprint layer does change with every version: the TLS hello, the
HTTP/2 preface, the headers (version strings at the least), and the QUIC
hello.

## Options

- **Full recapture of every version.** This is the most evidence, but at
  that cost per browser per month it gets skipped, and the profiles go
  stale instead.
- **Copy the previous version's captures under the new name.** The files
  would claim a browser that never produced them, which breaks decision
  0003's evidence rule. Rejected.
- **Inherit profile values between versions** (httpcloak's `based_on`).
  Rejected again for the reasons in decision 0004: values that ride along
  unseen.
- **Inherit captures, per scenario, by reference.** The profile file stays
  complete. A new version recaptures the fingerprint layer, and for every
  other scenario names the earlier version whose captures it is checked
  against. Comparisons rewrite only the version tokens in the captured
  header values. Chosen.

For the version names in code, the options were:

- keep the versioned accessors only, and rename them each release;
- add string constants;
- add generated newest-version accessors. Chosen.

## Decision

**Versions.**
- `profiles.Chrome()`, `profiles.Firefox()` and `profiles.Safari()`
  return the newest built-in version of each browser.
- The versioned accessors stay for when a version must be fixed.
- The newest three versions of each browser on each platform are
  supported; Safari supports only its newest version on each platform
  (amended 2027-01-01). Older ones stay in the repo (JSON, accessor,
  captures) with `"deprecated": true`: a snapshot, not refreshed, and not
  required to receive fixes that need new captures. Deprecated profiles
  keep working.
  - The generator writes them a `// Deprecated:` accessor pointing at
    `<Browser><Platform>()`.
  - `profiles.Supported()` leaves them out; `profiles.Names()` still lists
    every built-in.
  - `cmd/profilegen` refuses a set that breaks the rule in either
    direction, or two profiles of one browser and platform with the same
    version.
- Examples, docs and tests use the newest-version accessors unless the
  version matters to what they show. An example whose output prints the
  user agent keeps a versioned accessor, but not a deprecated one.

**Inherited captures.** `"capturesFrom": {"<scenario>": "<profile>"}`
names, per capture scenario, the profile whose captures this profile is
checked against.
- `profile.Validate` checks:
  - the scenario name's form;
  - that the named profile is not the profile itself;
  - that the named profile is of the same browser and platform (by name).
- `cmd/profilegen` checks:
  - that it is a built-in, older version;
  - that it holds its own captures of the scenario: chains are refused,
    so a resolver never follows more than one step;
  - in the harness, that the key is a known scenario and never the
    default page (`TestCapturesFromNamesCapturedScenarios`).
- A key covers the scenario's `.local-roots` capture too. Replays are
  keyed `replay-<site>`.
- Everything that loads captures resolves through `capture.Inherited` and
  `capture.Files` (in `internal/harness/internal/capture`): hellogen, h3gen,
  kindsgen, and every e2e test.
- Gap tables keyed by profile name are looked up by the profile that took
  the capture. A gap pinned on chrome-155's cookies capture therefore
  applies to chrome-156 when it inherits that capture. This covers
  `sampleGaps`, `h3PriorityGaps`, `partitionGaps`, `headersOrderGaps`,
  `redirects*`, `connectionsPreconnects`, `h3Gaps`, `h3EdgeGaps` and
  `missingCaptures`.

**The version rewriter** (`capture.Rewriter`) is applied only to inherited
captures.
- In captured header values and lines, it rewrites:
  - the user agent's version token, as each profile's own user agent has
    it (Chrome `Chrome/155.0.0.0`; Firefox `rv:158.0` and
    `Firefox/158.0`; Safari `Version/27.0.1`);
  - the whole `sec-ch-ua` value, from the source profile's to this one's.
    Chrome's brand order and GREASE brand change with the major version
    as well as its numbers.
  - the whole `accept-encoding` value where it is the source profile's
    navigation value, to this one's (added 2026-11-01 for
    `safari-26-ios`: Safari 26.6.2 on the iPhone adds `zstd` to macOS
    Safari 26.2's; plain HTTP's value, without `br`, stays).
- It rewrites decoded HTTP/2 and HTTP/3 field values, HTTP/1.1 and CONNECT
  lines, and QPACK insert values.
- Bytes compared as sent stay as captured: HPACK and QPACK reproduction,
  and h3gen's Huffman and encoder rules. Those compare the encoder with
  the browser's own blocks, whatever the values.
- kindsgen derives its header lists from rewritten captures, so they carry
  the profile's own user agent.
- Any other difference still fails.

**Test selection** (`internal/harness/internal/testprofiles`). By default each
harness test checks the newest profile of each browser.
- `MIMICRY_PROFILES=all` (`moon run :test-full`) checks every supported
  one.
- A comma-separated list checks the built-in names and profile files it
  names.
- `TestInheritedProfile` always runs.

## Evidence

The proof is a synthetic profile, `testprofiles.Inheriting`: chrome-155-macos
renamed chrome-999-macos (first chrome-156-macos, renamed once the real
Chrome 156 profile arrived so the two never share captures), with all 187
`Chrome/155.0.0.0` and 103 `v="155"` strings rewritten to 999 and a
different `sec-ch-ua` brand order and GREASE brand. It inherits every
scenario chrome-155 captured except the default page.

- **`TestInheritedProfile` (e2e).** It reruns the test binary on it.
  - It passes the 18 e2e tests that read non-default captures. In a full
    run it also passes the three HTTP/3 replays.
  - With `accept-language` changed to `en-GB,en;q=0.9` it fails
    `TestKindsMatchBrowserTraces`, `TestHTTP1MatchesBrowserTrace` and
    `TestCORSEdgeMatchesBrowser`.
  - With the rewriter turned off (tried by hand, not kept), it fails the
    cookies scenario, CORS edge, headers-order and HTTP/1.1 tests, among
    others.
- **`TestRegenerateReadsInheritedCaptures` (hellogen, h3gen, kindsgen).**
  Regenerating the synthetic profile from chrome-155's captures
  reproduces it byte for byte.

## Consequences

- Shipping a new version costs a quick recapture of the fingerprint layer
  (`cmd/refresh`), not a full one. Its ledger column says which rows are
  inherited (`I: from <profile>`, `profiles/EVIDENCE.md`).
- **Risk: a rule that changes within an inherited scenario goes unseen
  until the next full refresh of that browser.** The version's own traffic
  is never compared for it. Examples are a new cookie rule, a CORS
  preflight change, or an HTTP/3 fallback timing. This is the price of the
  quick tier. It is bounded by:
  - running a full refresh before a release;
  - running one when the quick capture shows a change beyond version
    strings;
  - running one periodically (no period is set).
- A version-string change outside the user agent and `sec-ch-ua` would show
  as a failure in an inherited comparison. Examples are a new client hint
  sent by default, or the version moving into another header. That is
  intended: it means a recapture.
- An inherited capture keeps the source version's byte lengths, for
  instance where a version goes from 99 to 100. Comparisons of encoded
  bytes run against the source's own blocks, so they stay consistent.
- By default the harness runs the newest profile of each browser on each
  platform (four today), not every supported one. A
  regression only an older supported version shows (Chrome 155 and Safari 26 today) is
  caught by `:test-full`, not `:test`.
- Deprecated profiles are not tested unless named in `MIMICRY_PROFILES`; `all` checks `Supported()` only.

## Revisit when

- A full refresh finds a rule that changed inside an inherited scenario
  between two quick refreshes. Shorten the period, or move that scenario
  into the quick tier.
- A vendor is found checking behaviour that only inherited scenarios
  cover.

## Amendments

- 0047: the newest-version accessors `Chrome()`, `Firefox()` and `Safari()` are macOS; other platforms get `<Browser><Platform>()` (`ChromeWindows()`), and the tests' default set is the newest profile of each browser on each platform.
- 0051: a profile on a platform sharing another's network stack (`internal/platform.Stack`: Safari on iOS, macOS) may also inherit from that platform's profiles of its own or an earlier version, where its own captures show no difference in the area; `cmd/profilegen` checks platform and version, `profile.Validate` only the browser, and `capture.Rewriter` maps the user agent whole.
- 0053: Chrome on iOS (`internal/platform.Engine`: Safari) may also inherit from Safari profiles, on iOS or macOS, of its WebKit generation (the iOS major version in its user agent, `platform.WebKitVersion`), where its own captures show no difference in the area; `profile.Validate` lets a Chrome profile on iOS name a Safari one, and `capture.Rewriter` maps the user agent whole. Amended: Firefox on iOS too, whose frozen user agent names no WebKit; `cmd/profilegen` takes its generation from `capturedOnIOS` and checks its fingerprint against Safari of that generation.
- 0063: one exception, the maintainer's (2026-11-10): safari-26-macos takes safari-27-macos's `proxy-socks4` and `proxy-socks4a` captures, a newer version's, its SOCKS4 assumed the same, not captured (`assumedFromNewer` in `cmd/profilegen`, the only newer source the policy check allows)

## Amendment 2026-10-30: profiles from a caller's own captures

A guide to making a profile from a caller's own captures with
`cmd/refresh` is not planned until the profile format is declared stable
for callers (the maintainer's decision, 2026-10-30). New built-in profiles
are tracked in [#11](https://github.com/roachadam/mimicry/issues/11).

## Amendment 2026-12-24: no version is retired

The project's owner decided it when Chrome 160 made Chrome 155 on macOS the
sixth: a new version no longer retires the oldest. No built-in profile had
been marked deprecated before.

- `cmd/refresh` no longer marks profiles, and `cmd/profilegen` no longer
  refuses a sixth version. It still refuses two profiles of one version.
- The `deprecated` field and `profiles.Supported()` stay, since the Go, Node
  and Python APIs expose them. No profile sets the field, so `Supported()`
  returns every built-in.
- The cost is what the original rule saved: `:test-full` grows with every
  version. `:test` still runs the newest per browser and platform.

## Amendment 2027-01-01: a three-version support window

The maintainer decided on 2027-01-01: the newest three versions per browser
and platform are supported; Safari on macOS and iOS supports only its
newest version. Older built-in profiles stay in the repo, marked
`deprecated: true`. They are snapshots: they keep working, but may drift
from the real browser and are not required to receive fixes that need new
captures. Old browser versions can no longer be installed and captured
(Chrome 155 cannot), and there is no budget for VMs of every historic
version.

- `cmd/profilegen` enforces the window in both directions per browser and
  platform, and its generated accessor for a deprecated profile carries a
  `// Deprecated:` comment pointing at the newest accessor.
- `cmd/refresh` marks profiles older than the window `deprecated` on
  install and reports it.
- `profiles.Supported()` leaves deprecated profiles out; `profiles.Names()`
  still lists every built-in.
- `MIMICRY_PROFILES=all` (`:test-full`) checks `profiles.Supported()`, the
  newest three per browser and platform (and Safari's newest); a deprecated
  profile runs only when named in `MIMICRY_PROFILES`.
- The 2026-12-24 amendment (no version is retired) is superseded.
