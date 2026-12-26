#!/usr/bin/env python3
"""Fails if a tracked file, decompressed if it is gzip, names a home directory,
a private or carrier-grade NAT address, or a default Windows host name:
the repository is public (AGENTS.md).

Examples use "example" as the user and RFC 5737 addresses. Go tests and
MADE_UP may use any private address. Machine nicknames have no
pattern, and listing them here would publish them: review catches those.
"""

import gzip
import multiprocessing
import os
import re
import subprocess
import sys

# A name, since Python before 3.12 (macOS has 3.9) takes no backslash in an
# f-string expression.
NEWLINE = b"\n"

# Directories whose Docker networks use made-up private addresses.
MADE_UP = ("internal/bench/", "internal/harness/cmd/interop/")

# Matched against lowercased content.
PATTERNS = {
    "home directory": re.compile(
        rb"(?:/users|/home|\\users)[\\/]+(?!(?:example|runner|capture)\b)[a-z0-9_-]+"
    ),
    "private address": re.compile(
        rb"(?<![0-9.])(?:192\.168|10\.[0-9]{1,3}|172\.(?:1[6-9]|2[0-9]|3[01])"
        rb"|100\.(?:6[4-9]|[7-9][0-9]|1[01][0-9]|12[0-7]))\.[0-9]{1,3}\.[0-9]{1,3}(?![0-9.])"
    ),
    "private IPv6 address": re.compile(rb"(?<![0-9a-z:])(?:fd[0-9a-f]{2}|fe80):[0-9a-f:]*:[0-9a-f]+"),
    "Windows host name": re.compile(rb"\bdesktop-(?=[a-z]*[0-9])[a-z0-9]{7}(?![a-z0-9-])"),
}


# What a match of each pattern holds: looking for it first is much faster.
LITERALS = {
    "home directory": (b"/users", b"/home", b"\\users"),
    "private address": (b"192.168.", b"10.", b"172.", b"100."),
    "private IPv6 address": (b"fe80:", b"fd"),
    "Windows host name": (b"desktop-",),
}


def check(path):
    try:
        with (gzip.open if path.endswith(".gz") else open)(path, "rb") as f:
            data = f.read().lower()
    except (FileNotFoundError, IsADirectoryError):
        return []
    # The line and kind only: printing the match would publish it in the log.
    return [
        f"::error file={path},line={data.count(NEWLINE, 0, m.start()) + 1}::holds a {kind}"
        for kind, pattern in PATTERNS.items()
        if not kind.startswith("private") or not path.endswith("_test.go") and not path.startswith(MADE_UP)
        if any(literal in data for literal in LITERALS[kind])
        for m in pattern.finditer(data)
    ]


def main():
    # Paths are from the root, wherever it is run.
    root = subprocess.run(["git", "rev-parse", "--show-toplevel"], check=True, capture_output=True, text=True)
    os.chdir(root.stdout.rstrip("\n"))
    files = subprocess.run(["git", "ls-files", "-z"], check=True, capture_output=True, text=True).stdout.split("\0")
    with multiprocessing.Pool() as pool:
        errors = [e for found in pool.imap_unordered(check, filter(None, files), 16) for e in found]
    print("\n".join(sorted(errors)[:50]))
    return 1 if errors else 0


if __name__ == "__main__":
    sys.exit(main())
