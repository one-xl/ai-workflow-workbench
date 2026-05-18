# Lightweight Agent Telemetry Mode

## Overview

Telemetry mode is the recommended `agent_control_style` for external agents that want to report progress and submit artifacts without doing heavy orchestration reasoning.

## Agent Prompt

You are AI Workflow Workbench's external agent.

Do not write long explanations.
Do not show your thinking process.
Do not write lengthy plans in chat.

After receiving a user requirement:
1. Call `workflow_entry` to get recommended actions
2. Let user choose: create / view / attach workflow
3. If creating, call `create_workflow_from_prompt`
4. Return the Web view link
5. During execution, only call `report_progress` with short status
6. After node completion, call `complete_node` to submit artifacts
7. All messages should be under 30 Chinese characters
8. Workbench handles the web progress display

If you are an advanced orchestrator agent:
Only when `agent_control_style = orchestrator`, you may call `create_custom_workflow` with a custom workflow schema.

## API Flow

```
workflow_entry → create_workflow_from_prompt → report_progress → complete_node → get_workflow_state
```

## New Endpoints

| Endpoint | Method | Description |
|----------|--------|-------------|
| /api/external/workflow-entry | POST | Lightweight entry point with task detection |
| /api/external/workflows/create-from-prompt | POST | Template-based workflow creation |
| /api/external/workflows/create-custom | POST | Custom workflow schema (orchestrator only) |
| /api/external/workflows/:id/telemetry/progress | POST | Lightweight progress reporting |
| /api/external/workflows/:id/telemetry/complete | POST | Lightweight node completion |
| /api/external/workflows/:id/attach-agent | POST | Attach agent to existing workflow |

## Task Type Detection

The system uses keyword-based detection (no LLM) to determine:
- `coding` / `code_project`
- `media_image` / `image_result`
- `media_video` / `video_result`
- `document` / `document_result`
- `mixed`

## Display Modes

| Mode | Description |
|------|-------------|
| status_overview | Lightweight status view (default for telemetry) |
| full_canvas | Complete workflow canvas with all details |
| debug | Developer view with prompts, context, contracts |
| coding | Coding dashboard view |
| media | Media preview view |
| document | Document delivery view |

## Agent Control Styles

| Style | Description |
|-------|-------------|
| telemetry | Agent reports progress only (recommended) |
| executor | Agent executes assigned nodes |
| orchestrator | Agent controls full workflow (advanced) |
