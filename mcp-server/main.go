package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"
)

const mcpVersion = "2024-11-05"
const serverName = "ai-workflow-workbench-mcp"
const serverVersion = "0.1.0"

type MCPServer struct {
	client  *WorkbenchClient
	reader  *bufio.Reader
	writer  io.Writer
	verbose bool
}

func NewMCPServer(client *WorkbenchClient, reader io.Reader, writer io.Writer, verbose bool) *MCPServer {
	return &MCPServer{
		client:  client,
		reader:  bufio.NewReader(reader),
		writer:  writer,
		verbose: verbose,
	}
}

func (s *MCPServer) Run() error {
	for {
		line, err := s.reader.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				return nil
			}
			return fmt.Errorf("read error: %w", err)
		}
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if s.verbose {
			fmt.Fprintf(os.Stderr, "<- %s\n", line)
		}
		var req JSONRPCRequest
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			s.sendError(nil, -32700, "parse error")
			continue
		}
		s.handleRequest(req)
	}
}

func (s *MCPServer) handleRequest(req JSONRPCRequest) {
	switch req.Method {
	case "initialize":
		s.handleInitialize(req)
	case "notifications/initialized":
		// Client acknowledgment, no response needed
	case "tools/list":
		s.handleListTools(req)
	case "tools/call":
		s.handleCallTool(req)
	case "resources/list":
		s.handleListResources(req)
	case "resources/read":
		s.handleReadResource(req)
	case "ping":
		s.sendResult(req.ID, map[string]string{})
	default:
		s.sendError(req.ID, -32601, fmt.Sprintf("method not found: %s", req.Method))
	}
}

func (s *MCPServer) handleInitialize(req JSONRPCRequest) {
	result := InitializeResult{
		ProtocolVersion: mcpVersion,
		Capabilities: ServerCapabilities{
			Tools:     &ToolsCapability{},
			Resources: &ResourcesCapability{},
		},
		ServerInfo: ServerInfo{
			Name:    serverName,
			Version: serverVersion,
		},
		Instructions: "AI Workflow Workbench MCP Server. This is a protocol bridge to the Workbench external control API. Use get_workflow_state and list_workflow_nodes to understand workflow structure, suggest_next_action for structured state-based recommendations, get_node_detail for node inspection, request_context for progressive disclosure, write_node_output to deliver generated content, report_external_event for progress updates, run_quality_gate and get_quality_gate for quality checks, rollback_node_output and rollback_artifact for version rollback, get_delivery_artifacts to view artifacts, and package_delivery to finalize. Any external Agent (Codex, Gemini, MiMo, Cursor, Claude Code, Antigravity, MCP Client, or custom) can act as the orchestrator. The Workbench is the Harness.",
	}
	s.sendResult(req.ID, result)
}

func (s *MCPServer) handleListTools(req JSONRPCRequest) {
	s.sendResult(req.ID, ListToolsResult{Tools: toolDefinitions()})
}

func (s *MCPServer) handleCallTool(req JSONRPCRequest) {
	var params CallToolParams
	if err := json.Unmarshal(req.Params, &params); err != nil {
		s.sendError(req.ID, -32602, fmt.Sprintf("invalid params: %v", err))
		return
	}
	result := s.handleToolCall(params)
	s.sendResult(req.ID, result)
}

func (s *MCPServer) handleListResources(req JSONRPCRequest) {
	resources := []Resource{
		{
			URI:         "workflow://{workflow_id}/state",
			Name:        "Workflow State",
			Description: "Current workflow state including status, progress, control mode, and delivery info",
			MimeType:    "application/json",
		},
		{
			URI:         "workflow://{workflow_id}/nodes",
			Name:        "Workflow Nodes",
			Description: "All nodes and edges in the workflow with their statuses and dependencies",
			MimeType:    "application/json",
		},
		{
			URI:         "workflow://{workflow_id}/delivery",
			Name:        "Workflow Delivery",
			Description: "Delivery artifacts and packaging status",
			MimeType:    "application/json",
		},
	}
	s.sendResult(req.ID, ListResourcesResult{Resources: resources})
}

func (s *MCPServer) handleReadResource(req JSONRPCRequest) {
	var params ReadResourceParams
	if err := json.Unmarshal(req.Params, &params); err != nil {
		s.sendError(req.ID, -32602, fmt.Sprintf("invalid params: %v", err))
		return
	}
	uri := params.URI
	workflowID := extractWorkflowID(uri)
	if workflowID == "" {
		s.sendError(req.ID, -32602, "invalid resource URI: missing workflow_id")
		return
	}
	var data json.RawMessage
	var err error
	switch {
	case strings.HasSuffix(uri, "/state"):
		data, err = s.client.GetWorkflowState(workflowID)
	case strings.HasSuffix(uri, "/nodes"):
		data, err = s.client.ListWorkflowNodes(workflowID)
	default:
		s.sendError(req.ID, -32602, fmt.Sprintf("unsupported resource URI: %s", uri))
		return
	}
	if err != nil {
		s.sendError(req.ID, -32000, fmt.Sprintf("resource read error: %v", err))
		return
	}
	s.sendResult(req.ID, ReadResourceResult{
		Contents: []ResourceContent{{
			URI:      uri,
			MimeType: "application/json",
			Text:     prettyJSON(data),
		}},
	})
}

func extractWorkflowID(uri string) string {
	parts := strings.Split(uri, "/")
	for i, p := range parts {
		if p == "workflows" && i+1 < len(parts) {
			return parts[i+1]
		}
	}
	// Try workflow:// format: workflow://123/state
	if strings.HasPrefix(uri, "workflow://") {
		rest := strings.TrimPrefix(uri, "workflow://")
		idx := strings.Index(rest, "/")
		if idx > 0 {
			return rest[:idx]
		}
		return rest
	}
	return ""
}

func (s *MCPServer) sendResult(id json.RawMessage, result interface{}) {
	resp := newResponse(id, result)
	s.sendResponse(resp)
}

func (s *MCPServer) sendError(id json.RawMessage, code int, message string) {
	resp := newErrorResponse(id, code, message)
	s.sendResponse(resp)
}

func (s *MCPServer) sendResponse(resp JSONRPCResponse) {
	raw, err := json.Marshal(resp)
	if err != nil {
		fmt.Fprintf(os.Stderr, "mcp-server: marshal response error: %v\n", err)
		return
	}
	if s.verbose {
		fmt.Fprintf(os.Stderr, "-> %s\n", string(raw))
	}
	fmt.Fprintf(s.writer, "%s\n", string(raw))
}

func main() {
	baseURL := envOr("WORKBENCH_BASE_URL", "http://localhost:8080")
	token := os.Getenv("WORKBENCH_EXTERNAL_TOKEN")
	timeoutSec, _ := strconv.Atoi(envOr("WORKBENCH_TIMEOUT_SECONDS", "30"))
	verbose := os.Getenv("MCP_VERBOSE") == "1" || os.Getenv("MCP_VERBOSE") == "true"

	if token == "" {
		fmt.Fprintln(os.Stderr, "mcp-server: WORKBENCH_EXTERNAL_TOKEN is required")
		fmt.Fprintln(os.Stderr, "Generate a token from the Workbench Web UI: Workflow → Generate token")
		os.Exit(1)
	}

	timeout := time.Duration(timeoutSec) * time.Second
	client := NewWorkbenchClient(baseURL, token, timeout)
	server := NewMCPServer(client, os.Stdin, os.Stdout, verbose)

	if verbose {
		fmt.Fprintf(os.Stderr, "mcp-server: starting (base_url=%s, timeout=%s)\n", baseURL, timeout)
	}

	if err := server.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "mcp-server: %v\n", err)
		os.Exit(1)
	}
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
