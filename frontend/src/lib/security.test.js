import assert from "node:assert/strict";
import { readdirSync, readFileSync } from "node:fs";
import { join } from "node:path";
import test from "node:test";
import { fileURLToPath } from "node:url";

function sourceFiles(dir) {
  return readdirSync(dir, { withFileTypes: true }).flatMap((entry) => {
    const p = join(dir, entry.name);
    if (entry.isDirectory()) return sourceFiles(p);
    return /\.(?:js|svelte)$/.test(entry.name) ? [p] : [];
  });
}

test("frontend source avoids unsafe HTML injection and persistent browser tokens", () => {
  const forbidden = [
    "{@" + "html",
    "inner" + "HTML",
    "outer" + "HTML",
    "insertAdjacent" + "HTML",
    "local" + "Storage",
  ];
  for (const file of sourceFiles(
    fileURLToPath(new URL("../", import.meta.url)),
  )) {
    const src = readFileSync(file, "utf8");
    for (const bad of forbidden) {
      assert.equal(src.includes(bad), false, `${file} contains ${bad}`);
    }
  }
});
