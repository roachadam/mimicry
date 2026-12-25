// Package h3gap defines the HTTP/3 known browser variation that both h3gen
// and the e2e tests pin, so each shared fact has one definition of its keys,
// bounds and reason. Facts only one side can see stay in that side's list.
package h3gap

import "github.com/roachadam/mimicry/internal/harness/internal/gaprule"

// Bound is the most matching keys one profile may show in a scenario.
type Bound struct {
	Scenario string
	Max      int
}

// Fact is a version-independent known difference shared by h3gen's sample
// gap rules and the e2e tests. Feature is h3gen's label; E2EFeature is the
// e2e comparison's label.
type Fact struct {
	Feature    string
	E2EFeature string
	Platforms  []string
	Bounds     []Bound
	Why        string
}

// Pin is an exact known difference shared by h3gen's sampleGaps map and the
// e2e h3Gaps map, each with its own key format.
type Pin struct {
	H3GenKey string
	E2EKey   string
	Why      string
}

// SecondInitialLength is Edge's and Brave's resumed connection's second
// Initial in 1 byte: h3gen's secondInitialLength and the e2e rules test's
// second Initial packet-number rule.
var SecondInitialLength = Fact{
	Feature:    "secondInitialLength",
	E2EFeature: "packet numbers: the second Initial's in 1 bytes, not 2",
	Platforms: []string{
		"edge-*-macos", "edge-*-windows", "edge-*-linux",
		"brave-*-macos", "brave-*-windows", "brave-*-linux",
	},
	Bounds: []Bound{
		{Scenario: "h3-discovery", Max: 6},
	},
	Why: "Edge and Brave sent a resumed connection's second Initial (with its NEW_TOKEN token) with its packet number in 1 byte where most take 2; what decides is not on the wire",
}

// CoalescedOrder is Chromium's late ACK of the server's Initial numbered
// after the Handshake and 1-RTT packets it leads: h3gen's coalescedOrder and
// the e2e rules test's late ACK packet-number rule.
var CoalescedOrder = Fact{
	Feature:    "coalescedOrder",
	E2EFeature: "packet numbers: Handshake * after *, not one rising counter from 1",
	Platforms: []string{
		"chrome-*-macos", "chrome-*-windows", "chrome-*-linux",
		"edge-*-macos", "edge-*-windows", "edge-*-linux",
		"brave-*-macos", "brave-*-windows", "brave-*-linux",
	},
	Bounds: []Bound{
		{Scenario: "h3-discovery", Max: 3},
		{Scenario: "h3-page", Max: 5},
	},
	Why: "the late ACK of the server's Initial went as an Initial packet at the head of the datagram carrying the Handshake and 1-RTT packets numbered before it: numbered when built, put first as an Initial must be",
}

// Pins are the exact known differences both lists share.
var Pins = []Pin{
	{
		H3GenKey: "firefox-159-ios.h3-page: sample 1, QUIC connection 1: datagram 3: Initial in 1038 bytes",
		E2EKey:   "firefox-159-ios/rules h3-page sample 1 connection 1 (www.h3-a.test): padding: datagram 3 carries an Initial packet in 1038 bytes, not 1200",
		Why:      "the iPhone's Initial probe (iosProbes): the server's Initial left 1.8 ms after the client's pair but reached Firefox on Wi-Fi too late, so 35 ms in it resent its ClientHello as a 1038-byte unpadded datagram and a 1200-byte one (packet numbers 2 and 3), then acknowledged; every other Initial of its h3-discovery and h3-page samples is 1200 bytes",
	},
}

// H3GenRules returns the shared facts as h3gen sampleGapRules.
func H3GenRules() []gaprule.Rule {
	return buildRules(func(p, scenario string, f Fact) string {
		return p + "." + scenario + ".local-roots: sample *, QUIC connection *: " + f.Feature
	})
}

// E2ERules returns the shared facts as e2e gap rules.
func E2ERules() []gaprule.Rule {
	return buildRules(func(p, scenario string, f Fact) string {
		return p + "/rules " + scenario + ".local-roots sample * connection * (*): " + f.E2EFeature
	})
}

func buildRules(pattern func(profile, scenario string, f Fact) string) []gaprule.Rule {
	facts := []Fact{SecondInitialLength, CoalescedOrder}
	n := 0

	for _, f := range facts {
		n += len(f.Platforms) * len(f.Bounds)
	}

	out := make([]gaprule.Rule, 0, n)

	for _, f := range facts {
		for _, p := range f.Platforms {
			for _, b := range f.Bounds {
				out = append(out, gaprule.Rule{
					Profile: p,
					Pattern: pattern(p, b.Scenario, f),
					Why:     f.Why,
					Max:     b.Max,
				})
			}
		}
	}

	return out
}

// H3GenPins returns the shared exact pins keyed for h3gen.
func H3GenPins() map[string]string {
	out := make(map[string]string, len(Pins))
	for _, p := range Pins {
		out[p.H3GenKey] = p.Why
	}

	return out
}

// E2EPins returns the shared exact pins keyed for the e2e tests.
func E2EPins() map[string]string {
	out := make(map[string]string, len(Pins))
	for _, p := range Pins {
		out[p.E2EKey] = p.Why
	}

	return out
}
