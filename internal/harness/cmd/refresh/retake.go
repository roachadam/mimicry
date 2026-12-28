package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
)

// deriveFn derives one plan's profile; tests replace it.
var deriveFn = (*refreshRun).derive

// deriveAll derives every outcome whose capture completed, all at once. The
// scenarios a generator refuses a sample of are captured once more and their
// targets derived again, until none is refused that was not retaken yet: a
// refusal that comes back is a change, or a rule to correct, and stays.
func (r *refreshRun) deriveAll(ctx context.Context, outcomes []*outcome) error {
	pending := slices.DeleteFunc(slices.Clone(outcomes), func(o *outcome) bool { return o.capture })

	for {
		questioned := make([][]string, len(pending))
		errs := make([]error, len(pending))

		var wg sync.WaitGroup
		for i, o := range pending {
			wg.Go(func() {
				o.derived, errs[i] = deriveFn(r, ctx, o.p, o.rep)
				o.rep.derived = o.derived

				if errs[i] != nil {
					log.Printf("%s: %v", o.p.Target, errs[i])
				}
			})
		}

		wg.Wait()

		var again []*outcome

		for i, o := range pending {
			if errs[i] == nil {
				continue
			}

			refusal, ok := errors.AsType[*generatorRefusalError](errs[i])
			if ok && o.p.prepared && ctx.Err() == nil {
				questioned[i] = o.p.questioned(refusal.output)
			}

			switch {
			case len(questioned[i]) > 0:
				if err := r.setAside(o.p, questioned[i]); err != nil {
					return err
				}

				log.Printf("%s: capturing once more: %s", o.p.Target, strings.Join(questioned[i], " "))

				again = append(again, o)

			case ok:
				o.failGenerator(refusal.generator, errs[i])
			default:
				o.fail(failOther, errs[i])
			}
		}

		if len(again) == 0 {
			return nil
		}

		plans := make([]*plan, len(again))
		for i, o := range again {
			plans[i] = o.p
		}

		if err := r.captureAttempts(ctx, plans); err != nil {
			return err
		}

		pending = pending[:0]

		for _, o := range again {
			if o.p.CaptureErr != "" {
				o.capture = true
				o.fail(o.p.CaptureCategory, errors.New(o.p.CaptureErr))

				continue
			}

			pending = append(pending, o)
		}
	}
}

// questioned are the labels of p's captures that a generator's output names
// and that were not retaken yet, in p.Captures' order. A pin that no longer
// applies names its capture too, but another capture does not bring it back.
func (p *plan) questioned(output string) []string {
	named := regexp.MustCompile(`(?:^|[^A-Za-z0-9-])` + regexp.QuoteMeta(p.Name) + `\.([a-z0-9][a-z0-9.-]*)`)
	found := map[string]bool{}

	for line := range strings.Lines(output) {
		if strings.Contains(line, "which no longer appears") {
			continue
		}

		for _, m := range named.FindAllStringSubmatch(line, -1) {
			// The label, perhaps with a file's extension after it.
			label := ""

			for _, c := range p.Captures {
				if l := c.label(); len(l) > len(label) && (m[1] == l || strings.HasPrefix(m[1], l+".")) {
					label = l
				}
			}

			// The default scenario is named by its files alone, except
			// <name>.json, which is the profile's name too.
			if label == "" && m[1] != "json" {
				label, _ = captureLabelOfFile(p.Name, p.Name+"."+m[1])
			}

			found[label] = true
		}
	}

	var out []string

	for _, c := range p.Captures {
		if l := c.label(); found[l] && !slices.Contains(p.Retaken, l) {
			out = append(out, l)
		}
	}

	return out
}

// retakeFailed captures once more the scenarios that e2e tests failed on
// twice, the second time alone, then derives and installs those targets
// again and runs the same tests. A target whose second capture is refused
// keeps the profile and captures installed from the first, and its failures.
func (r *refreshRun) retakeFailed(ctx context.Context, outcomes []*outcome) {
	var (
		failed, again []*outcome
		plans         []*plan
		firsts        []firstCapture
	)

	for _, o := range outcomes {
		t := o.rep.tests
		if t == nil || t.err == nil || !o.p.prepared || ctx.Err() != nil {
			continue
		}

		labels := o.p.testedBy(t.failedAlone)
		if len(labels) == 0 {
			continue
		}

		first := firstCapture{labels: labels, completed: slices.Clone(o.p.Completed), measured: slices.Clone(o.p.Measured), finished: o.p.Finished}

		// Without it the new profile counts as another.
		first.profile, _ = os.ReadFile(o.derived)

		if err := r.setAside(o.p, labels); err != nil {
			o.fail(failOther, err)

			continue
		}

		firsts = append(firsts, first)

		log.Printf("%s: tests failed on them, capturing once more: %s", o.p.Target, strings.Join(labels, " "))

		failed = append(failed, o)
		again = append(again, &outcome{p: o.p, rep: &report{plan: o.p, run: r}})
		plans = append(plans, o.p)
	}

	if len(failed) == 0 {
		return
	}

	err := r.captureAttempts(ctx, plans)

	for _, a := range again {
		if a.p.CaptureErr != "" {
			a.capture = true
			a.fail(a.p.CaptureCategory, errors.New(a.p.CaptureErr))
		}
	}

	if err == nil {
		err = r.deriveAll(ctx, again)
	}

	var installed []*outcome
	if err == nil {
		installed, err = r.installAll(ctx, again)
	}

	for i, o := range failed {
		o.errs = append(o.errs, again[i].errs...)
		o.failures = append(o.failures, again[i].failures...)

		if err != nil {
			o.fail(failOther, err)
		}

		if !slices.Contains(installed, again[i]) {
			if err := r.restore(o.p, firsts[i]); err != nil {
				o.fail(failOther, err)
			}

			o.derived = filepath.Join(profilesDir, o.p.Name+".json")
			o.rep.derived = o.derived

			continue
		}

		// The new capture decides now, not running alone.
		r.rerunAlone(ctx, o.p, o.rep.tests)

		o.rep.tests.passedAlone = nil

		if now, err := os.ReadFile(o.derived); o.rep.realcheck != nil && o.rep.realcheck.err == nil && (err != nil || !bytes.Equal(now, firsts[i].profile)) {
			if o.rep.realcheck = r.runRealcheck(ctx, o.p); o.rep.realcheck.err != nil {
				o.failRealcheck(o.rep.realcheck.realcheck, fmt.Errorf("realcheck failed: %w", o.rep.realcheck.err))
			}
		}
	}
}

// firstCapture is a target before retakeFailed captured labels again.
type firstCapture struct {
	labels    []string
	completed []scenarioProof
	measured  []summaryLine
	finished  time.Time
	profile   []byte
}

// restore puts first's captures, set aside, back in p's staged ones, which
// the repository's installed ones are.
func (r *refreshRun) restore(p *plan, first firstCapture) error {
	staged, aside := r.stagedCaptures(p), filepath.Join(r.Dir, p.Target, "questioned")

	// A failed capture may have left out staged altogether.
	if err := os.MkdirAll(staged, 0o750); err != nil {
		return err
	}

	for _, label := range first.labels {
		second, err := scenarioFiles(staged, p.Name, label)
		if err != nil {
			return err
		}

		for _, f := range second {
			if err := os.Remove(filepath.Join(staged, f)); err != nil {
				return err
			}
		}

		files, err := scenarioFiles(aside, p.Name, label)
		if err != nil {
			return err
		}

		for _, f := range files {
			if err := copyFile(filepath.Join(aside, f), filepath.Join(staged, f)); err != nil {
				return err
			}
		}
	}

	r.update(func() {
		p.Completed, p.Finished = first.completed, first.finished
		p.CaptureErr, p.CaptureCategory, p.CaptureNoRetry = "", "", false
		p.Retaken = slices.DeleteFunc(p.Retaken, func(l string) bool { return slices.Contains(first.labels, l) })
	})

	return r.saveRecorded(p, first.measured)
}

// testScenarios are the scenarios of the e2e tests that replay one each,
// which their subtests do not name.
var testScenarios = map[string]string{
	"TestBodilessMatchesBrowser":      "bodiless",
	"TestCORSMatchesBrowser":          "cors",
	"TestConnectionsMatchBrowser":     "connections",
	"TestHTTP3DownloadMatchesBrowser": "h3-download",
	"TestHeadersOrderMatchesBrowser":  "headers-order",
	"TestURLsMatchBrowser":            "urls",
}

// testedBy are the labels of p's captures that failed e2e tests name as
// their subtest and that were not retaken yet, in p.Captures' order.
func (p *plan) testedBy(tests []string) []string {
	named := map[string]bool{}

	for _, t := range tests {
		if test, name, _ := strings.Cut(t, "/"); name == p.Name || strings.HasPrefix(name, p.Name+"/") {
			named[testScenarios[test]] = true
		}

		_, sub, ok := strings.Cut(t, "/"+p.Name+"/")
		if !ok {
			continue
		}

		for part := range strings.SplitSeq(sub, "/") {
			// "http1_sample_2", "h3-page.local-roots_sample_1_connection_1".
			part, _, _ = strings.Cut(part, "_sample_")
			part = strings.TrimSuffix(part, ".local-roots")
			named[part] = true

			// The proxy tests' subtests: "plain-auth-upfront" replays
			// proxy-plain-auth, "h1-auth" proxy-https-h1-auth.
			part = strings.TrimSuffix(part, "-upfront")

			switch {
			case strings.HasPrefix(t, "TestProxyMatchesBrowser/"):
				named["proxy-"+part] = true
			case strings.HasPrefix(t, "TestHTTPSProxyMatchesBrowser/") && part == "h2":
				named["proxy-https"] = true
			case strings.HasPrefix(t, "TestHTTPSProxyMatchesBrowser/"):
				named["proxy-https-"+part] = true
			}
		}
	}

	var out []string

	for _, c := range p.Captures {
		if named[c.Scenario] && !slices.Contains(p.Retaken, c.label()) {
			out = append(out, c.label())
		}
	}

	return out
}

// setAside moves the staged files of labels to the target's questioned
// directory, so that the next capture takes only those scenarios, and notes
// them as retaken. The target is incomplete from the start, so that -resume
// captures it if the run ends here.
func (r *refreshRun) setAside(p *plan, labels []string) error {
	dir := filepath.Join(r.Dir, p.Target, "questioned")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}

	r.update(func() { p.Finished = time.Time{} })

	if err := r.save(); err != nil {
		return err
	}

	staged := r.stagedCaptures(p)

	for _, label := range labels {
		files, err := scenarioFiles(staged, p.Name, label)
		if err != nil {
			return err
		}

		for _, f := range files {
			if err := os.Rename(filepath.Join(staged, f), filepath.Join(dir, f)); err != nil {
				return err
			}
		}
	}

	lines := slices.DeleteFunc(slices.Clone(p.Measured), func(l summaryLine) bool {
		return slices.Contains(labels, summaryLabel(l))
	})

	r.update(func() {
		p.Retaken = append(p.Retaken, labels...)
		p.Completed = slices.DeleteFunc(p.Completed, func(proof scenarioProof) bool {
			return slices.Contains(labels, proof.Label)
		})
	})

	return r.saveRecorded(p, lines)
}

// retakenText says which of o's scenarios are second captures, "" for none.
func retakenText(o *outcome) string {
	if len(o.p.Retaken) == 0 || !captureCompleted(o) {
		return ""
	}

	labels := make([]string, len(o.p.Retaken))
	for i, l := range o.p.Retaken {
		labels[i] = "`" + l + "`"
	}

	return fmt.Sprintf("  - Captured twice, because a generator refused a sample of the first capture or a test failed on it twice: %s. The first ones are in the run's staging directory (`questioned`).\n", strings.Join(labels, ", "))
}
