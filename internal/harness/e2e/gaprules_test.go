package e2e

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/roachadam/mimicry/internal/harness/internal/gaprule"
)

// desktopPlatforms are the platforms the Chromium and Gecko desktop rules
// name; iOS has WebKit networking and only the explicit iOS rules below.
var desktopPlatforms = []string{"macos", "windows", "linux"}

// h3GapRules are the recurring per-version h3Gaps pins, independent of the
// browser version. The bounds are the historical ones of the pins they
// replaced, per browser and platform, so a real behaviour change still
// fails.
var h3GapRules = h3FamilyRules()

// A new version that shows none of the noisy gaps passes the rules for
// each noisy scenario; only the Maximum matters for them.
func TestNoiseGapRulesAllowZero(t *testing.T) {
	rules := gaprule.New(nil, slices.Concat(h3GapRules, h3ExtendedGapRules))

	for _, name := range []string{
		"brave-160-linux/h3-discovery",
		"chrome-160-linux/ech",
		"firefox-160-macos/h3-discovery",
		"edge-160-windows/rules",
	} {
		source, _, _ := strings.Cut(name, "/")
		if errs := rules.ViolationsFor(name, []string{source}); len(errs) > 0 {
			t.Errorf("zero noise gaps for %s produced violations: %v", name, errs)
		}
	}
}

// h3FamilyRules are the recurring browser-family pins whose platforms
// differ: the client-hints gaps, Firefox's layout priority, Brave's Linux
// late markup and the iOS beacon.
func h3FamilyRules() []gaprule.Rule {
	out := make([]gaprule.Rule, 0, 64)

	// The client-hints page's top-level navigation to the third party, in
	// every desktop browser.
	for _, p := range []string{
		"chrome-*-macos", "chrome-*-windows", "chrome-*-linux",
		"edge-*-macos", "edge-*-windows", "edge-*-linux",
		"brave-*-macos", "brave-*-windows", "brave-*-linux",
		"firefox-*-macos", "firefox-*-windows", "firefox-*-linux",
		"safari-*-macos",
	} {
		out = append(out,
			gaprule.Rule{
				Profile: p,
				Pattern: p + "/client-hints transport /h3/b.nav #1",
				Why:     noSitePartition,
				Min:     1,
				Max:     1,
			},
			gaprule.Rule{
				Profile: p,
				Pattern: p + "/client-hints transport /h3/b.fetch #1",
				Why:     noSitePartition,
				Min:     1,
				Max:     1,
			},
		)
	}

	// Chrome and Edge's Width gap on the client-hints page.
	for _, p := range []string{
		"chrome-*-macos", "chrome-*-windows", "chrome-*-linux",
		"edge-*-macos", "edge-*-windows", "edge-*-linux",
	} {
		out = append(out, gaprule.Rule{
			Profile: p,
			Pattern: p + "/client-hints header list /h3/next.width-img #1",
			Why:     noWidth,
			Min:     1,
			Max:     1,
		})
	}

	// Chrome's early ECH reconnection, in at most one connection per sample
	// (connection 2) and at most three samples; it appears from Chrome 158
	// on, so the older desktop profiles that showed none are excepted.
	for _, platform := range desktopPlatforms {
		out = append(out, gaprule.Rule{
			Profile: "chrome-*-" + platform,
			Pattern: "chrome-*-" + platform + "/ech sample * connection 2: no session offered",
			Why:     echEarlySpare,
			Max:     3,
		})
	}

	// Firefox's layout-driven priority for the h3-discovery page's second
	// image, where the samples agree.
	for _, platform := range []string{"macos", "linux"} {
		out = append(out,
			gaprule.Rule{
				Profile: "firefox-*-" + platform,
				Pattern: "firefox-*-" + platform + "/h3-discovery HTTP/3 /h3/markup-image2.so header list",
				Why:     "Firefox gave the second page's only image u=4, i (its kind's u=5, i): a layout-driven image priority, pinned in kindsgen's h3PriorityGaps too",
				Max:     1,
			},
			gaprule.Rule{
				Profile: "firefox-*-" + platform,
				Pattern: "firefox-*-" + platform + "/h3-discovery HTTP/3 /h3/markup-image2.so field lines",
				Why:     "as its header list",
				Max:     1,
			},
			gaprule.Rule{
				Profile: "firefox-*-" + platform,
				Pattern: "firefox-*-" + platform + "/h3-discovery HTTP/3 /h3/markup-image2.so PRIORITY_UPDATE",
				Why:     "as its header list",
				Max:     1,
			},
		)
	}

	// Brave in the Linux capture container sent the h3-discovery page's
	// markup requests late, after its QUIC connection was up.
	braveLinux := []gaprule.Rule{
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
	}

	out = append(out, braveLinux...)

	// Firefox's FontFace gap on macOS, Windows and Linux (its iOS
	// WebKit-based capture has none).
	for _, platform := range desktopPlatforms {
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

	// Safari 27.2's beacon gap on macOS and iOS (Chrome and Firefox on iOS
	// too; Safari 26's capture shows none).
	for _, p := range []string{"safari-27-macos", "safari-27-ios", "chrome-*-ios", "firefox-*-ios"} {
		out = append(out,
			gaprule.Rule{
				Profile: p,
				Pattern: p + "/h3-page transport /h3/beacon.so",
				Why:     iosBeacon,
				Min:     1,
				Max:     1,
			},
			gaprule.Rule{
				Profile: p,
				Pattern: p + "/h3-page QUIC www.h3-a.test QUIC #1 starts with its TCP connection",
				Why:     iosBeacon,
				Min:     1,
				Max:     1,
			},
			gaprule.Rule{
				Profile: p,
				Pattern: p + "/h3-page QUIC www.h3-a.test connections",
				Why:     iosBeacon,
				Min:     1,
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

	// Firefox 158 on Linux's first connection to h3-broken's second host, just
	// outside the replay's tolerance or just inside.
	for _, k := range []string{
		"request /h3/warm.cs delay ms",
		"TCP www.h3-b.test #1 after its trigger ms",
		"QUIC www.h3-b.test #1 after its trigger ms",
	} {
		out = append(out, gaprule.Rule{
			Profile: "firefox-158-linux",
			Pattern: "firefox-158-linux/h3-broken edge " + k,
			Why:     "Firefox took 55-57 ms to open the page's first connection to a second host (48-101 ms in firefox-159-linux's samples): the browser's work as its first page loads, which mimicry does not have",
			Max:     1,
		})
	}

	// Edge's and Brave's second Initial in 1 byte. The bounds of this and
	// the late ACK's are h3gen's sampleGapRules' for the same connections.
	for _, p := range []string{
		"edge-*-macos", "edge-*-windows", "edge-*-linux",
		"brave-*-macos", "brave-*-windows", "brave-*-linux",
	} {
		out = append(out, gaprule.Rule{
			Profile: p,
			Pattern: p + "/rules h3-discovery.local-roots sample * connection * (*): packet numbers: the second Initial's in 1 bytes, not 2",
			Why:     "Edge and Brave sent a resumed connection's second Initial (with its NEW_TOKEN token) with its packet number in 1 byte where most take 2; what decides is not on the wire (h3gen's sampleGapRules pins the same connection as secondInitialLength)",
			Max:     6,
		})
	}

	// Chromium's late ACK of the server's Initial, numbered after the
	// Handshake and 1-RTT packets it leads in their datagram.
	for _, p := range []string{
		"chrome-*-macos", "chrome-*-windows", "chrome-*-linux",
		"edge-*-macos", "edge-*-windows", "edge-*-linux",
		"brave-*-macos", "brave-*-windows", "brave-*-linux",
	} {
		for scenario, upper := range map[string]int{"h3-discovery": 3, "h3-page": 5} {
			out = append(out, gaprule.Rule{
				Profile: p,
				Pattern: p + "/rules " + scenario + ".local-roots sample * connection * (*): packet numbers: Handshake * after *, not one rising counter from 1",
				Why:     "the late ACK of the server's Initial went as an Initial packet at the head of the datagram carrying the Handshake and 1-RTT packets numbered before it: numbered when built, put first as an Initial must be (h3gen's sampleGapRules pins the same connection as coalescedOrder)",
				Max:     upper,
			})
		}
	}

	// The h3-early pair's POST trigger and streams: Chrome and Firefox on
	// Windows, Chrome on Linux's h3-too-early, Safari on macOS.
	out = append(out,
		gaprule.Rule{
			Profile: "chrome-*-windows",
			Pattern: "chrome-*-windows/h3-*early edge QUIC www.h3-a.test #6 trigger",
			Why:     "Chrome on Windows made the pair's POST 4–6 ms after its GET, whose resumed connection had started at once and, on loopback, finished its handshake by then: the GET is the trigger and the POST went in 1-RTT; mimicry's replay makes both in the same millisecond (this process's scheduling)",
			Max:     1,
		},
		gaprule.Rule{
			Profile: "chrome-*-windows",
			Pattern: "chrome-*-windows/h3-*early edge request /h3/pair-post.so streams",
			Why:     "as the trigger: mimicry's replay makes both requests in the same millisecond, so its POST is held for the handshake and is the later trigger as this process schedules the two",
			Max:     1,
		},
		gaprule.Rule{
			Profile: "chrome-*-linux",
			Pattern: "chrome-*-linux/h3-too-early edge QUIC www.h3-a.test #6 trigger",
			Why:     "as chrome-156-windows's: Chrome on Linux made the pair's POST 4–5 ms after its GET, so the GET is the trigger and the POST went in 1-RTT or held for the Finished; mimicry's replay makes both in the same millisecond (this process's scheduling)",
			Max:     1,
		},
		gaprule.Rule{
			Profile: "safari-*-macos",
			Pattern: "safari-*-macos/h3-*early edge QUIC www.h3-a.test #6 trigger",
			Why:     "Safari made the pair's GET and POST together 5–9 ms before its connection started, so the POST is the later trigger; mimicry's replay makes both in the same millisecond, before its resumedDialDelayMs dial (this process's scheduling)",
			Max:     1,
		},
	)

	out = append(out, gaprule.Rule{
		Profile: "safari-*-macos",
		Pattern: "safari-*-macos/h3-resume-table edge QUIC www.h3-a.test #5 trigger",
		Why:     "Safari made pair-b 1 ms after pair-a and started their connection 127-160 ms later; mimicry's replay makes both in the same millisecond, so which counts as the trigger is this process's scheduling",
		Max:     1,
	})

	// h3-resume-table's pair: pair-b went in 1-RTT after pair-a's resumed
	// handshake finished; the replay makes both in the same millisecond.
	for _, p := range []string{
		"chrome-*-macos", "chrome-*-windows", "chrome-*-linux",
		"edge-*-macos", "edge-*-windows", "edge-*-linux",
	} {
		out = append(out,
			gaprule.Rule{
				Profile: p,
				Pattern: p + "/h3-resume-table edge QUIC www.h3-a.test #5 encoder stream",
				Why:     "the replay makes pair-a and pair-b in the same millisecond, so mimicry's pair-b goes in 0-RTT before the server's SETTINGS, where the browser's page made it 2–4 ms later, after the loopback handshake: in 1-RTT, its encoder setting the capacity a second time (this process's scheduling)",
				Max:     1,
			},
			gaprule.Rule{
				Profile: p,
				Pattern: p + "/h3-resume-table edge request /h3/pair-b.so streams",
				Why:     "as the encoder stream's: mimicry's pair-b shares pair-a's flight, where the browser's went after it",
				Max:     1,
			},
			gaprule.Rule{
				Profile: p,
				Pattern: p + "/h3-resume-table edge QUIC www.h3-a.test #5 trigger",
				Why:     "the browser made pair-b 0–5 ms after pair-a and started their resumed connection after the first (Chrome, Edge); mimicry's replay makes both in the same millisecond, so which counts as the trigger is this process's scheduling",
				Max:     1,
			},
		)
	}

	// The h3-early and h3-resume-table pages' pairs on Firefox: which of the
	// two requests starts the resumed connection, and which flight the
	// second shares.
	for _, platform := range desktopPlatforms {
		p := "firefox-*-" + platform
		for _, key := range []string{
			"/h3-*early edge QUIC www.h3-a.test #6 trigger",
			"/h3-*early edge request /h3/pair-post.so streams",
			"/h3-resume-table edge request /h3/pair-b.so streams",
		} {
			out = append(out, gaprule.Rule{
				Profile: p,
				Pattern: p + key,
				Why:     "Firefox made the pair's second request 0-4 ms after its first, so it went after the Finished; mimicry's replay makes both in the same millisecond, so which is the later trigger, and which flight the second shares, is this process's scheduling",
				Max:     1,
			})
		}

		out = append(out, gaprule.Rule{
			Profile: "firefox-*-" + platform,
			Pattern: "firefox-*-" + platform + "/h3-resume-table edge QUIC www.h3-a.test #5 trigger",
			Why:     "the browser made pair-b 0–5 ms after pair-a and started their resumed connection after both (Firefox on macOS); mimicry's replay makes both in the same millisecond, so which counts as the trigger is this process's scheduling",
			Max:     1,
		})
	}

	// The h3-streams-blocked bursts: which of the six requests waits is
	// this process's scheduling (the waits themselves are compared).
	for _, p := range []string{
		"chrome-*-macos", "chrome-*-windows", "chrome-*-linux",
		"edge-*-macos", "edge-*-windows", "edge-*-linux",
		"brave-*-macos", "brave-*-windows", "brave-*-linux",
		"firefox-*-macos", "firefox-*-windows", "firefox-*-linux",
		"safari-*-macos",
	} {
		for _, burst := range []string{"a", "b"} {
			out = append(out, gaprule.Rule{
				Profile: p,
				Pattern: fmt.Sprintf(p+"/h3-streams-blocked edge request /h3/%s*.so delay ms", burst),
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
	)

	for _, platform := range desktopPlatforms {
		out = append(out,
			gaprule.Rule{
				Profile: "firefox-*-" + platform,
				Pattern: "firefox-*-" + platform + "/h3-streams-blocked edge QUIC www.h3-a.test STREAMS_BLOCKED with streams",
				Why:     "the replay's request spacing, not the ACKs: Firefox sent each burst's first two requests a few ms apart, so quic-go answered them in two packets and raised the limit by one per response; when this process puts a burst's first two requests in one packet, mimicry sends one per raise",
				Max:     1,
			},
			gaprule.Rule{
				Profile: "firefox-*-" + platform,
				Pattern: "firefox-*-" + platform + "/h3-broken edge QUIC www.h3-b.test #2 datagrams",
				Why:     "Firefox's resumed probes vary between samples, and the profile has no resumed-probe rule; give-up time and close match, and how many probes fit before the give-up is this process's timer scheduling",
				Max:     1,
			},
		)
	}

	// Brave on Windows and Linux, where the replay's same-millisecond pairs
	// and timers decide what the browser's order did. Linux had only the
	// resumed pair's encoder and request, not the trigger.
	for _, suffix := range []string{
		"h3-resume-table edge QUIC www.h3-a.test #5 encoder stream",
		"h3-resume-table edge request /h3/pair-b.so streams",
	} {
		for _, p := range []string{"brave-*-windows", "brave-*-linux"} {
			out = append(out, gaprule.Rule{
				Profile: p,
				Pattern: p + "/" + suffix,
				Why:     "Brave made pair-a first and sent pair-b after it; mimicry's replay makes both in the same millisecond, so how the encoder sets the capacity and which flight pair-b shares is this process's scheduling",
				Max:     1,
			})
		}
	}

	for _, suffix := range []string{
		"h3-resume-table edge QUIC www.h3-a.test #5 trigger",
		"h3-too-early edge QUIC www.h3-a.test #6 trigger",
		"h3-too-early edge request /h3/pair-post.so streams",
		"h3-broken edge QUIC www.h3-a.test #1 probe packet number steps",
	} {
		out = append(out, gaprule.Rule{
			Profile: "brave-*-windows",
			Pattern: "brave-*-windows/" + suffix,
			Why:     "Brave on Windows made the pair's GET first and its POST just after, started the resumed connection after pair-a and sent two probes on the silenced connection before moving it to a new path; mimicry's replay makes the pair in the same millisecond, so the trigger and the encoder's capacity are this process's scheduling, and it moves after 3 (afterPtos)",
			Max:     1,
		})
	}

	out = append(out, gaprule.Rule{
		Profile: "brave-*-linux",
		Pattern: "brave-*-linux/h3-broken edge TCP www.h3-b.test #2 after QUIC #3 ms",
		Why:     "fast fallback: Brave on Linux opened its TCP connection 1 ms after the fresh attempt's first datagram in every sample that shows the two; mimicry's goes 1–2 ms after its own, as this process schedules the two dials",
		Max:     1,
	})

	return out
}()
