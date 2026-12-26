#!/bin/sh
# Runs cmd/nightly on current origin/main: nightly.sh <configuration>.
# launchd starts it in the refresh's own clone, whose changes it discards
# (docs/refreshing-profiles.md, Nightly refreshes).
set -eu

# A function, read whole before git replaces this file.
main() {
	config=$1
	cd "$(dirname "$0")/../.."

	# The repository is public: no credentials, and none asked for.
	export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 GIT_TERMINAL_PROMPT=0
	git -c credential.helper= -c http.lowSpeedLimit=1000 -c http.lowSpeedTime=60 \
		fetch --quiet origin +refs/heads/main:refs/remotes/origin/main
	git reset --quiet --hard
	git clean --quiet -fd
	git switch --quiet --detach origin/main

	bin="$(git rev-parse --absolute-git-dir)/nightly"
	go build -o "$bin" ./cmd/nightly
	exec "$bin" -config "$config"
}

main "$@"
exit
