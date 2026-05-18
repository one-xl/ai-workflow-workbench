# IDE Plugin Design

The IDE plugin is an external control entry and progress observer for AI Workflow Workbench. It does not need to duplicate the full Web application. It lets IDE-hosted tools such as Codex, Cursor, Cline, Antigravity, Gemini, Claude Code, MiMo, or another external model act as the external orchestrator or as node executors.

The plugin is **Agent-agnostic**: it provides the interface, and the actual Agent running inside the IDE (whether it's Codex, Gemini, Cursor's built-in agent, Claude Code, or any other tool) uses the Workbench protocol to read state, write output, and report events. The Workbench is the Harness; the IDE Agent is the Orchestrator.

## Responsibilities

- Show workflow progress.
- Show node state and dependency status.
- Request progressive context for the current node.
- Run a node through Workbench when desired.
- Write back externally generated output.
- Write code, image, video, document, or test artifacts.
- Display contract conflicts and context approval requests.
- Open the Web canvas for full visualization.
- Trigger DeliveryCenter packaging.
- Report external events such as progress, waiting for user, completed, or failed.
- Open local workspaces on behalf of the user when an external Agent reports a generated project path.

## Control Modes

IDE control uses `control_mode = ide_controlled`, `orchestrator_mode = external`, and usually `executor_mode = mixed` or `external`.

An IDE model can make decisions, ask Workbench for context, execute locally, and write back output. Workbench remains responsible for state, context memory, contract checks, audit events, delivery, and bounded self-optimization.

## Writeback

IDE plugins should use the same External Output Writeback Protocol as Web external controlled mode:

- `output`
- `output_summary`
- `generated_by`
- `executor_type`
- `external_trace_id`
- `artifacts`
- `context_updates`
- `contract_candidates`
- `issues`

Contract candidates are never auto-locked. The plugin should show that user confirmation is needed when the Harness reports a pending contract candidate or conflict.

When an external Agent writes a code project locally, the writeback payload may include:

```json
{
  "workspace": {
    "mode": "local_folder",
    "path": "C:\\Users\\example\\Desktop\\generated-project",
    "openable": true
  },
  "delivery": {
    "open_mode": "open_folder"
  }
}
```

The Web backend stores and displays this path but does not run local open commands. The IDE plugin is the trusted place to implement user-triggered actions such as "Open Folder", "Open in VS Code", or "Open in Cursor". The plugin must show the path before opening it and must never auto-open a path only because an external Agent reported it.

## VS Code / Cursor Plugin MVP (2026-05-16)

### Location

`ide-plugins/vscode-workbench-companion/`

### Implemented Features

The VS Code plugin MVP provides a sidebar Companion panel with:

1. **Workflow 状态 Tree View** — Shows workflow title, status, progress, control mode, delivery status, and node list with status icons.
2. **External Events Tree View** — Shows the 50 most recent external events with type, timestamp, node ID, and message.
3. **Write Selection to Node Output** — Quick Pick node selection + write selected text as node output.
4. **Write Current File as Artifact** — Quick Pick node selection + write current file as `code_file` artifact.
5. **Package Delivery** — Triggers delivery packaging via external API.
6. **Show Quality Gate** — Displays latest quality gate result and issues.
7. **Report External Event** — Manual external event reporting with type and message.
8. **Configure Connection** — Interactive setup for baseUrl, workflowId, externalToken.
9. **Auto-refresh** — Configurable interval (default 10s) for tree view refresh.
10. **Open Web Canvas** — Opens the workflow in the browser.

### Configuration

| Setting | Default | Description |
|---------|---------|-------------|
| `aiWorkflowWorkbench.baseUrl` | `http://localhost:8080` | Workbench base URL |
| `aiWorkflowWorkbench.workflowId` | `""` | Workflow ID |
| `aiWorkflowWorkbench.externalToken` | `""` | External control token |
| `aiWorkflowWorkbench.autoRefreshIntervalSeconds` | `10` | Auto-refresh interval |

### API Usage

The plugin uses the Workbench External Control API with token authentication:

- `GET /api/external/workflows/:id/state` — Read workflow state (scope: `read_state`)
- `GET /api/external/workflows/:id/nodes` — Read node list (scope: `read_nodes`)
- `POST /api/external/workflows/:id/nodes/:node_id/output` — Write node output (scope: `write_output` + `write_artifact`)
- `POST /api/external/workflows/:id/events` — Report external event (scope: `read_state`)
- `POST /api/external/workflows/:id/delivery/package` — Trigger delivery (scope: `trigger_delivery`)
- `GET /api/workflows/:id/external-events` — List external events (authenticated)
- `GET /api/workflows/:id/quality-gate/latest` — Get latest quality gate result (authenticated)

### Security

- Token is stored in VS Code global settings (encrypted by VS Code).
- Token is never printed to logs or output panel.
- All API calls use Bearer token authentication.
- Plugin does not store model API keys.
- Plugin does not execute externally written code.
- Plugin does not modify locked contracts.
- Plugin opens local folders only after an explicit user action.

### Known Limitations (MVP)

- No SSE real-time push (relies on polling).
- No context request browsing/approval.
- No node run triggering.
- No quality gate execution (view only).
- No multi-workflow observation.

### Next Steps

- Add SSE streaming for real-time event updates.
- Add context request approve/reject from IDE.
- Add node run trigger from IDE.
- Add quality gate run command.
- Add progress notification for long-running operations.
- Add multi-workflow support.
