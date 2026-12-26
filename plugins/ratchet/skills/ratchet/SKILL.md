---
name: ratchet
description: Universal cross-harness coordinator, swarm, and monotonic ratchet engine for incremental codebase migrations and architectural cleanup. Use to inspect active campaigns, check monotonic ceilings, or route to `ratchet-plan` and `ratchet-run`.
---

# Ratchet

**Ratchet** is a universal, zero-dependency Go CLI and MCP server that turns large architectural cleanups, migrations, and consolidations into a repeatable, CI-gated, PR-by-PR swarm loop with a **monotonic ratchet** that can only move downward toward `0`.

It behaves identically across **Antigravity**, **Claude Code**, and **Codex**, and auto-adapts to any Git repository (including `Helms-AI/workshop` via `workshop-dev` / `worktrees` / Northstar).

## When to Use Each Skill

- **`ratchet-plan`** — Start a new cleanup/migration campaign: audit the codebase, interview the user (3–5 questions), lock in the target architecture, define the monotonic ratchet metric, and create `.ratchet/<slug>.json` + a phased PR plan for approval.
- **`ratchet-run`** — Execute an approved campaign PR-by-PR using the Coordinator + Swarm pattern (canonical worktree, 5-step atomic Replace-and-Delete worker brief, ratchet verification, CI-gated merge, worktree cleanup, repeat until `0`).

## MCP Tools & CLI Parity

Every operation is exposed identically via MCP (`ratchet_*`) and the Go CLI (`ratchet <cmd>`):

| MCP Tool | CLI Command | Purpose |
| :--- | :--- | :--- |
| `ratchet_init` | `ratchet init --file <spec.json>` | Create `.ratchet/<slug>.json`, measure live baseline, detect repo adapters |
| `ratchet_check` | `ratchet check [--slug <slug>] [--json]` | Verify `actual <= currentCeiling` (exit code `2` on regression; CI-ready) |
| `ratchet_next_brief` | `ratchet next --slug <slug>` | Render the deterministic 5-step atomic worker brief for the next slice |
| `ratchet_start_slice` | `ratchet start --slug <slug> --slice <id>` | Mark a slice `in_progress` with worker, branch, and worktree metadata |
| `ratchet_verify_slice` | `ratchet verify --slug <slug> --slice <id>` | Confirm ratchet reduction + legacy deletions and generate the PR body |
| `ratchet_advance_slice` | `ratchet advance --slug <slug> --slice <id> --pr <N>` | Record merged PR, monotonically lower `currentCeiling`, complete at `0` |
| `ratchet_status` | `ratchet status --slug <slug>` | Show live burndown percentage, slice statuses, and next slice |
| `ratchet_list` | `ratchet list` | List all campaigns in `.ratchet/` |

## Supported Monotonic Metric Kinds

1. `glob_count` — Count files matching `include` globs minus `exclude` globs (e.g., `scripts/**`).
2. `regex_files` — Count files matching a Go regular expression `pattern`.
3. `regex_matches` — Count total lines matching `pattern` across `include` globs.
4. `command` — Run a custom shell command whose final stdout line prints an integer count.
