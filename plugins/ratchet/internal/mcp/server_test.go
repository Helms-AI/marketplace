package mcp_test

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/Helms-AI/ratchet/internal/mcp"
)

func TestMCPStdioRoundTrip(t *testing.T) {
	repo := t.TempDir()
	srv := mcp.NewServer(repo)

	reqs := []string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"ratchet_list","arguments":{}}}`,
	}

	in := strings.NewReader(strings.Join(reqs, "\n") + "\n")
	var out bytes.Buffer
	if err := srv.ServeStdio(context.Background(), in, &out); err != nil {
		t.Fatalf("ServeStdio failed: %v", err)
	}

	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 3 {
		t.Fatalf("expected 3 responses (notification produces none), got %d: %s", len(lines), out.String())
	}

	var listResp mcp.Response
	if err := json.Unmarshal([]byte(lines[1]), &listResp); err != nil {
		t.Fatalf("unmarshal tools/list response: %v", err)
	}
	if listResp.Error != nil {
		t.Fatalf("unexpected error in tools/list: %+v", listResp.Error)
	}
	resMap, ok := listResp.Result.(map[string]any)
	if !ok {
		t.Fatalf("expected map result, got %T", listResp.Result)
	}
	tools, ok := resMap["tools"].([]any)
	if !ok || len(tools) != 8 {
		t.Fatalf("expected 8 MCP tools, got %d", len(tools))
	}
}
