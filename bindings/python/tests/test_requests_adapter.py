"""The requests adapter against the local TLS server."""

from __future__ import annotations

import hashlib
import io
import json
from typing import Any

import pytest
import requests

import mimicry
from mimicry import Kind
from mimicry.requests_adapter import MimicryAdapter

from .conftest import config
from .server import Server


def echo(resp: requests.Response) -> dict[str, Any]:
    assert resp.status_code == 200, resp.status_code
    data: dict[str, Any] = json.loads(resp.content)
    data["headers"] = {k.lower(): v for k, v in data["headers"]}
    return data


def session_with(server: Server, **kwargs: Any) -> requests.Session:
    session = requests.Session()
    session.trust_env = False
    adapter = MimicryAdapter(mimicry.new_transport(config()), **kwargs)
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
