package main

import (
	"errors"
	"fmt"
	"path/filepath"

	"github.com/roachadam/mimicry/internal/harness/internal/capture"
	"github.com/roachadam/mimicry/internal/harness/internal/server"
	"github.com/roachadam/mimicry/profile"
)

// limitsSeen is one connection's server.H3LimitsOutcome, with where it
// was seen.
type limitsSeen struct {
	at string
	o  server.H3LimitsOutcome
}

// deriveLimitsReduced derives quic.limitsReduced from the h3-limits-reduced
// captures (server.H3LimitsReducedCaptures): per kind of limit, from every
// connection whose 0-RTT the server accepted while lowering it
// (server.H3LimitsOutcomeOf), when the browser closes and with what, and
// whether a connection it leaves open keeps to the lowered limit. Without
// a capture it stays empty.
func deriveLimitsReduced(dir string, p *profile.Spec) (*profile.QUICLimitsReduced, error) {
	files, err := server.H3LimitsReducedCaptures(dir, p)
	if err != nil || len(files) == 0 {
		return nil, err
	}

	var (
		seen = map[string][]limitsSeen{}
		errs []error
	)

	for _, f := range files {
		pages, err := capture.LoadPages(f.Path)
		if err != nil {
			return nil, err
		}

		for si, page := range pages {
			for ci, c := range page.QUIC {
				at := fmt.Sprintf("%s: sample %d, QUIC connection %d", filepath.Base(f.Path), si+1, ci+1)

				o, err := server.H3LimitsOutcomeOf(c)
				switch {
				case err != nil:
					errs = append(errs, fmt.Errorf("%s: %w", at, err))
				case o.Kind != "":
					seen[o.Kind] = append(seen[o.Kind], limitsSeen{
						at: at,
						o:  o,
					})
				}
			}
		}
	}

	if err := errors.Join(errs...); err != nil {
		return nil, err
	}

	out := &profile.QUICLimitsReduced{}

	if s := seen[server.H3LowerStreams]; len(s) > 0 {
		if out.Streams, err = limitRule(s); err != nil {
			errs = append(errs, fmt.Errorf("streams: %w", err))
		}
	}

	if s := seen[server.H3LowerData]; len(s) > 0 {
		if out.Data, err = limitRule(s); err != nil {
			errs = append(errs, fmt.Errorf("data: %w", err))
		}
	}

	if err := errors.Join(errs...); err != nil {
		return nil, err
	}

	if out.Streams == nil && out.Data == nil {
		return nil, errors.New("no connection resumed with 0-RTT accepted while a limit was lowered")
	}

	return out, nil
}

// limitRule is the rule of one kind of limit from the connections that
// lowered it, at least one. Every connection of a kind must agree:
// those whose 0-RTT stayed within the lowered limit all close or none
// does, those whose 0-RTT went past it likewise, every close is the same
// transport close, and every connection left open with more to send than
// the lowered limit allows keeps to it, or none does. A connection whose
// 0-RTT went past the limit and that the server closed for it, before any
// close of the client's, tells nothing: quic-go enforces what it
// advertised as the 0-RTT arrives, which can be before the client has
// read the transport parameters.
func limitRule(seen []limitsSeen) (*profile.QUICLimitReduced, error) {
	var within, past []limitsSeen

	for _, s := range seen {
		switch {
		case !s.o.Exceeded:
			within = append(within, s)
		case s.o.Close == nil && s.o.Violated:
			// quic-go closed it for its 0-RTT before the client could
			// answer the transport parameters: nothing told.
		default:
			past = append(past, s)
		}
	}

	r := &profile.QUICLimitReduced{}

	withinCloses, err := allOrNone(within)
	if err != nil {
		return nil, fmt.Errorf("0-RTT within the lowered limit: %w", err)
	}

	pastCloses, err := allOrNone(past)
	if err != nil {
		return nil, fmt.Errorf("0-RTT past the lowered limit: %w", err)
	}

	switch {
	case withinCloses && len(past) > 0 && !pastCloses:
		return nil, fmt.Errorf("%s closed with 0-RTT within the lowered limit, %s did not with 0-RTT past it", within[0].at, past[0].at)
	case withinCloses:
		r.Close = profile.LimitsCloseLowered
	case pastCloses && len(within) == 0:
		return nil, fmt.Errorf("%s closed, but no connection's 0-RTT stayed within the lowered limit: closing when lowered and when exceeded look alike", past[0].at)
	case pastCloses:
		r.Close = profile.LimitsCloseExceeded
	}

	if err := closeOf(r, seen); err != nil {
		return nil, err
	}

	if r.Close == profile.LimitsCloseLowered {
		return r, nil
	}

	// Left open with 0-RTT within the limit: the server closes one whose
	// 0-RTT went past it at once, whatever the client applies.
	var kept, went []string

	for _, s := range within {
		switch {
		case !s.o.Demand:
		case s.o.Violated:
			went = append(went, s.at)
		default:
			kept = append(kept, s.at)
		}
	}

	switch {
	case len(kept) > 0 && len(went) > 0:
		return nil, fmt.Errorf("%s kept to the lowered limit, %s went past it", kept[0], went[0])
	case len(kept) == 0 && len(went) == 0:
		return nil, errors.New("no connection left open had more to send than the lowered limit allows")
	}

	r.Apply = len(kept) > 0

	return r, nil
}

// allOrNone reports whether every connection in seen closed itself, and
// fails if some did and others did not.
func allOrNone(seen []limitsSeen) (bool, error) {
	var closed, open []string

	for _, s := range seen {
		if s.o.Close != nil {
			closed = append(closed, s.at)
		} else {
			open = append(open, s.at)
		}
	}

	if len(closed) > 0 && len(open) > 0 {
		return false, fmt.Errorf("%s closed, %s did not", closed[0], open[0])
	}

	return len(closed) > 0, nil
}

// closeOf sets r's code and reason from the closes in seen: every one a
// transport close (0x1c) naming no frame type, all alike.
func closeOf(r *profile.QUICLimitReduced, seen []limitsSeen) error {
	first := ""

	for _, s := range seen {
		f := s.o.Close
		if f == nil {
			continue
		}

		if f.Code != 0x1c || f.ErrorCode == nil || f.FrameType != 0 {
			return fmt.Errorf("%s: closed with %s; only a transport close naming no frame type is modelled", s.at, s.o)
		}

		switch {
		case first == "":
			first = s.at
			r.Code, r.Reason = profile.QUICErrorCode(*f.ErrorCode), f.Reason

		case profile.QUICErrorCode(*f.ErrorCode) != r.Code || f.Reason != r.Reason:
			return fmt.Errorf("%s closed with error %#x and reason %q, %s with %v and %q", s.at, *f.ErrorCode, f.Reason, first, r.Code, r.Reason)
		}
	}

	return nil
}
