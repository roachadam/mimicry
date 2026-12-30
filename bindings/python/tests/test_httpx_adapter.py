"""The httpx sync and async transports against the local TLS server."""

from __future__ import annotations

import asyncio
import hashlib
from collections.abc import AsyncIterator, Iterator
from typing import Any

import httpx
import pytest

import mimicry
from mimicry import Kind, aio
from mimicry.httpx_adapter import AsyncMimicryTransport, MimicryTransport

from .conftest import config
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
