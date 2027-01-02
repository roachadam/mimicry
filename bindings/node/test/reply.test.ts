// Replies whose result is not the one the call expects: each accessor must
// raise ProtocolError rather than hand back an empty value.

import assert from "node:assert/strict";
import { test } from "node:test";

import type { Core } from "../src/core.ts";
import { ClientHintStore, Jar, ProtocolError } from "../src/index.ts";

// A core that answers every call with a reply carrying no result.
function emptyCore(): Core {
  return { jars: new Map(), free: () => Promise.resolve(), call: () => Promise.resolve({ result: { case: undefined } }) } as unknown as Core;
}

test("a reply without the expected result is a ProtocolError", async () => {
  const jar = new Jar(emptyCore(), 1n);
  const store = new ClientHintStore(emptyCore(), 2n);
  await assert.rejects(jar.all(), ProtocolError);
  await assert.rejects(jar.clearExpired(), ProtocolError);
  await assert.rejects(jar.string("a"), ProtocolError);
  await assert.rejects(store.clientHints("https://example.com"), ProtocolError);
});
