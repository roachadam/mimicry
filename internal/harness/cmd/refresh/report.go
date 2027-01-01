package main

import (
	"encoding/json"
	"fmt"
	"log"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/roachadam/mimicry/internal/harness/internal/capture"
	"github.com/roachadam/mimicry/internal/platform"
	"github.com/roachadam/mimicry/profile"
)

// report is internal/harness/reports/refresh-<name>-<date>.md for one plan,
// or report.md in its staging directory when nothing was installed.
type report struct {
	plan     *plan
	run      *refreshRun
	previous *profile.Spec
	// derived is the derived profile's path in staging.
	derived    string
	installed  bool
	deprecated []string
	tests      *result
	realcheck  *result
}

// write writes the report and returns its path.
func (rep *report) write() (string, error) {
	p := rep.plan

	var b strings.Builder

	date := time.Now().Format("2006-01-02")
	fmt.Fprintf(&b, "# Refresh of %s, %s\n\n", p.Name, date)

	how := "new profile, copied from " + p.Previous
	if p.InPlace {
		how = "refreshed in place"
	}

	mode := rep.run.Mode + " mode"

	switch stack := platform.Stack(p.Browser, p.Platform); {
	case stack != "":
		how += ", inheriting what it does not capture from " + stack + " " + p.Browser + "'s captures, whose network stack it shares (decision 0051)"

		mode = p.Platform + " set"

	case p.NewPlatform:
		how += ", the first " + p.Browser + " profile on " + p.Platform + " (nothing inherited)"

		if rep.run.Scenarios == "" {
			mode = "full set"
		}
	}

	runName := rep.run.Stamp
	if runName == "" {
		runName = "run"
	}

	fmt.Fprintf(&b, "%s %s on %s, %s: %s. Made by `go run ./cmd/refresh` (run `%s`).\n\n",
		p.Browser, p.Installed, rep.run.machine(p).role(), mode, how, runName)
	fmt.Fprintf(&b, "Full detail is in `report-local.md` in the run's staging directory `%s`.\n\n", runName)

	b.WriteString("## Captures\n\n")
	fmt.Fprintf(&b, "Every capture names %s, and the browser's version was %s before and after the run.\n\n", p.Name, p.Installed)

	b.WriteString("| Scenario | Samples | Measured | Estimated |\n|---|---|---|---|\n")

	measured := map[string]summaryLine{}

	var total float64

	for _, l := range p.Measured {
		sc := l.Scenario
		if sc == "" {
			sc = capture.DefaultScenario
		}

		measured[sc] = l

		total += l.Seconds
	}

	var estimated time.Duration
	for _, c := range p.Captures {
		m := "not captured"
		if l, ok := measured[c.label()]; ok {
			m = (time.Duration(l.Seconds) * time.Second).String()
		}

		estimated += c.Estimate

		fmt.Fprintf(&b, "| %s | %d | %s | %s |\n", c.label(), c.Samples, m, c.Estimate.Round(time.Second))
	}

	fmt.Fprintf(&b, "| total | | %s | %s |\n\n", (time.Duration(total) * time.Second).String(), estimated.Round(time.Second))

	if !p.Started.IsZero() && !p.Finished.IsZero() {
		fmt.Fprintf(&b, "Wall time of the capture run (launches, copies and checks included): %s.\n\n", p.Finished.Sub(p.Started).Round(time.Second))
	}

	b.WriteString("## Inherited scenarios\n\n")

	if len(p.CapturesFrom) == 0 {
		b.WriteString("None: the profile is checked against its own captures only.\n\n")
	} else {
		b.WriteString("Checked against these profiles' captures, version tokens rewritten (`capturesFrom`, decision 0035):\n\n")

		for _, sc := range slices.Sorted(maps.Keys(p.CapturesFrom)) {
			fmt.Fprintf(&b, "- %s: %s\n", sc, p.CapturesFrom[sc])
		}

		b.WriteString("\n")
	}

	b.WriteString("## Deprecation\n\n")

	switch {
	case !rep.installed:
		b.WriteString("Not installed; nothing deprecated.\n\n")
	case len(rep.deprecated) == 0:
		fmt.Fprintf(&b, "No %s profile on %s is older than the support window (%d); none deprecated.\n\n", p.Browser, p.Platform, supportWindow(p.Browser))
	}

	for _, name := range rep.deprecated {
		fmt.Fprintf(&b, "- %s marked `deprecated`: older than the %s support window (%d).\n", name, p.Browser, supportWindow(p.Browser))
	}

	if len(rep.deprecated) > 0 {
		b.WriteString("\n")
	}

	fmt.Fprintf(&b, "## Changes from %s\n\n", p.Previous)

	if err := rep.writeDiff(&b); err != nil {
		return "", err
	}

	b.WriteString("## Verification\n\n")

	for _, s := range []struct {
		title string
		res   *result
	}{
		{"Tests", rep.tests},
		{"realcheck", rep.realcheck},
	} {
		if s.res == nil {
			fmt.Fprintf(&b, "%s: not run.\n\n", s.title)

			continue
		}

		fmt.Fprintf(&b, "%s: %s.\n\n", s.title, describeResult(strings.ToLower(s.title), s.res))
	}

	b.WriteString("## To do by hand\n\n")
	b.WriteString("- Review the changes above; a hand-written section copied from the previous profile is unverified until the e2e tests pass against its inherited or new captures.\n")
	b.WriteString("- `profiles/evidence/`: add the profile's notes to `profiles.md` (its column, or whose column to read, with inherited rows marked as decision 0035 says), and an entry in `gaps.md` for any new gap pinned.\n")

	if !p.InPlace {
		b.WriteString("- Gap tables keyed by profile name (generators' `sampleGaps`, the e2e tests' gap maps) apply to inherited scenarios through `capturesFrom`; a scenario recaptured for this version needs its own entry if the oddity recurs.\n")
	}

	path := filepath.Join("reports", "refresh-"+p.Name+"-"+date+".md")
	if !rep.installed {
		path = filepath.Join(rep.run.Dir, p.Target, "report.md")
	}

	if err := os.WriteFile(path, []byte(b.String()), 0o600); err != nil {
		return "", err
	}

	detail := filepath.Join(rep.run.Dir, "report-local.md")

	if err := rep.writeLocalDetail(detail); err != nil {
		return "", err
	}

	return path, nil
}

// writeLocalDetail appends the full raw report detail to path in staging:
// commands, output paths, excerpts, driver columns and raw verification.
func (rep *report) writeLocalDetail(path string) error {
	p := rep.plan

	var b strings.Builder

	date := time.Now().Format("2006-01-02")
	fmt.Fprintf(&b, "# Refresh of %s, %s (local detail)\n\n", p.Name, date)
	fmt.Fprintf(&b, "Staging: `%s`; mode: %s; machine: %s.\n\n", rep.run.Dir, rep.run.Mode, rep.run.machine(p).role())

	b.WriteString("## Captures\n\n")
	fmt.Fprintf(&b, "Every capture names %s with one user agent, and the browser's version was %s before and after the run.\n\n", p.Name, p.Installed)

	if len(p.Measured) > 0 {
		fmt.Fprintf(&b, "User agent: `%s`\n\n", p.Measured[0].UserAgent)
	}

	drivers := slices.ContainsFunc(p.Measured, func(l summaryLine) bool {
		return l.Driver != ""
	})

	if drivers {
		b.WriteString("| Scenario | Samples | Driver | Measured | Estimated |\n|---|---|---|---|---|\n")
	} else {
		b.WriteString("| Scenario | Samples | Measured | Estimated |\n|---|---|---|---|\n")
	}

	measured := map[string]summaryLine{}

	var total float64

	for _, l := range p.Measured {
		sc := l.Scenario
		if sc == "" {
			sc = capture.DefaultScenario
		}

		measured[sc] = l

		total += l.Seconds
	}

	var estimated time.Duration
	for _, c := range p.Captures {
		m, driver := "not captured", ""
		if l, ok := measured[c.label()]; ok {
			m, driver = (time.Duration(l.Seconds) * time.Second).String(), l.Driver
		}

		estimated += c.Estimate

		if drivers {
			fmt.Fprintf(&b, "| %s | %d | %s | %s | %s |\n", c.label(), c.Samples, driver, m, c.Estimate.Round(time.Second))
		} else {
			fmt.Fprintf(&b, "| %s | %d | %s | %s |\n", c.label(), c.Samples, m, c.Estimate.Round(time.Second))
		}
	}

	if drivers {
		fmt.Fprintf(&b, "| total | | | %s | %s |\n\n", (time.Duration(total) * time.Second).String(), estimated.Round(time.Second))
	} else {
		fmt.Fprintf(&b, "| total | | %s | %s |\n\n", (time.Duration(total) * time.Second).String(), estimated.Round(time.Second))
	}

	if !p.Started.IsZero() && !p.Finished.IsZero() {
		fmt.Fprintf(&b, "Wall time of the capture run: %s.\n\n", p.Finished.Sub(p.Started).Round(time.Second))
	}

	b.WriteString("## Inherited scenarios\n\n")

	if len(p.CapturesFrom) == 0 {
		b.WriteString("None: the profile is checked against its own captures only.\n\n")
	} else {
		for _, sc := range slices.Sorted(maps.Keys(p.CapturesFrom)) {
			fmt.Fprintf(&b, "- %s: %s\n", sc, p.CapturesFrom[sc])
		}

		b.WriteString("\n")
	}

	fmt.Fprintf(&b, "## Changes from %s\n\n", p.Previous)

	if rep.derived != "" {
		if err := rep.writeDiff(&b); err != nil {
			// The error names local paths, and this report is committed.
			log.Printf("%s: no profile diff: %v", p.Name, err)
			b.WriteString("Diff not obtained.\n\n")
		}
	}

	b.WriteString("## Verification\n\n")

	for _, s := range []struct {
		title string
		res   *result
	}{
		{"Tests", rep.tests},
		{"realcheck", rep.realcheck},
	} {
		if s.res == nil {
			fmt.Fprintf(&b, "%s: not run.\n\n", s.title)

			continue
		}

		status := "passed"
		if s.res.err != nil {
			status = "failed: " + s.res.err.Error()
		}

		if s.title == "realcheck" && s.res.err == nil {
			status = "ran"
		}

		fmt.Fprintf(&b, "%s (`%s`, %s): %s. Output: `%s`.\n\n", s.title, s.res.command, s.res.duration.Round(time.Second), status, s.res.output)

		if strings.TrimSpace(s.res.summary) != "" {
			fmt.Fprintf(&b, "```\n%s\n```\n\n", strings.TrimSpace(s.res.summary))
		}
	}

	b.WriteString("## To do by hand\n\n")
	b.WriteString("- Review the changes above; a hand-written section copied from the previous profile is unverified until the e2e tests pass against its inherited or new captures.\n")
	b.WriteString("- `profiles/evidence/`: add the profile's notes to `profiles.md`, and an entry in `gaps.md` for any new gap pinned.\n")

	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}

	defer func() {
		_ = f.Close()
	}()

	if info, err := f.Stat(); err == nil && info.Size() > 0 {
		if _, err := f.WriteString("\n\n---\n\n"); err != nil {
			return err
		}
	}

	_, err = f.WriteString(b.String())

	return err
}

// writeDiff lists every value of the new profile that differs from the
// previous one with the previous one's version tokens rewritten to the new
// version (capture.NewRewriter), by where it comes from.
func (rep *report) writeDiff(b *strings.Builder) error {
	data, err := os.ReadFile(rep.derived)
	if err != nil {
		return err
	}

	cur, err := profile.Decode(data)
	if err != nil {
		return err
	}

	return writeProfileDiff(b, rep.previous, cur, data)
}

// writeProfileDiff lists every value of cur, decoded from data, that
// differs from previous with previous's version tokens rewritten to cur's
// version, by where it comes from.
func writeProfileDiff(b *strings.Builder, previous, cur *profile.Spec, data []byte) error {
	prevData, err := profile.Encode(previous)
	if err != nil {
		return err
	}

	var prevTree, curTree any
	if err := json.Unmarshal(prevData, &prevTree); err != nil {
		return err
	}

	if err := json.Unmarshal(data, &curTree); err != nil {
		return err
	}

	rw := capture.NewRewriter(previous, cur)

	b.WriteString("Version strings and the navigation's accept-encoding, rewritten in the previous profile before comparing (`capture.NewRewriter`):\n\n")

	for _, name := range []string{"user-agent", "sec-ch-ua", "accept-encoding"} {
		if old, now := navigationValue(previous, name), navigationValue(cur, name); old != "" || now != "" {
			fmt.Fprintf(b, "- %s: `%s` → `%s`\n", name, old, now)
		}
	}

	b.WriteString("\nLists the browser shuffles on every connection (the QUIC transport parameters, their shuffled versions) are compared as sets.\n\n")

	prevTree = rewriteStrings(prevTree, rw.Value)
	// One sample's order of what the browser shuffles is no change.
	sortShuffled(prevTree)
	sortShuffled(curTree)

	var diffs []difference
	diffTrees("", prevTree, curTree, &diffs)

	groups := map[string][]difference{}
	for _, d := range diffs {
		groups[sectionOf(d.path)] = append(groups[sectionOf(d.path)], d)
	}

	for _, section := range sections {
		ds := groups[section.name]
		fmt.Fprintf(b, "### %s\n\n", section.title)

		if len(ds) == 0 {
			b.WriteString("No change.\n\n")

			continue
		}

		for _, d := range ds {
			fmt.Fprintf(b, "- `%s`: %s → %s\n", d.path, d.old, d.cur)
		}

		b.WriteString("\n")
	}

	return nil
}

// navigationValue is p's navigation's value of the header name, "" if it
// sends none.
func navigationValue(p *profile.Spec, name string) string {
	for _, h := range p.Headers {
		if strings.EqualFold(h.Name, name) {
			return h.Value
		}
	}

	return ""
}

// sortShuffled sorts, in a decoded profile, the lists the browser sends in
// a new order on every connection, of which a profile holds one: the QUIC
// transport parameters when quic.transportParameterOrder is "shuffled",
// and a parameter's versions with shuffleVersions.
func sortShuffled(tree any) {
	root, _ := tree.(map[string]any)
	quic, _ := root["quic"].(map[string]any)
	params, _ := quic["transportParameters"].([]any)

	if quic["transportParameterOrder"] != "shuffled" {
		return
	}

	for _, p := range params {
		if m, ok := p.(map[string]any); ok && m["shuffleVersions"] == true {
			if vs, ok := m["versions"].([]any); ok {
				slices.SortFunc(vs, func(a, b any) int {
					return strings.Compare(compact(a), compact(b))
				})
			}
		}
	}

	slices.SortFunc(params, func(a, b any) int {
		return strings.Compare(compact(a), compact(b))
	})
}

// sections are where the values of a profile come from.
var sections = []struct {
	name  string
	title string
}{
	{"identity", "Name, version, inheritance"},
	{"captured", "From the new captures (cmd/refresh: tls base, http2 preface, headers, http1.headers)"},
	{"generated", "Generated (hellogen: the hello's shape, tls.websocketH1, tls.quic, tls.helloRetry, tls.x25519Reuse, tls.trailingDotSni, tls.clientAuth, http2.openingRecords, http2.goawayReply, http1.uploadRecords; h3gen: quic, http3; kindsgen: kinds, context, variants, emptyBody, clientHints, urls, http3 headers and priorities)"},
	{"hand", "Hand-written, copied from the previous profile"},
}

// capturedHTTP2 are the http2 fields cmd/refresh takes from the capture.
var capturedHTTP2 = []string{"settings", "windowUpdate", "priorities", "headersPriority", "pseudoHeaderOrder", "firstStreamId", "streamWindowUpdate"}

// sectionOf names the section of a JSON path ("tls.cipherSuites[2]").
func sectionOf(path string) string {
	top, rest, _ := strings.Cut(path, ".")

	top, _, _ = strings.Cut(top, "[")

	second, _, _ := strings.Cut(rest, ".")

	second, _, _ = strings.Cut(second, "[")

	switch top {
	case "name", "version", "browser", "platform", "deprecated", "capturesFrom":
		return "identity"
	case "kinds", "context", "variants", "quic", "http3", "emptyBody", "clientHints", "urls":
		return "generated"
	case "headers":
		return "captured"
	case "http1":
		switch second {
		case "headers":
			return "captured"
		case "uploadRecords":
			return "generated"
		}

	case "http2":
		switch {
		case slices.Contains(capturedHTTP2, second):
			return "captured"
		case second == "openingRecords", second == "goawayReply":
			return "generated"
		}

	case "tls":
		switch second {
		case "websocketH1", "quic", "helloRetry", "x25519Reuse", "trailingDotSni", "clientAuth":
			return "generated"
		case "resumption":
			if strings.HasPrefix(rest, "resumption.echPayloadLengths") {
				return "generated"
			}

		default:
			if strings.Contains(rest, "keyShareLengths") || strings.Contains(rest, ".ech") {
				return "generated"
			}

			return "captured"
		}
	}

	return "hand"
}

type difference struct {
	path     string
	old, cur string
}

// diffTrees appends where a and b, decoded JSON, differ: objects key by
// key, arrays of the same length element by element, anything else whole.
func diffTrees(path string, a, b any, out *[]difference) {
	switch av := a.(type) {
	case map[string]any:
		if bv, ok := b.(map[string]any); ok {
			keys := slices.Sorted(maps.Keys(av))
			for k := range bv {
				if _, ok := av[k]; !ok {
					keys = append(keys, k)
				}
			}

			slices.Sort(keys)

			for _, k := range keys {
				child := k
				if path != "" {
					child = path + "." + k
				}

				diffTrees(child, av[k], bv[k], out)
			}

			return
		}

	case []any:
		if bv, ok := b.([]any); ok && len(av) == len(bv) {
			for i := range av {
				diffTrees(path+"["+strconv.Itoa(i)+"]", av[i], bv[i], out)
			}

			return
		}
	}

	ja, jb := compact(a), compact(b)
	if ja != jb {
		*out = append(*out, difference{
			path: path,
			old:  ja,
			cur:  jb,
		})
	}
}

// compact is v as short JSON for the report.
func compact(v any) string {
	if v == nil {
		return "(none)"
	}

	data, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprint(v)
	}

	s := string(data)
	if len(s) > 300 {
		s = s[:300] + "…"
	}

	return "`" + strings.ReplaceAll(s, "`", "'") + "`"
}

// rewriteStrings applies f to every string in a decoded JSON tree.
func rewriteStrings(v any, f func(string) string) any {
	switch t := v.(type) {
	case string:
		return f(t)
	case map[string]any:
		for k, x := range t {
			t[k] = rewriteStrings(x, f)
		}

	case []any:
		for i, x := range t {
			t[i] = rewriteStrings(x, f)
		}
	}

	return v
}
