package e2e

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"testing"

	"github.com/roachadam/mimicry/profile"
)

// Requests sent through the Node SDK (bindings/node) are mimicry's own on
// the wire: TestCoreMatchesGoKinds' pages (navigations, every kind,
// preflights, redirects, a form POST, uploads inline and streamed, a
// header order, Exact, a placed header), sent once by mimicry's Go client
// and once by a Node program using the SDK (the SDK's
// test/fixtures/harness-driver.ts, its core the one coreBinary builds),
// compare equal as the server recorded them. Needs nodeSDK's Node and
// dependencies.
func TestNodeMatchesGoKinds(t *testing.T) {
	nodeSDK(t)
	matchKinds(t, startNode)
}

// The Node SDK's WebSockets are mimicry's on the wire:
// TestCoreMatchesGoWebSockets' pages and sockets (directly, over HTTP/2,
// through the proxy with credentials and over SOCKS5), sent by mimicry's
// Go client and by the SDK, compare equal as the server and the proxy
// recorded them.
func TestNodeMatchesGoWebSockets(t *testing.T) {
	nodeSDK(t)
	matchWebSockets(t, startNode)
}

// nodeRoot is the Node SDK's directory, from this package's.
var nodeRoot = filepath.Join("..", "..", "..", "bindings", "node")

// nodeSDK skips the test unless Node 22.18 or later (which runs the SDK's
// TypeScript as it is) is in PATH and the SDK's dependencies are installed
// (npm ci in bindings/node); with MIMICRY_NODE_SDK=1 (CI's Node job) it
// fails instead.
func nodeSDK(t *testing.T) {
	t.Helper()

	missing := func(format string, args ...any) {
		t.Helper()

		if os.Getenv("MIMICRY_NODE_SDK") == "1" {
			t.Fatalf(format, args...)
		}

		t.Skipf(format+" (MIMICRY_NODE_SDK=1 fails instead)", args...)
	}

	node, err := exec.LookPath("node")
	if err != nil {
		missing("no node in PATH")

		return
	}

	out, err := exec.CommandContext(t.Context(), node, "--version").Output() //nolint:gosec // the node in PATH, asked its version
	if err != nil {
		missing("node --version: %v", err)

		return
	}

	m := regexp.MustCompile(`^v(\d+)\.(\d+)`).FindSubmatch(out)
	if m == nil {
		missing("node --version: %q", out)

		return
	}

	major, _ := strconv.Atoi(string(m[1]))
	minor, _ := strconv.Atoi(string(m[2]))

	if major < 22 || major == 22 && minor < 18 {
		missing("node %s is older than 22.18, which runs TypeScript", bytes.TrimSpace(out))

		return
	}

	if _, err := os.Stat(filepath.Join(nodeRoot, "node_modules", "@bufbuild", "protobuf")); err != nil {
		missing("the Node SDK's dependencies are not installed (npm ci in bindings/node)")
	}
}

// startNode starts the Node SDK's driver (harness-driver.ts) for p's page
// s, as startSDK starts one.
func startNode(t *testing.T, p *profile.Spec, s *pageSession, dns string, browserAuth bool) via {
	t.Helper()

	cmd := exec.Command("node", filepath.Join(nodeRoot, "test", "fixtures", "harness-driver.ts")) //nolint:gosec,noctx // the SDK's own driver, by the node nodeSDK checked; closing its stdin stops it

	return startSDK(t, "the Node driver", cmd, p, s, dns, browserAuth)
}
