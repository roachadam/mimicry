package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
)

// realcheckCounts are the compare.md counts safe to put in commits.
type realcheckCounts struct {
	ComparedEndpoints int
	Fields            int
	Same              int
	Random            int
	Differ            int
	OneSideOnly       int
	ProtectedSites    int
}

// result is how a verification step went. Only typed facts (duration,
// failing test names matching safeIdentifier and realcheck counts) enter
// reports and PR text; raw errors and output stay in local logs.
type result struct {
	duration    time.Duration
	err         error
	failedTests []string
	// rerun are the e2e tests that failed, when nothing else did: verify
	// runs them again alone (rerunAlone).
	rerun []string
	// passedAlone are the tests of rerun once they passed.
	passedAlone []string
	// failedAlone are the tests and subtests that failed again alone.
	failedAlone []string
	// logFile is the staging log beside the target, never printed in commits.
	logFile string
	// command, output and summary are raw local detail for report-local.md,
	// never committed.
	command   string
	output    string
	summary   string
	realcheck realcheckCounts
}

// safeIdentifier matches the only test and rule names allowed in committed
// text.
var safeIdentifier = regexp.MustCompile(`^[A-Za-z0-9_./-]+$`)

func safeNames(names []string) []string {
	out := make([]string, 0, len(names))

	for _, n := range names {
		if safeIdentifier.MatchString(n) && !slices.Contains(out, n) {
			out = append(out, n)
		}
	}

	sort.Strings(out)

	return out
}

// runTests runs the tests that check p's profile against its captures
// (MIMICRY_PROFILES selects it): the e2e suite and the generators'
// regenerate tests here, the profiles package in the library, under
// caffeinate so a laptop does not sleep through them.
func (r *refreshRun) runTests(ctx context.Context, p *plan) *result {
	logFile := filepath.Join(r.Dir, p.Target, "tests.log")
	res := &result{
		command: "MIMICRY_PROFILES=" + p.Name + " go test -count=1 ./e2e/ ./cmd/hellogen/ ./cmd/h3gen/ ./cmd/kindsgen/ (harness), go test -count=1 ./profiles/ ./cmd/profilegen/ (library)",
		logFile: logFile,
		output:  logFile,
	}
	start := time.Now()

	log.Printf("%s: running the tests for %s (several minutes)", p.Target, p.Name)

	var (
		errs []string
		outs strings.Builder
	)

	for _, step := range []struct {
		dir  string
		args []string
	}{
		{".", []string{"test", "-count=1", "-timeout=30m", "./e2e/", "./cmd/hellogen/", "./cmd/h3gen/", "./cmd/kindsgen/"}},
		{"../..", []string{"test", "-count=1", "./profiles/", "./cmd/profilegen/"}},
	} {
		out, err := goTest(ctx, p, step.dir, logFile, step.args)
		if err != nil {
			pkgs := slices.DeleteFunc(slices.Clone(step.args[1:]), func(a string) bool {
				return strings.HasPrefix(a, "-")
			})

			errs = append(errs, fmt.Sprintf("%s: %v", strings.Join(pkgs, " "), err))

			res.failedTests = safeNames(append(res.failedTests, failedTestNames(string(out))...))

			res.summary += failures(string(out))

			// Raw output stays on the local terminal and in the staging log.
			log.Printf("%s: raw test output:\n%s", p.Target, out)

			outs.Write(out)
		}
	}

	res.failedTests = safeNames(res.failedTests)
	res.rerun = safeNames(failedE2E(outs.String()))
	res.duration = time.Since(start)

	if len(errs) > 0 {
		res.err = fmt.Errorf("%s", strings.Join(errs, "; "))

		log.Printf("%s: tests failed; see %s", p.Target, logFile)
	} else {
		log.Printf("%s: tests passed in %s", p.Target, res.duration.Round(time.Second))
	}

	return res
}

// failedTestNames returns every failed test name printed by go test.
func failedTestNames(out string) []string {
	matches := failedTest.FindAllStringSubmatch(out, -1)
	outNames := make([]string, 0, len(matches))

	for _, m := range matches {
		outNames = append(outNames, m[1])
	}

	return outNames
}

// goTestFn is goTest; tests replace it.
var goTestFn = goTest

// goTest runs go with args in dir for p's profile, under caffeinate where
// there is one, and appends its output to logFile.
func goTest(ctx context.Context, p *plan, dir, logFile string, args []string) ([]byte, error) {
	name := "go"
	if _, err := exec.LookPath("caffeinate"); err == nil {
		name, args = "caffeinate", append([]string{"-i", "go"}, args...)
	}

	cmd := exec.CommandContext(ctx, name, args...) //nolint:gosec // the tool's own commands

	cmd.Dir = dir

	cmd.Env = append(os.Environ(), "MIMICRY_PROFILES="+p.Name)

	out, err := cmd.CombinedOutput()

	appendFile(logFile, fmt.Sprintf("$ (in %s) %s %s\n%s\n", dir, name, strings.Join(args, " "), out))

	return out, err
}

var (
	failedTest    = regexp.MustCompile(`(?m)^--- FAIL: (\S+) \(`)
	failedSubtest = regexp.MustCompile(`(?m)^ *--- FAIL: (\S+) \(`)
	failedPackage = regexp.MustCompile(`(?m)^FAIL\t(\S+)`)
)

// failedE2E returns the top-level e2e tests that failed in the outputs of
// go test, or nil if anything else did too: another package, a panic, a
// timeout or a build, which running alone would not change.
func failedE2E(out string) []string {
	if strings.Contains(out, "\npanic: ") {
		return nil
	}

	for _, m := range failedPackage.FindAllStringSubmatch(out, -1) {
		if !strings.HasSuffix(m[1], "/e2e") {
			return nil
		}
	}

	var names []string

	for _, m := range failedTest.FindAllStringSubmatch(out, -1) {
		if !slices.Contains(names, m[1]) {
			names = append(names, m[1])
		}
	}

	return names
}

// rerunAlone runs the e2e tests that failed for p once more, with no other
// target's tests beside them: every target's suite runs at once, and the
// tests of timers and races fail when they compete for the CPU. A test
// that fails again keeps the failure; one that passes is named in the
// summary and the report, never passed over.
func (r *refreshRun) rerunAlone(ctx context.Context, p *plan, res *result) {
	args := []string{"test", "-count=1", "-timeout=30m", "-run", "^(" + strings.Join(res.rerun, "|") + ")$", "./e2e/"}

	log.Printf("%s: running %s again alone", p.Target, strings.Join(res.rerun, ", "))

	start := time.Now()

	out, err := goTestFn(ctx, p, ".", res.logFile, args)

	res.duration += time.Since(start)

	if err != nil {
		res.failedTests = safeNames(append(res.failedTests, failedTestNames(string(out))...))

		res.failedAlone = nil
		for _, m := range failedSubtest.FindAllStringSubmatch(string(out), -1) {
			res.failedAlone = append(res.failedAlone, m[1])
		}

		res.summary += "again, alone:\n" + failures(string(out))

		res.err = fmt.Errorf("%w; again alone: %w", res.err, err)

		log.Printf("%s: raw test output (again alone):\n%s", p.Target, out)

		return
	}

	res.err = nil
	res.passedAlone = safeNames(res.rerun)

	res.summary += "passed when run again alone: " + strings.Join(res.passedAlone, ", ") + "\n"

	log.Printf("%s: passed when run again alone: %s", p.Target, strings.Join(res.passedAlone, ", "))
}

func appendFile(path, s string) {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o600)
	if err != nil {
		return
	}

	_, _ = f.WriteString(s)
	_ = f.Close()
}

// failures keeps a go test output's FAIL lines and the lines before each.
func failures(out string) string {
	lines := strings.Split(out, "\n")

	var keep []string

	for i, l := range lines {
		if strings.Contains(l, "--- FAIL") || strings.HasPrefix(l, "FAIL") {
			keep = append(keep, lines[max(0, i-6):i+1]...)
		}
	}

	if len(keep) > 200 {
		keep = keep[:200]
	}

	return strings.Join(keep, "\n") + "\n"
}

// ipv4 matches what looks like an IPv4 address, kept out of local detail as
// the old report did: echo services see the machine's public address.
var ipv4 = regexp.MustCompile(`\b\d{1,3}\.\d{1,3}\.\d{1,3}\.\d{1,3}\b`)

// runRealcheck runs cmd/realcheck where p's browser runs: the browser and
// the new profile against the echo endpoints and the protected sites. It
// takes over that machine's screen for a few minutes. finish builds the
// binary once per GOOS and copies it once per machine before calling it.
func (r *refreshRun) runRealcheck(ctx context.Context, p *plan) *result {
	m := r.machine(p)
	local := filepath.Join(r.Dir, p.Target, "realcheck")
	out := local

	if m.host != "" {
		out = "realcheck-" + p.Target
	}

	res := &result{
		command: fmt.Sprintf("realcheck -browsers %s -profiles %s (on %s)", p.Browser, p.Name, m.role()),
		logFile: filepath.Join(r.Dir, p.Target, "realcheck.log"),
		output:  filepath.Join(local, "compare.md"),
	}
	start := time.Now()

	defer func() {
		res.duration = time.Since(start)
	}()

	log.Printf("%s: realcheck on %s (takes over its screen for a few minutes)", p.Target, m)

	runErr := m.stream(ctx, p.Target+" realcheck", res.logFile, m.bin("realcheck"),
		append([]string{"-browsers", p.Browser, "-profiles", p.Name, "-out", out}, m.appArgs()...)...)
	if err := m.fetch(context.WithoutCancel(ctx), out, local); err != nil {
		runErr = errors.Join(runErr, err)
	}

	res.err = runErr

	data, err := os.ReadFile(filepath.Join(local, "compare.md"))
	if err != nil {
		res.err = errors.Join(res.err, err)
		return res
	}

	res.realcheck = parseRealcheckCounts(string(data))

	summary, _, _ := strings.Cut(string(data), "# Protected sites")

	res.summary = ipv4.ReplaceAllString(summary, "<ip>")

	// Raw realcheck compare stays on the local terminal and in staging logs.
	log.Printf("%s: raw realcheck compare:\n%s", p.Target, summary)
	appendFile(res.logFile, summary)

	return res
}

// parseRealcheckCounts reads the counts from compare.md's echo and
// protected-site tables.
func parseRealcheckCounts(data string) realcheckCounts {
	var c realcheckCounts

	inSites := false

	for line := range strings.SplitSeq(data, "\n") {
		line = strings.TrimSpace(line)

		if strings.HasPrefix(line, "# Protected sites") {
			inSites = true
			continue
		}

		if !strings.HasPrefix(line, "|") || strings.HasPrefix(line, "|---") {
			continue
		}

		cells := strings.Split(strings.Trim(line, "|"), "|")

		if inSites {
			if len(cells) >= 2 && !strings.Contains(cells[0], "Site (vendor)") {
				c.ProtectedSites++
			}

			continue
		}

		if len(cells) != 8 || strings.Contains(cells[0], "Endpoint") {
			continue
		}

		var nums [5]int

		ok := true

		for i := range nums {
			v, err := strconv.Atoi(strings.TrimSpace(cells[3+i]))
			if err != nil {
				ok = false
				break
			}

			nums[i] = v
		}

		if !ok {
			continue
		}

		c.ComparedEndpoints++

		c.Fields += nums[0]
		c.Same += nums[1]
		c.Random += nums[2]
		c.Differ += nums[3]
		c.OneSideOnly += nums[4]
	}

	return c
}

// describeResult is a verification result built from typed facts only:
// duration, safe failing test names and realcheck counts. Raw errors and
// output are in the run's local logs.
func describeResult(title string, res *result) string {
	if res == nil {
		return title + " not run"
	}

	if title == "realcheck" {
		if res.err != nil {
			return fmt.Sprintf("realcheck failed (%s); output is in the run's local log", res.duration.Round(time.Second))
		}

		c := res.realcheck

		return fmt.Sprintf("realcheck ran (%s): %d endpoints compared, %d fields (%d same, %d random, %d differ, %d one side only), %d protected sites",
			res.duration.Round(time.Second), c.ComparedEndpoints, c.Fields, c.Same, c.Random, c.Differ, c.OneSideOnly, c.ProtectedSites)
	}

	if res.err != nil {
		text := fmt.Sprintf("%s failed (%s)", title, res.duration.Round(time.Second))
		if tests := safeNames(res.failedTests); len(tests) > 0 {
			text += "; failing tests: " + strings.Join(tests, ", ")
		}

		return text + "; output is in the run's local log"
	}

	text := fmt.Sprintf("%s passed (%s)", title, res.duration.Round(time.Second))
	if len(res.passedAlone) > 0 {
		text += "; passed when run alone: " + strings.Join(res.passedAlone, ", ")
	}

	return text
}
