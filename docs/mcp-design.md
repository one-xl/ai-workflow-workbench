# MCP Design

Workbench MCP Server is a protocol bridge, not the orchestrator Agent. The MCP Client or the external model connected to that client is the orchestrator. AI Workflow Workbench remains the visual Harness that stores workflow state, context, contracts, external events, logs, artifacts, delivery status, and bounded optimization records.

Any external Agent — Codex, Gemini, MiMo, Cursor, Claude Code, Antigravity, MCP Client, or a custom tool — can act as the orchestrator through this MCP Server.

## MVP Status (2026-05-15)

The MCP Server is implemented as a standalone Go service in `mcp-server/`. It communicates with the Workbench via the external control API (`/api/external/workflows/:id/...`) using a pre-generated external control token.

## Implemented Tools

| Tool | Description | Required Scope |
|------|-------------|---------------|
| `get_workflow_state` | Read workflow status, progress, control mode, delivery info | `read_state` |
| `list_workflow_nodes` | List nodes and edges with statuses and dependencies | `read_nodes` |
| `get_node_detail` | Get detailed info for a specific node (status, output, prompt, executor, contract check) | `read_nodes` |
| `suggest_next_action` | Get structured next-action recommendation (available nodes, failed nodes, quality gate status) | `read_nodes` |
| `request_context` | Request progressive context disclosure for a node | `request_context` |
| `write_node_output` | Write output and artifacts back to a node | `write_output` (+ `write_artifact` for artifacts) |
| `report_external_event` | Report progress, status, or issues with agent identification | `read_state` |
| `package_delivery` | Trigger delivery packaging | `trigger_delivery` |
| `run_quality_gate` | Run quality gate check (node completion, contracts, dangerous output, artifacts) | `trigger_quality_gate` |
| `get_quality_gate` | Get latest quality gate result and issues | `read_state` |
| `list_quality_gate_issues` | List quality gate issues by severity and category | `read_state` |
| `rollback_node_output` | Roll back a node's output to a previous version | `write_output` |
| `rollback_artifact` | Roll back an artifact to a previous version | `write_artifact` |
| `get_delivery_artifacts` | Get all delivery artifacts for a workflow | `read_state` |
| `run_contract_check` | Run contract consistency check | `read_state` |

### Resources (Documented)

- `workflow://{workflow_id}/state` — workflow state JSON
- `workflow://{workflow_id}/nodes` — nodes and edges JSON
- `workflow://{workflow_id}/delivery` — delivery artifacts

### Transport

stdio only (JSON-RPC 2.0 over stdin/stdout). No SSE or HTTP transport.

## Prompts (Future)

- `external_orchestrator_prompt` — system prompt for MCP Client acting as orchestrator
- `vibe_coding_harness_prompt` — prompt for code generation workflows
- `image_generation_harness_prompt` — prompt for image workflows
- `video_generation_harness_prompt` — prompt for video workflows
- `contract_first_generation_prompt` — prompt emphasizing contract-first approach
- `self_optimization_prompt` — prompt for self-optimization rounds

## Rules

MCP callers must follow progressive disclosure: they request the context needed for a node instead of reading the entire project memory. They cannot modify locked contracts directly. They can write node output and artifacts only through typed writeback operations. Every action must be auditable through external events or execution logs.

## Configuration

The MCP Server reads configuration from environment variables:

- `WORKBENCH_BASE_URL` — Workbench base URL (default: `http://localhost:8080`)
- `WORKBENCH_EXTERNAL_TOKEN` — external control token (required)
- `WORKBENCH_TIMEOUT_SECONDS` — HTTP timeout (default: `30`)
- `MCP_VERBOSE` — enable verbose stderr logging

## Security Model

- MCP Server uses the Workbench external control protocol with token auth.
- All scope enforcement happens in the Workbench, not in the MCP Server.
- MCP Server does not store model API keys or execute code.
- If the token lacks required scope, the Workbench returns structured `insufficient_scope` error.
- Dangerous command detection is handled by the Workbench writeback validation.
- Rollback operations require `write_output` or `write_artifact` scope.
- Quality gate operations require `trigger_quality_gate` scope.

## Integration Examples

### Claude Desktop

```json
{
  "mcpServers": {
    "ai-workflow-workbench": {
      "command": "/path/to/mcp-server",
      "env": {
        "WORKBENCH_BASE_URL": "http://localhost:8080",
        "WORKBENCH_EXTERNAL_TOKEN": "your_token"
      }
    }
  }
}
```

### Cursor

```json
{
  "mcpServers": {
    "ai-workflow-workbench": {
      "command": "/path/to/mcp-server",
      "env": {
        "WORKBENCH_BASE_URL": "http://localhost:8080",
        "WORKBENCH_EXTERNAL_TOKEN": "your_token"
      }
    }
  }
}
```

### Any MCP Client

Any tool that implements the MCP protocol (stdio JSON-RPC 2.0) can connect to this server. The server is Agent-agnostic: it does not assume which model or tool is calling it.

## Orchestrator Loop via MCP

The recommended loop for an MCP Client acting as orchestrator:

1. `get_workflow_state` — understand current progress
2. `suggest_next_action` — get structured recommendation
3. `get_node_detail` — inspect the target node
4. `request_context` — get progressive context for the node
5. Generate output (locally, using whatever model the client chooses)
6. `write_node_output` — write back the result
7. `report_external_event` — report progress
8. `run_quality_gate` — check quality before delivery
9. `package_delivery` — finalize when all nodes complete

## Scope Reference

| Tool | Required Scopes |
|------|----------------|
| `get_workflow_state` | `read_state` |
| `list_workflow_nodes` | `read_nodes` |
| `get_node_detail` | `read_nodes` |
| `suggest_next_action` | `read_nodes` |
| `request_context` | `request_context` |
| `write_node_output` | `write_output` (+ `write_artifact` for artifacts) |
| `report_external_event` | `read_state` |
| `package_delivery` | `trigger_delivery` |
| `run_quality_gate` | `trigger_quality_gate` |
| `get_quality_gate` | `read_state` |
| `list_quality_gate_issues` | `read_state` |
| `rollback_node_output` | `write_output` |
| `rollback_artifact` | `write_artifact` |
| `get_delivery_artifacts` | `read_state` |
| `run_contract_check` | `read_state` |
