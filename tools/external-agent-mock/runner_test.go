package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSelectTargetNode_Pending(t *testing.T) {
	nodes := []nodeInfo{
		{ID: 1, Status: "completed"},
		{ID: 2, Status: "pending"},
		{ID: 3, Status: "pending"},
	}
	node := selectTargetNode(nodes, 0)
	if node == nil {
		t.Fatal("expected a node")
	}
	if node.ID != 2 {
		t.Errorf("expected node 2, got %d", node.ID)
	}
}

func TestSelectTargetNode_Preferred(t *testing.T) {
	nodes := []nodeInfo{
		{ID: 1, Status: "completed"},
		{ID: 2, Status: "pending"},
		{ID: 3, Status: "pending"},
	}
	node := selectTargetNode(nodes, 3)
	if node == nil {
		t.Fatal("expected a node")
	}
	if node.ID != 3 {
		t.Errorf("expected node 3, got %d", node.ID)
	}
}

func TestSelectTargetNode_Failed(t *testing.T) {
	nodes := []nodeInfo{
		{ID: 1, Status: "completed"},
		{ID: 2, Status: "failed"},
	}
	node := selectTargetNode(nodes, 0)
	if node == nil {
		t.Fatal("expected a node")
	}
	if node.ID != 2 {
		t.Errorf("expected node 2 (failed), got %d", node.ID)
	}
}

func TestSelectTargetNode_None(t *testing.T) {
	nodes := []nodeInfo{
		{ID: 1, Status: "completed"},
		{ID: 2, Status: "completed"},
	}
	node := selectTargetNode(nodes, 0)
	if node != nil {
		t.Error("expected nil when no pending/failed nodes")
	}
}

func TestParseMiMoResponse_ValidJSON(t *testing.T) {
	node := &nodeInfo{ID: 1, Title: "test node"}
	content := `{"output":"the output","summary":"the summary","artifacts":[{"artifact_type":"code_file","title":"test.go","content_text":"package main","format":"go"}],"need_more_context":false}`
	output, summary, artifacts, needMore := parseMiMoResponse(content, node)
	if needMore {
		t.Error("should not need more context")
	}
	if output != "the output" {
		t.Errorf("expected 'the output', got '%s'", output)
	}
	if summary != "the summary" {
		t.Errorf("expected 'the summary', got '%s'", summary)
	}
	if len(artifacts) != 1 {
		t.Errorf("expected 1 artifact, got %d", len(artifacts))
	}
}

func TestParseMiMoResponse_NeedMoreContext(t *testing.T) {
	node := &nodeInfo{ID: 1, Title: "test node"}
	content := `{"need_more_context":true}`
	_, _, _, needMore := parseMiMoResponse(content, node)
	if !needMore {
		t.Error("should need more context")
	}
}

func TestParseMiMoResponse_InvalidJSON(t *testing.T) {
	node := &nodeInfo{ID: 1, Title: "test node"}
	content := "this is not json, just raw text"
	output, summary, _, needMore := parseMiMoResponse(content, node)
	if needMore {
		t.Error("should not need more context for raw text")
	}
	if output != content {
		t.Error("raw text should be used as output")
	}
	if summary == "" {
		t.Error("summary should not be empty")
	}
}

func TestParseMiMoResponse_MarkdownFenced(t *testing.T) {
	node := &nodeInfo{ID: 1, Title: "test node"}
	content := "```json\n{\"output\":\"test\",\"summary\":\"sum\"}\n```"
	output, summary, _, needMore := parseMiMoResponse(content, node)
	if needMore {
		t.Error("should not need more context")
	}
	if output != "test" {
		t.Errorf("expected 'test', got '%s'", output)
	}
	if summary != "sum" {
		t.Errorf("expected 'sum', got '%s'", summary)
	}
}

func TestMockArtifactsForNode_Code(t *testing.T) {
	node := &nodeInfo{ID: 5, Title: "code gen", NodeType: "code_generation"}
	arts := mockArtifactsForNode(node)
	if len(arts) != 1 {
		t.Fatalf("expected 1 artifact, got %d", len(arts))
	}
	if arts[0].ArtifactType != "code_file" {
		t.Errorf("expected code_file, got %s", arts[0].ArtifactType)
	}
	if arts[0].Format != "go" {
		t.Errorf("expected go format, got %s", arts[0].Format)
	}
}

func TestMockArtifactsForNode_Document(t *testing.T) {
	node := &nodeInfo{ID: 6, Title: "review", NodeType: "review_summary"}
	arts := mockArtifactsForNode(node)
	if len(arts) != 1 {
		t.Fatalf("expected 1 artifact, got %d", len(arts))
	}
	if arts[0].ArtifactType != "document" {
		t.Errorf("expected document, got %s", arts[0].ArtifactType)
	}
}

func TestMockArtifactsForNode_Unknown(t *testing.T) {
	node := &nodeInfo{ID: 7, Title: "unknown", NodeType: "unknown_type"}
	arts := mockArtifactsForNode(node)
	if len(arts) != 0 {
		t.Errorf("expected 0 artifacts for unknown type, got %d", len(arts))
	}
}

func TestProviderNames(t *testing.T) {
	if providerGeneratedBy("mimo") != "mimo" {
		t.Error("mimo generated_by should be 'mimo'")
	}
	if providerGeneratedBy("mock") != "external-agent-mock" {
		t.Error("mock generated_by should be 'external-agent-mock'")
	}
	if providerExecutorType("mimo") != "external_agent" {
		t.Error("mimo executor_type should be 'external_agent'")
	}
	if providerName("mimo") != "MiMo" {
		t.Error("mimo name should be 'MiMo'")
	}
	if providerName("mock") != "external-agent-mock" {
		t.Error("mock name should be 'external-agent-mock'")
	}
}

func TestExtractData_Envelope(t *testing.T) {
	type target struct {
		ID    uint   `json:"id"`
		Title string `json:"title"`
	}
	raw := []byte(`{"code":0,"data":{"id":1,"title":"test"}}`)
	var result target
	extractData(raw, &result)
	if result.ID != 1 || result.Title != "test" {
		t.Errorf("unexpected result: %+v", result)
	}
}

func TestExtractData_Raw(t *testing.T) {
	type target struct {
		ID uint `json:"id"`
	}
	raw := []byte(`{"id":42}`)
	var result target
	extractData(raw, &result)
	if result.ID != 42 {
		t.Errorf("expected id=42, got %d", result.ID)
	}
}

func TestAPIClient_GetPost(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"method":"%s","path":"%s"}`, r.Method, r.URL.Path)
	}))
	defer server.Close()

	client := &apiClient{baseURL: server.URL, token: "test-token"}

	data, err := client.get("/api/test")
	if err != nil {
		t.Fatalf("GET error: %v", err)
	}
	var result map[string]interface{}
	json.Unmarshal(data, &result)
	if result["method"] != "GET" {
		t.Errorf("expected GET, got %v", result["method"])
	}

	data, err = client.post("/api/test", map[string]string{"key": "value"})
	if err != nil {
		t.Fatalf("POST error: %v", err)
	}
	json.Unmarshal(data, &result)
	if result["method"] != "POST" {
		t.Errorf("expected POST, got %v", result["method"])
	}
}

func TestAPIClient_ErrorStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		fmt.Fprint(w, `{"error":"forbidden"}`)
	}))
	defer server.Close()

	client := &apiClient{baseURL: server.URL, token: "bad-token"}
	_, err := client.get("/api/test")
	if err == nil {
		t.Error("expected error for 403 response")
	}
}

func TestHTTPRequest_Timeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		fmt.Fprint(w, `{"ok":true}`)
	}))
	defer server.Close()

	data, err := httpRequest("GET", server.URL+"/test", nil, "token")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(data) == 0 {
		t.Error("expected non-empty response")
	}
}
