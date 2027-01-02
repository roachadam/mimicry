// An axios adapter backed by mimicry: optional peer dependency, loaded only
// when this subpath (`mimicry-http/axios`) is imported.

import { Readable } from "node:stream";

import axios, {
  AxiosError,
  CanceledError as AxiosCanceledError,
  type AxiosAdapter,
  type AxiosResponse,
  type GenericAbortSignal,
  type InternalAxiosRequestConfig,
} from "axios";

import { Client, type Response as MimicryResponse, Transport } from "./client.ts";
import { CanceledError as MimicryCanceledError, DeadlineError } from "./errors.ts";
import { normalizeBody } from "./fetch.ts";
import { Header } from "./header.ts";
import { Kind, type Options, type Request as MimicryRequest } from "./request.ts";

/** Defaults createAxiosAdapter applies to every request. */
export interface AxiosAdapterOptions {
  /** How the page makes the request; default Kind.Fetch (an API call). */
  kind?: Kind;
  /** The page making the request (Go's From). */
  page?: string | URL;
  /** This request's proxy URL; "" connects directly. */
  proxy?: string;
}

function headerFrom(config: InternalAxiosRequestConfig): Header {
  const out = new Header();
  const raw = config.headers.toJSON() as Record<string, string | string[] | undefined>;
  for (const [name, value] of Object.entries(raw)) {
    if (value === undefined || name.toLowerCase() === "host") {
      continue;
    }

    const values = Array.isArray(value) ? value : [value];
    if (name.toLowerCase() === "accept" && values.length === 1 && values[0] === "application/json, text/plain, */*") {
      continue;
    }

    for (const v of values) {
      out.add(name, v);
    }
  }

  return out;
}

function adjustContentType(config: InternalAxiosRequestConfig, headers: Header): void {
  const value = headers.get("content-type");
  if (value === undefined) {
    return;
  }

  // FormData needs the boundary normalizeBody generates; axios's urlencoded
  // default belongs to no bodyless request.
  const isForm = typeof FormData !== "undefined" && config.data instanceof FormData;
  if (isForm && (value === "application/x-www-form-urlencoded" || !value.includes("boundary="))) {
    headers.delete("content-type");
    return;
  }

  if ((config.data === undefined || config.data === null) && value === "application/x-www-form-urlencoded") {
    headers.delete("content-type");
  }
}

function toAbortSignal(signal: GenericAbortSignal | undefined): AbortSignal | undefined {
  if (signal === undefined || signal instanceof AbortSignal) {
    return signal;
  }

  const controller = new AbortController();
  if (signal.aborted) {
    controller.abort();
    return controller.signal;
  }

  const add = signal.addEventListener as ((type: string, listener: () => void) => void) | undefined;
  if (typeof add === "function") {
    add.call(signal, "abort", () => {
      controller.abort();
    });
  }

  return controller.signal;
}

function responseHeaders(resp: MimicryResponse): Record<string, string | string[]> {
  const out: Record<string, string | string[]> = {};
  for (const [name, value] of resp.header.pairs()) {
    const prev = out[name];
    if (prev === undefined) {
      out[name] = value;
    } else if (Array.isArray(prev)) {
      prev.push(value);
    } else {
      out[name] = [prev, value];
    }
  }

  return out;
}

function reasonPhrase(status: string): string {
  const i = status.indexOf(" ");
  return i === -1 ? "" : status.slice(i + 1);
}

function textOf(bytes: Uint8Array, encoding: string | undefined): string {
  if (encoding !== undefined && Buffer.isEncoding(encoding)) {
    return Buffer.from(bytes).toString(encoding);
  }

  return Buffer.from(bytes).toString("utf8");
}

async function bodyOf(
  config: InternalAxiosRequestConfig,
  resp: MimicryResponse,
): Promise<unknown> {
  const responseType = config.responseType;
  if (responseType === "stream") {
    return Readable.from(resp.body, { objectMode: false });
  }

  const bytes = await resp.bytes();
  const max = config.maxContentLength ?? -1;
  if (max >= 0 && bytes.length > max) {
    throw new AxiosError(
      `maxContentLength size of ${max} exceeded`,
      AxiosError.ERR_BAD_RESPONSE,
      config,
      resp,
    );
  }

  if (responseType === "arraybuffer") {
    return bytes.buffer.slice(bytes.byteOffset, bytes.byteOffset + bytes.byteLength);
  }

  if (responseType === "blob") {
    return new Blob([bytes], { type: resp.header.get("content-type") ?? "" });
  }

  return textOf(bytes, config.responseEncoding);
}

function settle(config: InternalAxiosRequestConfig, response: AxiosResponse): AxiosResponse {
  const validate = config.validateStatus;
  if (!response.status || !validate || validate(response.status)) {
    return response;
  }

  throw new AxiosError(
    `Request failed with status code ${response.status}`,
    response.status >= 400 && response.status < 500 ? AxiosError.ERR_BAD_REQUEST : AxiosError.ERR_BAD_RESPONSE,
    config,
    response.request,
    response,
  );
}

function adapterError(e: unknown, config: InternalAxiosRequestConfig): unknown {
  if (e instanceof AxiosError) {
    return e;
  }

  if (config.signal?.aborted) {
    return new AxiosCanceledError(undefined, config);
  }

  if (e instanceof MimicryCanceledError) {
    return new AxiosCanceledError(undefined, config);
  }

  if (e instanceof DeadlineError) {
    return AxiosError.from(e, AxiosError.ECONNABORTED, config, undefined, undefined);
  }

  if (e instanceof Error) {
    return AxiosError.from(e, AxiosError.ERR_NETWORK, config, undefined, undefined);
  }

  return e;
}

/**
 * An axios adapter sending through a mimicry Client (redirects followed,
 * cookies kept) or Transport (one hop, redirects returned). Use it as
 * `axios.create({ adapter: createAxiosAdapter(client) })`.
 */
export function createAxiosAdapter(sender: Client | Transport, options: AxiosAdapterOptions = {}): AxiosAdapter {
  if (!(sender instanceof Client) && !(sender instanceof Transport)) {
    throw new TypeError("mimicry: createAxiosAdapter takes a Client or Transport");
  }

  return async (config: InternalAxiosRequestConfig): Promise<AxiosResponse> => {
    try {
      const url = axios.getUri(config);
      const headers = headerFrom(config);
      adjustContentType(config, headers);
      const signal = toAbortSignal(config.signal);

      const { body, streamed, length } = await normalizeBody(config.data, headers, sender, signal);
      const kind = options.kind ?? Kind.Fetch;
      const reqOptions: Options = { kind };
      if (options.page !== undefined) {
        reqOptions.page = options.page;
      }

      const req: MimicryRequest = {
        method: (config.method ?? "get").toUpperCase(),
        url,
        header: headers,
        body,
        options: reqOptions,
      };
      if (signal !== undefined) {
        req.signal = signal;
      }

      if (options.proxy !== undefined) {
        req.proxy = options.proxy;
      }

      if (config.timeout !== undefined && config.timeout > 0) {
        req.timeout = config.timeout;
      }

      if (streamed) {
        const raw = headers.get("content-length");
        const n = length ?? (raw === undefined ? NaN : Number(raw));
        if (Number.isInteger(n) && n >= 0) {
          req.contentLength = n;
        }
      }

      const resp = sender instanceof Client ? await sender.do(req) : await sender.roundTrip(req);
      const response: AxiosResponse = {
        data: await bodyOf(config, resp),
        status: resp.statusCode,
        statusText: reasonPhrase(resp.status),
        headers: responseHeaders(resp),
        config,
        request: resp,
      };

      return settle(config, response);
    } catch (e) {
      throw adapterError(e, config);
    }
  };
}
