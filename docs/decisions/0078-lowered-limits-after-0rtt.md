# 0078: A server that lowers its limits after accepting 0-RTT

- Status: Accepted
- Date: 2027-01-01
- Commits: (this branch)

**Summary.** When a server accepts a resumed connection's 0-RTT and then
announces a limit below the one remembered with the ticket, mimicry does
what the profile's `quic.loweredLimits` says: Chrome, Edge and Brave close
before their Finished and dial a new QUIC connection, Safari closes right
after its Finished, Firefox keeps the connection. The closing browsers send
the request again over TCP. A profile without the `h3-lowered` captures
keeps the connection and the larger limits, as before.

## Problem

- RFC 9000, section 7.4.1 forbids a server to lower `initial_max_data`,
  an `initial_max_stream_data` or an `initial_max_streams` on a connection
  that accepted 0-RTT. It puts no duty on the client.
- mimicry applied the server's new values with `max()` (`setMaxData`,
  `localStreamLimits.setMax`, `clientApplyPeerWindows`), so it ignored a
  lowered limit and carried on (issue #244).
- Chrome's stack (quiche) closes such a connection, and so do quic-go and
  xquic clients. A detection server that lowers its limits on purpose
  could tell mimicry from a browser by whether, and how, it closes.

## Options

- **Keep `max()` for every profile.** Firefox's behaviour, measured. Wrong
  for Chrome, Edge, Brave and Safari, which close.
- **Close always, with one error.** What quic-go does. No browser's close
  is quic-go's, and Firefox does not close.
- **Measure each browser and model what it does (chosen).** Needs a server
  that breaks the RFC on purpose, since quic-go refuses to.

How to capture it:

- **Separate pages per lowered limit.** Each page needs a fresh browser,
  and a closed connection leaves the page's later connections on other
  tickets. Four pages cost more capture and e2e time than one.
- **One page, one case per resumed connection (chosen for the closes).**
  Every connection that sends no 0-RTT announces the full limits, so each
  ticket remembers them.
  - quic-go picks a connection's configuration at its first Initial,
    before the ClientHello is whole. The server waits up to 5 ms for a
    0-RTT packet from the address to tell a resumed connection. A full
    handshake's answer comes that much later on these pages only.
  - quic-go checks the ticket's saved limits against the server's
    (`ValidFor0RTT`). The server lowers the saved ones as it opens a ticket.
- **The probes on pages of their own.** A browser that overruns a lowered
  limit makes quic-go close the connection, and Firefox then sends every
  later request over TCP. So the stream, data and stream-data probes each
  have a page.
- **Patching quic-go to announce the three `initial_max_stream_data`
  apart.** Not done: a fork of the server for one case. They are lowered
  together, and the single-parameter case is a known gap.

## Decision

- `profile.QUICLoweredLimits`, derived by h3gen (`edge_lowered.go`) from
  the four `h3-lowered` pages:
  - `close`: `flight` (Chrome, Edge, Brave), `finished` (Safari), or
    empty (Firefox);
  - `errorCode` and `frameType` of the transport CONNECTION_CLOSE;
  - `reasons`: each limit's reason phrase in the browser's order, `{new}`
    and `{current}` filled in;
  - `reconnect`: a new QUIC connection dialled at once (Chrome).
- **`internal/quic`** keeps the ticket's remembered parameters. At the
  handshake's end, with 0-RTT accepted, it compares them with the server's.
  The first lowered limit in the profile's order names the close.
  - `flight`: the close at once, before the Finished, in an Initial, a
    Handshake and a 1-RTT packet of one datagram.
  - `finished`: the Finished and ACKs go out, then the close alone in a
    Handshake packet.
  - Either way the connection fails at once with `quic.ErrLimitsLowered`:
    no stream reads an answer the server sent meanwhile, and no ticket the
    server sends is kept.
- **The engine** sends the connection's requests again over TCP at once:
  those held for the handshake, and those sent in 0-RTT that it may
  replay, as after any lost connection. The failure counts
  nothing towards marking the site broken. With `reconnect` it dials a
  fresh QUIC connection, a full handshake, at once.
- **A profile without the captures** (`loweredLimits` nil) keeps the
  connection and the larger limits, as before. This departs from decision
  0008 on purpose, as decision 0076 did: no request asks for the
  unmeasured behaviour, the server forces it, and refusing would fail a
  working connection. Firefox measured does the same.

## Evidence

- 2027-01-01, macOS 27.3.1, three samples of each page:
  Chrome 159.0.8154.59, Edge 159.0.4402.55, Brave 1.101.63 and Firefox
  162.0 (fetched builds), Safari 27.3.1. 30 lowered connections per
  browser.
- [Ledger: `quic.loweredLimits`](../../profiles/evidence/http3.md#lowered-limits-after-0-rtt).
- Chrome, Edge and Brave: PROTOCOL_VIOLATION, frame type CRYPTO,
  `163:new bidirectional limit 10 decreases the current limit: 100` and
  its like; order bidirectional, unidirectional, stream data, data.
- Safari: PROTOCOL_VIOLATION, frame type CRYPTO, `TP value has decreased
  after 0-RTT` for every limit.
- Firefox: no close; it overran the lowered data and stream counts (quic-go
  closed it) and kept to the lowered stream window.
- `TestLoweredLimitsMatchBrowser` failed all 16 pages of Chrome, Edge,
  Brave and Safari before the change, and passes after. Firefox's pages
  matched before too, but for the POST Firefox sends again after quic-go's
  error close (pinned as a gap).

## Consequences

- Against a server that breaks the RFC this way, mimicry's close is the
  browser's, and its request still succeeds over TCP.
- Chrome profiles dial one extra QUIC connection there
  ([what mimicry does](../concepts/what-mimicry-does.md#tls-resumption-and-0-rtt)).
- A request held for the handshake (a POST) goes over TCP too; no capture
  shows where the browsers send it.
- Not measured: Windows, Linux, iOS and the older macOS versions; one
  stream window lowered alone; a held POST
  ([gaps](../../profiles/evidence/gaps.md#quic-and-http3)).

## Revisit when

- A capture on Windows, Linux or an iPhone differs from macOS's.
- A server can announce the three stream windows apart, and a browser names
  them differently.
- A browser is seen to lower its own limits to the server's instead of
  closing or keeping the larger.
