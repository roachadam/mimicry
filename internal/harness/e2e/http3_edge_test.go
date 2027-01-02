package e2e

import (
	"context"
	"errors"
	"io"
	"maps"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/roachadam/mimicry"
	"github.com/roachadam/mimicry/internal/harness/internal/capture"
	"github.com/roachadam/mimicry/internal/harness/internal/server"
	"github.com/roachadam/mimicry/profile"
)

// h3PageHost is the h3 pages' own host (the server's h3Host), where / is.
const h3PageHost = "www.h3-a.test"

// Every request of the h3-blackhole, h3-broken, h3-vn, h3-v2 (where python3
// has aioquic), h3-early, h3-too-early, h3-streams-blocked and
// h3-resume-table pages through mimicry on the browser's schedule, against
// every sample:
//
//   - per request: its connections in order, its delay, and on a 0-RTT
//     connection how each stream went (earlyStream);
//   - per QUIC attempt: resumption, versions, the server's answer, how it
//     ended, path moves (checkPathMoves), give-up datagrams, its trigger,
//     and its QPACK encoder stream's capacity instructions and the packet
//     type they began in (encoderShape);
//   - per host: the STREAMS_BLOCKED frames sent there, those sent alone
//     and their limits, and those sent with a stream, their limits and
//     place (compareStreamsBlockedWith); on h3-streams-blocked, each
//     burst's waits sorted (compareBurstWaits);
//   - per profile with quic.ack.afterRtt, over all its pages: the lone
//     packets acknowledged at once after a quiet spell (afterRTTRecord);
//   - per TCP connection: its trigger, its race against the QUIC attempt,
//     the GOAWAY sent, how many were declined.
//
// Times lie within the samples' range widened by edgeSlack, plus this
// process's stalls (compareTimes); a page whose race between QUIC and TCP
// the stalls decided (raceStall) runs again, up to edgeRuns times in all,
// as such a run compares nothing of mimicry's. Known differences are in
// h3EdgeGaps and h3ExtendedGapRules. Each page runs with
// Config.BrowserQUICFallback and Config.BrowserDialDelay ("browser"),
// where that is all that differs, and the pages h3EdgeFast picks run again
// with the fast default ("fast"), whose differences besides are exactly
// h3EdgeFastGaps: requests that stop waiting on a QUIC attempt the server
// has not answered, and the TCP connections they open (a healthy page has
// none), and dials that start at once (checkDialDelays). Subtests decode
// their captures one at a time, then run in parallel; the slowest page,
// h3-broken, takes about 75 s.
func TestHTTP3EdgeMatchesBrowser(t *testing.T) {
	dials := &dialRecord{}
	lone := &afterRTTRecord{}
	// planned is how many pages each profile runs, finished how many ran or
	// were skipped.
	planned := map[string]int{}

	var finishedMu sync.Mutex

	finished := map[string]int{}
	t.Cleanup(func() {
		dials.compare(t, func(name string) bool {
			return finished[name] == planned[name]
		})
		lone.compare(t, planned)
	})

	for _, name := range testProfiles(t) {
		p, err := loadProfile(name)
		if err != nil {
			t.Fatal(err)
		}

		if p.HTTP3 == nil || p.QUIC == nil {
			t.Fatalf("%s: the profile has no http3 or quic section", name)
		}

		checkFastGapsRun(t, p)

		if twin := chromeTwin(t, p); twin != "" {
			t.Logf("%s: not run: its HTTP/3 rules are %s's, which runs (%s=1 runs both)", name, twin, repeatsEnv)

			continue
		}

		for _, sc := range h3EdgeScenarios {
			modes := []bool{false}
			if h3EdgeFast(sc, p) {
				modes = append(modes, true)
			}

			for _, fast := range modes {
				planned[name]++

				mode := "browser"
				if fast {
					mode = "fast"
				}

				t.Run(name+"/"+sc.Name+"/"+mode, func(t *testing.T) {
					defer func() {
						finishedMu.Lock()

						finished[name]++
						finishedMu.Unlock()
					}()

					// The browser's captures are decoded before t.Parallel,
					// so before any page runs. Decoding is a page's heaviest
					// CPU work. Done beside a running page, it starves that
					// page's goroutines, which the stall watcher sees only in
					// part (stallWatch): the pages with the smallest captures
					// (h3-vn, h3-blackhole) started first and made their
					// first QUIC dial 30–110 ms after its trigger while the
					// others decoded, where mimicry takes 3–5 ms.
					want := h3Captures(t, p, sc)

					t.Parallel()

					if sc.NeedsAioquic() {
						if err := server.AioquicAvailable(t.Context()); err != nil {
							t.Skipf("%s needs aioquic: %v", sc.Name, err)
						}
					}

					skip, unused := edgeGapsFor(t, capture.Source(p, sc.Name)+"/"+sc.Name, fast)
					config := func(cfg *mimicry.Config) {
						cfg.BrowserQUICFallback = !fast
						cfg.BrowserDialDelay = !fast
					}

					got := runH3Schedule(t, p, sc, want[0], skip, config)
					// A race this process's stalls decided measured the
					// stall: the page runs again, and the last run is
					// compared whatever happened in it.
					for run := 1; run < edgeRuns; run++ {
						why, again := raceStall(p, got)
						if !again {
							why, again = missedEarly(got, want)
						}

						if !again {
							break
						}

						t.Logf("run %d: this machine's timing decided %s; running the page again", run, why)

						got = runH3Schedule(t, p, sc, want[0], skip, config)
					}

					compareEdge(t, p, got, want, skip)
					lone.add(name, p, got)
					dials.add(name, p, !fast, checkDialDelays(t, p, got, !fast))

					if sc == server.H3StreamsBlocked {
						compareBurstWaits(t, got, want, skip)
						compareStreamsBlockedWith(t, got, want, skip)
					}

					unused()
				})
			}
		}
	}
}

// h3EdgeFast reports whether TestHTTP3EdgeMatchesBrowser runs sc for p in
// fast mode too. The engine differs between the modes in three places only:
// a QUIC attempt that fails before the race delay (Engine.await), a
// resumed connection whose server has not answered after the race delay
// (earlyUntil, which Safari gets in both modes) and the dial delay
// (dialDelay, only for a profile with http3.discovery dialDelayMs or
// resumedDialDelayMs). So fast mode runs:
//   - h3-broken and h3-vn, for every profile: their attempts fail (a closed
//     server, Version Negotiation) or go unanswered, where the fast default
//     differs (h3EdgeFastGaps; checkFastGapsRun holds each listed gap on a
//     page that runs fast);
//   - h3-early and h3-too-early, for a profile with a dial delay, and
//     h3-blackhole for one with a fresh dial delay (dialDelayMs: Safari):
//     their dials feed dialRecord.compare, the only end-to-end check that
//     BrowserDialDelay is off by default. Safari's fresh dials need
//     blackhole's two to reach minDials in fast mode (broken 3, vn 1,
//     early 1, too-early 1); firefox-159-linux has dialDelayMs too but
//     makes only 2 fresh dials on all the pages, so it runs blackhole fast
//     for no comparison.
//
// Every other page (v2, resume-table, streams-blocked, early and too-early
// without a dial delay, blackhole without a fresh one) answers within the
// race delay over loopback or never fails an attempt early (blackhole's
// attempts are fresh and go unanswered for seconds), so fast mode runs the
// same code as the browser's there: no fast gap was ever listed on one,
// and TestHTTP3MatchesBrowser and TestHTTP3DownloadMatchesBrowser check the
// default on healthy pages.
func h3EdgeFast(sc *server.Scenario, p *profile.Spec) bool {
	switch sc {
	case server.H3Broken, server.H3VN:
		return true
	case server.H3Early, server.H3TooEarly:
		d := p.HTTP3.Discovery

		return len(d.DialDelayMillis) > 0 || len(d.ResumedDialDelayMillis) > 0

	case server.H3Blackhole:
		return len(p.HTTP3.Discovery.DialDelayMillis) > 0

	default:
		return false
	}
}

// checkFastGapsRun fails for each h3EdgeFastGaps entry of p's pages
// (keyed by their captures' source, as edgeGapsFor) that does not run in
// fast mode (h3EdgeFast), where unused would never look for it.
func checkFastGapsRun(t *testing.T, p *profile.Spec) {
	t.Helper()

	for _, sc := range h3EdgeScenarios {
		if h3EdgeFast(sc, p) {
			continue
		}

		prefix := capture.Source(p, sc.Name) + "/" + sc.Name + " "
		for k := range h3EdgeFastGaps {
			if strings.HasPrefix(k, prefix) {
				t.Errorf("listed fast gap %q is on a page that does not run in fast mode (h3EdgeFast)", k)
			}
		}
	}
}

// h3EdgeScenarios are the scenarios TestHTTP3EdgeMatchesBrowser replays,
// each in the browser's mode, and those h3EdgeFast picks in the fast one.
var h3EdgeScenarios = []*server.Scenario{server.H3Blackhole, server.H3Broken, server.H3VN, server.H3V2, server.H3Early, server.H3TooEarly, server.H3ResumeTable, server.H3StreamsBlocked}

// edgeRuns bounds how often TestHTTP3EdgeMatchesBrowser runs a page whose
// race the process's stalls decided; the last run is compared as it is.
const edgeRuns = 3

// braveLinuxBrokenVaries are the h3-broken features Brave's macOS and
// Windows gaps cover that Brave on Linux's samples disagree on (its sample
// 1 opened a second TCP connection to www.h3-b.test 9.2 s in: h3gen's
// sampleGaps, hold), so they are logged, not compared, and pinned for
// the other two only; and one that this process's timing decides on
// Linux's samples (h3ExtendedGapRules).
var braveLinuxBrokenVaries = map[string]bool{
	"edge request /h3/silence.so sent":                       true,
	"edge QUIC www.h3-b.test #2 Initial packet number steps": true,
	"edge QUIC www.h3-b.test #3 trigger":                     true,
	"edge QUIC www.h3-b.test #3 after its trigger ms":        true,
	"edge TCP www.h3-b.test #2 after QUIC #3 ms":             true,
}

// runH3Schedule walks sc's page through mimicry as p, its Config changed
// by config: the navigation to /, each step after its pause (NoWait steps
// on time beside the others), then fetch('/done') where browser did.
// Unanswered requests are cancelled; an ErrNotMeasured step fails unless
// skip pins it.
func runH3Schedule(t *testing.T, p *profile.Spec, sc *server.Scenario, browser *capture.Page, skip func(string) bool, config func(*mimicry.Config)) *capture.Page {
	t.Helper()
	// Its times from a request on are net of the process's stalls.
	stalls.watch()

	s := startPageWith(t, p, sc, config)
	if s.quicReady != nil {
		// The browser's page loads long after aioquic is up; a datagram
		// sent earlier would be recorded when aioquic starts reading.
		select {
		case <-s.quicReady:
		case <-time.After(30 * time.Second):
			t.Fatal("aioquic did not start")
		}
	}

	page, err := url.Parse(s.url(h3PageHost, "/"))
	if err != nil {
		t.Fatal(err)
	}

	start := time.Now()

	s.send(http.MethodGet, page.String(), mimicry.Request{}, nil, "")

	ctx, cancel := context.WithCancel(t.Context())

	defer cancel()

	steps := h3Steps(t, sc)
	select {
	case <-time.After(scriptStart(browser, steps[0])):
	case <-t.Context().Done():
		t.Fatal(t.Context().Err())
	}

	// Firefox's QUIC connection, started on /'s Alt-Svc, was up long
	// before the script's first request (h3-resume-table: 56–142 ms).
	if edgeSentOnH3(browser, steps[0].Path()) {
		awaitH3(s, steps[0], page)
	}

	// from is the page the step is made from, read when it is issued: a
	// navigation step replaces page while earlier steps are still sending.
	send := func(st server.H3Step, from *url.URL, target string) error {
		err := sendScheduled(ctx, s, st, from, target)
		switch {
		case errors.Is(err, mimicry.ErrNotMeasured) && skip("edge request "+st.Path()+" not measured"):
			return nil
		case err != nil && ctx.Err() == nil && skip("edge request "+st.Path()+" failed"):
			t.Logf("%s: %v (a known gap)", st.Label, err)

			return nil
		}

		return err
	}

	var wg sync.WaitGroup

	for _, st := range steps {
		select {
		case <-time.After(time.Duration(st.PauseMillis) * time.Millisecond):
		case <-t.Context().Done():
			t.Fatal(t.Context().Err())
		}

		target := s.url(st.Host, st.Path())
		if st.NoWait {
			target += "?t=" + strconv.FormatInt(time.Since(start).Milliseconds(), 10)
		}

		if st.Kind == "navigate" {
			// It ends the page's steps; the page it loads asks for /done.
			if err := send(st, page, target); err != nil {
				t.Fatalf("%s: %v", st.Label, err)
			}

			if page, err = url.Parse(target); err != nil {
				t.Fatal(err)
			}

			break
		}

		if !st.NoWait {
			if err := send(st, page, target); err != nil {
				t.Fatalf("%s: %v", st.Label, err)
			}

			continue
		}

		from := page
		wg.Go(func() {
			if err := send(st, from, target); err != nil && ctx.Err() == nil {
				t.Errorf("%s: %v", st.Label, err)
			}
		})
	}

	time.Sleep(h3ScriptTurn)

	done := doneHost(browser)
	s.send(http.MethodGet, s.url(done, "/done"), mimicry.Request{
		Kind:   mimicry.Fetch,
		From:   page,
		NoCORS: done != h3PageHost,
	}, nil, "")

	for {
		select {
		case c := <-s.captures:
			if c.Finished && c.Page != nil {
				cancel()
				wg.Wait()

				return c.Page
			}

		case <-time.After(10 * time.Second):
			t.Fatal("no page capture")
		}
	}
}

// edgeSentOnH3 reports whether the browser's page first sent its request
// for path over HTTP/3.
func edgeSentOnH3(browser *capture.Page, path string) bool {
	for _, r := range viewEdge(browser).requests {
		if r.label == path {
			return len(r.sent) > 0 && strings.HasPrefix(r.sent[0], "h3 ")
		}
	}

	return false
}

// scriptStart is how long after its request for / arrived the browser's
// page started its script (parse and script start, which mimicry has
// none of): when first, a NoWait step, was made, less its pause. A QUIC
// attempt / started (Firefox's, on its Alt-Svc) then starts before the
// page's first request, as the browser's did.
func scriptStart(browser *capture.Page, first server.H3Step) time.Duration {
	v := viewEdge(browser)

	var nav, step *edgeRequest

	for _, r := range v.requests {
		switch r.label {
		case "/":
			nav = r
		case first.Path():
			step = r
		}
	}

	if nav == nil || step == nil || step.delay < 0 {
		return 0
	}

	return max(0, time.Duration(step.issued-nav.issued-int64(first.PauseMillis))*time.Millisecond)
}

// sendScheduled makes st's request from page to target, on ctx, and reads
// its response.
func sendScheduled(ctx context.Context, s *pageSession, st server.H3Step, page *url.URL, target string) error {
	method, r, h := h3StepRequest(st, page)

	var body io.Reader

	if st.Body != "" {
		body = strings.NewReader(st.Body)
	}

	req, err := http.NewRequestWithContext(ctx, method, target, body)
	if err != nil {
		return err
	}

	maps.Copy(req.Header, h)

	resp, err := s.client.Do(mimicry.With(req, r))
	if err != nil {
		return err
	}

	_, err = io.Copy(io.Discard, resp.Body)
	_ = resp.Body.Close()

	return err
}

// doneHost is the host the browser's page asked for /done (another than
// the page's where QUIC is not the capture server's own).
func doneHost(browser *capture.Page) string {
	for _, tr := range browser.H2 {
		for _, r := range tr.Requests {
			if r.Path == "/done" {
				return tr.Host
			}
		}
	}

	return h3PageHost
}
