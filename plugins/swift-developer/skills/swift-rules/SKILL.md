---
name: swift-rules
description: Add or update the Swift rules in a project that uses Rulebook. Use when asked to set up, initialize, install, refresh or check Swift rules, or when starting Swift work in a Rulebook project that has no .rules/swift folder.
---

# Add the Swift rules to a Rulebook project

The plugin ships four rules. None is always-on, so they add no context to work that is not Swift.

| Rule | Loads |
|---|---|
| `swift-core` | When a `.swift` file is in play |
| `swift-testing` | When a Swift test file is in play |
| `swift-swiftui` | On demand, for interface work |
| `swift-tooling` | On demand, for build and release tooling |

## Steps

1. Find the plugin's root folder: two levels above this file.
2. Preview. This writes nothing:

   ```bash
   node <plugin root>/scripts/swift-rules.mts --target <project folder>
   ```

3. Read the plan. Each file is `create`, `update`, `unchanged` or `kept-local`. A `kept-local` file was edited in the project and is never overwritten.
4. Show the plan to the user and get a yes. Then write:

   ```bash
   node <plugin root>/scripts/swift-rules.mts --target <project folder> --apply
   ```

5. Sync Rulebook in the project so each harness receives the rules. Use Rulebook's own sync tool or command. Do not write harness files yourself.
6. Report which files changed and which were kept.

## When it refuses

| Reason | Meaning | Do |
|---|---|---|
| `not-enrolled` | The project has not enabled Rulebook, or has a `.rulebookignore`. | Offer to initialize Rulebook with its own skill. Do not create `.rules/config.json` yourself. |
| `no-swift` | No Swift sources were found. | Stop. The rules are not needed. |
| `unsafe-path` | The target, `.rules` or `.rules/swift` is a link or not a folder. | Stop and tell the user. |

The script needs Node 22.18 or later. It writes only inside `<project>/.rules/swift`.
