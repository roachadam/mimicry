package main

import "github.com/roachadam/mimicry/internal/harness/internal/gaprule"

// sampleGapRules are the recurring per-connection sampleGaps pins of
// Chromium browsers (Chrome, Edge and Brave), independent of the browser
// version. Keys follow the sampleGaps shape with '*' wildcards; the bounds
// allow the recurring timing and token-cache gaps while failing a real
// behaviour change (more gaps than a profile has ever shown).
var sampleGapRules = func() []gaprule.Rule {
	chromeEdgeBrave := []string{"chrome", "edge", "brave"}
	edgeBrave := []string{"edge", "brave"}

	out := make([]gaprule.Rule, 0, len(chromeEdgeBrave)*6+len(edgeBrave))

	for _, browser := range chromeEdgeBrave {
		out = append(out,
			gaprule.Rule{
				Profile: browser + "-*-*",
				Pattern: browser + "-*-*.h3-*.local-roots: sample *, QUIC connection *: ackInitial",
				Why:     "quiche acknowledges the server's Initial only if it arrives before it drops its Initial keys (timing)",
				Max:     6,
			},
			gaprule.Rule{
				Profile: browser + "-*-*",
				Pattern: browser + "-*-*.h3-*.local-roots: sample *, QUIC connection *: ackBeforeFinished",
				Why:     "a consequence of a late Initial ACK on a full handshake",
				Max:     4,
			},
			gaprule.Rule{
				Profile: browser + "-*-*",
				Pattern: browser + "-*-*.h3-*.local-roots: sample *, QUIC connection *: resumedAckBeforeFinished",
				Why:     "a consequence of a late Initial ACK on a resumed handshake",
				Max:     4,
			},
			gaprule.Rule{
				Profile: browser + "-*-*",
				Pattern: browser + "-*-*.h3-*.local-roots: sample *, QUIC connection *: coalescedOrder",
				Why:     "the late ACK of the server's Initial is numbered after the Handshake and 1-RTT packets it leads in their datagram",
				Max:     4,
			},
			gaprule.Rule{
				Profile: browser + "-*-*",
				Pattern: browser + "-*-*.h3-*.local-roots: sample *, QUIC connection *: tokens",
				Why:     "presented its NEW_TOKEN token on only some reconnections whose host had given it one, which ones varying between samples (Chromium's token cache, not modelled)",
				Max:     12,
			},
			gaprule.Rule{
				Profile: browser + "-*-*",
				Pattern: browser + "-*-*.h3-*.local-roots: sample *, QUIC connection *: priorityUpdate *",
				Why:     "the server read this PRIORITY_UPDATE 1 ms after its request's HEADERS (another datagram): Chromium's packet flushing (timing)",
				Max:     4,
			},
		)
	}

	for _, browser := range edgeBrave {
		out = append(out, gaprule.Rule{
			Profile: browser + "-*-*",
			Pattern: browser + "-*-*.h3-*.local-roots: sample *, QUIC connection *: secondInitialLength",
			Why:     browser + " sent a resumed connection's second Initial (with its NEW_TOKEN token) with its packet number in 1 byte where most take 2; what decides is not on the wire",
			Max:     3,
		})
	}

	return out
}()
