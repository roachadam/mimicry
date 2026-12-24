package capture

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/roachadam/mimicry/internal/harness/internal/h2trace"
	"github.com/roachadam/mimicry/profile"
)

// OpeningRecords is how p's browser cuts a new HTTP/2 connection's opening
// into TLS records (profile http2.openingRecords), from every connection
// in p's captures in dir, and its own testing-build captures, whose
// records were kept and whose first request was waiting as it opened
// (h2trace.Opening): they must all agree. Connections the browser opened
// ahead of their request are left out: mimicry never does; so is an
// iPhone's late navigation (lateNavigation). Nil when no connection measured it.
func OpeningRecords(dir string, p *profile.Spec) ([][]string, error) {
	var (
		traces []*h2trace.Trace
		at     []string
		// handed is whether the connection is the first of a sample on an
		// iPhone, which carries the navigation devicectl handed the browser.
		handed []bool
		// navigations counts them, late those left out (lateNavigation).
		navigations, late int
	)

	files, err := Files(dir, p, ".h2trace.json")
	if err != nil {
		return nil, err
	}

	for _, f := range files {
		loaded, err := h2trace.Load(f.Path)
		if err != nil {
			return nil, err
		}

		for i, tr := range loaded {
			traces = append(traces, tr)
			at = append(at, fmt.Sprintf("%s: sample %d", filepath.Base(f.Path), i+1))
			handed = append(handed, tr.Driver != "")
		}
	}

	pages, err := Files(dir, p, ".pagetrace.json.gz")
	if err != nil {
		return nil, err
	}

	// Testing-build captures count here alone, inherited as their
	// scenario is.
	testing, err := testingPages(dir, p)
	if err != nil {
		return nil, err
	}

	pages = append(pages, testing...)

	for _, f := range pages {
		loaded, err := LoadPages(f.Path)
		if err != nil {
			return nil, err
		}

		for i, page := range loaded {
			for j, tr := range page.H2 {
				traces = append(traces, tr)
				at = append(at, fmt.Sprintf("%s: sample %d, HTTP/2 connection %d", filepath.Base(f.Path), i+1, j+1))
				handed = append(handed, j == 0 && page.Driver != "")
			}
		}
	}

	var (
		want   [][]string
		wantAt string
	)

	for i, tr := range traces {
		got, ready, err := h2trace.Opening(tr)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", at[i], err)
		}

		if handed[i] {
			navigations++

			if ready && lateNavigation(got) {
				late++

				continue
			}
		}

		if !ready {
			continue
		}

		if want == nil {
			want, wantAt = got, at[i]

			continue
		}

		if !slices.EqualFunc(got, want, slices.Equal) {
			return nil, fmt.Errorf("%s: opening records %v, %s's %v", at[i], got, wantAt, want)
		}
	}

	if late > navigations/8 {
		return nil, fmt.Errorf("the first request went in a record of its own on %d of the %d connections devicectl opened, more than chance (6%% at most so far): the browser may cut the opening otherwise now", late, navigations)
	}

	return want, nil
}

// lateNavigation reports whether the first request went in a record of its
// own after the opening. On an iPhone that is the navigation devicectl hands
// the browser when it is ready only just after the opening was written, in
// the preface's millisecond (in other samples 1 to 101 ms later), which the
// trace's timing cannot tell from a waiting one. A waiting request goes with
// the opening, as every connection the page itself opens shows.
func lateNavigation(records [][]string) bool {
	return len(records) == 2 && slices.Equal(records[1], []string{"HEADERS"})
}

// testingPages lists the testing-build page captures in dir p is checked
// against: its own for the scenarios it does not inherit, its sources'
// for those it does.
func testingPages(dir string, p *profile.Spec) ([]File, error) {
	const suffix = forTesting + ".pagetrace.json.gz"

	names := []string{p.Name}
	for _, from := range p.CapturesFrom {
		if !slices.Contains(names, from) {
			names = append(names, from)
		}
	}

	var out []File

	for _, name := range names {
		matches, err := filepath.Glob(filepath.Join(dir, name+".*"+suffix))
		if err != nil {
			return nil, err
		}

		for _, path := range matches {
			sc := strings.TrimSuffix(strings.TrimPrefix(filepath.Base(path), name+"."), suffix)
			if Source(p, sc) == name {
				out = append(out, File{
					Path:     path,
					Scenario: sc,
					Source:   name,
				})
			}
		}
	}

	return out, nil
}
