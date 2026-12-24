package main

import (
	"bytes"
	"maps"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/roachadam/mimicry/internal/harness/internal/gaprule"
	"github.com/roachadam/mimicry/internal/harness/internal/testprofiles"
	"github.com/roachadam/mimicry/profile"
)

const captures = "../../testdata/captures"

// Every checked profile is what kindsgen derives from the committed
// captures: no hand edits, no generator drift.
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
				t.Errorf("regenerating %s changes it; rerun kindsgen on it and review the diff", name)
			}
		})
	}
}

// A new version that shows none of the layout-priority noise passes the
// priority rules; only the Maximum matters for them.
func TestNoiseGapRulesAllowZero(t *testing.T) {
	set := gaprule.New(nil, slices.Concat(h3PriorityGapRules, h3AltUsedGapRules))
	if errs := set.Violations([]string{"firefox-160-macos", "firefox-160-linux", "firefox-160-windows", "brave-160-windows"}); len(errs) > 0 {
		t.Fatalf("zero priority gaps produced violations: %v", errs)
	}
}

// A run reports every refusal across rules at once, each with a
// ready-to-paste pin line.
func TestRegenerateReportsAllRefusals(t *testing.T) {
	const name = "firefox-159-linux"

	_, data, err := testprofiles.Load(name)
	if err != nil {
		t.Fatal(err)
	}

	savedRules := h3PriorityGapRules
	savedAlt := maps.Clone(h3AltUsedGaps)
	savedAltRules := h3AltUsedGapRules

	t.Cleanup(func() {
		h3PriorityGapRules = savedRules
		h3AltUsedGaps = savedAlt
		h3AltUsedGapRules = savedAltRules
	})

	h3PriorityGapRules = nil
	h3AltUsedGapRules = nil

	for k := range h3AltUsedGaps {
		if strings.HasPrefix(k, name+".") {
			delete(h3AltUsedGaps, k)
		}
	}

	_, err = regenerate(data, captures)
	if err == nil {
		t.Fatal("regenerating without the profile's h3 pins succeeded")
	}

	msg := err.Error()

	for _, want := range []string{
		"priority", "alt-used", "/h3/markup-image2.so", "/h3/after-goaway.so", `pin: "`,
	} {
		if !strings.Contains(msg, want) {
			t.Errorf("error lacks %q:\n%s", want, msg)
		}
	}

	pinRE := regexp.MustCompile(`^  pin: ("(?:[^"\\]|\\.)*"): ("(?:[^"\\]|\\.)*"),$`)
	kind := ""
	n := 0

	for line := range strings.SplitSeq(msg, "\n") {
		if pin := pinRE.FindStringSubmatch(line); pin != nil {
			key, err := strconv.Unquote(pin[1])
			if err != nil {
				t.Fatalf("pin key %s: %v", pin[1], err)
			}

			why, err := strconv.Unquote(pin[2])
			if err != nil {
				t.Fatalf("pin reason %s: %v", pin[2], err)
			}

			switch kind {
			case "priority":
				h3PriorityGaps[key] = why

			case "alt-used":
				h3AltUsedGaps[key] = why

			default:
				t.Fatalf("pin line without a refusal above it: %s", line)
			}

			n++

			continue
		}

		switch {
		case strings.Contains(line, "alt-used"):
			kind = "alt-used"

		case strings.Contains(line, "priority"):
			kind = "priority"
		}
	}

	if n < 2 {
		t.Fatalf("got %d pin lines, want at least 2:\n%s", n, msg)
	}

	if _, err := regenerate(data, captures); err != nil {
		t.Errorf("regenerating after pasting all %d pins: %v", n, err)
	}
}

// A profile without a header table (Firefox) still derives its context.
func TestRegenerateDerivesContextWithoutHeaderTable(t *testing.T) {
	_, data, err := testprofiles.Load("firefox-159-linux")
	if err != nil {
		t.Fatal(err)
	}

	spec, err := profile.Decode(data)
	if err != nil {
		t.Fatal(err)
	}

	want := spec.Context

	spec.Context = nil

	data, err = profile.Encode(spec)
	if err != nil {
		t.Fatal(err)
	}

	got, err := regenerate(data, captures)
	if err != nil {
		t.Fatal(err)
	}

	out, err := profile.Decode(got)
	if err != nil {
		t.Fatal(err)
	}

	if out.Context == nil {
		t.Fatal("regenerating without the profile's context did not derive it")
	}

	if !reflect.DeepEqual(out.Context, want) {
		t.Errorf("derived context %+v, want %+v", out.Context, want)
	}
}

// A derive refusal without a context must not leave the later stages
// dereferencing a nil context or header table.
func TestDeriveWithoutRequestsKeepsContextUsable(t *testing.T) {
	_, data, err := testprofiles.Load("firefox-159-linux")
	if err != nil {
		t.Fatal(err)
	}

	spec, err := profile.Decode(data)
	if err != nil {
		t.Fatal(err)
	}

	spec.Context = nil

	if err := derive(spec, nil); err == nil {
		t.Fatal("derive with no requests succeeded")
	}

	if err := checkTableRun(spec, sentRequest{}, nil); err != nil {
		t.Errorf("checkTableRun with no context: %v", err)
	}
}

// An inheriting profile (testprofiles.Inheriting) must regenerate
// unchanged from chrome-155-macos captures rewritten to its version.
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
