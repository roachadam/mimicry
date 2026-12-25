package main

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestFilterPolicyManifests(t *testing.T) {
	ms := []string{
		filepath.Join("root", "mimicry-capture", "refresh-a", "policy-backup", "manifest.json"),
		filepath.Join("root", "mimicry-capture", "refresh-b", "policy-backup", "manifest.json"),
	}

	restore, skipped := filterPolicyManifests(ms, filepath.Join("ROOT", "MIMICRY-CAPTURE", "refresh-b"), true)
	if !slices.Equal(restore, ms[:1]) || !slices.Equal(skipped, ms[1:]) {
		t.Errorf("restore %v, skipped %v; want only refresh-a restored and refresh-b skipped", restore, skipped)
	}

	restore, skipped = filterPolicyManifests(ms, filepath.Join("root", "mimicry-capture", "refresh-b"), false)
	if !slices.Equal(restore, ms) || len(skipped) != 0 {
		t.Errorf("no lock: restore %v, skipped %v; want all restored", restore, skipped)
	}
}

func TestParseLockOwnerResult(t *testing.T) {
	if owner, held, err := parseLockOwnerResult("FREE\n"); owner != "" || held || err != nil {
		t.Errorf("FREE: %q, %v, %v", owner, held, err)
	}

	if owner, held, err := parseLockOwnerResult(`HELD:C:\Users\example\mimicry-capture\refresh-a` + "\n"); owner != `C:\Users\example\mimicry-capture\refresh-a` || !held || err != nil {
		t.Errorf("HELD: %q, %v, %v", owner, held, err)
	}

	owner, held, err := parseLockOwnerResult(`UNREADABLE:C:\Users\example\mimicry-capture\.refresh.lock`)
	if !held || err == nil || !strings.Contains(err.Error(), "UNREADABLE") {
		t.Errorf("UNREADABLE: %q, %v, %v; want held and an error", owner, held, err)
	}
}
