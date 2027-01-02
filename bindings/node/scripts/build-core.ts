// Builds mimicry-core for the tests (bun run test runs it first) into .core/,
// as released but for this machine: bindings/build-core.sh --host. The tests
// use it through MIMICRY_CORE unless that is already set. Needs bash (on
// Windows, Git's: node.yml runs the tests from its shell).

import { execFileSync } from "node:child_process";
import { join } from "node:path";

execFileSync("bash", ["../build-core.sh", "--host", ".core"], {
  cwd: join(import.meta.dirname, ".."),
  stdio: "inherit",
});
