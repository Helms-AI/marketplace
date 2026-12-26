package core

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"time"
)

// MetricKind defines the supported monotonic ratchet measurement strategies.
type MetricKind string

const (
	MetricGlobCount    MetricKind = "glob_count"
	MetricRegexFiles   MetricKind = "regex_files"
	MetricRegexMatches MetricKind = "regex_matches"
	MetricCommand      MetricKind = "command"
)

// SliceStatus tracks the lifecycle state of a single atomic PR slice.
type SliceStatus string

const (
	SlicePending    SliceStatus = "pending"
	SliceInProgress SliceStatus = "in_progress"
	SlicePROpen     SliceStatus = "pr_open"
	SliceMerged     SliceStatus = "merged"
	SliceSkipped    SliceStatus = "skipped"
)

// CampaignStatus tracks the lifecycle state of a ratchet campaign.
type CampaignStatus string

const (
	CampaignActive    CampaignStatus = "active"
	CampaignPaused    CampaignStatus = "paused"
	CampaignCompleted CampaignStatus = "completed"
)

// Decision records a locked-in architectural choice from the planning interview.
type Decision struct {
	Topic     string `json:"topic"`
	Choice    string `json:"choice"`
	Rationale string `json:"rationale,omitempty"`
}

// RatchetSpec defines how the monotonic debt metric is measured and enforced.
type RatchetSpec struct {
	Name        string     `json:"name"`
	Kind        MetricKind `json:"kind"`
	Description string     `json:"description,omitempty"`
	// Paths / globs relative to repo root (for glob_count, regex_files, regex_matches).
	Include []string `json:"include,omitempty"`
	Exclude []string `json:"exclude,omitempty"`
	// Pattern is a Go regexp (for regex_files, regex_matches).
	Pattern string `json:"pattern,omitempty"`
	// Command is executed via sh -c when Kind == command and must print an integer on its last non-empty line.
	Command string `json:"command,omitempty"`

	Baseline       int `json:"baseline"`
	CurrentCeiling int `json:"currentCeiling"`
	Target         int `json:"target"`
}

// RepoAdapter stores auto-detected repository conventions and tool integrations.
type RepoAdapter struct {
	RepoName             string   `json:"repoName"`
	BaseBranch           string   `json:"baseBranch"`
	WorktreeRoot         string   `json:"worktreeRoot"`
	WorktreeProvider     string   `json:"worktreeProvider"`
	VerifyCommands       []string `json:"verifyCommands"`
	HasWorkshopDev       bool     `json:"hasWorkshopDev"`
	HasNorthstar         bool     `json:"hasNorthstar"`
	HasRulebook          bool     `json:"hasRulebook"`
	PostMergeCommand     string   `json:"postMergeCommand,omitempty"`
	RuleFilesToUpdate    []string `json:"ruleFilesToUpdate,omitempty"`
}

// Slice represents one atomic, CI-gated PR in a ratchet campaign.
type Slice struct {
	ID              string      `json:"id"`
	Phase           string      `json:"phase"`
	Title           string      `json:"title"`
	Goal            string      `json:"goal"`
	Scope           []string    `json:"scope"`
	DeletePaths     []string    `json:"deletePaths,omitempty"`
	ExpectedCeiling int         `json:"expectedCeiling"`
	Status          SliceStatus `json:"status"`
	Branch          string      `json:"branch,omitempty"`
	WorktreePath    string      `json:"worktreePath,omitempty"`
	WorkerName      string      `json:"workerName,omitempty"`
	PRNumber        int         `json:"prNumber,omitempty"`
	PRURL           string      `json:"prUrl,omitempty"`
	ActualAfter     *int        `json:"actualAfter,omitempty"`
	StartedAt       *time.Time  `json:"startedAt,omitempty"`
	MergedAt        *time.Time  `json:"mergedAt,omitempty"`
}

// Campaign is the canonical on-disk state for a ratchet refactoring/consolidation loop.
type Campaign struct {
	SchemaVersion      string         `json:"schemaVersion"`
	Slug               string         `json:"slug"`
	Title              string         `json:"title"`
	Goal               string         `json:"goal"`
	TargetArchitecture string         `json:"targetArchitecture,omitempty"`
	Status             CampaignStatus `json:"status"`
	Decisions          []Decision     `json:"decisions,omitempty"`
	Ratchet            RatchetSpec    `json:"ratchet"`
	Adapter            RepoAdapter    `json:"adapter"`
	Slices             []Slice        `json:"slices"`
	CreatedAt          time.Time      `json:"createdAt"`
	UpdatedAt          time.Time      `json:"updatedAt"`
}

// MetricResult captures a single evaluation of a RatchetSpec.
type MetricResult struct {
	Actual  int      `json:"actual"`
	Matches []string `json:"matches,omitempty"`
}

// CheckResult reports whether a campaign satisfies its monotonic ceiling.
type CheckResult struct {
	Slug           string   `json:"slug"`
	MetricName     string   `json:"metricName"`
	Passed         bool     `json:"passed"`
	Baseline       int      `json:"baseline"`
	CurrentCeiling int      `json:"currentCeiling"`
	Target         int      `json:"target"`
	Actual         int      `json:"actual"`
	DeltaFromStart int      `json:"deltaFromStart"`
	CanLowerTo     *int     `json:"canLowerTo,omitempty"`
	SampleMatches  []string `json:"sampleMatches,omitempty"`
	Error          string   `json:"error,omitempty"`
}

// Command is a type-erased command executable by the CLI or MCP layer.
type Command interface {
	Name() string
	Summary() string
	ExecuteJSON(ctx context.Context, rawArgs json.RawMessage) (any, error)
}

// TypedCommand enforces explicit named input and output contracts via Go generics.
type TypedCommand[TArgs any, TResult any] struct {
	CommandName    string
	CommandSummary string
	Handler        func(ctx context.Context, args TArgs) (TResult, error)
}

func (c TypedCommand[TArgs, TResult]) Name() string    { return c.CommandName }
func (c TypedCommand[TArgs, TResult]) Summary() string { return c.CommandSummary }

func (c TypedCommand[TArgs, TResult]) ExecuteJSON(ctx context.Context, rawArgs json.RawMessage) (any, error) {
	var args TArgs
	if len(rawArgs) > 0 && string(rawArgs) != "null" {
		if err := json.Unmarshal(rawArgs, &args); err != nil {
			return nil, fmt.Errorf("invalid arguments for %s: %w", c.CommandName, err)
		}
	}
	return c.Handler(ctx, args)
}

// Registry maps command names to typed handlers.
type Registry struct {
	commands map[string]Command
}

// NewRegistry creates an empty command registry.
func NewRegistry() *Registry {
	return &Registry{commands: make(map[string]Command)}
}

// Register adds a command to the registry.
func (r *Registry) Register(cmd Command) {
	r.commands[cmd.Name()] = cmd
}

// Lookup finds a registered command by name.
func (r *Registry) Lookup(name string) (Command, bool) {
	cmd, ok := r.commands[name]
	return cmd, ok
}

// Names returns all registered command names in sorted order.
func (r *Registry) Names() []string {
	out := make([]string, 0, len(r.commands))
	for k := range r.commands {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
