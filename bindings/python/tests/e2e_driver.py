"""The Python side of the harness's TestPythonSDKMatchesGo*
(internal/harness/e2e/python_test.go): a page's requests and WebSockets sent
through the SDK's async API, as the Go test asks.

One JSON command per line on stdin, ``{"id", "op", "args"}``; one answer per
line on stdout, ``{"id", "result"}`` or ``{"id", "error"}``. Commands run
concurrently (a WebSocket's reads wait while its writes go on). The core is
``$MIMICRY_CORE``, the one the test built. Bytes cross as base64 (Go's
encoding of []byte in JSON).

The schema is the harness's (internal/harness/e2e/sdk_test.go, sdkCommand and
the types after it), shared with the Node SDK's driver
(bindings/node/test/fixtures/harness-driver.ts); the TypedDicts below declare
it.

    op       args          result
    "start"  StartArgs     null
    "send"   SendArgs      null
    "dial"   DialArgs      the socket's number
    "write"  MessageArgs   null
    "read"   MessageArgs   the message's data
    "close"  MessageArgs   null
"""

from __future__ import annotations

import asyncio
import base64
import json
import sys
import threading
from typing import Any, TypedDict

import mimicry
from mimicry import Kind, MessageType, Options, Place, Request, aio


class StartArgs(TypedDict):
    """The profile's JSON, ``rootCAs`` PEM."""

    profile: str
    rootCAs: str
    dnsServer: str
    proxy: str
    browserProxyAuth: bool


class HeaderArg(TypedDict):
    """A header name with its values; none removes a default, as in Go."""

    name: str
    values: list[str]


class PlaceArg(TypedDict):
    header: str
    after: str
    before: str


class OptionsArg(TypedDict):
    kind: int
    page: str
    priority: int
    crossOrigin: int
    credentials: int
    noCORS: bool
    stylesheet: str
    ignoreCORS: bool
    headerPlacement: list[PlaceArg]
    clientHints: int


class SendArgs(TypedDict):
    method: str
    url: str
    options: OptionsArg
    header: list[HeaderArg]
    headerOrder: list[str]
    body: str
    stream: bool
    exact: bool


class DialArgs(TypedDict):
    url: str
    page: str
    protocols: list[str]
    header: list[HeaderArg]


class MessageArgs(TypedDict):
    ws: int
    binary: bool
    data: str | None


class Driver:
    def __init__(self, loop: asyncio.AbstractEventLoop) -> None:
        self.loop = loop
        self.client: aio.AsyncClient | None = None
        self.sockets: dict[int, aio.AsyncWebSocket] = {}
        self.out = threading.Lock()

    def answer(self, msg: dict[str, Any]) -> None:
        line = json.dumps(msg) + "\n"
        with self.out:
            sys.stdout.write(line)
            sys.stdout.flush()

    async def run(self, cmd: dict[str, Any]) -> None:
        try:
            result = await getattr(self, "op_" + cmd["op"])(cmd["args"])
            self.answer({"id": cmd["id"], "result": result})
        except Exception as e:  # noqa: BLE001 - every failure is the test's to report
            self.answer({"id": cmd["id"], "error": f"{type(e).__name__}: {e}"})

    async def op_start(self, a: StartArgs) -> None:
        profile = await aio.parse_profile(a["profile"])
        self.client = await aio.new_client(
            mimicry.Config(
                profile=profile,
                root_cas=a["rootCAs"].encode(),
                dns_server=a["dnsServer"],
                proxy=a["proxy"],
                browser_proxy_auth=a["browserProxyAuth"],
            )
        )

    async def op_send(self, a: SendArgs) -> None:
        assert self.client is not None
        o = a["options"]
        data = base64.b64decode(a["body"])
        body: Any = data or None
        if a["stream"]:
            body = iter([data])
        req = Request(
            a["method"],
            a["url"],
            headers={h["name"]: h["values"] for h in a["header"]},
            body=body,
            header_order=a["headerOrder"],
            options=Options(
                kind=Kind(o["kind"]),
                page=o["page"] or None,
                priority=mimicry.Priority(o["priority"]),
                cross_origin=mimicry.CrossOrigin(o["crossOrigin"]),
                credentials=mimicry.Credentials(o["credentials"]),
                no_cors=o["noCORS"],
                stylesheet=o["stylesheet"] or None,
                ignore_cors=o["ignoreCORS"],
                header_placement=[Place(p["header"], p["after"], p["before"]) for p in o["headerPlacement"]],
                client_hints=mimicry.HintDelegation(o["clientHints"]),
            ),
        )
        if a["exact"]:
            req = mimicry.exact(req)
        resp = await self.client.do(req)
        await resp.read()

    async def op_dial(self, a: DialArgs) -> int:
        assert self.client is not None
        ws = await self.client.dial_websocket(
            a["url"],
            mimicry.WebSocketOptions(
                page=a["page"] or None,
                protocols=a["protocols"],
                header={h["name"]: h["values"] for h in a["header"]},
            ),
        )
        sid = len(self.sockets) + 1
        self.sockets[sid] = ws
        return sid

    async def op_write(self, a: MessageArgs) -> None:
        data = base64.b64decode(a["data"] or "")
        await self.sockets[a["ws"]].write_message(MessageType.BINARY if a["binary"] else MessageType.TEXT, data)

    async def op_read(self, a: MessageArgs) -> str:
        _, data = await self.sockets[a["ws"]].read_message()
        return base64.b64encode(data).decode()

    async def op_close(self, a: MessageArgs) -> None:
        await self.sockets[a["ws"]].close(1000, "")


def main() -> None:
    loop = asyncio.new_event_loop()
    d = Driver(loop)
    tasks: set[asyncio.Future[None]] = set()

    def read() -> None:
        for line in sys.stdin:
            if line.strip():
                f = asyncio.run_coroutine_threadsafe(d.run(json.loads(line)), loop)
                tasks.add(f)  # type: ignore[arg-type]
        loop.call_soon_threadsafe(loop.stop)

    threading.Thread(target=read, daemon=True).start()
    loop.run_forever()
    if d.client is not None:
        loop.run_until_complete(d.client.close())
    loop.run_until_complete(d.client.core.close() if d.client is not None else asyncio.sleep(0))
    loop.close()


if __name__ == "__main__":
    main()
