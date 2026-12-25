# 0073: Uploads over HTTP/3 pace and back off as Chromium and Firefox do

- Status: Accepted; amends [0027](0027-quic-base.md) (NewReno as a start)
- Date: 2026-12-24

**Summary.** mimicry's QUIC sent uploads with NewReno, a fixed 1 MB buffer per
stream and a pacer that stood still under a steady stream of acknowledgements. It
now uses CUBIC, a buffer that follows the congestion window, and a pacer that makes
up for lost time. Uploads were faster on every simulated link measured, up to twice
as fast. What a connection sends is unchanged; when it sends it is not.

## Problem

Over a simulated 25 MB/s link, a 40 MB upload ran at 16.4 MB/s with a 20 ms round
trip, 8.4 at 100 ms and 1.9 at 50 ms with one packet in 2,000 lost. There were three
causes, none of them a browser's behaviour:

- **The pacer stood still.** x/net/quic credits it with time only when the
  connection loop's timer fires, and every acknowledgement reschedules that timer. In
  a bulk upload they come every 0.1 ms, so it never fired: the sender waited until
  they stopped, then sent up to its burst limit. Time a late timer lost beyond ten packets was
  lost too.
- **1 MB per round trip.** A stream buffers what it sent until it is acknowledged, and
  the buffer was fixed.
- **NewReno.** 0027 took it as a start. Chromium's and Firefox's sources both default to
  CUBIC (`GetDefaultCongestionControlType` in quiche's `quic_connection.cc`, `CongestionControl::Cubic`
  in neqo's `params.rs`; read 2026-12-24).

## Options

- **Raise the buffer alone.** The pacer and NewReno still hold it back.
- **UDP GSO**, as quic-go sends. Rejected before ([#7](https://github.com/roachadam/mimicry/issues/7)):
  Chrome on Linux sends one packet per call.
- **BBR.** Chromium has it, behind flags and server options.
- **CUBIC, with Chromium's slow-start exit, pacing and window bound.** Chosen.

## Decision

In `internal/quic`, for client connections only (`UPSTREAM.md`, change 30):

- **CUBIC** (RFC 9438), with fast convergence and the Reno-friendly region; persistent
  congestion starts it over.
- **Slow start ends on delay**, with Chromium's thresholds. Chromium samples the first
  eight RTTs of a round, mimicry every eight in a row, so it ends up to a round sooner.
- **The window is at most 2,000 packets**, Chromium's `quic_max_congestion_window`. It
  also bounds the gaps an overflowing queue leaves: quic-go's receiver closes the
  connection at more than 1,000. Without the bound, uploads at 150 ms failed that way.
- **The pacer** is credited on every pass of the loop, and a sender it held back sends
  what it could have since, as Chromium's `PacingSender` does.
- **Bulk streams buffer** twice the window between them: those whose Write has filled its
  buffer, until what they sent is acknowledged. Each keeps at least the 1 MB it had, and a
  `MaxStreamWriteBufferSize` set in the package's `Config` stays the limit.

## Evidence

One 40 MB upload to quic-go 0.64.1 through a relay on a laptop, with a 50 ms drop-tail
queue, `chrome-159-macos`, two runs each (they differ by 5% at most):

| Link | Round trip | Loss | Before, MB/s | After, MB/s |
|---|---|---|---|---|
| 25 MB/s | 20 ms | 0 | 16.4 | 22.5 |
| 25 MB/s | 50 ms | 0 | 13.0 | 19.7 |
| 25 MB/s | 100 ms | 0 | 8.4 | 15.9 |
| 25 MB/s | 150 ms | 0 | 5.8 | 10.6 |
| 25 MB/s | 250 ms | 0 | 3.5 | 6.4 |
| 25 MB/s | 50 ms | 0.05% | 1.9 | 3.0 |
| 6 MB/s | 50 ms | 0 | 3.5 | 5.6 |
| 6 MB/s | 150 ms | 0 | 2.8 | 5.1 |
| 2 MB/s | 50 ms | 0 | 1.7 | 1.9 |
| 2 MB/s | 150 ms | 0 | 1.4 | 1.9 |
| 100 MB/s | 10 ms | 0 | 44 | 80 |

- `firefox-162-macos` and `safari-27-macos` gave the same within 10% on the links they were measured on.
- quic-go's own client: 23.1, 20.9 and, with loss, 4.3 MB/s; at 100 ms its upload failed on the
  server's gap limit.
- Tests: `internal/quic/congestion_cubic_test.go`. `TestClientSendsWhileAcknowledged` fails with
  the pacer credited as upstream does.
- No browser's upload was captured over a lossy or slow link. That CUBIC is what each sends by rests on
  their sources; Safari's is not known.

## Consequences

- One upload can hold about 5 MB in memory (twice 2,000 packets of 1,250 bytes), not 1 MB.
  Several on a connection share that until each is down to 1 MB, so from five on they hold
  what they did before.
- The benchmark's loopback uploads ([performance](../performance.md)) were not run again.
- Above 2,000 packets per round trip mimicry goes no faster, as Chromium.

## Revisit when

- A browser's upload is captured over a link with loss or delay.
- Safari's congestion control is found.
