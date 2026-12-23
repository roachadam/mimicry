package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"

	"github.com/roachadam/mimicry/internal/harness/internal/capture"
	"github.com/roachadam/mimicry/profile"
)

// supported is how many versions per browser and platform stay supported
// (decision 0035); older ones are deprecated.
const supported = 5

// install copies p's derived profile and staged captures into the
// repository, recording every file it changes in tx so a failed target can
// be rolled back without disturbing the others. For a refresh in place the
// committed files of the recaptured scenarios go first; then it deprecates
// what falls out of the newest five. profiles/profiles.gen.go is
// regenerated once after all targets' copies succeed (generateProfiles).
func (r *refreshRun) install(p *plan, derived string, rep *report, tx *installTxn) error {
	overlay := filepath.Join(r.Dir, p.Target, "overlay")

	staged, err := os.ReadDir(r.stagedCaptures(p))
	if err != nil {
		return err
	}

	recaptured := map[string]bool{}
	for _, c := range p.Captures {
		recaptured[c.Scenario] = true
	}

	committed, err := os.ReadDir(capturesDir)
	if err != nil {
		return err
	}

	for _, e := range committed {
		if sc, ok := capture.ScenarioOf(p.Name, e.Name()); ok && recaptured[sc] {
			if err := tx.remove(filepath.Join(capturesDir, e.Name())); err != nil {
				return err
			}
		}
	}

	for _, e := range staged {
		// The overlay's copy: hellogen rewrote the default scenario's.
		if err := tx.copy(filepath.Join(overlay, e.Name()), filepath.Join(capturesDir, e.Name())); err != nil {
			return err
		}
	}

	if err := tx.copy(derived, filepath.Join(profilesDir, p.Name+".json")); err != nil {
		return err
	}

	if rep.deprecated, err = deprecate(p.Browser, tx); err != nil {
		return err
	}

	return nil
}

// generateProfiles regenerates the profiles package accessors once, after
// every target's copies have succeeded.
func (r *refreshRun) generateProfiles(ctx context.Context, tx *installTxn) error {
	if err := tx.snapshot(filepath.Join(profilesDir, "profiles.gen.go")); err != nil {
		return err
	}

	return runLogged(ctx, filepath.Join(r.Dir, "profiles-generators.log"), "../..", "go", "generate", "./profiles")
}

// installTxn snapshots files before install changes them so a failed
// target's copies can be rolled back on their own, and a failed
// go generate can restore the whole tree.
type installTxn struct {
	dir     string
	seq     int
	backups []fileBackup
	seen    map[string]int
}

// fileBackup is one path before install changed it; backup is its saved
// copy, "" if the path did not exist.
type fileBackup struct {
	path, backup string
}

func newInstallTxn(dir string) (*installTxn, error) {
	backup, err := os.MkdirTemp(dir, ".install-backup-")
	if err != nil {
		return nil, err
	}

	return &installTxn{dir: backup, seen: map[string]int{}}, nil
}

// snapshot saves path's current contents (or its absence) once.
func (tx *installTxn) snapshot(path string) error {
	if _, ok := tx.seen[path]; ok {
		return nil
	}

	b := fileBackup{path: path}

	if _, err := os.Lstat(path); err == nil {
		tx.seq++

		b.backup = filepath.Join(tx.dir, strconv.Itoa(tx.seq))

		if err := copyFile(path, b.backup); err != nil {
			return err
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}

	tx.seen[path] = len(tx.backups)

	tx.backups = append(tx.backups, b)

	return nil
}

// copy writes to after snapshotting it.
func (tx *installTxn) copy(from, to string) error {
	if err := tx.snapshot(to); err != nil {
		return err
	}

	return copyFile(from, to)
}

// remove deletes path after snapshotting it.
func (tx *installTxn) remove(path string) error {
	if err := tx.snapshot(path); err != nil {
		return err
	}

	return os.Remove(path)
}

// checkpoint is the rollback point before a target's changes.
func (tx *installTxn) checkpoint() int {
	return len(tx.backups)
}

// rollback restores every change since cp, in reverse order.
func (tx *installTxn) rollback(cp int) error {
	var errs []error

	for i := len(tx.backups) - 1; i >= cp; i-- {
		b := tx.backups[i]
		delete(tx.seen, b.path)

		if b.backup == "" {
			if err := os.Remove(b.path); err != nil && !errors.Is(err, os.ErrNotExist) {
				errs = append(errs, err)
			}

			continue
		}

		if err := copyFile(b.backup, b.path); err != nil {
			errs = append(errs, err)
		}
	}

	tx.backups = tx.backups[:cp]

	return errors.Join(errs...)
}

// commit discards the saved copies after every install succeeded.
func (tx *installTxn) commit() error {
	return os.RemoveAll(tx.dir)
}

// deprecate marks deprecated every built-in profile of browser older than
// its platform's newest five, and returns the names it marked.
func deprecate(browser string, tx *installTxn) ([]string, error) {
	builtins, err := loadProfiles(profilesDir)
	if err != nil {
		return nil, err
	}

	byPlatform := map[string][]*profile.Spec{}
	for _, p := range builtins {
		if p.Browser == browser {
			byPlatform[p.Platform] = append(byPlatform[p.Platform], p)
		}
	}

	var marked []string
	for _, ps := range byPlatform {
		slices.SortFunc(ps, func(a, b *profile.Spec) int {
			return versionNumber(b) - versionNumber(a)
		})

		for _, p := range ps[min(supported, len(ps)):] {
			if p.Deprecated {
				continue
			}

			p.Deprecated = true

			data, err := profile.Encode(p)
			if err != nil {
				return nil, err
			}

			path := filepath.Join(profilesDir, p.Name+".json")
			if err := tx.snapshot(path); err != nil {
				return nil, err
			}

			if err := os.WriteFile(path, data, 0o600); err != nil {
				return nil, err
			}

			marked = append(marked, p.Name)
		}
	}

	slices.Sort(marked)

	return marked, nil
}

// versionNumber is p's version as a number; profile.Validate allows digits
// only.
func versionNumber(p *profile.Spec) int {
	v, _ := strconv.Atoi(p.Version)
	return v
}
