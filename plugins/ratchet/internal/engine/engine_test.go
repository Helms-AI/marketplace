package engine_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Helms-AI/ratchet/internal/core"
	"github.com/Helms-AI/ratchet/internal/engine"
)

func setupFixtureRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	mustWrite(t, filepath.Join(dir, "scripts", "a.sh"), "#!/bin/sh\necho a\n")
	mustWrite(t, filepath.Join(dir, "scripts", "b.sh"), "#!/bin/sh\necho b\n")
	mustWrite(t, filepath.Join(dir, "scripts", "nested", "c.sh"), "#!/bin/sh\necho c\n")
	mustWrite(t, filepath.Join(dir, "src", "app.ts"), "export const x = LEGACY_CALL();\n")
	return dir
}

func mustWrite(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", path, err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func TestCampaignFullLifecycle_GlobRatchet(t *testing.T) {
	ctx := context.Background()
	repo := setupFixtureRepo(t)
	eng := engine.New(repo)

	campaign, err := eng.Init(ctx, engine.InitInput{
		Slug:               "zero-scripts",
		Title:              "Zero Loose Scripts",
		Goal:               "Consolidate all shell scripts into a single CLI.",
		TargetArchitecture: "Single Go binary at cmd/tool",
		Ratchet: core.RatchetSpec{
			Name:    "loose-scripts",
			Kind:    core.MetricGlobCount,
			Include: []string{"scripts/**"},
			Target:  0,
		},
		Slices: []core.Slice{
			{
				ID:              "pr-01",
				Phase:           "Phase 1",
				Title:           "Port a.sh and b.sh",
				Goal:            "Migrate a.sh and b.sh into CLI.",
				Scope:           []string{"Port a.sh", "Port b.sh"},
				DeletePaths:     []string{"scripts/a.sh", "scripts/b.sh"},
				ExpectedCeiling: 1,
			},
			{
				ID:              "pr-02",
				Phase:           "Phase 2",
				Title:           "Port nested/c.sh",
				Goal:            "Migrate c.sh and lock ratchet at 0.",
				Scope:           []string{"Port c.sh"},
				DeletePaths:     []string{"scripts/nested/c.sh"},
				ExpectedCeiling: 0,
			},
		},
	})
	if err != nil {
		t.Fatalf("Init failed: %v", err)
	}
	if campaign.Ratchet.Baseline != 3 || campaign.Ratchet.CurrentCeiling != 3 {
		t.Fatalf("expected baseline/ceiling 3, got %d/%d", campaign.Ratchet.Baseline, campaign.Ratchet.CurrentCeiling)
	}

	// Adding a new script must trip the monotonic ratchet.
	mustWrite(t, filepath.Join(repo, "scripts", "rogue.sh"), "echo rogue\n")
	results, passed, err := eng.Check(ctx, "zero-scripts")
	if err != nil {
		t.Fatalf("Check failed: %v", err)
	}
	if passed || results[0].Actual != 4 {
		t.Fatalf("expected regression failure with actual=4, got passed=%v actual=%d", passed, results[0].Actual)
	}
	_ = os.Remove(filepath.Join(repo, "scripts", "rogue.sh"))

	// Render worker brief for pr-01.
	briefOut, err := eng.NextBrief("zero-scripts")
	if err != nil {
		t.Fatalf("NextBrief failed: %v", err)
	}
	if !briefOut.HasNext || briefOut.Slice.ID != "pr-01" {
		t.Fatalf("expected pr-01 next, got %+v", briefOut)
	}
	if !strings.Contains(briefOut.Brief, "Mandatory 5-Step Atomic Contract") {
		t.Fatalf("brief missing 5-step contract")
	}

	// Start slice.
	started, err := eng.StartSlice(engine.StartSliceInput{
		Slug:       "zero-scripts",
		SliceID:    "pr-01",
		WorkerName: "worker-pr-01",
	})
	if err != nil || started.Status != core.SliceInProgress {
		t.Fatalf("StartSlice failed: %v, status=%v", err, started)
	}

	// Verify fails before legacy files are deleted.
	verFail, err := eng.VerifySlice(ctx, "zero-scripts", "pr-01")
	if err != nil {
		t.Fatalf("VerifySlice error: %v", err)
	}
	if verFail.Passed {
		t.Fatalf("expected VerifySlice to fail while legacy files exist")
	}

	// Delete legacy files and re-verify.
	_ = os.Remove(filepath.Join(repo, "scripts", "a.sh"))
	_ = os.Remove(filepath.Join(repo, "scripts", "b.sh"))
	verOK, err := eng.VerifySlice(ctx, "zero-scripts", "pr-01")
	if err != nil || !verOK.Passed || verOK.Actual != 1 {
		t.Fatalf("expected VerifySlice pass with actual=1, got %+v (err=%v)", verOK, err)
	}
	if !strings.Contains(verOK.PRBody, "Monotonic Ratchet Delta") {
		t.Fatalf("PR body missing delta table")
	}

	// Advance pr-01 -> ceiling drops monotonically from 3 -> 1.
	updated, err := eng.AdvanceSlice(ctx, engine.AdvanceSliceInput{
		Slug:     "zero-scripts",
		SliceID:  "pr-01",
		PRNumber: 101,
	})
	if err != nil {
		t.Fatalf("AdvanceSlice pr-01 failed: %v", err)
	}
	if updated.Ratchet.CurrentCeiling != 1 || updated.Status != core.CampaignActive {
		t.Fatalf("expected ceiling=1 active, got ceiling=%d status=%s", updated.Ratchet.CurrentCeiling, updated.Status)
	}

	// Delete final script and advance pr-02 -> campaign completes at 0.
	_ = os.Remove(filepath.Join(repo, "scripts", "nested", "c.sh"))
	completed, err := eng.AdvanceSlice(ctx, engine.AdvanceSliceInput{
		Slug:     "zero-scripts",
		SliceID:  "pr-02",
		PRNumber: 102,
	})
	if err != nil {
		t.Fatalf("AdvanceSlice pr-02 failed: %v", err)
	}
	if completed.Ratchet.CurrentCeiling != 0 || completed.Status != core.CampaignCompleted {
		t.Fatalf("expected completed at ceiling 0, got ceiling=%d status=%s", completed.Ratchet.CurrentCeiling, completed.Status)
	}

	st, err := eng.Status(ctx, "zero-scripts")
	if err != nil {
		t.Fatalf("Status failed: %v", err)
	}
	if st.ProgressPercent != 100 || st.MergedSlices != 2 {
		t.Fatalf("expected 100%% and 2 merged slices, got %+v", st)
	}
}

func TestRegexAndCommandMetrics(t *testing.T) {
	ctx := context.Background()
	repo := setupFixtureRepo(t)
	eng := engine.New(repo)

	c1, err := eng.Init(ctx, engine.InitInput{
		Slug:  "remove-legacy-call",
		Title: "Remove LEGACY_CALL",
		Goal:  "Eliminate all LEGACY_CALL references.",
		Ratchet: core.RatchetSpec{
			Name:    "legacy-calls",
			Kind:    core.MetricRegexMatches,
			Include: []string{"src/**"},
			Pattern: `LEGACY_CALL\(`,
			Target:  0,
		},
		Slices: []core.Slice{{ID: "pr-01", Phase: "P1", Title: "Remove", Goal: "Remove", ExpectedCeiling: 0}},
	})
	if err != nil {
		t.Fatalf("Init regex failed: %v", err)
	}
	if c1.Ratchet.Baseline != 1 {
		t.Fatalf("expected regex baseline 1, got %d", c1.Ratchet.Baseline)
	}

	c2, err := eng.Init(ctx, engine.InitInput{
		Slug:  "custom-cmd",
		Title: "Custom Command Metric",
		Goal:  "Track count from custom shell command.",
		Ratchet: core.RatchetSpec{
			Name:    "cmd-count",
			Kind:    core.MetricCommand,
			Command: "echo 7",
			Target:  0,
		},
		Slices: []core.Slice{{ID: "pr-01", Phase: "P1", Title: "Zero", Goal: "Zero", ExpectedCeiling: 0}},
	})
	if err != nil {
		t.Fatalf("Init command metric failed: %v", err)
	}
	if c2.Ratchet.Baseline != 7 {
		t.Fatalf("expected command baseline 7, got %d", c2.Ratchet.Baseline)
	}
}
