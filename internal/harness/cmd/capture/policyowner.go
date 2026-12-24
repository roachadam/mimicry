package main

import (
	"fmt"
	"path/filepath"
	"strings"
)

// filterPolicyManifests splits manifests into those to restore and the
// active lock owner's own manifest, which must be left alone.
func filterPolicyManifests(manifests []string, owner string, held bool) (restore, skipped []string) {
	for _, m := range manifests {
		if held && owner != "" {
			runDir := filepath.Clean(filepath.Dir(filepath.Dir(m)))
			if strings.EqualFold(runDir, filepath.Clean(owner)) {
				skipped = append(skipped, m)

				continue
			}
		}

		restore = append(restore, m)
	}

	return restore, skipped
}

// parseLockOwnerResult decodes refreshLockOwner's script output: FREE,
// HELD:<run dir>, or UNREADABLE:<path>.
func parseLockOwnerResult(line string) (owner string, held bool, err error) {
	line = strings.TrimSpace(line)
	if line == "FREE" {
		return "", false, nil
	}

	if o, ok := strings.CutPrefix(line, "HELD:"); ok {
		return filepath.Clean(strings.TrimSpace(o)), true, nil
	}

	return "", true, fmt.Errorf("a refresh holds the PC's lock but its owner cannot be read (%s)", line)
}
