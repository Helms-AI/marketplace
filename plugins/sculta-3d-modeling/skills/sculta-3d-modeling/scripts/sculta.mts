#!/usr/bin/env node
import { execFileSync, spawnSync } from 'node:child_process';
import { createHash } from 'node:crypto';
import {
  copyFileSync, existsSync, mkdirSync, mkdtempSync, readFileSync,
  renameSync, rmSync, writeFileSync,
} from 'node:fs';
import { homedir } from 'node:os';
import { basename, join, resolve } from 'node:path';
import { pathToFileURL } from 'node:url';

const archive = 'sculta-3d-0.4.7.tgz';
const digest = '744818bc9810506e7c927c5ad13334487f1e2126feb632444087bd514ca38ce7';
const cache = resolve(process.env.SCULTA_CACHE || join(homedir(), '.cache', 'helms-ai', 'sculta'));
const dispose = (path: string): void => rmSync(path, { recursive: true, force: true });

// Only the verified archive persists. Never run unpacked code from a previous session.
async function engine(): Promise<string> {
  mkdirSync(cache, {recursive: true, mode: 0o700});
  const work = mkdtempSync(join(cache, 'run-'));
  process.once('exit', () => dispose(work));
  const file = join(cache, archive);
  const cached = existsSync(file);
  const bytes = cached ? readFileSync(file) : Buffer.from(await (await fetch(
    'https://registry.npmjs.org/sculta-3d/-/' + archive,
    { signal: AbortSignal.timeout(30000), redirect: 'error' },
  )).arrayBuffer());
  if (createHash('sha256').update(bytes).digest('hex') !== digest) {
    throw new Error('Sculta SHA-256 mismatch. Check the download or replace ' + file);
  }
  if (!cached) {
    const partial = join(work, archive);
    writeFileSync(partial, bytes);
    renameSync(partial, file);
  }
  execFileSync('tar', ['-xzf', '-', '-C', work], { input: bytes });
  return join(work, 'package', 'bin', 'sculta.mjs');
}

interface BuildRequest { source: string; destination: string }

function build(cli: string, {source, destination}: BuildRequest): void {
  // Exclusive directory creation ensures failed builds can remove only their own files.
  mkdirSync(destination);
  try {
    const stem = basename(source, '.sculta');
    copyFileSync(source, join(destination, stem + '.sculta'));
    const result = spawnSync(process.execPath, [
      cli, 'eval', '--scene', '--strict', '--critique', '--json',
      '--out', stem + '.glb', '--render', stem + '.png',
      '--draw', stem + '.svg', '--view', 'iso', '--size', '960', '--', stem + '.sculta',
    ], { cwd: destination, encoding: 'utf8', maxBuffer: 16 * 1024 * 1024 });
    if (result.status !== 0) {
      throw new Error([result.error, result.stderr, result.stdout, result.signal].filter(Boolean).join('\n'));
    }
    writeFileSync(join(destination, stem + '.json'), result.stdout);
    process.stdout.write(result.stderr + resolve(destination) + '\n');
  } catch (error) {
    dispose(destination);
    throw error;
  }
}

async function main(args: readonly string[]): Promise<void> {
  const [command, source, destination] = args;
  if (command === 'build') {
    if (args.length !== 3 || !source || !destination ||
        !/^[^\s,-][^,]*\.sculta$/u.test(basename(source))) {
      throw new Error('Usage: sculta.mts build <file.sculta> <new-directory> (avoid commas, leading whitespace or dashes in filenames)');
    }
    return build(await engine(), { source, destination });
  }
  if (command === 'mcp') {
    // Never inherit extra file roots or a transcript path from a parent session.
    delete process.env.SCULTA_MCP_ROOT;
    delete process.env.SCULTA_MCP_LOG;
    process.argv.splice(2, args.length, 'mcp', '--root', process.cwd());
  }
  await import(pathToFileURL(await engine()).href);
}

main(process.argv.slice(2)).catch((error: Error) => {
  console.error('Sculta error:', error.message);
  process.exitCode = 1;
});
