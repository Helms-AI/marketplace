---
name: ratchet-plan
description: Plan a new Ratchet cleanup, consolidation, or migration campaign on any repository. Audits the codebase, runs a focused 3-5 question interview, defines a Day-1 monotonic ratchet metric, and produces an approved phased PR plan backed by `.ratchet/<slug>.json`.
---

# Ratchet Plan (Stage 1: Discover, Interview & Lock Plan)

Use this skill whenever the user wants to systematically clean up, consolidate, migrate, or eliminate an architectural pattern across a repository.

## Procedure

### 1. Codebase Discovery Audit
- Inspect the repository to measure the exact scope of the problem:
  - Count every file, symbol, or pattern instance to eliminate.
  - Map all callers (source code, CI workflows, Makefiles, MCP configs, hooks, rules, docs).
  - Identify the clean target abstraction and any compatibility boundaries that must be preserved.

### 2. Focused 3–5 Question Interview
Ask the user concise multiple-choice questions to lock in the non-obvious decisions:
1. **Target Architecture:** What replaces the legacy pattern?
2. **Aggressiveness / Compatibility Boundary:** What must stay untouched vs. be aggressively removed?
3. **Ratchet Metric:** Confirm the exact measurable metric (`glob_count`, `regex_files`, `regex_matches`, or `command`) and target (`0`).
4. **PR Cadence:** Serial 1-worker-per-PR (zero merge conflicts) vs. parallel role workers for independent layers.

### 3. Draft the Phased PR-by-PR Plan
Structure the campaign into small, CI-green, atomic PR slices:
- **Phase 1 / PR 1 (Foundation + Day-1 Ratchet):** Scaffold the target abstraction and wire `ratchet check` into CI at the measured baseline `N`.
- **Phases 2..K (Replace-and-Delete Slices):** Group related targets into clean PRs. Every slice MUST specify:
  - `id`, `phase`, `title`, `goal`
  - concrete `scope` items
  - explicit `deletePaths` (files to delete in that PR)
  - `expectedCeiling` (strictly decreasing from `N` down to `0`)
- **Final PR (Lock at Zero & Codify Rules):** Lock the ratchet permanently at `0` and update repository rules (e.g., `.rules/`) so future agents never reintroduce the old pattern.

### 4. Persist Campaign & Request Approval
1. Call `ratchet_init` (MCP) or `ratchet init --file -` (CLI) to measure the live baseline, auto-detect repo adapters (`baseBranch`, `worktreeRoot`, `verifyCommands`, `workshop-dev`, `Northstar`, `Rulebook`), and save `.ratchet/<slug>.json`.
2. Present the plan (Locked-In Decisions table, Target Architecture, Ratchet Spec, and Phased PR Backlog) and ask for explicit approval before starting `ratchet-run`.
