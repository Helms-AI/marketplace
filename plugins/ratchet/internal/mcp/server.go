package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/Helms-AI/ratchet/internal/core"
	"github.com/Helms-AI/ratchet/internal/engine"
)

const (
	ProtocolVersion = "2024-11-05"
	ServerName      = "ratchet"
	ServerVersion   = "0.1.0"
)

// Request is an incoming JSON-RPC 2.0 request.
type Request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

// Response is an outgoing JSON-RPC 2.0 response.
type Response struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Result  any             `json:"result,omitempty"`
	Error   *RPCError       `json:"error,omitempty"`
}

// RPCError represents a JSON-RPC 2.0 error object.
type RPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// ToolDefinition describes an MCP tool for tools/list.
type ToolDefinition struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
}

// Server serves Ratchet engine operations over MCP stdio JSON-RPC 2.0.
type Server struct {
	defaultRepo string
	tools       []ToolDefinition
}

// NewServer creates an MCP server defaulting to defaultRepo when repo_dir is omitted.
func NewServer(defaultRepo string) *Server {
	return &Server{
		defaultRepo: defaultRepo,
		tools:       defaultTools(),
	}
}

// ServeStdio reads newline-delimited JSON-RPC messages from in and writes responses to out.
func (s *Server) ServeStdio(ctx context.Context, in io.Reader, out io.Writer) error {
	scanner := bufio.NewScanner(in)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	enc := json.NewEncoder(out)

	for scanner.Scan() {
		if err := ctx.Err(); err != nil {
			return err
		}
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}
		var req Request
		if err := json.Unmarshal(line, &req); err != nil {
			_ = enc.Encode(Response{
				JSONRPC: "2.0",
				Error:   &RPCError{Code: -32700, Message: fmt.Sprintf("parse error: %v", err)},
			})
			continue
		}
		// Notifications have no ID and receive no response.
		if len(req.ID) == 0 || string(req.ID) == "null" {
			continue
		}
		resp := s.Handle(ctx, req)
		if err := enc.Encode(resp); err != nil {
			return err
		}
	}
	return scanner.Err()
}

// Handle dispatches a single JSON-RPC 2.0 request.
func (s *Server) Handle(ctx context.Context, req Request) Response {
	switch req.Method {
	case "initialize":
		return Response{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"protocolVersion": ProtocolVersion,
				"capabilities": map[string]any{
					"tools": map[string]any{},
				},
				"serverInfo": map[string]any{
					"name":    ServerName,
					"version": ServerVersion,
				},
			},
		}
	case "ping":
		return Response{JSONRPC: "2.0", ID: req.ID, Result: map[string]any{}}
	case "tools/list":
		return Response{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  map[string]any{"tools": s.tools},
		}
	case "tools/call":
		return s.handleToolCall(ctx, req)
	default:
		return Response{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error:   &RPCError{Code: -32601, Message: fmt.Sprintf("method not found: %s", req.Method)},
		}
	}
}

type toolCallParams struct {
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
}

func (s *Server) handleToolCall(ctx context.Context, req Request) Response {
	var params toolCallParams
	if err := json.Unmarshal(req.Params, &params); err != nil {
		return Response{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error:   &RPCError{Code: -32602, Message: fmt.Sprintf("invalid params: %v", err)},
		}
	}

	result, err := s.dispatchTool(ctx, params.Name, params.Arguments)
	if err != nil {
		return Response{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"isError": true,
				"content": []map[string]any{
					{"type": "text", "text": err.Error()},
				},
			},
		}
	}

	payload, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return Response{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error:   &RPCError{Code: -32603, Message: fmt.Sprintf("marshal result: %v", err)},
		}
	}

	return Response{
		JSONRPC: "2.0",
		ID:      req.ID,
		Result: map[string]any{
			"content": []map[string]any{
				{"type": "text", "text": string(payload)},
			},
		},
	}
}

func (s *Server) resolveRepo(override string) string {
	if override != "" {
		return override
	}
	if s.defaultRepo != "" {
		return s.defaultRepo
	}
	wd, _ := os.Getwd()
	return wd
}

func (s *Server) dispatchTool(ctx context.Context, name string, rawArgs json.RawMessage) (any, error) {
	switch name {
	case "ratchet_init":
		var args struct {
			RepoDir string `json:"repo_dir"`
			engine.InitInput
		}
		if err := json.Unmarshal(rawArgs, &args); err != nil {
			return nil, err
		}
		return engine.New(s.resolveRepo(args.RepoDir)).Init(ctx, args.InitInput)

	case "ratchet_check":
		var args struct {
			RepoDir string `json:"repo_dir"`
			Slug    string `json:"slug"`
		}
		if len(rawArgs) > 0 {
			if err := json.Unmarshal(rawArgs, &args); err != nil {
				return nil, err
			}
		}
		results, passed, err := engine.New(s.resolveRepo(args.RepoDir)).Check(ctx, args.Slug)
		if err != nil {
			return nil, err
		}
		return map[string]any{"passed": passed, "results": results}, nil

	case "ratchet_next_brief":
		var args struct {
			RepoDir string `json:"repo_dir"`
			Slug    string `json:"slug"`
		}
		if err := json.Unmarshal(rawArgs, &args); err != nil {
			return nil, err
		}
		return engine.New(s.resolveRepo(args.RepoDir)).NextBrief(args.Slug)

	case "ratchet_start_slice":
		var args struct {
			RepoDir string `json:"repo_dir"`
			engine.StartSliceInput
		}
		if err := json.Unmarshal(rawArgs, &args); err != nil {
			return nil, err
		}
		return engine.New(s.resolveRepo(args.RepoDir)).StartSlice(args.StartSliceInput)

	case "ratchet_verify_slice":
		var args struct {
			RepoDir string `json:"repo_dir"`
			Slug    string `json:"slug"`
			SliceID string `json:"sliceId"`
		}
		if err := json.Unmarshal(rawArgs, &args); err != nil {
			return nil, err
		}
		return engine.New(s.resolveRepo(args.RepoDir)).VerifySlice(ctx, args.Slug, args.SliceID)

	case "ratchet_advance_slice":
		var args struct {
			RepoDir string `json:"repo_dir"`
			engine.AdvanceSliceInput
		}
		if err := json.Unmarshal(rawArgs, &args); err != nil {
			return nil, err
		}
		return engine.New(s.resolveRepo(args.RepoDir)).AdvanceSlice(ctx, args.AdvanceSliceInput)

	case "ratchet_status":
		var args struct {
			RepoDir string `json:"repo_dir"`
			Slug    string `json:"slug"`
		}
		if err := json.Unmarshal(rawArgs, &args); err != nil {
			return nil, err
		}
		return engine.New(s.resolveRepo(args.RepoDir)).Status(ctx, args.Slug)

	case "ratchet_list":
		var args struct {
			RepoDir string `json:"repo_dir"`
		}
		if len(rawArgs) > 0 {
			if err := json.Unmarshal(rawArgs, &args); err != nil {
				return nil, err
			}
		}
		list, err := engine.New(s.resolveRepo(args.RepoDir)).List()
		if err != nil {
			return nil, err
		}
		if list == nil {
			list = []*core.Campaign{}
		}
		return map[string]any{"campaigns": list}, nil

	default:
		return nil, fmt.Errorf("unknown tool: %s", name)
	}
}

func defaultTools() []ToolDefinition {
	repoProp := map[string]any{
		"type":        "string",
		"description": "Absolute path to the target git repository (defaults to current working directory).",
	}
	return []ToolDefinition{
		{
			Name:        "ratchet_init",
			Description: "Initialize a new Ratchet campaign under .ratchet/<slug>.json, measure the live baseline metric, auto-detect repo adapters, and persist the phased PR slices.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"repo_dir":           repoProp,
					"slug":               map[string]any{"type": "string", "description": "Lowercase kebab-case campaign slug."},
					"title":              map[string]any{"type": "string", "description": "Human-readable campaign title."},
					"goal":               map[string]any{"type": "string", "description": "High-level refactoring or consolidation goal."},
					"targetArchitecture": map[string]any{"type": "string", "description": "Target architecture summary."},
					"decisions":          map[string]any{"type": "array", "items": map[string]any{"type": "object"}},
					"ratchet":            map[string]any{"type": "object", "description": "RatchetSpec (name, kind: glob_count|regex_files|regex_matches|command, include, exclude, pattern, command, target)."},
					"slices":             map[string]any{"type": "array", "items": map[string]any{"type": "object"}},
					"verifyCommands":     map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
				},
				"required": []string{"slug", "title", "goal", "ratchet", "slices"},
			},
		},
		{
			Name:        "ratchet_check",
			Description: "Evaluate one Ratchet campaign (by slug) or all active campaigns in .ratchet/ against their monotonic ceilings.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"repo_dir": repoProp,
					"slug":     map[string]any{"type": "string", "description": "Optional campaign slug; omit to check all active campaigns."},
				},
			},
		},
		{
			Name:        "ratchet_next_brief",
			Description: "Return the next pending/in-progress PR slice, canonical worktree path, branch name, and deterministic 5-step atomic Replace-and-Delete worker brief.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"repo_dir": repoProp,
					"slug":     map[string]any{"type": "string"},
				},
				"required": []string{"slug"},
			},
		},
		{
			Name:        "ratchet_start_slice",
			Description: "Mark a campaign slice as in_progress and record its assigned worker, branch, and canonical worktree path.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"repo_dir":     repoProp,
					"slug":         map[string]any{"type": "string"},
					"sliceId":      map[string]any{"type": "string"},
					"workerName":   map[string]any{"type": "string"},
					"branch":       map[string]any{"type": "string"},
					"worktreePath": map[string]any{"type": "string"},
				},
				"required": []string{"slug", "sliceId"},
			},
		},
		{
			Name:        "ratchet_verify_slice",
			Description: "Verify that a slice met its expected ratchet ceiling and deleted all legacy paths, and render a standardized PR body with the ratchet delta table.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"repo_dir": repoProp,
					"slug":     map[string]any{"type": "string"},
					"sliceId":  map[string]any{"type": "string"},
				},
				"required": []string{"slug", "sliceId"},
			},
		},
		{
			Name:        "ratchet_advance_slice",
			Description: "Mark a slice as merged, lower the campaign's monotonic ratchet ceiling to the new actual value, and mark the campaign completed when target is reached.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"repo_dir": repoProp,
					"slug":     map[string]any{"type": "string"},
					"sliceId":  map[string]any{"type": "string"},
					"prNumber": map[string]any{"type": "integer"},
					"prUrl":    map[string]any{"type": "string"},
				},
				"required": []string{"slug", "sliceId"},
			},
		},
		{
			Name:        "ratchet_status",
			Description: "Inspect live burndown progress, slice statuses, and next action for a Ratchet campaign.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"repo_dir": repoProp,
					"slug":     map[string]any{"type": "string"},
				},
				"required": []string{"slug"},
			},
		},
		{
			Name:        "ratchet_list",
			Description: "List all Ratchet campaigns stored under .ratchet/ in the repository.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"repo_dir": repoProp,
				},
			},
		},
	}
}
