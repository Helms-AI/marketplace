#!/usr/bin/env node
import { execFileSync, spawn } from 'node:child_process';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const __filename = fileURLToPath(import.meta.url);
const __dirname = path.dirname(__filename);
const pluginRoot = path.resolve(__dirname, '..');

function readVersion() {
  try {
    const pkg = JSON.parse(fs.readFileSync(path.join(pluginRoot, 'package.json'), 'utf8'));
    return pkg.version || '0.1.0';
  } catch {
    return '0.1.0';
  }
}

function resolveBinary() {
  if (process.env.RATCHET_BIN && fs.existsSync(process.env.RATCHET_BIN)) {
    return process.env.RATCHET_BIN;
  }

  const ext = process.platform === 'win32' ? '.exe' : '';
  const localDevBin = path.join(pluginRoot, '.build', 'bin', `ratchet${ext}`);
  if (fs.existsSync(localDevBin)) {
    return localDevBin;
  }

  const version = readVersion();
  const cacheDir = path.join(os.homedir(), '.cache', 'ratchet', 'bin');
  const cachedBin = path.join(cacheDir, `ratchet-${version}-${process.platform}-${process.arch}${ext}`);
  if (fs.existsSync(cachedBin)) {
    return cachedBin;
  }

  // Compile on-demand from bundled Go source (zero external dependencies).
  if (fs.existsSync(path.join(pluginRoot, 'go.mod'))) {
    fs.mkdirSync(cacheDir, { recursive: true });
    execFileSync('go', ['build', '-o', cachedBin, './cmd/ratchet'], {
      cwd: pluginRoot,
      stdio: ['ignore', 'ignore', 'inherit'],
    });
    return cachedBin;
  }

  return `ratchet${ext}`;
}

const bin = resolveBinary();
const child = spawn(bin, ['mcp', ...process.argv.slice(2)], {
  stdio: 'inherit',
  env: process.env,
});

child.on('error', (err) => {
  process.stderr.write(`ratchet-mcp launcher error (${bin}): ${err.message}\n`);
  process.exit(1);
});

child.on('exit', (code, signal) => {
  if (signal) {
    process.kill(process.pid, signal);
  }
  process.exit(code ?? 0);
});
