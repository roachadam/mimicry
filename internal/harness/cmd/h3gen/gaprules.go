package main

import "github.com/roachadam/mimicry/internal/harness/internal/gaprule"

// sampleGapRules are the recurring per-connection sampleGaps pins of
// Chromium browsers (Chrome, Edge and Brave), independent of the browser
// version. Each rule names one browser, desktop platform and capture
// scenario; Min and Max are the historical bounds from the per-version pins
// it replaced, so a behaviour change beyond them still fails.
var sampleGapRules = func() []gaprule.Rule {
	const (
		ackWhy      = "quiche acknowledges the server's Initial only if it arrives before it drops its Initial keys (timing)"
		beforeWhy   = "a consequence of a late Initial ACK on a full handshake"
		resumedWhy  = "a consequence of a late Initial ACK on a resumed handshake"
		coalesceWhy = "the late ACK of the server's Initial is numbered after the Handshake and 1-RTT packets it leads in their datagram"
		tokensWhy   = "presented its NEW_TOKEN token on only some reconnections whose host had given it one, which ones varying between samples (Chromium's token cache, not modelled)"
		priorityWhy = "the server read this PRIORITY_UPDATE 1 ms after its request's HEADERS (another datagram): Chromium's packet flushing (timing)"
	)

	const (
		discovery = "h3-discovery"
		page      = "h3-page"
	)

	out := make([]gaprule.Rule, 0, 64)

	add := func(browser, platform, feature, why string, scenarios []string, upper int) {
		pattern := func(scenario string) string {
			return browser + "-*-" + platform + "." + scenario + ".local-roots: sample *, QUIC connection *: " + feature
		}

		r := gaprule.Rule{
			Profile: browser + "-*-" + platform,
			Pattern: pattern(scenarios[0]),
			Why:     why,
			Max:     upper,
		}

		for _, scenario := range scenarios[1:] {
			r.Also = append(r.Also, pattern(scenario))
		}

		out = append(out, r)
	}

	add("brave", "linux", "ackInitial", ackWhy, []string{page}, 2)
	add("brave", "macos", "ackInitial", ackWhy, []string{discovery, page}, 3)
	add("chrome", "linux", "ackInitial", ackWhy, []string{discovery, page}, 3)
	add("chrome", "macos", "ackInitial", ackWhy, []string{discovery, page}, 2)
	add("chrome", "windows", "ackInitial", ackWhy, []string{page}, 2)
	add("edge", "macos", "ackInitial", ackWhy, []string{discovery, page}, 5)

	add("chrome", "macos", "ackBeforeFinished", beforeWhy, []string{discovery}, 1)
	add("chrome", "linux", "ackBeforeFinished", beforeWhy, []string{page}, 1)
	add("chrome", "linux", "resumedAckBeforeFinished", resumedWhy, []string{discovery, page}, 1)

	add("brave", "macos", "coalescedOrder", coalesceWhy, []string{discovery}, 1)
	add("chrome", "macos", "coalescedOrder", coalesceWhy, []string{discovery}, 1)
	add("edge", "macos", "coalescedOrder", coalesceWhy, []string{discovery, page}, 2)

	add("brave", "linux", "tokens", tokensWhy, []string{discovery}, 6)
	add("brave", "macos", "tokens", tokensWhy, []string{discovery}, 4)
	add("brave", "windows", "tokens", tokensWhy, []string{discovery}, 4)
	add("chrome", "linux", "tokens", tokensWhy, []string{discovery, page}, 7)
	add("chrome", "macos", "tokens", tokensWhy, []string{discovery}, 6)
	add("chrome", "windows", "tokens", tokensWhy, []string{discovery}, 6)
	add("edge", "macos", "tokens", tokensWhy, []string{discovery}, 6)
	add("edge", "windows", "tokens", tokensWhy, []string{discovery}, 4)

	add("brave", "linux", "priorityUpdate *", priorityWhy, []string{discovery}, 1)
	add("brave", "macos", "priorityUpdate *", priorityWhy, []string{discovery}, 1)
	add("brave", "windows", "priorityUpdate *", priorityWhy, []string{page}, 2)
	add("chrome", "linux", "priorityUpdate *", priorityWhy, []string{discovery, page}, 2)
	add("chrome", "macos", "priorityUpdate *", priorityWhy, []string{discovery, page}, 3)
	add("chrome", "windows", "priorityUpdate *", priorityWhy, []string{discovery}, 1)
	add("edge", "macos", "priorityUpdate *", priorityWhy, []string{page}, 1)
	add("edge", "windows", "priorityUpdate *", priorityWhy, []string{page}, 1)

	for _, browser := range []string{"brave", "edge"} {
		for _, platform := range []string{"linux", "macos", "windows"} {
			if browser == "edge" && platform == "linux" {
				continue
			}

			add(browser, platform, "secondInitialLength", browser+" sent a resumed connection's second Initial (with its NEW_TOKEN token) with its packet number in 1 byte where most take 2; what decides is not on the wire", []string{discovery}, 1)
		}
	}

	return out
}()
