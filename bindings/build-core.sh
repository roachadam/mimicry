#!/usr/bin/env bash
# Builds mimicry-core: every build of it, the release's, CI's and the SDKs'
# tests', is made here, so they all carry the same flags.
#
#   bindings/build-core.sh <dir> [<version>]
#       every platform the SDKs ship (decision 0069), as
#       mimicry-core-<goos>-<goarch>[.exe], with SHA256SUMS beside them
#   bindings/build-core.sh --host <dir> [<version>]
#       this machine's only (go env GOOS GOARCH), as mimicry-core[.exe]:
#       the core the SDKs' tests start
#
# version as v1.2.3 (default: none). The release builds every platform's
# binary once, and the Node packages (scripts/pack.ts --core) and the
# Python wheels (build-wheels.sh, MIMICRY_CORE_DIR) carry those same files;
# CI builds them the same way before it packs. One Linux binary serves
# glibc and musl alike (the manylinux and the musllinux wheel).
#
# The build is static (CGO_ENABLED=0) and reproducible: -trimpath, no
# cgo, the module cache's sources only, so the same commit and Go build the
# same bytes (the release builds twice and compares). Go stamps each binary
# with whether the checkout had changes (vcs.modified), untracked files
# included: <dir> must be outside the checkout or ignored by git (the
# release's dist/ is), or a binary written there marks the next builds as
# modified.
set -euo pipefail

host=
if [ "${1:-}" = --host ]; then
	host=1
	shift
fi
root=$(git rev-parse --show-toplevel)
mkdir -p "${1:?usage: build-core.sh [--host] <dir> [<version>]}"
out=$(cd "$1" && pwd)
version=${2:-}

ldflags="-s -w"
[ -n "$version" ] && ldflags="$ldflags -X main.version=$version"

# build <goos> <goarch> <file in dir>
build() {
	(cd "$root" && CGO_ENABLED=0 GOOS=$1 GOARCH=$2 go build -trimpath -ldflags "$ldflags" -o "$out/$3" ./cmd/mimicry-core)
}

if [ -n "$host" ]; then
	goos=$(go env GOOS)
	exe=mimicry-core
	[ "$goos" = windows ] && exe=mimicry-core.exe
	build "$goos" "$(go env GOARCH)" "$exe"
	exit
fi

targets=(
	"darwin amd64"
	"darwin arm64"
	"linux amd64"
	"linux arm64"
	"windows amd64"
	"windows arm64"
)

for t in "${targets[@]}"; do
	read -r goos goarch <<<"$t"
	exe="mimicry-core-$goos-$goarch"
	[ "$goos" = windows ] && exe="$exe.exe"
	build "$goos" "$goarch" "$exe"
done

sum=(sha256sum)
command -v sha256sum >/dev/null || sum=(shasum -a 256)
(cd "$out" && "${sum[@]}" mimicry-core-* >SHA256SUMS)
cat "$out/SHA256SUMS"
