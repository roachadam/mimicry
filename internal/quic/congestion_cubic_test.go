package quic

import (
	"math"
	"testing"
	"testing/synctest"
	"time"

	"github.com/roachadam/mimicry/profiles"
)

const cubicSegment = 1250

// A loss cuts the window to 0.7 of it, and the window is back where the loss
// came after K = cbrt((W_max - cwnd) / C) seconds (RFC 9438, sections 4.2
// and 4.6).
func TestCubicReturnsToWMax(t *testing.T) {
	const window = 1000 * cubicSegment

	s := &cubicState{}

	w := s.reduce(window)
	if want := window * 7 / 10; w < want-1 || w > want {
		t.Fatalf("window after a loss = %d, want %d", w, want)
	}

	const rtt = 50 * time.Millisecond

	k := time.Duration(math.Cbrt(300/cubicC) * float64(time.Second))
	now := time.Unix(0, 0)

	for end := now.Add(k); now.Before(end); now = now.Add(rtt) {
		w = s.avoid(now, w, w, cubicSegment, rtt)
		if w > window*101/100 {
			t.Fatalf("window %d over W_max (%d) %v before K", w, window, end.Sub(now))
		}
	}

	if w < window*98/100 {
		t.Errorf("window after K (%v) = %d, want about W_max (%d)", k, w, window)
	}
}

// Fast convergence: a second loss below W_max lowers the plateau further, to
// make room for the flow that took the capacity (section 4.7).
func TestCubicFastConvergence(t *testing.T) {
	s := &cubicState{}

	w := s.reduce(1_000_000)
	s.reduce(w)

	if want := float64(w) * 0.85; math.Abs(s.wMax-want) > 1 {
		t.Errorf("W_max after a loss below it = %.0f, want %.0f", s.wMax, want)
	}
}

// Time nothing filled the window does not move the curve (section 5.8): the
// window must not leap when the sender comes back.
func TestCubicIdleDoesNotGrow(t *testing.T) {
	const rtt = 50 * time.Millisecond

	s := &cubicState{}
	now := time.Unix(0, 0)
	w := s.reduce(1000 * cubicSegment)
	w = s.avoid(now, w, w, cubicSegment, rtt)

	got := s.avoid(now.Add(time.Minute), w, w, cubicSegment, rtt)
	if got > w*102/100 {
		t.Errorf("window after a minute idle = %d, from %d", got, w)
	}
}

// Slow start ends when eight RTTs in a row are over the least by an eighth
// of it, and not on a few late ones.
func TestSlowStartEndsOnDelay(t *testing.T) {
	const least = 80 * time.Millisecond

	s := &cubicState{}

	for i := range 80 {
		rtt := least + 30*time.Millisecond
		if i%8 == 3 {
			rtt = least + time.Millisecond
		}

		if s.slowStartOver(rtt, least) {
			t.Fatalf("slow start ended on sample %d, though one RTT in eight shows no queue", i+1)
		}
	}

	for i := range 8 {
		if over := s.slowStartOver(least+11*time.Millisecond, least); over != (i == 7) {
			t.Fatalf("sample %d of a standing queue: slow start over = %v", i+1, over)
		}
	}
}

// The window stops at maxWindowSegments however much is acknowledged.
func TestCubicWindowBound(t *testing.T) {
	c := newReno(cubicSegment)

	c.cubic = &cubicState{}

	rtt := &rttState{
		smoothedRTT: 50 * time.Millisecond,
		latestRTT:   50 * time.Millisecond,
		minRTT:      50 * time.Millisecond,
	}

	for range 20 {
		c.congestionPendingAcks = c.congestionWindow
		c.growCubic(time.Unix(0, 0), rtt)
	}

	if want := maxWindowSegments * cubicSegment; c.congestionWindow != want {
		t.Errorf("window = %d, want %d", c.congestionWindow, want)
	}

	if c.state() == congestionSlowStart {
		t.Error("still in slow start at the bound")
	}
}

// A timer that fires late costs a paced client nothing: it sends what it
// could have since. Something else stopping it ends that.
func TestPacerCatchesUp(t *testing.T) {
	const (
		window = 1000 * cubicSegment
		rtt    = 50 * time.Millisecond
		late   = 5 * time.Millisecond
	)

	now := time.Unix(0, 0)
	p := &pacerState{catchUp: true}
	p.init(now, 10*cubicSegment, time.Millisecond)

	send := func() (n int) {
		p.advance(now, window, rtt)

		for {
			if ok, _ := p.canSend(now); !ok {
				return n
			}

			p.packetSent(now, cubicSegment, window, rtt)

			n++
		}
	}

	send()

	now = now.Add(late)

	// 1.25 windows per RTT.
	want := pacerBytesForInterval(late, window, rtt) / cubicSegment
	if got := send(); got < want-1 || got > want+1 {
		t.Errorf("%v late, the sender sent %d packets, want %d", late, got, want)
	}

	p.stopCatchUp()

	now = now.Add(time.Second)

	burst := (10*cubicSegment + pacerBytesForInterval(time.Millisecond, window, rtt)) / cubicSegment
	if got := send(); got > burst+1 {
		t.Errorf("a second after something else stopped it, the sender sent %d packets at once, want %d at most", got, burst+1)
	}
}

// Acknowledgements closer together than the pacer's delays do not hold a
// bulk sender back. Upstream credits its pacer only when the loop's timer
// fires, and each acknowledgement reschedules that timer: the sender stood
// still until they stopped.
func TestClientSendsWhileAcknowledged(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tc := newProfileTestConn(t, profiles.ChromeMacOS().Name(), func(p *transportParameters) {
			p.initialMaxData = 1 << 30
			p.initialMaxStreamDataBidiRemote = 1 << 30
			p.initialMaxStreamsBidi = 10
		})
		tc.readFlight()
		tc.serverFlight()
		tc.readFlight()
		tc.serverOneRTT(debugFrameHandshakeDone{})

		s, err := tc.conn.NewStream(canceledContext())
		if err != nil {
			t.Fatal(err)
		}

		go func() {
			buf := make([]byte, 64<<10)
			for {
				if _, err := s.Write(buf); err != nil {
					return
				}
			}
		}()

		const (
			rtt  = 50 * time.Millisecond
			tick = 100 * time.Microsecond
		)

		type sent struct {
			at  time.Time
			num packetNumber
		}

		var (
			flight []sent
			first  packetNumber = -1
			bytes  int
		)

		// Each tick acknowledges at most two packets an RTT after they went,
		// a steady trickle; once the window is large, count a second.
		start := time.Now()
		counted := time.Duration(0)

		for time.Since(start) < 3*time.Second {
			for d := tc.readDatagram(); d != nil; d = tc.readDatagram() {
				for _, p := range d.packets {
					if p.ptype != packetType1RTT {
						continue
					}

					if first < 0 {
						first = p.num
					}

					flight = append(flight, sent{time.Now(), p.num})

					if time.Since(start) >= 2*time.Second {
						bytes += cubicSegment
					}
				}

			}

			n := 0
			for n < min(len(flight), 2) && time.Since(flight[n].at) >= rtt {
				n++
			}

			if n > 0 {
				tc.serverOneRTT(debugFrameAck{
					ranges: []i64range[packetNumber]{{first, flight[n-1].num + 1}},
				})

				flight = flight[n:]
			}

			time.Sleep(tick)

			if time.Since(start) >= 2*time.Second {
				counted += tick
			}
		}

		// Two packets a tick is what the trickle lets through.
		link := float64(2*cubicSegment) / tick.Seconds()
		if got := float64(bytes) / counted.Seconds(); got < 0.8*link {
			t.Errorf("sent %.1f MB/s while acknowledged at %.1f MB/s", got/1e6, link/1e6)
		}
	})
}

// Persistent congestion starts over: the curve knows nothing of the window
// before it (RFC 9438, section 4.8).
func TestCubicPersistentCongestion(t *testing.T) {
	test := newRenoTest(t, cubicSegment)

	test.cc.cubic = &cubicState{wMax: 1000 * cubicSegment, prior: 1000 * cubicSegment}

	test.setRTT(20*time.Millisecond, 5*time.Millisecond)
	test.packetSent(appDataSpace, cubicSegment, func(p *sentPacket) { p.ackEliciting = true })
	test.advance(time.Second)

	lost := test.packetSent(appDataSpace, cubicSegment, func(p *sentPacket) { p.ackEliciting = true })

	test.advance(10 * time.Second)

	last := test.packetSent(appDataSpace, cubicSegment, func(p *sentPacket) { p.ackEliciting = true })

	test.packetLost(appDataSpace, lost)
	test.packetLost(appDataSpace, last)
	test.packetBatchEnd(appDataSpace)

	if want := test.cc.minimumCongestionWindow(); test.cc.congestionWindow != want {
		t.Fatalf("window = %d, want %d", test.cc.congestionWindow, want)
	}

	if s := *test.cc.cubic; s != (cubicState{}) {
		t.Errorf("CUBIC's state after persistent congestion = %+v, want none", s)
	}
}

// Bulk streams share the connection's allowance; one that only sends a
// request takes none of it, and a limit set in Config stands.
func TestSendBufferShared(t *testing.T) {
	c := &Conn{config: &Config{}}
	c.loss.cc = newReno(cubicSegment)
	c.loss.cc.cubic = &cubicState{}
	c.loss.cc.congestionWindow = maxWindowSegments * cubicSegment

	streams := make([]*Stream, 10)
	for i := range streams {
		streams[i] = &Stream{conn: c, outmaxbuf: 1 << 20}
	}

	c.sizeSendBuffer()

	const allowance = 2 * maxWindowSegments * cubicSegment

	for _, tt := range []struct {
		bulk int
		want int64
	}{
		{0, allowance},
		{1, allowance},
		{2, allowance / 2},
		{10, 1 << 20},
		{1, allowance},
	} {
		for i, s := range streams {
			s.setBulk(i < tt.bulk)
		}

		if got := streams[0].sendBufferSize(); got != tt.want {
			t.Errorf("with %d bulk streams, one buffers %d, want %d", tt.bulk, got, tt.want)
		}
	}

	limited := &Conn{config: &Config{MaxStreamWriteBufferSize: 64 << 10}}
	limited.loss.cc = c.loss.cc
	limited.sizeSendBuffer()

	if got := (&Stream{conn: limited, outmaxbuf: 64 << 10}).sendBufferSize(); got != 64<<10 {
		t.Errorf("with a 64 KB limit in Config, a stream buffers %d", got)
	}
}

// A stream stops counting as bulk once what it wrote is acknowledged, though
// it stays open: a count left behind would cut every later upload's share.
func TestBulkStreamCount(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tc := newProfileTestConn(t, profiles.ChromeMacOS().Name(), func(p *transportParameters) {
			p.initialMaxData = 1 << 30
			p.initialMaxStreamDataBidiRemote = 1 << 30
			p.initialMaxStreamsBidi = 10
		})
		tc.readFlight()
		tc.serverFlight()
		tc.readFlight()
		tc.serverOneRTT(debugFrameHandshakeDone{})

		s, err := tc.conn.NewStream(canceledContext())
		if err != nil {
			t.Fatal(err)
		}

		wrote := make(chan error, 1)

		go func() {
			_, err := s.Write(make([]byte, 3<<20))
			if err == nil {
				err = s.Flush()
			}

			wrote <- err
		}()

		synctest.Wait()

		if n := tc.conn.bulkStreams.Load(); n != 1 {
			t.Fatalf("%d bulk streams with a buffer full, want 1", n)
		}

		var first, last packetNumber = -1, -1

		for idle := 0; idle < 100; idle++ {
			for d := tc.readDatagram(); d != nil; d = tc.readDatagram() {
				for _, p := range d.packets {
					if p.ptype != packetType1RTT {
						continue
					}

					if first < 0 {
						first = p.num
					}

					last, idle = p.num, 0
				}
			}

			if last >= 0 {
				tc.serverOneRTT(debugFrameAck{
					ranges: []i64range[packetNumber]{{first, last + 1}},
				})
			}

			time.Sleep(time.Millisecond)
		}

		if err := <-wrote; err != nil {
			t.Fatal(err)
		}

		if n := tc.conn.bulkStreams.Load(); n != 0 {
			t.Errorf("%d bulk streams with everything acknowledged and the stream open, want 0", n)
		}
	})
}
