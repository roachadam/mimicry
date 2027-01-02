"""The httpx sync and async transports against the local TLS server."""

from __future__ import annotations

import asyncio
import hashlib
import re
from collections.abc import AsyncIterator, Iterator
from typing import Any, cast

import httpx
import pytest

import mimicry
from mimicry import Kind, aio, profiles
from mimicry.httpx_adapter import AsyncMimicryTransport, MimicryTransport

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


def echo(resp: httpx.Response) -> dict[str, Any]:
    assert resp.status_code == 200, resp.status_code
    data: dict[str, Any] = resp.json()
    data["headers"] = {k.lower(): v for k, v in data["headers"]}
    return data


def test_httpx_echo_with_browser_headers(server: Server) -> None:
    transport = MimicryTransport(mimicry.new_transport(config()))
    with httpx.Client(transport=transport, trust_env=False) as client:
        resp = client.get(server.url("/echo"), headers={"x-h": "y"})
        got = echo(resp)
    assert resp.http_version == "HTTP/1.1"
    assert got["headers"]["user-agent"].startswith("Mozilla/5.0")
    assert got["headers"]["x-h"] == "y"
    assert got["headers"]["sec-fetch-dest"] == "empty"
    assert "python-httpx" not in got["headers"]["user-agent"]


def test_httpx_navigate_kind(server: Server) -> None:
    transport = MimicryTransport(config(), kind=Kind.NAVIGATE)
    with httpx.Client(transport=transport, trust_env=False) as client:
        got = echo(client.get(server.url("/echo")))
    assert got["headers"]["sec-fetch-mode"] == "navigate"
    assert got["headers"]["sec-fetch-dest"] == "document"


def test_httpx_streamed_bodies(server: Server) -> None:
    body = b"b" * 100_000
    transport = MimicryTransport(mimicry.new_transport(config()))
    with httpx.Client(transport=transport, trust_env=False) as client:

        def gen() -> Iterator[bytes]:
            yield body[:1000]
            yield body[1000:]

        got = echo(client.post(server.url("/echo"), content=gen()))
        assert got["body_length"] == len(body)
        assert got["body_sha256"] == hashlib.sha256(body).hexdigest()

        with client.stream("GET", server.url("/bytes/200000")) as resp:
            assert resp.status_code == 200
            n = sum(len(chunk) for chunk in resp.iter_bytes())
        assert n == 200_000


def test_httpx_multipart_as_the_browser(server: Server) -> None:
    """A files= upload is re-encoded as the profile's browser writes the
    form (decision 0077), by the sync and the async transport; a profile
    without the multipart capture keeps httpx's body."""
    for profile, boundary in (
        (profiles.chrome_macos(), CHROME_BOUNDARY),
        (profiles.firefox_macos(), FIREFOX_BOUNDARY),
        (deprecated_profile(), LIBRARY_BOUNDARY),
    ):
        transport = MimicryTransport(mimicry.new_transport(config(profile=profile)))
        with httpx.Client(transport=transport, trust_env=False) as client:
            check_form(echo(client.post(server.url("/form"), data=FORM_DATA, files=FORM_FILES)), boundary)

    async def main() -> None:
        transport = AsyncMimicryTransport(config())
        async with httpx.AsyncClient(transport=transport, trust_env=False) as client:
            check_form(echo(await client.post(server.url("/form"), data=FORM_DATA, files=FORM_FILES)), CHROME_BOUNDARY)

    asyncio.run(asyncio.wait_for(main(), 120))


def test_httpx_multipart_over_64_mib(server: Server) -> None:
    """Past the core's 64 MiB bound httpx's body goes as it is: a file over
    it is not sent to the core, one whose body passes it the core refuses."""
    transport = MimicryTransport(mimicry.new_transport(config()))
    with httpx.Client(transport=transport, trust_env=False) as client:
        for size in ((64 << 20) + 1, 64 << 20):
            got = echo(client.post(server.url("/echo"), files={"f": ("f.bin", bytes(size), "")}))
            assert re.fullmatch(f"multipart/form-data; boundary={LIBRARY_BOUNDARY}", got["headers"]["content-type"])
            assert got["body_length"] > size


def test_httpx_multipart_307(server: Server) -> None:
    """A 307 sends the re-encoded body again, the same bytes, by the sync
    and the async transport."""
    transport = MimicryTransport(mimicry.new_transport(config()))
    with httpx.Client(transport=transport, trust_env=False, follow_redirects=True) as client:
        got = echo(client.post(server.url("/307"), data=FORM_DATA, files=FORM_FILES))
        check_form(got, CHROME_BOUNDARY)
        assert got["target"] == f"/form?sha256={got['body_sha256']}"

    async def main() -> None:
        transport = AsyncMimicryTransport(config())
        async with httpx.AsyncClient(transport=transport, trust_env=False, follow_redirects=True) as client:
            got = echo(await client.post(server.url("/307"), data=FORM_DATA, files=FORM_FILES))
            check_form(got, CHROME_BOUNDARY)
            assert got["target"] == f"/form?sha256={got['body_sha256']}"

    asyncio.run(asyncio.wait_for(main(), 120))


def test_httpx_redirects_and_cookies(server: Server) -> None:
    transport = MimicryTransport(mimicry.new_transport(config()))
    with httpx.Client(transport=transport, trust_env=False, follow_redirects=True) as client:
        resp = client.get(server.url("/redirect"))
        assert resp.status_code == 200
        assert str(resp.url) == server.url("/echo")
        assert len(resp.history) == 1

        resp = client.get(server.url("/cookies"))
        assert len(resp.headers.get_list("set-cookie")) == 2
        got = echo(client.get(server.url("/echo")))
        assert got["headers"]["cookie"] == "a=1; b=2"


def test_httpx_timeout(server: Server) -> None:
    transport = MimicryTransport(mimicry.new_transport(config()))
    with httpx.Client(transport=transport, trust_env=False, timeout=0.3) as client, pytest.raises(TimeoutError):
        client.get(server.url("/hang"))


def test_httpx_timeout_without_connect_limit(server: Server) -> None:
    # connect=None is mimicry's dial bound (Config.dial_timeout), not no limit.
    transport = MimicryTransport(config(dial_timeout=0.2))
    timeout = httpx.Timeout(0.3, connect=None)
    with httpx.Client(transport=transport, trust_env=False, timeout=timeout) as client, pytest.raises(TimeoutError):
        run_within(5, lambda: client.get(server.url("/hang")))


@pytest.mark.parametrize(
    ("timeout", "want"),
    [
        (None, None),
        (5, 10.0),
        (httpx.Timeout(5, connect=2), 7.0),
        (httpx.Timeout(1, connect=2, read=3, write=10, pool=10), 5.0),
        (httpx.Timeout(5, read=None), None),
        (httpx.Timeout(5, connect=None), 35.0),
    ],
)
def test_httpx_timeout_is_connect_plus_read(timeout: Any, want: float | None) -> None:
    # The requests adapter's rule: mimicry's whole-call timeout is connect + read.
    recorder = RecordingTransport()
    transport = MimicryTransport(cast(mimicry.Transport, recorder))
    with httpx.Client(transport=transport, trust_env=False, timeout=timeout) as client, pytest.raises(Sent):
        client.get("https://example.com/")
    assert recorder.request is not None
    assert recorder.request.timeout == want


def test_async_httpx(server: Server) -> None:
    body = b"c" * 50_000

    async def main() -> None:
        transport = AsyncMimicryTransport(await aio.new_transport(config()))
        async with httpx.AsyncClient(transport=transport, trust_env=False, follow_redirects=True) as client:
            resp = await client.get(server.url("/echo"))
            got = echo(resp)
            assert got["headers"]["user-agent"].startswith("Mozilla/5.0")
            assert got["headers"]["sec-fetch-dest"] == "empty"

            async def gen() -> AsyncIterator[bytes]:
                yield body[:1000]
                yield body[1000:]

            got = echo(await client.post(server.url("/echo"), content=gen()))
            assert got["body_length"] == len(body)
            assert got["body_sha256"] == hashlib.sha256(body).hexdigest()

            async with client.stream("GET", server.url("/bytes/100000")) as streamed:
                n = 0
                async for chunk in streamed.aiter_bytes():
                    n += len(chunk)
            assert n == 100_000

            assert (await client.get(server.url("/redirect"))).status_code == 200
            await client.get(server.url("/cookies"))
            got = echo(await client.get(server.url("/echo")))
            assert got["headers"]["cookie"] == "a=1; b=2"

    asyncio.run(asyncio.wait_for(main(), 120))


def test_async_httpx_config_and_timeout(server: Server) -> None:
    async def main() -> None:
        transport = AsyncMimicryTransport(config(), kind=Kind.NAVIGATE)
        async with httpx.AsyncClient(transport=transport, trust_env=False, timeout=0.3) as client:
            got = echo(await client.get(server.url("/echo")))
            assert got["headers"]["sec-fetch-mode"] == "navigate"
            with pytest.raises(TimeoutError):
                await client.get(server.url("/hang"))

    asyncio.run(asyncio.wait_for(main(), 120))
