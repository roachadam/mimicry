package main

import (
	"bytes"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/roachadam/mimicry/internal/harness/internal/capture"
	"github.com/roachadam/mimicry/internal/harness/internal/gaprule"
	"github.com/roachadam/mimicry/internal/harness/internal/testprofiles"
	"github.com/roachadam/mimicry/profile"
)

const captures = "../../testdata/captures"

func read(t *testing.T, path string) []byte {
	t.Helper()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	return data
}

// The checked profiles and their captures hold the shape their captured
// ClientHellos show; rerunning hellogen changes neither.
func TestRegenerateReproducesProfiles(t *testing.T) {
	names, err := testprofiles.Names()
	if err != nil {
		t.Fatal(err)
	}

	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			p, data, err := testprofiles.Load(name)
			if err != nil {
				t.Fatal(err)
			}

			captured := read(t, filepath.Join(captures, capture.Source(p.Spec(), capture.DefaultScenario)+".json"))

			got, gotCapture, err := regenerate(data, captured, captures)
			if err != nil {
				t.Fatal(err)
			}

			if !bytes.Equal(got, data) {
				t.Errorf("regenerating %s changes it; rerun hellogen on it and review the diff", name)
			}

			if !bytes.Equal(gotCapture, captured) {
				t.Errorf("regenerating %s changes its capture; rerun hellogen on it and review the diff", name)
			}
		})
	}
}

// A new Firefox version with no ECH race gap passes the rule; only the
// Maximum matters for it.
func TestNoiseGapRulesAllowZero(t *testing.T) {
	set := gaprule.New(nil, echGapRules)
	if errs := set.Violations([]string{"firefox-160-macos"}); len(errs) > 0 {
		t.Fatalf("zero ECH gaps produced violations: %v", errs)
	}
}

// An ECH gap refusal names its key in a ready-to-paste pin line, and the
// pin silences it.
func TestRealECHGapReportsPin(t *testing.T) {
	const name = "firefox-159-macos"

	p, data, err := testprofiles.Load(name)
	if err != nil {
		t.Fatal(err)
	}

	savedRules := echGapRules
	savedGaps := maps.Clone(echGaps)

	echGapRules = nil

	t.Cleanup(func() {
		echGapRules = savedRules
		echGaps = savedGaps
	})

	captured := read(t, filepath.Join(captures, capture.Source(p.Spec(), capture.DefaultScenario)+".json"))

	_, _, err = regenerate(data, captured, captures)
	if err == nil {
		t.Fatal("regenerating without the ECH gap rule succeeded")
	}

	msg := err.Error()
	pinRE := regexp.MustCompile(`(?m)^  pin: ("(?:[^"\\]|\\.)*"): ("(?:[^"\\]|\\.)*"),$`)
	pins := pinRE.FindAllStringSubmatch(msg, -1)

	if len(pins) == 0 {
		t.Fatalf("error lacks a ready-to-paste pin line:\n%s", msg)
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

		echGaps[key] = why
	}

	if _, _, err := regenerate(data, captured, captures); err != nil {
		t.Errorf("regenerating after pasting the ECH pin: %v", err)
	}
}

// A run reports refusals from independent stages together, including the
// ready-to-paste ECH pin line.
func TestRegenerateReportsAllRefusals(t *testing.T) {
	const name = "firefox-159-macos"

	p, data, err := testprofiles.Load(name)
	if err != nil {
		t.Fatal(err)
	}

	spec, err := profile.Decode(data)
	if err != nil {
		t.Fatal(err)
	}

	spec.TLS.Extensions = append(spec.TLS.Extensions, profile.Extension{Type: profile.ExtSupportedGroups})

	data, err = profile.Encode(spec)
	if err != nil {
		t.Fatal(err)
	}

	saved := echGapRules

	echGapRules = nil

	t.Cleanup(func() {
		echGapRules = saved
	})

	captured := read(t, filepath.Join(captures, capture.Source(p.Spec(), capture.DefaultScenario)+".json"))

	_, _, err = regenerate(data, captured, captures)
	if err == nil {
		t.Fatal("regenerating a mismatched profile without the ECH gap rule succeeded")
	}

	msg := err.Error()
	for _, want := range []string{"profile:", "firefox-159-macos.ech.pagetrace.json.gz", `pin: "`} {
		if !strings.Contains(msg, want) {
			t.Errorf("error lacks %q:\n%s", want, msg)
		}
	}
}

// A profile inheriting every non-default scenario from chrome-155-macos
// must read that profile's captures and regenerate unchanged.
func TestRegenerateReadsInheritedCaptures(t *testing.T) {
	const source = "chrome-155-macos"

	data, err := testprofiles.Inheriting(nil)
	if err != nil {
		t.Fatal(err)
	}

	from, err := filepath.Abs(captures)
	if err != nil {
		t.Fatal(err)
	}

	entries, err := os.ReadDir(from)
	if err != nil {
		t.Fatal(err)
	}

	dir := t.TempDir()
	for _, e := range entries {
		// Its own files are written below, never through a link into the
		// repository's captures.
		if strings.HasPrefix(e.Name(), testprofiles.InheritingName+".") {
			continue
		}

		if err := os.Symlink(filepath.Join(from, e.Name()), filepath.Join(dir, e.Name())); err != nil {
			t.Fatal(err)
		}
	}

	// The default page is never inherited: the profile's own, which is
	// chrome-155-macos's hello.
	for _, suffix := range []string{".json", ".clienthello", ".h2trace.json"} {
		if err := os.WriteFile(filepath.Join(dir, testprofiles.InheritingName+suffix), read(t, filepath.Join(from, source+suffix)), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	captured := read(t, filepath.Join(dir, testprofiles.InheritingName+".json"))

	got, gotCapture, err := regenerate(data, captured, dir)
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(got, data) {
		t.Errorf("regenerating %s from %s's captures changes it", testprofiles.InheritingName, source)
	}

	if !bytes.Equal(gotCapture, captured) {
		t.Errorf("regenerating %s from %s's captures changes its capture", testprofiles.InheritingName, source)
	}
}
