# Ratchet

Universal cross-harness coordinator, swarm, and monotonic ratchet engine for incremental codebase migrations and architectural cleanup.

Works identically across **Antigravity**, **Claude Code**, and **Codex**, and auto-adapts to any Git repository.

## Why Ratchet?

Large refactors usually stall halfway: legacy patterns linger, new PRs reintroduce old glue, and every coding agent invents its own workflow. **Ratchet** solves this with a single zero-dependency Go binary (`ratchet`) exposing both a **CLI** and an **MCP server**:

1. **Plan (`ratchet-plan`):** Audit the codebase, run a 3–5 question interview, lock in the target architecture, and initialize `.ratchet/<slug>.json` with a live-measured baseline.
2. **Enforce a Day-1 Monotonic Ratchet (`ratchet check`):** Track file counts (`glob_count`), regex matches (`regex_files`, `regex_matches`), or custom command counts (`command`). Every PR lowers the ceiling (`N → N-k → ... → 0`), and CI blocks any regression.
3. **Execute PR-by-PR (`ratchet-run`):** Coordinator spawns focused workers in canonical worktrees with deterministic 5-step atomic Replace-and-Delete briefs, verifies deletions + ratchet drop, merges on green CI, cleans up the worktree, and advances monotonically to `0`.

## Install

```bash
/plugin install ratchet --marketplace Helms-AI/marketplace
```

## Quick Start

```bash
# Build the zero-dependency Go binary
go build -o .build/bin/ratchet ./cmd/ratchet

# Run unit & race tests
go test -race ./...

# Check all active campaigns in CI
ratchet check

# Start the MCP stdio server
ratchet mcp
```

## Documentation

Full OKF 0.2 documentation and interactive guides live at **https://ratchet.helms.ai**.

## License

MIT
