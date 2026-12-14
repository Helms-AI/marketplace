# Swift Developer

Swift architecture, design-token, testing and tooling guidance for coding agents, with Rulebook rules for Swift projects.

## Install

```bash
/plugin install swift-developer --marketplace Helms-AI/marketplace
```

Or via CLI:

```bash
claude plugin marketplace add Helms-AI/marketplace
claude plugin install swift-developer@helms-ai
```

## Skills

| Skill | Use it to |
| :--- | :--- |
| `swift-developer` | Find the right Swift skill for a task |
| `swift-architecture` | Structure state, Observation, dependencies, concurrency and modules |
| `swift-design-tokens` | Theme an interface from tokens and build styled controls |
| `swift-testing` | Write unit, snapshot and per-theme tests and measure coverage |
| `swift-tooling` | Set up formatting, linting, API checks, docs and profiling |
| `swift-rules` | Add the Swift rules to a project that uses Rulebook |

## Swift rules for Rulebook

The plugin ships four rules in `rulepack/`. None is always-on: two load when a Swift file is in play and two load on demand.

Preview what would change in a project. This writes nothing:

```bash
node scripts/swift-rules.mts --target /path/to/project
```

Write the rules, then sync Rulebook in that project:

```bash
node scripts/swift-rules.mts --target /path/to/project --apply
```

The command only writes inside `.rules/swift`. It refuses a project that has not enabled Rulebook or has no Swift sources, and it never overwrites a rule edited in the project.

## Documentation

Canonical OKF 0.2 documentation lives under `docs/` and is built into the versioned Cloudflare site via `@helms-ai/docs`.

## Development

```bash
npm test
npm run validate
npm run check:rules
```
