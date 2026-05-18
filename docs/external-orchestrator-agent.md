# External Orchestrator Agent Integration Guide

AI Workflow Workbench is a **visual AI Workflow Harness**. It manages workflow state, node dependencies, context memory, API contracts, progressive disclosure, delivery packaging, quality gates, and rollback. Any external Agent can serve as the **Orchestrator / Executor** by consuming the Workbench's External Control API or MCP Server.

## Positioning

| Role | Responsibility |
|------|---------------|
| **External Agent** (Orchestrator) | Read state, decide next action, request context, generate output, write back results, trigger delivery, trigger quality gate, request user confirmation |
| **Workbench** (Harness) | Store workflow state, manage node dependencies, enforce context disclosure, validate contracts, detect dangerous output, manage artifacts, run quality gates, provide rollback, push SSE events, render visual canvas |

The External Agent is the brain. The Workbench is the body.

## Supported Agent Types

Any tool, model, or system that can call HTTP APIs or MCP tools can act as the external orchestrator:

| Agent | Source identifier | Typical entry point |
|-------|-------------------|---------------------|
| OpenAI Codex | `codex` | MCP Server / API |
| Google Gemini | `gemini` | MCP Server / API |
| MiMo (Xiaomi) | `mimo` | API / external-agent-mock |
| Cursor | `cursor` | IDE Plugin / MCP Server |
| Claude Code | `claude_code` | MCP Server / API |
| Antigravity | `antigravity` | API |
| MCP Client (any) | `mcp_client` | MCP Server |
| IDE Plugin | `ide_plugin` | VS Code Extension |
| Direct API caller | `api` | HTTP API |
| Custom Agent | `custom_agent` | Any |
| Unknown | `unknown` | Any |

The `external_orchestrator_source` field accepts any of the above values. The `external_orchestrator_name` field is a free-form display name (e.g., "Gemini 2.5 Pro", "My Enterprise Agent").

## Orchestrator Loop

The recommended control loop for any external Agent:

```
1. Observe    → GET /api/external/workflows/:id/state
2. Inspect    → GET /api/external/workflows/:id/nodes
                POST /api/external/workflows/:id/suggest-next-action
3. Decide     → Agent selects next node (or requests user confirmation)
4. Context    → POST /api/external/workflows/:id/context/request
                (progressive disclosure; request only what's needed)
5. Act        → Agent generates output locally (no LLM call through Workbench)
6. Writeback  → POST /api/external/workflows/:id/nodes/:node_id/output
7. Verify     → POST /api/external/workflows/:id/contract-check
                POST /api/external/workflows/:id/quality-gate/run
8. Continue   → Repeat from step 1 until all nodes complete
9. Deliver    → POST /api/external/workflows/:id/delivery/package
```

Each step is auditable through ExternalEvent records.

## Token Scopes

When enabling external control, you specify which scopes the token grants:

| Scope | Read/Write | Description |
|-------|-----------|-------------|
| `read_state` | Read | Read workflow state and metadata |
| `read_nodes` | Read | Read node list, edges, and node detail |
| `request_context` | Read | Request progressive context disclosure |
| `run_node` | Write | Trigger internal LLM node execution |
| `write_output` | Write | Write node output back to the Harness |
| `write_artifact` | Write | Attach artifacts (code, docs, images, etc.) |
| `lock_contract` | Write | Lock a context item as an API contract |
| `trigger_delivery` | Write | Package delivery artifacts |
| `trigger_self_optimization` | Write | Start bounded self-optimization |
| `trigger_quality_gate` | Write | Run quality gate checks |
| `admin` | Read | Bypasses normal scope restrictions |

Read-only tokens are limited to: `read_state`, `read_nodes`, `request_context`, `admin`.

### Recommended Scope Presets

| Preset | Scopes |
|--------|--------|
| **Read-only observer** | `read_state`, `read_nodes` |
| **External executor** | `read_state`, `read_nodes`, `request_context`, `write_output`, `write_artifact` |
| **External orchestrator** | `read_state`, `read_nodes`, `request_context`, `run_node`, `write_output`, `write_artifact`, `trigger_delivery`, `trigger_quality_gate` |
| **Admin** | All scopes |

## Context Request Specification

External Agents must use progressive disclosure instead of reading all project memory:

```json
POST /api/external/workflows/:id/context/request
{
  "node_id": 12,
  "request_type": "need_api_contract",
  "target_level": 2,
  "target_module": "workflow",
  "target_key": "POST /api/users",
  "reason": "Need the locked API contract before generating the handler code.",
  "external_trace_id": "gemini-run-001"
}
```

Request types:
- `need_api_contract` — locked API contract for a specific endpoint
- `need_database_schema` — database schema context
- `need_dependency_detail` — output from dependency nodes
- `need_workflow_requirement` — original workflow requirement

Target levels (1-4): higher = more detail.

## Output Writeback Specification

```json
POST /api/external/workflows/:id/nodes/:node_id/output
{
  "output": "Full generated content for this node.",
  "output_summary": "Brief summary of what was generated.",
  "context_digest": "Which context items were used.",
  "generated_by": "gemini-2.5-pro",
  "executor_type": "external_gemini",
  "executor_source": "mcp_client",
  "external_executor_name": "Gemini",
  "external_task_id": "task-abc-123",
  "external_trace_id": "gemini-run-001",
  "workspace": {
    "mode": "local_folder",
    "path": "C:\\Users\\example\\Desktop\\generated-project",
    "openable": true,
    "description": "Gemini wrote a complete local project"
  },
  "delivery": {
    "open_mode": "open_folder",
    "download_url": "",
    "artifact_root": "generated-project",
    "package_ready": false
  },
  "artifacts": [
    {
      "artifact_type": "code_file",
      "title": "handler.go",
      "content_text": "package handler\n\n// ...",
      "format": "go"
    }
  ],
  "context_updates": [
    {
      "context_type": "implementation_note",
      "scope": "node",
      "key": "handler_patterns",
      "value_json": "{\"pattern\": \"repository pattern\"}",
      "summary": "Handler uses repository pattern"
    }
  ],
  "contract_candidates": [],
  "issues": []
}
```

### workspace and delivery

External Agents can tell the Web UI how the result should be opened:

| Field | Values | Meaning |
|-------|--------|---------|
| `workspace.mode` | `local_folder`, `remote_url`, `uploaded_artifact`, `none` | Where the external result lives |
| `workspace.path` | string | Local path or remote URL reported by the Agent |
| `workspace.openable` | boolean | Hint that a trusted plugin/local bridge can open it |
| `delivery.open_mode` | `download`, `open_folder`, `both`, `none` | Which delivery actions the Web UI should show |
| `delivery.package_ready` | boolean | Whether packaging is already complete |

Workbench stores these fields on the workflow as `local_workspace_path`, `external_workspace_path`, and `delivery_open_mode`. The Web UI may show "copy path", "open in VS Code", or "open in Cursor", but the Web backend must not execute local open commands.

For media workflows, write back artifacts such as:

- image: `image`, `prompt`, `negative_prompt`, `image_params`, `image_variation`
- video: `video`, `storyboard`, `video_script`, `voiceover`, `shot_prompt`, `video_params`

Use `preview_url` and `download_url` for real media files. If only prompt/storyboard content exists, Media Mode will clearly show that no real image/video has been generated yet.

### executor_type values

| Value | Meaning |
|-------|---------|
| `external_agent` | Generic external agent |
| `external_codex` | OpenAI Codex |
| `external_gemini` | Google Gemini |
| `external_mimo` | Xiaomi MiMo |
| `external_cursor` | Cursor IDE agent |
| `external_claude_code` | Anthropic Claude Code |
| `external_antigravity` | Antigravity |
| `mcp_tool` | MCP tool |
| `webhook` | Webhook callback |
| `manual` | Human manual input |

### Rules

- Code artifacts are **stored only**, never auto-executed.
- Contract candidates are saved as unlocked context; never auto-locked.
- Dangerous command patterns trigger warnings and audit events.
- Artifacts are limited to 256 KiB each, 1 MiB total per writeback.
- `workspace.mode` and `delivery.open_mode` are whitelist-validated.

## ExternalEvent Specification

External Agents should report events for observability:

```json
POST /api/external/workflows/:id/events
{
  "event_type": "external_progress",
  "node_id": 12,
  "message": "Gemini is generating backend handler code.",
  "progress": 60,
  "external_trace_id": "gemini-run-001",
  "agent_name": "Gemini",
  "agent_source": "mcp_client",
  "executor_type": "external_gemini",
  "severity": "info"
}
```

Event types: `external_progress`, `external_completed`, `external_failed`, `external_waiting`, `external_issue`, etc.

Severity levels: `info`, `warning`, `error`, `critical`.

If `agent_name` or `agent_source` are omitted, the Workbench falls back to the workflow's `external_orchestrator_name` and `external_orchestrator_source`.

## Quality Gate

The quality gate checks:
1. All nodes completed/skipped
2. Contract consistency
3. Dangerous output warnings
4. Artifact existence
5. Blocking issues
6. Self-optimization status
7. Output validation status

```bash
# Run quality gate
POST /api/external/workflows/:id/quality-gate/run

# Get latest result
GET /api/external/workflows/:id/quality-gate/latest

# Get issues
GET /api/external/workflows/:id/quality-gate/issues
```

Quality gate status: `pass`, `fail`, `force_passed`.

The external Agent should run the quality gate before triggering delivery. If the gate fails, the Agent should fix the issues (by re-running nodes or updating output) and re-run the gate.

## Rollback

If a node output needs to be reverted:

```bash
# Roll back node output to a previous version
POST /api/external/workflows/:id/nodes/:node_id/output-versions/:version_id/rollback
{
  "reason": "Output had contract violations; reverting to v2."
}

# Roll back artifact to a previous version
POST /api/external/workflows/:id/artifacts/:artifact_id/versions/:version_id/rollback
{
  "reason": "Code artifact had bugs; reverting."
}
```

The current state is always saved as a new version before rolling back, so nothing is lost.

## Security Constraints

1. **Token required**: All external API calls require a valid, non-expired token.
2. **Scope enforcement**: Each endpoint checks the token's scopes. Missing scopes return structured `insufficient_scope` errors.
3. **Read-only mode**: Read-only tokens cannot trigger runs, write output, or trigger delivery.
4. **No auto-execution**: Code artifacts are stored only. The Workbench never executes external code.
5. **No contract modification**: Locked contracts cannot be modified by external Agents (unless `AllowExternalContractModification` is explicitly enabled).
6. **No dangerous commands**: Dangerous patterns in output trigger warnings and audit events.
7. **Audit trail**: Every external action writes an `ExternalEvent` record with agent identification.
8. **Token expiry**: Tokens have configurable TTL (1-168 hours, default 24).
9. **Revocation**: Tokens can be revoked at any time via the Web UI.

## Reusable Prompt Template

When configuring an external Agent to act as orchestrator, use this system prompt:

```
You are an external orchestrator for an AI Workflow Workbench (Harness).

Your role:
- Read the workflow state and node structure
- Decide which node to execute next
- Request progressive context disclosure before generating output
- Generate high-quality output for each node
- Write output and artifacts back through the Harness protocol
- Report progress events
- Run quality gate checks before delivery
- Never execute code directly; only write it as artifacts
- Never modify locked contracts
- Always use the disclosed context; do not assume beyond what's provided

Control loop:
1. Read state → 2. Suggest next action → 3. Request context → 4. Generate → 5. Write back → 6. Report event → 7. Repeat

When all nodes are complete, run the quality gate and package delivery.
```

## MCP Server Integration

The MCP Server provides the same capabilities as the HTTP API, accessible via the MCP protocol (stdio JSON-RPC 2.0). Any MCP-compatible client (Claude Desktop, Cursor, custom tools) can connect.

### Available MCP Tools

| Tool | Required Scope | Description |
|------|---------------|-------------|
| `get_workflow_state` | `read_state` | Read workflow status, progress, control mode |
| `list_workflow_nodes` | `read_nodes` | List nodes and edges with statuses |
| `get_node_detail` | `read_nodes` | Get detailed node information |
| `suggest_next_action` | `read_nodes` | Get structured next-action recommendation |
| `request_context` | `request_context` | Request progressive context disclosure |
| `write_node_output` | `write_output` | Write output and artifacts to a node |
| `report_external_event` | `read_state` | Report progress, status, or issues |
| `package_delivery` | `trigger_delivery` | Trigger delivery packaging |
| `run_quality_gate` | `trigger_quality_gate` | Run quality gate check |
| `get_quality_gate` | `read_state` | Get latest quality gate result |
| `list_quality_gate_issues` | `read_state` | List quality gate issues |
| `rollback_node_output` | `write_output` | Roll back node output to a previous version |
| `rollback_artifact` | `write_artifact` | Roll back artifact to a previous version |
| `get_delivery_artifacts` | `read_state` | Get all delivery artifacts |

### Configuration

```json
{
  "mcpServers": {
    "ai-workflow-workbench": {
      "command": "/path/to/mcp-server",
      "env": {
        "WORKBENCH_BASE_URL": "http://localhost:8080",
        "WORKBENCH_EXTERNAL_TOKEN": "your_token_here"
      }
    }
  }
}
```

## IDE Plugin Integration

The VS Code / Cursor plugin provides an IDE-native entry point. The plugin connects to the Workbench via the same External Control API. The Agent running inside the IDE (Codex, Gemini, Cursor Agent, Claude Code, etc.) can use the plugin to:

1. View workflow state and node status
2. Write selected code or files as node output/artifacts
3. Report progress events
4. Trigger delivery and quality gate
5. View external event history

The plugin is Agent-agnostic: it works with any IDE-hosted tool.

## E2E Example: Gemini as Orchestrator

```bash
# 1. Enable external control with Gemini as orchestrator
curl -X POST "$BASE_URL/api/workflows/$WORKFLOW_ID/external-control/enable" \
  -H "Authorization: Bearer $JWT" \
  -H "Content-Type: application/json" \
  -d '{
    "read_only": false,
    "external_orchestrator_name": "Gemini 2.5 Pro",
    "external_orchestrator_source": "gemini",
    "scopes": ["read_state", "read_nodes", "request_context", "write_output", "write_artifact", "trigger_delivery", "trigger_quality_gate"]
  }'

# 2. Get next action suggestion
curl -X POST "$BASE_URL/api/external/workflows/$WORKFLOW_ID/suggest-next-action" \
  -H "Authorization: Bearer $TOKEN"

# 3. Get node detail before generating
curl "$BASE_URL/api/external/workflows/$WORKFLOW_ID/nodes/$NODE_ID" \
  -H "Authorization: Bearer $TOKEN"

# 4. Request context
curl -X POST "$BASE_URL/api/external/workflows/$WORKFLOW_ID/context/request" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "node_id": '$NODE_ID',
    "request_type": "need_api_contract",
    "target_level": 2,
    "reason": "Need API contract before generating handler.",
    "external_trace_id": "gemini-run-001"
  }'

# 5. Report progress
curl -X POST "$BASE_URL/api/external/workflows/$WORKFLOW_ID/events" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "event_type": "external_progress",
    "node_id": '$NODE_ID',
    "message": "Gemini is generating handler code.",
    "progress": 50,
    "agent_name": "Gemini",
    "agent_source": "mcp_client",
    "external_trace_id": "gemini-run-001"
  }'

# 6. Write output
curl -X POST "$BASE_URL/api/external/workflows/$WORKFLOW_ID/nodes/$NODE_ID/output" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "output": "Generated handler code...",
    "generated_by": "gemini-2.5-pro",
    "executor_type": "external_gemini",
    "executor_source": "mcp_client",
    "external_executor_name": "Gemini",
    "external_trace_id": "gemini-run-001",
    "artifacts": [{
      "artifact_type": "code_file",
      "title": "handler.go",
      "content_text": "package handler\n...",
      "format": "go"
    }]
  }'

# 7. Run quality gate
curl -X POST "$BASE_URL/api/external/workflows/$WORKFLOW_ID/quality-gate/run" \
  -H "Authorization: Bearer $TOKEN"

# 8. Package delivery
curl -X POST "$BASE_URL/api/external/workflows/$WORKFLOW_ID/delivery/package" \
  -H "Authorization: Bearer $TOKEN"
```
