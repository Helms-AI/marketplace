#!/usr/bin/env node
// Vendors one built plugin from a source repo into a checkout of this
// marketplace, following the marketplace's rules (see README, "Vendoring"):
//
//   - the plugin's own vendor.json says how to build and test it and which
//     paths ship; build output is made in the source repo's CI and lands only
//     here, never committed in the source repo;
//   - plugin.json keeps the source version. Each payload change needs a new
//     version so Claude Code refreshes the installed plugin;
//   - plugins/<name>/.vendored-from records "v<version> <commit>", the source
//     release and commit, and is how a later run knows what is already here;
//   - marketplace.json gets the plugin's entry; metadata.version is never
//     touched here, because scripts/bump.mjs owns releases.
//
//   node scripts/vendor.mjs plan   --source <plugin dir> --marketplace <dir>
//       Prints key=value lines (name, version, action=vendor|skip, type=feat|fix)
//       for $GITHUB_OUTPUT. action is skip when .vendored-from already names
//       this version.
//   node scripts/vendor.mjs vendor --source <plugin dir> --marketplace <dir> --sha <commit> [--skip-build]
//       Builds and tests the plugin, copies its vendor.json output, writes
//       .vendored-from, strict-validates the final copy and upserts
//       its marketplace.json entry.
//
// The source plugin's version comes from its .claude-plugin/plugin.json.

import { cpSync, existsSync, mkdirSync, mkdtempSync, readFileSync, renameSync, rmSync, writeFileSync } from "node:fs";
import { execFileSync } from "node:child_process";
import { join, resolve } from "node:path";
import { parseArgs } from "node:util";

/**
 * @typedef {{name: string, version: string, description?: string}} PluginManifest
 * @typedef {{enabled?: boolean, build?: string, test?: string, output: string[]}} VendorSpec
 * @typedef {{manifest: PluginManifest, spec: VendorSpec}} PluginSource
 * @typedef {{name: string, version?: string}} CatalogEntry
 * @typedef {{plugins: CatalogEntry[]}} Catalog
 */

/** @param {string} msg @returns {never} */
function fail(msg) {
  throw new Error(`vendor: ${msg}`);
}

/** @param {string} dir @returns {PluginManifest} */
function readManifest(dir) {
  const file = join(dir, ".claude-plugin", "plugin.json");
  /** @type {PluginManifest} */
  const manifest = JSON.parse(readFileSync(file, "utf8"));
  if (typeof manifest?.name !== "string" || !/^[a-z0-9][a-z0-9_-]*$/.test(manifest.name))
    fail(`${file} needs a plugin name`);
  if (typeof manifest.version !== "string" || !/^\d+\.\d+\.\d+$/.test(manifest.version))
    fail(`${file} needs a version like 1.2.3`);
  if (manifest.description !== undefined && typeof manifest.description !== "string")
    fail(`${file} description must be text`);
  return manifest;
}

/** @param {string} dir @returns {PluginSource} */
function source(dir) {
  const specFile = join(dir, "vendor.json");
  const manifest = readManifest(dir);
  /** @type {VendorSpec} */
  const spec = JSON.parse(readFileSync(specFile, "utf8"));
  if (!Array.isArray(spec?.output) || !spec.output.length) fail(`${specFile} needs an "output" list`);
  if (spec.enabled !== undefined && typeof spec.enabled !== "boolean") fail("enabled must be a boolean");
  if (spec.enabled === false) fail(`${specFile} has "enabled": false`);
  for (const command of [spec.build, spec.test]) {
    if (command !== undefined && typeof command !== "string") fail("build and test must be strings");
  }
  for (const p of spec.output) {
    if (typeof p !== "string" || !p) fail("output paths must be nonempty strings");
    if (p.startsWith("/") || p.split("/").includes("..")) fail(`output path "${p}" must stay inside the plugin`);
    if (p === "bin" || p.startsWith("bin/")) fail(`output path "${p}": claude.ai refuses plugins with a bin/ folder`);
  }
  return { manifest, spec };
}

/** @param {string} market @param {string} name @returns {string | null} */
function vendoredVersion(market, name) {
  const f = join(market, "plugins", name, ".vendored-from");
  if (!existsSync(f)) return null;
  const tag = readFileSync(f, "utf8").trim().split(/\s+/)[0] ?? "";
  const m = /^v?(\d+\.\d+\.\d+)/.exec(tag);
  return m?.[1] ?? null;
}

/** @param {string | null} previous @param {string} version @returns {"feat" | "fix"} */
function commitType(previous, version) {
  if (!previous) return "feat";
  return previous.split(".").slice(0, 2).join(".") === version.split(".").slice(0, 2).join(".") ? "fix" : "feat";
}

/** @param {string} srcDir @param {string} market @returns {void} */
function plan(srcDir, market) {
  const { manifest } = source(srcDir);
  const previous = vendoredVersion(market, manifest.name);
  const action = previous === manifest.version ? "skip" : "vendor";
  console.log(`name=${manifest.name}`);
  console.log(`version=${manifest.version}`);
  console.log(`previous=${previous ?? ""}`);
  console.log(`action=${action}`);
  console.log(`type=${commitType(previous, manifest.version)}`);
}

/** @param {string} cmd @param {string[]} argv @param {string} cwd @returns {void} */
function run(cmd, argv, cwd) {
  execFileSync(cmd, argv, { cwd, stdio: "inherit" });
}

/** @param {PluginSource} plugin @param {string} srcDir @param {string} staged @param {string} sha @returns {void} */
function copyPlugin({ manifest, spec }, srcDir, staged, sha) {
  if (!spec.output.includes(".claude-plugin")) fail("output must include .claude-plugin");
  for (const p of spec.output) {
    const from = join(srcDir, p);
    if (!existsSync(from)) {
      console.log(`vendor: skip ${p} (not present)`);
      continue;
    }
    cpSync(from, join(staged, p), { recursive: true, filter: (f) => !f.endsWith(".gitkeep") });
  }

  const shipped = readManifest(staged);
  if (shipped.name !== manifest.name || shipped.version !== manifest.version)
    fail("copied plugin identity or version changed during build");
  writeFileSync(join(staged, ".vendored-from"), `v${manifest.version} ${sha.slice(0, 7)}\n`);
}

/** @param {string} market @param {PluginManifest} manifest @returns {Catalog} */
function updateCatalog(market, manifest) {
  /** @type {Catalog} */
  const mp = JSON.parse(readFileSync(join(market, ".claude-plugin", "marketplace.json"), "utf8"));
  mp.plugins ??= [];
  if (!Array.isArray(mp.plugins) || mp.plugins.some((entry) => typeof entry?.name !== "string"))
    fail("invalid marketplace plugin list");
  const { name } = manifest;
  const entry = { name, source: `./plugins/${name}`, description: manifest.description ?? "" };
  const previous = mp.plugins.find((plugin) => plugin.name === name);
  if (previous) {
    Object.assign(previous, entry);
    delete previous.version;
  } else mp.plugins.push(entry);
  return mp;
}

/** @param {string} srcDir @param {string} market @param {string} sha @param {boolean} skipBuild @returns {void} */
function vendor(srcDir, market, sha, skipBuild) {
  const plugin = source(srcDir);
  const { manifest, spec } = plugin;
  const { name, version } = manifest;
  // The reusable workflow passes plan outputs through the environment, including
  // for callers pinned to an older revision. Prebuild runs between the two steps.
  const { GITHUB_ACTIONS, NAME, VERSION } = process.env;
  if (GITHUB_ACTIONS === "true" && ((NAME && NAME !== name) || (VERSION && VERSION !== version)))
    fail("source plugin identity or version differs from the workflow plan");
  if (!skipBuild) {
    if (spec.build) run("sh", ["-c", spec.build], srcDir);
    if (spec.test) run("sh", ["-c", spec.test], srcDir);
  }

  const mp = updateCatalog(market, manifest);
  const temp = mkdtempSync(join(market, ".vendor-"));
  try {
    const staged = join(temp, name);
    copyPlugin(plugin, srcDir, staged, sha);
    run("claude", ["plugin", "validate", "--strict", staged], market);

    const destDir = join(market, "plugins", name);
    mkdirSync(join(market, "plugins"), { recursive: true });
    rmSync(destDir, { recursive: true, force: true });
    renameSync(staged, destDir);
    writeFileSync(join(market, ".claude-plugin", "marketplace.json"), JSON.stringify(mp, null, 2) + "\n");
  } finally {
    rmSync(temp, { recursive: true, force: true });
  }
  console.log(`vendor: ${name} ${version} -> plugins/${name}`);
}

const { positionals: [cmd], values: a } = parseArgs({
  allowPositionals: true,
  options: {
    source: { type: "string" },
    marketplace: { type: "string" },
    sha: { type: "string" },
    "skip-build": { type: "boolean" },
  },
});
if (!a.source || !a.marketplace) fail("--source <plugin dir> and --marketplace <dir> are required");
const srcDir = resolve(a.source);
const market = resolve(a.marketplace);
if (!existsSync(join(market, ".claude-plugin", "marketplace.json"))) fail(`${market} is not a marketplace checkout`);

if (cmd === "plan") plan(srcDir, market);
else if (cmd === "vendor") {
  if (!a.sha || !/^[0-9a-f]{7,64}$/i.test(a.sha)) fail("--sha <source commit> is required");
  vendor(srcDir, market, a.sha, Boolean(a["skip-build"]));
} else fail("usage: vendor.mjs plan|vendor --source <plugin dir> --marketplace <dir> [--sha <commit>] [--skip-build]");
