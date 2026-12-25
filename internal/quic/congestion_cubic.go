package quic

// mimicry: a client connection's congestion window grows and shrinks by
// CUBIC (RFC 9438) and leaves slow start as Chromium does, once the delay
// grows (hybrid slow start), where upstream has NewReno alone (UPSTREAM.md change 30, decision 0073).

import (
	"math"
	"time"
)

const (
	// cubicC and cubicBeta are RFC 9438's C (segments per second cubed) and
	// β_cubic; cubicAlpha its α_cubic, the Reno-friendly growth rate.
	cubicC     = 0.4
	cubicBeta  = 0.7
	cubicAlpha = 3 * (1 - cubicBeta) / (1 + cubicBeta)

	// maxWindowSegments bounds the window, as Chromium's
	// kDefaultMaxCongestionWindowPackets. It also keeps the gaps one
	// overflowing queue can leave to quic-go's receiver's 1,000: at worst
	// every other packet in flight is dropped.
	maxWindowSegments = 2000

	// Slow start ends at slowStartMinWindow segments or more once the least
	// of slowStartSamples RTTs in a row is over the connection's least by an
	// eighth of it, held between the two thresholds. The values are
	// Chromium's (hybrid_slow_start.cc), which looks only at the first
	// samples of each round: a round late, the window has doubled again, and
	// the queue it overflows drops thousands of packets in more gaps than
	// quic-go's receiver allows (it closes the connection).
	slowStartMinWindow = 16
	slowStartSamples   = 8
	slowStartMinRise   = 4 * time.Millisecond
	slowStartMaxRise   = 16 * time.Millisecond
)

// cubicState is what ccReno needs to run CUBIC; windows are in bytes.
type cubicState struct {
	// wMax is the window the cubic curve plateaus at, k when it reaches it,
	// in seconds after epoch, the start of this congestion avoidance stage
	// (zero until its first acknowledgement).
	wMax  float64
	k     float64
	epoch time.Time
	// prior is the window before the last reduction; wEst the window Reno
	// would have; rest the part of a byte the window has yet to grow by.
	prior float64
	wEst  float64
	rest  float64
	// grew is when the window last had acknowledgements to grow by.
	grew time.Time

	// leastRTT is the least of the last samples slow start RTTs.
	leastRTT time.Duration
	samples  int
}

// reduce ends the congestion avoidance stage at window on a loss and returns
// the reduced one (RFC 9438, sections 4.6 and 4.7).
func (s *cubicState) reduce(window int) int {
	w := float64(window)

	s.prior = w
	if w < s.wMax {
		// Fast convergence: leave room for the flow that took it.
		s.wMax = w * (1 + cubicBeta) / 2
	} else {
		s.wMax = w
	}

	s.epoch = time.Time{}

	return int(w * cubicBeta)
}

// slowStartOver takes an RTT sample in slow start and reports whether the
// delay has grown enough to end it; least is the connection's least RTT.
func (s *cubicState) slowStartOver(latest, least time.Duration) bool {
	if s.samples == 0 || latest < s.leastRTT {
		s.leastRTT = latest
	}

	if s.samples++; s.samples < slowStartSamples {
		return false
	}

	s.samples = 0

	return s.leastRTT > least+min(max(least/8, slowStartMinRise), slowStartMaxRise)
}

// avoid is the window after acked bytes were acknowledged in congestion
// avoidance (RFC 9438, sections 4.2 to 4.5).
func (s *cubicState) avoid(now time.Time, window, acked, segment int, rtt time.Duration) int {
	w, seg := float64(window), float64(segment)

	switch {
	case s.epoch.IsZero():
		s.epoch, s.wEst, s.rest = now, w, 0
		if s.wMax < w {
			s.wMax = w
		}

		s.k = math.Cbrt((s.wMax - w) / seg / cubicC)

	case now.Sub(s.grew) > 2*rtt:
		// Nothing filled the window meanwhile: the curve waited
		// (section 5.8).
		s.epoch = s.epoch.Add(now.Sub(s.grew))
	}

	s.grew = now

	alpha := cubicAlpha
	if s.wEst >= s.prior {
		alpha = 1
	}

	share := float64(acked) / w
	s.wEst += alpha * seg * share

	t := now.Sub(s.epoch)
	if s.curve(t, seg) < s.wEst {
		// Reno-friendly region.
		return max(window, int(s.wEst))
	}

	target := min(max(s.curve(t+rtt, seg), w), 1.5*w)
	grow := (target-w)*share + s.rest
	s.rest = grow - math.Floor(grow)

	return window + int(grow)
}

// curve is W_cubic at t after the epoch.
func (s *cubicState) curve(t time.Duration, segment float64) float64 {
	d := t.Seconds() - s.k

	return cubicC*d*d*d*segment + s.wMax
}

// growCubic grows the window by the acknowledgements since it last did.
func (c *ccReno) growCubic(now time.Time, rtt *rttState) {
	acked := c.congestionPendingAcks
	c.congestionPendingAcks = 0

	defer func() {
		c.congestionWindow = min(c.congestionWindow, maxWindowSegments*c.maxDatagramSize)
	}()

	if c.congestionWindow >= c.slowStartThreshold {
		c.congestionWindow = c.cubic.avoid(now, c.congestionWindow, acked, c.maxDatagramSize, rtt.smoothedRTT)

		return
	}

	c.congestionWindow = min(c.congestionWindow+acked, c.slowStartThreshold)
	if c.cubic.slowStartOver(rtt.latestRTT, rtt.minRTT) && c.congestionWindow >= slowStartMinWindow*c.maxDatagramSize {
		c.slowStartThreshold = c.congestionWindow
	}
}

// growSendBuffer lets each stream of a client connection hold twice the
// congestion window (5 MB at most, maxWindowSegments): what is in flight stays buffered
// until it is acknowledged, so a fixed buffer caps an upload at its size per
// round trip. It never shrinks: a stream may hold that much already. Call it
// on the connection's loop, the only writer.
func (c *Conn) growSendBuffer() {
	if c.loss.cc.cubic == nil {
		return
	}

	if n := int64(2 * c.loss.cc.congestionWindow); n > c.sendBuffer.Load() {
		c.sendBuffer.Store(n)
	}
}

// sendBufferSize is how much s buffers for sending.
func (s *Stream) sendBufferSize() int64 {
	return max(s.outmaxbuf, s.conn.sendBuffer.Load())
}
