package quic

// mimicry: a client's transport parameters as its profile lists them, and
// the server's, remembered with a ticket for 0-RTT. Not in upstream.

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"math/rand/v2"
	"strconv"
	"strings"
	"time"

	"github.com/roachadam/mimicry/internal/quic/quicwire"
	"github.com/roachadam/mimicry/profile"
)

// ErrLimitsLowered is the error of a client connection whose server
// accepted its 0-RTT, then announced a limit below the one remembered with
// the ticket (RFC 9000, section 7.4.1 forbids it), where the profile closes
// then (QUICLoweredLimits.Close): Conn.Err and Conn.WaitHandshake return
// it, and the handshake never completes. The browser sends the requests it
// had sent in 0-RTT again over TCP.
var ErrLimitsLowered = errors.New("quic: the server lowered a limit after accepting 0-RTT")

// tpEntry is one encoded transport parameter.
type tpEntry struct {
	id    uint64
	value []byte
	last  bool
}

// marshalProfileParams encodes p's transport parameters for one
// connection: scid as initial_source_connection_id, GREASE drawn with rng,
// those sent only when resuming (resumed) included, rtt as initial_rtt
// (left out when zero), in the profile's order.
func marshalProfileParams(p *profile.QUIC, scid []byte, resumed bool, rtt time.Duration, version uint32, rng *rand.Rand) ([]byte, error) {
	var entries []tpEntry
	for i := range p.TransportParameters {
		tp := &p.TransportParameters[i]
		if tp.Resumed && !resumed {
			continue
		}

		e := tpEntry{
			id:   uint64(tp.ID),
			last: tp.Last,
		}
		switch {
		case tp.ID == profile.GREASETransportParameter:
			// 31 * N + 27 for a random N, the whole varint range (RFC 9000,
			// section 18.1).
			e.id = 27 + 31*rng.Uint64N((quicwire.MaxVarint-27)/31+1)
			e.value = randomBytes(rng, rng.IntN(tp.MaxLength+1))

		case tp.ID == profile.TPInitialSourceConnectionID:
			e.value = scid
		case tp.ID == profile.TPInitialRTT:
			if rtt <= 0 {
				continue
			}

			e.value = quicwire.AppendVarint(nil, uint64(rtt.Microseconds()))

		case tp.ID == profile.TPVersionInformation:
			v, err := versionInformation(tp, version, rng)
			if err != nil {
				return nil, err
			}

			e.value = v

		case tp.Value != nil:
			if *tp.Value > quicwire.MaxVarint {
				return nil, fmt.Errorf("quic: transport parameter %s value %d is not a varint", tp.ID, *tp.Value)
			}

			e.value = quicwire.AppendVarint(nil, *tp.Value)

		default:
			e.value = tp.Data
		}

		entries = append(entries, e)
	}

	var movable, last []tpEntry
	for _, e := range entries {
		if e.last {
			last = append(last, e)
		} else {
			movable = append(movable, e)
		}
	}

	switch p.TransportParameterOrder {
	case profile.TransportParameterOrderFixed:
	case profile.TransportParameterOrderShuffled:
		rng.Shuffle(len(movable), func(i, j int) {
			movable[i], movable[j] = movable[j], movable[i]
		})

	case profile.TransportParameterOrderRotated:
		if len(movable) > 0 {
			k := rng.IntN(len(movable))

			movable = append(movable[k:], movable[:k]...)
		}

	default:
		return nil, fmt.Errorf("quic: transport parameter order %q", p.TransportParameterOrder)
	}

	var b []byte
	for _, e := range append(movable, last...) {
		b = quicwire.AppendVarint(b, e.id)
		b = quicwire.AppendVarintBytes(b, e.value)
	}

	return b, nil
}

// versionInformation encodes version_information (RFC 9368): the chosen
// version, then the available ones, GREASE drawn per connection. The
// chosen one is the version the connection starts in: v2 when it resumes
// a v2 connection's ticket (Firefox), the profile's otherwise.
func versionInformation(tp *profile.TransportParameter, version uint32, rng *rand.Rand) ([]byte, error) {
	if len(tp.Versions) == 0 {
		return nil, fmt.Errorf("quic: version_information without versions")
	}

	versions := make([]uint32, len(tp.Versions))
	for i, v := range tp.Versions {
		versions[i] = uint32(v)
		if v == profile.GREASEVersion {
			versions[i] = rng.Uint32()&0xf0f0f0f0 | 0x0a0a0a0a
		}
	}

	if version != quicVersion1 {
		versions[0] = version
	}

	if tp.ShuffleVersions {
		available := versions[1:]
		rng.Shuffle(len(available), func(i, j int) {
			available[i], available[j] = available[j], available[i]
		})
	}

	b := make([]byte, 0, 4*len(versions))
	for _, v := range versions {
		b = binary.BigEndian.AppendUint32(b, v)
	}

	return b, nil
}

// rememberedParamsPrefix marks the server's transport parameters in a
// ticket's SessionState.Extra.
var rememberedParamsPrefix = []byte("mimicry/quic-transport-parameters\x00")

// rememberedParams appends the server's transport parameters body to a
// ticket's Extra entries.
func rememberedParams(extra [][]byte, params []byte) [][]byte {
	return append(extra, append(append([]byte(nil), rememberedParamsPrefix...), params...))
}

// recallParams finds the server's transport parameters in a ticket's
// Extra entries.
func recallParams(extra [][]byte) (transportParameters, bool) {
	for _, e := range extra {
		if body, ok := bytes.CutPrefix(e, rememberedParamsPrefix); ok {
			p, err := unmarshalTransportParams(body)
			return p, err == nil
		}
	}

	return transportParameters{}, false
}

// applyRememberedParams applies the server's remembered transport
// parameters to 0-RTT (RFC 9000, section 7.4.1). active_connection_id_limit
// is the default until the server's own arrive, so a resumed connection
// issues one connection ID in 0-RTT (Firefox).
func (c *Conn) applyRememberedParams(p transportParameters) error {
	// The windows first, under tableMu: a stream may open as soon as
	// setMax allows it, and reads them then.
	c.streams.tableMu.Lock()

	c.streams.peerInitialMaxStreamDataRemote[bidiStream] = p.initialMaxStreamDataBidiRemote
	c.streams.peerInitialMaxStreamDataRemote[uniStream] = p.initialMaxStreamDataUni
	c.streams.tableMu.Unlock()
	c.streams.outflow.setMaxData(p.initialMaxData)
	c.streams.localLimit[bidiStream].setMax(p.initialMaxStreamsBidi)
	c.streams.localLimit[uniStream].setMax(p.initialMaxStreamsUni)

	c.streams.peerInitialMaxStreamDataBidiLocal = p.initialMaxStreamDataBidiLocal

	return c.connIDState.setPeerActiveConnIDLimit(c, defaultParamActiveConnIDLimit)
}

// loweredLimits reports whether the client closes because the server
// accepted its 0-RTT and lowered a limit below the remembered one, with the
// reason of the first such limit in the profile's order ("{new}" and
// "{current}" replaced). Only at the handshake's end, when a rejection of
// 0-RTT would have come already, and only for a profile that closes then.
func (cc *clientState) loweredLimits() (string, bool) {
	ll := cc.p.LoweredLimits
	if ll == nil || ll.Close == "" || cc.remembered == nil || !cc.earlyOK.Load() {
		return "", false
	}

	server, err := unmarshalTransportParams(cc.peerParams)
	if err != nil {
		// receiveTransportParameters parsed them already.
		return "", false
	}

	was := cc.remembered

	for _, r := range ll.Reasons {
		// The server's value, then the remembered one, in the order
		// whose first lowered names the close.
		var pairs [3][2]int64

		n := 1

		switch r.Limit {
		case profile.LimitStreamsBidi:
			pairs[0] = [2]int64{server.initialMaxStreamsBidi, was.initialMaxStreamsBidi}
		case profile.LimitStreamsUni:
			pairs[0] = [2]int64{server.initialMaxStreamsUni, was.initialMaxStreamsUni}
		case profile.LimitStreamData:
			pairs, n = [3][2]int64{
				{server.initialMaxStreamDataBidiRemote, was.initialMaxStreamDataBidiRemote},
				{server.initialMaxStreamDataUni, was.initialMaxStreamDataUni},
				{server.initialMaxStreamDataBidiLocal, was.initialMaxStreamDataBidiLocal},
			}, 3
		case profile.LimitData:
			pairs[0] = [2]int64{server.initialMaxData, was.initialMaxData}
		}

		for _, p := range pairs[:n] {
			if p[0] < p[1] {
				return strings.NewReplacer(
					"{new}", strconv.FormatInt(p[0], 10),
					"{current}", strconv.FormatInt(p[1], 10),
				).Replace(r.Reason), true
			}
		}
	}

	return "", false
}

// closeLowered closes the connection as its profile does on lowered limits
// (loweredLimits), with a transport CONNECTION_CLOSE naming reason:
// LoweredCloseFlight at once, in every packet type it has keys for but
// 0-RTT, before its Finished (Chrome: Initial, Handshake and 1-RTT);
// LoweredCloseFinished once its Finished and ACKs are out, in a Handshake
// packet (Safari; maybeSendClient).
func (c *Conn) closeLowered(now time.Time, reason string) {
	cc := c.client
	ll := cc.p.LoweredLimits
	err := localTransportError{
		code:        transportError(ll.ErrorCode),
		reason:      reason,
		fromProfile: true,
		frameType:   ll.FrameType,
	}

	// The connection fails now: no response read from here on completes
	// a request (Safari sends again over TCP a request quic-go already
	// answered in 1-RTT).
	c.setFinalError(ErrLimitsLowered)

	if ll.Close == profile.LoweredCloseFinished {
		// The close waits until the Finished and ACKs are out
		// (maybeSendClient); until then no stream takes data.
		cc.loweredClose = err
		c.streamsCleanup()

		return
	}

	c.enterClosing(now, err)
}
