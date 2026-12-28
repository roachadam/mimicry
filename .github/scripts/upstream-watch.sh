#!/usr/bin/env bash
# Lists the changes to x/net's QUIC code, tests aside, since the commit
# internal/quic/UPSTREAM.md says it was reviewed up to. Prints nothing when
# there are none. $1 is a clone of https://go.googlesource.com/net.
set -euo pipefail

net=$1
reviewed=$(sed -nE 's/^- Reviewed up to: `([0-9a-f]{40})`.*/\1/p' internal/quic/UPSTREAM.md)
[ -n "$reviewed" ] || { echo "internal/quic/UPSTREAM.md: no 'Reviewed up to' commit" >&2; exit 1; }

changes=$(git -C "$net" log --reverse --date=short \
  --format='- %cd [`%h`](https://go.googlesource.com/net/+/%H) %s' \
  "$reviewed..origin/HEAD" -- quic internal/quic/quicwire internal/testcert ':!*_test.go')
[ -n "$changes" ] || exit 0

cat <<EOF
\`internal/quic\` is a copy of x/net's QUIC code. These changes to it have not been reviewed:

$changes

Take or decline each as [UPSTREAM.md](https://github.com/roachadam/mimicry/blob/main/internal/quic/UPSTREAM.md#syncing) says, then move its "Reviewed up to" commit. This issue closes itself on the next run.
EOF
