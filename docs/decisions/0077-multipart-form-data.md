# 0077: multipart/form-data bodies as the browser writes them

- Status: Accepted
- Date: 2027-01-01
- Commits: (this branch)

**Summary.** `mimicry.NewMultipartWriter` writes a multipart/form-data
body as the profile's browser writes one for FormData or a form's POST: its
boundary from the profile's `multipart` section, derived by kindsgen from
the `multipart` capture, and each part as the HTML standard encodes it. The
Node and Python SDKs encode FormData and file uploads with it. A profile
without the capture has no `multipart`: Go's writer returns
`ErrNotMeasured`, and the SDKs keep the runtime's encoding.

## Problem

- An audit of other clients' trackers
  ([impit#435](https://github.com/apify/impit/issues/435)) said clients
  write FormData with their runtime's boundary, not the browser's.
- mimicry modelled no body encoding:
  - Go callers built bodies with `mime/multipart`: a 60-character hex
    boundary, `\"` and `\\` escapes, lone CR and LF kept, every file
    `application/octet-stream`.
  - Node's adapters let Node's `Request` serialize FormData: undici's
    `----formdata-undici-0…` boundary, streamed with no Content-Length.
- A server reads the boundary in the Content-Type of every upload. No
  browser writes one of those.

## Options

- **Leave it to the caller.** The body is the caller's, and mimicry sends
  what it is given. But the caller cannot know the browser's boundary or
  escapes without a capture, and the SDKs pick the runtime's for them.
- **Rewrite multipart bodies in the transport.** Parse what the caller
  built and write it again. The parse is lossy: `mime/multipart`'s escapes
  and urllib3's cannot always be undone, and a body may be a stream. It
  would also change a body the caller built on purpose.
- **Return a `mime/multipart.Writer` with the browser's boundary
  (`SetBoundary`).** Its escapes and its file part type are not the
  browser's (the captures show both).
- **A writer of mimicry's own, drawing the profile's boundary (chosen).**
  `mime/multipart.Writer`'s methods a form needs, so a caller swaps one
  constructor. The profile holds only what differs between browsers.

## Decision

- **`profile.Multipart`** (`multipart` in the profile JSON, kindsgen):
  - `boundaryPrefix`, then either `boundaryChars` characters of
    `boundaryAlphabet`, each equally likely, so one listed twice is twice as
    likely;
  - or `boundaryHexNumbers` random 64-bit numbers in lowercase hex without
    leading zeros.
- **kindsgen** reads the boundary of every POST of the `multipart` capture.
  - The prefix is what every boundary starts with.
  - Random parts all of lowercase hex are numbers: how many comes from
    their lengths, the count whose length distribution fits best by a
    likelihood ratio of at least 1000. Each must be 16 digits at most.
  - Otherwise the parts must be of one length. The alphabet is every
    character seen, with each seen about twice as often as the median
    listed twice. Every character's count must fit its weight within six
    standard deviations.
- **The parts are mimicry's, not the profile's.** Every browser captured
  writes them byte for byte alike, the HTML standard's encoding:
  - names and text values: each lone CR or LF becomes CRLF;
  - names and file names: `"`, CR and LF are written `%22`, `%0D` and
    `%0A`, every other character as it is, in UTF-8;
  - a file part's `Content-Type` is the file's type, or
    `application/octet-stream`: none guesses one from the file name;
  - `Content-Type: multipart/form-data; boundary=…`, and `Content-Length`.
- **`NewMultipartWriter(w, profile)`**: `WriteField`, `CreateFormFile(name,
  filename, contentType)`, `Close`, `Boundary`, `FormDataContentType`.
  - A profile without `multipart` is `ErrNotMeasured`.
  - So is a name or file name with a control character other than CR and
    LF, and a body with no part: no capture holds one.
  - A content type must be printable ASCII, so it cannot start a header
    line.
- **The SDKs** have the core write the body, by `EncodeMultipart`
  (protocol 1.2), with the profile the core's client or transport was
  made with (named by its id, so closing a parsed profile changes
  nothing):
  - Node: a `FormData` body of `fetch` and the axios adapter, sent whole
    with its length.
  - Python: a body `requests` or `httpx` encoded from `files=`, read back
    into its entries where that is exact (urllib3 2 only), and written
    again. A 307 or 308 sends the same bytes again, as a browser does.
  - A `NOT_MEASURED` answer, a core older than 1.2, a body over 64 MiB
    (`TOO_LARGE`, the core's bound on what it holds whole), or a body
    whose entries cannot be read back exactly keeps the runtime's
    encoding. The SDKs' READMEs list the cases.
  - This departs from decision 0008 on purpose, as decision 0076 did (the
    maintainer's call, 2027-01-01): refusing would break uploads that work
    today on profiles nobody can capture any more.

## Evidence

The `multipart` capture, 3 samples per profile, 2027-01-01.

- **Steps:** FormData by fetch() and XHR twice each, and a form posted by
  script, each with the same entries; then 300 fetch() bodies of one field
  per sample, for their boundaries.
  - Entries: plain text; a value with LF, CR and CRLF and `é`; a name with
    `"`, `\`, CR, LF and `é`; a typed file; a file name with the same
    characters, untyped; an untyped `.txt`; a Blob; an empty file.
- **Captured:** 33 profiles.
  - macOS: Chrome, Firefox and Brave, three versions each; Edge 158 and
    159; Safari 27.
  - Windows: Chrome, Firefox and Brave, three versions each; Edge 159.
  - Linux (WSL): Chrome 157 and 159; Firefox, Edge and Brave, three
    versions each.
- **Bodies:** all 30,195 are identical per step across every profile, the
  boundary aside. Each carried `Content-Length`, equal to the body.
- **Chrome, Edge, Brave, Safari:** `----WebKitFormBoundary` and 16
  characters, in 21,960 boundaries.
  - All 62 of `0-9A-Za-z` appear. `A` (10,965) and `B` (11,091) twice as
    often as the others (5,299 to 5,677, mean 5,488).
- **Firefox:** `----geckoformboundary` and 29 to 32 lowercase hex digits,
  in 8,235 boundaries, never starting with `0`.
  - Lengths 32: 7,217; 31: 923; 30: 91; 29: 4.
  - Two unpadded 64-bit numbers predict 7,238, 905, 85 and 7. One 128-bit
    number predicts 7,720, 483, 30 and 2.
- **Before the change:** the e2e replay through `mime/multipart`, what Go
  callers used, failed every body (boundary, escapes, line endings, the
  typed file's type).
- `TestMultipartMatchesBrowser` replays every POST with the writer's body
  and compares 20,000 of its boundaries with the browser's. It passes for
  the 33 profiles.

## Consequences

- A profile without the capture has no `multipart`, until captured:
  - the deprecated profiles (decision 0035's amendment);
  - `chrome-158-linux`: Google's apt repository keeps only the newest
    Chrome;
  - `edge-157-macos`, `edge-157-windows`, `edge-158-windows`: Microsoft's
    feeds keep only the newest Edge, and Windows captures the installed
    one (`edge-158-macos` is a build fetched while it was current);
  - every iPhone profile: the iPhone is captured separately. `multipart`
    is not in `server.IOSScenarios`, and the iPhone profiles do not inherit
    macOS Safari's capture (it holds CORS-mode requests, `iosCORSOrder`).
- A body needs its length known to send `Content-Length` (a
  `bytes.Buffer`). A streamed body goes out as any other stream.
- The SDKs hold a re-encoded body whole in memory, in the core and in the
  SDK, where undici and httpx stream their own. The 64 MiB bound keeps
  that to about three times 64 MiB per upload; a larger one streams as
  the runtime encodes it.
- httpx guesses a file's type from its name when the caller gives none,
  and the adapter cannot tell; a browser never guesses.
- No capture holds a form's submitter button, a `<textarea>`'s wrapping, a
  legacy charset page or an empty FormData: the writer does not model them.

## Revisit when

A browser writes a part differently from the others, changes its boundary,
or the iPhone's capture differs from macOS Safari's.
