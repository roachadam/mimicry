package quic

// mimicry: limits a server lowers after accepting 0-RTT
// (profile.QUICLoweredLimits; client_params.go), on upstream's synthetic
// peer resuming a ticket it issued.

import (
	"context"
	"errors"
	"io"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	tls "github.com/roachadam/utls"

	"github.com/roachadam/mimicry/internal/fingerprint"
	"github.com/roachadam/mimicry/internal/handshake"
	"github.com/roachadam/mimicry/profile"
	"github.com/roachadam/mimicry/profiles"
)

// rememberedLimits are the limits of the connection that issues the
// ticket; lowered, the lower ones the resumed connection's server may
// announce (the captures' values).
const (
	rememberedData       = 786432
	rememberedStreamData = 524288
	rememberedStreams    = 100
	loweredData          = 196608
	loweredStreamData    = 131072
	loweredStreams       = 10
)

// TestClientLoweredLimits: a server that accepted 0-RTT and then announces
// a limit below the remembered one is closed on as the profile says, with
// the reason of the first lowered limit in the profile's order, and the
// connection ends with ErrLimitsLowered, its handshake never complete.
// Chrome closes before its Finished, in Initial, Handshake and 1-RTT
// packets of one padded datagram; Safari sends its Finished and ACKs
// first, then the close in a Handshake packet alone. Without a close in
// the profile, without a lowered limit, or with 0-RTT rejected, the
// handshake completes, and the larger limits hold as before.
func TestClientLoweredLimits(t *testing.T) {
	chrome := &profile.QUICLoweredLimits{
		Close:     profile.LoweredCloseFlight,
		ErrorCode: uint64(errProtocolViolation),
		FrameType: 0x06,
		Reasons: []profile.QUICLoweredReason{
			{
				Limit:  profile.LimitStreamsBidi,
				Reason: "163:new bidirectional limit {new} decreases the current limit: {current}",
			},
			{
				Limit:  profile.LimitStreamsUni,
				Reason: "163:new unidirectional limit {new} decreases the current limit: {current}",
			},
			{
				Limit:  profile.LimitStreamData,
				Reason: "163:new stream max data {new} decreases current limit: {current}",
			},
			{
				Limit:  profile.LimitData,
				Reason: "163:new session max data {new} decreases current limit: {current}",
			},
		},
		Reconnect: true,
	}

	const safariReason = "TP value has decreased after 0-RTT"

	safari := &profile.QUICLoweredLimits{
		Close:     profile.LoweredCloseFinished,
		ErrorCode: uint64(errProtocolViolation),
		FrameType: 0x06,
	}
	for _, l := range []string{profile.LimitStreamsBidi, profile.LimitStreamsUni, profile.LimitStreamData, profile.LimitData} {
		safari.Reasons = append(safari.Reasons, profile.QUICLoweredReason{
			Limit:  l,
			Reason: safariReason,
		})
	}

	lowerData := func(p *transportParameters) {
		p.initialMaxData = loweredData
	}
	lowerStreamData := func(p *transportParameters) {
		p.initialMaxStreamDataBidiLocal = loweredStreamData
		p.initialMaxStreamDataBidiRemote = loweredStreamData
		p.initialMaxStreamDataUni = loweredStreamData
	}
	lowerBidi := func(p *transportParameters) {
		p.initialMaxStreamsBidi = loweredStreams
	}
	lowerUni := func(p *transportParameters) {
		p.initialMaxStreamsUni = loweredStreams
	}
	lowerAll := func(p *transportParameters) {
		lowerData(p)
		lowerStreamData(p)
		lowerBidi(p)
		lowerUni(p)
	}

	for _, tt := range []struct {
		name    string
		profile string
		lowered *profile.QUICLoweredLimits
		// lower changes the resumed connection's server parameters.
		lower func(*transportParameters)
		// rejected: the server declines 0-RTT.
		rejected bool
		// close is the close expected (a profile.LoweredClose value),
		// reason its phrase; empty: none, the handshake completes.
		close  string
		reason string
	}{
		{
			name:    "flight/streamsBidi",
			profile: profiles.ChromeMacOS().Name(),
			lowered: chrome,
			lower:   lowerBidi,
			close:   profile.LoweredCloseFlight,
			reason:  "163:new bidirectional limit 10 decreases the current limit: 100",
		},
		{
			name:    "flight/streamsUni",
			profile: profiles.ChromeMacOS().Name(),
			lowered: chrome,
			lower:   lowerUni,
			close:   profile.LoweredCloseFlight,
			reason:  "163:new unidirectional limit 10 decreases the current limit: 100",
		},
		{
			name:    "flight/streamData",
			profile: profiles.ChromeMacOS().Name(),
			lowered: chrome,
			lower:   lowerStreamData,
			close:   profile.LoweredCloseFlight,
			reason:  "163:new stream max data 131072 decreases current limit: 524288",
		},
		{
			name:    "flight/streamData-uni-only",
			profile: profiles.ChromeMacOS().Name(),
			lowered: chrome,
			lower: func(p *transportParameters) {
				p.initialMaxStreamDataUni = loweredStreamData
			},
			close:  profile.LoweredCloseFlight,
			reason: "163:new stream max data 131072 decreases current limit: 524288",
		},
		{
			name:    "flight/data",
			profile: profiles.ChromeMacOS().Name(),
			lowered: chrome,
			lower:   lowerData,
			close:   profile.LoweredCloseFlight,
			reason:  "163:new session max data 196608 decreases current limit: 786432",
		},
		{
			name:    "flight/several",
			profile: profiles.ChromeMacOS().Name(),
			lowered: chrome,
			lower: func(p *transportParameters) {
				lowerData(p)
				lowerStreamData(p)
				lowerUni(p)
			},
			close:  profile.LoweredCloseFlight,
			reason: "163:new unidirectional limit 10 decreases the current limit: 100",
		},
		{
			name:    "finished/data",
			profile: profiles.SafariMacOS().Name(),
			lowered: safari,
			lower:   lowerData,
			close:   profile.LoweredCloseFinished,
			reason:  safariReason,
		},
		{
			name:    "finished/all",
			profile: profiles.SafariMacOS().Name(),
			lowered: safari,
			lower:   lowerAll,
			close:   profile.LoweredCloseFinished,
			reason:  safariReason,
		},
		{
			name:    "none-lowered",
			profile: profiles.ChromeMacOS().Name(),
			lowered: chrome,
			lower: func(p *transportParameters) {
				p.initialMaxData = 2 * rememberedData
			},
		},
		{
			name:    "close-empty",
			profile: profiles.ChromeMacOS().Name(),
			lowered: &profile.QUICLoweredLimits{},
			lower:   lowerAll,
		},
		{
			name:    "unmeasured",
			profile: profiles.ChromeMacOS().Name(),
			lower:   lowerAll,
		},
		{
			name:     "0rtt-rejected",
			profile:  profiles.ChromeMacOS().Name(),
			lowered:  chrome,
			lower:    lowerAll,
			rejected: true,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				named, err := profiles.ByName(tt.profile)
				if err != nil {
					t.Fatal(err)
				}

				prof := named.Spec()
				prof.QUIC.LoweredLimits = tt.lowered

				tc := newResumedTestConn(t, prof, tt.lower, tt.rejected)
				testLoweredLimits(t, tc, prof.QUIC, tt.rejected, tt.close, tt.reason)
			})
		})
	}
}

func testLoweredLimits(t *testing.T, tc *testConn, p *profile.QUIC, rejected bool, closeMode, reason string) {
	t.Helper()

	// A request in 0-RTT.
	s := newLocalStream(t, tc, bidiStream)
	if _, err := s.Write([]byte("request")); err != nil {
		t.Fatal(err)
	}

	_ = s.Flush()

	tc.conn.Uncork()

	sent0RTT := false
	for _, d := range readLoweredFlight(tc) {
		for _, pk := range d.packets {
			sent0RTT = sent0RTT || pk.ptype == packetType0RTT
		}
	}

	if !sent0RTT {
		t.Fatal("no 0-RTT packet before the server's flight")
	}

	// The server's flight in one datagram, as servers send it.
	in := tc.newDatagramWithFrames(packetTypeInitial,
		debugFrameCrypto{data: tc.cryptoDataIn[tls.QUICEncryptionLevelInitial]})
	hs := tc.newDatagramWithFrames(packetTypeHandshake,
		debugFrameCrypto{data: tc.cryptoDataIn[tls.QUICEncryptionLevelHandshake]})
	in.packets = append(in.packets, hs.packets...)
	tc.write(in)

	flight := readLoweredFlight(tc)
	switch closeMode {
	case profile.LoweredCloseFlight:
		checkFlightClose(t, flight, p, reason)
	case profile.LoweredCloseFinished:
		checkFinishedClose(t, flight, p, reason)
	default:
		checkNoClose(t, tc, flight, rejected)

		return
	}

	// The server's answer in 1-RTT, as quic-go answers a 0-RTT request:
	// no request reads it.
	tc.writeFrames(packetType1RTT, debugFrameStream{
		id:   s.id,
		data: []byte("response"),
		fin:  true,
	})

	if _, err := io.ReadAll(s); err == nil {
		t.Error("the stream read the server's answer on a connection closed on lowered limits")
	}

	if err := tc.conn.Err(); !errors.Is(err, ErrLimitsLowered) {
		t.Errorf("Err = %v, want ErrLimitsLowered", err)
	}

	if err := tc.conn.WaitHandshake(canceledContext()); !errors.Is(err, ErrLimitsLowered) {
		t.Errorf("WaitHandshake = %v, want ErrLimitsLowered", err)
	}

	select {
	case <-tc.conn.HandshakeComplete():
		t.Error("the handshake is reported complete")
	case <-tc.conn.FinishedSent():
		t.Error("the Finished is reported sent")
	default:
	}
}

// loweredDatagram is a datagram the client sent, with its size on the
// wire.
type loweredDatagram struct {
	*testDatagram

	size int
}

// readLoweredFlight reads every datagram the client has sent.
func readLoweredFlight(tc *testConn) []loweredDatagram {
	tc.t.Helper()

	var out []loweredDatagram

	for {
		synctest.Wait()
		tc.endpoint.sentDatagramsMu.Lock()

		size := -1
		if len(tc.endpoint.sentDatagrams) > 0 {
			size = len(tc.endpoint.sentDatagrams[0].b)
		}

		tc.endpoint.sentDatagramsMu.Unlock()

		d := tc.readDatagram()
		if d == nil {
			return out
		}

		out = append(out, loweredDatagram{
			testDatagram: d,
			size:         size,
		})
	}
}

// wantLoweredClose reports whether f is the close p's profile sends on
// lowered limits with reason.
func wantLoweredClose(f debugFrame, p *profile.QUIC, reason string) bool {
	c, ok := f.(debugFrameConnectionCloseTransport)

	return ok && uint64(c.code) == p.LoweredLimits.ErrorCode && c.frameType == p.LoweredLimits.FrameType && c.reason == reason
}

// checkFlightClose: one datagram of the profile's size, an Initial, a
// Handshake and a 1-RTT packet, each with the close alone: no Finished, no
// ACK, no 0-RTT packet.
func checkFlightClose(t *testing.T, flight []loweredDatagram, p *profile.QUIC, reason string) {
	t.Helper()

	if len(flight) != 1 {
		t.Fatalf("%d datagrams after the server's flight, want the close alone", len(flight))
	}

	d := flight[0]
	if d.size != p.DatagramSize {
		t.Errorf("the close's datagram is %d bytes, want %d", d.size, p.DatagramSize)
	}

	var types []packetType
	for _, pk := range d.packets {
		types = append(types, pk.ptype)

		if len(pk.frames) != 1 || !wantLoweredClose(pk.frames[0], p, reason) {
			t.Errorf("%v packet carries %v, want CONNECTION_CLOSE %#x frame type %#x %q alone", pk.ptype, pk.frames, p.LoweredLimits.ErrorCode, p.LoweredLimits.FrameType, reason)
		}
	}

	if want := []packetType{packetTypeInitial, packetTypeHandshake, packetType1RTT}; !slices.Equal(types, want) {
		t.Errorf("close in %v packets, want %v", types, want)
	}
}

// checkFinishedClose: the Finished in a Handshake packet first, nothing in
// 0-RTT or 1-RTT, then a datagram with a Handshake packet carrying the
// close alone.
func checkFinishedClose(t *testing.T, flight []loweredDatagram, p *profile.QUIC, reason string) {
	t.Helper()

	if len(flight) < 2 {
		t.Fatalf("%d datagrams after the server's flight, want the Finished, then the close", len(flight))
	}

	finished := false
	for _, d := range flight[:len(flight)-1] {
		for _, pk := range d.packets {
			for _, f := range pk.frames {
				switch f.(type) {
				case debugFrameCrypto:
					finished = finished || pk.ptype == packetTypeHandshake
				case debugFrameConnectionCloseTransport:
					t.Errorf("a close in %v packet before the Finished's datagrams ended", pk.ptype)
				}
			}

			if pk.ptype == packetType0RTT || pk.ptype == packetType1RTT {
				t.Errorf("a %v packet before the close: %v", pk.ptype, pk.frames)
			}
		}
	}

	if !finished {
		t.Error("no Finished before the close")
	}

	last := flight[len(flight)-1]
	if len(last.packets) != 1 || last.packets[0].ptype != packetTypeHandshake ||
		len(last.packets[0].frames) != 1 || !wantLoweredClose(last.packets[0].frames[0], p, reason) {
		t.Errorf("the last datagram is %v, want a Handshake packet with CONNECTION_CLOSE %#x frame type %#x %q alone", last.testDatagram, p.LoweredLimits.ErrorCode, p.LoweredLimits.FrameType, reason)
	}
}

// checkNoClose: the handshake completes with no close, and the
// connection keeps the remembered data and stream limits where larger
// (RFC 9000, section 7.4.1), or takes the new ones after a rejection.
func checkNoClose(t *testing.T, tc *testConn, flight []loweredDatagram, rejected bool) {
	t.Helper()

	for _, d := range flight {
		for _, pk := range d.packets {
			for _, f := range pk.frames {
				if _, ok := f.(debugFrameConnectionCloseTransport); ok {
					t.Errorf("close in %v packet: %v", pk.ptype, f)
				}
			}
		}
	}

	if err := tc.conn.WaitHandshake(canceledContext()); err != nil {
		t.Fatalf("WaitHandshake = %v, want the handshake complete", err)
	}

	if got := tc.conn.EarlyData(); got == rejected {
		t.Errorf("EarlyData = %v, want %v", got, !rejected)
	}

	if rejected {
		return
	}

	var maxData, maxBidi, maxUni int64

	err := tc.conn.runOnLoop(context.Background(), func(_ time.Time, c *Conn) {
		maxData = c.streams.outflow.max
		maxBidi = c.streams.localLimit[bidiStream].max
		maxUni = c.streams.localLimit[uniStream].max
	})
	if err != nil {
		t.Fatal(err)
	}

	if maxData < rememberedData || maxBidi < rememberedStreams || maxUni < rememberedStreams {
		t.Errorf("limits: data %d, bidirectional streams %d, unidirectional %d; want at least the remembered %d, %d, %d",
			maxData, maxBidi, maxUni, rememberedData, rememberedStreams, rememberedStreams)
	}
}

// newResumedTestConn is a client connection with prof that resumes, with
// 0-RTT, a ticket the synthetic server issued on an earlier connection
// announcing the remembered limits; lower changes the limits the server
// announces to it. With rejected the server declines 0-RTT.
func newResumedTestConn(t *testing.T, prof *profile.Spec, lower func(*transportParameters), rejected bool) *testConn {
	t.Helper()

	cache := tls.NewLRUClientSessionCache(1)
	ticketKey := [32]byte{1}
	peerTLS := func(c *tls.QUICConfig) {
		c.EnableSessionEvents = true
		c.TLSConfig.SetSessionTicketKeys([][32]byte{ticketKey})
	}
	remembered := func(p *transportParameters) {
		p.initialMaxData = rememberedData
		p.initialMaxStreamDataBidiLocal = rememberedStreamData
		p.initialMaxStreamDataBidiRemote = rememberedStreamData
		p.initialMaxStreamDataUni = rememberedStreamData
		p.initialMaxStreamsBidi = rememberedStreams
		p.initialMaxStreamsUni = rememberedStreams
	}

	first := newCachedProfileTestConn(t, prof, false, cache, peerTLS, remembered)
	first.readFlight()
	first.serverFlight()
	first.readFlight()

	if err := first.peerTLSConn.SendSessionTicket(tls.QUICSessionTicketOptions{
		EarlyData: true,
	}); err != nil {
		t.Fatal(err)
	}

	var ticket []byte

	for {
		e := first.peerTLSConn.NextEvent()
		if e.Kind == tls.QUICNoEvent {
			break
		}

		if e.Kind == tls.QUICWriteData && e.Level == tls.QUICEncryptionLevelApplication {
			ticket = append(ticket, e.Data...)
		}
	}

	first.serverOneRTT(debugFrameCrypto{
		data: ticket,
	})
	first.readFlight()

	tc := newCachedProfileTestConn(t, prof, true, cache, peerTLS, remembered, lower, func(tc *testConn) {
		tc.peerDeclinesEarly = rejected
	})
	if !tc.conn.client.early {
		t.Fatal("the resumed connection offers no 0-RTT")
	}

	return tc
}

// newCachedProfileTestConn is newProfileTestConn for prof, whose
// ClientHello resumes a ticket from cache when resumed, and whose tickets
// go in cache.
func newCachedProfileTestConn(t *testing.T, prof *profile.Spec, resumed bool, cache tls.ClientSessionCache, opts ...any) *testConn {
	t.Helper()

	plan := fingerprint.Compile(prof)

	hello := plan.QUICHello()
	if resumed {
		hello = plan.ResumedQUICHello(true)
	}

	spec, err := handshake.Spec(hello)
	if err != nil {
		t.Fatal(err)
	}

	tlsConfig := newTestTLSConfig(clientSide)
	tlsConfig.ServerName = "example.com"
	tlsConfig.ClientSessionCache = cache
	// As handshake.TLSConfig: pre_shared_key only with a ticket, and
	// empty while GREASE ECH sizes the hello, before the ticket is read.
	tlsConfig.PreferSkipResumptionOnNilExtension = true
	tlsConfig.OmitEmptyPsk = true

	cc, _, err := newClientConfig(DialConfig{
		Profile: prof.QUIC,
		Hello:   spec,
		TLS:     tlsConfig,
	})
	if err != nil {
		t.Fatal(err)
	}

	opts = append([]any{
		func(c *Config) {
			c.TLSConfig = tlsConfig
			c.client = cc
		},
		func(p *transportParameters) {
			p.originalDstConnID = cc.dcid
		},
	}, opts...)

	return newTestConn(t, clientSide, opts...)
}
