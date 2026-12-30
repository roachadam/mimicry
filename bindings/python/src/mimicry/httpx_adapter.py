"""``httpx`` transports backed by mimicry.

``MimicryTransport`` is an ``httpx.BaseTransport``; ``AsyncMimicryTransport``
is its ``httpx.AsyncBaseTransport``. Pass either to ``httpx.Client``::

    import httpx
    import mimicry
    from mimicry import Config, profiles
    from mimicry.httpx_adapter import MimicryTransport

    transport = MimicryTransport(Config(profile=profiles.chrome_macos()))
    with httpx.Client(transport=transport) as client:
        resp = client.get("https://www.shop.example/api/stock/42")

httpx owns cookies, redirects and its own default headers; the transport
sends each prepared request one hop through mimicry and streams the response
back. Requests are sent as ``Fetch`` (like an API call) unless the transport
is made with ``kind=Kind.NAVIGATE`` for a page load. Extra dependencies of
the SDK are not imported until this module is.
"""

from __future__ import annotations

from collections.abc import AsyncIterable, AsyncIterator, Iterator, Mapping
from typing import Any, cast

import httpx

import mimicry

from . import aio
from ._types import Body, Config, Headers, Kind, Options, Request


class _SyncStream(httpx.SyncByteStream):
    def __init__(self, response: mimicry.Response) -> None:
        self._response = response

    def __iter__(self) -> Iterator[bytes]:
        return self._response.iter_bytes()

    def close(self) -> None:
        self._response.close()


class _AsyncStream(httpx.AsyncByteStream):
    def __init__(self, response: aio.AsyncResponse) -> None:
        self._response = response

    async def __aiter__(self) -> AsyncIterator[bytes]:
        async for chunk in self._response.aiter_bytes():
            yield chunk

    async def aclose(self) -> None:
        await self._response.close()


def _default_headers() -> dict[str, str]:
    """The headers an ``httpx.Client`` gives every request by default."""
    client = httpx.Client()
    try:
        return {name.lower(): value for name, value in client.headers.items()}
    finally:
        client.close()


_DEFAULTS: dict[str, str] | None = None


def _defaults() -> dict[str, str]:
    global _DEFAULTS
    if _DEFAULTS is None:
        _DEFAULTS = _default_headers()
    return _DEFAULTS


def _forward_headers(headers: httpx.Headers, defaults: Mapping[str, str]) -> Headers:
    """httpx's headers, without its own defaults or Host."""
    out = Headers()
    for name, value in headers.multi_items():
        lower = name.lower()
        if lower == "host":
            continue
        if defaults.get(lower) == value:
            continue
        out.add(name, value)
    return out


def _content_length(headers: Headers) -> int | None:
    raw = headers.get("Content-Length")
    if raw is None:
        return None
    try:
        n = int(raw)
    except ValueError:
        return None
    return n if n >= 0 else None


def _whole_body(stream: httpx.ByteStream) -> Body:
    """A ByteStream's bytes, whether or not Request.read() cached them."""
    content = b"".join(bytes(chunk) for chunk in stream)
    return content if content else None


def _sync_body(stream: httpx.SyncByteStream) -> Body:
    def chunks() -> Iterator[bytes]:
        for chunk in stream:
            yield bytes(chunk)

    return chunks()


async def _async_body(stream: Any) -> Body:
    async def chunks() -> AsyncIterator[bytes]:
        if isinstance(stream, AsyncIterable):
            async for chunk in stream:
                yield bytes(chunk)
        else:
            for chunk in stream:
                yield bytes(chunk)

    return chunks()


def _timeout(request: httpx.Request) -> float | None:
    """httpx's per-phase timeout as mimicry's whole-exchange timeout.

    mimicry bounds the whole call, not each phase: take the largest of
    ``connect`` and ``read``.
    """
    extensions = request.extensions
    timeout = extensions.get("timeout")
    if not isinstance(timeout, Mapping):
        return None
    values: list[float] = []
    for phase in ("connect", "read"):
        value = timeout.get(phase)
        if isinstance(value, (int, float)):
            values.append(float(value))
    return max(values) if values else None


def _http_version(proto: str) -> bytes:
    if proto.startswith("HTTP/2"):
        return b"HTTP/2"
    if proto.startswith("HTTP/3"):
        return b"HTTP/3"
    if proto.startswith("HTTP/1"):
        return b"HTTP/1.1"
    return proto.encode("ascii", errors="ignore")


def _extensions(head: Any) -> dict[str, bytes]:
    extensions: dict[str, bytes] = {"http_version": _http_version(head.proto)}
    reason = head.status.partition(" ")[2]
    if reason:
        extensions["reason_phrase"] = reason.encode("ascii", errors="ignore")
    return extensions


def _headers(headers: Headers) -> list[tuple[str, str]]:
    return list(headers.items())


def _request(
    request: httpx.Request,
    headers: Headers,
    body: Body,
    content_length: int | None,
    options: Options,
) -> Request:
    return Request(
        method=request.method,
        url=str(request.url),
        headers=headers,
        body=body,
        content_length=content_length,
        options=options,
        timeout=_timeout(request),
    )


class MimicryTransport(httpx.BaseTransport):
    """An ``httpx.BaseTransport`` that sends through mimicry.

    ``transport`` is a :class:`mimicry.Transport` or a
    :class:`mimicry.Config` to make one from. Closing the transport closes
    the mimicry transport it wraps.
    """

    def __init__(
        self,
        transport: mimicry.Transport | Config,
        *,
        kind: Kind = Kind.FETCH,
        page: str | None = None,
    ) -> None:
        self._transport = mimicry.new_transport(transport) if isinstance(transport, Config) else transport
        self._options = Options(kind=kind, page=page)
        self._defaults = _defaults()

    def handle_request(self, request: httpx.Request) -> httpx.Response:
        headers = _forward_headers(request.headers, self._defaults)
        if isinstance(request.stream, httpx.ByteStream):
            body: Body = _whole_body(request.stream)
            content_length = None
        else:
            body = _sync_body(cast(httpx.SyncByteStream, request.stream))
            content_length = _content_length(headers)
        resp = self._transport.round_trip(_request(request, headers, body, content_length, self._options))
        return httpx.Response(
            resp.status_code,
            headers=_headers(resp.headers),
            stream=_SyncStream(resp),
            request=request,
            extensions=_extensions(resp.head),
        )

    def close(self) -> None:
        """Close the mimicry transport."""
        self._transport.close()


class AsyncMimicryTransport(httpx.AsyncBaseTransport):
    """An ``httpx.AsyncBaseTransport`` that sends through mimicry.

    ``transport`` is a :class:`mimicry.aio.AsyncTransport` or a
    :class:`mimicry.Config` to make one from (made on the first request, in
    the event loop). Closing the transport closes the mimicry transport it
    wraps.
    """

    def __init__(
        self,
        transport: aio.AsyncTransport | Config,
        *,
        kind: Kind = Kind.FETCH,
        page: str | None = None,
    ) -> None:
        self._config = transport if isinstance(transport, Config) else None
        self._transport: aio.AsyncTransport | None = None if self._config is not None else transport  # type: ignore[assignment]
        self._options = Options(kind=kind, page=page)
        self._defaults = _defaults()

    async def _transport_for_request(self) -> aio.AsyncTransport:
        if self._transport is None:
            assert self._config is not None
            self._transport = await aio.new_transport(self._config)
        return self._transport

    async def handle_async_request(self, request: httpx.Request) -> httpx.Response:
        transport = await self._transport_for_request()
        headers = _forward_headers(request.headers, self._defaults)
        if isinstance(request.stream, httpx.ByteStream):
            body: Body = _whole_body(request.stream)
            content_length = None
        else:
            body = await _async_body(request.stream)
            content_length = _content_length(headers)
        resp = await transport.round_trip(_request(request, headers, body, content_length, self._options))
        return httpx.Response(
            resp.status_code,
            headers=_headers(resp.headers),
            stream=_AsyncStream(resp),
            request=request,
            extensions=_extensions(resp.head),
        )

    async def aclose(self) -> None:
        """Close the mimicry transport."""
        if self._transport is not None:
            await self._transport.close()


__all__ = ["AsyncMimicryTransport", "MimicryTransport"]
