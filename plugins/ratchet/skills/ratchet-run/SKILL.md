---
name: ratchet-run
description: Execute an approved Ratchet campaign PR-by-PR using the universal Coordinator + Swarm loop. Enforces canonical worktrees, deterministic 5-step atomic Replace-and-Delete worker briefs, monotonic ratchet verification, CI-gated merges, and post-merge cleanup identically across Antigravity, Claude Code, and Codex.
---

# Ratchet Run (Stage 2: Coordinator + Swarm PR-by-PR Loop)

Use this skill to execute an initialized campaign in `.ratchet/<slug>.json` until `currentCeiling == target` (`0`) and all slices are merged.

## Coordinator Loop (Repeat Until Complete)

For each slice in `.ratchet/<slug>.json`:

### 1. Fetch Next Deterministic Brief
- Call `ratchet_next_brief(slug)` (or `ratchet next --slug <slug> --json`).
- If `hasNext` is `false`, verify `ratchet_check(slug)` passes at `target` and finish the campaign.

### 2. Preflight & Canonical Worktree
- **If `adapter.hasWorkshopDev` is true:** Run `workshop_preflight`, then create the canonical worktree via `workshop_worktree_create` from fresh `origin/develop`.
- **Otherwise:** Ensure the base checkout is clean, fetch `origin/<baseBranch>`, and create the worktree at `worktreePath` (`~/.worktrees/<repo>/<slug>-<sliceId>`) using `wt_create` (if available) or `git worktree add -b <branch> <worktreePath> origin/<baseBranch>`.
- Call `ratchet_start_slice(slug, sliceId, workerName, branch, worktreePath)`.

### 3. Spawn Worker (Thin Harness Adapter)
Pass the exact `brief` returned by `ratchet_next_brief` to a dedicated worker using the active harness's native primitive:
- **Antigravity:** `swarm(action="add", name="<slug>-<sliceId>", brief=<brief>)` — and `swarm(action="kill", name=...)` as soon as the worker reports done.
- **Claude Code:** `Agent` tool (or Agent Team teammate) scoped to `<worktreePath>` with `<brief>`.
- **Codex:** Isolated subagent thread scoped to `<worktreePath>` with `<brief>`.

Every worker executes the **5-Step Atomic Contract** embedded in the brief:
1. Grep 100% of callers across the repo.
2. Implement the typed replacement with strict TDD + parity tests.
3. Rewire 100% of callers in the same PR.
4. Delete all superseded legacy code/files immediately.
5. Verify `ratchet check --slug <slug>` and all repo verification commands pass.

### 4. Verify, Open PR & Watch CI
- Run `ratchet_verify_slice(slug, sliceId)` inside the worktree. Do NOT open the PR if `passed` is `false` (ceiling not lowered or legacy `deletePaths` still present).
- Tear down the worker cleanly.
- Push `<branch>` and open a PR against `<baseBranch>` using the generated `prBody` (includes the Monotonic Ratchet Delta table).
- Watch all GitHub Actions CI checks until green (`gh pr checks <pr> --watch`).

### 5. Merge, Advance Ratchet & Clean Up
- Merge with a merge commit (`gh pr merge <pr> --merge`).
- Fetch `origin/<baseBranch>`, run `ratchet_advance_slice(slug, sliceId, prNumber, prUrl)` so `currentCeiling` drops monotonically and is persisted.
- Remove the merged worktree and local branch (`workshop_worktree_cleanup` / `wt_cleanup` / `git worktree remove`).
- **If `adapter.postMergeCommand` is set** (e.g., `make live-develop` in Workshop): trigger it safely (check status first so two builds never overlap).
- **If `adapter.hasNorthstar` is true:** update the corresponding Northstar step status.
- Immediately proceed to Step 1 for the next slice (unless the user requested a pause).

## Safety Stops
Pause and ask the user immediately if:
- CI fails twice on the same issue.
- A slice cannot lower the ratchet ceiling cleanly without breaking a compatibility boundary.
- A destructive or reserved operation requires explicit human approval.
