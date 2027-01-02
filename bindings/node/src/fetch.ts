// A fetch-compatible function backed by mimicry: same signature as global
// fetch, returns a WHATWG Response whose body streams as mimicry receives it.

import { Client, type Response as MimicryResponse, Transport } from "./client.ts";
import { Header, type HeaderInit } from "./header.ts";
import { encodeFormData } from "./multipart.ts";
import { Kind, type Body, type Options, type Request as MimicryRequest } from "./request.ts";

/** Extra, non-standard fields a mimicry fetch accepts in RequestInit. */
export interface MimicryFetchInit extends RequestInit {
  /** How the page makes the request; default Kind.Fetch (an API call). */
  kind?: Kind;
  /** The page making the request (Go's From). */
  page?: string | URL;
  /** This request's proxy URL; "" connects directly. */
  proxy?: string;
}

/** Defaults createFetch applies to every request. */
export interface FetchOptions {
  kind?: Kind;
  page?: string | URL;
  proxy?: string;
}

/** The fetch-compatible function: global fetch's signature, a mimicry Response. */
export type MimicryFetch = (input: string | URL | Request, init?: MimicryFetchInit) => Promise<Response>;

interface NormalizedBody {
  body: Body | null;
  /** Whether the body streams (so contentLength must come from the headers, unless length is set). */
  streamed: boolean;
  /** A streamed body's length, when known. */
  length?: number;
}

/**
 * The largest FormData body sent whole: half the core's 64 MiB bound on a
 * call, leaving the rest of the request room. A larger one streams.
 */
const maxInlineForm = 32 << 20;

function isAsyncIterable(value: unknown): value is AsyncIterable<Uint8Array> {
  return (
    value !== null &&
    typeof value === "object" &&
    Symbol.asyncIterator in value &&
    typeof (value as { [Symbol.asyncIterator]?: unknown })[Symbol.asyncIterator] === "function"
  );
}

function isBlob(value: unknown): value is Blob {
  return typeof Blob !== "undefined" && value instanceof Blob;
}

function isFormData(value: unknown): value is FormData {
  return typeof FormData !== "undefined" && value instanceof FormData;
}

/**
 * A request body as mimicry takes it, setting the headers fetch would set
 * (Content-Type for strings, URLSearchParams, FormData and Blobs). A
 * FormData is written as sender's profile's browser writes it, when the
 * profile measured it (decision 0077). Exported for the axios adapter.
 */
export async function normalizeBody(
  value: unknown,
  headers: Header,
  sender: Client | Transport,
  signal: AbortSignal | undefined,
): Promise<NormalizedBody> {
  if (value === undefined || value === null) {
    return { body: null, streamed: false };
  }

  if (typeof value === "string") {
    if (!headers.has("content-type")) {
      headers.set("Content-Type", "text/plain;charset=UTF-8");
    }

    return { body: value, streamed: false };
  }

  if (typeof URLSearchParams !== "undefined" && value instanceof URLSearchParams) {
    if (!headers.has("content-type")) {
      headers.set("Content-Type", "application/x-www-form-urlencoded;charset=UTF-8");
    }

    return { body: value.toString(), streamed: false };
  }

  if (isFormData(value)) {
    const encoded = await encodeFormData(sender, value, signal);
    if (encoded !== null) {
      headers.set("Content-Type", encoded.contentType);
      const body = encoded.body;
      if (body.length <= maxInlineForm) {
        // Whole, so that a 307 or 308 redirect sends it again.
        return { body, streamed: false };
      }

      const stream = new ReadableStream<Uint8Array>({
        start(controller) {
          controller.enqueue(body);
          controller.close();
        },
      });

      return { body: stream, streamed: true, length: body.length };
    }

    // A profile without the multipart capture, or an older core: let
    // WHATWG Request serialize the FormData and its boundary.
    const request = new Request("http://localhost/", {
      method: "POST",
      body: value,
      duplex: "half",
    });
    const contentType = request.headers.get("content-type");
    if (contentType !== null) {
      headers.set("Content-Type", contentType);
    }

    return { body: request.body, streamed: request.body !== null };
  }

  if (typeof ReadableStream !== "undefined" && value instanceof ReadableStream) {
    return { body: value as ReadableStream<Uint8Array>, streamed: true };
  }

  if (value instanceof Uint8Array || value instanceof ArrayBuffer) {
    return { body: value, streamed: false };
  }

  if (ArrayBuffer.isView(value)) {
    return {
      body: new Uint8Array(value.buffer, value.byteOffset, value.byteLength),
      streamed: false,
    };
  }

  if (isBlob(value)) {
    if (value.type !== "" && !headers.has("content-type")) {
      headers.set("Content-Type", value.type);
    }

    return { body: value, streamed: false };
  }

  if (isAsyncIterable(value)) {
    return { body: value, streamed: true };
  }

  throw new TypeError(`mimicry: unsupported request body type: ${Object.prototype.toString.call(value)}`);
}

type FetchHeaders = NonNullable<RequestInit["headers"]>;

function headerFrom(init: FetchHeaders | undefined): Header {
  const out = new Header();
  if (init === undefined) {
    return out;
  }

  const h = init instanceof Header ? init : new Header(init as HeaderInit);
  for (const [name, value] of h.pairs()) {
    if (name.toLowerCase() !== "host") {
      out.add(name, value);
    }
  }

  return out;
}

function contentLength(headers: Header): number | undefined {
  const raw = headers.get("content-length");
  if (raw === undefined) {
    return undefined;
  }

  const n = Number(raw);
  return Number.isInteger(n) && n >= 0 ? n : undefined;
}

function reasonPhrase(status: string): string {
  const i = status.indexOf(" ");
  return i === -1 ? "" : status.slice(i + 1);
}

function responseFrom(resp: MimicryResponse, requested: string): Response {
  const headers = new Headers();
  for (const [name, value] of resp.header.pairs()) {
    headers.append(name, value);
  }

  const noBody = resp.statusCode === 101 || resp.statusCode === 204 || resp.statusCode === 205 || resp.statusCode === 304;
  let body: ReadableStream<Uint8Array> | null = resp.body;
  if (noBody) {
    void resp.body.cancel();
    body = null;
  }

  const out = new Response(body, {
    status: resp.statusCode,
    statusText: reasonPhrase(resp.status),
    headers,
  });
  Object.defineProperty(out, "url", { value: resp.url, configurable: true, enumerable: true });
  Object.defineProperty(out, "redirected", { value: resp.url !== requested, configurable: true, enumerable: true });

  return out;
}

async function buildRequest(
  input: string | URL | Request,
  init: MimicryFetchInit | undefined,
  defaults: FetchOptions,
  sender: Client | Transport,
): Promise<MimicryRequest> {
  let url: string;
  let method: string;
  let headersInit: FetchHeaders | undefined;
  let bodyValue: unknown;
  let signal: AbortSignal | undefined;

  if (input instanceof Request) {
    const merged = new Request(input, init);
    url = merged.url;
    method = merged.method;
    headersInit = merged.headers;
    bodyValue = merged.body;
    signal = merged.signal;
  } else {
    url = typeof input === "string" ? input : input.href;
    method = init?.method ?? "GET";
    headersInit = init?.headers;
    bodyValue = init?.body;
    signal = init?.signal ?? undefined;
  }

  const headers = headerFrom(headersInit);
  const { body, streamed, length: bodyLength } = await normalizeBody(bodyValue, headers, sender, signal);
  const kind = init?.kind ?? defaults.kind ?? Kind.Fetch;
  const page = init?.page ?? defaults.page;
  const proxy = init?.proxy ?? defaults.proxy;

  const options: Options = { kind };
  if (page !== undefined) {
    options.page = page;
  }

  const req: MimicryRequest = {
    method,
    url,
    header: headers,
    body,
    options,
  };
  if (signal !== undefined) {
    req.signal = signal;
  }

  if (proxy !== undefined) {
    req.proxy = proxy;
  }

  if (streamed) {
    const length = bodyLength ?? contentLength(headers);
    if (length !== undefined) {
      req.contentLength = length;
    }
  }

  return req;
}

/**
 * A fetch-compatible function sending through a mimicry Client (redirects
 * followed, cookies kept) or Transport (one hop, redirects returned), as
 * global fetch's signature: `fetch(input, init)`. The init may also carry
 * mimicry's `kind` (default Kind.Fetch), `page` and `proxy`.
 */
export function createFetch(sender: Client | Transport, defaults: FetchOptions = {}): MimicryFetch {
  if (!(sender instanceof Client) && !(sender instanceof Transport)) {
    throw new TypeError("mimicry: createFetch takes a Client or Transport");
  }

  return async (input, init) => {
    const req = await buildRequest(input, init, defaults, sender);
    const resp = sender instanceof Client ? await sender.do(req) : await sender.roundTrip(req);
    return responseFrom(resp, String(req.url));
  };
}
