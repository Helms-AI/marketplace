package engine

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/Helms-AI/ratchet/internal/core"
)

// RenderWorkerBrief produces the deterministic 5-step atomic Replace-and-Delete worker brief.
func RenderWorkerBrief(c *core.Campaign, slice core.Slice) (worktreePath string, branch string, brief string) {
	branch = slice.Branch
	if branch == "" {
		branch = fmt.Sprintf("feat/ratchet-%s-%s", c.Slug, slice.ID)
	}
	worktreePath = slice.WorktreePath
	if worktreePath == "" {
		worktreePath = filepath.Join(c.Adapter.WorktreeRoot, fmt.Sprintf("%s-%s", c.Slug, slice.ID))
	}

	var b strings.Builder
	fmt.Fprintf(&b, "Implement slice `%s` (%s) of the **%s** (`%s`) Ratchet campaign in canonical worktree `%s` (branch `%s` from `origin/%s`).\n\n",
		slice.ID, slice.Phase, c.Title, c.Slug, worktreePath, branch, c.Adapter.BaseBranch)

	fmt.Fprintf(&b, "## Goal\n%s\n\n", slice.Goal)

	if c.TargetArchitecture != "" {
		fmt.Fprintf(&b, "## Target Architecture\n%s\n\n", c.TargetArchitecture)
	}

	if len(slice.Scope) > 0 {
		b.WriteString("## Concrete Scope\n")
		for i, item := range slice.Scope {
			fmt.Fprintf(&b, "%d. %s\n", i+1, item)
		}
		b.WriteString("\n")
	}

	if len(slice.DeletePaths) > 0 {
		b.WriteString("## Legacy Paths to Delete in This PR\n")
		for _, p := range slice.DeletePaths {
			fmt.Fprintf(&b, "- `%s`\n", p)
		}
		b.WriteString("\n")
	}

	b.WriteString("## Mandatory 5-Step Atomic Contract (Non-Negotiable)\n")
	b.WriteString("1. **Grep 100% of callers** across the entire repository (source code, CI workflows, Makefiles, MCP configs, hooks, rules, docs) before modifying anything.\n")
	b.WriteString("2. **Implement the typed replacement** with strict TDD (Red -> Green -> Refactor) and full behavioral parity tests.\n")
	b.WriteString("3. **Migrate 100% of callers** to the new abstraction in this same PR — leave zero orphaned call sites or temporary shims.\n")
	b.WriteString("4. **Delete all superseded legacy code/files** immediately.\n")
	fmt.Fprintf(&b, "5. **Lower the monotonic ratchet**: verify `ratchet check --slug %s` passes with `actual <= %d` (down from `%d`, target `%d`), then run all verification commands below.\n\n",
		c.Slug, slice.ExpectedCeiling, c.Ratchet.CurrentCeiling, c.Ratchet.Target)

	b.WriteString("## Verification Commands\n")
	fmt.Fprintf(&b, "- `ratchet check --slug %s`\n", c.Slug)
	for _, cmd := range c.Adapter.VerifyCommands {
		fmt.Fprintf(&b, "- `%s`\n", cmd)
	}
	if c.Adapter.HasWorkshopDev {
		b.WriteString("- Run `workshop_architecture_guard` and ensure zero new boundary exceptions.\n")
	}

	b.WriteString("\n## Done Criteria\n")
	b.WriteString("- All tests and verification commands pass with zero warnings.\n")
	b.WriteString("- All legacy files in scope are deleted and zero stale references remain.\n")
	b.WriteString("- Commit cleanly on your branch and report back to the coordinator with: files added, callers migrated, legacy files deleted, and exact before/after ratchet counts.\n")

	return worktreePath, branch, b.String()
}

// RenderPRBody generates a standardized PR description with a ratchet burndown table.
func RenderPRBody(c *core.Campaign, slice core.Slice, actual int, deletedCount int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "## Summary\n\n")
	fmt.Fprintf(&b, "**%s — Slice `%s` (%s):** %s\n\n", c.Title, slice.ID, slice.Phase, slice.Title)
	fmt.Fprintf(&b, "%s\n\n", slice.Goal)

	b.WriteString("## Monotonic Ratchet Delta\n\n")
	b.WriteString("| Metric | Baseline | Previous Ceiling | New Actual | Target | Remaining |\n")
	b.WriteString("| :--- | ---: | ---: | ---: | ---: | ---: |\n")
	remaining := actual - c.Ratchet.Target
	if remaining < 0 {
		remaining = 0
	}
	fmt.Fprintf(&b, "| `%s` (`%s`) | %d | %d | **%d** | %d | %d |\n\n",
		c.Ratchet.Name, c.Ratchet.Kind, c.Ratchet.Baseline, c.Ratchet.CurrentCeiling, actual, c.Ratchet.Target, remaining)

	if len(slice.Scope) > 0 {
		b.WriteString("## Changes\n\n")
		for _, item := range slice.Scope {
			fmt.Fprintf(&b, "- %s\n", item)
		}
		b.WriteString("\n")
	}

	if deletedCount > 0 || len(slice.DeletePaths) > 0 {
		fmt.Fprintf(&b, "## Legacy Code Deleted (%d verified removed)\n\n", deletedCount)
		for _, p := range slice.DeletePaths {
			fmt.Fprintf(&b, "- Deleted `%s`\n", p)
		}
		b.WriteString("\n")
	}

	b.WriteString("## Verification\n\n")
	fmt.Fprintf(&b, "- [x] `ratchet check --slug %s` passed (`%d <= %d`)\n", c.Slug, actual, slice.ExpectedCeiling)
	for _, cmd := range c.Adapter.VerifyCommands {
		fmt.Fprintf(&b, "- [x] `%s`\n", cmd)
	}
	return b.String()
}
