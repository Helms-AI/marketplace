# Helms AI plugin marketplace

[Helms-AI/marketplace](https://github.com/Helms-AI/marketplace) hosts the public Helms AI plugins. The [catalog](.claude-plugin/marketplace.json) is named `helms-ai`. Use `Helms-AI/marketplace` to add the repository and `@helms-ai` to select a plugin.

## Moving from `@ryanhelms`

The catalog was named `ryanhelms` before this release. A client that added it under the old name keeps the old plugin identifiers and stops receiving updates. Remove the old marketplace, add it again and reinstall each plugin. Replace `helms-design` with each plugin you use.

Claude Code:

```bash
claude plugin uninstall helms-design@ryanhelms
claude plugin marketplace remove ryanhelms
claude plugin marketplace add Helms-AI/marketplace
claude plugin install helms-design@helms-ai
```

Codex:

```bash
codex plugin remove helms-design@ryanhelms
codex plugin marketplace remove ryanhelms
codex plugin marketplace add Helms-AI/marketplace
codex plugin add helms-design@helms-ai
```

Settings files that list `"<plugin>@ryanhelms"` under `enabledPlugins` need the same change. Cursor already used `helms-ai`.

## Install Helms Design

[Helms Design](plugins/helms-design/) includes one skill with separate guides for the main [Helms AI website](https://helms.ai) and plugin sites such as Harness SPI. Choose one installation method per client. If the client already has the marketplace configured, skip the add step and refresh its catalog.

### Claude Code

```bash
claude plugin marketplace add Helms-AI/marketplace
claude plugin install helms-design@helms-ai
```

### Codex

```bash
codex plugin marketplace add Helms-AI/marketplace
codex plugin add helms-design@helms-ai
```

### Antigravity

Use the [Antigravity CLI](https://antigravity.google/docs/build-plugins/) to install the plugin directory from a local checkout.

```bash
git clone https://github.com/Helms-AI/marketplace.git
cd marketplace
agy plugin validate ./plugins/helms-design
agy plugin install ./plugins/helms-design
agy plugin list
```

### Cursor and other clients

The [Cursor catalog](.cursor-plugin/marketplace.json) lists plugins that ship a Cursor manifest. Use the [Helms Design directory](plugins/helms-design/) as the plugin root when importing a local copy. For clients that load Agent Skills directly, follow the [standalone skill instructions](plugins/helms-design/README.md#standalone-skill).

## Plugins

Each plugin directory contains its client manifests and setup instructions. Client support varies by plugin.

| Plugin | Purpose |
| --- | --- |
| [agent-bus](plugins/agent-bus/) | Connect agents through a local or shared message broker. |
| [agentflow](plugins/agentflow/) | Connect Claude Code to Agentflow for ticket context, commits, pull requests and reviews. |
| [crew](plugins/crew/) | Assign role-specific skills to agents based on project context. |
| [harness-coordinator](plugins/harness-coordinator/) | Track local coding sessions, review requests for input and coordinate agents. |
| [harness-detection](plugins/harness-detection/) | Discover coding clients and track changes in a local registry. |
| [harness-router](plugins/harness-router/) | Route models by workspace and supervise coding sessions. |
| [harness-spi](plugins/harness-spi/) | Build and test integrations using the Harness SPI SDK and compatibility tests. |
| [harness-spi-architect](plugins/harness-spi-architect/) | Map dependencies and migrate code behind tested contracts. |
| [harness-spi-registry](plugins/harness-spi-registry/) | Inspect contracts, generate typed clients and propose revisions for review. |
| [helms-design](plugins/helms-design/) | Build or review the main Helms AI website and individual plugin sites. |
| [mcp-app-developer](plugins/mcp-app-developer/) | Design, build and test MCP Apps with a bundled knowledge base. |
| [modsmith](plugins/modsmith/) | Research APIs and build Claude Code mods. |
| [northstar](plugins/northstar/) | Coordinate a roadmap across coding agents and GitHub projects. |
| [plugin-forge](plugins/plugin-forge/) | Scaffold plugins, build their websites and automate releases. |
| [rulebook](plugins/rulebook/) | Manage shared agent rules and policies across clients. |
| [sculta-3d-modeling](plugins/sculta-3d-modeling/) | Model 3D parts in Sculta, inspect geometry and export meshes or Blender scenes. |

> **Ferro ecosystem plugins** (including `ferro-desktop`) have moved to [Helms-AI/ferro-marketplace](https://github.com/Helms-AI/ferro-marketplace) (`@ferro`).

## Publish a plugin

For a skill maintained in this repository, follow [Helms Design](plugins/helms-design/) as an example. Keep the complete skill under `plugins/<name>/skills/<skill-name>/`, add manifests for each supported client, and register the plugin's relative path in [the catalog](.claude-plugin/marketplace.json). Keep the plugin version consistent across its manifests. The marketplace release workflow manages the catalog version separately.

For Cursor support, include `.cursor-plugin/plugin.json` in the published files and register the directory once in [the Cursor catalog](.cursor-plugin/marketplace.json). The two catalogs point to the same files. The [Cursor validator](https://github.com/cursor/plugins/blob/main/scripts/validate-plugins.mjs) checks both catalogs and their plugin manifests.

### Vendor a plugin built in another repository

The plugin repository builds and tests its own release. The shared workflow copies the selected output into `plugins/<name>/` and opens a marketplace pull request.

1. Add `vendor.json` next to the plugin's `.claude-plugin/` directory. Include only paths that the build produces and the plugin needs. Include each supported client's manifest directory in the output.

   ```json
   {
     "build": "npm run build",
     "test": "npm test",
     "output": [".claude-plugin", ".codex-plugin", ".antigravity-plugin", "dist", "skills", "README.md"]
   }
   ```

2. Call the workflow on pushes to `main`.

   ```yaml
   on:
     push:
       branches: [main]
   permissions:
     contents: read
     packages: read
   jobs:
     vendor:
       uses: Helms-AI/marketplace/.github/workflows/vendor.yml@main
       with:
         plugin-path: .
         marketplace: Helms-AI/marketplace
       secrets:
         app-private-key: ${{ secrets.HELMS_MARKETPLACE_APP_PRIVATE_KEY }}
   ```

3. Use the Helms AI Marketplace Publisher app installed on this repository only. Give the approved source workflow access to the `HELMS_MARKETPLACE_APP_PRIVATE_KEY` Actions secret. Keep site deployment and private catalog credentials separate. The workflow mints a short-lived token scoped to this repository. Existing callers can also pass `marketplace-token` with the same permissions.

**Bump the plugin version for every published change.** [Claude Code refreshes cached plugins when their version changes](https://code.claude.com/docs/en/plugins/host-marketplace#release-a-new-version). Keep the release version in `.claude-plugin/plugin.json` and leave it out of the plugin's catalog entry. The marketplace's `metadata.version` tracks the catalog release separately.

The job uses `ubuntu-latest`. A private repository can pass its own runner in the `runs-on` input as JSON, for example `'{"group":"my-group","labels":["self-hosted"]}'`.

When the source version differs from `plugins/<name>/.vendored-from`, [vendor.yml](.github/workflows/vendor.yml) builds and tests the plugin. [scripts/vendor.mjs](scripts/vendor.mjs) keeps the source version in the copied manifest, checks it against the plan, writes the source version and commit to `.vendored-from` and strictly validates the finished copy before replacing the previous plugin. The legacy `keepVersion` setting has no effect. The workflow opens a pull request titled `feat: deploy <name> <version>` or `fix: deploy <name> <version>` for a patch.

Run `node --test test/vendor.test.mjs` to verify the catalog, source markers and vendoring behavior. With Claude Code installed, run `claude plugin validate --strict .claude-plugin/marketplace.json` and `claude plugin validate --strict plugins/<name>` to check the catalog and a packaged plugin.

### Shared website and dependency workflows

- [release-plugin.yml](.github/workflows/release-plugin.yml) runs vendoring and website deployment for a plugin release.
- [deploy-site.yml](.github/workflows/deploy-site.yml) checks shared rules, builds the site with the plugin version, verifies `dist/version.json` and deploys Cloudflare Workers Static Assets.
- [sync-ryanhelms-deps.yml](.github/workflows/sync-ryanhelms-deps.yml) checks the configured npm scope for GitHub Packages updates, runs verification and opens a pull request or commits directly. Set `scope` to `"@helms-ai"` for Helms AI packages.

## Commits and releases

Use [Conventional Commits](https://www.conventionalcommits.org) for commits and pull request titles. Merges are squashed. The commit hook lives in `.githooks/commit-msg`. [scripts/bump.mjs](scripts/bump.mjs) sets the hooks path if the clone lacks one.

After a merge to `main`, [release.yml](.github/workflows/release.yml) runs the bump script. [git-cliff](https://git-cliff.org) reads [cliff.toml](cliff.toml) and commits since the last `vX.Y.Z` tag. A feature increments the minor version, a fix, performance improvement or revert increments the patch version, and a breaking change increments the major version. Other commit types appear in the next release.

The script includes any hand-written `[Unreleased]` notes in `CHANGELOG.md`, updates the catalog's `metadata.version`, commits, tags and pushes. Preview with `node scripts/bump.mjs --dry-run`.

[guard.yml](.github/workflows/guard.yml) runs gitleaks and checks that each contribution is suitable for this public repository.

### Publish Harness SPI and its consumers

The publisher accepts new versions of `harness-spi`, `harness-spi-architect` and
`harness-spi-registry` from the marketplace publisher App. After guard succeeds,
`publish-spi.yml` checks the upstream vendor job, compares the Git paths, modes
and object IDs with the source commit’s vendor.json, and checks the current
PR head, reviews and checks. Only the expected plugin directory may change.
It squash-merges the verified head and dispatches the existing release workflow.
If a review or a late check delayed publication, run **Publish verified SPI
packages** with the open PR number. After a merge, retry **release** directly
if necessary.

Harness SPI calls `notify-spi.yml` after its vendor job. Once the tagged catalog
contains the matching version and commit, the workflow sends
`harness-spi-published` to Architect and Registry with the version and full
revision. It uses the caller’s site App key to mint a separate token for each
consumer. Consumers reconcile their own runtime locks and npm dependencies.
A missed notification can be recovered through their scheduled or manual sync.

## Coverage and local checks

Use Node 24, Git, Bash and jq. Enable the repository hooks once per clone and run the same regression gate as CI from the repository root.

```bash
git config core.hooksPath .githooks
git fetch origin main
npm ci --prefix test --ignore-scripts --no-audit --no-fund
npm --prefix test run coverage
```

The local command includes uncommitted work and compares against the merge base with `origin/main`. Set `COVERAGE_BASE` to select a different base for a manual run. The pre-push hook tests each outgoing branch tip in a temporary clone. See `coverage/ratchet.json` for exact counts and `coverage/coverage-final.json` for file details.

The gate runs Marketplace's Node and shell tests. V8 measures JavaScript and TypeScript sources, including templates and files never loaded. Plugins with a `.vendored-from` marker are excluded, because their own repositories build and test them before vendoring. A change inside one of those plugins fails unless its marker changes too, so make the edit in the source repository. It reports shell, Python, PowerShell, launchers and HTML as unmeasured. Those sources have no V8 counters. Changes to them still require overall improvement. Changed executable units are attributed to their start lines on the new side of the diff. Metrics without changed units are marked N/A.

[.coverage-thresholds.json](.coverage-thresholds.json) stores policy and exact covered and total counts for lines, statements, functions and branches. Each applicable diff must reach 90%. Production changes must also improve each metric below 95% by the smaller of 0.5 percentage points and ten units divided by its new total. All other comparisons require non-regression. The gate compares fractions before rounding.

The guard checks pull requests. The release workflow measures main again after merges, including automated SPI publication. Only successful measurements can promote a baseline. CI initializes a missing baseline on first use, rejects edits or removal of an existing policy, and commits only improvements before checking whether a version release is due.
