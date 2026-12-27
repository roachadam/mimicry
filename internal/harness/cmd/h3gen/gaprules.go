package main

import (
	"slices"

	"github.com/roachadam/mimicry/internal/harness/internal/gaprule"
	"github.com/roachadam/mimicry/internal/harness/internal/h3gap"
)

// sampleGapRules are the recurring per-connection sampleGaps pins,
// independent of the browser version: chromiumGapRules, firefoxGapRules and
// the shared facts in h3gap.
var sampleGapRules = slices.Concat(chromiumGapRules(), firefoxGapRules(), h3gap.H3GenRules())

// firefoxGapRules are Firefox's, on every desktop platform.
func firefoxGapRules() []gaprule.Rule {
	const (
		ackWhy     = "Firefox's resumed handshake acknowledged the server's Initial before its Finished: timing, as Chrome's ackInitial"
		heldWhy    = "a request held for the handshake left just after the datagram with Firefox's Finished, most with it: when necko hands it to neqo against when neqo writes the Finished (thread scheduling)"
		blockedWhy = "two waiting streams opened in one packet behind the later one's STREAMS_BLOCKED alone, where most samples open each in its own: timing"
		gaveUpWhy  = "Firefox gave one resumed attempt after the server's close up at another time than its 5.0 s, or padded that close: its timers on a page with its side connections, not captured why"
	)

	platforms := []string{"firefox-*-macos", "firefox-*-windows", "firefox-*-linux"}
	out := make([]gaprule.Rule, 0, len(platforms))

	for _, p := range platforms {
		out = append(out,
			gaprule.Rule{Profile: p, Pattern: p + ".h3-*.local-roots: sample *, QUIC connection *: resumedAckBeforeFinished", Why: ackWhy, Max: 4},
			// Of about 24 held requests a scenario, at most 2 in Firefox 158's
			// and 162's full captures on macOS and Windows.
			gaprule.Rule{Profile: p, Pattern: p + ".h3-early.local-roots: sample *: earlyData.heldWithFinished *", Why: heldWhy, Max: 3},
			gaprule.Rule{Profile: p, Pattern: p + ".h3-too-early.local-roots: sample *: earlyData.heldWithFinished *", Why: heldWhy, Max: 3},
			// One of three samples in every full capture since Firefox 158 but
			// firefox-159-linux's, pinned on its own.
			gaprule.Rule{Profile: p, Pattern: p + ".h3-broken.local-roots: sample *, QUIC connection *: loss.resumed", Why: gaveUpWhy, Max: 1},
			// One of three samples in Firefox 162's on macOS and on Windows.
			gaprule.Rule{Profile: p, Pattern: p + ".h3-streams-blocked.local-roots: sample *: streamsBlocked", Why: blockedWhy, Max: 1},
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
		tokensWhy   = "presented its NEW_TOKEN token on only some reconnections whose host had given it one, which ones varying between samples (Chromium's token cache, not modelled)"
		priorityWhy = "the server read this PRIORITY_UPDATE 1 ms after its request's HEADERS (another datagram): Chromium's packet flushing (timing)"
		streamsWhy  = "the connection whose ACK of the server's Initial left before its Finished: its control streams followed in a later datagram (timing)"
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
		{"streamsWithFinished", streamsWhy, page, 5},           // seen 3
		{"tokens", tokensWhy, discovery, 10},                   // seen 7
		{"tokens", tokensWhy, page, 4},                         // seen 2
		{"priorityUpdate *", priorityWhy, discovery, 4},        // seen 2
		{"priorityUpdate *", priorityWhy, page, 5},             // seen 3
	}

	platforms := []string{
		"chrome-*-macos", "chrome-*-windows", "chrome-*-linux",
		"edge-*-macos", "edge-*-windows", "edge-*-linux",
		"brave-*-macos", "brave-*-windows", "brave-*-linux",
	}

	out := make([]gaprule.Rule, 0, len(platforms)*len(bounds))

	for _, p := range platforms {
		for _, b := range bounds {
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
