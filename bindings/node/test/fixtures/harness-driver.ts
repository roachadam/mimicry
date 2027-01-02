// The harness's Node driver (internal/harness/e2e, TestNodeMatchesGo*):
// sends a page's requests and WebSocket messages through this SDK as the
// Go test asks, so the server's records can be compared with the Go
// client's. One JSON command per line on stdin, {"id", "op", "args"}; one
// answer per line on stdout, {"id", "result"} or {"id", "error"}. Commands
// run concurrently (a socket's reads wait while its writes go). The core
// is $MIMICRY_CORE, the one the test built. Bytes cross as base64 (Go's
// encoding of []byte in JSON).
//
// The schema is the harness's (internal/harness/e2e/sdk_test.go, sdkCommand
// and the types after it), shared with the Python SDK's driver
// (bindings/python/tests/e2e_driver.py); the interfaces below declare it.
//
//   op       args          result
//   "start"  StartArgs     null
//   "send"   SendArgs      null
//   "dial"   DialArgs      the socket's number
//   "write"  MessageArgs   null
//   "read"   MessageArgs   the message's data
//   "close"  MessageArgs   null

import { createInterface } from "node:readline";

import {
  type Client,
  MessageType,
  type Options,
  type Request,
  type WebSocket,
  exact,
  newClient,
  parseProfile,
  withOptions,
} from "../../src/index.ts";

interface Command {
  id: number;
  op: string;
  args: unknown;
}

/** The profile's JSON, rootCAs PEM. */
interface StartArgs {
  profile: string;
  rootCAs: string;
  dnsServer: string;
  proxy: string;
  browserProxyAuth: boolean;
}

/** A header name with its values; none removes a default, as in Go. */
interface HeaderArg {
  name: string;
  values: string[];
}

interface SendArgs {
  method: string;
  url: string;
  options: Options;
  header: HeaderArg[];
  headerOrder: string[];
  body: string;
  stream: boolean;
  exact: boolean;
}

interface DialArgs {
  url: string;
  page: string;
  protocols: string[];
  header: HeaderArg[];
}

interface MessageArgs {
  ws: number;
  binary: boolean;
  data: string | null;
}

const state: { client: Client | null } = { client: null };
const sockets = new Map<number, WebSocket>();

function reply(m: object): void {
  process.stdout.write(JSON.stringify(m) + "\n");
}

async function* chunks(b: Buffer): AsyncGenerator<Uint8Array> {
  for (let i = 0; i < b.length; i += 1000) {
    await Promise.resolve();
    yield b.subarray(i, i + 1000);
  }
}

function need(): Client {
  if (state.client === null) {
    throw new Error("no start");
  }

  return state.client;
}

async function run(c: Command): Promise<unknown> {
  switch (c.op) {
    case "start": {
      const a = c.args as StartArgs;
      const profile = await parseProfile(a.profile);
      state.client = await newClient({
        profile,
        rootCAs: a.rootCAs,
        dnsServer: a.dnsServer,
        proxy: a.proxy,
        browserProxyAuth: a.browserProxyAuth,
      });

      return null;
    }

    case "send": {
      const a = c.args as SendArgs;
      const body = Buffer.from(a.body, "base64");
      let req: Request = {
        method: a.method,
        url: a.url,
        header: Object.fromEntries(a.header.map((h) => [h.name, h.values])),
        headerOrder: a.headerOrder,
      };
      if (a.stream) {
        req.body = chunks(body);
      } else if (body.length > 0) {
        req.body = body;
      }

      req = withOptions(req, a.options);

      if (a.exact) {
        req = exact(req);
      }

      const r = await need().do(req);
      await r.bytes();

      return null;
    }

    case "dial": {
      const a = c.args as DialArgs;
      const ws = await need().dialWebSocket(a.url, {
        page: a.page,
        protocols: a.protocols,
        header: Object.fromEntries(a.header.map((h) => [h.name, h.values])),
      });
      sockets.set(c.id, ws);

      return c.id;
    }

    case "write": {
      const a = c.args as MessageArgs;
      await sockets.get(a.ws)?.writeMessage(a.binary ? MessageType.Binary : MessageType.Text, Buffer.from(a.data ?? "", "base64"));

      return null;
    }

    case "read": {
      const a = c.args as MessageArgs;
      const m = await sockets.get(a.ws)?.readMessage();

      return Buffer.from(m?.data ?? []).toString("base64");
    }

    case "close": {
      const a = c.args as MessageArgs;
      await sockets.get(a.ws)?.close(1000, "");

      return null;
    }
  }

  throw new Error(`unknown op ${c.op}`);
}

for await (const line of createInterface({ input: process.stdin })) {
  const c = JSON.parse(line) as Command;
  run(c).then(
    (result) => {
      reply({ id: c.id, result });
    },
    (e: unknown) => {
      reply({ id: c.id, error: e instanceof Error ? `${e.name}: ${e.message}` : String(e) });
    },
  );
}

await state.client?.close();
