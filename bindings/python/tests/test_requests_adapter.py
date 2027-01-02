"""The requests adapter against the local TLS server."""

from __future__ import annotations

import hashlib
import io
import json
from typing import Any, cast

import pytest
import requests

import mimicry
from mimicry import Kind, profiles
from mimicry.requests_adapter import MimicryAdapter

from .conftest import (
    CHROME_BOUNDARY,
    FIREFOX_BOUNDARY,
    FORM_DATA,
    FORM_FILES,
    LIBRARY_BOUNDARY,
    RecordingTransport,
    Sent,
    check_form,
    config,
    deprecated_profile,
    run_within,
)
from .server import Server


def echo(resp: requests.Response) -> dict[str, Any]:
    assert resp.status_code == 200, resp.status_code
    data: dict[str, Any] = json.loads(resp.content)
    data["headers"] = {k.lower(): v for k, v in data["headers"]}
    return data


def session_with(server: Server, profile: Any = None, **kwargs: Any) -> requests.Session:
    session = requests.Session()
    session.trust_env = False
    cfg = config() if profile is None else config(profile=profile)
    adapter = MimicryAdapter(mimicry.new_transport(cfg), **kwargs)
    session.mount(server.url("/"), adapter)
    return session


def test_requests_echo_with_browser_headers(server: Server) -> None:
    with session_with(server) as session:
        got = echo(session.get(server.url("/echo"), headers={"x-test": "1"}))
    assert got["headers"]["user-agent"].startswith("Mozilla/5.0")
    assert got["headers"]["x-test"] == "1"
    # API calls are fetch()-like; requests' own defaults did not leak.
    assert got["headers"]["sec-fetch-dest"] == "empty"
    assert "python-requests" not in got["headers"]["user-agent"]


def test_requests_navigate_kind(server: Server) -> None:
    with session_with(server, kind=Kind.NAVIGATE) as session:
        got = echo(session.get(server.url("/echo")))
    assert got["headers"]["sec-fetch-mode"] == "navigate"
    assert got["headers"]["sec-fetch-dest"] == "document"


def test_requests_streamed_bodies(server: Server) -> None:
    body = b"a" * 100_000
    with session_with(server) as session:
        for source in (iter([body[:1000], body[1000:]]), io.BytesIO(body)):
            got = echo(session.post(server.url("/echo"), data=source))
            assert got["body_length"] == len(body)
            assert got["body_sha256"] == hashlib.sha256(body).hexdigest()

        with session.get(server.url("/bytes/200000"), stream=True) as resp:
            assert resp.status_code == 200
            n = sum(len(chunk) for chunk in resp.iter_content(chunk_size=65_536))
        assert n == 200_000


def test_requests_multipart_as_the_browser(server: Server) -> None:
    """A files= upload is re-encoded as the profile's browser writes the
    form (decision 0077); a profile without the multipart capture, or a
    core older than protocol 1.2, keeps requests' body."""
    for profile, boundary in (
        (profiles.chrome_macos(), CHROME_BOUNDARY),
        (profiles.firefox_macos(), FIREFOX_BOUNDARY),
        (deprecated_profile(), LIBRARY_BOUNDARY),
    ):
        with session_with(server, profile) as session:
            check_form(echo(session.post(server.url("/form"), data=FORM_DATA, files=FORM_FILES)), boundary)

    with mimicry.Core.spawn() as core, requests.Session() as session:
        core._async.protocol_minor = 1
        session.trust_env = False
        session.mount(server.url("/"), MimicryAdapter(mimicry.new_transport(config(), core=core)))
        check_form(echo(session.post(server.url("/form"), data=FORM_DATA, files=FORM_FILES)), LIBRARY_BOUNDARY)


def test_requests_multipart_parsed_profile_closed(server: Server) -> None:
    """A parsed profile closed after making the transport: the
    transport's own profile still writes the body."""
    parsed = mimicry.parse_profile(mimicry.profile_spec(profiles.chrome_macos())[1])
    with session_with(server, parsed) as session:
        parsed.close()
        check_form(echo(session.post(server.url("/form"), data=FORM_DATA, files=FORM_FILES)), CHROME_BOUNDARY)


def test_requests_multipart_urllib3_1(server: Server, monkeypatch: pytest.MonkeyPatch) -> None:
    """Under urllib3 1.x, which escapes names otherwise, requests' body goes
    as it is."""
    monkeypatch.setattr("mimicry.requests_adapter._URLLIB3_2", False)
    with session_with(server) as session:
        check_form(echo(session.post(server.url("/form"), data=FORM_DATA, files=FORM_FILES)), LIBRARY_BOUNDARY)


def test_requests_multipart_307(server: Server) -> None:
    """A 307 sends the re-encoded body again, the same bytes."""
    with session_with(server) as session:
        got = echo(session.post(server.url("/307"), data=FORM_DATA, files=FORM_FILES))
        check_form(got, CHROME_BOUNDARY)
        assert got["target"] == f"/form?sha256={got['body_sha256']}"


def test_requests_redirects_and_cookies(server: Server) -> None:
    with session_with(server) as session:
        resp = session.get(server.url("/redirect"))
        assert resp.status_code == 200
        assert resp.url == server.url("/echo")
        assert len(resp.history) == 1

        session.get(server.url("/cookies")).close()
        got = echo(session.get(server.url("/echo")))
        assert got["headers"]["cookie"] == "a=1; b=2"


def test_requests_timeout(server: Server) -> None:
    with session_with(server) as session, pytest.raises(mimicry.DeadlineError):
        session.get(server.url("/hang"), timeout=0.3)


def test_requests_timeout_without_connect_limit(server: Server) -> None:
    # connect=None is mimicry's dial bound (Config.dial_timeout), not no limit.
    session = requests.Session()
    session.trust_env = False
    session.mount(server.url("/"), MimicryAdapter(config(dial_timeout=0.2)))
    with session, pytest.raises(mimicry.DeadlineError):
        run_within(5, lambda: session.get(server.url("/hang"), timeout=(None, 0.3)))


@pytest.mark.parametrize(
    ("timeout", "want"),
    [
        (None, None),
        (5, 10.0),
        ((2, 5), 7.0),
        ((None, 5), 35.0),
        ((2, None), None),
    ],
)
def test_requests_timeout_is_connect_plus_read(timeout: Any, want: float | None) -> None:
    # A number is both phases; mimicry's whole-call timeout is connect + read.
    recorder = RecordingTransport()
    session = requests.Session()
    session.trust_env = False
    session.mount("https://", MimicryAdapter(cast(mimicry.Transport, recorder)))
    with session, pytest.raises(Sent):
        session.get("https://example.com/", timeout=timeout)
    assert recorder.request is not None
    assert recorder.request.timeout == want


def test_requests_proxy_is_mapped(server: Server) -> None:
    with session_with(server) as session, pytest.raises(mimicry.MimicryError):
        session.get(server.url("/echo"), proxies={"https": "http://127.0.0.1:1"})


def test_requests_adapter_accepts_config(server: Server) -> None:
    session = requests.Session()
    session.trust_env = False
    session.mount("https://", MimicryAdapter(config()))
    try:
        assert session.get(server.url("/echo")).status_code == 200
    finally:
        session.close()
