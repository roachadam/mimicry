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
is made with ``kind=Kind.NAVIGATE`` for a page load. A multipart/form-data
body httpx encoded (``files=``) is written again as the profile's browser
writes it (decision 0077), where the profile measured it, and the same bytes
go again on a 307 or 308 redirect. Extra dependencies of the SDK are not
imported until this module is.
"""

from __future__ import annotations

import io
import re
import weakref
from collections.abc import AsyncIterable, AsyncIterator, Iterator, Mapping
from typing import Any, cast

import httpx
from httpx._multipart import DataField, FileField, MultipartStream

import mimicry

from . import aio
from ._sync import _browser_form
from ._types import (
    Body,
    Config,
    Headers,
    Kind,
    MultipartField,
    MultipartFile,
    MultipartPart,
    Options,
    Request,
    _dial_seconds,
    _form_headers,
)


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


# httpx's own boundary: 16 random bytes in hex.
_BOUNDARY = re.compile(rb"[0-9a-f]{32}")
_PRINTABLE = re.compile(r"[ -~]*")


def _form_parts(request: httpx.Request) -> list[MultipartPart] | None:
    """The fields of a multipart body httpx encoded (``files=``), as the
    core takes them; None for a body that is not one, a boundary the caller
    set (their own Content-Type), or a field a browser's form cannot hold."""
    stream = request.stream
    if not isinstance(stream, MultipartStream):
        return None
    if request.headers.get("content-type") != stream.content_type or not _BOUNDARY.fullmatch(stream.boundary):
        return None
    parts: list[MultipartPart] = []
    for field in stream.fields:
        part = _form_field(field) if isinstance(field, DataField) else _form_file(field)
        if part is None:
            return None
        parts.append(part)
    return parts


def _form_field(field: DataField) -> MultipartPart | None:
    value = field.value
    if isinstance(value, bytes):
        try:
            value = value.decode()
        except UnicodeDecodeError:
            return None
    return MultipartField(field.name, value)


def _form_file(field: FileField) -> MultipartPart | None:
    """A file field. Its type is the caller's, or the one httpx guessed from
    the file name when there was none (FileField keeps no trace of which).
    Other part headers are the caller's own, which no browser writes. httpx
    writes a part without a file name (None or "") as a text field."""
    content_type: str | None = None
    for name, value in field.headers.items():
        if name.lower() != "content-type" or content_type is not None or not _PRINTABLE.fullmatch(value):
            return None
        content_type = value
    file = field.file
    if not field.filename:
        if content_type is not None:
            return None
        data = file if isinstance(file, (str, bytes)) else b"".join(field.render_data())
        return _form_field(DataField(field.name, data))
    if isinstance(file, str):
        return MultipartFile(field.name, field.filename, file.encode(), content_type or "")
    if isinstance(file, bytes):
        return MultipartFile(field.name, field.filename, file, content_type or "")
    length = field.get_length()
    if length is None:
        return None
    # httpx reads a file from its start.
    if hasattr(file, "seek"):
        try:
            file.seek(0)
        except io.UnsupportedOperation:
            pass
    return MultipartFile(
        field.name, field.filename, file, content_type or "", size=length - len(field.render_headers())
    )


_Forms = weakref.WeakKeyDictionary[MultipartStream, tuple[str, bytes]]
"""Re-encoded bodies by httpx's stream, which httpx sends again on a 307 or
308: the browser resends the same bytes, boundary included."""


def _cached_form(forms: _Forms, request: httpx.Request) -> tuple[str, bytes] | None:
    stream = request.stream
    return forms.get(stream) if isinstance(stream, MultipartStream) else None


def _remember(forms: _Forms, request: httpx.Request, form: tuple[str, bytes] | None) -> None:
    if form is not None and isinstance(request.stream, MultipartStream):
        forms[request.stream] = form


def _form_request(headers: Headers, content_type: str, body: bytes) -> tuple[Headers, Body, int]:
    """The re-encoded body, streamed as httpx's was, with its headers."""
    return _form_headers(headers, content_type, len(body)), iter((body,)), len(body)


def _timeout(request: httpx.Request, dial: float) -> float | None:
    """httpx's per-phase timeout as mimicry's whole-call timeout.

    httpx bounds connecting and each wait for the server, as requests does.
    mimicry bounds the whole call, request and response bodies included, so
    it gets ``connect + read``, the requests adapter's rule: a request that
    connects within ``connect`` and is done within ``read`` of that is never
    cut; long uploads or downloads need a larger timeout. ``read=None``
    leaves the call without a limit; ``connect=None`` is mimicry's dial
    bound, ``dial`` seconds.
    """
    timeout = request.extensions.get("timeout")
    if not isinstance(timeout, Mapping):
        return None
    connect, read = timeout.get("connect"), timeout.get("read")
    if not isinstance(read, (int, float)):
        return None
    return (float(connect) if isinstance(connect, (int, float)) else dial) + float(read)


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
    dial: float,
) -> Request:
    return Request(
        method=request.method,
        url=str(request.url),
        headers=headers,
        body=body,
        content_length=content_length,
        options=options,
        timeout=_timeout(request, dial),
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
        self._dial = _dial_seconds(transport if isinstance(transport, Config) else None)
        self._transport = mimicry.new_transport(transport) if isinstance(transport, Config) else transport
        self._options = Options(kind=kind, page=page)
        self._defaults = _defaults()
        self._forms: _Forms = weakref.WeakKeyDictionary()

    def handle_request(self, request: httpx.Request) -> httpx.Response:
        headers = _forward_headers(request.headers, self._defaults)
        form = _cached_form(self._forms, request)
        if form is None:
            parts = _form_parts(request)
            form = None if parts is None else _browser_form(self._transport, parts)
            _remember(self._forms, request, form)
        body: Body
        content_length: int | None
        if form is not None:
            headers, body, content_length = _form_request(headers, *form)
        elif isinstance(request.stream, httpx.ByteStream):
            body = _whole_body(request.stream)
            content_length = None
        else:
            body = _sync_body(cast(httpx.SyncByteStream, request.stream))
            content_length = _content_length(headers)
        resp = self._transport.round_trip(_request(request, headers, body, content_length, self._options, self._dial))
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
        self._dial = _dial_seconds(self._config)
        self._transport: aio.AsyncTransport | None = None if self._config is not None else transport  # type: ignore[assignment]
        self._options = Options(kind=kind, page=page)
        self._defaults = _defaults()
        self._forms: _Forms = weakref.WeakKeyDictionary()

    async def _transport_for_request(self) -> aio.AsyncTransport:
        if self._transport is None:
            assert self._config is not None
            self._transport = await aio.new_transport(self._config)
        return self._transport

    async def handle_async_request(self, request: httpx.Request) -> httpx.Response:
        transport = await self._transport_for_request()
        headers = _forward_headers(request.headers, self._defaults)
        form = _cached_form(self._forms, request)
        if form is None:
            parts = _form_parts(request)
            form = None if parts is None else await aio._browser_form(transport, parts)
            _remember(self._forms, request, form)
        body: Body
        content_length: int | None
        if form is not None:
            headers, body, content_length = _form_request(headers, *form)
        elif isinstance(request.stream, httpx.ByteStream):
            body = _whole_body(request.stream)
            content_length = None
        else:
            body = await _async_body(request.stream)
            content_length = _content_length(headers)
        resp = await transport.round_trip(_request(request, headers, body, content_length, self._options, self._dial))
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
