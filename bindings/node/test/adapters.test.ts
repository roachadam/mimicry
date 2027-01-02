// The fetch and axios adapters against the local HTTP/1.1 + HTTP/2 server.

import assert from "node:assert/strict";
import { createHash } from "node:crypto";
import type http from "node:http";
import { Readable } from "node:stream";
import { setTimeout as sleep } from "node:timers/promises";
import { after, afterEach, before, describe, test } from "node:test";

import axios, { AxiosError, CanceledError } from "axios";

import { createAxiosAdapter } from "../src/axios.ts";
import {
  Kind,
  type Client,
  type Request as MimicryRequest,
  type Response as MimicryResponse,
  createFetch,
  newClient,
  newTransport,
  parseProfile,
  profileSpec,
} from "../src/index.ts";
import { type TestServer, caPEM, profile, startServer } from "./helpers.ts";

let server: TestServer;

before(async () => {
  server = await startServer((req, res) => {
    const out = res as http.ServerResponse;
    const chunks: Buffer[] = [];
    req.on("data", (chunk: Buffer) => {
      chunks.push(chunk);
    });
    req.on("end", () => {
      const body = Buffer.concat(chunks);
      const url = new URL(req.url ?? "/", "http://x");
      const path = url.pathname;
      if (path === "/hang") {
        return;
      }

      if (path.startsWith("/bytes/")) {
        const n = Number(path.slice("/bytes/".length));
        const chunk = Buffer.alloc(64 * 1024, 0x5a);
        out.statusCode = 200;
        out.setHeader("content-type", "application/octet-stream");
        out.setHeader("content-length", String(n));
        let left = n;
        const write = (): void => {
          while (left > 0) {
            const k = Math.min(left, chunk.length);
            left -= k;
            if (!out.write(chunk.subarray(0, k))) {
              out.once("drain", write);
              return;
            }
          }
          out.end();
        };
        write();
        return;
      }

      if (path === "/redirect") {
        out.statusCode = 302;
        out.setHeader("location", "/echo");
        out.end();
        return;
      }

      if (path === "/cookies") {
        out.setHeader("set-cookie", ["a=1; Path=/; Max-Age=3600; Secure", "b=2; Path=/"]);
        out.statusCode = 200;
        out.setHeader("content-type", "text/plain");
        out.end("ok");
        return;
      }

      if (path === "/status/404") {
        out.statusCode = 404;
        out.setHeader("content-type", "application/json");
        out.end(JSON.stringify({ missing: true }));
        return;
      }

      out.statusCode = 200;
      out.setHeader("content-type", "application/json");
      out.end(
        JSON.stringify({
          path,
          target: `${url.pathname}${url.search}`,
          method: req.method,
          headers: req.headers,
          raw: req.rawHeaders,
          bodyLength: body.length,
          bodySha256: createHash("sha256").update(body).digest("hex"),
          ...(path === "/form" ? { body: body.toString("latin1") } : {}),
        }),
      );
    });
  });
});

after(async () => {
  await server.close();
});

const opened: { close(): Promise<void> }[] = [];
afterEach(async () => {
  for (const o of opened.splice(0).reverse()) {
    await o.close().catch(() => undefined);
  }
});

async function client(): Promise<Client> {
  const c = await newClient({ profile, rootCAs: caPEM });
  opened.push(c);
  return c;
}

interface Echo {
  path: string;
  target: string;
  method: string;
  headers: Record<string, string>;
  raw: string[];
  bodyLength: number;
  bodySha256: string;
  /** The body itself, for /form. */
  body?: string;
}

async function echo(res: Response | { data: unknown }): Promise<Echo> {
  if (res instanceof Response) {
    assert.equal(res.status, 200);
    return (await res.json()) as Echo;
  }

  return res.data as Echo;
}

async function sumStream(stream: ReadableStream<Uint8Array> | null): Promise<number> {
  assert.ok(stream !== null);
  let n = 0;
  for await (const chunk of stream) {
    n += chunk.length;
  }

  return n;
}

// The form the multipart tests send: a name with '"' (written %22), a
// text value with a lone LF (written CRLF), a Blob (file name "blob") and
// a File without a type (application/octet-stream).
function form(): FormData {
  const f = new FormData();
  f.append('a"b', "x\ny");
  f.append("f", new Blob(["hi"], { type: "text/plain" }));
  f.append("g", new File(["yo"], "y.txt"));
  return f;
}

/** The profiles' multipart Content-Types: the browser's boundary, or undici's for a profile without the capture. */
const webkitBoundary = /^multipart\/form-data; boundary=(----WebKitFormBoundary[0-9A-Za-z]{16})$/;
const geckoBoundary = /^multipart\/form-data; boundary=(----geckoformboundary[0-9a-f]{1,16}[0-9a-f]{1,16})$/;
const undiciBoundary = /^multipart\/form-data; boundary=----formdata-undici-\d+$/;

// checkForm asserts got is form() as every browser writes it, with the
// boundary contentType matches and its Content-Length.
function checkForm(got: Echo, contentType: RegExp): void {
  const m = contentType.exec(got.headers["content-type"] ?? "");
  assert.ok(m !== null, `content-type ${got.headers["content-type"]}`);
  const b = m[1] ?? "";
  assert.equal(
    got.body,
    `--${b}\r\nContent-Disposition: form-data; name="a%22b"\r\n\r\nx\r\ny\r\n` +
      `--${b}\r\nContent-Disposition: form-data; name="f"; filename="blob"\r\nContent-Type: text/plain\r\n\r\nhi\r\n` +
      `--${b}\r\nContent-Disposition: form-data; name="g"; filename="y.txt"\r\nContent-Type: application/octet-stream\r\n\r\nyo\r\n` +
      `--${b}--\r\n`,
  );
  assert.equal(got.headers["content-length"], String(got.bodyLength));
}

async function clientOf(name: string): Promise<Client> {
  const c = await newClient({ profile: name, rootCAs: caPEM });
  opened.push(c);
  return c;
}

describe("fetch adapter", () => {
  test("same signature as fetch, browser headers, whole body", async () => {
    const c = await client();
    const f = createFetch(c);
    const res = await f(`${server.tls}/echo`, {
      method: "POST",
      headers: { "x-test": "1" },
      body: "hello",
    });
    assert.ok(res instanceof Response);
    assert.equal(res.status, 200);
    assert.equal(res.url, `${server.tls}/echo`);
    const got = await echo(res);
    assert.match(got.headers["user-agent"] ?? "", /^Mozilla\/5\.0/);
    assert.equal(got.headers["x-test"], "1");
    assert.equal(got.headers["sec-fetch-dest"], "empty");
    assert.equal(got.headers["content-type"], "text/plain;charset=UTF-8");
    assert.equal(got.bodyLength, 5);
    assert.equal(got.bodySha256, createHash("sha256").update("hello").digest("hex"));
  });

  test("page loads through kind", async () => {
    const c = await client();
    const f = createFetch(c, { kind: Kind.Navigate });
    const got = await echo(await f(`${server.tls}/echo`));
    assert.equal(got.headers["sec-fetch-mode"], "navigate");
    assert.equal(got.headers["sec-fetch-dest"], "document");

    const f2 = createFetch(c);
    const got2 = await echo(await f2(`${server.tls}/echo`, { kind: Kind.Fetch }));
    assert.equal(got2.headers["sec-fetch-dest"], "empty");
  });

  test("streams request bodies", async () => {
    const c = await client();
    const f = createFetch(c);
    const body = Buffer.concat([Buffer.alloc(50_000, 1), Buffer.alloc(50_000, 2)]);
    const stream = new ReadableStream<Uint8Array>({
      start(controller) {
        controller.enqueue(body.subarray(0, 50_000));
        controller.enqueue(body.subarray(50_000));
        controller.close();
      },
    });
    const got = await echo(await f(`${server.tls}/echo`, { method: "PUT", body: stream, duplex: "half" }));
    assert.equal(got.bodyLength, body.length);
    assert.equal(got.bodySha256, createHash("sha256").update(body).digest("hex"));

    async function* chunks(): AsyncGenerator<Uint8Array> {
      await Promise.resolve();
      yield body.subarray(0, 1000);
      yield body.subarray(1000);
    }

    const got2 = await echo(await f(`${server.tls}/echo`, { method: "PUT", body: chunks() }));
    assert.equal(got2.bodyLength, body.length);
  });

  test("streams responses and errors", async () => {
    const c = await client();
    const f = createFetch(c);
    const res = await f(`${server.tls}/bytes/200000`);
    assert.equal(await sumStream(res.body), 200_000);

    await assert.rejects(f(`${server.tls}/hang`, { signal: AbortSignal.timeout(200) }));
  });

  test("redirects and cookies follow the client, not the transport", async () => {
    const c = await client();
    const f = createFetch(c);
    const cookies = await f(`${server.tls}/cookies`);
    assert.equal(cookies.headers.getSetCookie().length, 2);
    const got = await echo(await f(`${server.tls}/echo`));
    assert.match(got.headers["cookie"] ?? "", /a=1/);
    assert.match(got.headers["cookie"] ?? "", /b=2/);

    const redirected = await f(`${server.tls}/redirect`);
    assert.equal(redirected.status, 200);
    assert.equal(redirected.url, `${server.tls}/echo`);
    assert.equal(redirected.redirected, true);

    const t = await newTransport({ profile, rootCAs: caPEM });
    opened.push(t);
    const manual = await createFetch(t)(`${server.tls}/redirect`);
    assert.equal(manual.status, 302);
    assert.equal(manual.headers.get("location"), "/echo");
    assert.equal(manual.redirected, false);
    await manual.body?.cancel();
  });

  test("FormData and Request inputs", async () => {
    const c = await client();
    const f = createFetch(c);
    checkForm(await echo(await f(`${server.tls}/form`, { method: "POST", body: form() })), webkitBoundary);

    const firefox = createFetch(await clientOf("firefox-162-macos"));
    checkForm(await echo(await firefox(`${server.tls}/form`, { method: "POST", body: form() })), geckoBoundary);

    // A profile without the multipart capture: undici's body, as before.
    const deprecated = createFetch(await clientOf("chrome-156-macos"));
    const old = await echo(await deprecated(`${server.tls}/form`, { method: "POST", body: form() }));
    assert.match(old.headers["content-type"] ?? "", undiciBoundary);
    assert.ok(old.bodyLength > 0);

    // A core older than protocol 1.2 lacks EncodeMultipart: undici's body too.
    const minor = c.core.coreMinor;
    c.core.coreMinor = 1;
    try {
      const older = await echo(await f(`${server.tls}/form`, { method: "POST", body: form() }));
      assert.match(older.headers["content-type"] ?? "", undiciBoundary);
    } finally {
      c.core.coreMinor = minor;
    }

    // A parsed profile closed after making the client: the client's own
    // profile still writes the body.
    const parsed = await parseProfile(await profileSpec("chrome-159-macos"));
    const ofParsed = await newClient({ profile: parsed, rootCAs: caPEM });
    opened.push(ofParsed);
    await parsed.close();
    checkForm(await echo(await createFetch(ofParsed)(`${server.tls}/form`, { method: "POST", body: form() })), webkitBoundary);

    const request = new Request(`${server.tls}/echo`, { method: "POST", body: "from-request" });
    const got2 = await echo(await f(request));
    assert.equal(got2.method, "POST");
    assert.equal(got2.bodyLength, 12);
  });

  // A FormData past the core's 64 MiB bound keeps undici's body: one whose
  // entries alone pass it is not sent to the core, and one whose encoding
  // passes it the core refuses (TOO_LARGE).
  test("FormData over 64 MiB", async () => {
    const f = createFetch(await client());
    for (const size of [(64 << 20) + 1, 64 << 20]) {
      const body = new FormData();
      body.append("f", new Blob([new Uint8Array(size)]));
      const got = await echo(await f(`${server.tls}/echo`, { method: "POST", body }));
      assert.match(got.headers["content-type"] ?? "", undiciBoundary, `size ${size}`);
      assert.ok(got.bodyLength > size);
    }
  });
});

describe("axios adapter", () => {
  test("GET, JSON POST, params and browser headers", async () => {
    const c = await client();
    const instance = axios.create({ adapter: createAxiosAdapter(c), baseURL: server.tls });
    const res = await instance.get<Echo>("/echo", { params: { q: "x", n: [1, 2] } });
    assert.equal(res.status, 200);
    assert.match(res.data.headers["user-agent"] ?? "", /^Mozilla\/5\.0/);
    assert.equal(res.data.headers["sec-fetch-dest"], "empty");
    assert.equal(res.data.target, "/echo?q=x&n%5B%5D=1&n%5B%5D=2");

    const posted = await instance.post<Echo>("/echo", { hello: "world" });
    assert.equal(posted.data.headers["content-type"], "application/json");
    assert.equal(posted.data.bodySha256, createHash("sha256").update('{"hello":"world"}').digest("hex"));
  });

  test("page kind, streamed bodies and response types", async () => {
    const c = await client();
    const navigate = axios.create({ adapter: createAxiosAdapter(c, { kind: Kind.Navigate }), baseURL: server.tls });
    const got = await echo(await navigate.get("/echo"));
    assert.equal(got.headers["sec-fetch-mode"], "navigate");
    assert.equal(got.headers["sec-fetch-dest"], "document");

    const instance = axios.create({ adapter: createAxiosAdapter(c), baseURL: server.tls });
    const body = Buffer.concat([Buffer.from("ab"), Buffer.from("cd")]);
    const uploaded = await instance.post<Echo>("/echo", Readable.from([body.subarray(0, 2), body.subarray(2)]), {
      headers: { "content-type": "application/octet-stream" },
    });
    assert.equal(uploaded.data.bodyLength, 4);
    assert.equal(uploaded.data.bodySha256, createHash("sha256").update(body).digest("hex"));

    const buffered = await instance.get<ArrayBuffer>("/bytes/1000", { responseType: "arraybuffer" });
    assert.ok(buffered.data instanceof ArrayBuffer);
    assert.equal(buffered.data.byteLength, 1000);

    const streamed = await instance.get<Readable>("/bytes/100000", { responseType: "stream" });
    assert.ok(streamed.data instanceof Readable);
    let n = 0;
    for await (const chunk of streamed.data as AsyncIterable<Buffer>) {
      n += chunk.length;
    }

    assert.equal(n, 100_000);
  });

  test("status validation and timeout", async () => {
    const c = await client();
    const instance = axios.create({ adapter: createAxiosAdapter(c), baseURL: server.tls });
    await assert.rejects(
      instance.get("/status/404"),
      (e: unknown) => e instanceof AxiosError && e.response?.status === 404 && e.code === AxiosError.ERR_BAD_REQUEST,
    );

    const slow = axios.create({ adapter: createAxiosAdapter(c), baseURL: server.tls, timeout: 200 });
    await assert.rejects(
      slow.get("/hang"),
      (e: unknown) => e instanceof AxiosError && e.code === AxiosError.ECONNABORTED,
    );
  });

  test("timeout is mimicry's whole-call timeout as is", async () => {
    // axios's timeout bounds the whole request, as mimicry's does; 0 is none.
    const t = await newTransport({ profile, rootCAs: caPEM });
    opened.push(t);
    const seen: (number | undefined)[] = [];
    t.roundTrip = (req: MimicryRequest): Promise<MimicryResponse> => {
      seen.push(req.timeout);
      return Promise.reject(new Error("not sent"));
    };
    const instance = axios.create({ adapter: createAxiosAdapter(t), baseURL: server.tls });
    for (const config of [{ timeout: 1500 }, { timeout: 0 }, {}]) {
      await assert.rejects(instance.get("/echo", config), AxiosError);
    }

    assert.deepEqual(seen, [1500, undefined, undefined]);
  });

  test("cancellation and cookies", async () => {
    const c = await client();
    const instance = axios.create({ adapter: createAxiosAdapter(c), baseURL: server.tls });
    await instance.get("/cookies");
    const got = await echo(await instance.get("/echo"));
    assert.match(got.headers["cookie"] ?? "", /a=1/);
    assert.match(got.headers["cookie"] ?? "", /b=2/);

    const controller = new AbortController();
    const p = instance.get("/hang", { signal: controller.signal });
    await sleep(100);
    controller.abort();
    await assert.rejects(p, (e: unknown) => e instanceof CanceledError || (e instanceof AxiosError && e.code === AxiosError.ERR_CANCELED));
  });

  test("FormData bodies", async () => {
    const instance = axios.create({ adapter: createAxiosAdapter(await client()), baseURL: server.tls });
    checkForm(await echo(await instance.post("/form", form())), webkitBoundary);

    const firefox = axios.create({ adapter: createAxiosAdapter(await clientOf("firefox-162-macos")), baseURL: server.tls });
    checkForm(await echo(await firefox.post("/form", form())), geckoBoundary);

    const deprecated = axios.create({ adapter: createAxiosAdapter(await clientOf("chrome-156-macos")), baseURL: server.tls });
    const old = await echo(await deprecated.post("/form", form(), { headers: { "content-type": "multipart/form-data" } }));
    assert.match(old.headers["content-type"] ?? "", undiciBoundary);
  });
});
