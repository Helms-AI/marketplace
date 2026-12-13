import { posix } from 'node:path';
const nativeGlob = {
    matches: (file, pattern) => posix.matchesGlob(file, pattern.replace(/^\.\//, '')),
};
export function createStrategies(glob = nativeGlob) {
    return {
        always: () => ({ relevance: 'included', reason: 'always' }),
        manual: (rule, input) => input.requested.includes(rule.slug)
            ? { relevance: 'included', reason: 'explicit request' }
            : { relevance: 'excluded', reason: 'manual request required' },
        glob: (rule, input) => {
            const pattern = rule.frontmatter.paths?.find(p => input.files.some(file => glob.matches(file, p)));
            return pattern ? { relevance: 'included', reason: 'path matches ' + pattern }
                : { relevance: 'excluded', reason: 'no matching file' };
        },
        'on-demand': (rule, input) => {
            const terms = new Set(input.task.toLowerCase().match(/[\p{L}\p{N}]{3,}/gu));
            const words = rule.frontmatter.description?.toLowerCase().match(/[\p{L}\p{N}]{3,}/gu) ?? [];
            const overlap = words.find(word => terms.has(word));
            return overlap ? { relevance: 'candidate', reason: 'topic keyword: ' + overlap }
                : { relevance: 'excluded', reason: 'no topic keyword match' };
        },
    };
}
function destinations(plan, rule, harness) {
    return (plan.destinations.get(rule.relPath) ?? []).filter(destination => {
        if (destination.endsWith('#modular-rules-index'))
            return harness === 'codex';
        const target = plan.projections.get(destination)?.harness;
        return target === harness || (target === 'shared' && ['claude', 'codex', 'antigravity'].includes(harness));
    });
}
export function simulate(plan, input, strategies = createStrategies()) {
    const { harness } = input;
    const errors = [...plan.errors];
    const enabled = plan.enabled.includes(harness);
    if (!enabled)
        errors.push('Harness is not enabled: ' + harness);
    const rules = plan.rules.map((rule) => {
        const mode = rule.frontmatter.mode;
        const targets = destinations(plan, rule, harness);
        let decision;
        if (!enabled)
            decision = { relevance: 'excluded', reason: 'disabled harness' };
        else if (rule.frontmatter.harnesses && !rule.frontmatter.harnesses.includes(harness)) {
            decision = { relevance: 'excluded', reason: 'different harness' };
        }
        else if (!targets.length)
            decision = { relevance: 'excluded', reason: 'no native projection or index entry' };
        else
            decision = strategies[mode](rule, input);
        return {
            ...decision, id: rule.slug, origin: rule.originHub, source: rule.sourcePath, mode,
            locked: rule.locked, destinations: targets, bodyBytes: Buffer.byteLength(rule.body),
        };
    });
    const bytes = rules.reduce((sum, row) => row.relevance === 'included' ? sum + row.bodyBytes : sum, 0);
    return { ok: !errors.length, harness, errors, rules, overrides: plan.overrides,
        includedBodyBytes: bytes, estimatedBodyTokens: Math.ceil(bytes / 4) };
}
export function assessImpact(filter, roots, read) {
    if (!filter.hub.trim())
        throw new Error('A hub name is required');
    const workspaces = [];
    const unique = [...new Set(roots)].sort();
    const prefix = 'hub/' + filter.hub + '/';
    for (const workspace of unique) {
        try {
            const plan = read(workspace);
            const rules = [];
            const active = new Map(plan.rules.map(rule => [rule.relPath, rule]));
            const overrides = new Map();
            for (const row of plan.overrides) {
                if (!overrides.has(row.overridden))
                    overrides.set(row.overridden, row.by);
            }
            for (const source of plan.inventory) {
                if (!source.relPath.startsWith(prefix))
                    continue;
                const path = source.relPath.slice(prefix.length);
                if (filter.rule && ![source.slug, path, path.replace(/\.md$/, '')].includes(filter.rule))
                    continue;
                const rule = active.get(source.relPath);
                const harnesses = rule ? plan.enabled.filter(h => destinations(plan, rule, h).length > 0) : [];
                rules.push({
                    source: source.sourcePath, id: source.slug,
                    replacedBy: overrides.get(source.sourcePath) ?? null,
                    projections: plan.destinations.get(source.relPath) ?? [], harnesses,
                    bodyBytes: Buffer.byteLength(source.body),
                });
            }
            if (rules.length || plan.errors.length)
                workspaces.push({ workspace, rules, errors: plan.errors });
        }
        catch (error) {
            workspaces.push({ workspace, rules: [], errors: [error instanceof Error ? error.message : String(error)] });
        }
    }
    return { ok: workspaces.every(w => !w.errors.length), scope: 'local snapshots', scanned: unique.length, workspaces };
}
