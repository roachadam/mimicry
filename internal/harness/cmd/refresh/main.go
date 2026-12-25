// Command refresh brings a browser's built-in profile up to a new version,
// captured where that browser runs (chrome, firefox, edge, brave
// and safari-mini on the second Mac via -mini, safari here,
// chrome-windows, firefox-windows, edge-windows and brave-windows on a
// Windows PC via -windows, chrome-linux, firefox-linux, edge-linux and
// brave-linux on a Linux machine via -linux, safari-ios, chrome-ios and
// firefox-ios on an iPhone this Mac serves via -listen):
//
//	go run ./cmd/refresh -browser chrome,firefox -mode quick -mini <alias>   # in internal/harness/
//	go run ./cmd/refresh -browser chrome-windows,firefox-windows -windows <alias>
//	go run ./cmd/refresh -browser safari-ios,chrome-ios,firefox-ios -listen <this Mac's IPv4>
//
// Chrome, Edge, Brave and Firefox are fetched from their vendors onto that
// machine first (cmd/capture -install, internal/dist): the newest stable
// release, or the version -version names (decision 0071). -installed
// captures the installed browsers instead; Safari, and every browser on
// the iPhone, is always the installed one.
//
// The first profile of a browser (edge, brave) starts from the newest
// Chrome profile of its platform, whose engine it shares, and captures
// every scenario, inheriting nothing (decision 0035).
//
// Per browser it preflights, captures into a staging directory, derives the
// new profile and runs the generators, installs it, and verifies it with the
// e2e tests and cmd/realcheck, writing
// internal/harness/reports/refresh-<name>-<date>.md. -dry-run stops after the
// plan; -resume DIR continues a failed run; -capture-only and -derive-only
// stop before the repository changes.
package main

import (
	"bufio"
	"cmp"
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"maps"
	"net/netip"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/roachadam/mimicry/internal/harness/internal/dist"
)

func main() {
	log.SetFlags(log.Ltime)

	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "refresh:", err)
		os.Exit(1)
	}
}

// config is the command line.
type config struct {
	targets     []string
	mode        string
	mini        string
	staging     string
	windows     string
	linux       string
	wsl         string
	wslUser     string
	keep        bool
	listen      string
	iosDevice   string
	apps        map[string]string
	versions    map[string]string
	installed   bool
	scenarios   string
	yes         bool
	dryRun      bool
	captureOnly bool
	deriveOnly  bool
	resume      string
	serial      bool
	verify      bool
	realcheck   bool
	retries     int
	pr          bool
	// prClient is the git and gh interface (-pr); tests replace it.
	prClient prClient
}

func run() (retErr error) {
	cfg := config{
		apps:     map[string]string{},
		versions: map[string]string{},
	}

	browsers := flag.String("browser", "", "comma-separated browsers to refresh: chrome, firefox, edge, brave (on -mini), safari (this Mac), safari-mini (the mini's Safari), chrome-windows, firefox-windows, edge-windows, brave-windows (on -windows), chrome-linux, firefox-linux, edge-linux, brave-linux (on -linux), safari-ios, chrome-ios, firefox-ios (the iPhone, served on -listen), or all (every desktop target at once: Chrome, Edge, Brave and Firefox on -mini, -windows and -linux, plus Safari on the mini; safari is dropped from all when safari-mini is present, since both map to the same profile)")

	flag.StringVar(&cfg.mode, "mode", modeQuick, "quick (the fingerprint layer; the rest inherited from the previous version) or full (every scenario and replay)")
	flag.StringVar(&cfg.mini, "mini", "", "your ssh alias for the second Mac (chrome, firefox, edge, brave, safari-mini)")
	flag.StringVar(&cfg.windows, "windows", "", "your ssh alias for the Windows PC (chrome-windows, firefox-windows, edge-windows, brave-windows; required for them)")
	flag.StringVar(&cfg.linux, "linux", "", "your ssh alias for the Linux machine (comma-separated aliases for one container per alias, e.g. linuxcap,linuxcap2,linuxcap3, which capture at once), or with -wsl for the Windows PC whose WSL distribution it is (chrome-linux, firefox-linux, edge-linux, brave-linux; required for them)")
	flag.StringVar(&cfg.wsl, "wsl", "", "the WSL distribution on -linux's Windows PC the Linux browsers run in (wsl -l), instead of a Linux machine of its own")
	flag.StringVar(&cfg.wslUser, "wsl-user", "", "the user in -wsl's distribution the browsers run as (default: the distribution's default user; Chrome refuses root)")
	flag.StringVar(&cfg.listen, "listen", "", "this Mac's IPv4 address on the iPhone's Wi-Fi network (safari-ios, chrome-ios, firefox-ios; required for them)")
	flag.StringVar(&cfg.iosDevice, "ios-device", "", "the iPhone's UDID (safari-ios, chrome-ios, firefox-ios; default: the paired iPhone connected to this Mac)")
	flag.Func("version", "target=version or browser=version (repeatable): the version to fetch for that -browser target, or for every target of that browser, instead of the newest stable: a major (Chromium's for Brave) or an exact version (Brave's own)", func(s string) error {
		key, v, ok := strings.Cut(s, "=")
		if _, target := targets[key]; !ok || v == "" || !target && !slices.Contains(dist.Browsers(), key) {
			return fmt.Errorf("-version %q: want a -browser target or one of %s, '=', and a version", s, strings.Join(dist.Browsers(), ", "))
		}

		cfg.versions[key] = v

		return nil
	})
	flag.BoolVar(&cfg.installed, "installed", false, "capture the browsers installed where they run instead of fetching each from its vendor")
	flag.Func("app", "browser=path (repeatable): capture this build of chrome, edge, brave or firefox on every machine of the run instead of fetching one, as that machine names it (Chrome for Testing, for a version no longer served as the brand; docs/capturing.md)", func(s string) error {
		name, path, ok := strings.Cut(s, "=")
		if !ok || path == "" || !slices.Contains(dist.Browsers(), name) {
			return fmt.Errorf("-app %q: want one of %s, '=', and a path", s, strings.Join(dist.Browsers(), ", "))
		}

		cfg.apps[name] = path

		return nil
	})
	flag.BoolVar(&cfg.keep, "keep", false, "leave the run's working directory on the Windows PC (the capture CA is removed regardless)")
	flag.StringVar(&cfg.staging, "staging", ".refresh", "directory for staged builds, captures, profiles and logs (a new subdirectory per run)")
	flag.StringVar(&cfg.scenarios, "scenarios", "", "capture these name:samples instead of the mode's set (with -capture-only, to try the tool)")
	flag.BoolVar(&cfg.yes, "yes", false, "do not ask before capturing")
	flag.BoolVar(&cfg.dryRun, "dry-run", false, "preflight and print the plan, then stop")
	flag.BoolVar(&cfg.captureOnly, "capture-only", false, "stop once the captures are staged and checked")
	flag.BoolVar(&cfg.deriveOnly, "derive-only", false, "stop once the profile is derived in staging (the generators run on it), before installing anything")
	flag.StringVar(&cfg.resume, "resume", "", "derive, install and verify from this staging run directory instead of capturing")
	flag.BoolVar(&cfg.serial, "serial", false, "capture the mini's browsers one after the other in quick mode too")
	flag.BoolVar(&cfg.verify, "verify", true, "run the profile's e2e tests after installing it")
	flag.BoolVar(&cfg.realcheck, "realcheck", true, "run cmd/realcheck for the browser after installing the profile")
	flag.IntVar(&cfg.retries, "retries", 1, "automatic retries for a target whose capture fails within the run")
	flag.BoolVar(&cfg.pr, "pr", false, "after installing and verifying, commit the files the run wrote, push a branch and open a draft pull request (requires a clean worktree based on current origin/main and gh auth)")
	flag.Parse()

	if *browsers == "" && cfg.resume == "" {
		flag.Usage()
		os.Exit(2)
	}

	if cfg.retries < 0 {
		return fmt.Errorf("-retries %d: must be zero or more", cfg.retries)
	}

	signalCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer stop()

	ctx, cancel := context.WithCancel(signalCtx)
	defer cancel()

	return execute(ctx, cancel, cfg, *browsers)
}

func execute(ctx context.Context, cancel context.CancelFunc, cfg config, browsers string) (retErr error) {
	if cfg.mode != modeQuick && cfg.mode != modeFull {
		return fmt.Errorf("-mode %q: quick or full", cfg.mode)
	}

	if browsers != "" {
		cfg.targets = expandBrowsers(browsers)

		var mini, windows, linux, iphone bool

		seen := map[string]bool{}
		seenProfile := map[string]string{}

		for _, t := range cfg.targets {
			if seen[t] {
				return fmt.Errorf("-browser lists %s twice", t)
			}

			seen[t] = true

			tg, ok := targets[t]
			if !ok {
				return fmt.Errorf("-browser %q: one of %s", t, strings.Join(slices.Sorted(maps.Keys(targets)), ", "))
			}

			key := tg.browser + "/" + tg.platform()
			if prev := seenProfile[key]; prev != "" {
				return fmt.Errorf("-browser names %s and %s, which both target %s-%s profiles", prev, t, tg.browser, tg.platform())
			}

			seenProfile[key] = t

			mini = mini || tg.remote == remoteMini
			windows = windows || tg.remote == remoteWindows
			linux = linux || tg.remote == remoteLinux
			iphone = iphone || tg.platform() == platformIOS
		}

		linuxHosts := splitAliases(cfg.linux)

		switch {
		case mini && cfg.mini == "":
			return errors.New("-browser chrome, firefox, edge, brave and safari-mini need -mini <your ssh alias for the second Mac>")
		case iphone && cfg.listen == "":
			return errors.New("-browser safari-ios, chrome-ios and firefox-ios need -listen <this Mac's IPv4 address on the iPhone's Wi-Fi network> (ipconfig getifaddr en0)")
		case iphone && !lanIPv4(cfg.listen):
			return fmt.Errorf("-listen %q: want this Mac's IPv4 address on the iPhone's network", cfg.listen)
		case windows && cfg.windows == "":
			return errors.New("-browser chrome-windows, firefox-windows, edge-windows and brave-windows need -windows <your ssh alias for the Windows PC>")
		case windows && mini && cfg.windows == cfg.mini:
			return fmt.Errorf("-windows and -mini are both %q: the Windows PC and the second Mac are two machines", cfg.mini)
		case linux && len(linuxHosts) == 0:
			return errors.New("-browser chrome-linux, firefox-linux, edge-linux and brave-linux need -linux <your ssh alias for the Linux machine, comma-separated for one container per alias, or the Windows PC with -wsl>")
		case linux && cfg.wsl != "" && len(linuxHosts) > 1:
			return errors.New("-linux's aliases are one container per alias; with -wsl there is one Windows PC's WSL distribution, so name one alias")
		case linux && mini && slices.Contains(linuxHosts, cfg.mini):
			return fmt.Errorf("-linux and -mini both name %q: the Linux machine and the second Mac are two machines", cfg.mini)
		case linux && cfg.wsl == "" && slices.Contains(linuxHosts, cfg.windows):
			return fmt.Errorf("-linux and -windows both name %q: name its WSL distribution with -wsl", cfg.windows)
		case cfg.wslUser != "" && cfg.wsl == "":
			return fmt.Errorf("-wsl-user %q needs -wsl: on a Linux machine of its own the browsers run as -linux's ssh user", cfg.wslUser)
		case !wslName.MatchString(cfg.wsl) || !wslName.MatchString(cfg.wslUser):
			return fmt.Errorf("-wsl %q, -wsl-user %q: letters, digits, '.', '_' and '-' only", cfg.wsl, cfg.wslUser)
		}
	}

	if _, err := os.Stat("testdata/captures"); err != nil {
		return errors.New("run refresh in internal/harness/")
	}

	if err := validateStagingDir(cfg.staging); err != nil {
		return err
	}

	if cfg.pr {
		if cfg.prClient == nil {
			client, err := newGitHubPRClient(ctx)
			if err != nil {
				return fmt.Errorf("-pr: %w", err)
			}

			cfg.prClient = client
		}

		if err := cfg.prClient.Preflight(ctx); err != nil {
			return fmt.Errorf("-pr refused: %w", err)
		}
	}

	if cfg.resume != "" {
		r, err := loadRun(cfg.resume)
		if err != nil {
			return err
		}

		r.Keep = cfg.keep
		r.cancel = cancel
		r.Retries = cfg.retries

		defer func() { retErr = joinLockError(r, retErr) }()

		if err := r.lockWindows(ctx); err != nil {
			return err
		}

		defer func() { _ = r.unlockWindows(ctx) }()
		defer r.cleanWindows(ctx)
		defer r.cleanMacs(ctx)

		if err := r.resumeCapture(ctx); err != nil {
			return err
		}

		return r.finish(ctx, cfg)
	}

	dir, err := filepath.Abs(filepath.Join(cfg.staging, runStamp(time.Now(), os.Getpid())))
	if err != nil {
		return err
	}

	r := &refreshRun{
		Dir:          dir,
		Mode:         cfg.mode,
		Mini:         cfg.mini,
		Stamp:        filepath.Base(dir),
		Serial:       cfg.serial,
		Scenarios:    cfg.scenarios,
		Keep:         cfg.keep,
		Listen:       cfg.listen,
		IOSDevice:    cfg.iosDevice,
		WSL:          cfg.wsl,
		WSLUser:      cfg.wslUser,
		UseInstalled: cfg.installed,
		Retries:      cfg.retries,
	}

	if len(cfg.apps) > 0 {
		r.Apps = cfg.apps
	}

	r.cancel = cancel
	defer func() { retErr = joinLockError(r, retErr) }()

	// The Windows PCs' working directories go, and the capture CA with
	// them, however the run ends; so do the Macs' client identities,
	// while the Windows PCs' refresh locks stay held until after cleanup.
	defer func() { _ = r.unlockWindows(ctx) }()
	defer r.cleanWindows(ctx)
	defer r.cleanMacs(ctx)

	if err := r.preflight(ctx, cfg); err != nil {
		return err
	}

	fmt.Print(r.planText())

	if err := r.save(); err != nil {
		return err
	}

	if r.blocked() {
		return errors.New("preflight found problems; fix them and run again")
	}

	if cfg.dryRun {
		log.Printf("dry run: plan saved in %s", r.Dir)

		return nil
	}

	if !cfg.yes && !confirm(os.Stdin) {
		return errors.New("not confirmed")
	}

	if err := r.capture(ctx); err != nil {
		return err
	}

	if cfg.captureOnly {
		if failed := r.captureFailures(); len(failed) > 0 {
			return fmt.Errorf("capture failed for %s (staged in %s)", strings.Join(failed, ", "), r.Dir)
		}

		log.Printf("captures staged in %s; resume with -resume %s", r.Dir, r.Dir)

		return nil
	}

	return r.finish(ctx, cfg)
}

// validateStagingDir refuses a -staging directory inside the repository's
// inputs or reports.
func validateStagingDir(staging string) error {
	if staging == "" {
		return nil
	}

	abs, err := filepath.Abs(staging)
	if err != nil {
		return err
	}

	dirs := []struct {
		name string
		path string
	}{
		{"testdata", "testdata"},
		{"profiles", "../../profiles"},
		{"reports", "reports"},
	}

	if root := findRepoRoot(); root != "" {
		dirs = append(dirs,
			struct {
				name string
				path string
			}{"testdata", filepath.Join(root, "testdata")},
			struct {
				name string
				path string
			}{"profiles", filepath.Join(root, "profiles")},
			struct {
				name string
				path string
			}{"testdata", filepath.Join(root, "internal", "harness", "testdata")},
			struct {
				name string
				path string
			}{"reports", filepath.Join(root, "internal", "harness", "reports")},
		)
	}

	for _, d := range dirs {
		dir, err := filepath.Abs(d.path)
		if err != nil {
			return err
		}

		if pathWithinDir(abs, dir) {
			return fmt.Errorf("-staging %q is inside %s; choose a directory outside testdata, profiles and reports", staging, d.name)
		}
	}

	return nil
}

// runStamp is the staging directory's name: the start time and this
// process's id, so two runs starting in the same second never share one.
func runStamp(now time.Time, pid int) string {
	return fmt.Sprintf("%s-%d", now.Format("20060102-150405"), pid)
}

// joinLockError adds a lost-lock error to err, if the run lost its lock.
func joinLockError(r *refreshRun, err error) error {
	if lerr := r.lockError(); lerr != nil {
		return errors.Join(lerr, err)
	}

	return err
}

// captureFailures lists the targets whose capture failed.
func (r *refreshRun) captureFailures() []string {
	var out []string

	for _, p := range r.Plans {
		if p.CaptureErr != "" {
			out = append(out, p.Target)
		}
	}

	return out
}

// incompletePlans lists the targets whose capture is incomplete: their
// CaptureErr is set or they never finished capturing.
func (r *refreshRun) incompletePlans() []*plan {
	var out []*plan

	for _, p := range r.Plans {
		if p.CaptureErr != "" || p.Finished.IsZero() {
			out = append(out, p)
		}
	}

	return out
}

// resumeCapture recaptures only the incomplete targets of a resumed run,
// leaving complete targets untouched. It takes the same preflight as a new
// run for the machines involved and refuses a browser whose version there
// no longer matches the run's plan, so a profile never mixes builds.
func (r *refreshRun) resumeCapture(ctx context.Context) error {
	plans := r.incompletePlans()
	if len(plans) == 0 {
		return nil
	}

	if err := r.resumePreflight(ctx, plans); err != nil {
		return err
	}

	return r.captureTargets(ctx, plans)
}

// resumePreflight builds and runs the capture tool's preflight on each
// machine involved in the incomplete targets' recapture, without fetching
// a new build.
func (r *refreshRun) resumePreflight(ctx context.Context, plans []*plan) error {
	bins := map[string]string{}
	reports := map[string]*preflightReport{}

	for _, p := range plans {
		if len(p.Problems) > 0 {
			return fmt.Errorf("cannot resume %s: preflight found problems for %s: %s", r.Dir, p.Target, strings.Join(p.Problems, "; "))
		}

		m := r.machine(p)
		if _, ok := reports[m.String()]; ok {
			continue
		}

		bin, built := bins[m.goos()]
		if !built {
			var err error
			if bin, err = buildFunc(ctx, r.Dir, "capture", m.goos()); err != nil {
				return err
			}

			bins[m.goos()] = bin
		}

		if err := m.put(ctx, bin); err != nil {
			return err
		}

		if m.windows {
			if err := m.recoverPolicies(ctx); err != nil {
				return err
			}
		}

		rep, err := preflightFunc(ctx, m)
		if err != nil {
			return err
		}

		reports[m.String()] = rep
	}

	return r.checkResumeVersions(plans, reports)
}

// checkResumeVersions refuses a resumed capture when a browser on its
// machine is no longer the version the plan captured or planned.
func (r *refreshRun) checkResumeVersions(plans []*plan, reports map[string]*preflightReport) error {
	for _, p := range plans {
		rep := reports[r.machine(p).String()]
		if rep == nil {
			return fmt.Errorf("cannot resume %s: no preflight on %s", p.Target, r.machine(p))
		}

		if v := rep.installedVersion(p.tool()); v != p.Installed {
			return fmt.Errorf("cannot resume %s: %s on %s is %s now, %s when the run started; refusing to mix browser builds (start a new run instead)", p.Target, p.Browser, r.machine(p), v, p.Installed)
		}
	}

	return nil
}

// cleanWindows runs machine.cleanWindows once on each Windows PC of the
// run, after an interruption too, logging to cleanup-<host>.log in staging.
func (r *refreshRun) cleanWindows(ctx context.Context) {
	ctx = context.WithoutCancel(ctx)

	done := map[string]bool{}

	for _, p := range r.Plans {
		m := r.machine(p)
		if !m.windows || done[m.host] {
			continue
		}

		done[m.host] = true

		lock := r.lockFor(m)
		if lock == nil {
			// Never run Windows cleanup without holding that PC's lock
			// (a dry run, or a run that never acquired it, holds none).
			continue
		}

		vctx, vcancel := context.WithTimeout(ctx, 15*time.Second)

		verr := lock.verify(vctx)

		vcancel()

		if verr != nil {
			err := fmt.Errorf("%s: %w; leaving %s and its policy backup manifest in place; restore them after the other run finishes", m, verr, m.windowsDir())
			log.Printf("%s", err)
			r.setLockError(err)

			continue
		}

		log.Printf("cleaning up on %s", m)

		if err := machineCleanWindows(m, ctx, filepath.Join(r.Dir, "cleanup-"+m.host+".log"), r.Keep); err != nil {
			dir := `$env:USERPROFILE\` + strings.ReplaceAll(m.dir, "/", `\`)
			log.Printf("cleaning up on %s failed (%v); there, in an administrator PowerShell, restore the manifest's absent policy values, run capture -cleanup, then remove the directory (never import the forensic .reg exports):\n    cd %s; .\\capture.exe -restore-policies; if ($LASTEXITCODE -eq 0) { .\\capture.exe -cleanup -browser-data browser-data }; if ($LASTEXITCODE -eq 0) { cd ~; Remove-Item -Recurse -Force %s } else { 'kept %s: restore policy-backup\\manifest.json by hand' }",
				m, err, dir, dir, dir)
		}
	}
}

// cleanMacs runs capture -cleanup once on each Mac whose plans captured a
// client-certificate scenario, after an interruption too, logging to
// cleanup-<host>.log in staging: a capture killed with its ssh session
// (the second Mac) leaves a keychain, policy entries or a launchd job
// behind, which the next run's browsers would read.
func (r *refreshRun) cleanMacs(ctx context.Context) {
	ctx = context.WithoutCancel(ctx)

	done := map[string]bool{}

	for _, p := range r.Plans {
		m := r.machine(p)
		if m.goos() != "darwin" || m.iphone || p.Started.IsZero() || !p.clientCerts() || done[m.host] {
			continue
		}

		done[m.host] = true

		log.Printf("removing client identities left on %s", m)

		if err := m.stream(ctx, "cleanup", filepath.Join(r.Dir, "cleanup-"+cmp.Or(m.host, "local")+".log"), m.bin("capture"), "-cleanup"); err != nil {
			log.Printf("removing client identities on %s failed (%v); there, in the working directory: ./capture -cleanup", m, err)
		}
	}
}

// machineCleanWindows is a fake in tests; it must only run under m's lock.
var machineCleanWindows = (*machine).cleanWindows

// wslName is what -wsl and -wsl-user may be (or empty): they go into the
// command line of the Windows PC's ssh shell unquoted (wslLine).
var wslName = regexp.MustCompile(`^[A-Za-z0-9._-]*$`)

// splitAliases splits a comma-separated list of ssh aliases, dropping
// empty entries.
func splitAliases(s string) []string {
	var out []string

	for a := range strings.SplitSeq(s, ",") {
		if a = strings.TrimSpace(a); a != "" {
			out = append(out, a)
		}
	}

	return out
}

// confirm asks on standard output and reads the answer from in.
func confirm(in *os.File) bool {
	fmt.Print("Capture now? [y/N] ")

	answer, err := bufio.NewReader(in).ReadString('\n')
	if err != nil {
		return false
	}

	answer = strings.ToLower(strings.TrimSpace(answer))

	return answer == "y" || answer == "yes"
}

// lanIPv4 reports whether s is an IPv4 address another device on the
// network can reach: neither loopback nor unspecified.
func lanIPv4(s string) bool {
	a, err := netip.ParseAddr(s)

	return err == nil && a.Is4() && !a.IsLoopback() && !a.IsUnspecified()
}

// finish derives, installs, verifies and reports each staged profile:
// derive runs every target at once (each in its own staging directory),
// install runs one target at a time because they share profiles/data and
// go generate, tests run every installed target at once (go test's own
// package parallelism), and realcheck takes one machine's screen at a
// time. One summary at the end says whether each target passed or why it
// did not.
func (r *refreshRun) finish(ctx context.Context, cfg config) error {
	outcomes := make([]*outcome, len(r.Plans))
	for i, p := range r.Plans {
		o := &outcome{
			p:   p,
			rep: &report{plan: p, run: r},
		}
		if p.CaptureErr != "" {
			o.capture = true

			category := p.CaptureCategory

			if category == "" {
				category = classifyCaptureError(errors.New(p.CaptureErr), r)
			}

			o.fail(category, errors.New(p.CaptureErr))
		}

		outcomes[i] = o
	}

	// Derive: generators write only into each target's own staging
	// directory, so every target derives at once. A target whose capture
	// failed has no complete capture set to derive from.
	var wg sync.WaitGroup
	for _, o := range outcomes {
		if o.capture {
			continue
		}

		wg.Go(func() {
			d, err := r.derive(ctx, o.p, o.rep)
			if err != nil {
				if refusal, ok := errors.AsType[*generatorRefusalError](err); ok {
					o.failGenerator(refusal.generator, err)
				} else {
					o.fail(failOther, err)
				}

				log.Printf("%s: %v", o.p.Target, err)

				return
			}

			o.derived = d
			o.rep.derived = d
		})
	}

	wg.Wait()

	if !cfg.deriveOnly {
		// Install: copy each target's profile and captures atomically, then
		// regenerate profiles/profiles.gen.go once. A failed target rolls
		// back only its own changes; a failed generate restores all of
		// them, and nothing is verified against an inconsistent tree.
		tx, err := newInstallTxn(r.Dir)
		if err != nil {
			return err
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
			if err := r.generateProfiles(ctx, tx); err != nil {
				if rerr := tx.rollback(0); rerr != nil {
					log.Printf("rolling back installs: %v", rerr)
				}

				for _, o := range installed {
					o.fail(failOther, err)
					log.Printf("%s: %v", o.p.Target, err)
				}

				installed = nil
			} else {
				if err := tx.commit(); err != nil {
					log.Printf("removing install backup: %v", err)
				}

				for _, o := range installed {
					o.rep.installed = true
					log.Printf("%s: installed %s", o.p.Target, o.p.Name)
				}
			}
		} else if err := tx.commit(); err != nil {
			log.Printf("removing install backup: %v", err)
		}

		if len(installed) > 0 {
			r.verify(ctx, cfg, outcomes)
		}
	}

	for _, o := range outcomes {
		if o.derived == "" {
			continue
		}

		path, err := o.rep.write()
		if err != nil {
			o.fail(failOther, err)
			log.Printf("%s: %v", o.p.Target, err)

			continue
		}

		o.report = path
		log.Printf("%s: report in %s", o.p.Target, path)
	}

	r.writeRefreshLog(outcomes)

	var prErr error
	if !cfg.deriveOnly && !cfg.captureOnly {
		prErr = r.openPR(ctx, cfg, outcomes)
	}

	return errors.Join(prErr, r.summary(outcomes))
}

// writeRefreshLog keeps the raw failure and verification detail in the
// staging directory's refresh.log, never committed.
func (r *refreshRun) writeRefreshLog(outcomes []*outcome) {
	if r.Dir == "" {
		return
	}

	if err := os.MkdirAll(r.Dir, 0o750); err != nil {
		return
	}

	path := filepath.Join(r.Dir, "refresh.log")

	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o600)
	if err != nil {
		return
	}

	defer func() {
		_ = f.Close()
	}()

	for _, o := range outcomes {
		_, _ = fmt.Fprintf(f, "== %s (%s) ==\n", o.p.Target, o.p.Name)

		for _, err := range o.errs {
			_, _ = fmt.Fprintf(f, "error: %v\n", err)
		}

		for _, res := range []*result{o.rep.tests, o.rep.realcheck} {
			if res == nil {
				continue
			}

			_, _ = fmt.Fprintf(f, "command: %s\noutput: %s\n", res.command, res.output)

			if res.err != nil {
				_, _ = fmt.Fprintf(f, "result: %v\n", res.err)
			}

			if res.summary != "" {
				_, _ = fmt.Fprintf(f, "%s\n", res.summary)
			}
		}
	}
}

// outcome is one target's progress through finish.
type outcome struct {
	p       *plan
	rep     *report
	derived string
	// report is the written report's path, when one was written.
	report string
	// capture marks a target whose capture failed: it has no complete
	// capture set and is not derived, installed or tested.
	capture bool
	errs    []error
	// failures are the typed failures safe for committed text.
	failures []failure
}

// failure is one step's typed failure safe for committed text.
type failure struct {
	category  string
	generator string
	rule      string
	tests     []string
	counts    realcheckCounts
}

func (o *outcome) fail(category string, err error) {
	o.errs = append(o.errs, err)
	o.failures = append(o.failures, failure{category: category})
}

func (o *outcome) failGenerator(generator string, err error) {
	rule := generatorRuleName(err.Error())
	if rule == "" {
		rule = failOther
	}

	o.errs = append(o.errs, err)
	o.failures = append(o.failures, failure{
		category:  failGenerator,
		generator: generator,
		rule:      rule,
	})
}

func (o *outcome) failTests(tests []string, err error) {
	o.errs = append(o.errs, err)
	o.failures = append(o.failures, failure{
		category: failTests,
		tests:    safeNames(tests),
	})
}

func (o *outcome) failRealcheck(counts realcheckCounts, err error) {
	o.errs = append(o.errs, err)
	o.failures = append(o.failures, failure{
		category: failRealcheck,
		counts:   counts,
	})
}

// verify runs tests for every installed target at once and realcheck on
// each machine's screen in turn, then each target's failed e2e tests once
// more alone. The realcheck binary is built once per
// GOOS and copied once per machine while that machine's first target takes
// its turn.
func (r *refreshRun) verify(ctx context.Context, cfg config, outcomes []*outcome) {
	var (
		prepMu  sync.Mutex
		bins    = map[string]string{}
		puted   = map[string]bool{}
		prepErr = map[string]error{}

		rcMu    sync.Mutex
		rcLocks = map[string]*sync.Mutex{}
	)

	realcheckBin := func(m *machine) error {
		prepMu.Lock()
		defer prepMu.Unlock()

		if err := prepErr[m.String()]; err != nil {
			return err
		}

		goos := m.goos()
		bin, ok := bins[goos]

		if !ok {
			var err error
			if bin, err = build(ctx, r.Dir, "realcheck", goos); err != nil {
				prepErr[m.String()] = err
				return err
			}

			bins[goos] = bin
		}

		if !puted[m.String()] {
			if err := m.put(ctx, bin); err != nil {
				prepErr[m.String()] = err
				return err
			}

			puted[m.String()] = true
		}

		return nil
	}
	screenLock := func(host string) *sync.Mutex {
		rcMu.Lock()
		defer rcMu.Unlock()

		if rcLocks[host] == nil {
			rcLocks[host] = new(sync.Mutex)
		}

		return rcLocks[host]
	}

	var wg sync.WaitGroup
	for _, o := range outcomes {
		if !o.rep.installed {
			continue
		}

		wg.Go(func() {
			if cfg.verify {
				o.rep.tests = r.runTests(ctx, o.p)
			}

			// realcheck drives the browsers on this Mac, not the iPhone's.
			if cfg.realcheck && o.p.Platform != platformIOS {
				m := r.machine(o.p)

				if err := realcheckBin(m); err != nil {
					o.rep.realcheck = &result{err: err}
					o.failRealcheck(realcheckCounts{}, fmt.Errorf("realcheck: %w", err))
					log.Printf("%s: realcheck: %v", o.p.Target, err)

					return
				}

				l := screenLock(m.host)
				l.Lock()

				o.rep.realcheck = r.runRealcheck(ctx, o.p)
				l.Unlock()

				if o.rep.realcheck.err != nil {
					o.failRealcheck(o.rep.realcheck.realcheck, fmt.Errorf("realcheck failed: %w", o.rep.realcheck.err))
					log.Printf("%s: realcheck failed: %v", o.p.Target, o.rep.realcheck.err)
				}
			}
		})
	}

	wg.Wait()

	for _, o := range outcomes {
		t := o.rep.tests
		if t == nil || t.err == nil {
			continue
		}

		if len(t.rerun) > 0 && ctx.Err() == nil {
			r.rerunAlone(ctx, o.p, t)
		}

		if t.err != nil {
			o.failTests(t.failedTests, fmt.Errorf("tests failed: %w", t.err))
			log.Printf("%s: tests failed: %v", o.p.Target, t.err)
		}
	}
}

// summary prints and writes summary.txt: each target's pass, or the
// refusals, install or test failures it hit.
func (r *refreshRun) summary(outcomes []*outcome) error {
	var (
		b      strings.Builder
		failed []string
	)

	fmt.Fprintf(&b, "Refresh summary (staging %s):\n", r.Dir)

	for _, o := range outcomes {
		if len(o.errs) == 0 {
			status := "PASS"
			switch {
			case o.rep.tests != nil && o.rep.realcheck != nil:
				status = "PASS (tests); realcheck ran: see compare.md"
			case o.rep.tests != nil:
				status = "PASS (tests)"
			case o.rep.realcheck != nil:
				status = "PASS; realcheck ran: see compare.md"
			}

			if o.rep.tests != nil && len(o.rep.tests.passedAlone) > 0 {
				status += "; passed only when run again alone: " + strings.Join(o.rep.tests.passedAlone, ", ")
			}

			fmt.Fprintf(&b, "  %s: %s\n", o.p.Target, status)

			continue
		}

		failed = append(failed, o.p.Target)

		status := "FAIL"
		if o.capture {
			status = "FAIL (capture)"
		}

		fmt.Fprintf(&b, "  %s: %s: %s\n", o.p.Target, status, strings.ReplaceAll(errors.Join(o.errs...).Error(), "\n", "\n      "))
	}

	path := filepath.Join(r.Dir, "summary.txt")
	if err := os.WriteFile(path, []byte(b.String()), 0o600); err != nil {
		return err
	}

	fmt.Print(b.String())
	log.Printf("summary in %s", path)

	if len(failed) > 0 {
		return fmt.Errorf("failed: %s (staged in %s; fix and run -resume %s)", strings.Join(failed, ", "), r.Dir, r.Dir)
	}

	return nil
}

// allTargets is -browser all: every browser on every desktop platform at
// once (Chrome, Edge, Brave and Firefox on the mini, the Windows PC and
// Linux, plus Safari on the mini; expandBrowsers drops safari when
// safari-mini is present, since both map to the same profile). The
// iPhone's browsers need -listen and someone holding the phone, so -browser
// names them.
var allTargets = []string{
	"chrome", "firefox", "edge", "brave",
	"chrome-windows", "firefox-windows", "edge-windows", "brave-windows",
	"chrome-linux", "firefox-linux", "edge-linux", "brave-linux",
	"safari", "safari-mini",
}

// expandBrowsers is -browser's value as target names: allTargets for
// "all", otherwise the comma-separated names.
func expandBrowsers(s string) []string {
	if s == "all" {
		out := slices.Clone(allTargets)
		if slices.Contains(out, "safari-mini") {
			out = slices.DeleteFunc(out, func(name string) bool {
				return name == "safari"
			})
		}

		return out
	}

	return strings.Split(s, ",")
}
