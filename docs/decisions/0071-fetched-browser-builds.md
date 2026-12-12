# 0071: Captures run fetched browser builds

- Status: Accepted
- Date: 2026-12-12
- Commits: the `browser-fetch` branch

**Summary.** A profile refresh no longer captures whatever Chrome, Edge, Brave or Firefox the capture machine has installed. The capture tool fetches the build the refresh asks for (the newest stable by default, or `-version`) from its vendor, checks it against the vendor's published SHA-256 and code signature, and unpacks it beside the installed browser, pinned against updates. Safari and the iPhone's browsers stay whatever the device runs, which is why macOS Safari is now captured on the second Mac, moved to macOS 27.

## Problem

The release watch reported a month of new releases (Chrome 160, Firefox 162, Safari 27.2) while the profiles stayed at Chrome 157 and Firefox 159. A refresh could only capture the version each machine had installed. Someone had to update the browsers on three machines by hand, or hold Firefox back with an installer INI and a policy file, and an update between two launches split a run. An older or exact version was out of reach except for Firefox, and for Chrome only as Chrome for Testing, whose headers are not the brand's (decision 0042).

## Options

- **Keep the installed browsers, updated by hand.** What failed: nobody updated them, and the run depends on each machine's state.
- **Chrome for Testing and other testing builds, which publish every version.** Their user agent and client hints are not the brand's (decision 0042), so they can only stand in for network-stack fields.
- **Each vendor's own build, fetched by version.** Measured 2026-12-12:
  - Chrome: Google's update server serves the brand by `targetversionprefix` (the TargetVersionPrefix policy's mechanism) for macOS (`.dmg`) and Windows (the full installer), with a SHA-256: 157, 158 and 159 were served. A major stable on chromiumdash is not served to a new install during its staged rollout (160 on 2026-12-12). Linux has only the apt repository, whose index lists the current stable alone.
  - Edge: Microsoft's release feed lists the current macOS `.pkg` with a SHA-256. On Windows its enterprise `.msi` wraps the updater in a container nothing unpacks; the content service Edge's updater uses serves the full installer of recent versions (159 and 158, not 157) with a SHA-256, over HTTP from a host whose certificate names another host, as Edge's updater fetches it.
  - Brave: every release on GitHub, with GitHub's SHA-256 of each asset: a universal `.dmg`, a Windows zip in the installed layout, a `.deb`.
  - Firefox: Mozilla's archive keeps every release, with `SHA256SUMS`.
- **Installing those builds over the installed browser.** Changes the machine's own browser, and the vendors' installers set up updaters.
- **macOS virtual machines for Safari versions.** Considered for Safari 26 beside 27; not taken. No version needs one now, and whether a VM changes what Safari sends was not measured: before using one, compare its captures with bare-metal captures of the same Safari version.

## Decision

`internal/dist` resolves and fetches each vendor's build; `cmd/capture -install browser[@version]` runs it on the capture machine and prints where each build is; `cmd/capture -app browser=path` (and `cmd/realcheck -app`) runs that build instead of the installed one, on every OS. `cmd/refresh` fetches each browser of a run on its machine before the preflight, so the preflight reads the fetched version and the plan names the profile after it. `-version target=V` or `browser=V` asks for a major (Chromium's for Brave) or an exact version (Brave's own); `-installed` keeps the installed browsers; `-app` takes a build already there.

Each build is unpacked as its installer lays it out and installed nowhere, in `mimicry-capture/browsers/<browser>-<version>/` under the capture user's home, where later runs reuse it:

- macOS: the bundle copied out of the `.dmg` (without extended attributes: Chrome's and Brave's images mark files with empty `com.apple.FinderInfo`, which strict verification rejects) or out of Edge's expanded `.pkg`, its scripts not run. Verified with `codesign --verify --deep --strict` and the vendor's team ID, then made read-only.
- Windows: Chrome's, Edge's and Firefox's installers unpacked with 7-Zip, layer by layer, the executable copied out of its version directory as the installers do; Brave's zip as is. Verified with Authenticode and the signer's organization.
- Linux: Google's and Brave's `.deb` unpacked with `dpkg-deb`, Mozilla's tarball with `tar`. Their own launchers run them. No package signature is checked; the download's SHA-256, published over HTTPS, is.
- Every build must report the version asked for. Firefox outside macOS gets `DisableAppUpdate`; the Chromium browsers outside macOS update only through the updater service their installer would set up.

A Chromium browser launched a second time to be handed the capture URL takes the keychain flags its first launch had: a build the login keychain does not know otherwise asks on screen, which over ssh fails.

## Evidence

- Resolution against the live feeds, 2026-12-12: Chrome 159.0.8154.59 for macOS and Windows (160 not yet served), 158.0.8127.108 by prefix; 159.0.8154.58 for Linux, 157 refused there. Edge 159.0.4402.55 (macOS `.pkg`, Windows installer). Brave 1.101.63 (Chromium 159), 1.100.62 by major 158. Firefox 162.0, 161.0.1 by major.
- On the second Mac (macOS 27.2.1): Chrome 159, Edge 159, Brave 1.101.63 and Firefox 162 fetched, verified, installed and reused by a second run; the refresh's dry run planned chrome-159, edge-159, brave-159 and firefox-162 from them.
- Windows and Linux packages unpacked on a Mac with 7-Zip and `dpkg-deb` into the installed layouts: Chrome's and Edge's `Chrome-bin/<version>/`, Firefox's `core/`, Brave's zip, both `.deb`s and Firefox's tarball.

## Consequences

- A refresh needs nothing installed or held back on the capture machines, beyond 7-Zip on Windows and `dpkg-deb`, `tar` and `xz` on Linux.
- A new Chrome major is captured once Google serves it to new installs, days after chromiumdash calls it stable; the release watch keeps reporting it until then.
- Chrome on Linux and Edge are fetched only at versions their vendors still serve: the current stable, or recent ones.
- The fetched builds take disk space until deleted by hand (about 300 MB per browser and version).

## Revisit when

- A vendor stops serving builds by version, or changes its package layout.
- A capture from a fetched build differs from one of the installed browser of the same version.
