package quic

import (
	"testing"
	"testing/synctest"

	"github.com/roachadam/mimicry/profiles"
)

// TestClientCancelledResponseReturnsCredit: a response whose last bytes, FIN
// included, were already on the way when the request was cancelled is counted
// and its credit returned, and the stream is forgotten, though the server
// answers STOP_SENDING with no RESET_STREAM (RFC 9000, section 3.5).
func TestClientCancelledResponseReturnsCredit(t *testing.T) {
	for _, name := range []string{
		profiles.ChromeMacOS().Name(),
		profiles.FirefoxMacOS().Name(),
		profiles.SafariMacOS().Name(),
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				testClientCancelledResponse(t, name)
			})
		})
	}
}

func testClientCancelledResponse(t *testing.T, name string) {
	const chunk = 1000

	tc := newProfileTestConn(t, name, permissiveTransportParameters)
	tc.readFlight()
	tc.serverFlight()
	tc.readFlight()

	// testConn reads only the first maxTestKeyPhases keys.
	tc.conn.keysAppData.updateAfter = maxPacketNumber

	s := newLocalStream(t, tc, bidiStream)

	if _, err := s.Write([]byte("request")); err != nil {
		t.Fatal(err)
	}

	_ = s.Flush()

	tc.readFlight()

	// As internal/h3 cancels a request.
	_ = s.StopSending(1)
	s.Reset(1)
	tc.readFlight()

	in := &tc.conn.streams.inflow
	used, limit := in.usedLimit, in.newLimit

	// Most of the connection's window: every profile's share is due by then.
	size := in.sentLimit / 4 * 3 / chunk * chunk
	for off := int64(0); off < size; off += chunk {
		tc.serverOneRTT(debugFrameStream{
			id:   s.id,
			off:  off,
			data: make([]byte, chunk),
			fin:  off+chunk == size,
		})

		if off/chunk%50 == 0 {
			tc.readFlight()
			tc.serverOneRTT(debugFrameAck{
				ranges: []i64range[packetNumber]{{0, tc.pnumMax[appDataSpace] + 1}},
			})
		}
	}

	tc.readFlight()
	tc.serverOneRTT(debugFrameAck{
		ranges: []i64range[packetNumber]{{0, tc.pnumMax[appDataSpace] + 1}},
	})
	tc.readFlight()

	if got := in.usedLimit - used; got != size {
		t.Errorf("bytes counted against the connection's limit: %d, want %d", got, size)
	}

	// Safari's limit follows usedLimit, with its next MAX_STREAM_DATA.
	if !tc.conn.streamWindowCredit() {
		if returned := in.newLimit - limit + in.credit.Load(); returned != size || in.newLimit == limit {
			t.Errorf("credit returned: %d, limit raised by %d, want %d", returned, in.newLimit-limit, size)
		}
	}

	if tc.conn.streams.streams[s.id].s != nil {
		t.Error("the finished stream is still held")
	}
}
