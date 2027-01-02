#!/usr/bin/env bash
# Runs deadcode (functions no test or main reaches) over the current module
# and fails on any it reports. deadcode prints paths relative to the module
# directory. In the root module only internal/ packages count: outside
# internal/, unreached functions are the root's public API or cmd entry
# points, which users call. The harness and bench modules have no public
# API, so every unreached function in them counts, cmd/ helpers included.
# internal/quic is upstream's copy (decision 0027): its unused test helpers
# are upstream's, skipped as in .golangci.yml. deadcode is pinned and built
# with the pinned Go. It loads the host's GOOS only, so code built for
# another OS (the harness's windows files) is never reported.
set -euo pipefail

out=$(go run golang.org/x/tools/cmd/deadcode@v0.52.0 -test ./...)
# GOWORK=off: under go.work, go list -m lists every workspace module.
if [ "$(GOWORK=off go list -m)" = github.com/roachadam/mimicry ]; then
	out=$(echo "$out" | grep '^internal/' | grep -v '^internal/quic/' || true)
fi
if [ -n "$out" ]; then
	echo "$out"
	echo "deadcode: $(echo "$out" | wc -l | tr -d ' ') unreachable functions" >&2
	exit 1
fi
