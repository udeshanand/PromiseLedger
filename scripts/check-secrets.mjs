import { readFile } from "node:fs/promises";
import { execFileSync } from "node:child_process";
import path from "node:path";
import { fileURLToPath } from "node:url";

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");
const patterns = [
  { name: "OpenAI-style API key", regex: /\bsk-(?:proj-)?[A-Za-z0-9_-]{24,}\b/ },
  { name: "Google API key", regex: /\bAIza[0-9A-Za-z_-]{30,}\b/ },
  { name: "Supabase secret key", regex: /\bsb_secret_[A-Za-z0-9_-]{20,}\b/ },
  { name: "private environment file", regex: null },
];
const failures = [];

const tracked = execFileSync("git", ["ls-files", "-z"], { cwd: root }).toString("utf8").split("\0").filter(Boolean);
const untracked = execFileSync("git", ["ls-files", "--others", "--exclude-standard", "-z"], { cwd: root }).toString("utf8").split("\0").filter(Boolean);
const files = [...new Set([...tracked, ...untracked])];

for (const rel of files) {
  const normalized = rel.replaceAll("\\", "/");
  if (/^(?:\.env|.*\/\.env)(?:\..*)?$/.test(normalized) && !/(?:^|\/)\.env\.example$/.test(normalized)) {
    failures.push(`${normalized}: private environment file is tracked`);
    continue;
  }
  const content = await readFile(path.join(root, rel), "utf8").catch(() => "");
  if (/[\x00-\x08\x0b\x0c\x0e-\x1f]/.test(content)) continue;
  for (const pattern of patterns.filter((item) => item.regex)) {
    if (pattern.regex.test(content)) failures.push(`${normalized}: possible ${pattern.name}`);
  }
}

if (failures.length) {
  process.stderr.write(`${failures.join("\n")}\n`);
  process.exitCode = 1;
} else {
  process.stdout.write("Secret scan passed for repository files.\n");
}
