import { spawnSync } from "node:child_process";
import { mkdtemp, readFile, readdir, rm, stat, writeFile } from "node:fs/promises";
import os from "node:os";
import path from "node:path";
import { fileURLToPath } from "node:url";

const here = path.dirname(fileURLToPath(import.meta.url));
const root = path.resolve(here, "../..");
const docsDir = path.join(root, "docs");
const cli = path.join(here, "node_modules", ".bin", process.platform === "win32" ? "mmdc.cmd" : "mmdc");
const files = (await readdir(docsDir, { withFileTypes: true }))
  .filter((entry) => entry.isFile() && entry.name.toLowerCase().endsWith(".md"))
  .map((entry) => entry.name)
  .sort();
const staging = await mkdtemp(path.join(os.tmpdir(), "promiseledger-mermaid-"));
let checked = 0;
let failed = 0;

try {
  for (const file of files) {
    const sourcePath = path.join(docsDir, file);
    const source = await readFile(sourcePath, "utf8");
    const blocks = [...source.matchAll(/```mermaid\s*\r?\n([\s\S]*?)```/g)];
    for (let index = 0; index < blocks.length; index++) {
      checked++;
      const input = path.join(staging, `diagram-${checked}.mmd`);
      const output = path.join(staging, `diagram-${checked}.svg`);
      await writeFile(input, blocks[index][1], "utf8");
      const result = spawnSync(cli, ["-i", input, "-o", output], {
        cwd: root,
        encoding: "utf8",
        shell: process.platform === "win32",
        timeout: 60_000,
      });
      if (result.error || result.status !== 0) {
        failed++;
        process.stderr.write(`FAIL ${path.relative(root, sourcePath)}#${index + 1}\n${result.stderr || result.error?.message || "Mermaid CLI returned a nonzero status"}\n`);
        continue;
      }
      const rendered = await stat(output).catch(() => null);
      if (!rendered || rendered.size === 0) {
        failed++;
        process.stderr.write(`FAIL ${path.relative(root, sourcePath)}#${index + 1}: renderer produced no SVG\n`);
        continue;
      }
      process.stdout.write(`VALID + RENDERED ${path.relative(root, sourcePath)}#${index + 1}\n`);
    }
  }
  process.stdout.write(`Mermaid diagrams: ${checked}; rendered successfully: ${checked - failed}; failed: ${failed}\n`);
  if (checked === 0 || failed > 0) process.exitCode = 1;
} finally {
  const resolved = path.resolve(staging);
  if (path.dirname(resolved) !== path.resolve(os.tmpdir()) || !path.basename(resolved).startsWith("promiseledger-mermaid-")) {
    throw new Error("refusing to clean an unexpected Mermaid staging path");
  }
  await rm(resolved, { recursive: true, force: true });
}
