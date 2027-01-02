// FormData bodies as the profile's browser writes them: the core's
// EncodeMultipart (Go's mimicry.NewMultipartWriter, decision 0077).

import type { MessageInitShape } from "@bufbuild/protobuf";

import type { Client, Transport } from "./client.ts";
import { NotMeasuredError, ProtocolError, TooLargeError, errorFromPb } from "./errors.ts";
import type { MultipartPartSchema } from "./gen/mimicry/v1/mimicry_pb.js";

/** The protocol minor version that added EncodeMultipart. */
const encodeMultipartMinor = 2;

/** The core's bound on an EncodeMultipart body (64 MiB, TOO_LARGE past it). */
const maxMultipart = 64 << 20;

/** An encoded FormData body. */
export interface MultipartBody {
  /** "multipart/form-data; boundary=" and the browser's boundary. */
  contentType: string;
  body: Uint8Array;
}

/**
 * form's entries, in order, written as the browser of sender's profile
 * writes FormData. Null when the core cannot say: the profile never
 * measured it, an entry is one no capture measured (NOT_MEASURED), the
 * body is over the core's 64 MiB bound (TOO_LARGE, not asked when the
 * entries alone are), or the core predates the call. The caller then
 * sends the body as WHATWG Request serializes it.
 */
export async function encodeFormData(
  sender: Client | Transport,
  form: FormData,
  signal: AbortSignal | undefined,
): Promise<MultipartBody | null> {
  const core = sender.core;
  if (core.coreMinor < encodeMultipartMinor) {
    return null;
  }

  const parts: MessageInitShape<typeof MultipartPartSchema>[] = [];
  const files: Blob[] = [];
  let size = 0;
  for (const [name, value] of form) {
    if (typeof value === "string") {
      parts.push({ name, value: { case: "text", value } });
      size += Buffer.byteLength(value);
      continue;
    }

    // FormData names a Blob appended without a file name "blob".
    parts.push({
      name,
      value: { case: "file", value: { filename: value.name, contentType: value.type, size: BigInt(value.size) } },
    });
    files.push(value);
    size += value.size;
  }

  if (size > maxMultipart) {
    return null;
  }

  const k = await core.open({ case: "encodeMultipart", value: { browser: { case: "transport", value: sender.id }, parts } }, { signal, body: true });
  try {
    for (const f of files) {
      for await (const chunk of f.stream() as ReadableStream<Uint8Array>) {
        if (chunk.length > 0) {
          await k.write(chunk);
        }
      }
    }

    await k.closeWrite();

    const r = await k.reply();
    if (r.error !== undefined) {
      throw errorFromPb(r.error);
    }

    if (r.result.case !== "multipart") {
      throw new ProtocolError("mimicry: EncodeMultipart's reply has no multipart body");
    }

    const chunks: Uint8Array[] = [];
    for (let b = await k.read(); b !== null; b = await k.read()) {
      chunks.push(b);
    }

    return { contentType: r.result.value.contentType, body: Buffer.concat(chunks) };
  } catch (e) {
    if (e instanceof NotMeasuredError || e instanceof TooLargeError) {
      return null;
    }

    throw e;
  } finally {
    k.close();
  }
}
