# AI Workflow Workbench Architecture

AI Workflow Workbench is a visual AI Workflow Harness for complex AI tasks. It is responsible for workflow modeling, node decomposition, dependency orchestration, state tracking, context memory, contract locking, progressive disclosure, execution logs, error recovery, bounded self-optimization, DeliveryCenter artifacts, and Web/IDE/MCP/External Agent control surfaces.

It is not a closed AI system. The orchestrator and executor are pluggable:

- `internal orchestrator mode`: Workbench uses its built-in Orchestrator Agent.
- `external orchestrator mode`: Codex, Cursor, Antigravity, Gemini, Claude Code, an MCP Client, a CLI, or another external Agent makes decisions.
- `web_controlled mode`: the Web canvas is visible while an external tool controls workflow state through API.
- `ide_controlled mode`: an IDE plugin acts as control surface and may call external models.
- `mcp_controlled mode`: MCP exposes Harness capabilities while the MCP Client or model remains the orchestrator.
- `manual mode`: the user advances nodes, contracts, context requests, optimization, and delivery.

## Workflow Model

`Workflow` includes Harness-control metadata:

- `orchestrator_mode`: `internal`, `external`, `manual`
- `executor_mode`: `internal`, `external`, `mixed`, `manual`
- `control_mode`: `web_internal`, `web_external_controlled`, `ide_controlled`, `mcp_controlled`, `api_controlled`, `manual`
- `external_orchestrator_name`, `external_orchestrator_source`
- `external_session_id`, `external_trace_id`
- `allow_external_control`, `allow_external_node_output`, `allow_external_delivery_trigger`, `allow_external_self_optimization`
- `delivery_type`, `delivery_status`
- `display_mode`: `auto`, `coding`, `media`, `document`, `debug`
- `delivery_open_mode`: `download`, `open_folder`, `both`, `none`
- `local_workspace_path`, `external_workspace_path`
- `result_preview_mode`: `file_tree`, `image_gallery`, `video_player`, `markdown_preview`, `mixed`
- `external_control_enabled`, `external_control_expires_at`, `external_control_read_only`

`WorkflowNode` includes executor metadata:

- `executor_type`: `internal_llm`, `external_agent`, `external_codex`, `external_cursor`, `external_antigravity`, `external_gemini`, `image_generation`, `video_generation`, `manual`, `webhook`, `mcp_tool`
- `executor_source`: `web`, `ide`, `mcp`, `api`, `cli`, `external_tool`
- `external_executor_name`, `external_task_id`, `external_trace_id`
- `generated_by`, `output_origin`, `output_validation_status`
- `artifact_type`, `expected_delivery_type`

## External Controlled Web Mode

In `web_external_controlled` mode:

1. The user creates a workflow in Web.
2. The user enables external control and receives a one-time token.
3. External tools call `/api/external/workflows/:id/state` and `/nodes`.
4. External tools request progressive context through `/context/request`.
5. External tools either ask Workbench to run a node or execute the node themselves.
6. External tools write output through `/nodes/:node_id/output`.
7. Workbench stores outputs, artifacts, context updates, events, logs, and validation status.
8. The Web canvas displays control mode, external controller, trace id, and recent external events.

Security rules:

- External control requires token authentication.
- Tokens are stored as hashes and only shown once.
- Tokens can carry scopes: `read_state`, `read_nodes`, `request_context`, `run_node`, `write_output`, `write_artifact`, `lock_contract`, `trigger_delivery`, `trigger_self_optimization`, and `admin`.
- The `admin` scope bypasses normal scope checks but does not bypass safety validations (read-only, expiry, revocation).
- External control can be revoked.
- Read-only tokens can inspect and report events without mutation.
- External tools do not receive all context by default.
- Locked contracts cannot be changed directly.
- Artifact writes validate `artifact_type`.
- Writeback validates executor type, artifact size, context JSON, and dangerous command warnings. External code is stored only and is never executed automatically.
- External events are written to audit history.

### Scope-to-Endpoint Mapping

Each external API endpoint requires a specific scope:

| Endpoint | Required Scope | Read-Only Allowed |
|----------|---------------|-------------------|
| `GET /state` | `read_state` | Yes |
| `GET /nodes` | `read_nodes` | Yes |
| `GET /nodes/:id` | `read_nodes` | Yes |
| `POST /context/request` | `request_context` | Yes |
| `POST /nodes/:id/run` | `run_node` | No |
| `POST /nodes/:id/output` | `write_output` | No |
| `POST /nodes/:id/output` (with artifacts) | `write_output` + `write_artifact` | No |
| `POST /contracts/:id/lock` | `lock_contract` | No |
| `POST /contract-check` | `read_state` | Yes |
| `POST /delivery/package` | `trigger_delivery` | No |
| `POST /self-optimize/start` | `trigger_self_optimization` | No |
| `POST /events` | `read_state` | Yes |

### Scope Denial Error Response

When a scope check fails, the response includes structured detail:

```json
{
  "code": 401,
  "message": "external token missing required scope: write_output",
  "error": "insufficient_scope",
  "required_scope": "write_output",
  "current_scopes": ["read_state", "read_nodes", "request_context"]
}
```

All scope denials are audited as `external_access_rejected` events with the denial detail in `payload_json`.

## Web Display Modes

The Web surface is still a visual Harness, but it no longer forces every user into the full debug canvas. `display_mode = auto` resolves by `delivery_type`:

- `code_project` / `vibe_coding` -> **Coding Mode**
- `image_result` / `video_result` -> **Media Mode**
- `document_result` -> Document delivery view
- explicit `debug` -> full Workflow Canvas + RightPanel

### Coding Mode

Coding Mode is used when an external Agent such as Codex, Cursor, Gemini, MiMo, or Claude Code is generating a code project. It shows:

- workflow status, control mode, external Agent, SSE status, and total progress;
- a user-facing stage timeline;
- the current node and latest external event;
- delivery actions such as download, copy local path, or IDE-plugin open entry points;
- code artifact file tree preview;
- Quality Gate status and rerun action;
- advanced/debug details only inside a collapsed section or Debug Mode.

Coding Mode intentionally does not show full prompts, raw context, locked contract detail, model internals, or raw JSON by default.

### Media Mode

Media Mode is used for image and video workflows. It focuses on:

- image gallery and variation preview for `image_result`;
- video player or video link for `video_result`;
- Prompt, negative prompt, storyboard, script, voiceover, and generation parameters;
- clear incomplete-state messaging when only prompts/storyboards exist and no real media has been generated yet;
- external event progress without requiring users to open a log panel.

### Local Folder Opening Safety

External Agents may report a workspace through the output writeback payload:

```json
{
  "workspace": {
    "mode": "local_folder",
    "path": "C:\\Users\\example\\Desktop\\generated-project",
    "openable": true,
    "description": "Codex generated the project locally"
  },
  "delivery": {
    "open_mode": "open_folder",
    "package_ready": false
  }
}
```

Workbench stores the path and shows copy/open affordances, but the Web backend must not execute arbitrary `open`, `start`, or shell commands. Opening a folder is a user-triggered action handled by a trusted local bridge or IDE plugin such as VS Code/Cursor. In a plain Web browser, the UI displays the path and a copy button.

### Scope Presets

The Web UI offers scope presets when generating tokens:

- **Read-only observer**: `read_state`, `read_nodes`
- **External executor**: `read_state`, `read_nodes`, `request_context`, `write_output`, `write_artifact`
- **External orchestrator**: `read_state`, `read_nodes`, `request_context`, `run_node`, `write_output`, `write_artifact`, `trigger_delivery`
- **Admin**: all scopes
- **Custom**: user selects individual scopes

## External Control API

Base path: `/api/external/workflows/:id`

- `GET /state`
- `GET /nodes`
- `GET /nodes/:node_id`
- `POST /context/request`
- `POST /nodes/:node_id/run`
- `POST /nodes/:node_id/output`
- `POST /contracts/:context_id/lock`
- `POST /contract-check`
- `POST /delivery/package`
- `POST /self-optimize/start`
- `POST /events`

## External Output Writeback Protocol

External writeback accepts:

- `output`
- `output_summary`
- `context_digest`
- `generated_by`
- `executor_type`
- `executor_source`
- `external_executor_name`
- `external_task_id`
- `external_trace_id`
- `artifacts`
- `context_updates`
- `contract_candidates`
- `issues`

If `output_summary` is missing, Workbench creates a bounded rule-based summary. `context_updates` are stored as ProjectContext records. `contract_candidates` are stored for confirmation and are not automatically locked. `artifacts` are written to DeliveryCenter. `issues` are recorded as external events and can later feed OptimizationIssue records.

## Executor Types

Code nodes may be executed by Codex, Cursor, Antigravity, Gemini, Claude Code, a webhook, MCP tool, or internal LLM executor. Code artifacts include `code_file`, `code_patch`, `code_zip`, `readme`, `api_doc`, `database_design`, `deployment_doc`, and `test_case`.

Image nodes may be executed by external image generation services. Image artifacts include `image`, `prompt`, `negative_prompt`, `image_params`, and `image_variation`.

Video nodes may be executed by external video generation services. Video artifacts include `video`, `storyboard`, `video_script`, `voiceover`, `shot_prompt`, and `video_params`.

## Delivery

DeliveryCenter is the final artifact surface regardless of control mode. Vibe coding workflows deliver code, patches, README, API docs, database design, deployment docs, tests, and zips. Image workflows deliver images, prompts, parameters, and variations. Video workflows deliver videos or links, storyboard, script, shot prompts, voiceover, and parameters. Document workflows deliver Markdown, JSON, or PDF.

### DeliveryCenter Artifact Display

The Web canvas right panel includes a "交付中心" tab that renders artifacts by type:

- **code_file / code_patch / code_zip**: code preview with syntax coloring, copy, download.
- **readme / api_doc / deployment_doc / database_design / document**: Markdown preview, copy, download.
- **image**: preview when `preview_url` exists; placeholder otherwise.
- **video**: player when `preview_url` or `download_url` exists; placeholder otherwise.
- **prompt / negative_prompt / shot_prompt / image_prompt**: prompt card with expand/collapse, copy.
- **storyboard**: shot cards from `content_json` array, or Markdown fallback.
- **test_case / test_report**: Markdown or JSON preview.

Each artifact card shows `artifact_type`, `source` (internal/external), `generated_by`, `executor_type`, `external_trace_id`, source node, `validation_status`, and `created_at`. External artifacts display a "外部生成" badge with executor metadata.

Filter categories: 全部, 代码, 文档, 图片, 视频, Prompt, 测试, 外部来源.

The `Artifact` model includes: `GeneratedBy`, `ExecutorType`, `PreviewURL`, `DownloadURL`, `ContentJSON`, `ValidationStatus`. External writeback propagates `generated_by` and `executor_type` from the writeback request to each artifact.

## Self-Optimization

Self-optimization may be started by the internal orchestrator or an external tool, but it is bounded. The current external API returns a queued response with `max_iterations: 3`; full OptimizationRun and OptimizationIssue execution remains a TODO.

## Model Plunger Boundary

Model Plunger only tests model connectivity and configuration. It is not the workflow model gateway, not an orchestrator, not a node executor, and not responsible for code/image/video generation, delivery, or self-optimization.
