package main

import (
	"slices"
	"strings"

	"github.com/roachadam/mimicry/internal/harness/internal/gaprule"
)

// sampleGapRules are the recurring per-connection sampleGaps pins,
// independent of the browser version: chromiumGapRules and firefoxGapRules.
var sampleGapRules = slices.Concat(chromiumGapRules(), firefoxGapRules())

// firefoxGapRules are Firefox's, on every desktop platform.
func firefoxGapRules() []gaprule.Rule {
	const ackWhy = "Firefox's resumed handshake acknowledged the server's Initial before its Finished: timing, as Chrome's ackInitial"

	platforms := []string{"firefox-*-macos", "firefox-*-windows", "firefox-*-linux"}
	out := make([]gaprule.Rule, 0, len(platforms))

	for _, p := range platforms {
		out = append(out,
			gaprule.Rule{Profile: p, Pattern: p + ".h3-*.local-roots: sample *, QUIC connection *: resumedAckBeforeFinished", Why: ackWhy, Max: 4},
		)
	}

	return out
}

// chromiumGapRules are those of Chrome, Edge and Brave. Each rule names one browser, desktop platform and capture
// scenario. The gaps are Chromium's, and which browser and platform shows
// one in a given run is chance, so they share their bounds.
func chromiumGapRules() []gaprule.Rule {
	const (
		ackWhy      = "quiche acknowledges the server's Initial only if it arrives before it drops its Initial keys (timing)"
		beforeWhy   = "a consequence of a late Initial ACK on a full handshake"
		resumedWhy  = "a consequence of a late Initial ACK on a resumed handshake"
		coalesceWhy = "the late ACK of the server's Initial is numbered after the Handshake and 1-RTT packets it leads in their datagram"
		tokensWhy   = "presented its NEW_TOKEN token on only some reconnections whose host had given it one, which ones varying between samples (Chromium's token cache, not modelled)"
		priorityWhy = "the server read this PRIORITY_UPDATE 1 ms after its request's HEADERS (another datagram): Chromium's packet flushing (timing)"
		streamsWhy  = "the connection whose ACK of the server's Initial left before its Finished: its control streams followed in a later datagram (timing)"
		secondWhy   = "a resumed connection's second Initial (with its NEW_TOKEN token) had its packet number in 1 byte where most take 2; what decides is not on the wire"
	)

	const (
		discovery = "h3-discovery"
		page      = "h3-page"
	)

	// The most connections of a scenario's three samples (about 21 in
	// h3-discovery, 12 in h3-page) that may show a gap. Measured on
	// 2026-12-23 over five runs each of Chrome, Edge and Brave 159 on macOS
	// and Windows and Chrome and Brave 159 on Linux; edge-*-linux was added
	// on edge-157-linux's three samples, within the same bounds. seen is
	// the most any run showed. The bound is about half again as many, plus
	// one, and at most half the connections: a gap most of them show is a
	// change.
	bounds := []struct {
		feature, why, scenario string
		upper                  int
	}{
		{"ackInitial", ackWhy, discovery, 6},                   // seen 3
		{"ackInitial", ackWhy, page, 6},                        // seen 6
		{"ackBeforeFinished", beforeWhy, discovery, 3},         // seen 1
		{"ackBeforeFinished", beforeWhy, page, 4},              // seen 2
		{"resumedAckBeforeFinished", resumedWhy, discovery, 6}, // seen 3
		{"resumedAckBeforeFinished", resumedWhy, page, 4},      // seen 2
		{"coalescedOrder", coalesceWhy, discovery, 3},          // seen 1
		{"coalescedOrder", coalesceWhy, page, 5},               // seen 3
		{"streamsWithFinished", streamsWhy, page, 5},           // seen 3
		{"tokens", tokensWhy, discovery, 10},                   // seen 7
		{"tokens", tokensWhy, page, 4},                         // seen 2
		{"priorityUpdate *", priorityWhy, discovery, 4},        // seen 2
		{"priorityUpdate *", priorityWhy, page, 5},             // seen 3
		{"secondInitialLength", secondWhy, discovery, 6},       // seen 3
	}

	platforms := []string{
		"chrome-*-macos", "chrome-*-windows", "chrome-*-linux",
		"edge-*-macos", "edge-*-windows", "edge-*-linux",
		"brave-*-macos", "brave-*-windows", "brave-*-linux",
	}

	out := make([]gaprule.Rule, 0, len(platforms)*len(bounds))

	for _, p := range platforms {
		for _, b := range bounds {
			// Chrome's second Initial has shown no such gap.
			if b.feature == "secondInitialLength" && strings.HasPrefix(p, "chrome-") {
				continue
			}

			out = append(out, gaprule.Rule{
				Profile: p,
				Pattern: p + "." + b.scenario + ".local-roots: sample *, QUIC connection *: " + b.feature,
				Why:     b.why,
				Max:     b.upper,
			})
		}
	}

	return out
}
