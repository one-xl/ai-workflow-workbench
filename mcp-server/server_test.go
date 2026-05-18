package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestToolDefinitions_Count(t *testing.T) {
	tools := toolDefinitions()
	if len(tools) != 29 {
		t.Errorf("expected 29 tools, got %d", len(tools))
	}
}

func TestToolDefinitions_AllHaveName(t *testing.T) {
	for _, tool := range toolDefinitions() {
		if tool.Name == "" {
			t.Error("tool has empty name")
		}
		if tool.Description == "" {
			t.Errorf("tool %s has empty description", tool.Name)
		}
	}
}

func TestMCPServer_Initialize(t *testing.T) {
	input := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05","capabilities":{},"clientInfo":{"name":"test"}}}`
	out := &bytes.Buffer{}
	server := NewMCPServer(nil, strings.NewReader(input+"\n"), out, false)
	if err := server.Run(); err != nil {
		t.Fatalf("run error: %v", err)
	}
	var resp JSONRPCResponse
	if err := json.Unmarshal(bytes.TrimSpace(out.Bytes()), &resp); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if resp.Error != nil {
		t.Fatalf("unexpected error: %s", resp.Error.Message)
	}
	raw, _ := json.Marshal(resp.Result)
	var result InitializeResult
	json.Unmarshal(raw, &result)
	if result.ProtocolVersion != "2024-11-05" {
		t.Errorf("expected protocol version 2024-11-05, got %s", result.ProtocolVersion)
	}
	if result.ServerInfo.Name != serverName {
		t.Errorf("expected server name %s, got %s", serverName, result.ServerInfo.Name)
	}
	if result.Capabilities.Tools == nil {
		t.Error("expected tools capability")
	}
	if result.Capabilities.Resources == nil {
		t.Error("expected resources capability")
	}
}

func TestMCPServer_ToolsList(t *testing.T) {
	input := `{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}`
	out := &bytes.Buffer{}
	server := NewMCPServer(nil, strings.NewReader(input+"\n"), out, false)
	if err := server.Run(); err != nil {
		t.Fatalf("run error: %v", err)
	}
	var resp JSONRPCResponse
	json.Unmarshal(bytes.TrimSpace(out.Bytes()), &resp)
	if resp.Error != nil {
		t.Fatalf("unexpected error: %s", resp.Error.Message)
	}
	raw, _ := json.Marshal(resp.Result)
	var result ListToolsResult
	json.Unmarshal(raw, &result)
	if len(result.Tools) != 29 {
		t.Errorf("expected 29 tools, got %d", len(result.Tools))
	}
	names := make(map[string]bool)
	for _, tool := range result.Tools {
		names[tool.Name] = true
	}
	for _, expected := range []string{"get_workflow_state", "list_workflow_nodes", "request_context", "write_node_output", "report_external_event", "package_delivery", "suggest_next_action", "get_node_detail", "run_quality_gate", "get_quality_gate", "list_quality_gate_issues", "rollback_node_output", "rollback_artifact", "get_delivery_artifacts", "run_contract_check", "workflow_entry", "create_workflow_from_prompt", "create_custom_workflow", "report_progress", "complete_node", "generate_agent_prompt", "create_connection_code", "exchange_connection_code"} {
		if !names[expected] {
			t.Errorf("missing expected tool: %s", expected)
		}
	}
}

func TestMCPServer_ResourcesList(t *testing.T) {
	input := `{"jsonrpc":"2.0","id":3,"method":"resources/list","params":{}}`
	out := &bytes.Buffer{}
	server := NewMCPServer(nil, strings.NewReader(input+"\n"), out, false)
	if err := server.Run(); err != nil {
		t.Fatalf("run error: %v", err)
	}
	var resp JSONRPCResponse
	json.Unmarshal(bytes.TrimSpace(out.Bytes()), &resp)
	raw, _ := json.Marshal(resp.Result)
	var result ListResourcesResult
	json.Unmarshal(raw, &result)
	if len(result.Resources) != 3 {
		t.Errorf("expected 3 resources, got %d", len(result.Resources))
	}
}

func TestMCPServer_Ping(t *testing.T) {
	input := `{"jsonrpc":"2.0","id":4,"method":"ping","params":{}}`
	out := &bytes.Buffer{}
	server := NewMCPServer(nil, strings.NewReader(input+"\n"), out, false)
	if err := server.Run(); err != nil {
		t.Fatalf("run error: %v", err)
	}
	var resp JSONRPCResponse
	json.Unmarshal(bytes.TrimSpace(out.Bytes()), &resp)
	if resp.Error != nil {
		t.Fatalf("unexpected error: %s", resp.Error.Message)
	}
}

func TestMCPServer_UnknownMethod(t *testing.T) {
	input := `{"jsonrpc":"2.0","id":5,"method":"unknown/method","params":{}}`
	out := &bytes.Buffer{}
	server := NewMCPServer(nil, strings.NewReader(input+"\n"), out, false)
	if err := server.Run(); err != nil {
		t.Fatalf("run error: %v", err)
	}
	var resp JSONRPCResponse
	json.Unmarshal(bytes.TrimSpace(out.Bytes()), &resp)
	if resp.Error == nil {
		t.Fatal("expected error for unknown method")
	}
	if resp.Error.Code != -32601 {
		t.Errorf("expected error code -32601, got %d", resp.Error.Code)
	}
}

func TestMCPServer_ToolCall_GetWorkflowState(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.URL.Path, "/state") {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer test-token" {
			t.Errorf("unexpected auth: %s", r.Header.Get("Authorization"))
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"code":0,"data":{"id":1,"title":"Test Workflow","status":"running","progress":50}}`)
	}))
	defer ts.Close()

	client := NewWorkbenchClient(ts.URL, "test-token", 10*time.Second)
	input := `{"jsonrpc":"2.0","id":6,"method":"tools/call","params":{"name":"get_workflow_state","arguments":{"workflow_id":"1"}}}`
	out := &bytes.Buffer{}
	server := NewMCPServer(client, strings.NewReader(input+"\n"), out, false)
	if err := server.Run(); err != nil {
		t.Fatalf("run error: %v", err)
	}
	var resp JSONRPCResponse
	json.Unmarshal(bytes.TrimSpace(out.Bytes()), &resp)
	if resp.Error != nil {
		t.Fatalf("unexpected error: %s", resp.Error.Message)
	}
	raw, _ := json.Marshal(resp.Result)
	var result CallToolResult
	json.Unmarshal(raw, &result)
	if result.IsError {
		t.Fatalf("tool returned error: %s", result.Content[0].Text)
	}
	if len(result.Content) == 0 {
		t.Fatal("expected content")
	}
	if !strings.Contains(result.Content[0].Text, "Test Workflow") {
		t.Errorf("expected workflow title in response, got: %s", result.Content[0].Text)
	}
}

func TestMCPServer_ToolCall_ListNodes(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"code":0,"data":{"nodes":[{"id":1,"title":"Node 1","status":"pending"}],"edges":[]}}`)
	}))
	defer ts.Close()

	client := NewWorkbenchClient(ts.URL, "test-token", 10*time.Second)
	input := `{"jsonrpc":"2.0","id":7,"method":"tools/call","params":{"name":"list_workflow_nodes","arguments":{"workflow_id":"1"}}}`
	out := &bytes.Buffer{}
	server := NewMCPServer(client, strings.NewReader(input+"\n"), out, false)
	server.Run()
	var resp JSONRPCResponse
	json.Unmarshal(bytes.TrimSpace(out.Bytes()), &resp)
	raw, _ := json.Marshal(resp.Result)
	var result CallToolResult
	json.Unmarshal(raw, &result)
	if result.IsError {
		t.Fatalf("tool returned error: %s", result.Content[0].Text)
	}
	if !strings.Contains(result.Content[0].Text, "Node 1") {
		t.Errorf("expected node title in response")
	}
}

func TestMCPServer_ToolCall_WriteNodeOutput(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			t.Errorf("expected POST, got %s", r.Method)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"code":0,"data":{"saved":true,"output_summary":"test summary"}}`)
	}))
	defer ts.Close()

	client := NewWorkbenchClient(ts.URL, "test-token", 10*time.Second)
	args := map[string]interface{}{
		"workflow_id":    "1",
		"node_id":        "5",
		"output":         "Generated content",
		"output_summary": "test summary",
	}
	argsJSON, _ := json.Marshal(args)
	input := fmt.Sprintf(`{"jsonrpc":"2.0","id":8,"method":"tools/call","params":{"name":"write_node_output","arguments":%s}}`, string(argsJSON))
	out := &bytes.Buffer{}
	server := NewMCPServer(client, strings.NewReader(input+"\n"), out, false)
	server.Run()
	var resp JSONRPCResponse
	json.Unmarshal(bytes.TrimSpace(out.Bytes()), &resp)
	raw, _ := json.Marshal(resp.Result)
	var result CallToolResult
	json.Unmarshal(raw, &result)
	if result.IsError {
		t.Fatalf("tool returned error: %s", result.Content[0].Text)
	}
	if !strings.Contains(result.Content[0].Text, "saved") {
		t.Errorf("expected saved in response")
	}
}

func TestMCPServer_ToolCall_MissingRequired(t *testing.T) {
	input := `{"jsonrpc":"2.0","id":9,"method":"tools/call","params":{"name":"get_workflow_state","arguments":{}}}`
	out := &bytes.Buffer{}
	server := NewMCPServer(nil, strings.NewReader(input+"\n"), out, false)
	server.Run()
	var resp JSONRPCResponse
	json.Unmarshal(bytes.TrimSpace(out.Bytes()), &resp)
	raw, _ := json.Marshal(resp.Result)
	var result CallToolResult
	json.Unmarshal(raw, &result)
	if !result.IsError {
		t.Error("expected error for missing workflow_id")
	}
}

func TestMCPServer_ToolCall_UnknownTool(t *testing.T) {
	input := `{"jsonrpc":"2.0","id":10,"method":"tools/call","params":{"name":"nonexistent_tool","arguments":{}}}`
	out := &bytes.Buffer{}
	server := NewMCPServer(nil, strings.NewReader(input+"\n"), out, false)
	server.Run()
	var resp JSONRPCResponse
	json.Unmarshal(bytes.TrimSpace(out.Bytes()), &resp)
	raw, _ := json.Marshal(resp.Result)
	var result CallToolResult
	json.Unmarshal(raw, &result)
	if !result.IsError {
		t.Error("expected error for unknown tool")
	}
}

func TestMCPServer_ResourceRead_State(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"code":0,"data":{"id":1,"title":"Test","status":"running"}}`)
	}))
	defer ts.Close()

	client := NewWorkbenchClient(ts.URL, "test-token", 10*time.Second)
	input := `{"jsonrpc":"2.0","id":11,"method":"resources/read","params":{"uri":"workflow://1/state"}}`
	out := &bytes.Buffer{}
	server := NewMCPServer(client, strings.NewReader(input+"\n"), out, false)
	server.Run()
	var resp JSONRPCResponse
	json.Unmarshal(bytes.TrimSpace(out.Bytes()), &resp)
	if resp.Error != nil {
		t.Fatalf("unexpected error: %s", resp.Error.Message)
	}
	raw, _ := json.Marshal(resp.Result)
	var result ReadResourceResult
	json.Unmarshal(raw, &result)
	if len(result.Contents) == 0 {
		t.Fatal("expected resource contents")
	}
	if result.Contents[0].MimeType != "application/json" {
		t.Errorf("expected application/json mime type")
	}
}

func TestExtractWorkflowID(t *testing.T) {
	tests := []struct {
		uri  string
		want string
	}{
		{"workflow://123/state", "123"},
		{"workflow://456/nodes", "456"},
		{"workflow://789/delivery", "789"},
		{"workflow://123", "123"},
		{"invalid", ""},
		{"", ""},
	}
	for _, tt := range tests {
		got := extractWorkflowID(tt.uri)
		if got != tt.want {
			t.Errorf("extractWorkflowID(%q) = %q, want %q", tt.uri, got, tt.want)
		}
	}
}

func TestGetString(t *testing.T) {
	args := map[string]interface{}{
		"str": "hello",
		"num": 42,
	}
	if getString(args, "str") != "hello" {
		t.Error("expected hello")
	}
	if getString(args, "num") != "" {
		t.Error("expected empty for non-string")
	}
	if getString(args, "missing") != "" {
		t.Error("expected empty for missing key")
	}
}

func TestGetStringDefault(t *testing.T) {
	args := map[string]interface{}{"key": "val"}
	if getStringDefault(args, "key", "default") != "val" {
		t.Error("expected val")
	}
	if getStringDefault(args, "missing", "default") != "default" {
		t.Error("expected default")
	}
}

func TestGetIntDefault(t *testing.T) {
	args := map[string]interface{}{"n": float64(5)}
	if getIntDefault(args, "n", 0) != 5 {
		t.Error("expected 5")
	}
	if getIntDefault(args, "missing", 3) != 3 {
		t.Error("expected 3")
	}
}

func TestMultipleRequests(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"code":0,"data":{"ok":true}}`)
	}))
	defer ts.Close()

	client := NewWorkbenchClient(ts.URL, "test-token", 10*time.Second)
	inputs := []string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05","capabilities":{},"clientInfo":{"name":"test"}}}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"get_workflow_state","arguments":{"workflow_id":"1"}}}`,
	}
	out := &bytes.Buffer{}
	server := NewMCPServer(client, strings.NewReader(strings.Join(inputs, "\n")+"\n"), out, false)
	if err := server.Run(); err != nil {
		t.Fatalf("run error: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 3 {
		t.Fatalf("expected 3 responses, got %d", len(lines))
	}
}
