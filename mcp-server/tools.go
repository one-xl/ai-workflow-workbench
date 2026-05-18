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
		{
			Name:        "workflow_entry",
			Description: "Lightweight entry point. Pass a user prompt to get recommended actions (create/view/attach workflow) and detected task type. No LLM call, keyword-based detection.",
			InputSchema: ToolInputSchema{
				Type: "object",
				Properties: map[string]interface{}{
					"user_prompt": map[string]interface{}{
						"type":        "string",
						"description": "The user's requirement or task description",
					},
					"agent_name": map[string]interface{}{
						"type":        "string",
						"description": "Name of the external agent (e.g. MiMo, Codex)",
					},
					"agent_source": map[string]interface{}{
						"type":        "string",
						"description": "Source of the agent (e.g. api, mcp_client, ide_plugin)",
					},
				},
				Required: []string{"user_prompt"},
			},
		},
		{
			Name:        "create_workflow_from_prompt",
			Description: "Create a new workflow from a user prompt using built-in templates. Workbench auto-detects task type and creates appropriate nodes. Returns workflow_id, token, and web_url.",
			InputSchema: ToolInputSchema{
				Type: "object",
				Properties: map[string]interface{}{
					"user_prompt": map[string]interface{}{
						"type":        "string",
						"description": "The user's requirement",
					},
					"agent_name": map[string]interface{}{
						"type":        "string",
						"description": "Agent name",
					},
					"agent_source": map[string]interface{}{
						"type":        "string",
						"description": "Agent source",
					},
					"delivery_type": map[string]interface{}{
						"type":        "string",
						"description": "Override delivery type (code_project, image_result, video_result, document_result)",
					},
				},
				Required: []string{"user_prompt"},
			},
		},
		{
			Name:        "create_custom_workflow",
			Description: "Create a custom workflow with user-defined nodes and edges. Requires agent_control_style=orchestrator. Advanced mode for external orchestrator agents.",
			InputSchema: ToolInputSchema{
				Type: "object",
				Properties: map[string]interface{}{
					"user_prompt": map[string]interface{}{
						"type":        "string",
						"description": "The user's requirement",
					},
					"agent_name": map[string]interface{}{
						"type":        "string",
						"description": "Agent name",
					},
					"workflow_schema": map[string]interface{}{
						"type":        "object",
						"description": "Schema with nodes[] and edges[] arrays",
						"properties": map[string]interface{}{
							"nodes": map[string]interface{}{"type": "array"},
							"edges": map[string]interface{}{"type": "array"},
						},
					},
				},
				Required: []string{"user_prompt", "workflow_schema"},
			},
		},
		{
			Name:        "report_progress",
			Description: "Lightweight telemetry: report progress on a running node. Updates node status and pushes SSE to Web UI. Message limited to 100 chars.",
			InputSchema: ToolInputSchema{
				Type: "object",
				Properties: map[string]interface{}{
					"workflow_id": map[string]interface{}{
						"type":        "string",
						"description": "The workflow ID",
					},
					"node_id": map[string]interface{}{
						"type":        "string",
						"description": "The node ID being worked on",
					},
					"status": map[string]interface{}{
						"type":        "string",
						"description": "Node status (running, failed)",
					},
					"progress": map[string]interface{}{
						"type":        "number",
						"description": "Progress 0-100",
					},
					"message": map[string]interface{}{
						"type":        "string",
						"description": "Short progress message (max 100 chars)",
					},
					"agent_name": map[string]interface{}{
						"type":        "string",
						"description": "Agent name",
					},
				},
				Required: []string{"workflow_id", "status"},
			},
		},
		{
			Name:        "complete_node",
			Description: "Lightweight telemetry: mark a node as completed with output summary, workspace path, and artifacts. Updates node, writes execution log, pushes SSE.",
			InputSchema: ToolInputSchema{
				Type: "object",
				Properties: map[string]interface{}{
					"workflow_id": map[string]interface{}{
						"type":        "string",
						"description": "The workflow ID",
					},
					"node_id": map[string]interface{}{
						"type":        "string",
						"description": "The node ID to complete",
					},
					"output_summary": map[string]interface{}{
						"type":        "string",
						"description": "Short summary of the node output",
					},
					"artifacts": map[string]interface{}{
						"type":        "array",
						"description": "Array of artifact objects with artifact_type, title, content_text",
					},
					"agent_name": map[string]interface{}{
						"type":        "string",
						"description": "Agent name",
					},
				},
				Required: []string{"workflow_id", "node_id", "status"},
			},
		},
		{
			Name:        "generate_agent_prompt",
			Description: "Generate a ready-to-paste prompt for an external agent to connect to a workflow. Returns prompt text, token, connection JSON. Token shown only once.",
			InputSchema: ToolInputSchema{
				Type: "object",
				Properties: map[string]interface{}{
					"workflow_id": map[string]interface{}{
						"type":        "string",
						"description": "The workflow ID",
					},
					"agent_type": map[string]interface{}{
						"type":        "string",
						"description": "Agent type (gemini, codex, mimo, cursor, claude_code, generic)",
					},
					"mode": map[string]interface{}{
						"type":        "string",
						"description": "Connection mode: telemetry or orchestrator",
					},
					"permission_template": map[string]interface{}{
						"type":        "string",
						"description": "Permission template: readonly, telemetry_progress, telemetry_executor, external_orchestrator",
					},
				},
				Required: []string{"workflow_id"},
			},
		},
		{
			Name:        "create_connection_code",
			Description: "Create a one-time connection code for a workflow. The code can be exchanged by an external agent for a short-lived token. Code expires in 5 minutes by default.",
			InputSchema: ToolInputSchema{
				Type: "object",
				Properties: map[string]interface{}{
					"workflow_id": map[string]interface{}{
						"type":        "string",
						"description": "The workflow ID",
					},
					"agent_name": map[string]interface{}{
						"type":        "string",
						"description": "Agent name",
					},
					"mode": map[string]interface{}{
						"type":        "string",
						"description": "Connection mode: telemetry or orchestrator",
					},
				},
				Required: []string{"workflow_id"},
			},
		},
		{
			Name:        "exchange_connection_code",
			Description: "Exchange a one-time connection code for a workflow token. The code is single-use and expires after 5 minutes. Returns workflow_id, token, and allowed tools.",
			InputSchema: ToolInputSchema{
				Type: "object",
				Properties: map[string]interface{}{
					"connection_code": map[string]interface{}{
						"type":        "string",
						"description": "The 6-character connection code",
					},
					"agent_name": map[string]interface{}{
						"type":        "string",
						"description": "Agent name",
					},
					"agent_source": map[string]interface{}{
						"type":        "string",
						"description": "Agent source",
					},
				},
				Required: []string{"connection_code"},
			},
		},
		{
			Name:        "delete_node",
			Description: "Delete a workflow node. Handles downstream dependency marking. Requires a reason. Use delete_mode to control behavior: delete_and_mark_downstream_dirty (default), delete_node_and_edges, or disable_node.",
			InputSchema: ToolInputSchema{
				Type: "object",
				Properties: map[string]interface{}{
					"workflow_id":  map[string]interface{}{"type": "string", "description": "The workflow ID"},
					"node_id":      map[string]interface{}{"type": "string", "description": "The node ID to delete"},
					"delete_mode":  map[string]interface{}{"type": "string", "description": "delete_and_mark_downstream_dirty | delete_node_and_edges | disable_node"},
					"reason":       map[string]interface{}{"type": "string", "description": "Reason for deletion"},
				},
				Required: []string{"workflow_id", "node_id", "reason"},
			},
		},
		{
			Name:        "create_edge",
			Description: "Create a dependency edge between two nodes. The edge represents data flow: source node output feeds into target node input. Supports edge types: data_dependency, artifact_dependency, contract_dependency, context_dependency, quality_dependency, control_dependency. Cycle detection is enforced.",
			InputSchema: ToolInputSchema{
				Type: "object",
				Properties: map[string]interface{}{
					"workflow_id":    map[string]interface{}{"type": "string", "description": "The workflow ID"},
					"source_node_id": map[string]interface{}{"type": "string", "description": "Source node ID (upstream)"},
					"target_node_id": map[string]interface{}{"type": "string", "description": "Target node ID (downstream)"},
					"edge_type":      map[string]interface{}{"type": "string", "description": "Edge type (default: data_dependency)"},
					"required":       map[string]interface{}{"type": "boolean", "description": "Whether this dependency is required (default: true)"},
				},
				Required: []string{"workflow_id", "source_node_id", "target_node_id"},
			},
		},
		{
			Name:        "delete_edge",
			Description: "Delete a dependency edge. If the edge is required, the target node will be marked as input_dirty.",
			InputSchema: ToolInputSchema{
				Type: "object",
				Properties: map[string]interface{}{
					"workflow_id": map[string]interface{}{"type": "string", "description": "The workflow ID"},
					"edge_id":     map[string]interface{}{"type": "string", "description": "The edge ID to delete"},
				},
				Required: []string{"workflow_id", "edge_id"},
			},
		},
		{
			Name:        "update_edge",
			Description: "Update an edge's type, required flag, or status. If changed, the target node will be marked input_dirty.",
			InputSchema: ToolInputSchema{
				Type: "object",
				Properties: map[string]interface{}{
					"workflow_id": map[string]interface{}{"type": "string", "description": "The workflow ID"},
					"edge_id":     map[string]interface{}{"type": "string", "description": "The edge ID"},
					"edge_type":   map[string]interface{}{"type": "string", "description": "New edge type"},
					"required":    map[string]interface{}{"type": "boolean", "description": "New required flag"},
					"status":      map[string]interface{}{"type": "string", "description": "New status (active/disabled/broken)"},
				},
				Required: []string{"workflow_id", "edge_id"},
			},
		},
		{
			Name:        "get_edge",
			Description: "Get details of a specific dependency edge.",
			InputSchema: ToolInputSchema{
				Type: "object",
				Properties: map[string]interface{}{
					"workflow_id": map[string]interface{}{"type": "string", "description": "The workflow ID"},
					"edge_id":     map[string]interface{}{"type": "string", "description": "The edge ID"},
				},
				Required: []string{"workflow_id", "edge_id"},
			},
		},
		{
			Name:        "list_node_inputs",
			Description: "List all input sources (incoming edges) for a node. Shows upstream nodes, edge types, required flags, and input snapshots. Use this to understand what data a node depends on.",
			InputSchema: ToolInputSchema{
				Type: "object",
				Properties: map[string]interface{}{
					"workflow_id": map[string]interface{}{"type": "string", "description": "The workflow ID"},
					"node_id":     map[string]interface{}{"type": "string", "description": "The node ID"},
				},
				Required: []string{"workflow_id", "node_id"},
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
	case "workflow_entry":
		return s.toolWorkflowEntry(args)
	case "create_workflow_from_prompt":
		return s.toolCreateWorkflowFromPrompt(args)
	case "create_custom_workflow":
		return s.toolCreateCustomWorkflow(args)
	case "report_progress":
		return s.toolReportProgress(args)
	case "complete_node":
		return s.toolCompleteNode(args)
	case "generate_agent_prompt":
		return s.toolGenerateAgentPrompt(args)
	case "create_connection_code":
		return s.toolCreateConnectionCode(args)
	case "exchange_connection_code":
		return s.toolExchangeConnectionCode(args)
	case "delete_node":
		return s.toolDeleteNode(args)
	case "create_edge":
		return s.toolCreateEdge(args)
	case "delete_edge":
		return s.toolDeleteEdge(args)
	case "update_edge":
		return s.toolUpdateEdge(args)
	case "get_edge":
		return s.toolGetEdge(args)
	case "list_node_inputs":
		return s.toolListNodeInputs(args)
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

func (s *MCPServer) toolWorkflowEntry(args map[string]interface{}) CallToolResult {
	userPrompt := getString(args, "user_prompt")
	if userPrompt == "" {
		return toolErrorResult("user_prompt is required")
	}
	body := map[string]interface{}{
		"user_prompt": userPrompt,
	}
	if v := getString(args, "agent_name"); v != "" {
		body["agent_name"] = v
	}
	if v := getString(args, "agent_source"); v != "" {
		body["agent_source"] = v
	}
	data, err := s.client.WorkflowEntry(body)
	if err != nil {
		return toolErrorResult(fmt.Sprintf("workflow entry failed: %v", err))
	}
	return toolTextResult(prettyJSON(data))
}

func (s *MCPServer) toolCreateWorkflowFromPrompt(args map[string]interface{}) CallToolResult {
	userPrompt := getString(args, "user_prompt")
	if userPrompt == "" {
		return toolErrorResult("user_prompt is required")
	}
	body := map[string]interface{}{
		"user_prompt": userPrompt,
	}
	if v := getString(args, "agent_name"); v != "" {
		body["agent_name"] = v
	}
	if v := getString(args, "agent_source"); v != "" {
		body["agent_source"] = v
	}
	if v := getString(args, "delivery_type"); v != "" {
		body["delivery_type"] = v
	}
	data, err := s.client.CreateWorkflowFromPrompt(body)
	if err != nil {
		return toolErrorResult(fmt.Sprintf("create workflow from prompt failed: %v", err))
	}
	return toolTextResult(prettyJSON(data))
}

func (s *MCPServer) toolCreateCustomWorkflow(args map[string]interface{}) CallToolResult {
	userPrompt := getString(args, "user_prompt")
	if userPrompt == "" {
		return toolErrorResult("user_prompt is required")
	}
	body := map[string]interface{}{
		"user_prompt":        userPrompt,
		"agent_control_style": "orchestrator",
	}
	if v := getString(args, "agent_name"); v != "" {
		body["agent_name"] = v
	}
	if schema, ok := args["workflow_schema"]; ok {
		body["workflow_schema"] = schema
	}
	data, err := s.client.CreateCustomWorkflow(body)
	if err != nil {
		return toolErrorResult(fmt.Sprintf("create custom workflow failed: %v", err))
	}
	return toolTextResult(prettyJSON(data))
}

func (s *MCPServer) toolReportProgress(args map[string]interface{}) CallToolResult {
	workflowID := getString(args, "workflow_id")
	if workflowID == "" {
		return toolErrorResult("workflow_id is required")
	}
	status := getString(args, "status")
	if status == "" {
		return toolErrorResult("status is required")
	}
	body := map[string]interface{}{
		"status": status,
	}
	if v := getString(args, "node_id"); v != "" {
		body["node_id"] = toUint(v)
	}
	if v := getIntDefault(args, "progress", 0); v > 0 {
		body["progress"] = v
	}
	if v := getString(args, "message"); v != "" {
		body["message"] = v
	}
	if v := getString(args, "agent_name"); v != "" {
		body["agent_name"] = v
	}
	data, err := s.client.TelemetryProgress(workflowID, body)
	if err != nil {
		return toolErrorResult(fmt.Sprintf("report progress failed: %v", err))
	}
	return toolTextResult(prettyJSON(data))
}

func (s *MCPServer) toolCompleteNode(args map[string]interface{}) CallToolResult {
	workflowID := getString(args, "workflow_id")
	if workflowID == "" {
		return toolErrorResult("workflow_id is required")
	}
	nodeID := getString(args, "node_id")
	if nodeID == "" {
		return toolErrorResult("node_id is required")
	}
	body := map[string]interface{}{
		"node_id": toUint(nodeID),
		"status":  getStringDefault(args, "status", "completed"),
	}
	if v := getString(args, "output_summary"); v != "" {
		body["output_summary"] = v
	}
	if v := getString(args, "agent_name"); v != "" {
		body["agent_name"] = v
	}
	if arts, ok := args["artifacts"]; ok {
		body["artifacts"] = arts
	}
	data, err := s.client.TelemetryComplete(workflowID, body)
	if err != nil {
		return toolErrorResult(fmt.Sprintf("complete node failed: %v", err))
	}
	return toolTextResult(prettyJSON(data))
}

func (s *MCPServer) toolGenerateAgentPrompt(args map[string]interface{}) CallToolResult {
	workflowID := getString(args, "workflow_id")
	if workflowID == "" {
		return toolErrorResult("workflow_id is required")
	}
	body := map[string]interface{}{}
	if v := getString(args, "agent_type"); v != "" {
		body["agent_type"] = v
		body["agent_name"] = v
		body["agent_source"] = v
	}
	if v := getString(args, "mode"); v != "" {
		body["mode"] = v
	}
	if v := getString(args, "permission_template"); v != "" {
		body["permission_template"] = v
	}
	data, err := s.client.GenerateAgentPrompt(workflowID, body)
	if err != nil {
		return toolErrorResult(fmt.Sprintf("generate agent prompt failed: %v", err))
	}
	return toolTextResult(prettyJSON(data))
}

func (s *MCPServer) toolCreateConnectionCode(args map[string]interface{}) CallToolResult {
	workflowID := getString(args, "workflow_id")
	if workflowID == "" {
		return toolErrorResult("workflow_id is required")
	}
	body := map[string]interface{}{}
	if v := getString(args, "agent_name"); v != "" {
		body["agent_name"] = v
	}
	if v := getString(args, "mode"); v != "" {
		body["mode"] = v
	}
	data, err := s.client.CreateConnectionCode(workflowID, body)
	if err != nil {
		return toolErrorResult(fmt.Sprintf("create connection code failed: %v", err))
	}
	return toolTextResult(prettyJSON(data))
}

func (s *MCPServer) toolExchangeConnectionCode(args map[string]interface{}) CallToolResult {
	code := getString(args, "connection_code")
	if code == "" {
		return toolErrorResult("connection_code is required")
	}
	body := map[string]interface{}{
		"connection_code": code,
	}
	if v := getString(args, "agent_name"); v != "" {
		body["agent_name"] = v
	}
	if v := getString(args, "agent_source"); v != "" {
		body["agent_source"] = v
	}
	data, err := s.client.ExchangeConnectionCode(body)
	if err != nil {
		return toolErrorResult(fmt.Sprintf("exchange connection code failed: %v", err))
	}
	return toolTextResult(prettyJSON(data))
}

func (s *MCPServer) toolDeleteNode(args map[string]interface{}) CallToolResult {
	workflowID := getString(args, "workflow_id")
	nodeID := getString(args, "node_id")
	reason := getString(args, "reason")
	if workflowID == "" || nodeID == "" || reason == "" {
		return toolErrorResult("workflow_id, node_id, and reason are required")
	}
	body := map[string]interface{}{
		"delete_mode": getStringDefault(args, "delete_mode", "delete_and_mark_downstream_dirty"),
		"reason":      reason,
	}
	data, err := s.client.Do("DELETE", fmt.Sprintf("/api/external/workflows/%s/nodes/%s", workflowID, nodeID), body)
	if err != nil {
		return toolErrorResult(fmt.Sprintf("delete node failed: %v", err))
	}
	return toolTextResult(prettyJSON(data))
}

func (s *MCPServer) toolCreateEdge(args map[string]interface{}) CallToolResult {
	workflowID := getString(args, "workflow_id")
	sourceNodeID := getString(args, "source_node_id")
	targetNodeID := getString(args, "target_node_id")
	if workflowID == "" || sourceNodeID == "" || targetNodeID == "" {
		return toolErrorResult("workflow_id, source_node_id, and target_node_id are required")
	}
	body := map[string]interface{}{
		"source_node_id": toUint(sourceNodeID),
		"target_node_id": toUint(targetNodeID),
	}
	if v := getString(args, "edge_type"); v != "" {
		body["edge_type"] = v
	}
	if v, ok := args["required"]; ok {
		body["required"] = v
	}
	data, err := s.client.Do("POST", fmt.Sprintf("/api/external/workflows/%s/edges", workflowID), body)
	if err != nil {
		return toolErrorResult(fmt.Sprintf("create edge failed: %v", err))
	}
	return toolTextResult(prettyJSON(data))
}

func (s *MCPServer) toolDeleteEdge(args map[string]interface{}) CallToolResult {
	workflowID := getString(args, "workflow_id")
	edgeID := getString(args, "edge_id")
	if workflowID == "" || edgeID == "" {
		return toolErrorResult("workflow_id and edge_id are required")
	}
	data, err := s.client.Do("DELETE", fmt.Sprintf("/api/external/workflows/%s/edges/%s", workflowID, edgeID), nil)
	if err != nil {
		return toolErrorResult(fmt.Sprintf("delete edge failed: %v", err))
	}
	return toolTextResult(prettyJSON(data))
}

func (s *MCPServer) toolUpdateEdge(args map[string]interface{}) CallToolResult {
	workflowID := getString(args, "workflow_id")
	edgeID := getString(args, "edge_id")
	if workflowID == "" || edgeID == "" {
		return toolErrorResult("workflow_id and edge_id are required")
	}
	body := map[string]interface{}{}
	if v := getString(args, "edge_type"); v != "" {
		body["edge_type"] = v
	}
	if v, ok := args["required"]; ok {
		body["required"] = v
	}
	if v := getString(args, "status"); v != "" {
		body["status"] = v
	}
	data, err := s.client.Do("PATCH", fmt.Sprintf("/api/external/workflows/%s/edges/%s", workflowID, edgeID), body)
	if err != nil {
		return toolErrorResult(fmt.Sprintf("update edge failed: %v", err))
	}
	return toolTextResult(prettyJSON(data))
}

func (s *MCPServer) toolGetEdge(args map[string]interface{}) CallToolResult {
	workflowID := getString(args, "workflow_id")
	edgeID := getString(args, "edge_id")
	if workflowID == "" || edgeID == "" {
		return toolErrorResult("workflow_id and edge_id are required")
	}
	data, err := s.client.GetEdge(workflowID, edgeID)
	if err != nil {
		return toolErrorResult(fmt.Sprintf("get edge failed: %v", err))
	}
	return toolTextResult(prettyJSON(data))
}

func (s *MCPServer) toolListNodeInputs(args map[string]interface{}) CallToolResult {
	workflowID := getString(args, "workflow_id")
	nodeID := getString(args, "node_id")
	if workflowID == "" || nodeID == "" {
		return toolErrorResult("workflow_id and node_id are required")
	}
	data, err := s.client.Do("GET", fmt.Sprintf("/api/external/workflows/%s/nodes/%s/inputs", workflowID, nodeID), nil)
	if err != nil {
		return toolErrorResult(fmt.Sprintf("list node inputs failed: %v", err))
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
