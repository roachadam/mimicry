package main

import (
	"context"
	"errors"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strconv"

	"github.com/roachadam/mimicry/internal/harness/internal/capture"
	"github.com/roachadam/mimicry/profile"
)

// supported is how many versions per browser and platform stay supported
// (decision 0035); older ones are deprecated. Safari supports only its
// newest version on each platform.
const supported = 3

// supportWindow is how many of browser's newest versions on each platform
// stay supported: supported, or 1 for Safari (decision 0035).
func supportWindow(browser string) int {
	if browser == "safari" {
		return 1
	}

	return supported
}

// install copies p's derived profile and staged captures into the
// repository, recording every file it changes in tx so a failed target can
// be rolled back without disturbing the others. For a refresh in place the
// committed files of the recaptured scenarios go first.
// profiles/profiles.gen.go is regenerated once after all targets' copies
// succeed (generateProfiles).
func (r *refreshRun) install(p *plan, derived string, tx *installTxn) error {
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

	return tx.copy(derived, filepath.Join(profilesDir, p.Name+".json"))
}

// installAll copies each derived target's profile and captures into the
// repository atomically, then regenerates profiles/profiles.gen.go once, and
// returns the targets installed. A failed target rolls back only its own
// changes; a failed generate restores all of them, and nothing is verified
// against an inconsistent tree.
func (r *refreshRun) installAll(ctx context.Context, outcomes []*outcome) ([]*outcome, error) {
	tx, err := newInstallTxn(r.Dir)
	if err != nil {
		return nil, err
	}

	var installed []*outcome

	for _, o := range outcomes {
		if o.derived == "" {
			continue
		}

		cp := tx.checkpoint()
		if err := r.install(o.p, o.derived, tx); err != nil {
			if rerr := tx.rollback(cp); rerr != nil {
				log.Printf("%s: rolling back install: %v", o.p.Target, rerr)
			}

			o.fail(failOther, err)
			log.Printf("%s: %v", o.p.Target, err)

			continue
		}

		installed = append(installed, o)
	}

	if len(installed) > 0 {
		browsers := map[string]bool{}
		for _, o := range installed {
			browsers[o.p.Browser] = true
		}

		marked, err := deprecateInstalled(tx, browsers)
		if err != nil {
			if rerr := tx.rollback(0); rerr != nil {
				log.Printf("rolling back installs: %v", rerr)
			}

			for _, o := range installed {
				o.fail(failOther, err)
				log.Printf("%s: %v", o.p.Target, err)
			}

			return nil, nil
		}

		if err := generateProfilesFn(r, ctx, tx); err != nil {
			if rerr := tx.rollback(0); rerr != nil {
				log.Printf("rolling back installs: %v", rerr)
			}

			for _, o := range installed {
				o.fail(failOther, err)
				log.Printf("%s: %v", o.p.Target, err)
			}

			return nil, nil
		}

		// Recorded only once the install stands: a rollback undoes the marks.
		for _, o := range installed {
			o.rep.deprecated = marked[o.p.Browser]
		}
	}

	if err := tx.commit(); err != nil {
		log.Printf("removing install backup: %v", err)
	}

	for _, o := range installed {
		o.rep.installed = true
		log.Printf("%s: installed %s", o.p.Target, o.p.Name)

		for _, name := range o.rep.deprecated {
			log.Printf("%s: deprecated %s (more than %d supported %s versions)", o.p.Target, name, supportWindow(o.p.Browser), o.p.Browser)
		}
	}

	return installed, nil
}

// deprecateInstalled marks deprecated every built-in profile older than its
// platform's newest supportWindow versions (decision 0035), and returns the
// names it marked for each browser in browsers.
func deprecateInstalled(tx *installTxn, browsers map[string]bool) (map[string][]string, error) {
	builtins, err := loadProfiles()
	if err != nil {
		return nil, err
	}

	type family struct{ browser, platform string }

	byFamily := map[family][]*profile.Spec{}

	for _, p := range builtins {
		f := family{browser: p.Browser, platform: p.Platform}

		byFamily[f] = append(byFamily[f], p)
	}

	marked := map[string][]string{}

	for _, ps := range byFamily {
		if !browsers[ps[0].Browser] {
			continue
		}

		slices.SortFunc(ps, func(a, b *profile.Spec) int {
			av, _ := major(a.Version)
			bv, _ := major(b.Version)

			return bv - av
		})

		for _, p := range ps[min(supportWindow(ps[0].Browser), len(ps)):] {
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

			marked[p.Browser] = append(marked[p.Browser], p.Name)
		}
	}

	for _, names := range marked {
		slices.Sort(names)
	}

	return marked, nil
}

// generateProfilesFn is generateProfiles; tests replace it.
var generateProfilesFn = (*refreshRun).generateProfiles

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
