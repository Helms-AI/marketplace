import assert from 'node:assert/strict';
import { test } from 'node:test';
import { evaluate, policy, promote, type Counts, type Metrics, type Policy } from './ratchet/policy.mts';

function all(covered: number, total: number): Metrics {
  const pair: Counts = { covered, total };
  return { lines: pair, statements: pair, branches: pair, functions: pair };
}
const limits: Policy = {
  diffPercent: 90,
  ceilingPercent: 95,
  maxLiftPercent: 0.5,
  liftUnits: 10,
  baseline: all(900, 1000),
};
const diff = all(9, 10);
test('all four exact diff and adaptive gates apply independently', () => {
  assert.deepEqual(evaluate(limits, all(905, 1000), diff, true), []);
  for (const metric of ['lines', 'statements', 'branches', 'functions'] as const) {
    const almost = { covered: 90499, total: 100000 };
    assert.deepEqual(
      evaluate(limits, { ...all(905, 1000), [metric]: { covered: 904, total: 1000 } }, diff, true),
      [metric + ' baseline']
    );
    assert.deepEqual(
      evaluate(limits, all(905, 1000), { ...diff, [metric]: { covered: 89999, total: 100000 } }, true),
      [metric + ' diff']
    );
    assert.deepEqual(evaluate(limits, { ...all(905, 1000), [metric]: almost }, diff, true), []);
  }
  assert.equal(evaluate(limits, all(9009, 10000), diff, true).length, 4);
  assert.deepEqual(evaluate(limits, all(9010, 10000), diff, true), []);
});
test('ceiling, missing denominators, non-production changes and monotone promotion', () => {
  const mature = { ...limits, baseline: all(95, 100) };
  assert.deepEqual(evaluate(mature, all(95, 100), all(0, 0), true), []);
  assert.equal(evaluate(mature, all(94999, 100000), diff, true).length, 4);
  assert.equal(evaluate(limits, all(0, 0), diff, false).length, 4);
  assert.deepEqual(evaluate(limits, limits.baseline, all(0, 0), false), []);
  assert.equal(evaluate(limits, all(899, 1000), diff, false).length, 4);
  const next = promote(limits, { ...all(8, 10), lines: { covered: 91, total: 100 } });
  assert.deepEqual(next.baseline, { ...limits.baseline, lines: { covered: 91, total: 100 } });
  assert.deepEqual(promote(next, all(90, 100)), next);
});
test('reject incomplete, invalid and non-integral counters', () => {
  assert.deepEqual(policy(limits), limits);
  for (const baseline of [null, {}, all(3, 2), all(0, 0), all(1.5, 3), all(-1, 100)])
    assert.throws(() => policy({ ...limits, baseline }));
  assert.throws(() => policy({ ...limits, diffPercent: 0 }));
  assert.throws(() => policy({ ...limits, liftUnits: 0 }));
});

import { changedCounts, hunks } from './ratchet/diff.mts';
import istanbul from 'istanbul-lib-coverage';
test('diff uses new-side ranges, separate branch arms, and actual executable starts', () => {
  const lines = hunks('@@ -1,2 +1,0 @@\n@@ -5 +3 @@ comment\n@@ -11 +10,2 @@');
  assert.deepEqual([...lines], [3, 10, 11]);
  const range = (line: number) => ({ start: { line, column: 0 }, end: { line, column: 1 } });
  const fc = istanbul.createFileCoverage({
    path: 'a.mts',
    statementMap: { 0: range(3), 1: range(3), 2: range(5) },
    s: { 0: 0, 1: 1, 2: 1 },
    fnMap: { 0: { name: 'fn', decl: range(10), loc: range(10), line: 10 } },
    f: { 0: 0 },
    branchMap: { 0: { type: 'if', line: 10, loc: range(10), locations: [range(10), range(11)] } },
    b: { 0: [1, 0] },
  });
  assert.deepEqual(changedCounts(fc, lines), {
    lines: { covered: 1, total: 1 },
    statements: { covered: 1, total: 2 },
    functions: { covered: 0, total: 1 },
    branches: { covered: 1, total: 2 },
  });
  delete fc.s['0'];
  assert.throws(() => changedCounts(fc, lines));
});

import { production } from './ratchet/report.mts';
test('inventory includes sources and templates, loaded or not', () => {
  for (const file of ['scripts/vendor.mjs', 'plugins/a/runtime/lib/spi.mts', 'plugins/b/templates/src/App.tsx', 'new.cjs'])
    assert.equal(production(file), true, file);
  for (const file of ['plugins/a/lib/types.d.mts', 'test/ratchet/run.mts', 'plugins/a/example.spec.ts', 'README.md'])
    assert.equal(production(file), false, file);
});

import { handEdits, vendoredPlugins } from './ratchet/vendored.mts';
test('only a plugin with its own source marker is vendored', () => {
  const vendored = vendoredPlugins([
    'plugins/a/.vendored-from', 'plugins/a/scripts/run.mjs', 'plugins/b/scripts/run.mjs',
    'plugins/b/nested/.vendored-from', '.vendored-from', 'scripts/vendor.mjs',
  ]);
  for (const file of ['plugins/a/scripts/run.mjs', 'plugins/a/run.sh']) assert.equal(vendored.owns(file), true, file);
  for (const file of ['plugins/b/scripts/run.mjs', 'plugins/ab/run.mjs', 'plugins/a', 'scripts/vendor.mjs'])
    assert.equal(vendored.owns(file), false, file);
});
test('a vendored plugin changes only together with its source marker', () => {
  const vendored = vendoredPlugins(['plugins/a/.vendored-from', 'plugins/b/.vendored-from']);
  assert.deepEqual(handEdits(vendored, ['plugins/a/.vendored-from', 'plugins/a/run.mjs', 'scripts/bump.mjs']), []);
  assert.deepEqual(handEdits(vendored, ['plugins/a/.vendored-from', 'plugins/b/run.mjs']), ['plugins/b/run.mjs']);
});

import { outsideV8 } from './ratchet/report.mts';
test('reports sources without V8 counters explicitly', () => {
  for (const file of ['.github/spi-publication.sh', 'plugins/a/run.py', 'plugins/b/launch.ps1',
    'plugins/agentflow/scripts/agentflow', 'plugins/a/studio.html', '.githooks/commit-msg'])
    assert.equal(outsideV8(file), true, file);
  for (const file of ['test/atomic-release.sh', 'scripts/vendor.mjs', 'README.md'])
    assert.equal(outsideV8(file), false, file);
});
