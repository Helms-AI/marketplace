#!/usr/bin/env node
// Adds the Swift rule pack to a Rulebook project. Writes canonical rule files only;
// Rulebook itself projects them to each harness when the project syncs.
import { createHash } from 'node:crypto';
import {
  existsSync, lstatSync, mkdirSync, readdirSync, readFileSync, writeFileSync,
} from 'node:fs';
import { dirname, join, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

export type RuleAction = 'create' | 'update' | 'unchanged' | 'kept-local';
export type RefusalReason = 'not-enrolled' | 'no-swift' | 'unsafe-path';

export interface RuleStep {
  readonly file: string;
  readonly action: RuleAction;
}

export interface RulePlan {
  readonly ok: true;
  readonly target: string;
  readonly packVersion: string;
  readonly applied: boolean;
  readonly steps: readonly RuleStep[];
  readonly nextStep: string;
}

export interface RuleRefusal {
  readonly ok: false;
  readonly target: string;
  readonly reason: RefusalReason;
  readonly detail: string;
}

export type RuleOutcome = RulePlan | RuleRefusal;

export interface InstallOptions {
  readonly target: string;
  readonly packDir: string;
  readonly packVersion: string;
  readonly apply: boolean;
}

interface InstallRecord {
  readonly packVersion: string;
  readonly files: Readonly<Record<string, string>>;
}

const RULE_FOLDER = 'swift';
const RECORD_FILE = '.swift-developer.json';
const SKIPPED = new Set(['.git', '.build', 'node_modules', 'DerivedData', 'Pods', '.swiftpm']);
const SEARCH_DEPTH = 4;

function digest(text: string): string {
  return createHash('sha256').update(text).digest('hex');
}

function isRecord(value: unknown): value is Readonly<Record<string, unknown>> {
  return typeof value === 'object' && value !== null && !Array.isArray(value);
}

function readJson(file: string): unknown {
  try {
    return JSON.parse(readFileSync(file, 'utf8'));
  } catch {
    return undefined;
  }
}

function isRealDirectory(path: string): boolean {
  return existsSync(path) && lstatSync(path).isDirectory();
}

/** Rulebook acts only on a project that enrolled itself. Mirror that rule here. */
export function isEnrolled(target: string): boolean {
  if (existsSync(join(target, '.rulebookignore'))) return false;
  const config = readJson(join(target, '.rules', 'config.json'));
  return isRecord(config) && config['initialized'] === true && config['enabled'] !== false;
}

/** True when the project holds Swift sources within a few folder levels. */
export function hasSwift(directory: string, depth: number = SEARCH_DEPTH): boolean {
  const entries = readdirSync(directory, { withFileTypes: true });
  for (const entry of entries) {
    if (entry.isFile() && entry.name.endsWith('.swift')) return true;
    if (entry.isDirectory() && entry.name.endsWith('.xcodeproj')) return true;
  }
  if (depth === 0) return false;
  return entries.some(entry => entry.isDirectory() && !SKIPPED.has(entry.name)
    && hasSwift(join(directory, entry.name), depth - 1));
}

function readRecord(file: string): InstallRecord {
  const raw = readJson(file);
  const files: Record<string, string> = {};
  if (isRecord(raw) && isRecord(raw['files'])) {
    for (const [name, hash] of Object.entries(raw['files'])) {
      if (typeof hash === 'string') files[name] = hash;
    }
  }
  const packVersion = isRecord(raw) && typeof raw['packVersion'] === 'string' ? raw['packVersion'] : '';
  return { packVersion, files };
}

function chooseAction(current: string | undefined, next: string, installed: string | undefined): RuleAction {
  if (current === undefined) return 'create';
  if (digest(current) === digest(next)) return 'unchanged';
  // Overwrite only a file this plugin wrote and nobody edited since.
  return installed === digest(current) ? 'update' : 'kept-local';
}

function refuse(target: string, reason: RefusalReason, detail: string): RuleRefusal {
  return { ok: false, target, reason, detail };
}

export function installRules(options: InstallOptions): RuleOutcome {
  const target = resolve(options.target);
  const rules = join(target, '.rules');
  const folder = join(rules, RULE_FOLDER);
  if (!isRealDirectory(target)) return refuse(target, 'unsafe-path', 'The target is not a folder.');
  if (!isEnrolled(target)) {
    return refuse(target, 'not-enrolled',
      'This project has not enabled Rulebook. Initialize Rulebook there first, then run this again.');
  }
  if (!isRealDirectory(rules) || (existsSync(folder) && !isRealDirectory(folder))) {
    return refuse(target, 'unsafe-path', '.rules or .rules/swift is a link or a file. Nothing was written.');
  }
  if (!hasSwift(target)) return refuse(target, 'no-swift', 'No Swift sources were found, so no rules were added.');

  const record = readRecord(join(folder, RECORD_FILE));
  const hashes: Record<string, string> = { ...record.files };
  const steps: RuleStep[] = [];
  const names = readdirSync(options.packDir).filter(name => name.endsWith('.md')).sort();
  for (const name of names) {
    const next = readFileSync(join(options.packDir, name), 'utf8');
    const file = join(folder, name);
    const current = existsSync(file) ? readFileSync(file, 'utf8') : undefined;
    const action = chooseAction(current, next, record.files[name]);
    steps.push({ file: join('.rules', RULE_FOLDER, name), action });
    if (action === 'kept-local') continue;
    hashes[name] = digest(next);
    if (options.apply && action !== 'unchanged') {
      mkdirSync(folder, { recursive: true });
      writeFileSync(file, next);
    }
  }
  if (options.apply) {
    mkdirSync(folder, { recursive: true });
    const saved: InstallRecord = { packVersion: options.packVersion, files: hashes };
    writeFileSync(join(folder, RECORD_FILE), `${JSON.stringify(saved, null, 2)}\n`);
  }
  const changed = steps.some(step => step.action === 'create' || step.action === 'update');
  const nextStep = !changed ? 'Nothing to sync.'
    : options.apply ? 'Sync Rulebook in the project so each harness receives the rules.'
      : 'Run again with --apply to write these files.';
  return { ok: true, target, packVersion: options.packVersion, applied: options.apply, steps, nextStep };
}

export function parseArguments(argv: readonly string[], cwd: string): { target: string; apply: boolean } {
  let target = cwd;
  let apply = false;
  for (let index = 0; index < argv.length; index += 1) {
    const argument = argv[index];
    if (argument === '--apply') apply = true;
    else if (argument === '--check') apply = false;
    else if (argument === '--target') {
      const value = argv[index + 1];
      if (value === undefined) throw new Error('--target needs a folder.');
      target = value;
      index += 1;
    } else throw new Error(`Unknown option: ${String(argument)}`);
  }
  return { target, apply };
}

export function main(argv: readonly string[], cwd: string, root: string): RuleOutcome {
  const { target, apply } = parseArguments(argv, cwd);
  const manifest = readJson(join(root, 'package.json'));
  const packVersion = isRecord(manifest) && typeof manifest['version'] === 'string' ? manifest['version'] : '0.0.0';
  return installRules({ target, apply, packVersion, packDir: join(root, 'rulepack') });
}

const self = fileURLToPath(import.meta.url);
if (process.argv[1] !== undefined && resolve(process.argv[1]) === self) {
  try {
    const outcome = main(process.argv.slice(2), process.cwd(), dirname(dirname(self)));
    process.stdout.write(`${JSON.stringify(outcome, null, 2)}\n`);
    process.exitCode = outcome.ok ? 0 : 2;
  } catch (error) {
    process.stderr.write(`${error instanceof Error ? error.message : String(error)}\n`);
    process.exitCode = 1;
  }
}
