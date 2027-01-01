# Refreshing profiles

Browsers ship a new version every few weeks. `profiles.ChromeMacOS()`,
`profiles.FirefoxMacOS()` and `profiles.SafariMacOS()` always mean the newest
built-in macOS version, `profiles.ChromeWindows()` and
`profiles.FirefoxWindows()` the newest Chrome and Firefox on Windows, and
`profiles.ChromeLinux()`, `profiles.FirefoxLinux()`, `profiles.EdgeLinux()` and
`profiles.BraveLinux()` on Linux. The newest three
versions per browser and platform are supported (Safari: newest only); older
ones stay in the repo, marked deprecated, as snapshots. Keeping up is one
command, run in `internal/harness/`:

```sh
go run ./cmd/refresh -browser chrome,firefox -mode quick -mini <alias>   # both at once, on the second Mac
go run ./cmd/refresh -browser safari-mini -mode quick -mini <alias>      # Safari, on the second Mac
go run ./cmd/refresh -browser chrome -dry-run -mini <alias>           # the plan only
go run ./cmd/refresh -browser chrome -version chrome=158 -mini <alias>   # another version than the newest stable
go run ./cmd/refresh -browser chrome-windows,firefox-windows -windows <alias>   # Chrome, then Firefox, on a Windows machine
go run ./cmd/refresh -browser edge -mini <alias>             # Edge, on the second Mac
go run ./cmd/refresh -browser edge-windows -windows <alias>  # Edge, on the Windows machine
go run ./cmd/refresh -browser brave -mini <alias>            # Brave, on the second Mac
go run ./cmd/refresh -browser brave-windows -windows <alias> # Brave, on the Windows machine
go run ./cmd/refresh -browser chrome-linux,firefox-linux -linux <alias> -wsl Ubuntu-24.04 -wsl-user capture   # Chrome, then Firefox, in WSL on that machine
go run ./cmd/refresh -browser edge-linux -linux <alias> -wsl Ubuntu-24.04 -wsl-user capture   # Edge, in WSL on that machine
go run ./cmd/refresh -browser brave-linux -linux <alias> -wsl Ubuntu-24.04 -wsl-user capture   # Brave, in WSL on that machine
go run ./cmd/refresh -browser safari-ios -listen <mac-ip>   # Safari on an iPhone, served from this Mac
go run ./cmd/refresh -browser chrome-ios -listen <mac-ip>   # Chrome on an iPhone, served from this Mac
go run ./cmd/refresh -browser firefox-ios -listen <mac-ip>  # Firefox on an iPhone, served from this Mac
go run ./cmd/refresh -browser chrome -mini <alias> -resume <staging>  # recapture only incomplete targets, then derive/install/verify
go run ./cmd/refresh -browser chrome -mini <alias> -retries 2   # retry a failed capture up to twice
go run ./cmd/refresh -browser chrome -mini <alias> -pr   # open a draft PR with the run's files and report
```

The setup assumes two Macs: the one you work on, which only runs the tool
(and serves the iPhone), and a second Mac, reachable over ssh, that
captures every macOS browser, Safari included, so it runs the macOS whose
Safari is captured. Pass your ssh alias for it with `-mini` (no
default; chrome, firefox, edge, brave and safari-mini need it). Chrome,
Firefox, Edge and Brave on Windows need a Windows machine reachable over
ssh: pass your ssh alias for it with `-windows` (no default). Chrome,
Firefox, Edge and Brave on Linux need a Linux
machine reachable over ssh (`-linux`), or a WSL distribution on the Windows
machine (`-linux` its alias, `-wsl` the distribution). Safari, Chrome and Firefox on iOS need an iPhone
connected to this Mac by cable and on its Wi-Fi network: pass this Mac's
IPv4 address on that network with `-listen`.

## Knowing when to refresh

A daily workflow, [Release watch](../.github/workflows/release-watch.yml)
(also run by hand from the Actions tab), runs `go run ./cmd/releasewatch` in
`internal/harness/` and reports two things the profiles fall behind on:

- A stable release newer than the newest profile of its browser on its
  platform: Chrome on macOS, Windows and Linux (a new major once at least half
  of its users are served it; Google's version history) and on iOS (a new
  major; chromiumdash),
  Edge on macOS, Windows and Linux (a new major; Microsoft's update feed,
  `edgeupdates.microsoft.com/api/products`, its Stable releases),
  Brave on macOS, Windows and Linux (a new Chromium major; Brave's feed,
  `versions.brave.com/latest/brave-versions.json`, its release channel),
  Firefox on macOS and Windows (a new major; Mozilla's product-details) and
  Safari on macOS and iOS (any newer version with release notes, so 27.2
  is newer than a profile at 27.0.1; Apple's Safari release notes). Mozilla
  publishes no Firefox for iOS version, so nothing watches `firefox-*-ios`.
- The newest Chrome profiles' trust anchors extension (0xca34) against the
  `trust_anchor_id`s of Chromium's
  `net/data/ssl/chrome_root_store/root_store.textproto` at that platform's
  stable tag, naming the IDs added and removed.

The alert is one open issue titled "Release watch: a browser release or
Chrome trust anchors the profiles are behind on", labelled `fingerprint`.
The workflow opens it, rewrites its description (with a comment, so
subscribers hear of it) when the findings change, and closes it once it
finds nothing. It never changes a profile: refresh as below, and the next
run closes the issue. A feed it cannot read fails the run, which GitHub
reports like any failed scheduled workflow. Run the command locally to see
the same report on stdout.

Chrome's desktop releases wait for half of the users because Google serves a
new major to a few first: 160 stayed at 0.5% for weeks from 9 December 2026,
and a profile of it would have stood out more than 159's.

## Nightly refreshes

`cmd/nightly` runs unattended on the second Mac. Each night it

1. asks `releasewatch -json` what is newer than the profiles; Safari counts
   by the version installed on that Mac, and the iPhone is left out;
2. leaves out a profile with an open refresh pull request, a machine that
   does not answer, and a release already tried on three nights;
3. runs `cmd/refresh -pr` for the rest, in full mode, for three hours at most,
   which opens a **draft** pull request;
4. keeps one issue, "Nightly refresh: could not refresh every profile", open
   while something is left, naming profiles only.

5. reports its end to the [Nightly alert](../.github/workflows/nightly-alert.yml)
   workflow, which posts to Discord (the `DISCORD_WEBHOOK` secret) when a pull
   request waits, something needs a person or the run failed, and once a day
   when no report came. GitHub stops scheduled workflows of a public
   repository after 60 days without activity in it.

It never merges. A new browser behaviour fails a test and marks the pull
request "needs a look".

### GitHub access

It signs in as a GitHub App installed on this repository alone, with Contents,
Issues and Pull requests read and write, and no webhook. Every `gh` it or
`cmd/refresh` runs is `cmd/nightly` itself, which makes a token good for an
hour and passes it to the real `gh`; git takes its credentials from there. The
machine's own `gh` login and the user's git configuration are not read, and a
clone whose origin is not the repository over https is refused.

### Setting it up

1. An https clone used for nothing else: every run discards its uncommitted
   changes.
2. ssh from that Mac to each capture machine without a prompt, itself
   included (`-mini` is an alias too).
3. The configuration, kept out of the repository, readable by its user only:

   ```json
   {
     "appId": "123456", "appKey": "/Users/example/.config/mimicry/github-app.pem",
     "repo": "roachadam/mimicry", "gh": "/opt/homebrew/bin/gh",
     "gitName": "example[bot]", "gitEmail": "1+example[bot]@users.noreply.github.com",
     "state": "/Users/example/.local/state/mimicry-nightly",
     "mini": "mac.example", "windows": "windows.example",
     "linux": "windows.example", "wsl": "Ubuntu", "wslUser": "capture"
   }
   ```

4. A launchd agent (not a daemon: the browsers need the logged-in screen)
   that runs `internal/harness/cmd/nightly/nightly.sh <configuration>` of that
   clone, with Go and the usual tools in `PATH`.

`go run ./cmd/nightly -config <configuration> -dry-run` says what a night
would do.

## Two modes

A new version rarely changes more than its version strings. Most of what a
profile describes (cookie rules, CORS, redirects, proxies, HTTP/3 failure
handling, connection reuse) changes far less often than the fingerprint
anti-bot vendors read. So there are two kinds of refresh.

**Quick** recaptures only the fingerprint layer, `server.QuickScenarios`:

| Scenario | Samples | What it shows |
|---|---|---|
| default page (`page`) | 3 | TLS ClientHello, HTTP/2 preface and SETTINGS, the navigation's headers |
| `http1` | 1 | the navigation over HTTP/1.1, casing and order |
| `kinds`, `kinds-http1`, `kinds-plain` | 1 each | every request type's headers over HTTP/2, HTTP/1.1 and plain HTTP |
| `websocket`, `websocket-h2` | 1 each | WebSocket handshakes |
| `h3-discovery`, `h3-page` | 3 each | the QUIC ClientHello, transport parameters and HTTP/3 SETTINGS |
| `hrr` | 3 | the ClientHello sent again after a HelloRetryRequest with a cookie: where the cookie goes |
| `ech` | 3 | real ECH to hosts whose DNS HTTPS records carry ECH configs: the browser's lookups, the config and suite it takes, its inner hello, what follows a rejection and a list that does not parse (`tls.realEch`) |
| `ech-h3` | 3 | whether `Alt-Svc` moves a host whose ECH config the browser uses to HTTP/3 (`tls.realEch.altSvcIgnored`); not Safari; with `-h3-local-roots`, and QUIC on UDP 443 |

Scenarios where the browser picks something per connection (extension
order, GREASE values, ECH lengths) take three samples; the rest take one.
Chrome and Firefox take `h3-discovery` and `h3-page` twice, without and
with `-h3-local-roots`, as their committed captures do, and `ech-h3` with
it only; Safari does not take `ech-h3`. Both ECH scenarios have the
browser look their hosts up in DNS ([Capturing](capturing/scenarios.md#ech-scenarios)),
and the plan says how for each browser.

Every other scenario is inherited from the browser's previous version. The
profile's `capturesFrom` field names, per scenario, the profile holding its
captures. Generators and e2e tests read those captures instead, with the
version tokens in header values (and the navigation's `accept-encoding`) rewritten to the new version. Any other
difference still fails: a browser that starts sending its version
elsewhere by default (a new client hint) fails every inherited comparison
until recaptured or taught to `capture.Rewriter`. A quick refresh of one browser takes under ten
minutes of capturing.

**Full** recaptures every scenario and replay, three samples each. Run it
before a release, when a quick refresh shows a change beyond version
strings, or periodically. The browsers of a machine capture at once, and the
pages read for milliseconds (`server.TimedScenarios`) come last, two targets
at a time, with no other page running: four browsers took 57 minutes on the
second Mac, and eight 1 h 53 min on the Windows PC and its WSL (2026-12-26).

A generator that refuses a sample names its scenario, and refresh captures
that scenario once more, all its samples, and derives again. The pull request
lists the scenarios captured twice, and the first captures stay in the staging
directory (`questioned`). A refusal that comes back is not retried: it is a
new behaviour, or a rule to correct, and marks the pull request "needs a
look". The same goes for a scenario an e2e test fails on twice, the second
time alone; refresh then installs again and repeats those tests. Each
scenario is captured again once at most. `-resume` retakes nothing unless it
captures.

The tests' known gaps carry over: an entry for a version applies to newer
versions' own captures, until those have entries for the page themselves.

The risk of
quick mode: a rule that changes in a quickly refreshed version goes
unnoticed until the next full refresh.

Tests split the same way. By default the e2e suite runs the newest profile
per browser and platform; a full run (`moon run :test-full`) covers every
supported one.

## Which build is captured

A refresh does not capture whatever Chrome, Edge, Brave or Firefox the
machine has installed. Before the preflight, the capture tool fetches each
one the run captures there from its vendor (`capture -install`,
`internal/dist`, [decision 0071](decisions/0071-fetched-browser-builds.md)):
the newest stable release, or the version `-version` names, for one
target (`-version chrome-windows=158`) or every target of a browser
(`-version firefox=161`), as a major (Chromium's for Brave) or an exact
version (Brave's own, 1.101.63). The plan names the version it fetched,
and the profile is named after it.

| Browser | macOS | Windows | Linux |
|---|---|---|---|
| Chrome | Google's update server, by version prefix | Google's update server, by version prefix | Google's apt repository: the current stable only |
| Edge | Microsoft's release feed: the current stable | the installed Edge, not fetched (its unpacked build does not capture on Windows): the preflight reports a problem naming the version to install unless the installed Edge is the wanted version | Microsoft's apt repository: every recent stable, newest matching the major or exact version |
| Brave | its GitHub releases | its GitHub releases (the zip) | its GitHub releases (the `.deb`) |
| Firefox | Mozilla's archive, en-US | Mozilla's archive, en-US | Mozilla's archive, en-US |

Each download is checked against the SHA-256 its vendor publishes over
HTTPS, and the unpacked browser against its vendor's code signature
(macOS: the Apple team ID; Windows: Authenticode) and its version. It
runs from `mimicry-capture/browsers/<browser>-<version>/` in the capture
user's home, unpacked as the vendor's installer lays it out but installed
nowhere: the system's own browser is untouched. A fetched build cannot
update itself, so no update splits a run: on macOS its bundle is
read-only, Firefox elsewhere has its `DisableAppUpdate` policy, and the
Chromium browsers elsewhere lack the updater service only their installer
sets up. Later runs reuse a fetched version; delete old ones by hand.

The newest Chrome is the newest Google's update server serves a new
install. A new major is stable on chromiumdash for days before then (a
staged rollout); until it is served, the refresh fetches the previous
major's newest, and the release watch keeps the issue open. Chrome on
Linux is only ever the current stable: Google's apt repository keeps no
other.

`-installed` captures the installed browsers instead, as refreshes did
before; `-app browser=path` captures a build already on the machine
(Chrome for Testing). Safari, and every browser on the iPhone, is always
whatever the device runs. Edge on Windows is always the installed one:
its unpacked build does not capture there, so `edge-windows` uses the
installed Edge when it is the version the run wants, and otherwise the
preflight reports a PROBLEM saying which version to install; refresh
never installs or updates it.

## Where each browser runs

| `-browser` | Machine | Notes |
|---|---|---|
| `chrome`, `firefox`, `edge`, `brave` | the second Mac (`-mini`) | at once (`-serial` to not); a first profile alone |
| `safari` | the Mac you run it on | opens tabs in your own Safari window; refresh macOS Safari on the second Mac instead |
| `safari-mini` | the second Mac | the Safari of the macOS it runs (27 since December 2026) |
| `chrome-windows` | the Windows machine (`-windows`) | profiles `chrome-<major>-windows`, for `profiles.ChromeWindows()`; the first one captures the full set |
| `firefox-windows` | the Windows machine (`-windows`) | profiles `firefox-<major>-windows`, for `profiles.FirefoxWindows()`; the first one captures the full set |
| `edge-windows` | the Windows machine (`-windows`) | profiles `edge-<major>-windows`; the first one captures the full set; Windows' browsers take turns |
| `brave-windows` | the Windows machine (`-windows`) | profiles `brave-<major>-windows`; Brave's own installer run as the console user (a per-user install); as `edge-windows` |
| `chrome-linux` | the Linux machine (`-linux`, with `-wsl` a WSL distribution) | profiles `chrome-<major>-linux`, for `profiles.ChromeLinux()`; Google's own build; the first one captures the full set |
| `firefox-linux` | the Linux machine (`-linux`, with `-wsl` a WSL distribution) | profiles `firefox-<major>-linux`, for `profiles.FirefoxLinux()`; Mozilla's own build; the first one captures the full set |
| `edge-linux` | the Linux machine (`-linux`, with `-wsl` a WSL distribution) | profiles `edge-<major>-linux`, for `profiles.EdgeLinux()`; Microsoft's own build from its apt repository; the first one captures the full set |
| `brave-linux` | the Linux machine (`-linux`, with `-wsl` a WSL distribution) | profiles `brave-<major>-linux`, for `profiles.BraveLinux()`; Brave's own build from its apt repository; the first one captures the full set |
| `safari-ios` | the iPhone, served from this Mac (`-listen`) | profiles `safari-<major>-ios`; the iPhone set ([The iPhone](#the-iphone)), the rest inherited from macOS Safari |
| `chrome-ios` | the iPhone, served from this Mac (`-listen`) | profiles `chrome-<major>-ios`; the iPhone set, or its quick part; one after the other with `safari-ios` when both are named, never at once |
| `firefox-ios` | the iPhone, served from this Mac (`-listen`) | profiles `firefox-<major>-ios`; as `chrome-ios` |

Edge (`edge`, `edge-windows`, `edge-linux`; profiles `edge-<major>-macos`,
`edge-<major>-windows` and `edge-<major>-linux`) is Chromium: the capture tool launches and drives
it as it does Chrome. Its profiles never inherit Chrome's captures
(decision 0035): each is checked against Edge's own. The first Edge
profile on a platform starts from Edge's macOS profile when there is one
(as Chrome and Firefox on Windows do), else from the newest Chrome profile
of its platform, else Chrome's on macOS: copied, renamed and given
browser `edge`, it captures the full set whatever `-mode` and inherits
nothing. What the generators do not redo from those captures is Chrome's
until reviewed: the report lists it under "Hand-written, copied from the
previous profile" (cookies, proxy, redirects, connections, websocket, the
rest of http2, tls.resumption), and the e2e tests check it against Edge's
captures.

Brave (`brave`, `brave-windows`, `brave-linux`; profiles
`brave-<major>-<platform>`, the major Chromium's) is Chromium too, and is
refreshed as Edge is (decision 0067). Its user agent is Chrome's, so the
capture tool names its captures after the browser it launched. Its
Shields stay at their defaults: the farbled `Accept-Language`, which
makes every sample draw another q value, is derived by kindsgen
(`context.acceptLanguageQ`) and compared unfarbled elsewhere.

The second Mac needs no Go. The tool cross-compiles `cmd/capture` and
`cmd/realcheck` for darwin/arm64, copies them over and runs them over ssh.
Browsers opened over ssh show on the session logged in at that Mac's
screen, so its user must be logged in there (Screen Sharing is enough).
Each Mac's one-time setup (capture CA, resolver, aioquic, Gatekeeper) is in
[Capturing browsers](capturing/browser-setup.md#browser-setup).

### The Windows machine

It needs, once: OpenSSH Server (PowerShell as its shell is fine), 7-Zip
(`winget install 7zip.7zip`), which unpacks the Chrome, Edge and Firefox
installers the run fetches, Python with aioquic (`python -m pip install
--user aioquic`, for the scenarios that need it), and an administrator
account that is also logged in at the machine's screen (the console). Go
is not needed, nor are the browsers (they are fetched, above). The
preflight checks each of these, and that `certutil` and `schtasks` are on
PATH.

Only one refresh runs on a Windows PC at a time: the run takes an exclusive
lock file (`mimicry-capture\.refresh.lock`) during preflight and keeps it
through cleanup, so a second run refuses to start with a clear message
until the first finishes; a crashed run's handle is released with its
connection (with an owner-scoped heartbeat as fallback, and a run on the
same Mac reclaiming a dead local owner's lock at once), and the next run
reclaims the lock. The lock file names the
run directory that holds it; before setting policies aside, before
cleanup restores them, and before releasing, a run checks it still owns
the lock and aborts without restoring over another run if it does not.
`-dry-run` takes no lock and runs no Windows cleanup; cleanup never runs
without holding that PC's lock. Staging directories on the Mac are named with
the start time and process id, so two runs starting in the same second do
not share one.

The tool cross-compiles for windows/amd64, copies the binaries to
`%USERPROFILE%\mimicry-capture\refresh-<stamp>\` and runs each step there
through `powershell -NoProfile`. `capture` opens a visible Chrome, Edge,
Brave or Firefox on the logged-in desktop through a one-shot scheduled
task, trusts the run's capture CA in the machine's Root store once for
the run (`certutil`, which asks nothing on screen; Firefox imports it from
there, `security.enterprise_roots.enabled`, as on macOS from the
keychain), and maps the test hosts with Chrome's
`--host-resolver-rules` or, in Firefox's throwaway profile,
`network.dns.localDomains` (the macOS Firefox profile, unchanged): no DNS
or hosts-file change. The `ech` scenario's hosts are looked up instead,
for their HTTPS records: the Chromium browsers use secure DNS and Firefox
its own DoH client alone (`network.trr.mode` 3), both at the capture
tool's DoH endpoint, recorded as capture conditions; on macOS Firefox
asks the system's resolver, which `/etc/resolver/test` sends to the
capture tool. Firefox's `firefox.exe` is a launcher that starts
the browser process and exits, so the tool starts it with
`-wait-for-browser` and ends the launcher with its process tree. However
the run ends, the tool then restores the browser policies it set aside,
runs `capture -cleanup` (the CA, leftover scheduled tasks) and removes the
directory (`-keep` keeps it); if restoring policies or `capture -cleanup`
fails, the directory stays, with `policy-backup` and `capture.exe`, for
manual recovery. Because the CA is trusted once for the whole run, the
PC's browsers capture together in quick mode.

Browser policies apply to the captured browser too, throwaway profile or
not, so the browsers must run on their defaults. Refresh sets aside every
value under the Chrome, Edge and Brave policy keys automatically
(`HKLM` and `HKCU` `SOFTWARE\Policies\Google\Chrome`, `Microsoft\Edge`,
`BraveSoftware\Brave`, and their subkeys): any machine policy can change
the browser, including turning off the secure DNS the `ech` scenario
needs. Before capturing it records each value's key, name, exact registry
type and data (string, expand string, multi-string, DWORD, QWORD or
binary, the last as base64) in `policy-backup\manifest.json` under the
run directory, keeps a full-key `reg export` beside it only as a forensic
copy (never imported automatically), writes the manifest to a temporary
file, flushes it to disk and re-reads it to verify it before moving it
into place, and only then removes the values. A value type the manifest
cannot carry, an unwritable manifest, or a subkey it cannot read stops
the run before anything is removed. Cleanup writes each manifest value
back only if it is still absent (a value set since is left alone) and
marks the manifest restored, and a later run restores manifests left by a
hard-killed run, oldest first, under the PC's refresh lock. Check other
policies under `HKLM\SOFTWARE\Policies` and `HKCU\SOFTWARE\Policies`
before a run: telemetry switches change nothing on the wire, but others
do. Edge's `ConfigureDoNotTrack` made it send `dnt: 1` on every request
but its first few (decision 0059), and its `DnsOverHttpsMode` overrides the
secure DNS the `ech` scenario sets; if cleanup cannot restore them, the
manifest stays in `policy-backup` for `capture -restore-policies` or by
hand.

The fetched builds run from `%USERPROFILE%\mimicry-capture\browsers\`,
unpacked from their installers as those lay them out (`chrome.exe` beside
its version directory; Firefox's `core\`), without the installers' own
steps: no updater service, maintenance service or default-browser agent.
With `-installed`, Firefox updates itself between launches, which splits a
run (the tool then refuses it): hold it at one version with
`distribution\policies.json` (`DisableAppUpdate`) in its install directory.

Profiles inherit captures only from the same browser and platform, so a
browser's first refresh on Windows (`chrome-windows`, `firefox-windows`,
`edge-windows`) captures every scenario and replay whatever `-mode`
(unless `-scenarios` is given), starting from the macOS profile of the
same version (Edge's first anywhere: from Chrome's, above). Later ones
follow `-mode`.

Two things differ in what the Windows captures record, whatever the
browser does: the recorder's clock there moves in steps of about 0.5 ms,
so a packet and the other side's answer often share a timestamp (tests
that order both sides take the server's first on a tie), and quic-go's
NEW_TOKEN tokens are 89 or 90 bytes by the loopback RTT they encode (tests
compare whether a token is sent, not its length). The report names the
machines by role (this Mac, the second Mac, the Windows PC), never by their
ssh aliases.

### The Linux machine

A Linux profile is one per browser, not per distribution: Google's Chrome
`.deb`/`.rpm`, Mozilla's Firefox, Microsoft's Edge `.deb` and Brave's
browser are the same programs on every distribution (Ubuntu 24.04 and
Fedora 45 sent identical first requests,
[decision 0058](decisions/0058-linux-profiles.md)). Use those builds: a
distribution's own Firefox or Chromium is another browser.

The run fetches those builds (above): Google's, Microsoft's and Brave's
`.deb`s, unpacked with `dpkg-deb` (`dpkg`), and Mozilla's tarball,
unpacked with `tar` and `xz` (`xz-utils`). With `-installed` the machine needs Chrome
from Google's package (`google-chrome-stable`) and Firefox from Mozilla
(packages.mozilla.org's apt repository, or the tarball with
`distribution/policies.json` turning updates off; never the snap, whose
private `/tmp` the tool cannot reach). It needs, once: NSS's
`certutil` (`libnss3-tools`; Fedora `nss-tools`); Xvfb (`xvfb`; Fedora
`xorg-x11-server-Xvfb`); python3 with aioquic 1.0 or later, for QUIC
version 2 (`python3 -m pip install --user --break-system-packages
'aioquic>=1.0'` as that user: Ubuntu 24.04's `python3-aioquic` is
0.9.25, too old); and a
user that is not root, since Chrome refuses root without its sandbox
(ssh in as another user, or in WSL pass `-wsl-user`). Go is not needed.
The preflight finds the browsers, `certutil`, Xvfb (when the session has
no display, and always in WSL), aioquic (when a planned scenario needs
it), the user and the lowest port a user may bind (below); the plan
refuses to run while one is missing. With `-installed`, Firefox is
whatever `firefox` is on `PATH`; the preflight cannot tell Mozilla's build
from a snap or a distribution's.

A scenario whose pages name https://'s default port (`urls`) needs the
capture tool, running as that user, to listen on port 443, which Linux
allows a user only from `net.ipv4.ip_unprivileged_port_start`, 1024 by
default. On a Linux machine of its own, lower it yourself (`sudo sysctl
-w net.ipv4.ip_unprivileged_port_start=443`, and in `/etc/sysctl.d/` to
keep it): the plan refuses otherwise. In WSL, refresh lowers it to 443 as
root before each capture step that needs it, only if it is higher; it
lasts until the WSL VM restarts.

The tool cross-compiles for linux/amd64 and runs each step in
`~/mimicry-capture/refresh-<stamp>/`. `capture` opens the browser on
Xvfb, a virtual X display it starts for the run, unless the session has a
display that answers: an ordinary windowed browser, not headless, on no
screen. Each browser trusts the run's capture CA in its own throwaway
profile (Chrome's NSS database under a `HOME` that is that profile;
Firefox's profile database, on pages across hosts and through an
`https://` proxy), so nothing outside the
run's directory changes but, in WSL, the port setting above, and nothing
needs cleaning up. The `ech` scenario's hosts are looked up as on
Windows: secure DNS for the Chromium browsers, Firefox's DoH client
alone, at the capture tool's DoH endpoint.

**In WSL on the Windows machine** (`-linux <its alias> -wsl <distribution>
-wsl-user <user>`), each step runs through `wsl.exe -d <distribution> -u
<user>` over ssh to that machine, its command line base64-encoded so
neither PowerShell nor cmd quotes anything in it, and files go in and out
as tar streams (scp cannot reach a distribution). The distribution lives
as long as each step; nothing is configured on Windows, and in the
distribution only the port setting. WSLg's display is
never used: on the PC measured it accepted connections and never answered,
or its Wayland socket, which Firefox prefers, hung; the tool uses Xvfb
inside the distribution instead. Linux and Windows runs on one machine
take turns.

### Client-certificate scenarios

A full refresh (or a browser's first on a platform) captures
`client-cert-ec`, `client-cert-rsa` and their `-tls12` pair, from which
`hellogen` derives `tls.clientAuth`; a quick one inherits them, and
hellogen reads the inherited captures. Each needs the browser to hold an
identity and send it unasked; the capture tool installs it for the
scenario and removes it after ([Capturing](capturing/scenarios.md#client-certificate-scenarios)):
a temporary keychain and Chromium policy entries on macOS, the user's
store and policy entries on Windows, the throwaway profile's NSS
database elsewhere. Firefox on macOS needs NSS's `pk12util` (`brew
install nss`). On Linux, Chrome's and Edge's policy file is root's: in
WSL refresh writes it as root around each capture step that needs it and
removes it after (and what it made of it, should the write fail); on a
Linux machine of its own the preflight compares the file with what the
scenarios need, and the plan refuses while it is missing or different
(`capture -scenarios client-cert-ec` there prints it) and reminds you to
remove it after the run once it is in place. After the run, however it
ends, refresh runs `capture -cleanup` on each Mac that took one of these
scenarios.
Safari and the iPhone browsers are skipped (`Scenario.UnsupportedBy`):
their profiles have no `tls.clientAuth`. On Windows Firefox took 7 to 11
s over each handshake it answered from the user's store, so these pages
take about 90 s a sample there.

### The iPhone

Safari on iOS is captured from an iPhone (not an iPad, whose Safari sends
a Mac user agent) paired with this Mac, by cable or over Wi-Fi, and on the same Wi-Fi
network ([decision 0051](decisions/0051-ios-safari-over-the-network.md)).
The capture tool runs here, serving the captures on `-listen` with a DNS
stub on port 53 for the run, and opens each sample's URL in the phone's
own Safari through devicectl. If the phone locks or stops answering, the
tool says so, waits up to 10 minutes and goes on; the sample it was on is taken
again. Its one-time setup (the capture
CA, Safari's settings) and what each run needs (the phone's DNS pointed
at this Mac, unlocked, Auto-Lock Never) are in
[Capturing browsers](capturing/iphone.md#safari-on-an-iphone); the plan lists
them. Safari's version is the phone's iOS version, which the preflight
reads with `xcrun devicectl list devices` (`-ios-device <udid>` picks one
of several iPhones).

A new version of a browser that has an older profile on iOS captures
`server.IOSQuickScenarios` in quick mode: the fingerprint layer, with no
proxy to set on the phone. It inherits the iPhone's other captures from the
older profile. iOS brings the network stack of all three browsers, so after an
iOS update refresh Safari too, whose profile keeps its name within a major
version and is captured in full.

In full mode, for a first profile and for one refreshed in place, the iPhone
captures `server.IOSScenarios` (Safari `server.IOSSafariScenarios`, which adds
those the phone's other browsers inherit from it), three samples each: the fingerprint layer, the scenarios the generators derive
from and the HTTP/3 failure pair (`h3-blackhole`, `h3-broken`; h3gen
takes their structure, not their timing over Wi-Fi), unattended, then
`proxy-connect` and `proxy-plain`, for which the capture tool asks
someone to set the phone's Wi-Fi proxy and waits for Enter on refresh's
standard input (see [Capturing browsers](capturing/iphone.md#safari-on-an-iphone));
about a quarter of an hour, someone at the phone only for the proxy settings.
A scenario is inherited from the captures of the macOS Safari profile it
starts from (`capturesFrom`, `internal/platform.Stack`) only where the
iPhone's own captures show no difference in its area;
`Scenario.NotInheritedOnIOS` keeps the others out, and the profile does
not measure them. realcheck is not run: it drives browsers on this Mac.
The report names the phone by role (the iPhone), never by its device
name or UDID.

`-browser chrome-ios` refreshes Chrome on the same iPhone the same way:
the same setup and the same `server.IOSScenarios`, opened through
devicectl in Chrome's own URL scheme. Its version is the installed Chrome
app's, which the preflight reads with `xcrun devicectl device info apps`.
Someone must be at the phone during `kinds-plain` to tap "Send anyway" on
Chrome's insecure-form warnings; the plan says so, and the capture tool
says when. Details are in
[Capturing browsers](capturing/iphone.md#chrome-on-an-iphone).

`-browser firefox-ios` refreshes Firefox on the same iPhone the same way,
opened through devicectl with `firefox://open-url`; nothing is asked at the
phone but the proxy settings. Its redirect scenarios may stall a sample
(Firefox sometimes does not open the next URL after "too many
redirects", even restarted): take them again as single-sample runs and join the trace files, as
[Capturing browsers](capturing/iphone.md#firefox-on-an-iphone) says.

## What a run does

1. **Preflight.** On each machine it first fetches the browsers the run
   captures there ([Which build is captured](#which-build-is-captured)),
   then checks each browser's version (the fetched build's),
   the console user, and whether the capture CA is trusted (on Windows,
   which trusts the CA only during a capture: administrator rights,
   `certutil` and `schtasks` instead). It also checks
   `/etc/resolver/test` (Safari, and Firefox on a Mac when the plan holds
   `ech` or `ech-h3`), python3 with aioquic and Safari's proxy
   script (when the plan holds a proxy scenario Safari takes). Finally it
   checks whether Gatekeeper still has to approve a fresh browser's first
   launch, a dialog nobody at an ssh session can answer. The version names
   the profile: a new major version
   gets a new profile copied from the browser's newest; the same major
   refreshes that profile in place. It prints the plan, the manual steps
   and any problems with the commands that fix them, then asks before
   capturing. `-yes` skips the question; `-dry-run` stops here. The plan is
   saved as `plan.json` in the staging directory.
2. **Capture** into `internal/harness/.refresh/<stamp>/<browser>/captures/`
   (gitignored). Committed captures are not touched. The run is refused if
   any capture names another profile or user agent, or if the browser's
   version changed afterwards: with `-installed`, Chrome and Firefox update
   themselves, and an update between two launches would split the run. A
   sample whose page moved to another connection before finishing, or whose
   browser exited before reaching the page, is taken again, up to twice.
   A target whose capture fails is retried automatically up to `-retries`
   times (default 1); a preflight problem, a cancelled context and a lost
   lock are not retried. State is saved after each attempt, so a killed
   retry can be resumed again. A target that still fails is listed as
   `FAIL (capture)` in the summary and does not stop the other targets
   from going on to derive, install and verify; the run still exits
   non-zero. `-resume <staging>` recaptures only the targets whose capture
   is incomplete (`CaptureErr` set or `Finished` zero), leaving complete
   targets untouched. It reuses a target's finished scenarios only when
   `plan.json` records every file each scenario wrote with its SHA-256,
   sample count and browser version, and the staged set matches exactly
   with nothing missing, extra or changed; otherwise it recaptures that
   target whole. It takes the same locks, cleanup and preflight as a new
   run for the machines involved, and refuses to recapture when the
   browser version there no longer matches the plan, so a profile never
   mixes builds. `plan.json` is written through a temporary file, synced
   and renamed. A hard-killed run's active marker and policy backup are
   still recovered as usual.
3. **Derive.** The previous profile is copied and renamed. From the new
   captures it takes the ClientHello, the HTTP/2 preface, and the
   navigation's headers over HTTP/2 and HTTP/1.1. Headers the request fills
   in (`cookie`, `referer`, `content-length`, `Host`) keep their places.
   When a browser shuffles its TLS extensions and the set is unchanged, the
   previous order is kept, so only a real change shows. `capturesFrom`
   lists every scenario not recaptured. Then `hellogen`, `h3gen` and
   `kindsgen` run on the staged profile. A generator that refuses a sample
   stops the run with its message; record the gap or fix the rule, then
   rerun with `-resume <staging dir>`.
4. **Install.** The staged captures go to `testdata/captures` and the
   profile to `profiles/data`. Profiles older than the newest three supported
   versions (Safari: the newest one) are marked `deprecated`. Then
   `go generate ./profiles` runs.
5. **Verify.** It runs the e2e and regenerate tests for the new profile
   (`MIMICRY_PROFILES=<name>`), then `cmd/realcheck` on the browser's
   machine. Realcheck takes over that machine's screen for a few minutes.
6. **Report** to `internal/harness/reports/refresh-<name>-<date>.md`: time
   per scenario against the estimate, inherited scenarios, version strings,
   every value that differs from the previous profile beyond version
   tokens, deprecations, test and realcheck results, and what is left to do
   by hand.

`-capture-only` stops after step 2 and `-derive-only` after step 3. Nothing
in the repository changes before step 4. `-staging` may not be inside
`testdata`, `profiles` or `reports`; with `-pr`, no path under the staging
directory is ever committed. `-scenarios name:samples,...`
replaces the mode's scenario set, to try the tool on one scenario, or, with
`-capture-only`, to add one scenario to existing profiles.
`-app browser=path` runs another build on every machine of the run
instead of fetching one (Chrome for Testing; [capturing](capturing.md)),
and the preflight reads that build's version, so the plan picks its
profile.

`-pr` is off by default. At the start, before any capture, it refuses
unless the worktree is clean, `HEAD` equals current `origin/main`, and
`gh auth status` works. After install and verification it creates, or
reuses when its head is the commit this run recorded, its own
`refresh/<stamp>` branch, commits only the files the run wrote, pushes
without force, and opens a DRAFT pull request or updates the run's
existing draft; it never merges it or marks it ready. A branch whose head
is not the run's recorded commit, or which has no recorded commit, is
refused; if the recorded commit's branch disappeared, it is recreated at
that commit when the commit exists locally and descends from the run's
base, otherwise refused. A PR that is no longer a draft, merged or closed
is refused. `.github/scripts/private-check.py` checks the tree, title, body
and commit message before committing and again before pushing; a hit
leaves no commit and aborts before any push. Committed text is built only
from typed facts: browser, version, target, step, scenario names and
sample counts, durations, strict test names, profile field paths with old
and new values, and realcheck counts. Failures use fixed categories (for
capture: lock lost, machine unreachable, browser did not start, scenario
incomplete, version drift; generator names the generator and a safe rule
name (a known rule-list name or the generators' profile/scenario key
naming, otherwise other); tests list safe test names; realcheck gives
counts; otherwise other), and the PR points to refresh.log in the run's
staging directory by stamp. A persisted capture category is checked against
those constants when plan.json is loaded. Raw errors, command and test or realcheck output stay on the local
terminal and in staging logs. The typed report is the only committed one
and names report-local.md in the run's staging directory, where the full
detail (commands, output paths, excerpts, driver columns and raw
verification) is written and never committed. If a generator refuses or
tests fail, it still opens the draft with a title prefixed
`needs a look:`; a profile the generators refused is never committed, and
the body says what is missing. It also drafts the
`profiles/evidence/profiles.md` notes from facts in the run, claiming
captures and field changes only when they were produced (with anything
needing judgement marked in the PR body).

## What stays manual

- Reviewing the report and any generator refusal; new gap entries.
- The evidence ledger (`profiles/evidence/`): the profile's notes, and new
  gaps in `gaps.md`.
- Safari's proxy-credential scenarios (a person types the credentials) and,
  on the second Mac, its click scenario (no Accessibility over ssh). Safari's
  full refresh leaves them out, so the profile keeps or inherits them.
- Safari through an `https://` proxy: macOS offers Safari none, so every
  refresh skips the `proxy-https*` scenarios for it (logged; see
  [Capturing](capturing/proxy-scenarios.md#https-proxy-scenarios)), and the iPhone's
  scenario set leaves them out.
- Safari's SOCKS4 scenarios: they need the Mac's SOCKS proxy setting as
  SOCKS4, which takes every URL, so a refresh skips them unless that is
  set (preflight `socks4`), and then runs them alone; set it at the Mac's
  screen ([Capturing](capturing/proxy-scenarios.md#proxy-scenarios)).
- New Safari versions come only with macOS updates: update the second
  Mac's macOS to capture one. It moved to macOS 27 in December 2026, which
  ended Safari 26's captures; the `safari-26-*` profiles keep theirs.
- Committing and merging: without `-pr` the tool never touches git. With
  `-pr` it commits only the files the run wrote and opens a draft PR for
  review; reviewing its evidence notes and differences, merging, and any
  gap entries remain manual.

What the tool runs underneath, and how to capture by hand:
[Capturing browsers](capturing.md).

Background: [decision 0035](decisions/0035-version-policy-and-capture-inheritance.md),
[decision 0047](decisions/0047-windows-profiles.md),
[example refresh report](../internal/harness/reports/refresh-chrome-156-macos-2026-10-26.md),
[Windows refresh report](../internal/harness/reports/refresh-chrome-156-windows-2026-10-29.md).
