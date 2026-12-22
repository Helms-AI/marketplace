import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { existsSync, mkdirSync, mkdtempSync, readdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { delimiter, join, resolve } from "node:path";
import test from "node:test";

const root = resolve(import.meta.dirname, "..");
const pluginManifest = ".claude-plugin/plugin.json";
const catalogFile = ".claude-plugin/marketplace.json";
const semver = /^\d+\.\d+\.\d+$/;

/** @typedef {{name: string, source: string}} Entry */
/** @typedef {{plugins: Entry[]}} Catalog */
/** @typedef {{name?: string, version: string}} VersionedManifest */

/** @param {string} file @returns {string} */
function read(file) {
  return readFileSync(file, "utf8");
}

/** @param {string} file @returns {VersionedManifest} */
function versioned(file) {
  /** @type {VersionedManifest} */
  const manifest = JSON.parse(read(file));
  assert.match(manifest.version, semver, file);
  return manifest;
}

test("every catalog plugin has one Claude version matching its source and sibling manifests", () => {
  /** @type {Catalog} */
  const catalog = JSON.parse(read(join(root, catalogFile)));
  const directories = readdirSync(join(root, "plugins"), { withFileTypes: true })
    .filter((entry) => entry.isDirectory()).map((entry) => entry.name);
  assert.deepEqual(catalog.plugins.map((entry) => entry.name).sort(), directories.sort());
  for (const entry of catalog.plugins) {
    assert.equal(entry.source, "./plugins/" + entry.name);
    assert.ok(!Object.hasOwn(entry, "version"), entry.name);
    const dir = join(root, entry.source);
    const manifest = versioned(join(dir, pluginManifest));
    assert.equal(manifest.name, entry.name);
    // Helms Design is maintained directly in this repository.
    if (entry.name !== "helms-design") {
      const marker = read(join(dir, ".vendored-from")).trim();
      assert.match(marker, /^v\d+\.\d+\.\d+ [0-9a-f]{7}$/, entry.name);
      assert.equal(marker.split(" ")[0], "v" + manifest.version, entry.name);
    }
    for (const other of [".codex-plugin/plugin.json", ".cursor-plugin/plugin.json", ".antigravity-plugin/plugin.json", "plugin.json"]) {
      const file = join(dir, other);
      if (existsSync(file)) assert.equal(versioned(file).version, manifest.version, file);
    }
  }
});

/**
 * @typedef {{src: string, market: string, dest: string, bin: string}} Fixture
 * @param {import("node:test").TestContext} t
 * @returns {Fixture}
 */
function fixture(t) {
  const dir = mkdtempSync(join(tmpdir(), "test-vendor-"));
  t.after(() => rmSync(dir, { recursive: true, force: true }));
  const src = join(dir, "source");
  const market = join(dir, "market");
  const dest = join(market, "plugins", "demo");
  const bin = join(dir, "bin");
  for (const folder of [src, market, dest]) mkdirSync(join(folder, ".claude-plugin"), { recursive: true });
  writeFileSync(join(market, catalogFile), JSON.stringify({
    metadata: { version: "5.0.0" },
    plugins: [{ name: "demo", source: "./plugins/demo", version: "1.0.0", category: "testing" }],
  }));
  writeFileSync(join(dest, pluginManifest), JSON.stringify({ name: "demo", version: "1.0.0" }));
  writeFileSync(join(dest, ".vendored-from"), "v1.0.0 1234567\n");
  writeFileSync(join(src, pluginManifest), JSON.stringify({ name: "demo", version: "1.0.1", description: "Demo" }));
  writeFileSync(join(src, "vendor.json"), JSON.stringify({ output: [".claude-plugin"], keepVersion: false }));
  mkdirSync(bin);
  // Capture exactly what the validator saw, without requiring Claude Code in unit tests.
  writeFileSync(join(bin, "claude"), [
    "#!/bin/sh",
    "set -eu",
    'test "$1 $2 $3" = "plugin validate --strict"',
    'cp "$4/.claude-plugin/plugin.json" validated.json',
    'cp "$4/.vendored-from" validated.marker',
    'test ! -e reject',
  ].join("\n"), { mode: 0o755 });
  return { src, market, dest, bin };
}

/**
 * @param {Fixture} files
 * @param {"vendor" | "plan"} command
 * @param {string} [version]
 * @returns {import("node:child_process").SpawnSyncReturns<string>}
 */
function invoke({ src, market, bin }, command, version = "1.0.1") {
  return spawnSync(process.execPath, [
    join(root, "scripts/vendor.mjs"), command, "--marketplace", market, "--source", src, "--sha", "a1234567890",
  ], {
    encoding: "utf8",
    env: { NODE_V8_COVERAGE: process.env.NODE_V8_COVERAGE, PATH: bin + delimiter + process.env.PATH, GITHUB_ACTIONS: "true", NAME: "demo", VERSION: version },
  });
}

test("a patch preserves the strictly validated copy, catalog metadata and same-version skip", (t) => {
  const files = fixture(t);
  const { market, src, dest } = files;
  assert.match(invoke(files, "plan").stdout, /action=vendor\ntype=fix/);
  const result = invoke(files, "vendor");
  assert.equal(result.status, 0, result.stderr);
  assert.equal(read(join(dest, pluginManifest)), read(join(src, pluginManifest)));
  assert.equal(read(join(dest, pluginManifest)), read(join(market, "validated.json")));
  assert.equal(read(join(dest, ".vendored-from")), "v1.0.1 a123456\n");
  assert.equal(read(join(dest, ".vendored-from")), read(join(market, "validated.marker")));
  assert.deepEqual(JSON.parse(read(join(market, catalogFile))), {
    metadata: { version: "5.0.0" },
    plugins: [{ name: "demo", source: "./plugins/demo", category: "testing", description: "Demo" }],
  });
  assert.match(invoke(files, "plan").stdout, /action=skip/);
});

test("plan drift, a changed build version or failed validation leave the previous package intact", (t) => {
  const files = fixture(t);
  const { market, src, dest } = files;
  const catalog = read(join(market, catalogFile));
  const previous = read(join(dest, pluginManifest));
  const assertUnchanged = () => {
    assert.equal(read(join(market, catalogFile)), catalog);
    assert.equal(read(join(dest, pluginManifest)), previous);
    assert.equal(read(join(dest, ".vendored-from")), "v1.0.0 1234567\n");
    assert.ok(!readdirSync(market).some((entry) => entry.startsWith(".vendor-")));
  };

  assert.match(invoke(files, "vendor", "1.0.2").stderr, /differs from the workflow plan/);
  assertUnchanged();
  writeFileSync(join(market, "reject"), "");
  assert.notEqual(invoke(files, "vendor").status, 0);
  assertUnchanged();
  writeFileSync(join(src, "vendor.json"), JSON.stringify({
    output: [".claude-plugin"], build: "cp changed.json .claude-plugin/plugin.json",
  }));
  writeFileSync(join(src, "changed.json"), JSON.stringify({ name: "demo", version: "2.0.0" }));
  assert.match(invoke(files, "vendor").stderr, /changed during build/);
  assertUnchanged();
});

test("vendor.yml defaults to GitHub-hosted Ubuntu and accepts another runner", () => {
  const workflow = readFileSync(new URL("../.github/workflows/vendor.yml", import.meta.url), "utf8");
  const input = /^ {6}runs-on:\n(?: {8}.*\n)+/m.exec(workflow)?.[0] ?? "";
  assert.match(input, /default: '"ubuntu-latest"'/);
  assert.match(workflow, /^ {4}runs-on: \$\{\{ fromJSON\(inputs\.runs-on\) \}\}$/m);
});
