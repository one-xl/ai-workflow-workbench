# mcp-server

MCP (Model Context Protocol) Server for AI Workflow Workbench. This is a **protocol bridge** that exposes the Workbench's external control capabilities to MCP Clients over stdio.

**This is an MVP, not a complete MCP product.** It implements the minimum viable set of tools and resources for an MCP Client to orchestrate a workflow through the Workbench external control API.

## Positioning

- MCP Server is NOT the orchestrator Agent.
- MCP Server is NOT the model gateway.
- MCP Client or the external model connected to that client IS the orchestrator.
- AI Workflow Workbench is the Harness that owns workflow state, context, contracts, execution logs, delivery, and visualization.

## Architecture

```
MCP Client (e.g. Claude Desktop, Cursor, custom agent)
    ↕ MCP protocol (stdio, JSON-RPC 2.0)
mcp-server (this tool)
    ↕ Workbench External Control API (HTTP)
AI Workflow Workbench
```

## Build

```bash
cd mcp-server
go build -o mcp-server .
```

## Configuration

Environment variables:

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `WORKBENCH_BASE_URL` | No | `http://localhost:8080` | Workbench base URL |
| `WORKBENCH_EXTERNAL_TOKEN` | **Yes** | - | External control token from Workbench Web UI |
| `WORKBENCH_TIMEOUT_SECONDS` | No | `30` | HTTP request timeout in seconds |
| `MCP_VERBOSE` | No | `false` | Set `1` or `true` for verbose stderr logging |

### Generating a Token

1. Open a workflow in the Workbench Web UI.
2. Click "Generate token" in the external control strip.
3. Choose a scope preset (e.g., "External orchestrator" for full read/write access).
4. Copy the token (shown once only).
5. Set it as `WORKBENCH_EXTERNAL_TOKEN`.

## Usage

### With Claude Desktop

Add to your Claude Desktop MCP config (`claude_desktop_config.json`):

```json
{
  "mcpServers": {
    "ai-workflow-workbench": {
      "command": "/path/to/mcp-server",
      "env": {
        "WORKBENCH_BASE_URL": "http://localhost:8080",
        "WORKBENCH_EXTERNAL_TOKEN": "your_external_control_token"
      }
    }
  }
}
```

### With Cursor

Add to your Cursor MCP config (`.cursor/mcp.json`):

```json
{
  "mcpServers": {
    "ai-workflow-workbench": {
      "command": "/path/to/mcp-server",
      "env": {
        "WORKBENCH_BASE_URL": "http://localhost:8080",
        "WORKBENCH_EXTERNAL_TOKEN": "your_external_control_token"
      }
    }
  }
}
```

### Standalone (for testing)

```bash
export WORKBENCH_EXTERNAL_TOKEN=your_token
export WORKBENCH_BASE_URL=http://localhost:8080

echo '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05","capabilities":{},"clientInfo":{"name":"test"}}}' | ./mcp-server
```

## Tools

The MCP Server exposes 6 tools:

### get_workflow_state

Read workflow state (status, progress, control mode, delivery info).

```json
{
  "name": "get_workflow_state",
  "arguments": { "workflow_id": "1" }
}
```

### list_workflow_nodes

List all nodes and edges with their statuses and dependencies.

```json
{
  "name": "list_workflow_nodes",
  "arguments": { "workflow_id": "1" }
}
```

### request_context

Request progressive context disclosure for a node before generating output.

```json
{
  "name": "request_context",
  "arguments": {
    "workflow_id": "1",
    "node_id": "5",
    "request_type": "need_api_contract",
    "target_level": 2,
    "target_module": "workflow",
    "target_key": "POST /api/workflows/analyze",
    "reason": "Need the locked API contract before writing the handler."
  }
}
```

### write_node_output

Write generated content back to a workflow node. Can include artifacts.

```json
{
  "name": "write_node_output",
  "arguments": {
    "workflow_id": "1",
    "node_id": "5",
    "output": "Generated implementation...",
    "output_summary": "Completed handler implementation",
    "artifacts": [
      {
        "artifact_type": "code_file",
        "title": "handler.go",
        "content_text": "package handler\n...",
        "format": "go"
      }
    ]
  }
}
```

### report_external_event

Report progress, status, or issues to the Harness.

```json
{
  "name": "report_external_event",
  "arguments": {
    "workflow_id": "1",
    "node_id": "5",
    "event_type": "external_progress",
    "message": "Generating handler implementation...",
    "progress": 50
  }
}
```

### package_delivery

Trigger delivery packaging.

```json
{
  "name": "package_delivery",
  "arguments": { "workflow_id": "1" }
}
```

## Resources

The MCP Server declares 3 resources (documented, read via `resources/read`):

- `workflow://{workflow_id}/state` — workflow state
- `workflow://{workflow_id}/nodes` — nodes and edges
- `workflow://{workflow_id}/delivery` — delivery artifacts

## Security

- MCP Server does NOT store any model API keys.
- All writes go through the Workbench external control API with token auth.
- MCP Server cannot bypass Workbench scopes — if the token lacks a required scope, the Workbench returns a structured `insufficient_scope` error.
- MCP Server does not execute code, shell commands, or any dangerous operations.
- The `WORKBENCH_EXTERNAL_TOKEN` is shown once in the Workbench Web UI and stored only as a hash.

## Typical MCP Client Workflow

1. **Initialize**: MCP Client connects, server returns capabilities.
2. **List tools**: Client discovers the 6 available tools.
3. **Read state**: Client calls `get_workflow_state` and `list_workflow_nodes` to understand the workflow.
4. **Select node**: Client picks a pending/failed node to work on.
5. **Request context**: Client calls `request_context` to get progressive disclosure (API contracts, dependency outputs, etc).
6. **Generate**: Client (or its model) generates output based on the context.
7. **Write output**: Client calls `write_node_output` with the generated content and optional artifacts.
8. **Report progress**: Client calls `report_external_event` to keep the Harness informed.
9. **Package**: Client calls `package_delivery` when all nodes are done.

## Testing

```bash
go test ./...
```

## Known Limitations (MVP)

- stdio transport only (no SSE/HTTP transport).
- Resources are documented but read via a generic handler; no dynamic resource templates.
- No prompts endpoint implementation (documented in `docs/mcp-design.md` for future).
- No `create_workflow`, `run_node`, `lock_contract`, `run_contract_check`, `start_self_optimization` tools (documented in design, not in MVP).
- No session management or multi-workflow state tracking.
- No OAuth or dynamic token negotiation.

## Files

| File | Description |
|------|-------------|
| `main.go` | Entry point, MCP server loop, stdio transport |
| `protocol.go` | MCP JSON-RPC 2.0 types (requests, responses, capabilities) |
| `client.go` | Workbench external control API HTTP client |
| `tools.go` | 6 tool definitions and handlers |
| `server_test.go` | 18 unit tests |
| `go.mod` | Go module definition |
