"""A ``requests`` transport adapter backed by mimicry.

Mount it on a :class:`requests.Session`::

    import mimicry
    import requests
    from mimicry import Config, profiles
    from mimicry.requests_adapter import MimicryAdapter

    transport = mimicry.new_transport(Config(profile=profiles.chrome_macos()))
    session = requests.Session()
    session.mount("https://", MimicryAdapter(transport))
    session.mount("http://", MimicryAdapter(transport))
    resp = session.get("https://www.shop.example/api/stock/42")

Requests owns its cookie jar, redirects and prepared headers; the adapter
gives mimicry the prepared request one hop at a time and returns the final
response. Requests are sent as ``Fetch`` (like an API call) unless the
adapter is made with ``kind=Kind.NAVIGATE`` for a page load. Extra
dependencies of the SDK are not imported until this module is.
"""

from __future__ import annotations

import collections.abc
from typing import Any

import requests
from requests.adapters import BaseAdapter
from requests.models import PreparedRequest, Response
from requests.structures import CaseInsensitiveDict
from requests.utils import get_encoding_from_headers

import mimicry

from ._types import Body, Config, Headers, Kind, Options, Request


class _RawResponse:
    """Go's response body as requests' ``raw`` stream.

    ``requests.models.Response.iter_content`` reads ``raw.stream``; the
    cookie jar reads ``raw._original_response.msg.get_all("Set-Cookie")``.
    Closing it cancels a body that was not read to its end.
    """

    def __init__(self, response: mimicry.Response, head: Any) -> None:
        self._response = response
        self._chunks: Any = None
        self._buf = bytearray()
        self._closed = False
        self._original_response = _OriginalResponse(head)
        self.headers = response.headers

    def _next(self) -> bytes | None:
        if self._chunks is None:
            self._chunks = self._response.iter_bytes()
        try:
            chunk: Any = next(self._chunks)
            return bytes(chunk)
        except StopIteration:
            return None

    def stream(self, amt: int | None = None, decode_content: bool = True) -> collections.abc.Iterator[bytes]:
        """The body as it arrives, in pieces of at most ``amt`` bytes."""
        if self._closed:
            return
        while True:
            if amt and len(self._buf) >= amt:
                out = bytes(self._buf[:amt])
                del self._buf[:amt]
                yield out
                continue
            chunk = self._next()
            if chunk is None:
                if self._buf:
                    out = bytes(self._buf)
                    self._buf.clear()
                    yield out
                self._finish()
                return
            self._buf.extend(chunk)
            if not amt:
                out = bytes(self._buf)
                self._buf.clear()
                yield out

    def read(self, amt: int | None = None, decode_content: bool | None = None, cache_content: bool = False) -> bytes:
        """At most ``amt`` bytes, or the rest when ``amt`` is None."""
        if self._closed:
            return b""
        if amt is None:
            parts = [bytes(self._buf)]
            self._buf.clear()
            while (chunk := self._next()) is not None:
                parts.append(chunk)
            self._finish()
            return b"".join(parts)
        while len(self._buf) < amt:
            if (chunk := self._next()) is None:
                break
            self._buf.extend(chunk)
        out = bytes(self._buf[:amt])
        del self._buf[:amt]
        return out

    def readable(self) -> bool:
        return not self._closed

    @property
    def closed(self) -> bool:
        return self._closed

    def release_conn(self) -> None:
        """No pooled connection to release: mimicry owns it."""

    def close(self) -> None:
        if self._closed:
            return
        self._closed = True
        self._response.close()

    def _finish(self) -> None:
        if not self._closed:
            self._closed = True
            self._response.close()


class _Message:
    """The response headers in ``http.client.HTTPMessage``'s shape."""

    def __init__(self, headers: Headers) -> None:
        self._headers = headers

    def get_all(self, name: str, failobj: Any = None) -> Any:
        values = self._headers.get_all(name)
        return values if values else failobj

    def getheaders(self, name: str) -> list[str]:
        return self._headers.get_all(name)

    def get(self, name: str, failobj: Any = None) -> Any:
        value = self._headers.get(name)
        return failobj if value is None else value


class _OriginalResponse:
    """What ``requests.cookies.extract_cookies_to_jar`` reads."""

    def __init__(self, head: Any) -> None:
        self.msg = _Message(head.headers)
        self.status = head.status_code
        self.reason = _reason(head.status)
        self.version = 11 if head.proto.startswith("HTTP/1") else 20


def _reason(status: str) -> str:
    """``"200 OK"`` as ``"OK"``."""
    _, _, reason = status.partition(" ")
    return reason


def _default_headers() -> dict[str, str]:
    """The headers requests' Session gives every request by default."""
    session = requests.Session()
    return {
        name.lower(): value if isinstance(value, str) else value.decode("latin-1")
        for name, value in session.headers.items()
    }


def _forward_headers(headers: requests.structures.CaseInsensitiveDict[str], defaults: dict[str, str]) -> Headers:
    """Requests' headers, without its own defaults or Host.

    mimicry sends the profile's browser headers where requests places its
    own defaults; a header the caller changed is kept.
    """
    out = Headers()
    for name, value in headers.items():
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


def _iter_body(body: Any) -> collections.abc.Iterator[bytes]:
    if hasattr(body, "read") and callable(body.read):
        while True:
            chunk = body.read(64 << 10)
            if not chunk:
                return
            yield chunk.encode() if isinstance(chunk, str) else bytes(chunk)
    for chunk in body:
        yield chunk.encode() if isinstance(chunk, str) else bytes(chunk)


def _body(body: Any, content_length: int | None) -> tuple[Body, int | None]:
    """The request body as mimicry takes it, and a streamed body's length."""
    if body is None:
        return None, None
    if isinstance(body, (bytes, bytearray, memoryview, str)):
        return body, None
    return _iter_body(body), content_length


def _timeout(timeout: Any) -> float | None:
    """Requests' timeout (seconds, or ``(connect, read)``) as mimicry's."""
    if timeout is None:
        return None
    if isinstance(timeout, tuple):
        connect, read = timeout
        parts = [float(v) for v in (connect, read) if v is not None]
        return sum(parts) if parts else None
    return float(timeout)


def _proxy(url: str, proxies: Any) -> str | None:
    if not proxies:
        return None
    scheme = url.split(":", 1)[0].lower()
    value = proxies.get(scheme) or proxies.get("all")
    return value if isinstance(value, str) and value else None


def _response_headers(headers: Headers) -> dict[str, str]:
    out: dict[str, str] = {}
    names: dict[str, str] = {}
    for name, value in headers.items():
        key = names.setdefault(name.lower(), name)
        out[key] = f"{out[key]}, {value}" if key in out else value
    return out


class MimicryAdapter(BaseAdapter):
    """A ``requests`` adapter that sends through mimicry.

    ``transport`` is a :class:`mimicry.Transport` or a
    :class:`mimicry.Config` to make one from. Requests own the cookie jar and
    redirects; mount this on both schemes of a Session. The adapter closes
    its transport when the Session closes it.
    """

    def __init__(
        self,
        transport: mimicry.Transport | Config,
        *,
        kind: Kind = Kind.FETCH,
        page: str | None = None,
    ) -> None:
        super().__init__()
        self._transport = mimicry.new_transport(transport) if isinstance(transport, Config) else transport
        self._options = Options(kind=kind, page=page)
        self._defaults = _default_headers()

    def send(
        self,
        request: PreparedRequest,
        stream: bool = False,
        timeout: Any = None,
        verify: Any = True,
        cert: Any = None,
        proxies: Any = None,
    ) -> Response:
        if not isinstance(request.url, str):
            raise TypeError(f"mimicry: request has no URL: {request.url!r}")
        headers = _forward_headers(request.headers, self._defaults)
        body, content_length = _body(request.body, _content_length(headers))
        req = Request(
            method=request.method or "GET",
            url=request.url,
            headers=headers,
            body=body,
            content_length=content_length,
            options=self._options,
            proxy=_proxy(request.url, proxies),
            timeout=_timeout(timeout),
        )
        resp = self._transport.round_trip(req)
        raw = _RawResponse(resp, resp.head)
        out = Response()
        out.status_code = resp.status_code
        out.reason = _reason(resp.status)
        out.url = resp.url
        out.request = request
        out.raw = raw
        out.headers = CaseInsensitiveDict(_response_headers(resp.headers))
        out.encoding = get_encoding_from_headers(out.headers)
        out.connection = self  # type: ignore[assignment]
        return out

    def close(self) -> None:
        """Close the mimicry transport."""
        self._transport.close()


__all__ = ["MimicryAdapter"]
