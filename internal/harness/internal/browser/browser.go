// Package browser launches real release builds of Chrome, Edge, Brave,
// Firefox and Safari against the capture server, and sends Safari, Chrome
// or Firefox on an iPhone to it.
package browser

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/netip"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Target is the capture server browsers connect to.
type Target struct {
	// Host is the capture hostname, under .test, so browsers send
	// server_name. Chrome, Edge, Brave and Firefox map it to Addr themselves;
	// Safari resolves it through the capture tool's DNS stub.
	Host string
	// Addr is the address the capture hosts resolve to and the server
	// listens on: 127.0.0.1, or this machine's address on the network for
	// a browser on another device (cmd/capture -listen).
	Addr string
	Port int
	// Hosts are the other hostnames a replayed page reaches, all served
	// on Port.
	Hosts []string
	// HostCerts says the server gives each host its own certificate from
	// the capture CA, so Firefox trusts the system roots instead of an
	// exception for CertSHA256.
	HostCerts bool
	// CertSHA256 is the SHA-256 of the server certificate (DER), which Firefox
	// is told to accept.
	CertSHA256 [32]byte
	// CAFile is the capture CA's PEM certificate. On Linux each run's
	// profile trusts it (trustInProfile), as the system roots do on macOS
	// (by hand, once) and Windows (for the run).
	CAFile string
	// Proxy, when set, is the proxy the browser goes through
	// ("http://127.0.0.1:port", "socks5://…", "socks4://…", "socks4a://…",
	// or "https://<name>:port", a TLS proxy whose name the browser maps to
	// Loopback; server.Scenario.Proxy is the scheme).
	Proxy *url.URL
	// Plain sends the browser to http:// instead of https://.
	Plain bool
	// Path is the start URL's path; "" for "/".
	Path string
	// Settle is how much longer than usual a fresh Chromium profile waits
	// before the page (chromeWarmup).
	Settle time.Duration
	// Scenario is the capture scenario's name, for a browser launched
	// otherwise for some scenarios (Chrome and Firefox on an iPhone
	// restart for iosRedirectRestarts).
	Scenario string
	// ProxyAuth, when set, are the credentials the browser answers proxy
	// challenges with, as a user typing them into the login dialog.
	ProxyAuth *url.Userinfo
	// H3LocalRoots lets Chromium and Firefox use QUIC with a certificate
	// from a root not built in, as the capture CA's. It is a capture
	// condition; see decision 0026.
	H3LocalRoots bool
	// ClickTitle, when set, has the tool click the middle of every page
	// with this title, once per URL, so the page gets user activation.
	// Safari needs Accessibility access for it.
	ClickTitle string
	// ClientCert, when set, is the identity the browser holds for a server
	// asking for a client certificate: Firefox imports it into its
	// profile's own certificate database (on Windows it reads the user's
	// store instead, where the capture tool put it), as the Chromium browsers do
	// on Linux; on macOS and Windows they read the system's store, where
	// the capture tool put it for the scenario.
	ClientCert *ClientIdentity
	// Resolve has the browser look Host and Hosts up in DNS instead of
	// mapping them to Addr, so it sees their HTTPS records (the ech
	// scenario): through DoH where UsesDoH says so, otherwise (Firefox and
	// Safari on macOS) through the system's resolver, which sends *.test
	// to the capture tool's DNS stub.
	Resolve bool
	// DoH is the DNS-over-HTTPS template a browser that UsesDoH resolves
	// with when Resolve is set ("https://<DoHHost>:port/dns-query{?dns}"):
	// the Chromium browsers in secure mode, Firefox TRR-only. Its host is
	// mapped to Addr.
	DoH string
	// debugPort is Firefox's remote debugging port, for ProxyAuth or
	// ClickTitle.
	debugPort int
}

// DoHHost is the name of the capture tool's DNS-over-HTTPS endpoint
// (Target.DoH).
const DoHHost = "doh.mimicry.test"

// mapped are the hosts the browser maps to Addr itself: every capture
// host, unless the browser looks them up (Resolve).
func (t Target) mapped() []string {
	if t.Resolve {
		return nil
	}

	return append([]string{t.Host}, t.Hosts...)
}

// Loopback is Target.Addr unless the capture tool serves the network.
const Loopback = "127.0.0.1"

// h3UnusedPort is the port of the origins Chromium forces QUIC on: one the
// page never uses, so nothing is forced but the hosts may use a local root.
const h3UnusedPort = 1

// Conditions describes, with reasons, what b changes from its defaults for
// t beyond host mapping and certificate acceptance. A capture records them.
func (b *Browser) Conditions(t Target) []string {
	var conditions []string

	if t.Resolve && chromium(b.Name) {
		conditions = append(conditions, "dns_over_https.mode=secure, dns_over_https.templates="+t.DoH+" (Local State): Chrome on macOS with a resolver for *.test (/etc/resolver/test, the capture tool's DNS stub) resolves through the system's getaddrinfo, which looks up no HTTPS records (Chrome 157: A and AAAA only, then GREASE ECH); with secure DNS it asks its DoH server for HTTPS records and uses their ECH configs")
	}

	if t.Resolve && b.Name == "firefox" && b.UsesDoH() {
		conditions = append(conditions, "network.trr.mode=3, network.trr.uri="+firefoxTRRURI(t)+", network.trr.bootstrapAddr="+t.Addr+", network.trr.allow-rfc1918=true, network.trr.confirmationNS=skip: off macOS the capture tool changes nothing in the system's DNS, so nothing sends *.test to its DNS stub; Firefox resolves through its own DoH client (TRR) only, at the capture tool's DoH endpoint, which answers the hosts' A and HTTPS records (their ECH configs); bootstrapAddr is the endpoint's address, allow-rfc1918 accepts its loopback answers (TRR refuses them otherwise), and confirmation is skipped because the endpoint answers names under .test only")
	}

	if b.Name == "firefox" {
		conditions = append(conditions, "network.captive-portal-service.enabled=false: Firefox's check for a login page at startup closes every open connection, the page's too (decision 0072)")
	}

	if !t.H3LocalRoots {
		return conditions
	}

	switch {
	case chromium(b.Name):
		return append(conditions,
			"--origin-to-force-quic-on="+chromeQUICOrigins(t)+": Chrome refuses a QUIC certificate not issued by a known root (ERR_QUIC_CERT_ROOT_NOT_KNOWN, net/quic/crypto/proof_verifier_chromium.cc) unless its host is among these origins' hosts; it forces QUIC only on these origins, whose port the page never uses, so HTTP/3 is still discovered through Alt-Svc",
		)

	case b.Name == "firefox":
		if t.withoutHappyEyeballs() {
			conditions = append(conditions, "network.http.happy_eyeballs_enabled=false: Firefox's Happy Eyeballs opens and drops a QUIC connection beside nearly every request, using up the host's session (decision 0072)")
		}

		return append(conditions,
			`network.http.http3.disable_when_third_party_roots_found=false: Firefox abandons an HTTP/3 connection whose certificate chain ends at a root that is not built in (Http3Session::Authenticated), as the capture CA's, trusted through security.enterprise_roots.enabled`,
		)
	}

	return conditions
}

// chromeQUICOrigins are the origins of --origin-to-force-quic-on for t:
// every capture host on h3UnusedPort.
func chromeQUICOrigins(t Target) string {
	hosts := append([]string{t.Host}, t.Hosts...)
	origins := make([]string, len(hosts))

	for i, h := range hosts {
		origins[i] = h + ":" + strconv.Itoa(h3UnusedPort)
	}

	return strings.Join(origins, ",")
}

func (t Target) url(host string) string {
	scheme := "https://"
	if t.Plain {
		scheme = "http://"
	}

	path := t.Path
	if path == "" {
		path = "/"
	}

	return scheme + host + ":" + strconv.Itoa(t.Port) + path
}

// proxyHost is the name of t's proxy that the browser maps to Loopback,
// "" when the proxy is an address.
func (t Target) proxyHost() string {
	if t.Proxy == nil {
		return ""
	}

	if _, err := netip.ParseAddr(t.Proxy.Hostname()); err == nil {
		return ""
	}

	return t.Proxy.Hostname()
}

// trustsCA says the browser checks a certificate from the capture CA, not
// only the server's: the server gives each host its own (HostCerts), or
// the proxy is reached over TLS. Firefox then trusts the CA (in the
// system's roots, or on Linux its profile's) instead of an exception for
// CertSHA256.
func (t Target) trustsCA() bool {
	return t.HostCerts || t.Proxy != nil && t.Proxy.Scheme == "https"
}

// Browser is a browser that can be launched against a Target: one installed
// here, or one on an iPhone (IOS).
type Browser struct {
	// Name is how cmd/capture's -browsers names it; capture.ParseUserAgent
	// names its user agent as Agent says.
	Name string
	// Path is the executable, used where there is no App.
	Path string
	// App is the macOS application bundle. When set, the browser is launched
	// through open(1) as its own application: as a child process it inherits
	// our privacy restrictions, and Firefox exits.
	App string
	// Shared marks a browser that cannot run a separate instance or profile:
	// it opens a tab in the user's own window. Only Safari.
	Shared bool
	// prepare writes any profile files into dir and returns the arguments.
	prepare func(dir string, t Target, headless bool) ([]string, error)
	// warmup, when set, starts the browser on about:blank and hands it the
	// capture URL this much later through a second invocation of binary.
	warmup time.Duration
	binary string
	// ios, when set, is a browser on an iPhone reached over the network.
	ios *iosBrowser
}

// chromium reports whether the browser named name is Chrome, Edge or
// Brave, which share Chromium's launch flags, CDP driving and network
// stack: the same test as capture.Chromium, kept here so this package
// imports nothing of the module's (its depguard rule).
func chromium(name string) bool {
	return name == "chrome" || name == "edge" || name == "brave"
}

// UsesDoH reports whether b looks a Resolve target's hosts up through
// Target.DoH: the Chromium browsers everywhere, and Firefox off macOS,
// where nothing sends the system's lookups of *.test to the capture
// tool's DNS stub.
func (b *Browser) UsesDoH() bool {
	return chromium(b.Name) || b.Name == "firefox" && runtime.GOOS != "darwin"
}

// chromeAgent are the browsers whose user agent is Chrome's, word for word:
// Brave's (decision 0067). capture.ParseUserAgent names them chrome, so a
// capture of one is named after the browser launched (Named).
var chromeAgent = map[string]bool{
	"brave": true,
}

// chromeWarmup is how long a fresh Chrome profile settles before the capture
// page. In its first seconds it rebuilds its certificate verifiers and marks
// every open connection as going away (net log: CERT_VERIFY_PROC_CREATED),
// which a long-running Chrome never does.
const chromeWarmup = 5 * time.Second

// Apps are builds Find uses instead of the installed browsers, by name:
// an application bundle on macOS, the executable on Windows, the launcher
// on Linux. The capture tools' -app sets them (SetApp): a build fetched
// for a capture (internal/dist), or another one (Chrome for Testing).
var Apps = map[string]string{}

// SetApp parses -app's name=path into Apps.
func SetApp(s string) error {
	name, path, ok := strings.Cut(s, "=")
	if !ok || path == "" || name == "safari" || !chromium(name) && name != "firefox" {
		return fmt.Errorf("-app %q: want chrome, edge, brave or firefox, '=', and the build's path", s)
	}

	Apps[name] = path

	return nil
}

// DataDir is where the browsers' throwaway profile directories are made;
// "" is the system's temporary directory. On Windows the browser runs in the
// console user's session and the capture tool reads the profile from an
// ssh session, so cmd/capture puts it under the run's directory.
var DataDir string

// URL is where b goes for t.
func (b *Browser) URL(t Target) string {
	return t.url(t.Host)
}

// Agent is the browser and platform capture.ParseUserAgent finds in b's
// user agent; platform "" is any. Brave's is chrome.
func (b *Browser) Agent() (name, platform string) {
	if b.ios != nil {
		return b.ios.app.agent, "ios"
	}

	if chromeAgent[b.Name] {
		return "chrome", ""
	}

	return b.Name, ""
}

// Named is the browser a capture of b is named after where its user agent
// cannot tell (Brave's is Chrome's), "" where the user agent names it
// (capture.Capture.Identify).
func (b *Browser) Named() string {
	if chromeAgent[b.Name] {
		return b.Name
	}

	return ""
}

// Session is a running browser.
type Session struct {
	proc *os.Process
	dir  string
	app  bool
	// release frees what the platform's launch holds beyond the process
	// (Windows: its scheduled task); nil when there is nothing.
	release func() error
	done    chan struct{}
	// tabURL is set for a shared browser: Close closes its tabs on this URL
	// rather than stopping the user's browser.
	tabURL string
	// devtools is the debugging connection answering proxy challenges,
	// clicker the one clicking (Target.ClickTitle).
	devtools io.Closer
	clicker  io.Closer
	// device marks a session on another device, which Close leaves alone
	// but for remote, the WebDriver session when there is one.
	device bool
	remote io.Closer
	// output keeps the end of what a browser started as a child process
	// wrote (Linux), for ErrWarmupExit; nil elsewhere.
	output *tailWriter
}

// tailWriter keeps the last tailBytes written to it.
type tailWriter struct {
	mu  sync.Mutex
	buf []byte
}

// tailBytes is how much of a browser's output tailWriter keeps.
const tailBytes = 2048

func (w *tailWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	w.buf = append(w.buf, p...)
	if over := len(w.buf) - tailBytes; over > 0 {
		w.buf = append(w.buf[:0], w.buf[over:]...)
	}

	return len(p), nil
}

// String is what was kept, trimmed.
func (w *tailWriter) String() string {
	if w == nil {
		return ""
	}

	w.mu.Lock()
	defer w.mu.Unlock()

	return strings.TrimSpace(string(w.buf))
}

// Open launches b on t. Chrome, Edge, Brave and Firefox get a new profile directory
// and their own instance; headless hides their windows. Safari opens a tab
// in the user's own window, ignores headless, and must trust the server's
// certificate. A browser on an iPhone is sent to t by its driver.
func (b *Browser) Open(ctx context.Context, t Target, headless bool) (*Session, error) {
	// Safari takes its proxy from the system PAC script and asks for proxy
	// credentials in a dialog, which someone at the screen fills in.
	if t.ProxyAuth != nil && t.ClickTitle != "" {
		return nil, errors.New("a capture both answering proxy challenges and clicking is not supported")
	}

	if b.ios != nil {
		return b.ios.open(ctx, b.URL(t), t)
	}

	if b.Shared {
		if t.ClickTitle != "" {
			if err := safariCanClick(ctx); err != nil {
				return nil, err
			}
		}

		url := b.URL(t)
		if err := exec.CommandContext(ctx, "open", "-a", b.App, url).Run(); err != nil { //nolint:gosec // the app is a known browser location
			return nil, fmt.Errorf("opening %s: %w", b.Name, err)
		}

		s := &Session{
			tabURL: url,
		}
		if t.ClickTitle != "" {
			s.clicker = safariClicker(ctx, t.ClickTitle)
		}

		return s, nil
	}

	dir, err := os.MkdirTemp(DataDir, "mimicry-"+b.Name+"-")
	if err != nil {
		return nil, err
	}

	// Firefox meets the proxy challenge on its first page, so with ProxyAuth
	// it starts on about:blank and is navigated once the intercept is set.
	bidi := t.ProxyAuth != nil && b.Name == "firefox"
	if b.Name == "firefox" && (t.ProxyAuth != nil || t.ClickTitle != "") {
		if t.debugPort, err = freePort(); err != nil {
			_ = os.RemoveAll(dir)
			return nil, err
		}
	}

	args, err := b.prepare(dir, t, headless)
	if err != nil {
		_ = os.RemoveAll(dir)
		return nil, err
	}

	if err := trustInProfile(ctx, b, dir, t); err != nil {
		_ = os.RemoveAll(dir)
		return nil, err
	}

	if err := importClientCert(ctx, b, dir, t); err != nil {
		_ = os.RemoveAll(dir)
		return nil, err
	}

	if b.warmup > 0 || bidi {
		args = append(args, "about:blank")
	} else {
		args = append(args, b.URL(t))
	}

	s, err := b.start(ctx, dir, args)
	if err != nil {
		return nil, err
	}

	if t.ProxyAuth != nil {
		switch {
		case bidi:
			s.devtools, err = firefoxAuth(ctx, t.debugPort, b.URL(t), t.ProxyAuth)
		case chromium(b.Name):
			s.devtools, err = b.chromeAuth(ctx, s, dir, t.ProxyAuth)
		default:
			err = fmt.Errorf("%s cannot be given proxy credentials", b.Name)
		}

		if err != nil {
			_ = s.Close()
			return nil, err
		}
	}

	if b.warmup > 0 {
		// Behind the capture's proxy, or resolving through its DNS (Resolve),
		// both of which refuse every host but the run's, Brave cannot
		// download its filter lists: nothing to wait for.
		if err := b.handOff(ctx, s, dir, b.URL(t), b.warmup+t.Settle, t.Proxy == nil && !t.Resolve); err != nil {
			_ = s.Close()
			return nil, err
		}
	}

	if t.ClickTitle != "" {
		switch {
		case chromium(b.Name):
			s.clicker, err = chromeClicker(ctx, dir, t.Host, t.ClickTitle)
		case b.Name == "firefox":
			s.clicker, err = firefoxClicker(ctx, t.debugPort, t.ClickTitle)
		default:
			err = fmt.Errorf("%s cannot be clicked", b.Name)
		}

		if err != nil {
			_ = s.Close()
			return nil, err
		}
	}

	return s, nil
}

// ErrWarmupExit is a browser that exited before its warm-up ended, before
// it was sent to the page: Brave on Linux did (2026-11-09, "The platform
// failed to initialize") once the processes of its earlier samples, left
// running by its launcher script, had piled up; stop and reap now end
// them.
var ErrWarmupExit = errors.New("exited during its warm-up")

// chromeAuth is chromeAuth for session s, which stops waiting for the
// debugging port when the browser exits (ErrWarmupExit).
func (b *Browser) chromeAuth(ctx context.Context, s *Session, dir string, user *url.Userinfo) (io.Closer, error) {
	wait, stop := context.WithCancel(ctx)
	defer stop()

	go func() {
		select {
		case <-s.done:
			stop()
		case <-wait.Done():
		}
	}()

	c, err := chromeAuth(wait, dir, user)
	if err != nil {
		select {
		case <-s.done:
			return nil, b.exited(s)
		default:
		}
	}

	return c, err
}

// exited is the ErrWarmupExit of session s, whose browser exited, with the
// end of what it wrote where that was kept.
func (b *Browser) exited(s *Session) error {
	if out := s.output.String(); out != "" {
		return fmt.Errorf("%s %w; its output ended: %s", b.Name, ErrWarmupExit, out)
	}

	return fmt.Errorf("%s %w", b.Name, ErrWarmupExit)
}

// handOff waits out the warm-up, then passes url to the running instance by
// invoking the browser again on the same profile directory.
func (b *Browser) handOff(ctx context.Context, s *Session, dir, url string, warmup time.Duration, shields bool) error {
	select {
	case <-time.After(warmup):
	case <-s.done:
		return b.exited(s)
	case <-ctx.Done():
		return ctx.Err()
	}

	// A fresh Brave profile downloads its Shields filter lists as components
	// after launch, and until the engines have loaded them cross-site
	// sendBeacon goes out (decision 0067): the download takes a second or two
	// on some networks and machines, and longer than the warm-up on others,
	// so wait for the engines rather than for the clock.
	if b.Name == "brave" && shields {
		if err := b.waitShields(ctx, s, dir); err != nil {
			return err
		}
	}

	return b.handTo(ctx, dir, url)
}

// shieldsCaches are the files Brave's Shields writes under a profile's
// Default/adblock_cache once its two filter engines have loaded: the default
// engine (Brave Default Adblock Filters) and the additional one (Brave First
// Party Adblock Filters). AdBlockService writes each after the engine has
// loaded its filter set, so a file's presence means the rules are in force.
var shieldsCaches = []string{"engine0.dat", "engine1.dat"}

// shieldsWaitTimeout is how long waitShields waits for a fresh profile's
// Shield filter lists to load and block cross-site beacons.
const shieldsWaitTimeout = 30 * time.Second

// ErrShields is a fresh Brave profile whose Shields filter lists, which it
// downloads after launch, did not load in time.
var ErrShields = errors.New("Shields filter lists did not load") //nolint:staticcheck // Shields is a name

// waitShields waits until Brave's Shields filter engines have loaded their
// filter sets for the profile dir, or the browser exits, the context ends,
// or shieldsWaitTimeout passes.
func (b *Browser) waitShields(ctx context.Context, s *Session, dir string) error {
	timeout := time.NewTimer(shieldsWaitTimeout)
	defer timeout.Stop()

	tick := time.NewTicker(100 * time.Millisecond)
	defer tick.Stop()

	for !adblockEnginesLoaded(dir) {
		select {
		case <-s.done:
			return b.exited(s)
		case <-ctx.Done():
			return ctx.Err()
		case <-timeout.C:
			return fmt.Errorf("%s: %w within %s of the warm-up (no %v in %s)", b.Name, ErrShields, shieldsWaitTimeout, shieldsCaches, filepath.Join(dir, "Default", "adblock_cache"))
		case <-tick.C:
		}
	}

	return nil
}

// adblockEnginesLoaded reports whether every Shields engine cache in
// shieldsCaches exists under dir and is not empty.
func adblockEnginesLoaded(dir string) bool {
	for _, name := range shieldsCaches {
		fi, err := os.Stat(filepath.Join(dir, "Default", "adblock_cache", name))
		if err != nil || fi.Size() == 0 {
			return false
		}
	}

	return true
}

// Close stops the browser, killing it if it has not exited within five
// seconds, and removes its profile. For Safari it closes the capture tab; on
// an iPhone it ends the WebDriver session, if any.
func (s *Session) Close() error {
	return s.end(time.Second, false)
}

// Quit is Close for a browser asked to exit as a user quits it: only its
// main process is signalled, so its helpers (Chromium's network service)
// shut down as it tells them and send what they send to servers, and it
// has up to grace to exit before it is killed.
func (s *Session) Quit(grace time.Duration) error {
	return s.end(grace, true)
}

func (s *Session) end(grace time.Duration, mainOnly bool) error {
	var clickErr error
	if s.clicker != nil {
		clickErr = s.clicker.Close()
	}

	if s.devtools != nil {
		_ = s.devtools.Close()
	}

	return errors.Join(clickErr, s.quit(grace, mainOnly))
}

// quit closes Safari's capture tab, ends a device's WebDriver session, or
// stops the browser and removes its profile.
func (s *Session) quit(grace time.Duration, mainOnly bool) error {
	if s.device {
		if s.remote != nil {
			return s.remote.Close()
		}

		// Opened by hand: the tab on the phone is the maintainer's.
		return nil
	}

	if s.tabURL != "" {
		script := `tell application "Safari" to close (every tab of every window whose URL starts with "` + s.tabURL + `")`
		if out, err := exec.Command("osascript", "-e", script).CombinedOutput(); err != nil { //nolint:noctx,gosec // must run after the caller's context ends; the URL is ours
			return fmt.Errorf("closing the Safari tab: %w: %s", err, strings.TrimSpace(string(out)))
		}

		return nil
	}

	if mainOnly {
		s.stopMain()
	} else {
		s.stop(false)
	}

	// The profile is thrown away, so nothing is lost by insisting: Chrome,
	// Edge and Brave on Linux did not exit within five seconds, on every
	// launch.
	select {
	case <-s.done:
	case <-time.After(grace):
		s.stop(true)
		<-s.done
	}

	s.reap()

	// Helper processes (Chrome's renderers, Firefox's content processes) can
	// outlive the main one by a moment and keep writing to the profile.
	if s.app {
		for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); {
			if exec.Command("pgrep", "-f", s.dir).Run() != nil { //nolint:noctx,gosec // bounded by the loop; s.dir is our own temp directory
				break
			}

			time.Sleep(100 * time.Millisecond)
		}
	}

	var err error
	if s.release != nil {
		err = s.release()
	}

	return errors.Join(err, s.removeProfile())
}

func chromeArgs(dir string, t Target, headless bool) ([]string, error) {
	rules := make([]string, 0, 2+len(t.Hosts))
	for _, h := range t.mapped() {
		rules = append(rules, "MAP "+h+" "+t.Addr)
	}

	if h := t.proxyHost(); h != "" {
		rules = append(rules, "MAP "+h+" "+Loopback)
	}

	if t.Resolve {
		// Secure DNS from a fresh profile's Local State, read at launch;
		// the DoH server's own name is mapped like a capture host.
		rules = append(rules, "MAP "+DoHHost+" "+t.Addr)

		state, err := json.Marshal(map[string]any{
			"dns_over_https": map[string]string{
				"mode":      "secure",
				"templates": t.DoH,
			},
		})
		if err != nil {
			return nil, err
		}

		if err := os.WriteFile(filepath.Join(dir, "Local State"), state, 0o600); err != nil {
			return nil, err
		}
	}

	args := []string{
		"--user-data-dir=" + dir,
		"--no-first-run",
		"--no-default-browser-check",
		// Local storage encryption only (cookies and passwords at rest),
		// never on the wire: a build without its own login-keychain item
		// (Chrome for Testing) otherwise asks for the keychain on screen.
		// --use-mock-keychain is macOS's, --password-store=basic Linux's;
		// other platforms ignore them.
		"--use-mock-keychain",
		"--password-store=basic",
		"--host-resolver-rules=" + strings.Join(rules, ","),
		// Certificate checks happen after the ClientHello and do not change it.
		"--ignore-certificate-errors",
		// A window covered by another (Setup Assistant after a macOS update)
		// otherwise makes its page hidden, which stops its timers (Chrome,
		// Edge and Brave 159 on macOS, 2026-12-26).
		"--disable-backgrounding-occluded-windows",
	}
	if t.Proxy != nil {
		if t.Proxy.Scheme == "socks4a" {
			// --proxy-server=socks4a:// sends nothing to the proxy
			// (Chrome 156, 2026-11-08).
			return nil, errors.New("chromium has no SOCKS4a: it resolves the host itself and sends SOCKS4 (socks4://)")
		}

		args = append(args, "--proxy-server="+t.Proxy.String())
	}

	if t.ProxyAuth != nil || t.ClickTitle != "" {
		args = append(args, "--remote-debugging-port=0", "--remote-allow-origins="+debugOrigin)
	}

	if t.H3LocalRoots {
		args = append(args, "--origin-to-force-quic-on="+chromeQUICOrigins(t))
	}

	if headless {
		args = append(args, "--headless=new")
	}

	return args, nil
}
