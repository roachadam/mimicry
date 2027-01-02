// Command capture launches the installed browsers against the capture server
// and writes each browser's capture to the output directory. -summary records
// what each scenario wrote; -preflight only reports what a capture here needs
// (cmd/refresh runs both).
//
// Each browser is sampled several times (-samples), each on a fresh server and
// port. Samples differing only in extension order mean the browser shuffles;
// any other difference is an error, since a profile cannot describe it.
package main

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/netip"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/roachadam/mimicry/internal/harness/internal/browser"
	"github.com/roachadam/mimicry/internal/harness/internal/capture"
	"github.com/roachadam/mimicry/internal/harness/internal/diff"
	"github.com/roachadam/mimicry/internal/harness/internal/dnsstub"
	"github.com/roachadam/mimicry/internal/harness/internal/pageshape"
	"github.com/roachadam/mimicry/internal/harness/internal/proxy"
	"github.com/roachadam/mimicry/internal/harness/internal/server"
	"github.com/roachadam/mimicry/profile"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "capture:", err)

		if errors.Is(err, errHidden) {
			os.Exit(exitHidden)
		}

		os.Exit(1)
	}
}

type options struct {
	// atOnce is how many samples of a short page are taken at once.
	atOnce   int
	headless bool
	samples  int
	// samplesOf overrides samples per scenario name (-scenarios name:n).
	samplesOf    map[string]int
	timeout      time.Duration
	out          string
	summary      string
	ca           *server.CA
	cert         tls.Certificate
	scenarios    []*server.Scenario
	h3LocalRoots bool
	// addr is where the capture servers listen and the capture hosts
	// resolve: browser.Loopback, or -listen.
	addr string
	// clients, with -listen, is the network a device is served on: its
	// DNS stub and proxy refuse anyone else.
	clients netip.Prefix
	// clientCerts are the run's test client identities, nil when no
	// scenario asks for a client certificate.
	clientCerts *clientCerts
}

// samplesFor is how many samples sc takes.
func (o options) samplesFor(sc *server.Scenario) int {
	if n, ok := o.samplesOf[sc.Name]; ok {
		return n
	}

	return o.samples
}

// addHomebrew puts Homebrew's directories last in PATH on a Mac: a command
// run over ssh does not have them, and Firefox's client certificates need
// NSS's tools from there.
func addHomebrew() {
	if runtime.GOOS == "darwin" {
		_ = os.Setenv("PATH", os.Getenv("PATH")+":/opt/homebrew/bin:/usr/local/bin")
	}
}

func run() error {
	addHomebrew()

	out := flag.String("out", "testdata/captures", "directory to write captures to")
	only := flag.String("browsers", "", "comma-separated browsers to capture, of chrome, edge, brave, firefox and safari (default: every installed one); "+browser.IOSSafariName+", "+browser.IOSChromeName+" and "+browser.IOSFirefoxName+", Safari, Chrome and Firefox on an iPhone on this Mac's network, only when named here, with -listen")
	headless := flag.Bool("headless", false, "hide browser windows; for checking the tool only: headless Chrome reports HeadlessChrome in its user agent")
	samples := flag.Int("samples", 3, "connections to sample per browser and scenario; the default scenario needs 2 or more to tell whether a browser shuffles its extensions")
	short := flag.Int("at-once", 1, "samples of a short page to take at once, each in a browser of its own; a page that mostly waits takes all of its samples at once")
	caDir := flag.String("ca-dir", "", "capture CA directory (default: <user config dir>/mimicry/capture-ca)")
	timeout := flag.Duration("timeout", 45*time.Second, "how long to wait for each sample")
	scenarioNames := flag.String("scenarios", "", "comma-separated scenarios to capture (default: all but replays; see internal/server/scenario.go), each optionally name:samples to override -samples; "+
		"replay-<site> replays -pages/<site>.json, replay all of them")
	pages := flag.String("pages", "testdata/pages", "directory of recorded page shapes (cmd/pageshape) for replay scenarios")
	h3LocalRoots := flag.Bool("h3-local-roots", false, "in scenarios serving HTTP/3, let Chrome, Edge, Brave and Firefox use QUIC with the capture CA's certificates, which they refuse by default "+
		"(the Chromium browsers: --origin-to-force-quic-on with an unused port, Firefox: network.http.http3.disable_when_third_party_roots_found=false, and on the recovery pages its Happy Eyeballs off); "+
		"the captures record the setting as a condition and are named <scenario>."+localRootsSuffix)
	summary := flag.String("summary", "", "append one JSON line per written scenario to this file: browser, scenario, profile name, user agent, samples, seconds, files, and the iPhone's driver")
	preflight := flag.Bool("preflight", false, "print what a capture here needs as JSON (browsers and versions, console user, capture CA trust, /etc/resolver/test, aioquic) and exit")
	listenIP := flag.String("listen", "", "serve the captures on this IPv4 address of the Mac instead of 127.0.0.1, for a browser on another device ("+strings.Join(browser.IOSNames(), ", ")+"): the capture server, its UDP twin and its plain-HTTP port listen there, "+
		"the DNS stubs answer *.test with it, and one on its port 53, the device's DNS server, forwards other names to the Mac's resolver (/etc/resolv.conf)")
	iosDriver := flag.String("ios-driver", string(browser.IOSDevicectl), "how "+strings.Join(browser.IOSNames(), ", ")+" open each capture URL: "+string(browser.IOSDevicectl)+" (devicectl over USB opens it in the phone's own browser, Chrome's through its googlechromes:// scheme, Firefox's through firefox://open-url; it cannot take the click scenarios), "+
		string(browser.IOSManual)+" (printed for you to open in the browser on the iPhone, and to tap where a scenario clicks) or "+
		string(browser.IOSSafaridriver)+" ("+browser.IOSSafariName+" only: safaridriver over USB, a WebDriver session per sample in an automation window, which only the default page's scenarios accept)")
	iosDevice := flag.String("ios-device", "", "the UDID or identifier of the iPhone -ios-driver "+string(browser.IOSDevicectl)+" or "+string(browser.IOSSafaridriver)+" uses (default: the one paired iPhone connected)")
	iosCAProfile := flag.String("ios-ca-profile", "", "write the capture CA as an iOS configuration profile to this file and exit; with -listen, serve it to the iPhone over the network until interrupted")

	install := flag.String("install", "", "fetch these browsers from their vendors into -install-dir, print each one's version and path as JSON, and exit: comma-separated browser[@version] of chrome, edge, brave and firefox, version a major (Chromium's for Brave) or an exact one, none for the newest stable (internal/dist)")
	installDir := flag.String("install-dir", "browsers", "directory -install keeps the fetched builds in, one directory per version")

	flag.Func("app", "name=path: capture this build of chrome, edge, brave or firefox instead of the installed one (repeatable): an application on macOS, its executable on Windows, its launcher on Linux; one -install fetched, or another (Chrome for Testing)", browser.SetApp)
	flag.StringVar(&browser.DataDir, "browser-data", "", "directory for the browsers' throwaway profile directories (default: the system's temporary directory); on Windows both the browser, on the console user's desktop, and this tool use it")

	cleanup := flag.Bool("cleanup", false, "remove what a killed run left and exit: on Windows every capture CA in the machine's Root store, the tool's scheduled tasks, browser processes under -browser-data, and the client identities and their policy entries; on macOS the client identities' keychains (in the search list or not), their policy entries and leftover launchd jobs; everywhere the identities' temporary PKCS#12 files; on Linux it names a client-certificate policy file left for root to remove")
	restorePolicies := flag.Bool("restore-policies", false, "on Windows: restore absent browser policy values from policy-backup manifests here and in sibling refresh-* directories (never overwriting values set since), then exit")
	caInstalled := flag.Bool("ca-installed", false, "on Windows: the capture CA is already trusted in the machine's Root store (cmd/refresh trusts it once for its parallel captures); neither add nor remove it in this run")
	trustCA := flag.Bool("trust-ca", false, "on Windows: trust the capture CA from -ca-dir in the machine's Root store and exit; cmd/refresh does this once before parallel captures and removes it with -cleanup")

	flag.Parse()

	if *short < 1 {
		return fmt.Errorf("-at-once %d: one or more", *short)
	}

	if *preflight {
		return printPreflight(*caDir, *iosDevice)
	}

	if *install != "" {
		return installBrowsers(*install, *installDir)
	}

	if *cleanup {
		return cleanUp(browser.DataDir)
	}

	if *restorePolicies {
		return restorePoliciesOnly()
	}

	addr, lan, err := listenAddr(*listenIP)
	if err != nil {
		return err
	}

	var clients netip.Prefix
	if lan {
		if clients, err = lanPrefix(addr); err != nil {
			return err
		}
	}

	// A dropped ssh session (cmd/refresh on the second Mac) sends SIGHUP,
	// and writes to its gone terminal would raise SIGPIPE: either would
	// end the tool before it takes the client identity and the capture CA
	// out again. SIGHUP cancels the run as an interrupt does; with SIGPIPE
	// ignored, those writes fail and the clean-up still runs.
	signal.Ignore(syscall.SIGPIPE)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer stop()

	if *caDir == "" {
		dir, err := server.DefaultCADir()
		if err != nil {
			return err
		}

		*caDir = dir
	}

	if *iosCAProfile != "" {
		return writeIOSCAProfile(ctx, *caDir, *iosCAProfile, addr, lan)
	}

	if *samples < 1 {
		return errors.New("-samples must be at least 1")
	}

	scenarios := server.Scenarios
	samplesOf := map[string]int{}

	if *scenarioNames != "" {
		scenarios = nil
		for entry := range strings.SplitSeq(*scenarioNames, ",") {
			name, count, err := scenarioEntry(entry)
			if err != nil {
				return err
			}

			found, err := scenariosNamed(name, *pages)
			if err != nil {
				return err
			}

			if count > 0 {
				for _, sc := range found {
					samplesOf[sc.Name] = count
				}
			}

			scenarios = append(scenarios, found...)
		}
	}

	browsers := browser.Find()
	if *only != "" {
		names := strings.Split(*only, ",")
		if err := browser.Supported(names); err != nil {
			return err
		}

		browsers = slices.DeleteFunc(browsers, func(b *browser.Browser) bool {
			return !slices.Contains(names, b.Name)
		})

		for _, name := range browser.IOSNames() {
			if !slices.Contains(names, name) {
				continue
			}

			if !lan {
				return fmt.Errorf("%s needs -listen: this Mac's address on the iPhone's network", name)
			}

			ios, err := browser.IOS(name, browser.IOSDriver(*iosDriver), *iosDevice)
			if err != nil {
				return err
			}

			browsers = append(browsers, ios)
		}
	}

	if len(browsers) == 0 {
		return errors.New("no supported browser found")
	}

	if err := os.MkdirAll(*out, 0o750); err != nil {
		return err
	}

	if browser.DataDir != "" {
		dir, err := filepath.Abs(browser.DataDir)
		if err != nil {
			return err
		}

		if err := os.MkdirAll(dir, 0o750); err != nil {
			return err
		}

		browser.DataDir = dir
	}

	ca, err := server.LoadOrCreateCA(*caDir, server.CADomains, time.Now())
	if err != nil {
		return err
	}

	if *trustCA {
		return installCA(ctx, ca)
	}

	cert, err := ca.Issue(server.CAHosts, time.Now())
	if err != nil {
		return err
	}

	// On Windows: checks the PC and trusts the CA until the run ends.
	release, err := prepareHost(ctx, ca, *caInstalled)
	if err != nil {
		return err
	}

	defer release()

	clientIDs, err := newClientCerts(scenarios)
	if err != nil {
		return err
	}

	defer clientIDs.close()

	opts := options{
		atOnce:       *short,
		headless:     *headless,
		samples:      *samples,
		samplesOf:    samplesOf,
		timeout:      *timeout,
		out:          *out,
		summary:      *summary,
		ca:           ca,
		cert:         cert,
		scenarios:    scenarios,
		h3LocalRoots: *h3LocalRoots,
		addr:         addr.String(),
		clients:      clients,
		clientCerts:  clientIDs,
	}
	if slices.Contains(scenarios, server.DefaultScenario) && opts.samplesFor(server.DefaultScenario) < 2 {
		log.Printf("warning: one sample of the default scenario cannot tell whether a browser shuffles its extensions; its capture says %q", profile.ExtensionOrderFixed)
	}

	if err := startDNSStub(ctx, addr, clients); err != nil {
		return err
	}

	proxied := slices.ContainsFunc(scenarios, func(sc *server.Scenario) bool {
		return sc.Proxy != ""
	})
	if proxied && slices.ContainsFunc(browsers, func(b *browser.Browser) bool {
		return b.Shared
	}) {
		go func() {
			if err := servePAC(ctx); err != nil {
				log.Printf("PAC script on %s: %v", safariPACAddr, err)
			}
		}()
	}

	var skipped error
	if slices.ContainsFunc(scenarios, (*server.Scenario).NeedsAioquic) {
		if err := server.AioquicAvailable(ctx); err != nil {
			skipped = fmt.Errorf("skipped the scenarios serving HTTP/3 with aioquic: they need %w", err)
			log.Print(skipped)

			opts.scenarios = slices.DeleteFunc(slices.Clone(scenarios), (*server.Scenario).NeedsAioquic)
		}
	}

	failed := 0

	var hidden error
	for _, b := range browsers {
		bopts := opts
		refused := 0

		// Scenarios the browser cannot take (UnsupportedBy: SOCKS4a for a
		// Chromium browser, SOCKS4 and client certificates for Safari), or
		// where the browser's identity store or resolver cannot be
		// reached; before the proxy checks, which only the remaining
		// scenarios need.
		bopts.scenarios = slices.DeleteFunc(slices.Clone(opts.scenarios), func(sc *server.Scenario) bool {
			why := sc.UnsupportedBy(b.Name)
			if why == "" && sc.ClientCert() != "" && !b.OnIPhone() {
				why = clientCertRefusal(b)
			}

			if why == "" && sc.ResolvesHosts() && !b.OnIPhone() {
				why = resolveRefusal(b)
			}

			if why == "" {
				return false
			}

			log.Printf("%s: skipping scenario %s: %s", b.Name, sc.Name, why)

			refused++

			return true
		})

		if b.OnIPhone() {
			log.Printf("%s: %s on the iPhone must use %s as its DNS server and trust the capture CA (docs/capturing.md, Safari on an iPhone)", b.Name, browser.IOSApp(b.Name), addr)
		}

		mode := safariProxyNone
		viaProxy := slices.ContainsFunc(bopts.scenarios, func(sc *server.Scenario) bool {
			return sc.Proxy != ""
		})

		if b.Shared {
			mode = safariProxyConfig(ctx)
		}

		if b.Shared && viaProxy && mode == safariProxyNone {
			set, unset := safariSOCKS4Setup()
			log.Printf("%s: the system does not send %s to the capture proxy. Point the active network service at the tool's proxy script (an administrator's password), and turn it off after:\n"+
				"  sudo networksetup -setautoproxyurl <service> %s\n  sudo networksetup -setautoproxystate <service> off\n"+
				"(networksetup -listallnetworkservices lists services). The script proxies only *.test. For proxy credentials, use manual web and secure web proxies at %s with a password instead. "+
				"For the SOCKS4 scenarios, set the service's SOCKS proxy to %s as SOCKS4 instead (as an administrator at the Mac's screen; scutil --prefs, list /NetworkServices, gives <id>), and remove it after; the removal drops any SOCKS proxy the service had before, so note scutil --proxy first:\n  %s\n  %s",
				b.Name, b.Name, safariPACURL, safariHTTPProxy, safariSOCKSProxy, set, unset)

			failed++

			continue
		}

		if b.Shared && !dnsstub.ResolverInstalled() {
			log.Printf("%s: %s does not send *.test lookups to the capture tool, so %s cannot reach the capture hosts. Create it once:\n  %s",
				b.Name, dnsstub.ResolverFile, b.Name, dnsstub.InstallCommand)

			failed++

			continue
		}

		if b.Shared && !server.TrustedBySystem(cert, server.CaptureHost) {
			log.Printf("%s: the capture CA is not trusted, so %s would stop at a certificate warning. Trust it once (macOS asks for your password):\n"+
				"  security add-trusted-cert -r trustRoot -p ssl -k ~/Library/Keychains/login.keychain-db %q\n"+
				"It can only vouch for names under %s.", b.Name, b.Name, ca.CertPath, strings.Join(server.CADomains, " and "))

			failed++

			continue
		}

		// On Linux each run's profile trusts the CA (browser.Target.CAFile),
		// never the system.
		if capture.Chromium(b.Name) && runtime.GOOS != "linux" && slices.ContainsFunc(scenarios, (*server.Scenario).HTTP3) && !server.TrustedBySystem(cert, server.CaptureHost) {
			// http_network_transaction.cc processes Alt-Svc only when the
			// certificate verified without errors.
			log.Printf("%s: the capture CA is not trusted, so %s will ignore every Alt-Svc and never try HTTP/3 (--ignore-certificate-errors loads the page, but its certificate status keeps the error). Trust it as for Safari:\n"+
				"  security add-trusted-cert -r trustRoot -p ssl -k ~/Library/Keychains/login.keychain-db %q", b.Name, b.Name, ca.CertPath)
		}

		if mode == safariProxyManual {
			// A manual proxy sends SOCKS5 scenarios' URLs to the HTTP
			// proxy, so their samples could only time out.
			bopts.scenarios = slices.DeleteFunc(slices.Clone(bopts.scenarios), func(sc *server.Scenario) bool {
				if sc.Proxy != server.ProxySOCKS5 {
					return false
				}

				log.Printf("%s: skipping scenario %s: the system uses manual web proxies, which send everything to the HTTP proxy at %s. Use the proxy script for SOCKS5 scenarios:\n"+
					"  sudo networksetup -setautoproxyurl <service> %s", b.Name, sc.Name, safariHTTPProxy, safariPACURL)

				refused++

				return true
			})
		}

		if b.Shared {
			// Safari speaks SOCKS4 only through the SOCKS proxy setting,
			// which takes every URL the Mac loads: SOCKS4 scenarios run
			// with it and nothing else does.
			bopts.scenarios = slices.DeleteFunc(slices.Clone(bopts.scenarios), func(sc *server.Scenario) bool {
				socks4 := sc.Proxy == server.ProxySOCKS4 || sc.Proxy == server.ProxySOCKS4A
				if socks4 == (mode == safariProxySOCKS4) {
					return false
				}

				if socks4 {
					set, _ := safariSOCKS4Setup()
					log.Printf("%s: skipping scenario %s: Safari speaks SOCKS4 only through the system's SOCKS proxy setting as SOCKS4 (decision 0063); for a run of the SOCKS4 scenarios alone, set it (as an administrator at the Mac's screen; scutil --prefs, list /NetworkServices, gives <id>; it replaces any SOCKS proxy the service has, and removing it after does not bring that back, so note scutil --proxy first):\n  %s", b.Name, sc.Name, set)
				} else {
					log.Printf("%s: skipping scenario %s: the system sends every URL to the SOCKS4 proxy at %s, which serves only the SOCKS4 scenarios", b.Name, sc.Name, safariSOCKSProxy)
				}

				refused++

				return true
			})
		}

		if b.OnIPhone() {
			bopts.scenarios = slices.DeleteFunc(slices.Clone(bopts.scenarios), func(sc *server.Scenario) bool {
				why := sc.UnsupportedOnIOS()
				if why == "" && sc.Clicks() {
					why = b.IOSNoClicks()
				}

				if why == "" && b.Automated() {
					why = sc.AutomationDiffersOnIOS()
				}

				if why == "" {
					return false
				}

				log.Printf("%s: skipping scenario %s on the iPhone: %s", b.Name, sc.Name, why)

				refused++

				return true
			})
		}

		if err := captureBrowser(ctx, b, bopts); err != nil {
			log.Printf("%s: %v", b.Name, err)

			failed++

			if errors.Is(err, errHidden) {
				hidden = errHidden
			}
		} else if refused > 0 {
			failed++
		}
	}

	if failed > 0 {
		return errors.Join(fmt.Errorf("%d of %d browsers failed", failed, len(browsers)), hidden, skipped)
	}

	return skipped
}

// captureBrowser captures each scenario. Every scenario's first request is
// compared with the default scenario's: a browser that varies it with server
// behaviour is a finding. For the iPhone it asks for the Wi-Fi proxy
// setting each scenario needs when it changes. The browser's
// window must be visible before the first scenario. Safari on this Mac shows
// its pages in the user's own window, where anything can cover them, so it
// is checked after each scenario too, whose capture is dropped otherwise;
// the others are launched so that a covered window stays visible.
func captureBrowser(ctx context.Context, b *browser.Browser, opts options) error {
	phone := newIPhoneProxy(b, opts.addr)
	defer phone.finish()

	if !opts.headless && !b.OnIPhone() {
		if err := checkVisible(ctx, b, opts); err != nil {
			return err
		}
	}

	var base *capture.Capture
	for _, sc := range opts.scenarios {
		if err := phone.set(ctx, sc); err != nil {
			return fmt.Errorf("scenario %s: %w", sc.Name, err)
		}

		start := time.Now()

		remove, err := opts.clientCerts.install(ctx, b, sc)
		if err != nil {
			return fmt.Errorf("scenario %s: %w", sc.Name, err)
		}

		c, err := captureScenario(ctx, b, sc, opts)

		remove()

		if errors.Is(err, capture.ErrExists) {
			log.Printf("%s: scenario %s: %v; delete it to capture again", b.Name, sc.Name, err)

			continue
		}

		// Also after a failure, which a hidden window may explain.
		if b.Shared && !b.OnIPhone() && ctx.Err() == nil {
			err = errors.Join(err, checkVisible(ctx, b, opts))
		}

		if err != nil {
			return fmt.Errorf("scenario %s: %w", sc.Name, err)
		}

		if sc == server.DefaultScenario {
			base = c
			if !c.HasExtension(profile.ExtServerName) {
				log.Printf("%s: warning: no server_name in the ClientHello", c.Profile.Name)
			}

			f := capture.Compute(&c.Profile)
			log.Printf("%s: extension order %s across %d samples", c.Profile.Name, c.Profile.TLS.ExtensionOrder, opts.samplesFor(sc))
			log.Printf("%s: JA4 %s", c.Profile.Name, f.JA4)
			log.Printf("%s: Akamai %s", c.Profile.Name, f.Akamai)
		} else if _, _, multi := sc.MultiHost(); base != nil && !sc.HTTP1 && !sc.Plain && !multi {
			for _, d := range diff.Compare(&base.Profile, &c.Profile) {
				log.Printf("%s: scenario %s changes the first request: %s", c.Profile.Name, sc.Name, d)
			}
		}

		path, err := capture.Write(opts.out, c)
		if errors.Is(err, capture.ErrExists) {
			log.Printf("%s: %v; delete it to capture again", c.Profile.Name, err)

			continue
		}

		if err != nil {
			return err
		}

		log.Printf("%s: wrote %s", c.Profile.Name, path)

		if err := appendSummary(opts.summary, summaryLine{
			Browser:   b.Name,
			Scenario:  c.Scenario,
			Name:      c.Profile.Name,
			UserAgent: c.UserAgent(),
			Samples:   opts.samplesFor(sc),
			Seconds:   time.Since(start).Seconds(),
			File:      filepath.Base(path),
			Driver:    string(b.IOSDriver()),
		}); err != nil {
			return err
		}
	}

	return nil
}

// waits are the pages that mostly wait, for a timer of the browser's on an
// idle or broken connection: 22 to 73 s a sample, on any machine, in Edge
// 157's full capture of 2026-12-24.
var waits = []string{
	"h3-blackhole", "h3-broken", "h3-discovery", "h3-early", "h3-lowered",
	"h3-lowered-data", "h3-lowered-stream-data", "h3-lowered-streams",
	"h3-resume-table", "h3-too-early", "h3-v2", "h3-vn", "slow-idle",
	"websocket",
}

// atOnce is how many samples of sc are taken at once in b: every one of a
// page that mostly waits, short of a short one, since launching the browser
// is what loads the machine, and one where samples would share Safari, the
// phone, port 443 or the DNS answers of an ECH page.
func atOnce(b *browser.Browser, sc *server.Scenario, samples, short int) int {
	if b.Shared || b.OnIPhone() || sc.DefaultPort() || sc.ResolvesHosts() {
		return 1
	}

	// Off macOS, one of three Firefoxes at once often never finished its
	// page (Windows and WSL, 2026-12-26).
	if b.Name == "firefox" && runtime.GOOS != "darwin" {
		return 1
	}

	if slices.Contains(waits, sc.Name) {
		return samples
	}

	return short
}

func captureScenario(ctx context.Context, b *browser.Browser, sc *server.Scenario, opts options) (*capture.Capture, error) {
	n := opts.samplesFor(sc)
	samples := make([]*capture.Capture, n)

	group, ctx := errgroup.WithContext(ctx)
	group.SetLimit(atOnce(b, sc, n, opts.atOnce))

	take := func(i int) error {
		c, err := sample(ctx, b, sc, 0, opts)
		for retake := 1; retakeable(b, err) && retake <= maxRetakes; retake++ {
			log.Printf("%s: scenario %s, sample %d: %v; taking it again (%d of %d)", b.Name, sc.Name, i+1, err, retake, maxRetakes)

			c, err = sample(ctx, b, sc, time.Duration(retake)*retakeSettle, opts)
		}

		if err != nil {
			return fmt.Errorf("sample %d: %w", i+1, err)
		}

		if i == 0 {
			// The first sample names the capture: stop here if it exists
			// rather than after every sample.
			c.Identify(b.Named())

			if err := capture.CheckNew(opts.out, c); err != nil {
				return err
			}
		}

		samples[i] = c

		return nil
	}

	for i := range n {
		group.Go(func() error {
			if err := ctx.Err(); err != nil {
				return err
			}

			return take(i)
		})
	}

	if err := group.Wait(); err != nil {
		return nil, err
	}

	c, err := capture.Combine(samples)
	if err != nil {
		return nil, err
	}

	c.Identify(b.Named())

	return c, nil
}

// errPageMoved is a sample whose page left its navigation's connection before
// finishing. Chrome retires open connections when it rebuilds its certificate
// verifiers soon after launch, sometimes after chromeWarmup on a cold Mac.
// The sample is retaken, since the finishing connection lacks the navigation.
var errPageMoved = errors.New("the page moved to another connection before /done")

// maxRetakes is how many times a sample whose page moved, or whose browser
// exited before it was sent to the page (browser.ErrWarmupExit), or whose
// iPhone was away, is taken again, with a server of its own.
const maxRetakes = 2

// retakeSettle is how much longer each retake has a fresh Chromium profile
// settle: on a loaded Mac Chrome 159 retired its connections about 15 s
// after launch in all three samples and both retakes of slow-idle, and in
// none on an idle one (errPageMoved).
const retakeSettle = 20 * time.Second

func retakeable(b *browser.Browser, err error) bool {
	return errors.Is(err, errPageMoved) || errors.Is(err, browser.ErrWarmupExit) || errors.Is(err, browser.ErrShields) || errors.Is(err, browser.ErrPhoneAway) ||
		errors.Is(err, errNoRequest) && (b.IOSDriver() == browser.IOSDevicectl || !b.Shared && !b.OnIPhone())
}

// errNoRequest is a sample whose page did not finish in time. On an iPhone
// devicectl opens, the phone may have locked or left the Wi-Fi, or the
// browser not opened the URL (Firefox after a redirect loop), so the sample
// is retaken there; and in a browser launched for the sample, which on a
// loaded machine now and then never finishes.
var errNoRequest = errors.New("no finished page")

// tcpPort returns the port of ln, a TCP listener.
func tcpPort(ln net.Listener) (int, error) {
	a, ok := ln.Addr().(*net.TCPAddr)
	if !ok {
		return 0, fmt.Errorf("listener on %v is not TCP", ln.Addr())
	}

	return a.Port, nil
}

// sample runs a fresh capture server answering as sc, sends the browser to
// it, and returns the first complete capture from that browser.
func sample(ctx context.Context, b *browser.Browser, sc *server.Scenario, settle time.Duration, opts options) (*capture.Capture, error) {
	ln, pc, err := listen(ctx, opts.addr, sc.HTTP3() && !sc.DefaultPort())
	if err != nil {
		return nil, err
	}

	if sc.HTTP3() && sc.DefaultPort() {
		// The page is on https://'s default port, and Chrome 157 took
		// no Alt-Svc naming the TLS port's twin for it (ech-h3, 2026-11-09:
		// no QUIC at all): QUIC is served on UDP 443, which Alt-Svc names.
		if pc, err = listenUDP443(ctx, opts.addr); err != nil {
			_ = ln.Close()

			return nil, fmt.Errorf("scenario %s needs UDP port 443: %w", sc.Name, err)
		}
	}

	// A replayed page opens a connection per host, each handing over a
	// capture; the buffer holds them all so the one asking for /done is
	// never dropped.
	captures := make(chan *capture.Capture, 1024)
	srv := &server.Server{
		Scenario: sc,
		TLSConfig: &tls.Config{
			Certificates: []tls.Certificate{
				opts.cert,
			},
		},
		IssueCert: func(hosts []string) (tls.Certificate, error) {
			return opts.ca.Issue(hosts, time.Now())
		},
		OnCapture: func(c *capture.Capture) {
			select {
			case captures <- c:
			default:
			}
		},
		// A connection ended by a server error yields a truncated trace;
		// say so rather than let it pass as browser behaviour.
		Logf: func(format string, args ...any) {
			log.Printf("%s: server: "+format, append([]any{b.Name}, args...)...)
		},
		PacketConn: pc,
	}

	if opts.clientCerts != nil {
		srv.ClientCAs = opts.clientCerts.set.Pool()
	}

	// Behind a proxy the browser never dials this port, but the URL names
	// it, so CONNECT and SOCKS requests carry a real-looking one.
	port, err := tcpPort(ln)
	if err != nil {
		_ = ln.Close()
		return nil, err
	}

	var (
		px        *proxy.Proxy
		proxyURL  *url.URL
		pln       net.Listener
		plainPort int
	)

	if sc.Proxy != "" {
		addr := "127.0.0.1:0"

		switch {
		case b.Shared:
			// Safari reaches the proxy the system's PAC script names.
			addr, port = safariProxyListen(sc, port)
		case b.OnIPhone():
			// The iPhone reaches the proxy its Wi-Fi settings name.
			addr = iphoneProxyAddr(opts.addr)
		}

		if pln, err = (&net.ListenConfig{}).Listen(ctx, "tcp", addr); err != nil {
			_ = ln.Close()
			return nil, err
		}

		px = &proxy.Proxy{
			// Only the capture hosts; a browser's background traffic is refused.
			Allow: func(host string) bool {
				return strings.HasSuffix(host, ".test") || host == "127.0.0.1"
			},
			Plain: sc.Plain,
			// Safari uses the system's proxy, which with a manual proxy
			// carries everything the Mac (or the iPhone) sends.
			PassThrough: b.Shared || b.OnIPhone(),
			Port:        port,
			Clients:     opts.clients,
		}
		if sc.ProxyAuth {
			px.Auth = server.ProxyAuthorization()
		}

		px.Logf = func(format string, args ...any) {
			log.Printf("%s: proxy: "+format, append([]any{b.Name}, args...)...)
		}
		proxyURL = &url.URL{
			Scheme: sc.Proxy,
			Host:   pln.Addr().String(),
		}

		if sc.Proxy == server.ProxyHTTPS {
			// The browser checks the proxy's certificate: one from the
			// capture CA for the name it maps to the proxy's address.
			proxyPort, err := tcpPort(pln)

			var cert tls.Certificate
			if err == nil {
				cert, err = opts.ca.Issue([]string{server.ProxyHost}, time.Now())
			}

			if err != nil {
				_ = ln.Close()
				_ = pln.Close()

				return nil, err
			}

			px.TLS = &tls.Config{
				Certificates: []tls.Certificate{
					cert,
				},
				NextProtos: sc.ProxyNextProtos(),
				MinVersion: tls.VersionTLS12,
			}
			proxyURL.Host = net.JoinHostPort(server.ProxyHost, strconv.Itoa(proxyPort))
		}

		_ = ln.Close()
		ln = px.Listener()
	}

	if sc.PlainPort() {
		// The page's http:// URLs name a second port, which answers no
		// TLS; every host resolves to this address on either port.
		if srv.PlainListener, err = (&net.ListenConfig{}).Listen(ctx, "tcp", net.JoinHostPort(opts.addr, "0")); err != nil {
			_ = ln.Close()
			return nil, err
		}

		if plainPort, err = tcpPort(srv.PlainListener); err != nil {
			_ = ln.Close()
			_ = srv.PlainListener.Close()

			return nil, err
		}

		if px != nil {
			// Behind the proxy the port is only named: the proxy hands
			// what is for it to the server's plain side.
			px.PlainPort = plainPort
			_ = srv.PlainListener.Close()
			srv.PlainListener = px.PlainListener()
		}

		log.Printf("%s: plain HTTP on port %d", b.Name, plainPort)
	}

	if sc.DefaultPort() {
		// The page names https://'s default port, which a browser drops
		// and dials: 443 here hands each connection to the TLS port.
		// macOS lets a user bind a port below 1024 only on every address;
		// with addr on loopback, forward turns away every other peer.
		var only netip.Addr

		dln, err := (&net.ListenConfig{}).Listen(ctx, "tcp", net.JoinHostPort(opts.addr, "443"))
		if err != nil {
			if dln, err = (&net.ListenConfig{}).Listen(ctx, "tcp", ":443"); err == nil {
				only, err = netip.ParseAddr(opts.addr)
			}
		}

		if err != nil {
			_ = ln.Close()

			return nil, fmt.Errorf("scenario %s needs port 443: %w", sc.Name, err)
		}

		defer func() {
			_ = dln.Close()
		}()

		go forward(ctx, dln, ln.Addr().String(), only)
	}

	serveCtx, stopServer := context.WithCancel(ctx)
	served, proxied := make(chan struct{}), make(chan struct{})

	if px != nil {
		go func() {
			_ = px.Serve(serveCtx, pln)

			close(proxied)
		}()
	} else {
		close(proxied)
	}

	go func() {
		_ = srv.Serve(serveCtx, ln)

		close(served)
	}()

	defer func() {
		stopServer()
		<-served
		<-proxied
	}()

	t := browser.Target{
		Host:       server.CaptureHost,
		Addr:       opts.addr,
		Port:       port,
		CertSHA256: sha256.Sum256(opts.cert.Certificate[0]),
		CAFile:     opts.ca.CertPath,
		Proxy:      proxyURL,
		Plain:      sc.Plain,
		Scenario:   sc.Name,
		Settle:     settle,
		ClientCert: opts.clientCerts.target(sc),
	}
	if sc.ProxyAuth {
		t.ProxyAuth = url.UserPassword(server.ProxyUser, server.ProxyPassword)
	}

	if sc.HTTP3() {
		t.H3LocalRoots = opts.h3LocalRoots
	}

	if sc.Clicks() {
		t.ClickTitle = server.ClickTitle
	}

	if sc.ResolvesHosts() {
		// The page is on https://'s default port, whose HTTPS records
		// the browser looks up (port 443 forwards here: DefaultPort).
		t.Resolve = true
		t.Port = 443

		resolving.Store(srv)

		defer resolving.Store(nil)

		if b.UsesDoH() {
			if t.DoH, err = serveDoH(serveCtx, opts); err != nil {
				return nil, err
			}
		}
	}

	timeout := opts.timeout
	hosts, length, multi := sc.MultiHost()

	if multi {
		t.Host = hosts[0]
		t.Hosts = hosts[1:]
		t.HostCerts = true
		t.Path = sc.StartPath()

		timeout += length
	}

	if sc.StartsPlain() {
		// The page starts at http:// on its plain port.
		t.Plain = true
		t.Port = plainPort
	}

	if b.Shared && t.ProxyAuth != nil {
		// Nothing can answer Safari's login dialog but a person.
		log.Printf("%s: when asked for proxy credentials, type user %q, password %q", b.Name, server.ProxyUser, server.ProxyPassword)

		timeout += 2 * time.Minute
	}

	if prompt := browser.IOSPrompt(b.Name, sc.Name); prompt != "" {
		// Nothing can answer the browser's question but a person at the
		// phone.
		log.Printf("%s: someone at the iPhone: %s", b.Name, prompt)

		timeout += 2 * time.Minute
	}

	conditions := b.Conditions(t)
	for _, c := range conditions {
		log.Printf("%s: condition: %s", b.Name, c)
	}

	if b.OpenedByHand() {
		timeout += 2 * time.Minute

		log.Printf("%s: open this URL in %s on the iPhone, typed or pasted into the address bar (waiting %s):\n\n    %s\n", b.Name, browser.IOSApp(b.Name), timeout, b.URL(t))

		if t.ClickTitle != "" {
			log.Printf("%s: tap the middle of each page that asks for a tap (its title is %q)", b.Name, t.ClickTitle)
		}
	} else {
		log.Printf("%s: opening %s", b.Name, b.URL(t))
	}

	session, err := b.Open(ctx, t, opts.headless)
	if err != nil {
		return nil, err
	}

	c, err := await(ctx, b, captures, timeout, multi)
	if err != nil && b.OnIPhone() && ctx.Err() == nil && !errors.Is(err, errPageMoved) {
		log.Printf("%s: is the iPhone on the Mac's network with %s as its only DNS server, and the capture CA fully trusted there?", b.Name, opts.addr)
	}

	closeSession := session.Close
	if sc.QuitsBrowser() {
		closeSession = func() error {
			start := time.Now()
			err := session.Quit(quitGrace)

			log.Printf("%s: quit in %s", b.Name, time.Since(start).Round(time.Millisecond))

			return err
		}
	}

	if closeErr := closeSession(); closeErr != nil {
		log.Printf("%s: cleaning up: %v", b.Name, closeErr)
	}

	if c != nil && c.Page != nil && sc.QuitsBrowser() {
		// The browser's last datagrams are on their way to the server.
		time.Sleep(quitSettle)

		c.Page.QUIC = srv.RecordedQUIC()
	}

	if c != nil && px != nil {
		c.Proxy = px.Requests()
		c.ProxyTLS = px.TLSConns()
	}

	if c != nil && len(conditions) > 0 {
		if t.H3LocalRoots {
			// A capture under other conditions is another capture.
			c.Scenario += "." + localRootsSuffix
		}

		if c.Page != nil {
			c.Page.Conditions = conditions
		}
	}

	if c != nil && b.IOSDriver() != "" {
		c.SetDriver(string(b.IOSDriver()))
	}

	return c, err
}

// quitGrace is how long a QuitsBrowser scenario's browser has to exit
// before it is killed, and quitSettle how long its last datagrams have to
// reach the server after it has.
const (
	quitGrace  = 10 * time.Second
	quitSettle = 500 * time.Millisecond
)

// localRootsSuffix names the captures taken with -h3-local-roots.
const localRootsSuffix = "local-roots"

// listen opens the capture server's TCP listener on a free port of addr
// and, for a scenario serving HTTP/3, a UDP socket on the same port number,
// since Alt-Svc's h3=":port" names it.
func listen(ctx context.Context, addr string, udp bool) (net.Listener, net.PacketConn, error) {
	for range 20 {
		ln, err := (&net.ListenConfig{}).Listen(ctx, "tcp", net.JoinHostPort(addr, "0"))
		if err != nil {
			return nil, nil, err
		}

		if !udp {
			return ln, nil, nil
		}

		pc, err := (&net.ListenConfig{}).ListenPacket(ctx, "udp", ln.Addr().String())
		if err == nil {
			return ln, pc, nil
		}

		// The port is taken for UDP; try another.
		_ = ln.Close()
	}

	return nil, nil, errors.New("no port free for both TCP and UDP")
}

// listenUDP443 opens UDP port 443 on addr or, where a user may bind it only
// on every address (macOS, as forward's TCP 443), on every address, then
// keeping only datagrams from loopback if addr is loopback.
func listenUDP443(ctx context.Context, addr string) (net.PacketConn, error) {
	pc, err := (&net.ListenConfig{}).ListenPacket(ctx, "udp", net.JoinHostPort(addr, "443"))
	if err == nil {
		return pc, nil
	}

	if pc, err = (&net.ListenConfig{}).ListenPacket(ctx, "udp", ":443"); err != nil {
		return nil, err
	}

	only, err := netip.ParseAddr(addr)
	if udp, ok := pc.(*net.UDPConn); ok && err == nil && only.IsLoopback() {
		return &loopbackUDP{
			UDPConn: udp,
		}, nil
	}

	return pc, nil
}

// loopbackUDP is a UDP socket bound to every address that drops every
// datagram from a peer not on loopback.
type loopbackUDP struct {
	*net.UDPConn
}

func (l *loopbackUDP) ReadFrom(p []byte) (int, net.Addr, error) {
	for {
		n, addr, err := l.UDPConn.ReadFrom(p)
		if err != nil {
			return n, addr, err
		}

		if u, ok := addr.(*net.UDPAddr); ok && u.IP.IsLoopback() {
			return n, addr, nil
		}
	}
}

// forward hands every connection ln accepts to a connection of its own to
// addr, until ln is closed. With only a loopback address, a peer not on
// loopback is turned away.
func forward(ctx context.Context, ln net.Listener, addr string, only netip.Addr) {
	for {
		in, err := ln.Accept()
		if err != nil {
			return
		}

		if only.IsLoopback() {
			if peer, err := netip.ParseAddrPort(in.RemoteAddr().String()); err != nil || !peer.Addr().Unmap().IsLoopback() {
				_ = in.Close()

				continue
			}
		}

		go func() {
			defer func() {
				_ = in.Close()
			}()

			out, err := (&net.Dialer{}).DialContext(ctx, "tcp", addr)
			if err != nil {
				return
			}

			defer func() {
				_ = out.Close()
			}()

			go func() {
				_, _ = io.Copy(out, in)

				if tc, ok := out.(*net.TCPConn); ok {
					_ = tc.CloseWrite()
				}
			}()

			_, _ = io.Copy(in, out)
		}()
	}
}

// await returns the first complete capture from browser b, skipping other
// browsers and hello-only captures. Only the connection asking for /done
// carries a multi-host page.
func await(ctx context.Context, b *browser.Browser, captures <-chan *capture.Capture, timeout time.Duration, page bool) (*capture.Capture, error) {
	name := b.Name
	agent, platform := b.Agent()
	deadline := time.After(timeout)

	for {
		select {
		case c := <-captures:
			if !c.Complete() {
				// Usually a rejected certificate: the browser sent a ClientHello
				// and gave up. Logged because it is the first thing to check
				// when a browser times out.
				log.Printf("%s: a connection ended without a request (ALPN %q)", name, c.Protocol)

				continue
			}

			if browserName, _, uaPlatform := capture.ParseUserAgent(c.UserAgent()); browserName != agent || platform != "" && uaPlatform != platform {
				continue
			}

			if page && !c.Finished {
				continue
			}

			if c.Trace != nil && !c.Finished {
				// The connection ended before the page asked for /done, so
				// its trace stops partway; the page carries on elsewhere.
				paths := make([]string, 0, len(c.Trace.Requests))
				for _, r := range c.Trace.Requests {
					paths = append(paths, r.Path)
				}

				frames := c.Trace.Frames[max(0, len(c.Trace.Frames)-6):]
				last := make([]string, len(frames))

				for i, f := range frames {
					last[i] = fmt.Sprintf("%s@%d+%dms", f.Type, f.Stream, f.Millis)
				}

				log.Printf("%s: an HTTP/2 connection ended before /done after %v; its last frames: %s; waiting for the rest",
					name, paths, strings.Join(last, " "))

				continue
			}

			if len(c.H1) > 0 && !c.Finished {
				// One of the page's HTTP/1.1 connections; the one that asks
				// for /done carries the whole page load.
				continue
			}

			if !page && c.Trace != nil && len(c.Trace.Requests) > 0 && c.Trace.Requests[0].Path != "/" {
				// The connection that finished the page did not carry its
				// navigation (errPageMoved).
				return nil, fmt.Errorf("%w: the connection that finished it starts with %s", errPageMoved, c.Trace.Requests[0].Path)
			}

			return c, nil

		case <-deadline:
			return nil, fmt.Errorf("%w within %s", errNoRequest, timeout)
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
}

// scenarioEntry splits a -scenarios entry into its name and sample count
// (zero: -samples).
func scenarioEntry(entry string) (string, int, error) {
	name, count, ok := strings.Cut(entry, ":")
	if !ok {
		return name, 0, nil
	}

	n, err := strconv.Atoi(count)
	if err != nil || n < 1 {
		return "", 0, fmt.Errorf("-scenarios %q: samples must be a positive number", entry)
	}

	return name, n, nil
}

// scenariosNamed resolves a -scenarios entry: a built-in scenario,
// replay-<site> for pages/<site>.json, or replay for every page there.
func scenariosNamed(name, pages string) ([]*server.Scenario, error) {
	var files []string
	switch {
	case name == "replay":
		var err error
		if files, err = filepath.Glob(filepath.Join(pages, "*.json")); err != nil {
			return nil, err
		}

		if len(files) == 0 {
			return nil, fmt.Errorf("no page shapes in %s", pages)
		}

	case strings.HasPrefix(name, "replay-"):
		files = []string{
			filepath.Join(pages, strings.TrimPrefix(name, "replay-")+".json"),
		}

	default:
		sc, err := server.ScenarioByName(name)
		if err != nil {
			return nil, err
		}

		return []*server.Scenario{
			sc,
		}, nil
	}

	out := make([]*server.Scenario, 0, len(files))
	for _, f := range files {
		p, err := pageshape.Load(f)
		if err != nil {
			return nil, err
		}

		sc, err := server.Replay(p)
		if err != nil {
			return nil, err
		}

		log.Print(sc.Doc)

		out = append(out, sc)
	}

	return out, nil
}
