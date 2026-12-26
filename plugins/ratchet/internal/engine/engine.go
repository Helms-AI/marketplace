package engine

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/Helms-AI/ratchet/internal/core"
	"github.com/Helms-AI/ratchet/internal/metrics"
)

// Engine is the central Facade coordinating campaign storage, metric evaluation,
// brief rendering, and monotonic ratchet transitions.
type Engine struct {
	repoRoot string
	store    *core.Store
	metrics  *metrics.Registry
	now      func() time.Time
}

// New creates an Engine rooted at repoRoot.
func New(repoRoot string) *Engine {
	return &Engine{
		repoRoot: repoRoot,
		store:    core.NewStore(repoRoot),
		metrics:  metrics.NewDefaultRegistry(),
		now:      func() time.Time { return time.Now().UTC() },
	}
}

// InitInput declares the explicit contract for creating a new ratchet campaign.
type InitInput struct {
	Slug               string           `json:"slug"`
	Title              string           `json:"title"`
	Goal               string           `json:"goal"`
	TargetArchitecture string           `json:"targetArchitecture,omitempty"`
	Decisions          []core.Decision  `json:"decisions,omitempty"`
	Ratchet            core.RatchetSpec `json:"ratchet"`
	Slices             []core.Slice     `json:"slices"`
	VerifyCommands     []string         `json:"verifyCommands,omitempty"`
}

// Init creates and persists a new campaign with a live-measured baseline.
func (e *Engine) Init(ctx context.Context, in InitInput) (*core.Campaign, error) {
	if err := core.ValidateSlug(in.Slug); err != nil {
		return nil, err
	}
	if in.Title == "" || in.Goal == "" {
		return nil, errors.New("title and goal are required")
	}
	if in.Ratchet.Name == "" || in.Ratchet.Kind == "" {
		return nil, errors.New("ratchet.name and ratchet.kind are required")
	}

	measured, err := e.metrics.Evaluate(ctx, e.repoRoot, in.Ratchet)
	if err != nil {
		return nil, fmt.Errorf("measure baseline metric: %w", err)
	}

	spec := in.Ratchet
	spec.Baseline = measured.Actual
	spec.CurrentCeiling = measured.Actual

	adapter := core.DetectRepoAdapter(e.repoRoot)
	if len(in.VerifyCommands) > 0 {
		adapter.VerifyCommands = in.VerifyCommands
	}

	slices := make([]core.Slice, len(in.Slices))
	for i, s := range in.Slices {
		if s.ID == "" {
			s.ID = fmt.Sprintf("pr-%02d", i+1)
		}
		if s.Status == "" {
			s.Status = core.SlicePending
		}
		slices[i] = s
	}

	now := e.now()
	campaign := &core.Campaign{
		SchemaVersion:      core.SchemaVersionV1,
		Slug:               in.Slug,
		Title:              in.Title,
		Goal:               in.Goal,
		TargetArchitecture: in.TargetArchitecture,
		Status:             core.CampaignActive,
		Decisions:          in.Decisions,
		Ratchet:            spec,
		Adapter:            adapter,
		Slices:             slices,
		CreatedAt:          now,
		UpdatedAt:          now,
	}

	if err := e.store.Save(campaign); err != nil {
		return nil, err
	}
	return campaign, nil
}

// Check evaluates a single campaign (if slug != "") or all campaigns in .ratchet/.
func (e *Engine) Check(ctx context.Context, slug string) ([]core.CheckResult, bool, error) {
	var campaigns []*core.Campaign
	if slug != "" {
		c, err := e.store.Load(slug)
		if err != nil {
			return nil, false, err
		}
		campaigns = []*core.Campaign{c}
	} else {
		list, err := e.store.List()
		if err != nil {
			return nil, false, err
		}
		campaigns = list
	}

	results := make([]core.CheckResult, 0, len(campaigns))
	allPassed := true
	for _, c := range campaigns {
		if c.Status == core.CampaignPaused {
			continue
		}
		m, err := e.metrics.Evaluate(ctx, e.repoRoot, c.Ratchet)
		if err != nil {
			allPassed = false
			results = append(results, core.CheckResult{
				Slug:           c.Slug,
				MetricName:     c.Ratchet.Name,
				Passed:         false,
				Baseline:       c.Ratchet.Baseline,
				CurrentCeiling: c.Ratchet.CurrentCeiling,
				Target:         c.Ratchet.Target,
				Error:          err.Error(),
			})
			continue
		}
		passed := m.Actual <= c.Ratchet.CurrentCeiling
		if !passed {
			allPassed = false
		}
		var canLower *int
		if m.Actual < c.Ratchet.CurrentCeiling {
			v := m.Actual
			canLower = &v
		}
		results = append(results, core.CheckResult{
			Slug:           c.Slug,
			MetricName:     c.Ratchet.Name,
			Passed:         passed,
			Baseline:       c.Ratchet.Baseline,
			CurrentCeiling: c.Ratchet.CurrentCeiling,
			Target:         c.Ratchet.Target,
			Actual:         m.Actual,
			DeltaFromStart: m.Actual - c.Ratchet.Baseline,
			CanLowerTo:     canLower,
			SampleMatches:  m.Matches,
		})
	}
	return results, allPassed, nil
}

// NextBriefOutput returns the next pending slice and its deterministic worker brief.
type NextBriefOutput struct {
	Slug         string      `json:"slug"`
	HasNext      bool        `json:"hasNext"`
	Slice        *core.Slice `json:"slice,omitempty"`
	WorktreePath string      `json:"worktreePath,omitempty"`
	Branch       string      `json:"branch,omitempty"`
	Brief        string      `json:"brief,omitempty"`
	Message      string      `json:"message,omitempty"`
}

// NextBrief locates the first pending (or in-progress) slice and renders its worker brief.
func (e *Engine) NextBrief(slug string) (NextBriefOutput, error) {
	c, err := e.store.Load(slug)
	if err != nil {
		return NextBriefOutput{}, err
	}
	for i := range c.Slices {
		s := c.Slices[i]
		if s.Status == core.SlicePending || s.Status == core.SliceInProgress {
			wt, br, brief := RenderWorkerBrief(c, s)
			return NextBriefOutput{
				Slug:         c.Slug,
				HasNext:      true,
				Slice:        &s,
				WorktreePath: wt,
				Branch:       br,
				Brief:        brief,
			}, nil
		}
	}
	return NextBriefOutput{
		Slug:    c.Slug,
		HasNext: false,
		Message: "All slices are complete or skipped.",
	}, nil
}

// StartSliceInput marks a slice in_progress with its assigned worktree and worker.
type StartSliceInput struct {
	Slug         string `json:"slug"`
	SliceID      string `json:"sliceId"`
	WorkerName   string `json:"workerName,omitempty"`
	Branch       string `json:"branch,omitempty"`
	WorktreePath string `json:"worktreePath,omitempty"`
}

// StartSlice transitions a slice to in_progress and persists it.
func (e *Engine) StartSlice(in StartSliceInput) (*core.Slice, error) {
	c, err := e.store.Load(in.Slug)
	if err != nil {
		return nil, err
	}
	idx := findSliceIndex(c, in.SliceID)
	if idx < 0 {
		return nil, fmt.Errorf("slice %q not found in campaign %q", in.SliceID, in.Slug)
	}
	wt, br, _ := RenderWorkerBrief(c, c.Slices[idx])
	if in.WorktreePath != "" {
		wt = in.WorktreePath
	}
	if in.Branch != "" {
		br = in.Branch
	}
	now := e.now()
	c.Slices[idx].Status = core.SliceInProgress
	c.Slices[idx].WorktreePath = wt
	c.Slices[idx].Branch = br
	c.Slices[idx].WorkerName = in.WorkerName
	c.Slices[idx].StartedAt = &now
	c.UpdatedAt = now
	if err := e.store.Save(c); err != nil {
		return nil, err
	}
	s := c.Slices[idx]
	return &s, nil
}

// VerifySliceOutput reports whether a slice met its ratchet ceiling and deleted all legacy paths.
type VerifySliceOutput struct {
	Slug              string   `json:"slug"`
	SliceID           string   `json:"sliceId"`
	Passed            bool     `json:"passed"`
	Actual            int      `json:"actual"`
	ExpectedCeiling   int      `json:"expectedCeiling"`
	PreviousCeiling   int      `json:"previousCeiling"`
	RemainingDelete   []string `json:"remainingDeletePaths,omitempty"`
	PRBody            string   `json:"prBody"`
	FailureReason     string   `json:"failureReason,omitempty"`
}

// VerifySlice checks a slice's ratchet reduction and legacy deletions and generates a PR body.
func (e *Engine) VerifySlice(ctx context.Context, slug, sliceID string) (VerifySliceOutput, error) {
	c, err := e.store.Load(slug)
	if err != nil {
		return VerifySliceOutput{}, err
	}
	idx := findSliceIndex(c, sliceID)
	if idx < 0 {
		return VerifySliceOutput{}, fmt.Errorf("slice %q not found in campaign %q", sliceID, slug)
	}
	slice := c.Slices[idx]

	m, err := e.metrics.Evaluate(ctx, e.repoRoot, c.Ratchet)
	if err != nil {
		return VerifySliceOutput{}, err
	}

	var remaining []string
	deletedCount := 0
	for _, p := range slice.DeletePaths {
		if _, statErr := os.Stat(filepath.Join(e.repoRoot, p)); statErr == nil {
			remaining = append(remaining, p)
		} else {
			deletedCount++
		}
	}

	passed := m.Actual <= slice.ExpectedCeiling && len(remaining) == 0
	var reason string
	if m.Actual > slice.ExpectedCeiling {
		reason = fmt.Sprintf("ratchet metric %s is %d, exceeds slice expected ceiling %d", c.Ratchet.Name, m.Actual, slice.ExpectedCeiling)
	} else if len(remaining) > 0 {
		reason = fmt.Sprintf("%d legacy deletePath(s) still exist: %v", len(remaining), remaining)
	}

	return VerifySliceOutput{
		Slug:            c.Slug,
		SliceID:         slice.ID,
		Passed:          passed,
		Actual:          m.Actual,
		ExpectedCeiling: slice.ExpectedCeiling,
		PreviousCeiling: c.Ratchet.CurrentCeiling,
		RemainingDelete: remaining,
		PRBody:          RenderPRBody(c, slice, m.Actual, deletedCount),
		FailureReason:   reason,
	}, nil
}

// AdvanceSliceInput records a merged PR and lowers the monotonic ratchet ceiling.
type AdvanceSliceInput struct {
	Slug     string `json:"slug"`
	SliceID  string `json:"sliceId"`
	PRNumber int    `json:"prNumber,omitempty"`
	PRURL    string `json:"prUrl,omitempty"`
}

// AdvanceSlice marks a slice merged, lowers the campaign ceiling monotonically, and completes the campaign if done.
func (e *Engine) AdvanceSlice(ctx context.Context, in AdvanceSliceInput) (*core.Campaign, error) {
	c, err := e.store.Load(in.Slug)
	if err != nil {
		return nil, err
	}
	idx := findSliceIndex(c, in.SliceID)
	if idx < 0 {
		return nil, fmt.Errorf("slice %q not found in campaign %q", in.SliceID, in.Slug)
	}

	m, err := e.metrics.Evaluate(ctx, e.repoRoot, c.Ratchet)
	if err != nil {
		return nil, err
	}
	if m.Actual > c.Ratchet.CurrentCeiling {
		return nil, fmt.Errorf("cannot advance: metric %s regressed (%d > current ceiling %d)", c.Ratchet.Name, m.Actual, c.Ratchet.CurrentCeiling)
	}

	now := e.now()
	actual := m.Actual
	c.Slices[idx].Status = core.SliceMerged
	c.Slices[idx].PRNumber = in.PRNumber
	c.Slices[idx].PRURL = in.PRURL
	c.Slices[idx].ActualAfter = &actual
	c.Slices[idx].MergedAt = &now

	// Monotonic reduction: ceiling only ever moves downward.
	if actual < c.Ratchet.CurrentCeiling {
		c.Ratchet.CurrentCeiling = actual
	}

	allDone := true
	for _, s := range c.Slices {
		if s.Status != core.SliceMerged && s.Status != core.SliceSkipped {
			allDone = false
			break
		}
	}
	if allDone && c.Ratchet.CurrentCeiling <= c.Ratchet.Target {
		c.Status = core.CampaignCompleted
	}
	c.UpdatedAt = now

	if err := e.store.Save(c); err != nil {
		return nil, err
	}
	return c, nil
}

// StatusOutput summarizes a campaign's live burndown and slice progress.
type StatusOutput struct {
	Campaign        *core.Campaign   `json:"campaign"`
	LiveCheck       core.CheckResult `json:"liveCheck"`
	MergedSlices    int              `json:"mergedSlices"`
	TotalSlices     int              `json:"totalSlices"`
	ProgressPercent int              `json:"progressPercent"`
	NextSliceID     string           `json:"nextSliceId,omitempty"`
}

// Status loads a campaign and evaluates its live ratchet status.
func (e *Engine) Status(ctx context.Context, slug string) (StatusOutput, error) {
	c, err := e.store.Load(slug)
	if err != nil {
		return StatusOutput{}, err
	}
	checks, _, err := e.Check(ctx, slug)
	if err != nil {
		return StatusOutput{}, err
	}
	var live core.CheckResult
	if len(checks) > 0 {
		live = checks[0]
	}

	merged := 0
	nextID := ""
	for _, s := range c.Slices {
		if s.Status == core.SliceMerged {
			merged++
		} else if nextID == "" && (s.Status == core.SlicePending || s.Status == core.SliceInProgress) {
			nextID = s.ID
		}
	}

	pct := 100
	span := c.Ratchet.Baseline - c.Ratchet.Target
	if span > 0 {
		reduced := c.Ratchet.Baseline - live.Actual
		if reduced < 0 {
			reduced = 0
		}
		pct = (reduced * 100) / span
		if pct > 100 {
			pct = 100
		}
	}

	return StatusOutput{
		Campaign:        c,
		LiveCheck:       live,
		MergedSlices:    merged,
		TotalSlices:     len(c.Slices),
		ProgressPercent: pct,
		NextSliceID:     nextID,
	}, nil
}

// List returns all campaigns in .ratchet/.
func (e *Engine) List() ([]*core.Campaign, error) {
	return e.store.List()
}

func findSliceIndex(c *core.Campaign, sliceID string) int {
	for i, s := range c.Slices {
		if s.ID == sliceID {
			return i
		}
	}
	return -1
}
