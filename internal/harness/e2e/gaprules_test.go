package e2e

import (
	"fmt"

	"github.com/roachadam/mimicry/internal/harness/internal/gaprule"
)

// h3GapRules are the recurring per-version h3Gaps pins, independent of the
// browser version. The bounds allow the gaps each browser family shows
// while failing a real behaviour change.
var h3GapRules = append(h3FamilyRules(), []gaprule.Rule{
	// The client-hints page's top-level navigation to the third party, in
	// every browser.
	{
		Profile: "*-*-*",
		Pattern: "*-*-*/client-hints transport /h3/b.nav #1",
		Why:     noSitePartition,
		Min:     1,
		Max:     1,
	},
	{
		Profile: "*-*-*",
		Pattern: "*-*-*/client-hints transport /h3/b.fetch #1",
		Why:     noSitePartition,
		Min:     1,
		Max:     1,
	},
	// Chrome and Edge's Width gap on the client-hints page.
	{
		Profile: "chrome-*-*",
		Pattern: "chrome-*-*/client-hints header list /h3/next.width-img #1",
		Why:     noWidth,
		Min:     1,
		Max:     1,
	},
	{
		Profile: "edge-*-*",
		Pattern: "edge-*-*/client-hints header list /h3/next.width-img #1",
		Why:     noWidth,
		Min:     1,
		Max:     1,
	},
	// Chrome's early ECH reconnection, in at most one connection per sample
	// (connection 2) and at most three samples.
	{
		Profile: "chrome-*-*",
		Pattern: "chrome-*-*/ech sample * connection 2: no session offered",
		Why:     echEarlySpare,
		Max:     3,
	},
	// Firefox's layout-driven priority for the h3-discovery page's second
	// image, where the samples agree.
	{
		Profile: "firefox-*-*",
		Pattern: "firefox-*-*/h3-discovery HTTP/3 /h3/markup-image2.so header list",
		Why:     "Firefox gave the second page's only image u=4, i (its kind's u=5, i): a layout-driven image priority, pinned in kindsgen's h3PriorityGaps too",
		Max:     1,
	},
	{
		Profile: "firefox-*-*",
		Pattern: "firefox-*-*/h3-discovery HTTP/3 /h3/markup-image2.so field lines",
		Why:     "as its header list",
		Max:     1,
	},
	// Brave in the Linux capture container sent the h3-discovery page's
	// markup requests late, after its QUIC connection was up.
	{
		Profile: "brave-*-linux",
		Pattern: "brave-*-linux/h3-discovery transport /h3/markup-script.so",
		Why:     braveLinuxLateMarkup,
		Max:     1,
	},
	{
		Profile: "brave-*-linux",
		Pattern: "brave-*-linux/h3-discovery transport /h3/markup-image.so",
		Why:     braveLinuxLateMarkup,
		Max:     1,
	},
	{
		Profile: "brave-*-linux",
		Pattern: "brave-*-linux/h3-discovery HTTP/3 requests",
		Why:     braveLinuxLateMarkup,
		Max:     1,
	},
	{
		Profile: "brave-*-linux",
		Pattern: "brave-*-linux/h3-discovery HTTP/3 /h3/markup-*.so *",
		Why:     braveLinuxLateMarkup,
		Max:     12,
	},
}...)

// h3FamilyRules are the recurring Firefox desktop and iOS browser-family
// pins whose platforms differ.
func h3FamilyRules() []gaprule.Rule {
	out := make([]gaprule.Rule, 0, 15)

	// Firefox's FontFace gap on macOS, Windows and Linux (its iOS
	// WebKit-based capture has none).
	for _, platform := range []string{"macos", "windows", "linux"} {
		out = append(out,
			gaprule.Rule{
				Profile: "firefox-*-" + platform,
				Pattern: "firefox-*-" + platform + "/h3-page HTTP/3 /h3/font.so header list",
				Why:     firefoxFont,
				Min:     1,
				Max:     1,
			},
			gaprule.Rule{
				Profile: "firefox-*-" + platform,
				Pattern: "firefox-*-" + platform + "/h3-page HTTP/3 /h3/font.so field lines",
				Why:     firefoxFont,
				Min:     1,
				Max:     1,
			},
		)
	}

	// The iPhone's beacon gap (Safari 27, Chrome and Firefox on iOS; Safari
	// 26's capture shows none).
	for _, p := range []string{"safari-27-ios", "chrome-*-ios", "firefox-*-ios"} {
		out = append(out,
			gaprule.Rule{
				Profile: p,
				Pattern: p + "/h3-page transport /h3/beacon.so",
				Why:     iosBeacon,
				Max:     1,
			},
			gaprule.Rule{
				Profile: p,
				Pattern: p + "/h3-page QUIC www.h3-a.test QUIC #1 starts with its TCP connection",
				Why:     iosBeacon,
				Max:     1,
			},
			gaprule.Rule{
				Profile: p,
				Pattern: p + "/h3-page QUIC www.h3-a.test connections",
				Why:     iosBeacon,
				Max:     1,
			},
		)
	}

	return out
}

// h3ExtendedGapRules are the recurring rules-test packet-number gaps and
// the scheduling gaps of the edge pages, keyed as h3Gaps and h3EdgeGaps.
var h3ExtendedGapRules = func() []gaprule.Rule {
	out := make([]gaprule.Rule, 0, 64)

	// Edge's and Brave's second Initial in 1 byte.
	for _, browser := range []string{"edge", "brave"} {
		out = append(out, gaprule.Rule{
			Profile: browser + "-*-*",
			Pattern: browser + "-*-*/rules h3-*.local-roots sample * connection * (*): packet numbers: the second Initial's in 1 bytes, not 2",
			Why:     "Edge and Brave sent a resumed connection's second Initial (with its NEW_TOKEN token) with its packet number in 1 byte where most take 2; what decides is not on the wire (h3gen's sampleGaps pins the same connection as secondInitialLength)",
			Max:     2,
		})
	}

	// Chromium's late ACK of the server's Initial, numbered after the
	// Handshake and 1-RTT packets it leads in their datagram.
	for _, browser := range []string{"chrome", "edge", "brave"} {
		out = append(out, gaprule.Rule{
			Profile: browser + "-*-*",
			Pattern: browser + "-*-*/rules h3-*.local-roots sample * connection * (*): packet numbers: Handshake 3 after 5, not one rising counter from 1",
			Why:     "the late ACK of the server's Initial went as Initial packet 5 at the head of the datagram carrying Handshake 3 and 1-RTT 4: numbered when built, put first as an Initial must be (h3gen's sampleGaps pins the same connection as coalescedOrder)",
			Max:     3,
		})
	}

	// The h3-early pair's POST trigger and streams: Chrome and Firefox on
	// Windows, Chrome on Linux's h3-too-early.
	out = append(out,
		gaprule.Rule{
			Profile: "chrome-*-windows",
			Pattern: "chrome-*-windows/h3-*early edge QUIC www.h3-a.test #6 trigger",
			Why:     "Chrome on Windows made the pair's POST 4–6 ms after its GET, whose resumed connection had started at once and, on loopback, finished its handshake by then: the GET is the trigger and the POST went in 1-RTT; mimicry's replay makes both in the same millisecond (this process's scheduling)",
			Max:     2,
		},
		gaprule.Rule{
			Profile: "chrome-*-windows",
			Pattern: "chrome-*-windows/h3-*early edge request /h3/pair-post.so streams",
			Why:     "as the trigger: mimicry's replay makes both requests in the same millisecond, so its POST is held for the handshake and is the later trigger as this process schedules the two",
			Max:     2,
		},
		gaprule.Rule{
			Profile: "firefox-*-windows",
			Pattern: "firefox-*-windows/h3-*early edge QUIC www.h3-a.test #6 trigger",
			Why:     "Firefox on Windows made the pair's POST 4 ms after its GET: the POST went in 1-RTT after the Finished; mimicry's replay makes both in the same millisecond and which is the later trigger is this process's scheduling",
			Max:     2,
		},
		gaprule.Rule{
			Profile: "firefox-*-windows",
			Pattern: "firefox-*-windows/h3-*early edge request /h3/pair-post.so streams",
			Why:     "as the trigger: mimicry's replay makes both in the same millisecond, so its POST is held for the handshake and goes with the Finished, and which is the later trigger is this process's scheduling",
			Max:     2,
		},
		gaprule.Rule{
			Profile: "chrome-*-linux",
			Pattern: "chrome-*-linux/h3-too-early edge QUIC www.h3-a.test #6 trigger",
			Why:     "as chrome-156-windows's: Chrome on Linux made the pair's POST 4–5 ms after its GET, so the GET is the trigger and the POST went in 1-RTT or held for the Finished; mimicry's replay makes both in the same millisecond (this process's scheduling)",
			Max:     1,
		},
	)

	// h3-resume-table's pair: pair-b went in 1-RTT after pair-a's resumed
	// handshake finished; the replay makes both in the same millisecond.
	for _, browser := range []string{"chrome", "edge"} {
		out = append(out,
			gaprule.Rule{
				Profile: browser + "-*-*",
				Pattern: browser + "-*-*/h3-resume-table edge QUIC www.h3-a.test #5 encoder stream",
				Why:     "the replay makes pair-a and pair-b in the same millisecond, so mimicry's pair-b goes in 0-RTT before the server's SETTINGS, where the browser's page made it 2–4 ms later, after the loopback handshake: in 1-RTT, its encoder setting the capacity a second time (this process's scheduling)",
				Max:     1,
			},
			gaprule.Rule{
				Profile: browser + "-*-*",
				Pattern: browser + "-*-*/h3-resume-table edge request /h3/pair-b.so streams",
				Why:     "as the encoder stream's: mimicry's pair-b shares pair-a's flight, where the browser's went after it",
				Max:     1,
			},
			gaprule.Rule{
				Profile: browser + "-*-*",
				Pattern: browser + "-*-*/h3-resume-table edge QUIC www.h3-a.test #5 trigger",
				Why:     "the browser made pair-b 0–5 ms after pair-a and started their resumed connection after the first (Chrome, Edge); mimicry's replay makes both in the same millisecond, so which counts as the trigger is this process's scheduling",
				Max:     1,
			},
			gaprule.Rule{
				Profile: browser + "-*-*",
				Pattern: browser + "-*-*/h3-resume-table edge QUIC www.h3-a.test #7 encoder stream",
				Why:     "Chrome held the navigation to nav.so on its resumed connection until after the Finished; mimicry's navigation and the encoder stream it opens go in 0-RTT (this process's scheduling)",
				Max:     1,
			},
			gaprule.Rule{
				Profile: browser + "-*-*",
				Pattern: browser + "-*-*/h3-resume-table edge request /h3/nav.so streams",
				Why:     "as the encoder stream's: mimicry's navigation goes in 0-RTT",
				Max:     1,
			},
		)
	}

	out = append(out, gaprule.Rule{
		Profile: "firefox-*-*",
		Pattern: "firefox-*-*/h3-resume-table edge QUIC www.h3-a.test #5 trigger",
		Why:     "the browser made pair-b 0–5 ms after pair-a and started their resumed connection after both (Firefox on macOS); mimicry's replay makes both in the same millisecond, so which counts as the trigger is this process's scheduling",
		Max:     1,
	})

	out = append(out, gaprule.Rule{
		Profile: "safari-*-macos",
		Pattern: "safari-*-macos/h3-*early edge QUIC www.h3-a.test #6 trigger",
		Why:     "Safari made the pair's GET and POST together 5–9 ms before its connection started, so the POST is the later trigger; mimicry's replay makes both in the same millisecond, before its resumedDialDelayMs dial (this process's scheduling)",
		Max:     2,
	})

	// The h3-streams-blocked bursts: which of the six requests waits is
	// this process's scheduling (the waits themselves are compared).
	for _, b := range []struct{ profile, pattern string }{
		{"chrome-*-*", "chrome-*-*/h3-streams-blocked edge request /h3/%s*.so delay ms"},
		{"edge-*-*", "edge-*-*/h3-streams-blocked edge request /h3/%s*.so delay ms"},
		{"brave-*-*", "brave-*-*/h3-streams-blocked edge request /h3/%s*.so delay ms"},
		{"firefox-*-*", "firefox-*-*/h3-streams-blocked edge request /h3/%s*.so delay ms"},
		{"safari-*-macos", "safari-*-macos/h3-streams-blocked edge request /h3/%s*.so delay ms"},
	} {
		for _, burst := range []string{"a", "b"} {
			out = append(out, gaprule.Rule{
				Profile: b.profile,
				Pattern: fmt.Sprintf(b.pattern, burst),
				Why:     "the replay makes the burst's six requests together, so which of them waits for the server's stream limit is this process's scheduling (the waits themselves, sorted, are compared: compareBurstWaits); the browser made them in order and gave them streams in that order",
				Max:     6,
			})
		}
	}

	out = append(out,
		gaprule.Rule{
			Profile: "chrome-*-windows",
			Pattern: "chrome-*-windows/h3-streams-blocked edge QUIC www.h3-a.test STREAMS_BLOCKED with streams, beyond the browser's",
			Why:     "the replay's two waiting streams can open in separate packets as this process schedules the two MAX_STREAMS frames, so quic.streamsBlocked's afterRaise always sends a STREAMS_BLOCKED after the first where these Windows samples happened not to; the rule itself matches",
			Max:     1,
		},
		gaprule.Rule{
			Profile: "firefox-*-*",
			Pattern: "firefox-*-*/h3-streams-blocked edge QUIC www.h3-a.test STREAMS_BLOCKED with streams",
			Why:     "the replay's request spacing, not the ACKs: Firefox sent each burst's first two requests a few ms apart, so quic-go answered them in two packets and raised the limit by one per response; when this process puts a burst's first two requests in one packet, mimicry sends one per raise",
			Max:     1,
		},
		gaprule.Rule{
			Profile: "firefox-*-*",
			Pattern: "firefox-*-*/h3-broken edge QUIC www.h3-b.test #2 datagrams",
			Why:     "Firefox's resumed probes vary between samples, and the profile has no resumed-probe rule; give-up time and close match, and how many probes fit before the give-up is this process's timer scheduling",
			Max:     1,
		},
		gaprule.Rule{
			Profile: "firefox-*-windows",
			Pattern: "firefox-*-windows/h3-resume-table edge TCP www.h3-a.test declined",
			Why:     "Firefox on Windows opened a TCP connection to the host and closed it before any request; no profile field holds when Firefox opens these",
			Max:     1,
		},
	)

	// Brave on Windows and Linux, where the replay's same-millisecond pairs
	// and timers decide what the browser's order did.
	for _, b := range []struct{ profile, prefix string }{
		{"brave-*-windows", "brave-*-windows"},
		{"brave-*-linux", "brave-*-linux"},
	} {
		for _, suffix := range []string{
			"h3-resume-table edge QUIC www.h3-a.test #5 encoder stream",
			"h3-resume-table edge QUIC www.h3-a.test #5 trigger",
			"h3-resume-table edge request /h3/pair-b.so streams",
		} {
			out = append(out, gaprule.Rule{
				Profile: b.profile,
				Pattern: b.prefix + "/" + suffix,
				Why:     "Brave made pair-a first and sent pair-b after it; mimicry's replay makes both in the same millisecond, so which counts as the trigger and how the encoder sets the capacity is this process's scheduling",
				Max:     1,
			})
		}
	}

	out = append(out,
		gaprule.Rule{
			Profile: "brave-*-windows",
			Pattern: "brave-*-windows/h3-too-early edge QUIC www.h3-a.test #6 trigger",
			Why:     "Brave made the pair's GET first and its POST just after; mimicry's replay makes both in the same millisecond, so which starts the connection is this process's scheduling",
			Max:     1,
		},
		gaprule.Rule{
			Profile: "brave-*-windows",
			Pattern: "brave-*-windows/h3-too-early edge request /h3/pair-post.so streams",
			Why:     "as the connection's trigger: where the POST starts the resumed connection mimicry holds it in 0-RTT until the Finished",
			Max:     1,
		},
		gaprule.Rule{
			Profile: "brave-*-windows",
			Pattern: "brave-*-windows/h3-broken edge QUIC www.h3-a.test #1 probe packet number steps",
			Why:     "Brave on Windows sent two probes on the silenced connection before moving it to a new path; mimicry moves after 3 (afterPtos), after its first or second probe as its timer falls",
			Max:     1,
		},
		gaprule.Rule{
			Profile: "brave-*-linux",
			Pattern: "brave-*-linux/h3-broken edge TCP www.h3-b.test #2 after QUIC #3 ms",
			Why:     "fast fallback: Brave on Linux opened its TCP connection 1 ms after the fresh attempt's first datagram in every sample that shows the two; mimicry's goes 1–2 ms after its own, as this process schedules the two dials",
			Max:     1,
		},
	)

	return out
}()
