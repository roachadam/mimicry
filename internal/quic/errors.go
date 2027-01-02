// Copyright 2023 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package quic

import (
	"fmt"
)

// A transportError is a transport error code from RFC 9000 Section 20.1.
//
// The transportError type doesn't implement the error interface to ensure we always
// distinguish between errors sent to and received from the peer.
// See the localTransportError and peerTransportError types below.
type transportError uint64

// https://www.rfc-editor.org/rfc/rfc9000.html#section-20.1
const (
	errNo                   = transportError(0x00)
	errInternal             = transportError(0x01)
	errConnectionRefused    = transportError(0x02)
	errFlowControl          = transportError(0x03)
	errStreamLimit          = transportError(0x04)
	errStreamState          = transportError(0x05)
	errFinalSize            = transportError(0x06)
	errFrameEncoding        = transportError(0x07)
	errTransportParameter   = transportError(0x08)
	errConnectionIDLimit    = transportError(0x09)
	errProtocolViolation    = transportError(0x0a)
	errInvalidToken         = transportError(0x0b)
	errApplicationError     = transportError(0x0c)
	errCryptoBufferExceeded = transportError(0x0d)
	errKeyUpdateError       = transportError(0x0e)
	errAEADLimitReached     = transportError(0x0f)
	errNoViablePath         = transportError(0x10)
	errTLSBase              = transportError(0x0100) // 0x0100-0x01ff; base + TLS code
)

func (e transportError) String() string {
	switch e {
	case errNo:
		return "NO_ERROR"
	case errInternal:
		return "INTERNAL_ERROR"
	case errConnectionRefused:
		return "CONNECTION_REFUSED"
	case errFlowControl:
		return "FLOW_CONTROL_ERROR"
	case errStreamLimit:
		return "STREAM_LIMIT_ERROR"
	case errStreamState:
		return "STREAM_STATE_ERROR"
	case errFinalSize:
		return "FINAL_SIZE_ERROR"
	case errFrameEncoding:
		return "FRAME_ENCODING_ERROR"
	case errTransportParameter:
		return "TRANSPORT_PARAMETER_ERROR"
	case errConnectionIDLimit:
		return "CONNECTION_ID_LIMIT_ERROR"
	case errProtocolViolation:
		return "PROTOCOL_VIOLATION"
	case errInvalidToken:
		return "INVALID_TOKEN"
	case errApplicationError:
		return "APPLICATION_ERROR"
	case errCryptoBufferExceeded:
		return "CRYPTO_BUFFER_EXCEEDED"
	case errKeyUpdateError:
		return "KEY_UPDATE_ERROR"
	case errAEADLimitReached:
		return "AEAD_LIMIT_REACHED"
	case errNoViablePath:
		return "NO_VIABLE_PATH"
	case errVersionNegotiationError, errVersionNegotiationDraft: // mimicry: RFC 9368's, the draft's (Firefox)
		return "VERSION_NEGOTIATION_ERROR"
	}
	if e >= 0x0100 && e <= 0x01ff {
		return fmt.Sprintf("CRYPTO_ERROR(%v)", uint64(e)&0xff)
	}
	return fmt.Sprintf("ERROR %d", uint64(e))
}

// A localTransportError is an error sent to the peer.
type localTransportError struct {
	code   transportError
	reason string
	// fromProfile: reason is the browser's, so a mimicry client sends it.
	// Any other is this package's wording, kept to Error.
	fromProfile bool
	// frameType is the Frame Type field of the CONNECTION_CLOSE
	// (mimicry: a profile's lowered-limits close names one).
	frameType uint64
}

func (e localTransportError) Error() string {
	if e.reason == "" {
		return fmt.Sprintf("closed connection: %v", e.code)
	}
	return fmt.Sprintf("closed connection: %v: %q", e.code, e.reason)
}

// A ClientCloseError is the CONNECTION_CLOSE a client sends, given to
// Conn.Abort, as its browser does when it lets go of an open connection
// (profile.HTTP3.Shutdown): a transport close (0x1c) of NO_ERROR with
// Reason when Transport, else an application close (0x1d) of Code and
// Reason. With Ack, an ACK of every packet received goes before it in the
// same packet, even if each was acknowledged already (Chrome).
type ClientCloseError struct {
	Transport bool
	Code      uint64
	Reason    string
	Ack       bool
}

func (e *ClientCloseError) Error() string {
	return fmt.Sprintf("closed connection: %q", e.Reason)
}

// A peerTransportError is an error received from the peer.
type peerTransportError struct {
	code   transportError
	reason string
}

func (e peerTransportError) Error() string {
	return fmt.Sprintf("peer closed connection: %v: %q", e.code, e.reason)
}

// A StreamError is an application protocol error code (RFC 9000, Section 20.2)
// indicating why a stream is being closed.
type StreamError uint64

func (e StreamError) Error() string {
	return fmt.Sprintf("stream error code %v", uint64(e))
}

// A ConnectionCloseError is a notice that a connection is being closed.
// It contains the information from a CONNECTION_CLOSE frame (RFC 9000, Section 19.19).
type ConnectionCloseError struct {
	Code   uint64 // application protocol error code (RFC 9000, Section 20.2).
	Reason string // diagnostic information for the closure
}

func (e *ConnectionCloseError) Error() string {
	return fmt.Sprintf("peer closed connection: %v: %q", e.Code, e.Reason)
}

// Is reports a match if err is a *ConnectionCloseError with a matching Code.
func (e *ConnectionCloseError) Is(err error) bool {
	e2, ok := err.(*ConnectionCloseError)
	return ok && e2.Code == e.Code
}
