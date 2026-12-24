package main

import (
	"bytes"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/roachadam/mimicry/internal/harness/internal/gaprule"
	"github.com/roachadam/mimicry/internal/harness/internal/testprofiles"
)

const captures = "../../testdata/captures"

// The checked profiles hold the quic and http3 sections their h3 captures
// show; rerunning h3gen changes none of them.
func TestRegenerateReproducesProfiles(t *testing.T) {
	names, err := testprofiles.Names()
	if err != nil {
		t.Fatal(err)
	}

	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			_, data, err := testprofiles.Load(name)
			if err != nil {
				t.Fatal(err)
			}

			got, err := regenerate(data, captures)
			if err != nil {
				t.Fatal(err)
			}

			if !bytes.Equal(got, data) {
				t.Errorf("regenerating %s changes it; rerun h3gen on it and review the diff", name)
			}
		})
	}
}

// A token-cache regression to presenting NEW_TOKEN on only 1 of 10
// reconnections (9 gaps) exceeds Chrome Linux's historical maximum of 7.
func TestTokenGapRuleBound(t *testing.T) {
	set := gaprule.New(nil, sampleGapRules)

	for i := range 11 {
		key := fmt.Sprintf("chrome-160-linux.h3-discovery.local-roots: sample %d, QUIC connection %d: tokens", i/4+1, i%4+2)
		if _, ok := set.Lookup(key); !ok {
			t.Fatalf("sampleGaps rules do not pin %q", key)
		}
	}

	errs := set.Violations([]string{"chrome-160-linux"})
	if !slices.ContainsFunc(errs, func(err error) bool {
		return strings.Contains(err.Error(), "more than its 10")
	}) {
		t.Fatalf("11 token gaps did not trip Chrome Linux's bound: %v", errs)
	}
}

// A new version that shows none of the noisy timing or token gaps still
// passes the rules; only the Maximum matters for them.
func TestNoiseGapRulesAllowZero(t *testing.T) {
	set := gaprule.New(nil, sampleGapRules)
	if errs := set.Violations([]string{"chrome-160-linux"}); len(errs) > 0 {
		t.Fatalf("zero noise gaps produced violations: %v", errs)
	}
}

// A run reports every refusal across rules and stages at once, each with a
// ready-to-paste pin line.
func TestRegenerateReportsAllRefusals(t *testing.T) {
	const name = "chrome-157-linux"

	_, data, err := testprofiles.Load(name)
	if err != nil {
		t.Fatal(err)
	}

	savedPins := maps.Clone(sampleGaps)
	savedRules := sampleGapRules

	t.Cleanup(func() {
		sampleGaps = savedPins
		sampleGapRules = savedRules
	})

	for k := range sampleGaps {
		if strings.HasPrefix(k, name+".") {
			delete(sampleGaps, k)
		}
	}

	sampleGapRules = nil

	_, err = regenerate(data, captures)
	if err == nil {
		t.Fatal("regenerating without the profile's pins succeeded")
	}

	msg := err.Error()

	for _, want := range []string{
		"quic:", "http3:", "h3 edge captures:",
		"resumedAckBeforeFinished", "streamsWithFinished", "streamsBlocked.count",
		`pin: "chrome-157-linux.`,
	} {
		if !strings.Contains(msg, want) {
			t.Errorf("error lacks %q:\n%s", want, msg)
		}
	}

	pinRE := regexp.MustCompile(`(?m)^  pin: ("(?:[^"\\]|\\.)*"): ("(?:[^"\\]|\\.)*"),$`)
	pins := pinRE.FindAllStringSubmatch(msg, -1)

	if len(pins) < 3 {
		t.Fatalf("got %d pin lines, want at least 3 across the stages:\n%s", len(pins), msg)
	}

	for _, pin := range pins {
		key, err := strconv.Unquote(pin[1])
		if err != nil {
			t.Fatalf("pin key %s: %v", pin[1], err)
		}

		why, err := strconv.Unquote(pin[2])
		if err != nil {
			t.Fatalf("pin reason %s: %v", pin[2], err)
		}

		sampleGaps[key] = why
	}

	if _, err := regenerate(data, captures); err != nil {
		t.Errorf("regenerating after pasting all %d pins: %v", len(pins), err)
	}
}

// A profile inheriting every h3 scenario from chrome-155-macos reads its
// captures and sampleGaps pins, and regenerates unchanged.
func TestRegenerateReadsInheritedCaptures(t *testing.T) {
	data, err := testprofiles.Inheriting(nil)
	if err != nil {
		t.Fatal(err)
	}

	got, err := regenerate(data, captures)
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(got, data) {
		t.Errorf("regenerating %s from chrome-155-macos's captures changes it", testprofiles.InheritingName)
	}
}
