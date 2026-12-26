#!/bin/sh
# Runs cmd/nightly on current origin/main: nightly.sh <configuration>.
# launchd starts it in the refresh's own clone, whose changes it discards
# (docs/refreshing-profiles.md, Nightly refreshes).
set -eu

# A function, read whole before git replaces this file.
main() {
	config=$1
	cd "$(dirname "$0")/../.."

	git fetch --quiet origin +refs/heads/main:refs/remotes/origin/main
	git reset --quiet --hard
	git clean --quiet -fd
	git switch --quiet --detach origin/main

	bin=$(mktemp -d)
	trap 'rm -rf "$bin"' EXIT
	go build -o "$bin/nightly" ./cmd/nightly
	"$bin/nightly" -config "$config"
}

main "$@"
exit
