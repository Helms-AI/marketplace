import { stripTypeScriptTypes } from 'node:module';
import assert from 'node:assert/strict';
import { readFileSync, readdirSync, realpathSync, lstatSync } from 'node:fs';
import type { Profiler } from 'node:inspector';
import { execFileSync } from 'node:child_process';
import { join, resolve } from 'node:path';
import { pathToFileURL } from 'node:url';
import { mergeScriptCovs } from '@bcoe/v8-coverage';
import { convert } from 'ast-v8-to-istanbul';
import { parse } from '@babel/parser';
import istanbul, { type CoverageMap } from 'istanbul-lib-coverage';
import { vendoredPlugins } from './vendored.mts';


export function production(path: string): boolean {
  return /\.[cm]?[jt]sx?$/.test(path) &&
    !/^(?:test|coverage)\/|(?:^|\/)node_modules\/|\.d\.[cm]?ts$|\.(?:spec|test)\.[cm]?[jt]sx?$/.test(path);
}
export function outsideV8(path: string): boolean {
  return !path.startsWith('test/') &&
    (/\.(?:sh|py|ps1|html)$/.test(path) || path.includes('.githooks/') ||
      /^plugins\/agentflow\/scripts\/(launch|agentflow)$/.test(path));
}
function profile(item: unknown): item is Profiler.ScriptCoverage {
  return (
    !!item &&
    typeof item === 'object' &&
    'url' in item &&
    typeof item.url === 'string' &&
    'functions' in item &&
    Array.isArray(item.functions) &&
    item.functions.every(
      (fn: unknown) =>
        !!fn &&
        typeof fn === 'object' &&
        'functionName' in fn &&
        typeof fn.functionName === 'string' &&
        'isBlockCoverage' in fn &&
        typeof fn.isBlockCoverage === 'boolean' &&
        'ranges' in fn &&
        Array.isArray(fn.ranges) &&
        fn.ranges.length &&
        fn.ranges.every(
          (r: unknown) =>
            !!r &&
            typeof r === 'object' &&
            'count' in r &&
            Number.isInteger(r.count) &&
            'startOffset' in r &&
            Number.isInteger(r.startOffset) &&
            'endOffset' in r &&
            Number.isInteger(r.endOffset)
        )
    )
  );
}

export async function aggregate(dir: string): Promise<CoverageMap> {
  const inventory = execFileSync('git', ['ls-files','--cached','--others','--exclude-standard','-z'],
    { encoding: 'utf8' }).split('\0');
  const vendored = vendoredPlugins(inventory);
  const measured = inventory.filter(name => !vendored.owns(name));
  console.log('Vendored plugins, tested in their own repositories:', [...vendored.roots].join(', '));
  const gaps = measured.filter(outsideV8);
  console.warn('Lines, statements, functions and branches unavailable outside V8:', gaps.join(', '));
  const native = new Map<string, Profiler.ScriptCoverage[]>();
  const buckets = new Map<string, Profiler.ScriptCoverage[]>();
  const report = istanbul.createCoverageMap({});
  for (const file of new Set(measured.filter(production))) {
    const stat = lstatSync(file, { throwIfNoEntry: false });
    if (!stat) continue;
    assert(stat.isFile() && realpathSync(file) === resolve(file), 'Linked source ' + file);
    const bucket: Profiler.ScriptCoverage[] = [];
    native.set(file, bucket);
    buckets.set(pathToFileURL(file).href, bucket);
  }
  // The release tests run verified copies against disposable Git remotes.
  const release = native.get('scripts/bump.mjs');
  assert(release);
  for (const copy of readFileSync(join(dir, 'copies'), 'utf8').trim().split('\n'))
    buckets.set(pathToFileURL(copy).href, release);
  for (const file of readdirSync(dir).filter(name => name.endsWith('.json'))) {
    const data: unknown = JSON.parse(readFileSync(join(dir, file), 'utf8'));
    assert(data && typeof data === 'object' && 'result' in data && Array.isArray(data.result));
    for (const script of data.result) {
      assert(profile(script), 'Invalid profile ' + file);
      buckets.get(script.url)?.push(script);
    }
  }

  assert(release.length && native.get('scripts/vendor.mjs')?.length, 'Missing subprocess profiles');
  for (const [file, scripts] of native) {
    const source = readFileSync(file, 'utf8');
    const code = /\.[cm]?ts$/.test(file) ? stripTypeScriptTypes(source) : source;
    const url = pathToFileURL(file).href;
    const coverage = mergeScriptCovs(scripts) ?? {
      url,
      functions: [{functionName: '', isBlockCoverage: true,
        ranges: [{ startOffset: 0, endOffset: code.length, count: 0 }]}],
    };
    try {
      const ast = parse(code, {sourceType: 'unambiguous', plugins: ['estree',
        ...(/\.[cm]?tsx?$/.test(file) ? ['typescript' as const] : []),
        ...(/x$/.test(file) ? ['jsx' as const] : [])]}).program;
      report.merge(await convert({ast, code, coverage: {...coverage, url}}));
      assert(report.files().includes(resolve(file)), 'Missing coverage for ' + file);
    } catch (cause) {
      throw new Error('Cannot measure ' + file, {cause});
    }
  }
  return report;
}
