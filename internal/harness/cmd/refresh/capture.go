package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/roachadam/mimicry/internal/harness/internal/browser"
	"github.com/roachadam/mimicry/internal/harness/internal/capture"
	"github.com/roachadam/mimicry/internal/harness/internal/clientcert"
	"github.com/roachadam/mimicry/internal/harness/internal/server"
)

// stagedCaptures is where p's captures are staged.
func (r *refreshRun) stagedCaptures(p *plan) string {
	return filepath.Join(r.Dir, p.Target, "captures")
}

// capturePlanFn runs one plan's captures; tests replace it.
var capturePlanFn = (*refreshRun).capturePlan

// capture runs every plan's captures on its machine, machines at once,
// and checks what they wrote. A target's failure is recorded on its plan
// (CaptureErr) so the run can still derive and verify the targets that
// completed; only a failure of the shared preparation, saving, or an
// interrupt is returned here. Interrupts stop the run.
func (r *refreshRun) capture(ctx context.Context) error {
	return r.captureTargets(ctx, r.Plans)
}

// captureTargets runs captures for plans, retrying a failed target up to
// r.Retries times within the run. Preflight refusals, a cancelled context
// and a lost lock are not retried. Each attempt saves plan.json, and the
// target's completed scenarios are kept when proven complete.
func (r *refreshRun) captureTargets(ctx context.Context, plans []*plan) error {
	if len(plans) == 0 {
		return nil
	}

	if err := r.prepareWindows(ctx, plans); err != nil {
		return err
	}

	if err := r.preparePages(ctx, plans); err != nil {
		return err
	}

	for _, p := range plans {
		p.prepared = true
	}

	return r.captureAttempts(ctx, plans)
}

// captureAttempts is captureTargets on prepared machines.
func (r *refreshRun) captureAttempts(ctx context.Context, plans []*plan) error {
	pending := plans

	for attempt := 0; ; attempt++ {
		if err := r.captureRound(ctx, pending); err != nil {
			return err
		}

		if ctx.Err() != nil || r.lockError() != nil {
			if err := ctx.Err(); err != nil {
				return err
			}

			return r.lockError()
		}

		if attempt >= r.Retries {
			return nil
		}

		var failed []*plan

		for _, p := range pending {
			if p.CaptureErr != "" && !p.CaptureNoRetry {
				failed = append(failed, p)
			}
		}

		if len(failed) == 0 {
			return nil
		}

		log.Printf("retrying capture for %s (attempt %d of %d)", planTargets(failed), attempt+2, r.Retries+1)

		pending = failed
	}
}

// captureRound runs one capture attempt for plans, schedules them by their
// machines, and saves the state afterwards.
func (r *refreshRun) captureRound(ctx context.Context, plans []*plan) error {
	for _, p := range plans {
		p.CaptureErr = ""
		p.CaptureNoRetry = false
		p.CaptureCategory = ""
		p.Finished = time.Time{}
		p.CaptureAttempt++
	}

	if err := r.save(); err != nil {
		return err
	}

	var wg sync.WaitGroup

	for _, steps := range r.schedulePlans(plans) {
		wg.Go(func() {
			for _, step := range steps {
				var swg sync.WaitGroup

				quiet := newQuietPhase(len(step))

				for _, p := range step {
					p.quiet = quiet

					swg.Go(func() {
						// Also when it ends early, or the others wait for it.
						defer quiet.othersDone(p)

						if err := capturePlanFn(r, ctx, p); err != nil {
							var nr *noRetryError

							category := classifyCaptureError(err, r)

							r.update(func() {
								p.CaptureErr = err.Error()
								p.Finished = time.Time{}
								p.CaptureCategory = category
								p.CaptureNoRetry = errors.As(err, &nr)
							})
						}
					})
				}

				swg.Wait()

				if ctx.Err() != nil {
					return
				}
			}
		})
	}

	wg.Wait()

	if err := r.save(); err != nil {
		return err
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	return nil
}

// Capture failure categories: fixed strings safe for committed text.
const (
	failCaptureLockLost           = "capture: lock lost"
	failCaptureMachineUnreachable = "capture: machine unreachable"
	failCaptureBrowserNotStarted  = "capture: browser did not start"
	failCaptureScenarioIncomplete = "capture: scenario incomplete"
	failCaptureHidden             = "capture: browser window hidden"
	failCaptureVersionDrift       = "capture: version drift"
	failGenerator                 = "generator"
	failTests                     = "tests"
	failRealcheck                 = "realcheck"
	failOther                     = "other"
)

// validCaptureCategory reports whether category is one of the persisted
// capture categories (or other).
func validCaptureCategory(category string) bool {
	switch category {
	case failCaptureLockLost, failCaptureMachineUnreachable, failCaptureBrowserNotStarted, failCaptureScenarioIncomplete, failCaptureHidden, failCaptureVersionDrift, failOther:
		return true
	default:
		return false
	}
}

// classifyCaptureError maps a raw capture error to a fixed safe category.
func classifyCaptureError(err error, r *refreshRun) string {
	if r != nil && r.lockError() != nil {
		return failCaptureLockLost
	}

	if err == nil {
		return failOther
	}

	if errors.Is(err, errHidden) {
		return failCaptureHidden
	}

	msg := strings.ToLower(err.Error())

	switch {
	case strings.Contains(msg, "refresh lock"), strings.Contains(msg, "lock lost"), strings.Contains(msg, "another refresh"):
		return failCaptureLockLost
	case strings.Contains(msg, "updated during the run"), strings.Contains(msg, "version changed"), strings.Contains(msg, "refusing to mix browser builds"):
		return failCaptureVersionDrift
	case strings.Contains(msg, "ssh:"), strings.Contains(msg, "connection refused"), strings.Contains(msg, "connection reset"), strings.Contains(msg, "no route to host"), strings.Contains(msg, "network is unreachable"), strings.Contains(msg, "i/o timeout"), strings.Contains(msg, "operation timed out"), strings.Contains(msg, "temporary failure in name resolution"), strings.Contains(msg, "permission denied (publickey)"), strings.Contains(msg, "exit status 255"):
		return failCaptureMachineUnreachable
	case strings.Contains(msg, "browser did not start"), strings.Contains(msg, "failed to start"), strings.Contains(msg, "failed to launch"), strings.Contains(msg, "cannot launch"), strings.Contains(msg, "browser exited"):
		return failCaptureBrowserNotStarted
	case strings.Contains(msg, "capture summary"), strings.Contains(msg, "captures in"), strings.Contains(msg, "refused"), strings.Contains(msg, "no request"), strings.Contains(msg, "captured no files"), strings.Contains(msg, "missing its file"), strings.Contains(msg, "no capture of"), strings.Contains(msg, "incomplete"), strings.Contains(msg, "scenario"), strings.Contains(msg, "exit status 1"):
		return failCaptureScenarioIncomplete
	default:
		return failOther
	}
}

// captureExitHidden is cmd/capture's exit status when the browser's window
// was hidden (its exitHidden).
const captureExitHidden = 3

// errHidden is a capture stopped because the browser's window was hidden.
var errHidden = errors.New("the browser's window was hidden: clear the machine's screen (a dialog, Setup Assistant after a macOS update, a locked screen) and capture again")

// noRetryError marks a capture failure retrying cannot fix.
type noRetryError struct {
	err error
}

func (e *noRetryError) Error() string {
	return e.err.Error()
}

func (e *noRetryError) Unwrap() error {
	return e.err
}

// prepareWindows recovers any policies left set aside by an earlier run
// on each Windows PC, sets aside the capture-breaking policy values and
// trusts the capture CA once there for the whole run, so its browsers can
// capture at once instead of each adding and removing the CA around its
// own run (capture -ca-installed); cleanWindows restores the policies and
// removes the CA with capture -cleanup.
func (r *refreshRun) prepareWindows(ctx context.Context, plans []*plan) error {
	done := map[string]bool{}

	for _, p := range plans {
		m := r.machine(p)
		if !m.windows || done[m.host] {
			continue
		}

		done[m.host] = true

		if err := r.verifyLock(ctx, m); err != nil {
			return err
		}

		if err := m.recoverPolicies(ctx); err != nil {
			return err
		}

		if err := r.verifyLock(ctx, m); err != nil {
			return err
		}

		if err := m.setAsidePolicies(ctx); err != nil {
			return err
		}

		log.Printf("%s: trusting the capture CA once for the run", m)

		logFile := filepath.Join(r.Dir, "prepare-"+m.host+".log")
		if err := m.stream(ctx, "prepare "+p.Target, logFile, m.bin("capture"), m.captureArgs("-trust-ca")...); err != nil {
			return err
		}
	}

	return nil
}

// preparePages copies testdata/pages to each remote machine that captures
// a replay scenario, once before its plans start, so parallel plans on one
// machine never upload it over another's reading.
func (r *refreshRun) preparePages(ctx context.Context, plans []*plan) error {
	done := map[string]bool{}

	for _, p := range plans {
		if p.Host == "" || !slices.ContainsFunc(p.Captures, func(c planned) bool {
			return strings.HasPrefix(c.Scenario, "replay-")
		}) {
			continue
		}

		m := r.machine(p)
		if done[m.String()] {
			continue
		}

		done[m.String()] = true

		if err := m.put(ctx, pagesDir); err != nil {
			return err
		}
	}

	return nil
}

// capturePlan runs p's captures: one capture tool run for the unforced
// scenarios, one with -h3-local-roots for the forced ones, then copies
// them into staging and checks them. Scenarios proven complete by an
// earlier attempt (every file's SHA-256, sample count and browser version
// in plan.json, and the staged set matching exactly) are kept; otherwise
// the target is recaptured whole.
func (r *refreshRun) capturePlan(ctx context.Context, p *plan) error {
	m := r.machine(p)
	staged := r.stagedCaptures(p)

	if err := os.MkdirAll(staged, 0o750); err != nil {
		return err
	}

	reused, lines, proven := r.provenCompleted(p)
	if !proven {
		if err := os.RemoveAll(staged); err != nil {
			return err
		}

		if err := os.MkdirAll(staged, 0o750); err != nil {
			return err
		}

		_ = os.Remove(r.summaryPath(p))

		reused, lines = map[string]scenarioProof{}, nil

		r.update(func() { p.Completed, p.Measured = nil, nil })
	}

	if err := writeSummaryLines(r.summaryPath(p), lines); err != nil {
		return err
	}

	r.update(func() {
		p.Measured = slices.Clone(lines)
		p.Finished = time.Time{}

		if p.Started.IsZero() {
			p.Started = time.Now()
		}
	})

	logFile := filepath.Join(r.Dir, p.Target, "capture.log")

	var out, summary string
	if m.host == "" {
		// Captured straight into staging, with an attempt-specific summary.
		out = staged
		summary = filepath.Join(r.Dir, p.Target, "capture-summary-"+strconv.Itoa(p.CaptureAttempt)+".jsonl")
	} else {
		out = "out-" + p.Target + "-" + strconv.Itoa(p.CaptureAttempt)
		summary = "summary-" + p.Target + "-" + strconv.Itoa(p.CaptureAttempt) + ".jsonl"
	}

	pages, err := filepath.Abs(pagesDir)
	if err != nil {
		return err
	}

	if p.Host != "" {
		pages = "pages"
	}

	// A step's scenarios either all bind port 443, or all use a client
	// certificate, or do neither, so the others capture at once with other
	// plans' (schedule).
	//
	// The timed scenarios come last, once no plan beside this one has
	// others left.
	for _, step := range []struct{ forced, port443, clientCert, timed bool }{
		{},
		{forced: true},
		{port443: true},
		{forced: true, port443: true},
		{clientCert: true},
		{timed: true},
		{forced: true, timed: true},
	} {
		var (
			entries  []string
			expected []planned
		)

		for _, c := range p.Captures {
			if c.LocalRoots != step.forced || defaultPort(c.Scenario) != step.port443 || clientCertEntry(c.Scenario) != step.clientCert || slices.Contains(server.TimedScenarios, c.Scenario) != step.timed {
				continue
			}

			if _, ok := reused[c.label()]; ok {
				continue
			}

			entries = append(entries, c.Scenario+":"+strconv.Itoa(c.Samples))
			expected = append(expected, c)
		}

		if len(entries) == 0 {
			continue
		}

		args := m.captureArgs(
			"-browsers", p.tool(),
			"-out", out,
			"-summary", summary,
			"-pages", pages,
			"-scenarios", strings.Join(entries, ","),
		)
		if m.windows {
			// The browser's throwaway profiles in the working directory;
			// the capture CA is already trusted (prepareWindows).
			args = append(args, "-browser-data", "browser-data", "-ca-installed")
		}

		if m.iphone {
			args = append(args, "-listen", r.Listen, "-ios-driver", string(browser.IOSDevicectl))
		}

		if step.forced {
			args = append(args, "-h3-local-roots")
		}

		log.Printf("%s: capturing on %s: %s", p.Target, m, strings.Join(entries, " "))

		if m.wsl != "" && step.port443 {
			// Lost when the WSL VM stops, so set before each step; only
			// lowered, so a distribution letting users bind lower ports
			// keeps that.
			const lower = `[ "$(cat /proc/sys/net/ipv4/ip_unprivileged_port_start)" -le 443 ] || sysctl -qw net.ipv4.ip_unprivileged_port_start=443`
			if out, err := ssh(ctx, m.host, wslLine(m.wsl, "root", lower)).CombinedOutput(); err != nil {
				return fmt.Errorf("letting users bind 443 in %s: %w: %s", m, err, out)
			}
		}

		removePolicy := func() {}

		// Root-owned, so refresh writes it, only around the step.
		if m.wsl != "" && p.clientCertPolicy() != "" && slices.ContainsFunc(entries, clientCertEntry) {
			remove, perr := writeClientCertPolicy(ctx, m, p.clientCertPolicy())
			if perr != nil {
				return perr
			}

			removePolicy = remove
		}

		var turn *sync.Mutex

		switch {
		case step.port443:
			turn = r.port443Lock(m.host)
		case step.clientCert:
			turn = r.clientCertLock(m.host)
		}

		if turn != nil {
			turn.Lock()
		}

		if step.timed {
			if err := p.quiet.enter(ctx, p); err != nil {
				return err
			}
		}

		err := m.stream(ctx, p.Target, logFile, m.bin("capture"), args...)

		if step.timed {
			p.quiet.leave()
		}

		if turn != nil {
			turn.Unlock()
		}

		removePolicy()

		if exit, ok := errors.AsType[*exec.ExitError](err); ok && exit.ExitCode() == captureExitHidden {
			err = &noRetryError{err: errHidden}
		}

		if p.Host != "" {
			// Whatever was written comes back, even after a failure.
			if ferr := m.fetch(context.WithoutCancel(ctx), out, staged); ferr != nil {
				// A file may have come back in part: nothing is kept.
				return errors.Join(err, ferr)
			}
		}

		if err != nil {
			// The scenarios it finished are kept for the next attempt.
			kctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Minute)
			defer cancel()

			return errors.Join(err, r.keepFinished(kctx, m, p, summary, expected, &lines))
		}

		data, err := m.readFile(ctx, summary)
		if err != nil {
			return err
		}

		stepLines, err := parseSummary(data)
		if err != nil {
			return err
		}

		for _, c := range expected {
			if err := r.record(p, c, stepLines, &lines); err != nil {
				return err
			}
		}

		if err := r.saveRecorded(p, lines); err != nil {
			return err
		}
	}

	r.update(func() {
		p.Finished = time.Now()
		p.Measured = lines
	})

	if err := r.checkCaptures(ctx, p); err != nil {
		r.update(func() {
			p.Finished = time.Time{}
			p.Completed, p.Measured = nil, nil
		})

		return err
	}

	return nil
}

// record adds c, which a finished capture step's summary stepLines must
// have as planned and with its file, to p's completed scenarios and lines.
func (r *refreshRun) record(p *plan, c planned, stepLines []summaryLine, lines *[]summaryLine) error {
	i := slices.IndexFunc(stepLines, func(l summaryLine) bool {
		return summaryLabel(l) == c.label()
	})
	if i < 0 {
		return fmt.Errorf("capture summary for %s has no %s", p.Target, c.label())
	}

	l := stepLines[i]
	if l.Name != p.Name || l.Samples != c.Samples || l.UserAgent == "" {
		return fmt.Errorf("capture summary for %s: %s names %s with %d samples and user agent %q", p.Target, c.label(), l.Name, l.Samples, l.UserAgent)
	}

	staged := r.stagedCaptures(p)
	if _, err := os.Stat(filepath.Join(staged, l.File)); err != nil {
		return fmt.Errorf("capture summary for %s: %s is missing its file %s: %w", p.Target, c.label(), l.File, err)
	}

	proof, err := r.makeScenarioProof(p, staged, c)
	if err != nil {
		return err
	}

	if !slices.ContainsFunc(*lines, func(l summaryLine) bool {
		return summaryLabel(l) == c.label()
	}) {
		*lines = append(*lines, l)
	}

	r.update(func() {
		p.Completed = slices.DeleteFunc(p.Completed, func(old scenarioProof) bool {
			return old.Label == proof.Label
		})
		p.Completed = append(p.Completed, proof)
	})

	return nil
}

// saveRecorded saves what record added.
func (r *refreshRun) saveRecorded(p *plan, lines []summaryLine) error {
	if err := writeSummaryLines(r.summaryPath(p), lines); err != nil {
		return err
	}

	r.update(func() { p.Measured = slices.Clone(lines) })

	return r.save()
}

// keepFinished records the scenarios a failed capture step finished, whose
// summary line cmd/capture writes last, and removes every other staged
// file, so that the next attempt takes only what is missing.
func (r *refreshRun) keepFinished(ctx context.Context, m *machine, p *plan, summary string, expected []planned, lines *[]summaryLine) error {
	data, err := m.readFile(ctx, summary)
	if err != nil {
		// It failed before its first scenario.
		return nil //nolint:nilerr // nothing to keep
	}

	stepLines, err := parseSummary(data)
	if err != nil {
		return err
	}

	for _, c := range expected {
		if !slices.ContainsFunc(stepLines, func(l summaryLine) bool {
			return summaryLabel(l) == c.label()
		}) {
			continue
		}

		if err := r.record(p, c, stepLines, lines); err != nil {
			return err
		}
	}

	kept := map[string]bool{}

	for _, proof := range p.Completed {
		for _, f := range proof.Files {
			kept[f.Name] = true
		}
	}

	staged := r.stagedCaptures(p)

	entries, err := os.ReadDir(staged)
	if err != nil {
		return err
	}

	for _, e := range entries {
		if kept[e.Name()] {
			continue
		}

		if err := os.RemoveAll(filepath.Join(staged, e.Name())); err != nil {
			return err
		}
	}

	return r.saveRecorded(p, *lines)
}

// quietAtOnce is how many browsers take their timed scenarios at once on a
// machine: most of their time is waiting.
const quietAtOnce = 2

// quietPhase has the plans that capture at once on a machine take their
// timed scenarios (server.TimedScenarios) after all of their others.
type quietPhase struct {
	mu     sync.Mutex
	left   int
	done   map[*plan]bool
	others chan struct{}
	slots  chan struct{}
}

func newQuietPhase(plans int) *quietPhase {
	return &quietPhase{
		left:   plans,
		done:   map[*plan]bool{},
		others: make(chan struct{}),
		slots:  make(chan struct{}, quietAtOnce),
	}
}

// othersDone says that p has no scenarios but timed ones left, or has
// ended; again is no news.
func (q *quietPhase) othersDone(p *plan) {
	if q == nil {
		return
	}

	q.mu.Lock()
	defer q.mu.Unlock()

	if q.done[p] {
		return
	}

	q.done[p] = true

	if q.left--; q.left == 0 {
		close(q.others)
	}
}

// enter waits until no plan has other scenarios left and a slot is free.
func (q *quietPhase) enter(ctx context.Context, p *plan) error {
	if q == nil {
		return ctx.Err()
	}

	q.othersDone(p)

	select {
	case <-q.others:
	case <-ctx.Done():
		return ctx.Err()
	}

	select {
	case q.slots <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// leave frees enter's slot.
func (q *quietPhase) leave() {
	if q != nil {
		<-q.slots
	}
}

// summaryLabel is l's scenario label as planned.
func summaryLabel(l summaryLine) string {
	if l.Scenario == "" {
		return capture.DefaultScenario
	}

	return l.Scenario
}

// summaryPath is the target's accumulated capture summary in staging.
func (r *refreshRun) summaryPath(p *plan) string {
	return filepath.Join(r.Dir, p.Target, "summary.jsonl")
}

// makeScenarioProof hashes every staged file of scenario c and records the
// sample count and browser version.
func (r *refreshRun) makeScenarioProof(p *plan, staged string, c planned) (scenarioProof, error) {
	files, err := scenarioFiles(staged, p.Name, c.label())
	if err != nil {
		return scenarioProof{}, err
	}

	proof := scenarioProof{
		Label:          c.label(),
		Samples:        c.Samples,
		BrowserVersion: p.Installed,
	}

	for _, name := range files {
		sum, err := hashFile(filepath.Join(staged, name))
		if err != nil {
			return scenarioProof{}, err
		}

		proof.Files = append(proof.Files, capturedFile{
			Name:   name,
			SHA256: sum,
		})
	}

	if len(proof.Files) == 0 {
		return scenarioProof{}, fmt.Errorf("capture of %s for %s wrote no files", c.label(), p.Target)
	}

	return proof, nil
}

// scenarioFiles lists the staged files belonging to scenario label, sorted.
func scenarioFiles(staged, profileName, label string) ([]string, error) {
	entries, err := os.ReadDir(staged)
	if err != nil {
		return nil, err
	}

	var out []string

	for _, e := range entries {
		if e.IsDir() {
			continue
		}

		if l, ok := captureLabelOfFile(profileName, e.Name()); ok && l == label {
			out = append(out, e.Name())
		}
	}

	slices.Sort(out)

	return out, nil
}

// hashFile is the file's SHA-256 as lowercase hex.
func hashFile(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}

	h := sha256.New()

	if _, err := io.Copy(h, f); err != nil {
		_ = f.Close()
		return "", err
	}

	if err := f.Close(); err != nil {
		return "", err
	}

	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

// provenCompleted returns the scenarios p.Completed proves complete and
// their summary lines, false unless the staged set matches the proofs
// exactly: no file missing, extra or changed, and the browser version and
// sample count match the plan.
func (r *refreshRun) provenCompleted(p *plan) (map[string]scenarioProof, []summaryLine, bool) {
	if len(p.Completed) == 0 {
		return nil, nil, false
	}

	planned := map[string]planned{}
	for _, c := range p.Captures {
		planned[c.label()] = c
	}

	staged := r.stagedCaptures(p)
	byLabel := map[string]scenarioProof{}
	expectedFiles := map[string]string{}

	for _, proof := range p.Completed {
		c, ok := planned[proof.Label]
		if !ok || !proof.matches(c.Samples, p.Installed) || len(proof.Files) == 0 {
			return nil, nil, false
		}

		if _, duplicate := byLabel[proof.Label]; duplicate {
			return nil, nil, false
		}

		byLabel[proof.Label] = proof

		for _, f := range proof.Files {
			if f.Name == "" || filepath.Base(f.Name) != f.Name || f.SHA256 == "" {
				return nil, nil, false
			}

			if _, duplicate := expectedFiles[f.Name]; duplicate {
				return nil, nil, false
			}

			expectedFiles[f.Name] = proof.Label

			full := filepath.Join(staged, f.Name)

			info, err := os.Stat(full)
			if err != nil || !info.Mode().IsRegular() {
				return nil, nil, false
			}

			sum, err := hashFile(full)
			if err != nil || sum != f.SHA256 {
				return nil, nil, false
			}
		}
	}

	entries, err := os.ReadDir(staged)
	if err != nil {
		return nil, nil, false
	}

	for _, e := range entries {
		if e.IsDir() {
			return nil, nil, false
		}

		label, ok := captureLabelOfFile(p.Name, e.Name())
		if !ok || expectedFiles[e.Name()] != label {
			return nil, nil, false
		}
	}

	data, err := os.ReadFile(r.summaryPath(p))
	if err != nil {
		return nil, nil, false
	}

	lines, err := parseSummary(data)
	if err != nil {
		return nil, nil, false
	}

	lineByLabel := map[string]summaryLine{}

	for _, l := range lines {
		label := summaryLabel(l)
		proof, ok := byLabel[label]

		if !ok || l.Name != p.Name || l.Samples != proof.Samples || l.UserAgent == "" {
			return nil, nil, false
		}

		if _, duplicate := lineByLabel[label]; duplicate {
			return nil, nil, false
		}

		if expectedFiles[l.File] != label {
			return nil, nil, false
		}

		lineByLabel[label] = l
	}

	if len(lineByLabel) != len(byLabel) {
		return nil, nil, false
	}

	out := make([]summaryLine, 0, len(byLabel))
	for _, c := range p.Captures {
		if l, ok := lineByLabel[c.label()]; ok {
			out = append(out, l)
		}
	}

	return byLabel, out, true
}

// matches reports whether proof is for samples and browser version.
func (p scenarioProof) matches(samples int, version string) bool {
	return p.Samples == samples && p.BrowserVersion == version
}

// captureLabelOfFile is the planned label of a capture file of profile.
func captureLabelOfFile(profile, file string) (string, bool) {
	sc, ok := capture.ScenarioOf(profile, file)
	if !ok {
		return "", false
	}

	if strings.Contains(strings.TrimPrefix(file, profile+"."), ".local-roots") {
		return sc + ".local-roots", true
	}

	return sc, true
}

// writeSummaryLines writes lines as the capture tool's summary format.
func writeSummaryLines(path string, lines []summaryLine) error {
	var buf bytes.Buffer

	for _, l := range lines {
		data, err := json.Marshal(l)
		if err != nil {
			return err
		}

		buf.Write(data)
		buf.WriteByte('\n')
	}

	return os.WriteFile(path, buf.Bytes(), 0o600)
}

// clientCertEntry reports whether a -scenarios entry (name:samples) is a
// client-certificate scenario.
func clientCertEntry(entry string) bool {
	name, _, _ := strings.Cut(entry, ":")
	sc, err := server.ScenarioByName(name)

	return err == nil && sc.ClientCert() != ""
}

// writeClientCertPolicy writes, as root in m's WSL distribution, the policy
// file with which browser (chrome, edge, brave) sends the client-certificate
// scenarios' identity unasked (clientcert.LinuxPolicy), creating the
// directories missing on its path, and returns what removes the file and
// those directories again, which logs a failure for removal by hand. A
// write that fails part way removes what it made before it returns.
func writeClientCertPolicy(ctx context.Context, m *machine, browser string) (func(), error) {
	file := clientcert.LinuxPolicyFiles[browser]
	policy := base64.StdEncoding.EncodeToString(clientcert.LinuxPolicy(server.ClientCertHosts()))

	var dirs []string
	for d := filepath.Dir(file); d != "/" && d != "."; d = filepath.Dir(d) {
		dirs = append([]string{shellQuote(d)}, dirs...)
	}

	// Prints each directory it creates; on a failure removes the file
	// and those directories, deepest first, and exits 1.
	write := `made=""; fail() { rm -f ` + shellQuote(file) + `; for d in $made; do rmdir "$d"; done; exit 1; }; ` +
		"for d in " + strings.Join(dirs, " ") + `; do [ -d "$d" ] && continue; mkdir "$d" || fail; made="$d $made"; echo "$d"; done; ` +
		"{ printf %s " + policy + " | base64 -d > " + shellQuote(file) + " && chmod 644 " + shellQuote(file) + "; } || fail"

	cmd := ssh(ctx, m.host, wslLine(m.wsl, "root", write))

	var stderr strings.Builder

	cmd.Stderr = &stderr

	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("writing %s as root in %s: %w: %s", file, m, err, strings.TrimSpace(stderr.String()))
	}

	steps := []string{
		"rm -f " + shellQuote(file),
	}
	for _, d := range slices.Backward(strings.Fields(string(out))) {
		steps = append(steps, "rmdir "+shellQuote(d))
	}

	remove := strings.Join(steps, "; ")

	return func() {
		if out, err := ssh(context.WithoutCancel(ctx), m.host, wslLine(m.wsl, "root", remove)).CombinedOutput(); err != nil {
			log.Printf("removing %s as root in %s: %v: %s; remove it by hand", file, m, err, out)
		}
	}, nil
}

func parseSummary(data []byte) ([]summaryLine, error) {
	var out []summaryLine

	sc := bufio.NewScanner(bytes.NewReader(data))

	for sc.Scan() {
		var l summaryLine
		if err := json.Unmarshal(sc.Bytes(), &l); err != nil {
			return nil, fmt.Errorf("capture summary: %w", err)
		}

		out = append(out, l)
	}

	return out, sc.Err()
}

// checkCaptures refuses a run whose captures do not all name p's profile
// with one user agent, that misses a planned scenario, during which the
// browser was updated, or whose iPhone captures came from safaridriver's
// automation window where it does not stand in for the phone's own Safari.
func (r *refreshRun) checkCaptures(ctx context.Context, p *plan) error {
	var problems []string

	agents := map[string][]string{}
	got := map[string]bool{}

	for _, l := range p.Measured {
		got[l.Scenario] = true
		agents[l.UserAgent] = append(agents[l.UserAgent], l.Scenario)

		if l.Name != p.Name {
			problems = append(problems, fmt.Sprintf("scenario %s was captured as %s, not %s", l.Scenario, l.Name, p.Name))
		}

		name := l.Scenario
		if name == "" {
			name = capture.DefaultScenario
		}

		if sc, err := server.ScenarioByName(name); l.Driver == string(browser.IOSSafaridriver) && err == nil && sc.AutomationDiffersOnIOS() != "" {
			problems = append(problems, fmt.Sprintf("scenario %s was captured through safaridriver: %s", l.Scenario, sc.AutomationDiffersOnIOS()))
		}
	}

	if len(agents) > 1 {
		for ua, scs := range agents {
			problems = append(problems, fmt.Sprintf("user agent %q in %s", ua, strings.Join(scs, ", ")))
		}

		problems = append(problems, "the captures disagree on the user agent: the browser changed during the run")
	}

	for _, c := range p.Captures {
		label := c.label()
		if c.Scenario == "page" {
			label = ""
		}

		if !got[label] && !got[c.label()] {
			problems = append(problems, "no capture of "+c.label())
		}
	}

	rep, err := runPreflight(ctx, r.machine(p))
	if err != nil {
		return &noRetryError{err}
	}

	drift := false

	if v := rep.installedVersion(p.tool()); v != p.Installed {
		drift = true

		problems = append(problems, fmt.Sprintf("%s is %s on %s now, %s when the run started: it updated during the run; capture again", p.Browser, v, r.machine(p), p.Installed))
	}

	if len(problems) > 0 {
		err := fmt.Errorf("captures in %s refused:\n  %s", r.stagedCaptures(p), strings.Join(problems, "\n  "))
		if drift {
			return &noRetryError{err}
		}

		return err
	}

	log.Printf("%s: %d captures staged in %s, all from %s", p.Target, len(p.Measured), r.stagedCaptures(p), p.Installed)

	return nil
}
