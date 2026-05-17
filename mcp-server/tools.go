package main

import (
	"encoding/json"
	"fmt"
	"strconv"
)

func toolDefinitions() []Tool {
	return []Tool{
		{
			Name:        "get_workflow_state",
			Description: "Read the current state of a workflow from the Harness. Returns workflow status, progress, control mode, delivery status, and metadata.",
			InputSchema: ToolInputSchema{
				Type: "object",
				Properties: map[string]interface{}{
					"workflow_id": map[string]interface{}{
						"type":        "string",
						"description": "The workflow ID to read",
					},
				},
				Required: []string{"workflow_id"},
			},
		},
		{
			Name:        "list_workflow_nodes",
			Description: "List all nodes and edges in a workflow. Use this to understand the workflow structure, node statuses, and dependencies before deciding which node to execute.",
			InputSchema: ToolInputSchema{
				Type: "object",
				Properties: map[string]interface{}{
					"workflow_id": map[string]interface{}{
						"type":        "string",
						"description": "The workflow ID",
					},
				},
				Required: []string{"workflow_id"},
			},
		},
		{
			Name:        "request_context",
			Description: "Request progressive context disclosure for a node. The Harness will return relevant context (contracts, dependency outputs, project memory) based on the request type and target level. Use this before generating output for a node.",
			InputSchema: ToolInputSchema{
				Type: "object",
				Properties: map[string]interface{}{
					"workflow_id": map[string]interface{}{
						"type":        "string",
						"description": "The workflow ID",
					},
					"node_id": map[string]interface{}{
						"type":        "string",
						"description": "The node ID to request context for",
					},
					"request_type": map[string]interface{}{
						"type":        "string",
						"description": "Context request type: need_api_contract, need_database_schema, need_dependency_detail, need_workflow_requirement",
					},
					"target_level": map[string]interface{}{
						"type":        "number",
						"description": "Progressive disclosure level (1-4). Higher = more detail.",
					},
					"target_module": map[string]interface{}{
						"type":        "string",
						"description": "Target module for context (e.g. 'workflow', 'node', 'contract')",
					},
					"target_key": map[string]interface{}{
						"type":        "string",
						"description": "Specific context key to request (e.g. 'POST /api/workflows/analyze')",
					},
					"reason": map[string]interface{}{
						"type":        "string",
						"description": "Why this context is needed for the current task",
					},
					"external_trace_id": map[string]interface{}{
						"type":        "string",
						"description": "Optional trace ID for audit correlation",
					},
				},
				Required: []string{"workflow_id", "node_id", "reason"},
			},
		},
		{
			Name:        "write_node_output",
			Description: "Write output back to a workflow node. This is the primary way to deliver generated content. Can include the main output text, a summary, and optional artifacts (code files, documents, images, etc). The Harness validates artifacts and stores them in DeliveryCenter.",
			InputSchema: ToolInputSchema{
				Type: "object",
				Properties: map[string]interface{}{
					"workflow_id": map[string]interface{}{
						"type":        "string",
						"description": "The workflow ID",
					},
					"node_id": map[string]interface{}{
						"type":        "string",
						"description": "The node ID to write output to",
					},
					"output": map[string]interface{}{
						"type":        "string",
						"description": "The main output content for this node",
					},
					"output_summary": map[string]interface{}{
						"type":        "string",
						"description": "A brief summary of the output (auto-generated if omitted)",
					},
					"artifacts": map[string]interface{}{
						"type":        "array",
						"description": "Optional artifacts to attach (code files, docs, images, etc)",
						"items": map[string]interface{}{
							"type": "object",
							"properties": map[string]interface{}{
								"artifact_type": map[string]interface{}{
									"type":        "string",
									"description": "Type: code_file, code_patch, readme, api_doc, database_design, deployment_doc, test_case, image, prompt, video, storyboard, document, etc",
								},
								"title": map[string]interface{}{
									"type":        "string",
									"description": "Artifact title or filename",
								},
								"content_text": map[string]interface{}{
									"type":        "string",
									"description": "Text content of the artifact",
								},
								"content_json": map[string]interface{}{
									"type":        "string",
									"description": "JSON content for structured artifacts (storyboard shots, etc)",
								},
								"format": map[string]interface{}{
									"type":        "string",
									"description": "Content format: markdown, python, javascript, json, go, plain, diff, etc",
								},
								"preview_url": map[string]interface{}{
									"type":        "string",
									"description": "URL for previewing the artifact (images, videos)",
								},
								"download_url": map[string]interface{}{
									"type":        "string",
									"description": "URL for downloading the artifact",
								},
							},
						},
					},
					"external_trace_id": map[string]interface{}{
						"type":        "string",
						"description": "Optional trace ID for audit correlation",
					},
				},
				Required: []string{"workflow_id", "node_id", "output"},
			},
		},
		{
			Name:        "report_external_event",
			Description: "Report an event to the Harness. Use this to communicate progress, status changes, or issues. Events appear in the Web canvas external events panel and are stored in the audit log.",
			InputSchema: ToolInputSchema{
				Type: "object",
				Properties: map[string]interface{}{
					"workflow_id": map[string]interface{}{
						"type":        "string",
						"description": "The workflow ID",
					},
					"node_id": map[string]interface{}{
						"type":        "string",
						"description": "Optional node ID this event relates to",
					},
					"event_type": map[string]interface{}{
						"type":        "string",
						"description": "Event type: external_progress, external_completed, external_failed, external_waiting, etc",
					},
					"message": map[string]interface{}{
						"type":        "string",
						"description": "Human-readable event message",
					},
					"progress": map[string]interface{}{
						"type":        "number",
						"description": "Progress percentage 0-100",
					},
					"external_trace_id": map[string]interface{}{
						"type":        "string",
						"description": "Optional trace ID for audit correlation",
					},
					"agent_name": map[string]interface{}{
						"type":        "string",
						"description": "Name of the reporting agent (e.g. 'Gemini', 'MiMo', 'Claude Code')",
					},
					"agent_source": map[string]interface{}{
						"type":        "string",
						"description": "Source of the agent: codex, gemini, mimo, cursor, claude_code, antigravity, mcp_client, ide_plugin, api, custom_agent, unknown",
					},
					"executor_type": map[string]interface{}{
						"type":        "string",
						"description": "Executor type: external_agent, external_codex, external_gemini, external_mimo, external_cursor, external_claude_code, mcp_tool, etc",
					},
					"severity": map[string]interface{}{
						"type":        "string",
						"description": "Event severity: info, warning, error, critical",
					},
				},
				Required: []string{"workflow_id", "event_type", "message"},
			},
		},
		{
			Name:        "package_delivery",
			Description: "Trigger delivery packaging for a workflow. The Harness will set the delivery status to 'packaged' and make all artifacts available through the DeliveryCenter.",
			InputSchema: ToolInputSchema{
				Type: "object",
				Properties: map[string]interface{}{
					"workflow_id": map[string]interface{}{
						"type":        "string",
						"description": "The workflow ID to package",
					},
					"external_trace_id": map[string]interface{}{
						"type":        "string",
						"description": "Optional trace ID for audit correlation",
					},
				},
				Required: []string{"workflow_id"},
			},
		},
		{
			Name:        "suggest_next_action",
			Description: "Get a structured recommendation for the next action on a workflow. Returns available nodes, failed nodes, quality gate status, and a recommended focus area. Does not call any LLM; purely state-based. Use this to decide which node to execute next.",
			InputSchema: ToolInputSchema{
				Type: "object",
				Properties: map[string]interface{}{
					"workflow_id": map[string]interface{}{
						"type":        "string",
						"description": "The workflow ID",
					},
				},
				Required: []string{"workflow_id"},
			},
		},
		{
			Name:        "get_node_detail",
			Description: "Get detailed information about a specific workflow node, including its status, output, prompt, dependencies, executor info, and contract check status.",
			InputSchema: ToolInputSchema{
				Type: "object",
				Properties: map[string]interface{}{
					"workflow_id": map[string]interface{}{
						"type":        "string",
						"description": "The workflow ID",
					},
					"node_id": map[string]interface{}{
						"type":        "string",
						"description": "The node ID to inspect",
					},
				},
				Required: []string{"workflow_id", "node_id"},
			},
		},
		{
			Name:        "run_quality_gate",
			Description: "Run the quality gate check for a workflow. Checks node completion, contract consistency, dangerous warnings, artifact existence, and blocking issues. Returns pass/fail status and a list of issues.",
			InputSchema: ToolInputSchema{
				Type: "object",
				Properties: map[string]interface{}{
					"workflow_id": map[string]interface{}{
						"type":        "string",
						"description": "The workflow ID",
					},
				},
				Required: []string{"workflow_id"},
			},
		},
		{
			Name:        "get_quality_gate",
			Description: "Get the latest quality gate result for a workflow. Returns the result status (pass/fail/force_passed) and associated issues.",
			InputSchema: ToolInputSchema{
				Type: "object",
				Properties: map[string]interface{}{
					"workflow_id": map[string]interface{}{
						"type":        "string",
						"description": "The workflow ID",
					},
				},
				Required: []string{"workflow_id"},
			},
		},
		{
			Name:        "list_quality_gate_issues",
			Description: "List all quality gate issues for a workflow. Issues are categorized by severity (critical/high/medium/low/info) and category (node_incomplete, contract_issue, dangerous_warning, no_artifact, blocking_issue).",
			InputSchema: ToolInputSchema{
				Type: "object",
				Properties: map[string]interface{}{
					"workflow_id": map[string]interface{}{
						"type":        "string",
						"description": "The workflow ID",
					},
				},
				Required: []string{"workflow_id"},
			},
		},
		{
			Name:        "rollback_node_output",
			Description: "Roll back a node's output to a previous version. The current output is saved as a new version before rolling back. Use list_workflow_nodes or get_node_detail to find the node, then check available versions.",
			InputSchema: ToolInputSchema{
				Type: "object",
				Properties: map[string]interface{}{
					"workflow_id": map[string]interface{}{
						"type":        "string",
						"description": "The workflow ID",
					},
					"node_id": map[string]interface{}{
						"type":        "string",
						"description": "The node ID to roll back",
					},
					"version_id": map[string]interface{}{
						"type":        "string",
						"description": "The version ID to restore",
					},
					"reason": map[string]interface{}{
						"type":        "string",
						"description": "Reason for the rollback",
					},
				},
				Required: []string{"workflow_id", "node_id", "version_id"},
			},
		},
		{
			Name:        "rollback_artifact",
			Description: "Roll back an artifact to a previous version. The current artifact state is saved as a new version before rolling back.",
			InputSchema: ToolInputSchema{
				Type: "object",
				Properties: map[string]interface{}{
					"workflow_id": map[string]interface{}{
						"type":        "string",
						"description": "The workflow ID",
					},
					"artifact_id": map[string]interface{}{
						"type":        "string",
						"description": "The artifact ID to roll back",
					},
					"version_id": map[string]interface{}{
						"type":        "string",
						"description": "The version ID to restore",
					},
					"reason": map[string]interface{}{
						"type":        "string",
						"description": "Reason for the rollback",
					},
				},
				Required: []string{"workflow_id", "artifact_id", "version_id"},
			},
		},
		{
			Name:        "get_delivery_artifacts",
			Description: "Get all delivery artifacts for a workflow. Returns artifacts with their types, content, source, validation status, and delivery info.",
			InputSchema: ToolInputSchema{
				Type: "object",
				Properties: map[string]interface{}{
					"workflow_id": map[string]interface{}{
						"type":        "string",
						"description": "The workflow ID",
					},
				},
				Required: []string{"workflow_id"},
			},
		},
		{
			Name:        "run_contract_check",
			Description: "Run contract consistency check for a workflow. Verifies that locked API contracts are consistent across nodes and contexts. Use this before delivery to catch contract violations.",
			InputSchema: ToolInputSchema{
				Type: "object",
				Properties: map[string]interface{}{
					"workflow_id": map[string]interface{}{
						"type":        "string",
						"description": "The workflow ID",
					},
				},
				Required: []string{"workflow_id"},
			},
		},
	}
}

func (s *MCPServer) handleToolCall(params CallToolParams) CallToolResult {
	var args map[string]interface{}
	if err := json.Unmarshal(params.Arguments, &args); err != nil {
		return toolErrorResult(fmt.Sprintf("invalid arguments: %v", err))
	}

	switch params.Name {
	case "get_workflow_state":
		return s.toolGetWorkflowState(args)
	case "list_workflow_nodes":
		return s.toolListWorkflowNodes(args)
	case "request_context":
		return s.toolRequestContext(args)
	case "write_node_output":
		return s.toolWriteNodeOutput(args)
	case "report_external_event":
		return s.toolReportEvent(args)
	case "package_delivery":
		return s.toolPackageDelivery(args)
	case "suggest_next_action":
		return s.toolSuggestNextAction(args)
	case "get_node_detail":
		return s.toolGetNodeDetail(args)
	case "run_quality_gate":
		return s.toolRunQualityGate(args)
	case "get_quality_gate":
		return s.toolGetQualityGate(args)
	case "list_quality_gate_issues":
		return s.toolListQualityGateIssues(args)
	case "rollback_node_output":
		return s.toolRollbackNodeOutput(args)
	case "rollback_artifact":
		return s.toolRollbackArtifact(args)
	case "get_delivery_artifacts":
		return s.toolGetDeliveryArtifacts(args)
	case "run_contract_check":
		return s.toolRunContractCheck(args)
	default:
		return toolErrorResult(fmt.Sprintf("unknown tool: %s", params.Name))
	}
}

func (s *MCPServer) toolGetWorkflowState(args map[string]interface{}) CallToolResult {
	workflowID := getString(args, "workflow_id")
	if workflowID == "" {
		return toolErrorResult("workflow_id is required")
	}
	data, err := s.client.GetWorkflowState(workflowID)
	if err != nil {
		return toolErrorResult(fmt.Sprintf("failed to get workflow state: %v", err))
	}
	return toolTextResult(prettyJSON(data))
}

func (s *MCPServer) toolListWorkflowNodes(args map[string]interface{}) CallToolResult {
	workflowID := getString(args, "workflow_id")
	if workflowID == "" {
		return toolErrorResult("workflow_id is required")
	}
	data, err := s.client.ListWorkflowNodes(workflowID)
	if err != nil {
		return toolErrorResult(fmt.Sprintf("failed to list nodes: %v", err))
	}
	return toolTextResult(prettyJSON(data))
}

func (s *MCPServer) toolRequestContext(args map[string]interface{}) CallToolResult {
	workflowID := getString(args, "workflow_id")
	nodeID := getString(args, "node_id")
	reason := getString(args, "reason")
	if workflowID == "" || nodeID == "" || reason == "" {
		return toolErrorResult("workflow_id, node_id, and reason are required")
	}
	body := map[string]interface{}{
		"node_id":      toUint(nodeID),
		"request_type": getStringDefault(args, "request_type", "need_dependency_detail"),
		"target_level": getIntDefault(args, "target_level", 2),
		"target_module": getStringDefault(args, "target_module", "workflow"),
		"target_key":   getString(args, "target_key"),
		"reason":       reason,
	}
	if traceID := getString(args, "external_trace_id"); traceID != "" {
		body["external_trace_id"] = traceID
	}
	data, err := s.client.RequestContext(workflowID, body)
	if err != nil {
		return toolErrorResult(fmt.Sprintf("context request failed: %v", err))
	}
	return toolTextResult(prettyJSON(data))
}

func (s *MCPServer) toolWriteNodeOutput(args map[string]interface{}) CallToolResult {
	workflowID := getString(args, "workflow_id")
	nodeID := getString(args, "node_id")
	output := getString(args, "output")
	if workflowID == "" || nodeID == "" || output == "" {
		return toolErrorResult("workflow_id, node_id, and output are required")
	}
	body := map[string]interface{}{
		"output":           output,
		"generated_by":     "mcp-server",
		"executor_type":    "mcp_tool",
		"executor_source":  "mcp",
		"external_executor_name": "MCP Server",
	}
	if summary := getString(args, "output_summary"); summary != "" {
		body["output_summary"] = summary
	}
	if traceID := getString(args, "external_trace_id"); traceID != "" {
		body["external_trace_id"] = traceID
	}
	if artifactsRaw, ok := args["artifacts"]; ok {
		if artifacts, ok := artifactsRaw.([]interface{}); ok && len(artifacts) > 0 {
			body["artifacts"] = artifacts
		}
	}
	data, err := s.client.WriteNodeOutput(workflowID, nodeID, body)
	if err != nil {
		return toolErrorResult(fmt.Sprintf("write output failed: %v", err))
	}
	return toolTextResult(prettyJSON(data))
}

func (s *MCPServer) toolReportEvent(args map[string]interface{}) CallToolResult {
	workflowID := getString(args, "workflow_id")
	eventType := getString(args, "event_type")
	message := getString(args, "message")
	if workflowID == "" || eventType == "" || message == "" {
		return toolErrorResult("workflow_id, event_type, and message are required")
	}
	body := map[string]interface{}{
		"event_type": eventType,
		"message":    message,
	}
	if nodeID := getString(args, "node_id"); nodeID != "" {
		body["node_id"] = toUint(nodeID)
	}
	if progress, ok := args["progress"]; ok {
		body["progress"] = progress
	}
	if traceID := getString(args, "external_trace_id"); traceID != "" {
		body["external_trace_id"] = traceID
	}
	if agentName := getString(args, "agent_name"); agentName != "" {
		body["agent_name"] = agentName
	}
	if agentSource := getString(args, "agent_source"); agentSource != "" {
		body["agent_source"] = agentSource
	}
	if executorType := getString(args, "executor_type"); executorType != "" {
		body["executor_type"] = executorType
	}
	if severity := getString(args, "severity"); severity != "" {
		body["severity"] = severity
	}
	data, err := s.client.ReportEvent(workflowID, body)
	if err != nil {
		return toolErrorResult(fmt.Sprintf("report event failed: %v", err))
	}
	return toolTextResult(prettyJSON(data))
}

func (s *MCPServer) toolPackageDelivery(args map[string]interface{}) CallToolResult {
	workflowID := getString(args, "workflow_id")
	if workflowID == "" {
		return toolErrorResult("workflow_id is required")
	}
	data, err := s.client.PackageDelivery(workflowID)
	if err != nil {
		return toolErrorResult(fmt.Sprintf("package delivery failed: %v", err))
	}
	return toolTextResult(prettyJSON(data))
}

func (s *MCPServer) toolSuggestNextAction(args map[string]interface{}) CallToolResult {
	workflowID := getString(args, "workflow_id")
	if workflowID == "" {
		return toolErrorResult("workflow_id is required")
	}
	data, err := s.client.SuggestNextAction(workflowID)
	if err != nil {
		return toolErrorResult(fmt.Sprintf("suggest next action failed: %v", err))
	}
	return toolTextResult(prettyJSON(data))
}

func (s *MCPServer) toolGetNodeDetail(args map[string]interface{}) CallToolResult {
	workflowID := getString(args, "workflow_id")
	nodeID := getString(args, "node_id")
	if workflowID == "" || nodeID == "" {
		return toolErrorResult("workflow_id and node_id are required")
	}
	data, err := s.client.GetNodeDetail(workflowID, nodeID)
	if err != nil {
		return toolErrorResult(fmt.Sprintf("get node detail failed: %v", err))
	}
	return toolTextResult(prettyJSON(data))
}

func (s *MCPServer) toolRunQualityGate(args map[string]interface{}) CallToolResult {
	workflowID := getString(args, "workflow_id")
	if workflowID == "" {
		return toolErrorResult("workflow_id is required")
	}
	data, err := s.client.RunQualityGate(workflowID)
	if err != nil {
		return toolErrorResult(fmt.Sprintf("run quality gate failed: %v", err))
	}
	return toolTextResult(prettyJSON(data))
}

func (s *MCPServer) toolGetQualityGate(args map[string]interface{}) CallToolResult {
	workflowID := getString(args, "workflow_id")
	if workflowID == "" {
		return toolErrorResult("workflow_id is required")
	}
	data, err := s.client.GetQualityGate(workflowID)
	if err != nil {
		return toolErrorResult(fmt.Sprintf("get quality gate failed: %v", err))
	}
	return toolTextResult(prettyJSON(data))
}

func (s *MCPServer) toolListQualityGateIssues(args map[string]interface{}) CallToolResult {
	workflowID := getString(args, "workflow_id")
	if workflowID == "" {
		return toolErrorResult("workflow_id is required")
	}
	data, err := s.client.GetQualityGateIssues(workflowID)
	if err != nil {
		return toolErrorResult(fmt.Sprintf("list quality gate issues failed: %v", err))
	}
	return toolTextResult(prettyJSON(data))
}

func (s *MCPServer) toolRollbackNodeOutput(args map[string]interface{}) CallToolResult {
	workflowID := getString(args, "workflow_id")
	nodeID := getString(args, "node_id")
	versionID := getString(args, "version_id")
	if workflowID == "" || nodeID == "" || versionID == "" {
		return toolErrorResult("workflow_id, node_id, and version_id are required")
	}
	body := map[string]interface{}{}
	if reason := getString(args, "reason"); reason != "" {
		body["reason"] = reason
	}
	data, err := s.client.RollbackNodeOutput(workflowID, nodeID, versionID, body)
	if err != nil {
		return toolErrorResult(fmt.Sprintf("rollback node output failed: %v", err))
	}
	return toolTextResult(prettyJSON(data))
}

func (s *MCPServer) toolRollbackArtifact(args map[string]interface{}) CallToolResult {
	workflowID := getString(args, "workflow_id")
	artifactID := getString(args, "artifact_id")
	versionID := getString(args, "version_id")
	if workflowID == "" || artifactID == "" || versionID == "" {
		return toolErrorResult("workflow_id, artifact_id, and version_id are required")
	}
	body := map[string]interface{}{}
	if reason := getString(args, "reason"); reason != "" {
		body["reason"] = reason
	}
	data, err := s.client.RollbackArtifact(workflowID, artifactID, versionID, body)
	if err != nil {
		return toolErrorResult(fmt.Sprintf("rollback artifact failed: %v", err))
	}
	return toolTextResult(prettyJSON(data))
}

func (s *MCPServer) toolGetDeliveryArtifacts(args map[string]interface{}) CallToolResult {
	workflowID := getString(args, "workflow_id")
	if workflowID == "" {
		return toolErrorResult("workflow_id is required")
	}
	data, err := s.client.GetDeliveryArtifacts(workflowID)
	if err != nil {
		return toolErrorResult(fmt.Sprintf("get delivery artifacts failed: %v", err))
	}
	return toolTextResult(prettyJSON(data))
}

func (s *MCPServer) toolRunContractCheck(args map[string]interface{}) CallToolResult {
	workflowID := getString(args, "workflow_id")
	if workflowID == "" {
		return toolErrorResult("workflow_id is required")
	}
	data, err := s.client.RunContractCheck(workflowID)
	if err != nil {
		return toolErrorResult(fmt.Sprintf("run contract check failed: %v", err))
	}
	return toolTextResult(prettyJSON(data))
}

func getString(args map[string]interface{}, key string) string {
	if v, ok := args[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

func getStringDefault(args map[string]interface{}, key, fallback string) string {
	s := getString(args, key)
	if s == "" {
		return fallback
	}
	return s
}

func getIntDefault(args map[string]interface{}, key string, fallback int) int {
	if v, ok := args[key]; ok {
		switch n := v.(type) {
		case float64:
			return int(n)
		case int:
			return n
		case json.Number:
			i, _ := n.Int64()
			return int(i)
		}
	}
	return fallback
}

func toUint(s string) uint {
	n, _ := strconv.ParseUint(s, 10, 64)
	return uint(n)
}
