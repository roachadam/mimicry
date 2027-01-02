from __future__ import annotations

import re
import threading
from collections.abc import Callable, Iterator
from typing import Any

import pytest

import mimicry
from mimicry import Config, profiles

from .server import CA, Server

# A form the adapters' tests upload to /form: a field whose name has a '"'
# and whose value a lone LF, and a typed file.
FORM_DATA = {'a"b': "x\ny"}
FORM_FILES = {"f": ("a.txt", b"hello", "text/plain")}

CHROME_BOUNDARY = "----WebKitFormBoundary[0-9A-Za-z]{16}"
FIREFOX_BOUNDARY = "----geckoformboundary[0-9a-f]+"
LIBRARY_BOUNDARY = "[0-9a-f]{32}"
"""The boundary requests (urllib3) and httpx draw: 16 random bytes in hex."""


def check_form(got: dict[str, Any], boundary: str) -> None:
    """FORM_DATA and FORM_FILES arrived at /form with a boundary matching
    the regex ``boundary`` and Content-Length the body's length. With a
    browser's boundary, as the browser writes them (decision 0077): '"' in
    a name as %22, a lone LF in a value as CRLF. With LIBRARY_BOUNDARY, as
    the library encoded them (the value's LF kept)."""
    m = re.fullmatch(f"multipart/form-data; boundary=({boundary})", got["headers"]["content-type"])
    assert m, got["headers"]["content-type"]
    assert int(got["headers"]["content-length"]) == got["body_length"] == len(got["body"])
    assert "transfer-encoding" not in got["headers"]
    b = m.group(1)
    if boundary == LIBRARY_BOUNDARY:
        assert "\r\n\r\nx\ny\r\n--" in got["body"], got["body"]
        return
    assert got["body"] == (
        f'--{b}\r\nContent-Disposition: form-data; name="a%22b"\r\n\r\nx\r\ny\r\n'
        f'--{b}\r\nContent-Disposition: form-data; name="f"; filename="a.txt"\r\n'
        f"Content-Type: text/plain\r\n\r\nhello\r\n--{b}--\r\n"
    )


def deprecated_profile() -> mimicry.Profile:
    """chrome-156-macos, a deprecated profile without the multipart capture,
    parsed (a name would spend its one DeprecatedProfileWarning)."""
    return mimicry.parse_profile(mimicry.profile_spec("chrome-156-macos")[1])


def run_within(seconds: float, fn: Callable[[], object]) -> None:
    """Run ``fn`` on a daemon thread and re-raise what it raises; fail if it
    is still running after ``seconds`` (the thread is left behind)."""
    done: list[BaseException | None] = []

    def run() -> None:
        try:
            fn()
        except BaseException as e:  # noqa: BLE001 - re-raised on the caller's thread
            done.append(e)
        else:
            done.append(None)

    t = threading.Thread(target=run, daemon=True)
    t.start()
    t.join(seconds)
    assert done, f"still running after {seconds} s"
    if done[0] is not None:
        raise done[0]


class Sent(Exception):
    """What RecordingTransport raises instead of sending."""


class RecordingTransport:
    """Records the request it is given and sends nothing."""

    def __init__(self) -> None:
        self.request: mimicry.Request | None = None

    def round_trip(self, request: mimicry.Request) -> mimicry.Response:
        self.request = request
        raise Sent

    def close(self) -> None:
        pass


@pytest.fixture(scope="session")
def server() -> Iterator[Server]:
    s = Server()
    yield s
    s.close()


def config(**kw: Any) -> Config:
    """A Chrome (macOS) config trusting the test server's CA."""
    kw.setdefault("profile", profiles.chrome_macos())
    return Config(root_cas=CA, **kw)


@pytest.fixture
def client(server: Server) -> Iterator[mimicry.Client]:
    with mimicry.new_client(config()) as c:
        yield c
