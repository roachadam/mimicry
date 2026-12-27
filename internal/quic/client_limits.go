package quic

// mimicry: a client's answer to a server that lowers its limits after
// accepting 0-RTT (profile.QUIC.LimitsReduced). Not in upstream; see
// UPSTREAM.md.

import (
	"errors"
	"time"

	"github.com/roachadam/mimicry/profile"
)

// ErrLimitsReduced is the error of a client connection that closed itself
// because the server accepted its 0-RTT and then lowered a limit below the
// remembered one (profile.QUICLimitsReduced).
var ErrLimitsReduced = errors.New("quic: the server lowered its limits after accepting 0-RTT")

// limitCheck is one kind of limit on a resumed connection: whether the
// server's transport parameters lowered it below the remembered value, and
// whether what the client sent in 0-RTT already goes past the lowered one.
type limitCheck struct {
	rule     *profile.QUICLimitReduced
	lowered  bool
	exceeded bool
	apply    func()
}

// closes reports whether the check's rule closes the connection.
func (l limitCheck) closes() bool {
	if l.rule == nil || !l.lowered {
		return false
	}

	switch l.rule.Close {
	case profile.LimitsCloseLowered:
		return true
	case profile.LimitsCloseExceeded:
		return l.exceeded
	}

	return false
}

// clientCheckLimits runs once the TLS events that brought the server's
// transport parameters are handled, when the connection sent 0-RTT: the
// server's EncryptedExtensions has told by then whether it accepted it
// (QUICRejectedEarlyData comes after QUICTransportParameters). With 0-RTT
// accepted, a limit the server lowered closes the connection or is
// applied, as the profile says; a rejection already reset flow control to
// the server's new values (clientResetFlowControl).
func (c *Conn) clientCheckLimits(now time.Time) {
	cc := c.client

	cc.checkLimits = false

	rules := cc.p.LimitsReduced
	if rules == nil || !cc.earlyOK.Load() {
		return
	}

	r, n := cc.remembered, cc.serverParams
	checks := []limitCheck{
		c.streamsCheck(rules.Streams, r, n),
		c.dataCheck(rules.Data, r, n),
	}

	for _, l := range checks {
		if l.closes() {
			c.setFinalError(ErrLimitsReduced)
			c.enterClosing(now, localTransportError{
				code:        transportError(l.rule.Code),
				reason:      l.rule.Reason,
				fromProfile: true,
			})

			return
		}
	}

	for _, l := range checks {
		if l.rule != nil && l.lowered && l.rule.Apply {
			l.apply()
		}
	}
}

// streamsCheck is initial_max_streams_bidi's check: the streams the client
// opened in 0-RTT count against the lowered limit.
func (c *Conn) streamsCheck(rule *profile.QUICLimitReduced, r, n transportParameters) limitCheck {
	lim := &c.streams.localLimit[bidiStream]

	lim.gate.lock()

	opened := lim.opened

	lim.unlock()

	return limitCheck{
		rule:     rule,
		lowered:  n.initialMaxStreamsBidi < r.initialMaxStreamsBidi,
		exceeded: opened > n.initialMaxStreamsBidi,
		apply: func() {
			lim.gate.lock()

			lim.max = n.initialMaxStreamsBidi

			lim.unlock()
		},
	}
}

// dataCheck is the check of initial_max_data and the stream windows: what
// the client sent in 0-RTT counts against the lowered connection window
// and each of its streams' lowered windows. Applied, nothing already sent
// is taken back: a window never drops below what went.
func (c *Conn) dataCheck(rule *profile.QUICLimitReduced, r, n transportParameters) limitCheck {
	l := limitCheck{
		rule: rule,
		lowered: n.initialMaxData < r.initialMaxData ||
			n.initialMaxStreamDataBidiLocal < r.initialMaxStreamDataBidiLocal ||
			n.initialMaxStreamDataBidiRemote < r.initialMaxStreamDataBidiRemote ||
			n.initialMaxStreamDataUni < r.initialMaxStreamDataUni,
		exceeded: c.streams.outflow.used > n.initialMaxData,
	}

	// Under tableMu, as clientApplyPeerWindows.
	c.streams.tableMu.Lock()
	defer c.streams.tableMu.Unlock()

	var open []*Stream

	for id, ms := range c.streams.streams {
		if ms.s == nil || id.initiator() != c.side {
			continue
		}

		open = append(open, ms.s)

		if ms.s.sentBeyond(c.streams.peerInitialMaxStreamDataRemote[id.streamType()]) {
			l.exceeded = true
		}
	}

	l.apply = func() {
		c.streams.outflow.max = max(n.initialMaxData, c.streams.outflow.used)

		c.streams.tableMu.Lock()
		defer c.streams.tableMu.Unlock()

		for _, s := range open {
			s.lowerSendWindow(c.streams.peerInitialMaxStreamDataRemote[s.id.streamType()])
		}
	}

	return l
}

// sentBeyond reports whether the stream has sent data past win.
func (s *Stream) sentBeyond(win int64) bool {
	s.outgate.lock()
	defer s.outUnlock()

	return s.outmaxsent > win
}

// lowerSendWindow lowers the stream's send window to win, never below what
// it has sent: data sent already is retransmitted if lost.
func (s *Stream) lowerSendWindow(win int64) {
	s.outgate.lock()
	defer s.outUnlock()

	win = max(win, s.outmaxsent)
	if win >= s.outwin {
		return
	}

	s.outwin = win
	if s.out.end > s.outwin {
		s.outblocked.setUnsent()
	}
}
