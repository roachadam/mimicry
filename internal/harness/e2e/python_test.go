package e2e

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/roachadam/mimicry/profile"
)

// repoRoot is the repository's root, from this package's directory.
var repoRoot = filepath.Join("..", "..", "..")

// pythonEnv names a Python interpreter that imports the Python SDK
// (bindings/python); TestPythonSDKMatchesGo is skipped without it.
const pythonEnv = "MIMICRY_PYTHON"

// Requests sent through the Python SDK (bindings/python, decision 0069)
// are mimicry's own on the wire: TestCoreMatchesGoKinds' pages (a
// navigation, every request kind with its options, uploads inline and
// streamed, a caller's header order, Exact, a placed header), sent once by
// mimicry's Go client and once by a Python process using the SDK's async
// API (bindings/python/tests/e2e_driver.py) on the mimicry-core built
// here, compare equal as the server recorded them. It runs where
// MIMICRY_PYTHON names a Python with the SDK installed (the Python SDK's
// CI job).
func TestPythonSDKMatchesGoKinds(t *testing.T) {
	matchKinds(t, pythonStarter(t))
}

// The Python SDK's WebSockets are mimicry's on the wire:
// TestCoreMatchesGoWebSockets' pages, directly and through the proxies,
// through the Python SDK as TestPythonSDKMatchesGoKinds sends its pages.
func TestPythonSDKMatchesGoWebSockets(t *testing.T) {
	matchWebSockets(t, pythonStarter(t))
}

// pythonStarter is startPython for the Python MIMICRY_PYTHON names, or
// skips the test without one. A relative path in it is the repository
// root's (bindings/python/.venv/bin/python), as the driver's is; a bare
// name is looked up in PATH.
func pythonStarter(t *testing.T) startVia {
	t.Helper()

	python := os.Getenv(pythonEnv)
	if python == "" {
		t.Skipf("%s is not set: no Python SDK to drive", pythonEnv)
	}

	if !filepath.IsAbs(python) && strings.ContainsAny(python, `/\`) {
		abs, err := filepath.Abs(filepath.Join(repoRoot, filepath.FromSlash(python)))
		if err != nil {
			t.Fatal(err)
		}

		python = abs
	}

	return func(t *testing.T, p *profile.Spec, s *pageSession, dns string, browserAuth bool) via {
		t.Helper()

		return startPython(t, python, p, s, dns, browserAuth)
	}
}

// startPython starts the Python SDK's driver (e2e_driver.py) under python
// for p's page s, as startSDK starts one.
func startPython(t *testing.T, python string, p *profile.Spec, s *pageSession, dns string, browserAuth bool) via {
	t.Helper()

	driver := absPath(t, filepath.Join(repoRoot, "bindings", "python", "tests", "e2e_driver.py"))
	cmd := exec.Command(python, driver) //nolint:gosec,noctx // the test's own driver; closing its stdin ends it

	return startSDK(t, "the Python driver", cmd, p, s, dns, browserAuth)
}
