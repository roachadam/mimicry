# 0076: Range requests are variants of fetch() and XHR

- Status: Accepted
- Date: 2027-01-01
- Commits: (this branch)

**Summary.** A fetch() or XHR carrying `Range` takes a Range variant of its
kind, derived by kindsgen from the `range` capture. Its lists send
`Accept-Encoding: identity` and put `Range` where the browser does. A
profile with Range variants refuses a ranged request none of them
describes with `ErrNotMeasured`. A profile with none (no `range` capture)
sends it as before.

## Problem

- An audit of other clients' trackers
  ([wreq#1405](https://github.com/0x676e67/wreq/issues/1405)) said Chrome
  sends `Accept-Encoding: identity` with `Range`.
- mimicry sent the kind's own `Accept-Encoding`
  (`gzip, deflate, br, zstd`), with `Range` placed as a page-set header.
- A server sees that pair: a ranged request asking for compressed bytes.
  No browser sends one.

## Options

- **A `context.rangeAcceptEncoding` value, the lists unchanged.** This fixes
  the value only. The captures also show where `Range` goes, and that
  differs from a page header's place:
  - Chrome puts it after `accept-language`, not in Blink's table.
  - Firefox spells it `Range` over HTTP/1.1.
  - Safari moves `accept-encoding` into its table, before `accept-language`.
  The e2e replay failed on those orders with only the value fixed.
- **Range variants (chosen).** A variant condition `range`. Its lists are
  what the browser sent: every header, its order, and `identity`.
- **Leave it as a known gap.** The captures prove the browser's behaviour,
  and the fix is within the kinds model.

## Decision

- `profile.Variant.Range`: a fetch() or XHR carrying a `Range` the page
  set. `profile.Validate` refuses it on a navigation's or a non-secure
  variant.
- **kindsgen** reads the `range` capture (`server.RangeSteps`). Each ranged
  group becomes a variant and is never folded into the kind's own lists.
  - Its values are the group's own (`identity`).
  - `range` is a slot, like `referer`.
- **resolve:**
  - A fetch() or XHR carrying `Range` takes its exact Range variant. `Range`
    is then none of the page's headers, so it does not count towards
    `pageSet`.
  - No exact variant means `ErrNotMeasured`. So does `Range` alongside
    other page-set headers: no capture shows that.
  - A caller's own `Accept-Encoding` still wins, as everywhere.
- **Profiles without Range variants** keep the old behaviour: the kind's
  lists, with `Range` as a page header. They are not measured and stay
  unchanged. That covers the deprecated profiles (decision 0035's
  amendment) and the supported ones no capture machine could install or
  reach: `chrome-157-ios`, `firefox-159-ios`, `chrome-158-linux`, and Edge
  157 and 158 on macOS and Windows.
  - This departs from decision 0008 (unmeasured is an error) on purpose,
    the maintainer's call (2027-01-01): refusing would break ranged
    requests that work today on profiles nobody can capture any more.
- **Other kinds** (navigations, elements) with `Range` are unchanged. No
  page can set `Range` on them. A `<video>`'s own ranged load is no kind
  of mimicry's.

## Evidence

The `range` capture, 3 samples per browser, 2027-01-01.

- **Steps:** a fetch() without `Range`; fetch() and XHR with
  `Range: bytes=0-99` to the page's origin, its site, another site and an
  HTTP/1.1-only host of its site; an open range; a `<video>`.
- **Captured:** 32 profiles.
  - macOS: Chrome, Firefox and Brave, three versions each; Edge 159;
    Safari 27.
  - Linux (WSL): Chrome 157 and 159; Firefox, Edge and Brave, three
    versions each.
  - Windows: Chrome, Firefox and Brave, three versions each; Edge 159.
- **Result:** every request carrying `Range` sent `identity`: 771 over
  HTTP/2 and 192 over HTTP/1.1, the `<video>`'s included. The 96 without
  `Range` sent the kind's list.
- **Preflights:** none. `bytes=0-99` is CORS-safelisted.
- The e2e replay `TestRangeMatchesBrowser` fails without the variants. It
  passes for the 32 profiles with them.

## Consequences

- A supported profile without a `range` capture still sends ranged fetch()
  and XHR requests the old way, with the kind's `Accept-Encoding`, until it
  is captured:
  - `chrome-157-ios` and `firefox-159-ios`: the App Store offers only the
    newest app. The iPhone profiles do not inherit macOS Safari's capture:
    it holds CORS-mode requests (`iosCORSOrder`). `safari-27-ios`,
    `chrome-160-ios` and `firefox-162-ios` have their own (iPhone 15 Pro,
    iOS 27, over Wi-Fi, 3 samples each: all 27 ranged requests of each sent
    `identity`), and `range` is in `server.IOSScenarios`.
  - `chrome-158-linux`: Google's apt repository keeps only the newest
    Chrome.
  - `edge-157-macos`, `edge-158-macos`, `edge-157-windows`,
    `edge-158-windows`: Microsoft's feeds keep only the newest Edge.
- Over plain `http://` no ranged request was captured. It is refused.
- Over HTTP/1.1 only the same-site requests were captured (the HTTP/1.1
  host is of the page's site). A ranged request to the page's origin or
  another site that lands on HTTP/1.1 is refused there.

## Revisit when

A capture shows a ranged request with other page-set headers, over plain
HTTP, or on the iPhone. Or a browser stops sending `identity` with `Range`.
