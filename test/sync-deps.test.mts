import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { delimiter, join, resolve } from 'node:path';
import { test } from 'node:test';

test('scoped npm sync previews upgrades, preserves ranges and is idempotent', (t) => {
  const cwd = mkdtempSync(join(tmpdir(), 'marketplace-sync-'));
  t.after(() => rmSync(cwd, { recursive: true, force: true }));
  mkdirSync(join(cwd, 'site'));
  writeFileSync(join(cwd, 'npm'), `#!/bin/sh
set -eu
echo "$2" >> queries
case "$2" in
  @org/missing) echo unavailable >&2; exit 1 ;;
  @org/pkg) echo 1.2.3 ;;
  *) exit 2 ;;
esac
`, { mode: 0o755 });
  const root = join(cwd, 'package.json');
  const site = join(cwd, 'site/package.json');
  const before = { dependencies: {
    '@org/pkg': '^1.0.0', '@org/local': 'workspace:*', external: '0.1.0', '@org/missing': '1.0.0',
  } };
  const child = { devDependencies: { '@org/pkg': '~1.2.2' }, optionalDependencies: { '@org/pkg': '2.0.0' } };
  writeFileSync(root, JSON.stringify(before));
  writeFileSync(site, JSON.stringify(child));
  const run = (...args: string[]): string => execFileSync(process.execPath, [
    resolve('scripts/sync-ryanhelms-deps.mjs'), '--dirs', '.,site,absent', '--scope', '@org',
    '--registry', 'https://registry.invalid', ...args,
  ], { cwd, encoding: 'utf8', stdio: 'pipe', env: {
    PATH: cwd + delimiter + process.env.PATH, NODE_V8_COVERAGE: process.env.NODE_V8_COVERAGE,
  } });
  assert.match(run('--dry-run'), /"updated": true/);
  assert.equal(readFileSync(root, 'utf8'), JSON.stringify(before));
  assert.equal(readFileSync(site, 'utf8'), JSON.stringify(child));
  assert.equal(readFileSync(join(cwd, 'queries'), 'utf8'), '@org/pkg\n@org/missing\n');
  run('--github-output', 'result');
  assert.match(readFileSync(join(cwd, 'result'), 'utf8'), /^updated=true\ndirs=\.,site\n/);
  before.dependencies['@org/pkg'] = '^1.2.3';
  child.devDependencies['@org/pkg'] = '~1.2.3';
  assert.deepEqual(JSON.parse(readFileSync(root, 'utf8')), before);
  assert.deepEqual(JSON.parse(readFileSync(site, 'utf8')), child);
  assert.match(run(), /"updated": false/);
});
