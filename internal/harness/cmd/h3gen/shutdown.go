package main

import (
	"errors"
	"fmt"
	"path/filepath"

	"github.com/roachadam/mimicry/internal/harness/internal/capture"
	"github.com/roachadam/mimicry/internal/harness/internal/quictrace"
	"github.com/roachadam/mimicry/internal/harness/internal/server"
	"github.com/roachadam/mimicry/profile"
)

// deriveShutdown derives http3.shutdown from the h3-quit captures
// (server.H3QuitCaptures): every HTTP/3 connection still open when the
// browser quit must have closed itself, all with the same CONNECTION_CLOSE
// (frame type, error code, reason) and all with or all without an ACK in
// its packet. Without a capture it stays empty.
func deriveShutdown(dir string, p *profile.Spec) (*profile.H3Shutdown, error) {
	files, err := server.H3QuitCaptures(dir, p)
	if err != nil || len(files) == 0 {
		return nil, err
	}

	var (
		out  *profile.H3Shutdown
		errs []error
	)

	for _, f := range files {
		pages, err := capture.LoadPages(f.Path)
		if err != nil {
			return nil, err
		}

		for si, page := range pages {
			for ci, c := range page.QUIC {
				if c.H3 == nil {
					continue
				}

				at := fmt.Sprintf("%s: sample %d, QUIC connection %d", filepath.Base(f.Path), si+1, ci+1)

				got, err := shutdownOf(c)
				switch {
				case err != nil:
					errs = append(errs, fmt.Errorf("%s: %w", at, err))
				case out == nil:
					out = got
				case *got != *out:
					errs = append(errs, fmt.Errorf("%s: closed with %+v, another with %+v", at, *got, *out))
				}
			}
		}
	}

	if err := errors.Join(errs...); err != nil {
		return nil, err
	}

	return out, nil
}

// shutdownOf is the close c's client sent at exit: its CONNECTION_CLOSE,
// and whether an ACK went in the same packet.
func shutdownOf(c *quictrace.Conn) (*profile.H3Shutdown, error) {
	if c.Close == nil || c.Close.By != "client" {
		return nil, errors.New("the browser did not close it as it quit")
	}

	for _, d := range c.Datagrams {
		for _, p := range d.Packets {
			ack := false

			for _, f := range p.Frames {
				switch f.Type {
				case quictrace.FrameAck:
					ack = true
				case quictrace.FrameConnectionClose:
					if f.ErrorCode == nil {
						return nil, errors.New("its CONNECTION_CLOSE has no error code")
					}

					switch {
					case f.Code == 0x1c && *f.ErrorCode == 0 && f.FrameType == 0:
						return &profile.H3Shutdown{Transport: true, Reason: f.Reason, Ack: ack}, nil
					case f.Code == 0x1d && *f.ErrorCode == h3NoError && f.Reason == "":
						return &profile.H3Shutdown{Ack: ack}, nil
					}

					return nil, fmt.Errorf("closed with frame %#x, error %#x, frame type %#x, reason %q: neither NO_ERROR (0x1c) nor H3_NO_ERROR (0x1d)", f.Code, *f.ErrorCode, f.FrameType, f.Reason)
				}
			}
		}
	}

	return nil, errors.New("no CONNECTION_CLOSE frame among its datagrams")
}
