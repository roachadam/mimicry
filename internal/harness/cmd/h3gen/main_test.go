package main

import (
	"bytes"
	"fmt"
	"slices"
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

	for i := range 9 {
		key := fmt.Sprintf("chrome-160-linux.h3-discovery.local-roots: sample %d, QUIC connection %d: tokens", i/3+1, i%3+2)
		if _, ok := set.Lookup(key); !ok {
			t.Fatalf("sampleGaps rules do not pin %q", key)
		}
	}

	errs := set.Violations([]string{"chrome-160-linux"})
	if !slices.ContainsFunc(errs, func(err error) bool {
		return strings.Contains(err.Error(), "more than its 7")
	}) {
		t.Fatalf("9 token gaps did not trip Chrome Linux's bound: %v", errs)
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
