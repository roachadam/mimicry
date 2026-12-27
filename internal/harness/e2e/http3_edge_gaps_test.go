package e2e

import (
	"strings"
	"sync"
	"testing"

	"github.com/roachadam/mimicry/internal/harness/internal/gaprule"
)

// h3EdgeGaps are known differences, by profile, scenario and feature (as
// compareEdge labels it): the feature is not compared. A listed gap that
// no longer appears fails.
var h3EdgeGaps = func() map[string]string {
	gaps := map[string]string{
		"chrome-155-macos/h3-broken edge TCP www.h3-b.test #3 goaway":                       "Chrome on macOS moved h3-b's requests to a new TCP connection after 6–10 s idle on its last one (closed4–closed6, in every sample once the origin was broken), not captured why; mimicry keeps its HTTP/2 connection, as Chrome on Windows did in every sample",
		"chrome-155-macos/h3-broken edge TCP www.h3-b.test #3 after its trigger ms":         "as its goaway",
		"chrome-155-macos/h3-broken edge QUIC www.h3-b.test #2 Initial packet number steps": "as its datagrams: the browser's first resumed probe is 4 Initials (steps 4 1 1 1, mimicry's 4 alone); every other step, the skip before each probe and none before the close, matches. On Windows the samples disagree (4 Initials in 2, 2 in the other), so the step is not compared there",
		"firefox-158-macos/h3-too-early edge TCP www.h3-a.test declined":                    "beside 3–4 of its 4 retries after 425 Too Early per sample (which ones varies), Firefox also opened a TCP connection to the host and closed it before any request; the retry itself goes on the QUIC connection, as mimicry's does. No profile field holds when Firefox opens these (report h3-early-2026-10-26)",
		"firefox-158-windows/h3-too-early edge TCP www.h3-a.test declined":                  "as firefox-158-macos's: beside its retries after 425 Too Early Firefox opened TCP connections to the host and closed them before any request (3 per sample on Windows, the unused opening connection left out); no profile field holds when Firefox opens these",
		"firefox-158-windows/h3-broken edge TCP www.h3-a.test #2 after its trigger ms":      "not the network: Firefox on Windows's page made keep2.cs, this connection's trigger, 4.9 s after silent5.so where the page waits 2 s (every sample; its later timers 3.7–5.5 s late too, Firefox on macOS's on time), so the connection that carries the silenced requests came 3.9–4.4 s after it, not mimicry's 7.0 s; the connection itself starts when the silenced QUIC connection dies, as the requests' delays (compared) show",
	}

	// Chrome's on both platforms: the late resend of the silenced request
	// and the resumed attempt's probes.
	for _, name := range []string{"chrome-155-macos", "chrome-156-windows"} {
		for k, why := range map[string]string{
			"edge request /h3/silence.so sent":               "the server never answers the silenced request (the scenario drops it); Chrome sent it again over a new TCP connection 54–61 s later, when it closed its migrated connection with '85:Network blackhole detected' after keep-alive PINGs there went unanswered (report http3-edge-2026-10-25, corrections; Chrome on Windows the same, 60.5 s after the connection started), a rule no profile field holds; mimicry's waits on its QUIC connection",
			"edge request /h3/silence.so delay ms":           "as its sending",
			"edge TCP www.h3-a.test #2 goaway":               "the TCP connection that carried Chrome's late resend of silence.so",
			"edge TCP www.h3-a.test #2 trigger":              "as its goaway",
			"edge TCP www.h3-a.test #2 after its trigger ms": "as its goaway",
			"edge QUIC www.h3-b.test #2 datagrams":           "Chrome's resumed attempt probes first with its whole resumed hello, cut afresh (4 Initials; 2 in 1 of the 3 Windows samples), and sends lone 0-RTT datagrams later (+2.0/3.0 s); quic.loss's one_packet probe sends one Initial per PTO and says nothing of the 0-RTT ones (12–13 datagrams, Chrome 14–16; timing and give-up match)",
		} {
			gaps[name+"/h3-broken "+k] = why
		}
	}

	// Chrome on Linux: the late resend of the silenced request and the
	// resumed attempt's probes, as on macOS and Windows, and h3-b's
	// requests moved to a new TCP connection, as on macOS.
	for k, why := range map[string]string{
		"edge request /h3/silence.so sent":               "as chrome-156-windows's: Chrome on Linux sent the silenced request again over a new TCP connection 54.4 s after it made it (54410–54413 ms, 3 of 3 samples), when it closed its migrated connection with '85:Network blackhole detected' 60.4 s after the connection started, a rule no profile field holds; mimicry's waits on its QUIC connection",
		"edge request /h3/silence.so delay ms":           "as its sending",
		"edge TCP www.h3-a.test #2 goaway":               "the TCP connection that carried Chrome's late resend of silence.so",
		"edge TCP www.h3-a.test #2 trigger":              "as its goaway",
		"edge TCP www.h3-a.test #2 after its trigger ms": "as its goaway",
		"edge QUIC www.h3-b.test #2 datagrams":           "as chrome-156-windows's: Chrome on Linux's resumed attempt probes first with its whole resumed hello, cut afresh (2 Initials in 2 of 3 samples, 4 in the third), and sends a lone 0-RTT datagram 2.0 s in; quic.loss's one_packet probe sends one Initial per PTO and says nothing of the 0-RTT ones (12–13 datagrams, Chrome 14–16; timing and give-up match)",
		"edge TCP www.h3-b.test #3 goaway":               "as chrome-155-macos's: Chrome on Linux moved h3-b's requests to a new TCP connection after 8.0 s idle on its last one (closed5.cs, 3 of 3 samples; closed6.cs to another after 10.0 s in 1), not captured why; mimicry keeps its HTTP/2 connection",
		"edge TCP www.h3-b.test #3 trigger":              "as its goaway",
		"edge TCP www.h3-b.test #3 after its trigger ms": "as its goaway",
		"edge request /h3/closed5.cs sent":               "as its goaway",
	} {
		gaps["chrome-157-linux/h3-broken "+k] = why
	}

	// Edge on macOS: the late resend of the silenced request, as Chrome's
	// everywhere; the resumed attempt's probes, as Chrome on macOS's but
	// with a pair first; and h3-b's requests moved to new TCP connections,
	// as Chrome on macOS and Linux, here twice in every sample.
	for k, why := range map[string]string{
		"edge request /h3/silence.so sent":                       "as chrome-156-windows's: Edge sent the silenced request again over a new TCP connection 54.4 s after it made it (54424–54433 ms, 3 of 3 samples), when it closed its migrated connection with '85:Network blackhole detected' 60.4 s after the connection started, a rule no profile field holds; mimicry's waits on its QUIC connection",
		"edge request /h3/silence.so delay ms":                   "as its sending",
		"edge TCP www.h3-a.test #2 goaway":                       "the TCP connection that carried Edge's late resend of silence.so",
		"edge TCP www.h3-a.test #2 trigger":                      "as its goaway",
		"edge TCP www.h3-a.test #2 after its trigger ms":         "as its goaway",
		"edge QUIC www.h3-b.test #2 datagrams":                   "as chrome-155-macos's: Edge's resumed attempt probes first with its resumed hello cut afresh (2 Initials, 33–35 ms in; Chrome on macOS 4), and sends a lone 0-RTT datagram 2.0 s in; quic.loss's one_packet probe sends one Initial per PTO and says nothing of the 0-RTT ones (14 datagrams in 3 of 3 samples, mimicry's 12–13; timing and give-up match)",
		"edge QUIC www.h3-b.test #2 Initial packet number steps": "as its datagrams: the browser's first resumed probe is 2 Initials (steps 4 1, mimicry's 4 alone, 3 of 3 samples); every other step, the skip before each probe and none before the close, matches",
		"edge TCP www.h3-b.test #3 goaway":                       "as chrome-155-macos's: Edge moved h3-b's requests to a new TCP connection after 8.0 s idle on its last one (closed5.cs, 3 of 3 samples), not captured why; mimicry keeps its HTTP/2 connection",
		"edge TCP www.h3-b.test #3 trigger":                      "as its goaway",
		"edge TCP www.h3-b.test #3 after its trigger ms":         "as its goaway",
		"edge request /h3/closed5.cs sent":                       "as its goaway",
		"edge TCP www.h3-b.test #4 goaway":                       "as TCP www.h3-b.test #3's: Edge moved closed6.cs to another new TCP connection after 10.0 s idle on #3 (3 of 3 samples; Chrome on macOS in 1 of 3, on Linux in 1 of 3), not captured why; mimicry keeps its HTTP/2 connection",
		"edge TCP www.h3-b.test #4 trigger":                      "as its goaway",
		"edge TCP www.h3-b.test #4 after its trigger ms":         "as its goaway",
		"edge request /h3/closed6.cs sent":                       "as TCP www.h3-b.test #4's goaway",
	} {
		gaps["edge-157-macos/h3-broken "+k] = why
	}

	// Edge on Windows: as Edge on macOS, every one in 3 of 3 samples (its
	// first resumed probe's Initial packet number steps differ between
	// samples, so they are not compared).
	for k, why := range map[string]string{
		"edge request /h3/silence.so sent":               "as edge-157-macos's: Edge on Windows sent the silenced request again over a new TCP connection 54.5 s after it made it (54452–54506 ms, 3 of 3 samples), when it gave up its migrated connection, a rule no profile field holds; mimicry's waits on its QUIC connection",
		"edge request /h3/silence.so delay ms":           "as its sending",
		"edge TCP www.h3-a.test #2 goaway":               "the TCP connection that carried Edge's late resend of silence.so",
		"edge TCP www.h3-a.test #2 trigger":              "as its goaway",
		"edge TCP www.h3-a.test #2 after its trigger ms": "as its goaway",
		"edge QUIC www.h3-b.test #2 datagrams":           "as edge-157-macos's: Edge on Windows's resumed attempt probes first with its resumed hello cut afresh (2 Initials, 39–45 ms into the attempt, in 2 of 3 samples, 3 in the third), and sends a lone 0-RTT datagram 2.0 s in; quic.loss's one_packet probe sends one Initial per PTO and says nothing of the 0-RTT ones (14–15 datagrams in 3 samples, mimicry's 12–13; timing and give-up match)",
		"edge TCP www.h3-b.test #3 goaway":               "as edge-157-macos's: Edge on Windows moved h3-b's requests to a new TCP connection after 8.0 s idle on its last one (closed5.cs, 3 of 3 samples), not captured why; mimicry keeps its HTTP/2 connection",
		"edge TCP www.h3-b.test #3 trigger":              "as its goaway",
		"edge TCP www.h3-b.test #3 after its trigger ms": "as its goaway",
		"edge request /h3/closed5.cs sent":               "as its goaway",
		"edge TCP www.h3-b.test #4 goaway":               "as edge-157-macos's: Edge on Windows moved closed6.cs to another new TCP connection after 10.0 s idle on #3 (3 of 3 samples), not captured why; mimicry keeps its HTTP/2 connection",
		"edge TCP www.h3-b.test #4 trigger":              "as its goaway",
		"edge TCP www.h3-b.test #4 after its trigger ms": "as its goaway",
		"edge request /h3/closed6.cs sent":               "as TCP www.h3-b.test #4's goaway",
	} {
		gaps["edge-157-windows/h3-broken "+k] = why
	}

	// Edge on Linux: as Edge on macOS, every one in 3 of 3 samples; its
	// first resumed probe's Initial packet number steps are the browser's
	// pair (steps 4 1) as on macOS, and h3-b's requests moved to one new
	// TCP connection (closed5.cs; closed6.cs varies between samples).
	for k, why := range map[string]string{
		"edge request /h3/silence.so sent":                       "as edge-157-macos's: Edge sent the silenced request again over a new TCP connection 54.4 s after it made it (54410–54416 ms, 3 of 3 samples), when it gave up its migrated connection, a rule no profile field holds; mimicry's waits on its QUIC connection",
		"edge request /h3/silence.so delay ms":                   "as its sending",
		"edge TCP www.h3-a.test #2 goaway":                       "the TCP connection that carried Edge's late resend of silence.so",
		"edge TCP www.h3-a.test #2 trigger":                      "as its goaway",
		"edge TCP www.h3-a.test #2 after its trigger ms":         "as its goaway",
		"edge QUIC www.h3-b.test #2 datagrams":                   "as edge-157-macos's: Edge's resumed attempt probes first with its resumed hello cut afresh (2 Initials), and sends a lone 0-RTT datagram 2.0 s in; quic.loss's one_packet probe sends one Initial per PTO and says nothing of the 0-RTT ones (14 datagrams in 3 of 3 samples, mimicry's 12–13; timing and give-up match)",
		"edge QUIC www.h3-b.test #2 Initial packet number steps": "as its datagrams: the browser's first resumed probe is 2 Initials (steps 4 1, mimicry's 4 alone, 3 of 3 samples); every other step matches",
		"edge TCP www.h3-b.test #3 goaway":                       "as edge-157-macos's: Edge moved h3-b's requests to a new TCP connection after 8.0 s idle on its last one (closed5.cs, 3 of 3 samples), not captured why; mimicry keeps its HTTP/2 connection",
		"edge TCP www.h3-b.test #3 trigger":                      "as its goaway",
		"edge TCP www.h3-b.test #3 after its trigger ms":         "as its goaway",
		"edge request /h3/closed5.cs sent":                       "as its goaway",
	} {
		gaps["edge-157-linux/h3-broken "+k] = why
	}

	// Brave on macOS, Windows and Linux: as Edge on macOS, every one in 3
	// of 3 samples on each, but h3-b's requests moved to one new TCP
	// connection, closed6.cs too.
	for _, name := range []string{"brave-157-macos", "brave-157-windows", "brave-157-linux"} {
		for k, why := range map[string]string{
			"edge request /h3/silence.so sent":                       "as edge-157-macos's: Brave sent the silenced request again over a new TCP connection 54.4–54.5 s after it made it (3 of 3 samples), when it gave up its migrated connection, a rule no profile field holds; mimicry's waits on its QUIC connection",
			"edge request /h3/silence.so delay ms":                   "as its sending",
			"edge TCP www.h3-a.test #2 goaway":                       "the TCP connection that carried Brave's late resend of silence.so",
			"edge TCP www.h3-a.test #2 trigger":                      "as its goaway",
			"edge TCP www.h3-a.test #2 after its trigger ms":         "as its goaway",
			"edge QUIC www.h3-b.test #2 datagrams":                   "as edge-157-macos's: Brave's resumed attempt probes first with its resumed hello cut afresh (2 Initials), and sends a lone 0-RTT datagram 2.0 s in; quic.loss's one_packet probe sends one Initial per PTO and says nothing of the 0-RTT ones (14 datagrams in 3 of 3 samples, mimicry's 12–13; timing and give-up match)",
			"edge QUIC www.h3-b.test #2 Initial packet number steps": "as its datagrams: the browser's first resumed probe is 2 Initials (steps 4 1, mimicry's 4 alone, 3 of 3 samples); every other step matches",
			"edge TCP www.h3-b.test #3 goaway":                       "as edge-157-macos's: Brave moved h3-b's requests to a new TCP connection after 8.0 s idle on its last one (closed5.cs and closed6.cs, 3 of 3 samples), not captured why; mimicry keeps its HTTP/2 connection",
			"edge TCP www.h3-b.test #3 trigger":                      "as its goaway",
			"edge TCP www.h3-b.test #3 after its trigger ms":         "as its goaway",
			"edge request /h3/closed5.cs sent":                       "as its goaway",
			"edge request /h3/closed6.cs sent":                       "as TCP www.h3-b.test #3's goaway",
		} {
			if name == "brave-157-linux" && braveLinuxBrokenVaries[k] {
				continue
			}

			gaps[name+"/h3-broken "+k] = why
		}
	}

	// h3-resume-table: Chrome and Edge, on every platform, held the
	// navigation to nav.so on its resumed connection until after the
	// Finished (3 of 3 samples each), where the page's fetch, XHR and
	// image GETs went in 0-RTT; http3.earlyData.methods has no rule for a
	// navigation, so mimicry's GET goes in 0-RTT, the encoder stream it
	// opens with too. Chrome on Linux's samples number their connections
	// apart (an extra one in sample 1), so its are only logged.
	const navHeld = "Chrome held the navigation to nav.so on its resumed connection until after the Finished (3 of 3 samples; its fetch, XHR and image GETs went in 0-RTT), a rule http3.earlyData does not hold (methods only), so mimicry's navigation and the encoder stream it opens go in 0-RTT; the encoder still sets the remembered capacity, then again with the next request (qpack.resumed)"
	for _, name := range []string{"chrome-156-macos", "chrome-156-windows", "edge-157-macos", "edge-157-windows", "edge-157-linux"} {
		gaps[name+"/h3-resume-table edge QUIC www.h3-a.test #7 encoder stream"] = navHeld
		gaps[name+"/h3-resume-table edge request /h3/nav.so streams"] = navHeld
	}

	// Firefox 158 and 162 on Linux, 3 of 3 samples each.
	for k, why := range map[string]string{
		"h3-too-early edge TCP www.h3-a.test declined": "as firefox-158-macos's: 2 or 3 TCP connections beside its retries after 425 Too Early",
		"h3-blackhole edge TCP www.h3-a.test declined": "Firefox opened a second TCP connection 2.2 s in and closed it before any request; no profile field holds when Firefox opens these",
		"h3-broken edge TCP www.h3-b.test declined":    "as h3-blackhole's: one unused connection beside those the held requests took, as in 3 of firefox-159-linux's 6 samples",
	} {
		gaps["firefox-158-linux/"+k] = why
		gaps["firefox-162-linux/"+k] = why
	}

	for _, page := range []string{"firefox-160-windows/h3-v2", "firefox-160-windows/h3-vn", "firefox-161-windows/h3-v2", "firefox-162-windows/h3-v2"} {
		gaps[page+" edge TCP www.h3-a.test declined"] = "as firefox-159-windows's on h3-resume-table: one TCP connection to the host closed before any request (3 of 3 samples)"
	}

	gaps["firefox-159-windows/h3-resume-table edge TCP www.h3-a.test declined"] = "as firefox-158-windows's on h3-too-early: Firefox on Windows opened a TCP connection to the host and closed it before any request (1 per sample, 3 of 3); no profile field holds when Firefox opens these"

	// Safari's OPTIONS fetch: the h3-early pages make one, its kinds
	// captures none.
	for _, name := range []string{"safari-26-macos", "safari-27-macos"} {
		const noOptions = "Safari's profile has no OPTIONS fetch (none in its kinds captures; kindsgen does not read the h3-early pages), so mimicry refuses it (ErrNotMeasured) and its form.so navigation goes on QUIC #9, not #10"

		for _, sc := range []string{"h3-early", "h3-too-early"} {
			for _, k := range []string{
				"request /h3/options.so not measured",
				"request /h3/options.so sent",
				"request /h3/options.so streams",
				"request /h3/options.so delay ms",
				"request /h3/form.so sent",
				"request /h3/form.so streams",
				"QUIC www.h3-a.test #9 closed by",
				"QUIC www.h3-a.test #9 trigger",
				"QUIC www.h3-a.test #10",
				"QUIC www.h3-a.test #10 token",
				"QUIC www.h3-a.test #10 trigger",
				"QUIC www.h3-a.test #10 after its trigger ms",
			} {
				gaps[name+"/"+sc+" edge "+k] = noOptions
			}
		}
	}

	// The iPhone (decision 0051): its first blackholed attempt sends a
	// second Initial pair before TCP takes over, the first of it an
	// unpadded 1038-byte datagram; quic.loss is not measured for it. Its
	// reconnections after h3-broken's silence resume with 0-RTT, which is
	// not measured for it either. Chrome on the iPhone (decision 0053)
	// does the same, with one or two such pairs in every blackholed
	// attempt, and so does Firefox on the iPhone. Firefox's samples differ
	// on the first attempt's Initial packet number steps, so the test only
	// logs them for it and it has no pin for them; the others keep theirs.
	for _, name := range []string{"safari-26-ios", "safari-27-ios", "chrome-157-ios", "firefox-159-ios"} {
		gaps[name+"/h3-blackhole edge QUIC www.h3-a.test #1 datagrams"] = iosProbes

		if name != "firefox-159-ios" {
			gaps[name+"/h3-blackhole edge QUIC www.h3-a.test #1 Initial packet number steps"] = iosProbes
		}

		for _, k := range []string{"QUIC www.h3-a.test #2", "QUIC www.h3-b.test #2", "QUIC www.h3-b.test #2 datagrams"} {
			gaps[name+"/h3-broken edge "+k] = iosZeroRTT
		}

		for _, r := range []string{"silence", "silent1", "silent2", "silent3", "silent4", "silent5", "silent6"} {
			gaps[name+"/h3-broken edge request /h3/"+r+".so sent"] = iosZeroRTT
			gaps[name+"/h3-broken edge request /h3/"+r+".so streams"] = iosZeroRTT
		}
	}

	gaps["chrome-157-ios/h3-blackhole edge QUIC www.h3-a.test #2 datagrams"] = iosProbes
	gaps["safari-27-ios/h3-blackhole edge QUIC www.h3-a.test #2 datagrams"] = iosProbes
	gaps["chrome-157-ios/h3-broken edge QUIC www.h3-b.test #3 datagrams"] = iosZeroRTT
	gaps["firefox-159-ios/h3-blackhole edge QUIC www.h3-a.test #2 datagrams"] = iosProbes
	gaps["firefox-159-ios/h3-blackhole edge QUIC www.h3-a.test #2 Initial packet number steps"] = iosProbes

	return gaps
}()

// iosProbes and iosZeroRTT are why the iPhone's failure pair differs
// (h3EdgeGaps).
const (
	iosProbes  = "the iPhone sent a second Initial pair 50–140 ms into its first blackholed attempt, before TCP took over (macOS Safari's was dropped first), the pair's first an unpadded Initial in a 1038-byte datagram (RFC 9000 asks 1200); quic.loss, which would hold the probes, is not measured for the iPhone, whose timing over Wi-Fi the captures cannot pin"
	iosZeroRTT = "the iPhone resumed its reconnections with 0-RTT, the waiting requests in it (as macOS Safari); 0-RTT is not measured for it (no h3-early, and its resumed Initials come unpadded, 1129 bytes), so mimicry reconnects with a full handshake"
)

// h3EdgeFastGaps are how the fast default differs from the browser on the
// edge pages, keyed as h3EdgeGaps: each must appear, in fast mode only,
// and only on a page where QUIC fails (decision 0036).
var h3EdgeFastGaps = func() map[string]string {
	const (
		chromeHold = "fast fallback: Chrome holds closed1.cs in 0-RTT on its resumed attempt until it gives up (4.0 s, zeroRttHolds), then sends it on TCP; mimicry's goes on TCP once the server has not answered for the race delay (tcpDelayMs, about 305 ms; Edge's 313–315 ms on macOS, 303–313 on Windows and 302–303 on Linux; Brave on Windows 305–313 ms), or its first probe timeout where that is longer (Brave on macOS and Linux: 300 ms, their race delay 2–5 ms)"
		chromeNext = "fast fallback: closed2.cs, made while Chrome's 0-RTT attempt is unanswered, waits for it with no TCP and triggers the fresh attempt and TCP after the give-up; mimicry's goes on the TCP connection closed1.cs opened, and the fresh attempt follows the next request after the give-up, closed3.cs"
		firefox    = "fast fallback: Firefox holds closed2.cs on its unanswered resumed attempt until it gives up (5 s, hold); mimicry's goes on TCP once the server has not answered for its first probe timeout (300 ms), opening the TCP connection closed3.cs would have"
		firefoxWin = "fast fallback: Firefox on Windows held closed2.cs and closed3.cs on its unanswered resumed attempt until it gave up (9.8–10.2 s, hold; 2 of 3 samples, the third pinned in h3gen), and the TCP connection then opened came 4.8–5.2 s after closed3.cs; mimicry's closed2.cs goes on TCP once the server has not answered for its first probe timeout (300 ms), opening that connection at once"
		safari     = "fast fallback: Safari's request waits out its 100 ms race delay after Version Negotiation ended its attempt; mimicry's goes on TCP at once"
	)

	gaps := map[string]string{
		"firefox-158-macos/h3-broken edge request /h3/closed2.cs delay ms":             firefox,
		"firefox-158-macos/h3-broken edge TCP www.h3-b.test #3 trigger":                firefox,
		"firefox-158-windows/h3-broken edge TCP www.h3-b.test #3 after its trigger ms": firefoxWin,
		"firefox-158-linux/h3-broken edge request /h3/closed2.cs delay ms":             firefox,
		"firefox-158-linux/h3-broken edge TCP www.h3-b.test #3 trigger":                firefox,
		"firefox-162-linux/h3-broken edge request /h3/closed2.cs delay ms":             firefox,
		"firefox-162-linux/h3-broken edge TCP www.h3-b.test #3 trigger":                firefox,
	}
	// Edge on macOS holds and follows as Chrome does (closed1.cs 4007–4009 ms,
	// closed2.cs 2005–2007 ms, 3 of 3 samples), and on Windows (closed1.cs
	// 4004–4014 ms, closed2.cs 1990–2007 ms, 3 of 3 samples); Brave as Edge
	// (closed1.cs 4007–4017 ms, closed2.cs 2004–2015 ms, 3 of 3 samples;
	// Linux 4002–4004 and 2002–2003 ms).
	for _, name := range []string{"chrome-155-macos", "chrome-156-windows", "chrome-157-linux", "edge-157-macos", "edge-157-windows", "edge-157-linux", "brave-157-macos", "brave-157-windows", "brave-157-linux"} {
		for k, why := range map[string]string{
			"edge request /h3/closed1.cs delay ms":            chromeHold,
			"edge TCP www.h3-b.test #2 trigger":               chromeHold,
			"edge TCP www.h3-b.test #2 after its trigger ms":  chromeHold,
			"edge TCP www.h3-b.test #2 after QUIC #2 ms":      chromeHold,
			"edge TCP www.h3-b.test #2 after QUIC #3 ms":      chromeHold,
			"edge request /h3/closed2.cs delay ms":            chromeNext,
			"edge QUIC www.h3-b.test #3 trigger":              chromeNext,
			"edge QUIC www.h3-b.test #3 after its trigger ms": chromeNext,
		} {
			if name == "brave-157-linux" && braveLinuxBrokenVaries[k] {
				continue
			}

			gaps[name+"/h3-broken "+k] = why
		}
	}

	for _, name := range []string{"safari-26-macos", "safari-27-macos"} {
		for _, k := range []string{
			"edge request /h3/vn-3.so delay ms",
			"edge TCP www.h3-a.test #2 after its trigger ms",
			"edge TCP www.h3-a.test #2 after QUIC #1 ms",
		} {
			gaps[name+"/h3-vn "+k] = safari
		}
	}

	return gaps
}()

// edgeGapsFor is gapsFor for h3EdgeGaps, h3ExtendedGapRules, and with
// fast for h3EdgeFastGaps.
func edgeGapsFor(t *testing.T, name string, fast bool) (skip func(key string) bool, unused func()) {
	t.Helper()

	var mu sync.Mutex

	seen := map[string]bool{}
	rules := gaprule.New(nil, h3ExtendedGapRules)

	page, fastPage := gapPage(h3EdgeGaps, name), gapPage(h3EdgeFastGaps, name)

	skip = func(key string) bool {
		k := name + " " + key
		why, ok := h3EdgeGaps[page+" "+key]

		if !ok && fast {
			why, ok = h3EdgeFastGaps[fastPage+" "+key]
		}

		if !ok {
			if why, ok = rules.Lookup(k); !ok {
				return false
			}

			t.Logf("known gap (rule): %s: %s", key, why)

			return true
		}

		mu.Lock()

		seen[k] = true
		mu.Unlock()
		t.Logf("known gap: %s: %s", key, why)

		return true
	}
	unused = func() {
		required := []map[string]string{h3EdgeGaps}
		if fast {
			required = append(required, h3EdgeFastGaps)
		}

		for _, gaps := range required {
			for k := range gaps {
				if strings.HasPrefix(k, name+" ") && !seen[k] {
					t.Errorf("listed gap %q no longer appears", k)
				}
			}
		}

		source, _, _ := strings.Cut(name, "/")
		for _, err := range rules.ViolationsFor(name, []string{source}) {
			t.Error(err)
		}
	}

	return skip, unused
}
