import { execFileSync } from 'node:child_process';
import { globSync, mkdirSync, mkdtempSync, rmSync, writeFileSync } from 'node:fs';
import { join, resolve } from 'node:path';
import { aggregate } from './report.mts';
import { baseRevision, gate } from './gate.mts';

const base = baseRevision();
mkdirSync('coverage', { recursive: true });
const profiles = mkdtempSync(resolve('coverage', 'profiles-'));
try {
  const env = { ...process.env, NODE_V8_COVERAGE: profiles, MARKETPLACE_COPIES: join(profiles, 'copies') };
  execFileSync(process.execPath, ['--test', ...globSync('test/*.test.{mjs,mts}').sort()], { env, stdio: 'inherit' });
  for (const file of globSync('test/*.sh').sort()) execFileSync('bash', [file], { env, stdio: 'inherit' });
  const map = await aggregate(profiles);
  writeFileSync('coverage/coverage-final.json', JSON.stringify(map));
  gate(map, base);
} finally {
  rmSync(profiles, { recursive: true, force: true });
}
