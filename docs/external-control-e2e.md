# External Control E2E

This guide verifies `web_external_controlled` mode end to end. In this mode, the Web canvas remains the visual Harness while an external Agent (Codex, Gemini, MiMo, Cursor, Claude Code, Antigravity, MCP Client, or any custom tool) controls progress through `/api/external/workflows/...`.

The Workbench is Agent-agnostic: any tool that can call HTTP APIs can serve as the external orchestrator.

## Variables

```bash
BASE_URL=http://localhost:8080
JWT=your_logged_in_web_jwt
WORKFLOW_ID=1
NODE_ID=12
TRACE_ID=codex-run-001
```

PowerShell:

```powershell
$BASE_URL = "http://localhost:8080"
$JWT = "your_logged_in_web_jwt"
$WORKFLOW_ID = 1
$NODE_ID = 12
$TRACE_ID = "codex-run-001"
```

## 1. Create A Workflow

Create workflows through the normal Web flow or the existing authenticated API:

```bash
curl -X POST "$BASE_URL/api/workflows/analyze" \
  -H "Authorization: Bearer $JWT" \
  -H "Content-Type: application/json" \
  -d '{
    "original_requirement": "Build a small API workflow and deliver code artifacts",
    "model_provider_id": 1
  }'
```

Open the workflow in Web. It starts as `web_internal` unless you enable external control.

## 2. Enable `web_external_controlled` And Generate Token

Writable full-flow token:

```bash
curl -X POST "$BASE_URL/api/workflows/$WORKFLOW_ID/external-control/enable" \
  -H "Authorization: Bearer $JWT" \
  -H "Content-Type: application/json" \
  -d '{
    "read_only": false,
    "external_orchestrator_name": "Codex Mock",
    "external_orchestrator_source": "codex",
    "external_session_id": "codex-session-001",
    "expires_in_hours": 24,
    "scopes": [
      "read_state",
      "read_nodes",
      "request_context",
      "run_node",
      "write_output",
      "write_artifact",
      "trigger_delivery",
      "trigger_self_optimization"
    ]
  }'
```

Save the returned `token`. It is shown once. Workbench stores only the hash.

```bash
TOKEN=returned_external_control_token
```

## 3. Read Workflow State

```bash
curl "$BASE_URL/api/external/workflows/$WORKFLOW_ID/state" \
  -H "Authorization: Bearer $TOKEN"
```

Required scope: `read_state`.

## 4. Read Nodes And Dependencies

```bash
curl "$BASE_URL/api/external/workflows/$WORKFLOW_ID/nodes" \
  -H "Authorization: Bearer $TOKEN"
```

Required scope: `read_nodes`.

## 5. Request Progressive Context

External tools must request context instead of reading all memory:

```bash
curl -X POST "$BASE_URL/api/external/workflows/$WORKFLOW_ID/context/request" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "node_id": 12,
    "request_type": "need_api_contract",
    "target_level": 2,
    "target_module": "workflow",
    "target_key": "POST /api/workflows/analyze",
    "reason": "External Codex needs the locked API contract before writing the handler.",
    "external_trace_id": "codex-run-001"
  }'
```

Required scope: `request_context`.

## 6. Write Node Output

```bash
curl -X POST "$BASE_URL/api/external/workflows/$WORKFLOW_ID/nodes/$NODE_ID/output" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "output": "Generated implementation notes from an external agent.",
    "output_summary": "External agent completed implementation notes.",
    "context_digest": "Used API contract and workflow requirement.",
    "generated_by": "codex",
    "executor_type": "external_codex",
    "executor_source": "external_tool",
    "external_executor_name": "Codex",
    "external_task_id": "task-001",
    "external_trace_id": "codex-run-001"
  }'
```

Required scope: `write_output`.

## 7. Write Artifacts

Artifacts are included in the same writeback request:

```bash
curl -X POST "$BASE_URL/api/external/workflows/$WORKFLOW_ID/nodes/$NODE_ID/output" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "output": "Code artifact written by external Codex.",
    "output_summary": "Created workflow handler artifact.",
    "generated_by": "codex",
    "executor_type": "external_codex",
    "external_trace_id": "codex-run-001",
    "artifacts": [
      {
        "artifact_type": "code_file",
        "title": "workflow_handler.go",
        "content_text": "package handler\n\n// external code is stored only, never auto-executed\n",
        "format": "go"
      },
      {
        "artifact_type": "api_doc",
        "title": "workflow_api.md",
        "content_text": "# Workflow API\n\nDocumented by external agent.\n",
        "format": "markdown"
      }
    ]
  }'
```

Required scopes: `write_output`, plus `write_artifact` when artifacts are present.

## 8. Report External Event

```bash
curl -X POST "$BASE_URL/api/external/workflows/$WORKFLOW_ID/events" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "event_type": "external_progress",
    "node_id": 12,
    "message": "Codex is generating workflow_handler.go",
    "progress": 60,
    "external_trace_id": "codex-run-001"
  }'
```

The Web canvas External Events panel shows this event.

## 9. Trigger Delivery Package

```bash
curl -X POST "$BASE_URL/api/external/workflows/$WORKFLOW_ID/delivery/package" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"external_trace_id":"codex-run-001"}'
```

Required scope: `trigger_delivery`.

## 10. Happy Path Script

```bash
BASE_URL=http://localhost:8080
JWT=your_logged_in_web_jwt
WORKFLOW_ID=1
NODE_ID=12
TRACE_ID=codex-run-001

TOKEN=$(curl -s -X POST "$BASE_URL/api/workflows/$WORKFLOW_ID/external-control/enable" \
  -H "Authorization: Bearer $JWT" \
  -H "Content-Type: application/json" \
  -d '{"read_only":false,"external_orchestrator_name":"Codex Mock","external_orchestrator_source":"codex","scopes":["read_state","read_nodes","request_context","write_output","write_artifact","trigger_delivery"]}' \
  | sed -n 's/.*"token":"\([^"]*\)".*/\1/p')

curl "$BASE_URL/api/external/workflows/$WORKFLOW_ID/state" -H "Authorization: Bearer $TOKEN"
curl "$BASE_URL/api/external/workflows/$WORKFLOW_ID/nodes" -H "Authorization: Bearer $TOKEN"

curl -X POST "$BASE_URL/api/external/workflows/$WORKFLOW_ID/context/request" \
  -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d "{\"node_id\":$NODE_ID,\"request_type\":\"need_api_contract\",\"target_level\":2,\"target_module\":\"workflow\",\"target_key\":\"POST /api/workflows/analyze\",\"reason\":\"Need contract for external generation\",\"external_trace_id\":\"$TRACE_ID\"}"

curl -X POST "$BASE_URL/api/external/workflows/$WORKFLOW_ID/events" \
  -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d "{\"event_type\":\"external_progress\",\"node_id\":$NODE_ID,\"message\":\"Generating output\",\"progress\":60,\"external_trace_id\":\"$TRACE_ID\"}"

curl -X POST "$BASE_URL/api/external/workflows/$WORKFLOW_ID/nodes/$NODE_ID/output" \
  -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d "{\"output\":\"External output\",\"output_summary\":\"External output summary\",\"generated_by\":\"codex\",\"executor_type\":\"external_codex\",\"external_trace_id\":\"$TRACE_ID\",\"artifacts\":[{\"artifact_type\":\"code_file\",\"title\":\"workflow_handler.go\",\"content_text\":\"package handler\\n\",\"format\":\"go\"}]}"

curl -X POST "$BASE_URL/api/external/workflows/$WORKFLOW_ID/delivery/package" \
  -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d "{\"external_trace_id\":\"$TRACE_ID\"}"
```

## 11. Failure Cases

### Token Expired

Generate a short token and wait until it expires:

```bash
curl -X POST "$BASE_URL/api/workflows/$WORKFLOW_ID/external-control/enable" \
  -H "Authorization: Bearer $JWT" \
  -H "Content-Type: application/json" \
  -d '{"read_only":false,"expires_in_hours":1}'
```

After expiry, external calls return `external control token expired` and an `external_access_rejected` audit event is written.

### Token Revoked

```bash
curl -X POST "$BASE_URL/api/workflows/$WORKFLOW_ID/external-control/revoke" \
  -H "Authorization: Bearer $JWT"
```

Subsequent external calls return `external control is disabled`.

### Read-Only Mode Blocks Writes

```bash
curl -X POST "$BASE_URL/api/workflows/$WORKFLOW_ID/external-control/enable" \
  -H "Authorization: Bearer $JWT" \
  -H "Content-Type: application/json" \
  -d '{"read_only":true}'
```

`GET /state`, `GET /nodes`, and context requests are allowed. `POST /nodes/:node_id/output`, `run`, delivery, and self-optimization return `external control is read-only`.

### Context Permission Insufficient

Create a token without `request_context`:

```bash
curl -X POST "$BASE_URL/api/workflows/$WORKFLOW_ID/external-control/enable" \
  -H "Authorization: Bearer $JWT" \
  -H "Content-Type: application/json" \
  -d '{"read_only":false,"scopes":["read_state","read_nodes"]}'
```

Then `POST /context/request` returns structured scope denial:

```json
{
  "code": 401,
  "message": "external token missing required scope: request_context",
  "error": "insufficient_scope",
  "required_scope": "request_context",
  "current_scopes": ["read_state", "read_nodes"]
}
```

An `external_access_rejected` audit event is written with the denial detail in `payload_json`.

### Scope Denial For Write Output

Create a token with only read scopes:

```bash
curl -X POST "$BASE_URL/api/workflows/$WORKFLOW_ID/external-control/enable" \
  -H "Authorization: Bearer $JWT" \
  -H "Content-Type: application/json" \
  -d '{"read_only":false,"scopes":["read_state","read_nodes","request_context"]}'
```

Then `POST /nodes/:node_id/output` returns:

```json
{
  "code": 401,
  "message": "external token missing required scope: write_output",
  "error": "insufficient_scope",
  "required_scope": "write_output",
  "current_scopes": ["read_state", "read_nodes", "request_context"]
}
```

### Scope Denial For Delivery

Without `trigger_delivery` scope, `POST /delivery/package` returns:

```json
{
  "code": 401,
  "message": "external token missing required scope: trigger_delivery",
  "error": "insufficient_scope",
  "required_scope": "trigger_delivery",
  "current_scopes": ["read_state", "read_nodes"]
}
```

### Admin Scope Bypasses Normal Checks

A token with `admin` scope can call any endpoint. Admin does not bypass read-only mode, expiry, or revocation — only normal scope restrictions.

### Contract Conflict

Current contract checking is wired into writeback but still uses the existing placeholder checker. Contract candidates are saved as unlocked `ProjectContext` candidates and never auto-locked. When real contract checking is implemented, conflicts should mark the node validation as failed or warning and write an external audit event.

### Illegal Artifact Type

```bash
curl -X POST "$BASE_URL/api/external/workflows/$WORKFLOW_ID/nodes/$NODE_ID/output" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"output":"bad artifact","executor_type":"external_codex","artifacts":[{"artifact_type":"shell_execute","title":"bad","content_text":"rm -rf /"}]}'
```

Workbench returns `unsupported artifact_type: shell_execute` and writes `external_writeback_rejected`.

### Artifact Too Large

Artifacts are limited to 256 KiB each and 1 MiB total per writeback request. Oversized artifacts are rejected and audited.

### Dangerous Commands

Dangerous command patterns in output or code artifacts are not executed. Workbench stores the output, marks validation with `warning`, and writes `external_writeback_warning` audit events.

## 12. Viewing Artifacts In DeliveryCenter

After writing artifacts through the external writeback protocol, open the workflow in the Web canvas and click the "交付中心" tab in the right panel. The DeliveryCenter displays all artifacts grouped by type with:

- Code files: syntax preview, copy, download.
- Documents: Markdown rendering, copy, download.
- Images: preview when `preview_url` is provided; placeholder otherwise.
- Videos: player when `preview_url`/`download_url` is provided; placeholder otherwise.
- Prompts: prompt card with expand/collapse for long text.
- Storyboards: shot cards from `content_json` array.

Each card shows the artifact source (internal/external), `generated_by`, `executor_type`, `external_trace_id`, source node title, and `validation_status`. Use the filter bar to narrow by category: 代码, 文档, 图片, 视频, Prompt, 测试, 外部来源.

To verify via API:

```bash
curl "$BASE_URL/api/workflows/$WORKFLOW_ID/artifacts" \
  -H "Authorization: Bearer $JWT"
```

Returns `{ "artifacts": [...], "delivery_type": "...", "delivery_status": "...", "total": N }`. Each artifact includes `node_title`, `node_status`, `generated_by`, `executor_type`, `preview_url`, `download_url`, and `validation_status`.

## 13. Suggest Next Action

Get a structured recommendation for the next action. This does not call any LLM; it is purely state-based.

```bash
curl -X POST "$BASE_URL/api/external/workflows/$WORKFLOW_ID/suggest-next-action" \
  -H "Authorization: Bearer $TOKEN"
```

Required scope: `read_state`.

Response:

```json
{
  "code": 0,
  "data": {
    "workflow_id": 1,
    "recommended_focus": "run_next_pending_node",
    "summary": "There are 2 executable node(s). Suggested: run 'Backend Handler' first.",
    "next_available_nodes": [
      {
        "node_id": 12,
        "title": "Backend Handler",
        "node_type": "code_generation",
        "reason": "All dependencies completed; node is ready to execute.",
        "required_context_levels": [0, 2]
      }
    ],
    "failed_nodes": [],
    "blocked_nodes": [],
    "contract_risks": [],
    "quality_gate_status": "not_checked",
    "delivery_status": "pending",
    "requires_user_confirmation": false
  }
}
```

Possible `recommended_focus` values:
- `run_next_pending_node` — there are executable nodes
- `fix_failed_node` — some nodes have failed
- `request_more_context` — context requests are pending
- `wait_user_confirmation` — context requests need user approval
- `fix_quality_gate_issues` — quality gate has issues
- `package_delivery` — all nodes complete, ready to deliver
- `workflow_completed` — workflow is fully done

## 14. Quality Gate

### Run Quality Gate

```bash
curl -X POST "$BASE_URL/api/external/workflows/$WORKFLOW_ID/quality-gate/run" \
  -H "Authorization: Bearer $TOKEN"
```

Required scope: `trigger_quality_gate`.

Response includes `result` (with `status`, `issue_count`) and `issues` array.

### Get Latest Quality Gate

```bash
curl "$BASE_URL/api/external/workflows/$WORKFLOW_ID/quality-gate/latest" \
  -H "Authorization: Bearer $TOKEN"
```

Required scope: `read_state`.

### Get Quality Gate Issues

```bash
curl "$BASE_URL/api/external/workflows/$WORKFLOW_ID/quality-gate/issues" \
  -H "Authorization: Bearer $TOKEN"
```

Required scope: `read_state`.

## 15. Rollback

### Roll Back Node Output

```bash
curl -X POST "$BASE_URL/api/external/workflows/$WORKFLOW_ID/nodes/$NODE_ID/output-versions/$VERSION_ID/rollback" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"reason": "Output had contract violations; reverting to v2."}'
```

Required scope: `write_output`.

The current output is saved as a new version before the rollback.

### Roll Back Artifact

```bash
curl -X POST "$BASE_URL/api/external/workflows/$WORKFLOW_ID/artifacts/$ARTIFACT_ID/versions/$VERSION_ID/rollback" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"reason": "Code artifact had bugs; reverting."}'
```

Required scope: `write_artifact`.

### Get Delivery Artifacts (External)

```bash
curl "$BASE_URL/api/external/workflows/$WORKFLOW_ID/artifacts" \
  -H "Authorization: Bearer $TOKEN"
```

Required scope: `read_state`.

## 16. Agent-Agnostic Examples

The same API works for any external Agent. Here are enable examples:

### Gemini

```bash
curl -X POST "$BASE_URL/api/workflows/$WORKFLOW_ID/external-control/enable" \
  -H "Authorization: Bearer $JWT" \
  -H "Content-Type: application/json" \
  -d '{
    "read_only": false,
    "external_orchestrator_name": "Gemini 2.5 Pro",
    "external_orchestrator_source": "gemini",
    "scopes": ["read_state", "read_nodes", "request_context", "write_output", "write_artifact", "trigger_delivery", "trigger_quality_gate"]
  }'
```

### MiMo

```bash
curl -X POST "$BASE_URL/api/workflows/$WORKFLOW_ID/external-control/enable" \
  -H "Authorization: Bearer $JWT" \
  -H "Content-Type: application/json" \
  -d '{
    "read_only": false,
    "external_orchestrator_name": "MiMo-7B-RL",
    "external_orchestrator_source": "mimo",
    "scopes": ["read_state", "read_nodes", "request_context", "write_output", "write_artifact", "trigger_delivery", "trigger_quality_gate"]
  }'
```

### Claude Code

```bash
curl -X POST "$BASE_URL/api/workflows/$WORKFLOW_ID/external-control/enable" \
  -H "Authorization: Bearer $JWT" \
  -H "Content-Type: application/json" \
  -d '{
    "read_only": false,
    "external_orchestrator_name": "Claude Code",
    "external_orchestrator_source": "claude_code",
    "scopes": ["read_state", "read_nodes", "request_context", "write_output", "write_artifact", "trigger_delivery", "trigger_quality_gate"]
  }'
```

### Custom Enterprise Agent

```bash
curl -X POST "$BASE_URL/api/workflows/$WORKFLOW_ID/external-control/enable" \
  -H "Authorization: Bearer $JWT" \
  -H "Content-Type: application/json" \
  -d '{
    "read_only": false,
    "external_orchestrator_name": "Enterprise Agent v2",
    "external_orchestrator_source": "custom_agent",
    "scopes": ["read_state", "read_nodes", "request_context", "run_node", "write_output", "write_artifact", "trigger_delivery", "trigger_quality_gate"]
  }'
```
