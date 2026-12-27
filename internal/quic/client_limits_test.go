package quic

// mimicry: a client's answer to a server that lowers its limits after
// accepting 0-RTT (client_limits.go), on upstream's synthetic peer
// (testConn).

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"github.com/roachadam/mimicry/profile"
	"github.com/roachadam/mimicry/profiles"
)

// A server that accepted 0-RTT and lowered a limit below the one the
// client remembered: the client closes as quic.limitsReduced says, keeps
// to the lowered limit, or keeps the remembered one. No capture server can
// lower them while accepting 0-RTT but h3-limits-reduced's, so its rules
// need these rows: closing late or never, a client sends past the server's
// limits and the server ends the connection (FLOW_CONTROL_ERROR,
// STREAM_LIMIT_ERROR). The synthetic peer cannot accept 0-RTT, so each row
// leaves the connection as an accepted resumption would before the
// server's flight (resumeAccepted).
func TestClientLimitsReduced(t *testing.T) {
	const (
		reason = "limit reduced"
		code   = profile.QUICErrorCode(errProtocolViolation)
	)

	closes := func(when string) *profile.QUICLimitReduced {
		return &profile.QUICLimitReduced{
			Close:  when,
			Code:   code,
			Reason: reason,
		}
	}
	applies := &profile.QUICLimitReduced{
		Apply: true,
	}
	fewerStreams := func(p *transportParameters) {
		p.initialMaxStreamsBidi = 2
	}
	lessData := func(p *transportParameters) {
		p.initialMaxData = 16 << 10
		p.initialMaxStreamDataBidiRemote = 8 << 10
	}

	for _, tt := range []struct {
		name   string
		rules  *profile.QUICLimitsReduced
		server func(*transportParameters)
		// opened are the streams opened in 0-RTT; rejected has the
		// server reject 0-RTT.
		opened   int
		rejected bool
		// wantClose: the client closes; otherwise the limits it keeps.
		wantClose   bool
		wantStreams int64
		wantData    int64
	}{
		{
			name:        "not measured, the remembered limits hold",
			server:      fewerStreams,
			opened:      1,
			wantStreams: rememberedLimits.initialMaxStreamsBidi,
			wantData:    rememberedLimits.initialMaxData,
		},
		{
			name: "streams lowered, close when lowered",
			rules: &profile.QUICLimitsReduced{
				Streams: closes(profile.LimitsCloseLowered),
			},
			server:    fewerStreams,
			opened:    1,
			wantClose: true,
		},
		{
			name: "streams lowered within what 0-RTT opened, close when exceeded",
			rules: &profile.QUICLimitsReduced{
				Streams: closes(profile.LimitsCloseExceeded),
			},
			server:      fewerStreams,
			opened:      2,
			wantStreams: rememberedLimits.initialMaxStreamsBidi,
			wantData:    rememberedLimits.initialMaxData,
		},
		{
			name: "streams lowered below what 0-RTT opened, close when exceeded",
			rules: &profile.QUICLimitsReduced{
				Streams: closes(profile.LimitsCloseExceeded),
			},
			server:    fewerStreams,
			opened:    3,
			wantClose: true,
		},
		{
			name: "streams lowered, applied",
			rules: &profile.QUICLimitsReduced{
				Streams: applies,
			},
			server:      fewerStreams,
			opened:      1,
			wantStreams: 2,
			wantData:    rememberedLimits.initialMaxData,
		},
		{
			name: "data lowered, close when lowered",
			rules: &profile.QUICLimitsReduced{
				Streams: closes(profile.LimitsCloseLowered),
				Data:    closes(profile.LimitsCloseLowered),
			},
			server:    lessData,
			opened:    1,
			wantClose: true,
		},
		{
			name: "data lowered, applied; the streams' rule is not the data's",
			rules: &profile.QUICLimitsReduced{
				Streams: closes(profile.LimitsCloseLowered),
				Data:    applies,
			},
			server:      lessData,
			opened:      1,
			wantStreams: rememberedLimits.initialMaxStreamsBidi,
			wantData:    16 << 10,
		},
		{
			name: "0-RTT rejected: nothing to check",
			rules: &profile.QUICLimitsReduced{
				Streams: closes(profile.LimitsCloseLowered),
			},
			server:      fewerStreams,
			opened:      1,
			rejected:    true,
			wantStreams: rememberedLimits.initialMaxStreamsBidi,
			wantData:    rememberedLimits.initialMaxData,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				tc := newProfileTestConn(t, profiles.ChromeMacOS().Name(),
					func(q *profile.QUIC) {
						q.LimitsReduced = tt.rules
					},
					func(p *transportParameters) {
						p.initialMaxData = rememberedLimits.initialMaxData
						p.initialMaxStreamDataBidiRemote = rememberedLimits.initialMaxStreamDataBidiRemote
						p.initialMaxStreamDataUni = rememberedLimits.initialMaxStreamDataUni
						p.initialMaxStreamsBidi = rememberedLimits.initialMaxStreamsBidi
						p.initialMaxStreamsUni = rememberedLimits.initialMaxStreamsUni
					},
					tt.server)
				tc.readFlight()
				tc.resumeAccepted(!tt.rejected)

				for range tt.opened {
					if _, err := tc.conn.NewStream(canceledContext()); err != nil {
						t.Fatal(err)
					}
				}

				tc.serverFlight()

				var closed []debugFrameConnectionCloseTransport

				for _, f := range tc.readCloses() {
					if f.code != errNo || f.reason != "" {
						closed = append(closed, f)
					}
				}

				if tt.wantClose {
					if len(closed) == 0 || closed[0].code != transportError(code) || closed[0].reason != reason {
						t.Fatalf("closes %+v, want %v %q", closed, transportError(code), reason)
					}

					return
				}

				if len(closed) > 0 {
					t.Fatalf("closed with %+v, want the connection open", closed)
				}

				var streams, data int64

				err := tc.conn.runOnLoop(context.Background(), func(_ time.Time, c *Conn) {
					lim := &c.streams.localLimit[bidiStream]

					lim.gate.lock()

					streams = lim.max

					lim.unlock()

					data = c.streams.outflow.max
				})
				if err != nil {
					t.Fatal(err)
				}

				if streams != tt.wantStreams || data != tt.wantData {
					t.Errorf("limits: %d bidirectional streams, %d bytes; want %d, %d", streams, data, tt.wantStreams, tt.wantData)
				}
			})
		})
	}
}

// rememberedLimits are the limits of the ticket a resumeAccepted
// connection resumed.
var rememberedLimits = transportParameters{
	initialMaxData:                 1 << 20,
	initialMaxStreamDataBidiRemote: 256 << 10,
	initialMaxStreamDataUni:        256 << 10,
	initialMaxStreamsBidi:          100,
	initialMaxStreamsUni:           100,
}

// resumeAccepted leaves the connection as resuming a ticket with
// rememberedLimits does before the server's flight (QUICResumeSession,
// applyRememberedParams), its 0-RTT accepted or, with accepted false,
// rejected already. It sends nothing in 0-RTT, which the synthetic peer
// cannot read: its 0-RTT keys stay unset.
func (tc *testConn) resumeAccepted(accepted bool) {
	tc.t.Helper()

	err := tc.conn.runOnLoop(context.Background(), func(_ time.Time, c *Conn) {
		cc := c.client
		r := rememberedLimits

		cc.early = true
		cc.earlyOK.Store(accepted)

		cc.remembered = r
		c.streams.outflow.max = r.initialMaxData
		c.streams.peerInitialMaxStreamDataRemote[bidiStream] = r.initialMaxStreamDataBidiRemote
		c.streams.peerInitialMaxStreamDataRemote[uniStream] = r.initialMaxStreamDataUni
		c.streams.localLimit[bidiStream].setMax(r.initialMaxStreamsBidi)
		c.streams.localLimit[uniStream].setMax(r.initialMaxStreamsUni)
	})
	if err != nil {
		tc.t.Fatal(err)
	}
}
