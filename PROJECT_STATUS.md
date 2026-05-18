# AI Workflow Workbench Project Status

## 2026-05-17 Node Deletion & Semantic Edge Dependencies

### Goal
Upgrade the workflow canvas from a "flow chart" to an editable dependency graph. Support node deletion with downstream impact handling, semantic edge types representing data flow (output → input), and dependency checking before node execution.

### Completed

#### Backend

- **WorkflowEdge enhanced** with new fields: `data_mapping_json`, `required`, `condition_json`, `status` (active/disabled/broken), `deleted_at`, `updated_at`. Default edge_type changed to `data_dependency`.
- **NodeInputSnapshot model** added — records actual input sources a node used during execution (source_node_id, edge_id, input_type, input_key, input_summary).
- **WorkflowNode soft-delete fields** added: `input_dirty`, `dirty_reason`, `blocked_reason`, `deleted_at`, `disabled_at`, `delete_reason`.
- **New handler: `node_edge_handler.go`** with:
  - `DELETE /api/workflows/:id/nodes/:node_id` — Node deletion with 3 modes: `delete_and_mark_downstream_dirty` (default), `delete_node_and_edges`, `disable_node`. Marks downstream nodes as `input_dirty`, writes ExecutionLog and ExternalEvent, pushes SSE.
  - `POST /api/workflows/:id/edges` — Create edge with cycle detection (`wouldCreateCycle`). Validates source/target exist, same workflow, no self-loop. Default `edge_type=data_dependency`, `required=true`.
  - `GET /api/workflows/:id/edges/:edge_id` — Get edge detail.
  - `PATCH /api/workflows/:id/edges/:edge_id` — Update edge type/required/status. Marks target node `input_dirty` on changes.
  - `DELETE /api/workflows/:id/edges/:edge_id` — Soft-delete edge. If required, marks target `input_dirty` + `needs_recheck`.
  - `GET /api/workflows/:id/edges` — List all active edges.
  - `GET /api/workflows/:id/nodes/:node_id/inputs` — List incoming edges and NodeInputSnapshots for a node.
  - `CheckNodeDependencies()` — Checks required upstream edges before node execution. Blocks if upstream pending/failed/deleted.
  - `CollectNodeInputs()` — Creates NodeInputSnapshot records before node execution.
- **`edit_workflow` scope** added to external control permissions. Default non-read-only tokens include it.
- **ListNodes** now filters `deleted_at IS NULL` by default. `?show_deleted=true` shows all.
- **ExternalWorkflowNodes** now filters deleted nodes and edges.
- All routes registered in both authenticated and external route groups.

#### Frontend

- **WorkflowEdge type** enhanced with `data_mapping_json`, `required`, `condition_json`, `status`, `updated_at`.
- **WorkflowNode type** enhanced with `input_dirty`, `dirty_reason`, `blocked_reason`, `deleted_at`, `disabled_at`, `delete_reason`.
- **New types**: `NodeInputSource`, `NodeInputSnapshot`, `NodeInputsResponse`, `DeleteNodeResponse`.
- **New API methods**: `deleteNode`, `listNodeInputs`, `listEdges`, `createEdge`, `getEdge`, `updateEdge`, `deleteEdge`.
- **WorkflowCanvas.vue**:
  - Edge rendering uses semantic styles per edge_type (solid for data, thick for artifact, blue for contract, dashed for context, green for quality, gray for control).
  - Edge labels show dependency type.
  - Node cards show `input_dirty` warning tag.
  - Delete button (×) on each node card opens confirmation dialog.
  - Delete dialog shows downstream impact, delete mode selection, and reason input.
- **WorkflowRightPanel.vue**:
  - New "输入来源" tab showing incoming edges with source node title, status, edge type, and required flag.
  - Delete button in node details tab.
  - `nodeInputs` prop and `delete-node` emit added.
- **StatusOverviewView.vue**:
  - Timeline items show `input_dirty` warning tag.
  - `blocked_reason` and `dirty_reason` displayed as warning text.
  - `.input-dirty` CSS class highlights affected nodes.

#### MCP Server

- 6 new tools (total 29): `delete_node`, `create_edge`, `delete_edge`, `update_edge`, `get_edge`, `list_node_inputs`.
- Client methods: `GetEdge`, `Do` (public generic HTTP method).
- Test updated to expect 29 tools.

#### VS Code Plugin

- Node tree items show `input_dirty` (⚠️) marker and `blocked_reason` in tooltip.

#### Tests

- `TestWouldCreateCycle_NoCycle` — no cycle on linear graph.
- `TestWouldCreateCycle_DirectCycle` — direct A→B, B→A detection.
- `TestWouldCreateCycle_IndirectCycle` — indirect A→B→C, C→A detection.
- `TestWouldCreateCycle_EmptyEdges` — empty graph safe.
- `TestWouldCreateCycle_ComplexGraph` — multi-branch DAG with various edge additions.

### Known Issues

- VS Code plugin delete/add-edge commands not yet implemented (Web UI only).
- Edge data_mapping_json is stored but not yet used in execution context building.
- NodeInputSnapshot is created on CollectNodeInputs but not yet called automatically from RunNode.
- `AgentConnection` still missing from AutoMigrate (pre-existing issue).

### Verification

- `backend go test ./...` — all packages pass.
- `frontend npm run build` — zero TypeScript errors.
- `mcp-server go test ./...` — pass (29 tools).
- VS Code plugin `npm run compile` — pass.

---

## 2026-05-17 Copy for External Agent & Connection Codes

### Goal
Add "Copy for External Agent" button that generates external token and auto-fills agent prompt. Support one-time connection codes for quick agent onboarding.

### Completed

#### Backend

- New model: `AgentConnection` with fields: workflow_id, connection_code, token_hash, agent_name, agent_source, executor_type, mode, permission_template, scopes_json, expires_at, used_at, revoked_at. GORM AutoMigrate adds the table.
- New endpoint: `POST /api/workflows/:id/external-agent/connect-prompt` — generates external token, fills prompt template (telemetry or orchestrator), returns prompt text + connection JSON + token (shown once).
- New endpoint: `POST /api/workflows/:id/external-agent/connection-code` — generates 6-char one-time connection code, valid for configurable seconds (default 300).
- New endpoint: `POST /api/external/agent-connections/exchange` — exchanges connection code for short-lived token. Code is single-use, checked for expiry and revocation.
- Permission templates: readonly, telemetry_progress, telemetry_executor (default), external_orchestrator. No admin by default.
- Prompt templates: telemetry prompt explicitly forbids creating/decomposing workflows; orchestrator prompt allows full control.
- New handler file: `agent_connection.go`.

#### Frontend

- New component: `AgentConnectDialog.vue` — dialog with agent type selector, mode (telemetry/orchestrator), permission template, token expiry, security warnings. Actions: generate & copy prompt, copy connection JSON, generate connection code, revoke token.
- Integrated into `StatusOverviewView.vue`: "复制给外部 Agent" button in hero section.
- Integrated into `WorkflowCanvas.vue`: "复制给外部 Agent" button in external control strip.
- Added 3 new API methods in `workbench.ts`.

#### MCP Server

- Added 3 new tools: `generate_agent_prompt`, `create_connection_code`, `exchange_connection_code` (total: 23 tools).
- Added corresponding client methods.

#### VS Code Plugin

- Added 3 new commands: Generate Agent Prompt, Create Connection Code, Exchange Connection Code.
- Added 3 new API methods in workbenchClient.ts.

### Verification

- `backend go test ./...` — pass.
- `frontend npm run build` — zero TypeScript errors.
- `mcp-server go test ./...` — pass (23 tools).
- VS Code plugin `npm run compile` — pass.

### Known Issues

- VS Code plugin commands are placeholder implementations (show info messages, direct to Web UI).
- Connection codes are stored in database; no cleanup job for expired codes.
- Token is shown only once in the response; no server-side token retrieval endpoint.

### Next TODO

- Implement VS Code plugin commands fully (direct API calls).
- Add expired connection code cleanup job.
- Add connection history view in frontend.

## 2026-05-17 Status Overview Mode & Lightweight Telemetry

### Goal
Add "Status Overview Mode" for lightweight workflow status viewing, and telemetry APIs for external agents to report progress without heavy orchestration.

### Completed

#### Backend

- Added `agent_control_style` field to Workflow model (values: `telemetry`, `executor`, `orchestrator`; default: `orchestrator`). GORM AutoMigrate will add the column.
- Created `task_detect_service.go`: keyword-based task type detection (coding/image/video/document/mixed) with recommended display_mode, delivery_type, and agent_control_style. No LLM call.
- New endpoint: `POST /api/external/workflow-entry` — lightweight entry point. Returns detected_task_type, recommended modes, and available actions (create/view/attach).
- New endpoint: `POST /api/external/workflows/create-from-prompt` — template-based workflow creation. Auto-detects task type, creates nodes from built-in templates (coding: 9 nodes, image: 7, video: 7, document: 6), auto-generates external token.
- New endpoint: `POST /api/external/workflows/create-custom` — advanced workflow creation with custom node/edge schema. Only allowed when `agent_control_style=orchestrator`. Validates node types, checks for cycles.
- New endpoint: `POST /api/external/workflows/:id/telemetry/progress` — lightweight progress reporting. Updates node status, writes ExternalEvent, pushes SSE. Message limited to 100 chars.
- New endpoint: `POST /api/external/workflows/:id/telemetry/complete` — lightweight node completion. Saves output summary, workspace, delivery, artifacts, writes ExecutionLog and ExternalEvent.
- New endpoint: `POST /api/external/workflows/:id/attach-agent` — attach an agent to an existing workflow.
- New handler file: `external_entry.go` with all new endpoint implementations.
- Updated `router.go` with new routes under `/api/external/`.

#### Frontend

- Added `agent_control_style` field to Workflow type in `types/index.ts`.
- Added `updated_at` field to Workflow type.
- Updated `display_mode` type to include `status_overview` and `full_canvas`.
- Created `StatusOverviewView.vue`: lightweight status overview component showing hero section (title, status, progress, agent info, SSE status), info grid (current node, delivery type, delivery status, last update), node timeline (status-colored with artifact indicators), recent external events (10 items), delivery summary (artifacts, workspace path, open/download actions), Quality Gate status, Model Plunger entry.
- Updated `WorkflowCanvas.vue`:
  - Added "状态概览" radio button to display mode bar.
  - Imported and rendered `StatusOverviewView` component.
  - Updated `activeDisplayMode` computed: supports `?view=` query parameter, auto-selects `status_overview` when `agent_control_style=telemetry` and `control_mode=web_external_controlled`.
  - Updated `activeDisplayModeLabel` to include status_overview label.
  - Fixed `runQualityGateFromMode` to call `refreshDisplayData()` instead of non-existent `loadDisplayData()`.

#### MCP Server

- Added 6 new tools: `workflow_entry`, `create_workflow_from_prompt`, `create_custom_workflow`, `report_progress`, `complete_node` (total: 20 tools).
- Added corresponding client methods in `client.go`.
- Updated test expectations from 15 to 20 tools.

#### Documentation

- Created `docs/lightweight-agent-telemetry.md` with telemetry mode overview, agent prompt template, API flow, endpoint reference, task type detection, display modes, and agent control styles.

### Verification

- `backend go test ./...` — all packages pass.
- `frontend npm run build` — zero TypeScript errors, build succeeds.
- `mcp-server go test ./...` — pass (20 tools).
- `tools/external-agent-mock go test ./...` — pass.

### Known Issues

- VS Code plugin new commands have placeholder implementations (show info messages only).
- Document Mode still uses Debug/Canvas path, not a dedicated component.
- Task type detection is keyword-based; may not cover all edge cases.
- `create-from-prompt` does not call LLM for node decomposition; uses fixed templates.

### Next TODO

- Implement VS Code plugin new commands fully (create from prompt, report progress, complete node).
- Add SSE real-time updates for StatusOverviewView.
- Add Document Mode dedicated component.
- Quality Gate check for required artifact types per delivery_type.
- MCP Server prompts endpoint with orchestrator prompt templates.

## 2026-05-17 Status Overview + Telemetry E2E 验收

### Goal

固化 Status Overview + Telemetry 的端到端使用流程，提供文档、demo 脚本和 CLI 工具。

### Completed

#### E2E 文档

- Created `docs/status-overview-e2e.md`: comprehensive E2E guide covering 16 sections — function goals, mode triggers, view mode differences, agent_control_style differences, workflow_entry/create-from-prompt/report_progress/complete_node API examples, create_custom_workflow advanced mode, web URL format, MCP tools flow, VS Code plugin flow, coding/image/video examples, and common errors.

#### Demo 脚本

- Created `scripts/demo-status-overview-telemetry.ps1`: PowerShell one-click demo. Steps: health check → workflow_entry → create_workflow_from_prompt → read nodes → report_progress (4 stages: 20%/40%/70%/90%) → complete_node (with 2 artifacts) → verify state → print web URL.
- Created `scripts/demo-status-overview-telemetry.sh`: Bash equivalent of the PowerShell script. Same flow, uses curl + python3 for JSON parsing.

#### external-agent-mock 增强

- Added `telemetry-demo` command to `external-agent-mock`. Runs the full telemetry flow: workflow_entry → create_workflow_from_prompt → read nodes → report_progress (4 stages) → complete_node (with artifacts). Prints web URL at end.
- Added helper functions: `compactJSON`, `min`.
- Updated usage text with telemetry-demo flags.

#### 验证

- `backend go test ./...` — all packages pass.
- `frontend npm run build` — zero TypeScript errors, build succeeds.
- `mcp-server go test ./...` — pass (20 tools).
- `tools/external-agent-mock go test ./...` — pass.
- `ide-plugins/vscode-workbench-companion npm run compile` — pass.
- `tools/external-agent-mock go build ./...` — pass (telemetry-demo command compiles).

### Known Issues

- Demo scripts require a running Workbench backend.
- telemetry-demo creates real workflows in the database; not idempotent.
- VS Code plugin new commands are placeholder implementations.
- Task type detection is keyword-based, may not cover all edge cases.

### Next TODO

- Make demo scripts idempotent (cleanup created workflows).
- Add telemetry-demo test coverage.
- Implement VS Code plugin commands fully.
- Add SSE real-time updates for StatusOverviewView.

## 2026-05-17 Web 展示模式优化：Coding Mode / Media Mode

### 本次目标

把外部 Agent 控制下的 Web 端从“默认调试画布”扩展为按交付类型自动切换的用户视图：

- `code_project` / `vibe_coding` 默认进入 Coding Mode；
- `image_result` / `video_result` 默认进入 Media Mode；
- Debug Mode 保留原完整 Workflow Canvas + RightPanel；
- 外部 Agent 可通过 writeback 上报本地工作目录和交付打开方式。

### Completed

- Workflow 新增展示字段：`display_mode`、`delivery_open_mode`、`local_workspace_path`、`external_workspace_path`、`result_preview_mode`。
- External Output Writeback Protocol 新增 `workspace` 与 `delivery` payload，支持外部 Agent 上报 `local_folder`、`remote_url`、`open_folder`、`download`、`both` 等交付提示。
- 后端新增轻量展示 API：`GET /api/workflows/:id/display-summary`、`POST /api/workflows/:id/display-mode`、`GET /api/workflows/:id/artifact-tree`、`GET /api/workflows/:id/media-preview`。
- 新增 `CodingModeView.vue`：展示工作流状态、控制模式、外部 Agent、总体进度、阶段时间线、当前节点、最新外部事件、交付入口、文件树预览、Quality Gate。
- 新增 `MediaModeView.vue`：支持图片画廊、视频播放器/链接、Prompt、参数、分镜/脚本、外部事件进度；只有 Prompt/分镜而无真实媒体时会明确提示。
- `WorkflowCanvas.vue` 增加展示模式切换：`auto` 根据 `delivery_type` 选择 Coding/Media/Document/Debug，用户也可手动切换。
- 外部回写校验新增 `workspace.mode` 与 `delivery.open_mode` 白名单；Web 后端只保存路径，不执行打开文件夹命令。
- 文档更新：`docs/architecture.md`、`docs/external-orchestrator-agent.md`、`docs/ide-plugin-design.md`。

### Validation

- `backend go test ./...`：通过。
- `frontend npm run build`：通过；普通沙箱下 esbuild 子进程会触发 `spawn EPERM`，提升执行后构建通过。
- `tools/external-agent-mock go test ./...`：通过，使用模块本地 `.gocache`。
- `mcp-server go test ./...`：通过，使用模块本地 `.gocache`。
- `ide-plugins/vscode-workbench-companion npm run compile`：通过。

### Known Issues

- Coding Mode 的“打开文件夹 / 在 VS Code 打开 / 在 Cursor 打开”目前是安全占位提示；真实打开动作需要 IDE 插件或本地桥接接管。
- Document Mode 暂未拆成独立组件，当前仍回落到 Debug/DeliveryCenter 路径。
- Media Mode 支持 URL/预览字段展示；真实图片/视频生成器仍由外部 Agent 或外部平台接入。
- DeliveryCenter 的专门分类型布局仍可继续增强。

### Next TODO

- SSE/WebSocket 对 Coding Mode / Media Mode 的展示摘要做更细粒度实时推送。
- VS Code/Cursor 插件实现真实 “Open Folder / Open in IDE” 命令。
- MCP Server 增加 display summary / artifact tree / media preview 工具。
- DeliveryCenter 按 `delivery_type` 做更强的文件树、图片画廊、视频播放器和文档预览。
- 为 Coding Mode 增加更完整的质量门禁问题列表与修复后刷新流程。

## 当前阶段：可演示 / 可答辩 / 可作品集展示阶段

## 2026-05-17 通用外部总控 Agent 支持

### 目标

增强项目对任意外部总控 Agent 的通用支持。项目不再绑定特定 Agent（如 Codex），而是支持 Codex、Gemini、MiMo、Cursor、Claude Code、Antigravity、MCP Client、自定义 Agent 等任意外部工具作为总控。

### Completed

#### 新增文档

- `docs/external-orchestrator-agent.md` — 通用外部总控 Agent 集成指南，涵盖：Agent 定位、职责边界、支持的 Agent 类型、总控循环、Token Scopes、上下文请求规范、输出回写规范、ExternalEvent 规范、Quality Gate 规范、回滚规范、安全限制、可复用 Prompt 模板。

#### 后端新增 External API 端点

| 端点 | 方法 | 作用 | Scope |
|------|------|------|-------|
| `/api/external/workflows/:id/suggest-next-action` | POST | 获取下一步结构化建议 | `read_state` |
| `/api/external/workflows/:id/nodes/:node_id` | GET | 获取节点详情（已有） | `read_nodes` |
| `/api/external/workflows/:id/quality-gate/run` | POST | 运行质量门禁 | `trigger_quality_gate` |
| `/api/external/workflows/:id/quality-gate/latest` | GET | 获取最新质量门禁结果 | `read_state` |
| `/api/external/workflows/:id/quality-gate/issues` | GET | 获取质量问题列表 | `read_state` |
| `/api/external/workflows/:id/nodes/:node_id/output-versions/:version_id/rollback` | POST | 回滚节点输出 | `write_output` |
| `/api/external/workflows/:id/artifacts/:artifact_id/versions/:version_id/rollback` | POST | 回滚 artifact | `write_artifact` |
| `/api/external/workflows/:id/artifacts` | GET | 获取交付产物列表 | `read_state` |

#### 新增 Scope

- `trigger_quality_gate` — 允许外部 Agent 运行质量门禁检查。已加入默认非只读 scope 列表。

#### ExternalEvent 增强

ExternalEvent 上报新增字段支持：
- `agent_name` — 外部 Agent 名称（如 "Gemini", "MiMo"）
- `agent_source` — 外部 Agent 来源（如 "mcp_client", "ide_plugin"）
- `executor_type` — 执行器类型（如 "external_gemini", "external_mimo"）
- `severity` — 事件严重级别（info/warning/error/critical）

如果上报时未指定 agent_name/agent_source，后端从 workflow 的 external_orchestrator_name/external_orchestrator_source 推断。

#### executor_type 枚举扩展

新增：`external_mimo`, `external_claude_code`, `external_gemini`

完整列表：`internal_llm`, `external_agent`, `external_codex`, `external_gemini`, `external_mimo`, `external_cursor`, `external_claude_code`, `external_antigravity`, `image_generation`, `video_generation`, `manual`, `webhook`, `mcp_tool`

#### MCP Server 增强

新增 9 个 MCP Tools（总计 15 个）：

| 新增 Tool | Required Scope | 说明 |
|-----------|---------------|------|
| `suggest_next_action` | `read_nodes` | 获取下一步结构化建议（含 contract_risks） |
| `get_node_detail` | `read_nodes` | 获取节点详情 |
| `run_quality_gate` | `trigger_quality_gate` | 运行质量门禁 |
| `get_quality_gate` | `read_state` | 获取最新质量门禁结果 |
| `list_quality_gate_issues` | `read_state` | 获取质量问题列表 |
| `rollback_node_output` | `write_output` | 回滚节点输出 |
| `rollback_artifact` | `write_artifact` | 回滚 artifact |
| `get_delivery_artifacts` | `read_state` | 获取交付产物列表 |

MCP Server instructions 更新为通用 Agent 描述，不再写死 Codex。

#### 前端优化

- External Control Strip 增强：显示 orchestrator_mode、control_mode、external_orchestrator_name、external_orchestrator_source、external_trace_id、SSE 连接状态。
- 如果 external_orchestrator_name 为空且 orchestrator_mode 为 external，显示"External Agent not specified"。
- Agent Source 下拉选项扩展：新增 claude_code、ide_plugin、api、custom_agent。
- Scope 预设新增 `trigger_quality_gate`。

#### 文档更新

- `docs/mcp-design.md` — 更新工具列表为 15 个、新增 scope 表、新增总控循环说明、通用 Agent 支持说明。
- `docs/ide-plugin-design.md` — 说明 IDE 插件中的 Agent 可以是 Codex/Gemini/MiMo/Cursor 等任意工具。
- `docs/external-control-e2e.md` — 新增 suggest_next_action、Quality Gate、rollback 示例；新增 Gemini/MiMo/Claude Code/Custom Agent 的 enable 示例。
- `PROJECT_STATUS.md` — 本节。

### Verification

- `backend go test ./...` — all packages pass（含新增 handler 单元测试）。
- `mcp-server go test ./...` — pass (15 tools)。
- `tools/external-agent-mock go test ./...` — pass (cached)。
- `frontend npm run build` — zero TypeScript errors, build succeeds。
- VS Code 插件 `npm install && npm run compile` — 编译通过。

### Code Review 修复

Review 发现并修复了 3 个 bug：

1. **BUG-1**: `ExternalSuggestNextAction` 只检查 `read_state` scope 但读取 nodes/edges 数据，已修正为 `read_nodes`。MCP 和文档同步更新。
2. **BUG-2**: `ExternalEvent` 模型缺少 `Severity` 和 `ExecutorType` 数据库列。`saveExternalEventWithAgent` 接收这些参数但未持久化。已添加列定义（`severity` default:info, `executor_type`），GORM AutoMigrate 会自动迁移。
3. **BUG-3**: MCP `report_external_event` tool 的 schema 和 handler 缺少 `agent_name`、`agent_source`、`executor_type`、`severity` 参数传递。已补充完整的 schema 定义和 handler 传递逻辑。

### suggest_next_action.contract_risks 实现

`contract_risks` 字段从空数组改为基于数据库状态的真实计算，数据来源：

1. `WorkflowNode.contract_check_status = warning / failed` — 解析 `contract_check_result_json` 提取详情；
2. `QualityGateIssue` 中 category 包含 `contract` / `api_contract` / `schema` / `field_mismatch` 的未解决问题；
3. `WorkflowNode.output_validation_status = failed` 的节点；
4. `ExecutionLog` 中 error_message 包含 `contract` 的记录。

每条 risk 包含 `node_id`、`node_title`、`risk_type`、`severity`、`summary`、`suggestion`。不调用 LLM，纯数据库状态计算。新增 `external_control_test.go` 单元测试。

### VS Code 插件编译验证

`ide-plugins/vscode-workbench-companion` 执行 `npm install && npm run compile` 编译通过，关闭了此前 "tsc not available / node_modules missing" 的已知问题。

### 已知问题

- Quality Gate 的 `trigger_quality_gate` 是新 scope，旧 token 需重新生成才能使用。
- ExternalEvent 的 agent_name/agent_source 是可选字段，历史数据可能为空。
- rollback 端点需要 workflow_id 校验，确保 artifact 属于指定 workflow。

### 下一步 TODO

- MCP Server 新 tool 的集成测试。
- 前端 External Events 面板展示 agent_name/agent_source。
- Quality Gate 集成自优化循环（自动触发）。
- Quality Gate 根据 delivery_type 检查必需 artifact 类型。
- MCP Prompts 端点实现（orchestrator prompt 模板）。

---

## 2026-05-16 演示化、文档化、答辩化整理

### 新增文档

#### Demo 演示文档

- `docs/demo-script.md` — 完整 15 分钟演示脚本（6 个阶段：Web 内置 → 外部 Agent → VS Code 插件 → Quality Gate → 回滚 → 导出），含备选方案。
- `docs/demo-checklist.md` — 35 项演示前检查清单（基础环境、服务启动、Token、插件、SSE、DeliveryCenter、Quality Gate、回滚、导出），含快速验证脚本。
- `docs/demo-data.md` — 固定 demo 数据（个人订阅管理系统），含推荐节点、artifact、Quality Gate 检查点、预期结果。

#### 架构图（Mermaid 格式）

- `docs/diagrams/architecture.mmd` — 总体架构图：Web 前端、Backend 引擎、数据层、External Control API、IDE 插件、MCP Server、外部 Agent、模型马桶塞。
- `docs/diagrams/external-control-sequence.mmd` — 外部 Agent 控制时序图：token → state → nodes → context → write output → SSE → DeliveryCenter。
- `docs/diagrams/context-disclosure-sequence.mmd` — 渐进式上下文披露时序图：Level 0-3 请求流程。
- `docs/diagrams/delivery-quality-gate-flow.mmd` — DeliveryCenter + Quality Gate 流程图：artifact → package → quality gate → pass/block/force。
- `docs/diagrams/ide-plugin-flow.mmd` — VS Code 插件交互图：连接 → 刷新 → 回写 → 事件 → 质量门禁 → 打包。

#### 毕业设计/作品集文档

- `docs/thesis-outline.md` — 毕业论文大纲（9 章：绪论、相关技术、需求分析、总体设计、核心模块、外部控制、交付与质量门禁、测试、总结展望）。
- `docs/technical-highlights.md` — 12 项技术亮点（Harness、外部 Agent 控制、ProjectContext、契约锁定、渐进式披露、Writeback Protocol、DeliveryCenter、Quality Gate、VS Code 插件、MCP Server、external-agent-mock、版本回滚）。
- `docs/defense-qa.md` — 12 个答辩问答（与 Dify 区别、Harness 定位、模型自治限制、模型马桶塞、上下文漂移、API 一致性、外部 Agent 受控、安全、回滚、交付判断、MCP 定位、IDE 插件）。
- `docs/resume-project-description.md` — 简历项目描述（100 字/300 字/技术栈/面试讲解 4 个版本）。
- `docs/comparison-with-dify-openwebui.md` — 与 Dify / Open WebUI / 普通 Agent 的对比（定位、核心能力、外部集成、安全、适用场景）。

#### README 更新

- 重写 `README.md`：一句话定位、Demo 入口、文档导航、架构概览、快速启动（后端/前端/插件/MCP/mock）、核心功能、控制模式、模型马桶塞边界、演示模式、技术栈、验证状态。

### Verification

- `backend go test ./...` — all packages pass.
- `tools/external-agent-mock go test ./...` — pass (cached).
- `mcp-server go test ./...` — pass.
- `frontend npm run build` — zero TypeScript errors, build succeeds.
- 本轮仅新增文档，未修改代码，无破坏性变更。

### 当前项目完成状态

| 模块 | 状态 |
|------|------|
| 可视化 AI Workflow Harness 核心架构 | ✅ 完成 |
| Web 工作流画布 | ✅ 完成 |
| 外部控制 API + Token + Scopes | ✅ 完成 |
| ExternalEvent 审计（含 agent 标识） | ✅ 完成 |
| SSE 实时状态推送 | ✅ 完成 |
| external-agent-mock + MiMo 模式 | ✅ 完成 |
| MCP Server（15 个 Tools） | ✅ 完成 |
| VS Code / Cursor 插件 MVP | ✅ 完成 |
| DeliveryCenter | ✅ 完成 |
| Quality Gate（含 External API） | ✅ 完成 |
| 节点输出与 artifact 回滚（含 External API） | ✅ 完成 |
| suggest_next_action（含 External API） | ✅ 完成 |
| 通用外部总控 Agent 支持 | ✅ 完成 |
| 前端 orchestrator info 显示 | ✅ 完成 |
| Demo 脚本 | ✅ 完成 |
| 演示/答辩/作品集文档 | ✅ 完成 |
| 后端 Go 测试 | ✅ 通过 |
| 前端 TypeScript 构建 | ✅ 通过 |
| MCP Server 测试 | ✅ 通过 |
| VS Code 插件编译 | ✅ 通过 |

## 2026-05-16 VS Code / Cursor Plugin MVP

### Completed

#### Plugin Structure (`ide-plugins/vscode-workbench-companion/`)

- Created VS Code Extension MVP as a standalone TypeScript project.
- Files: `package.json`, `tsconfig.json`, `src/extension.ts`, `src/api/workbenchClient.ts`, `src/views/WorkflowTreeProvider.ts`, `src/views/EventTreeProvider.ts`, `src/commands/writeBackSelection.ts`, `src/commands/writeBackCurrentFile.ts`, `README.md`.
- Activity Bar entry "AI Workbench" with SVG icon.
- Two Tree Views: Workflow 状态 and External Events.

#### Configuration (`package.json` contributes.configuration)

- `aiWorkflowWorkbench.baseUrl` — Workbench base URL (default: `http://localhost:8080`).
- `aiWorkflowWorkbench.workflowId` — Workflow ID to observe.
- `aiWorkflowWorkbench.externalToken` — External Control Token.
- `aiWorkflowWorkbench.autoRefreshIntervalSeconds` — Auto-refresh interval (default: 10, 0 to disable).

#### WorkbenchClient (`src/api/workbenchClient.ts`)

- HTTP client using Node.js `http`/`https` modules (no external dependencies).
- Methods: `getWorkflowState`, `listWorkflowNodes`, `writeNodeOutput`, `reportEvent`, `packageDelivery`, `listExternalEvents`, `getLatestQualityGate`, `runQualityGate`, `checkHealth`.
- All requests use `Authorization: Bearer <token>` header.
- Scope denial errors parsed from structured response (`insufficient_scope`, `required_scope`, `current_scopes`).
- Token never printed to logs.

#### WorkflowTreeProvider (`src/views/WorkflowTreeProvider.ts`)

- Shows workflow title, status, progress, control mode, delivery status, orchestrator name, read/write mode.
- Shows node list with status icons (✅/🔄/❌/⏭️/⏳).
- Node items show type, executor, contract check status.
- Handles unconfigured state, connection errors, and loading states.

#### EventTreeProvider (`src/views/EventTreeProvider.ts`)

- Shows last 50 external events with type icons (🔴 rejected, 🟡 warning, 🟢 completed, 🔵 normal).
- Each event shows timestamp, type, node ID, message, trace ID.

#### Commands (8 total)

1. **AI Workbench: Refresh** — Refreshes both tree views.
2. **AI Workbench: Open Web Canvas** — Opens `{baseUrl}/workflows/{workflowId}` in browser.
3. **AI Workbench: Write Selection to Node Output** — Quick Pick node → write selected text as output via External Output Writeback Protocol.
4. **AI Workbench: Write Current File as Artifact** — Quick Pick node → write current file as `code_file` artifact.
5. **AI Workbench: Package Delivery** — Triggers `POST /delivery/package`.
6. **AI Workbench: Show Quality Gate** — Shows latest quality gate result + issues in modal.
7. **AI Workbench: Report External Event** — Quick Pick event type → input message → report event.
8. **AI Workbench: Configure Connection** — Interactive setup for baseUrl, workflowId, externalToken.

#### Writeback Protocol Compliance

- All writebacks use `generated_by: "vscode-workbench-companion"`, `executor_type: "external_agent"`, `executor_source: "ide"`.
- Auto-generated `external_trace_id` with `vscode-{timestamp}` format.
- `external_executor_name: "VS Code Companion"`.
- After writeback, reports `external_completed` event to audit log.
- Artifacts include `artifact_type`, `title`, `content_text`, `format` (from document languageId).

#### Documentation

- Created `ide-plugins/vscode-workbench-companion/README.md` with full usage guide, configuration, commands, writeback protocol, error reference, and security notes.
- Updated `docs/ide-plugin-design.md` with MVP implementation details, API usage, security model, known limitations, and next steps.

### Verification

- `backend go test ./...` — all packages pass.
- `tools/external-agent-mock go test ./...` — pass (cached).
- `mcp-server go test ./...` — pass.
- `frontend npm run build` — zero TypeScript errors, build succeeds.
- Plugin TypeScript compilation not verified in CI (requires `@types/vscode` npm install).

### Known Issues

- Plugin TypeScript compilation not run in CI pipeline (no `npm install` + `tsc` in verification).
- No SSE real-time push; relies on configurable polling interval.
- No context request browsing/approval from IDE.
- No node run triggering from IDE.
- Quality gate view-only; no run command from IDE.
- No multi-workflow observation.
- SVG icon may need VS Code theme compatibility testing.
- Plugin not published to VS Code Marketplace (manual .vsix install required).

### Next TODO

- Add `npm install && npm run compile` to CI pipeline for plugin TypeScript verification.
- Add SSE streaming for real-time event updates.
- Add context request approve/reject from IDE.
- Add node run trigger from IDE.
- Add quality gate run command from IDE.
- Add progress notification for long-running writeback operations.
- Add multi-workflow support.
- Publish to VS Code Marketplace.

## 2026-05-16 Quality Gate 交付质量门禁

### Completed

#### Backend Models

- Added `QualityGateResult` model: `ID`, `WorkflowID`, `Status` (pass/fail/force_passed), `IssueCount`, `ForceReason`, `ForcedBy`, `RanAt`, `ForceAt`.
- Added `QualityGateIssue` model: `ID`, `ResultID`, `WorkflowID`, `Category`, `Severity`, `Title`, `Description`, `NodeID`, `Resolved`, `ResolvedAt`, `ResolvedBy`, `CreatedAt`.
- Both models registered in `db.go` AutoMigrate.
- Categories: `node_incomplete`, `contract_issue`, `dangerous_warning`, `no_artifact`, `blocking_issue`, `self_optimization_pending`.
- Severities: `critical`, `high`, `medium`, `low`, `info`.

#### QualityGateService (`backend/internal/service/quality_gate_service.go`)

- `RunQualityGate(workflowID)` — performs all 7 checks and saves result + issues in a transaction:
  1. **Node completion**: checks all nodes are completed/skipped (failed/blocked = high/critical).
  2. **Contract issues**: checks `contract_check_status` for warning (high) or failed (critical).
  3. **Dangerous warnings**: scans `ExternalEvent` for `external_writeback_warning` events.
  4. **Artifact existence**: warns if code/test nodes completed but no artifacts exist.
  5. **Self-optimization**: suggests self-optimization if failed nodes exist.
  6. **Blocking issues**: detects blocked nodes (critical severity).
  7. **Node output validation**: warns about nodes with `output_validation_status = warning`.
- `GetLatestResult(workflowID)` — returns most recent result.
- `GetIssues(resultID)` — returns issues for a result.
- `GetIssuesByWorkflow(workflowID)` — returns unresolved issues for a workflow.
- `ForcePass(resultID, reason, forcedBy)` — marks result as force_passed with audit.
- `ResolveIssue(issueID, resolvedBy)` — marks an issue as resolved.
- Helper functions: `BuildCategorySummary`, `HasCriticalIssues`, `IssueCategoryLabel`, `IssueSeverityLabel`, `TruncateForDisplay`.

#### Handler Endpoints (`backend/internal/handler/quality_gate.go`)

- `POST /api/workflows/:id/quality-gate/run` — runs quality gate and returns result + issues.
- `GET /api/workflows/:id/quality-gate/latest` — returns latest result + issues.
- `GET /api/workflows/:id/quality-gate/issues` — returns issues for latest result.
- `POST /api/workflows/:id/quality-gate/force` — force pass with reason (requires `result_id` and `reason`).
- All endpoints verify workflow ownership via `userID(c)`.
- Force pass writes `quality_gate_force_passed` audit event.

#### Routes Registered in `router.go`

- 4 new routes under the authenticated `/api` group.

#### Service Integration

- Added `QualityGate *QualityGateService` field to `Service` struct.
- Initialized in `service.New()`.

#### Frontend API Methods (`workbench.ts`)

- `runQualityGate(workflowId)` — POST run endpoint.
- `getLatestQualityGate(workflowId)` — GET latest result.
- `getQualityGateIssues(workflowId)` — GET issues.
- `forceQualityGate(workflowId, payload)` — POST force pass.

#### Frontend Component (`QualityGatePanel.vue`)

- Shows quality gate status (pass/fail/force_passed) with color-coded tags.
- Lists all issues grouped by severity with category labels.
- "运行质量门禁" button triggers a new check.
- "重新检查" button refreshes existing result.
- "强制通过" button opens a dialog requiring a reason.
- On mount, loads latest result automatically.
- Severity-based card styling (critical = red border, high = orange border).

#### Integration

- `WorkflowRightPanel.vue`: Added "质量门禁" tab with `QualityGatePanel` component, passing `workflowId` prop and `refresh-quality-gate` emit.
- `WorkflowCanvas.vue`: Added `workflowId` prop to `WorkflowRightPanel`, `@refresh-quality-gate="loadQualityGate"` event handler, `loadQualityGate()` function (placeholder for external refresh trigger).

### Verification

- `backend go test ./...` — all packages pass.
- `tools/external-agent-mock go test ./...` — pass (cached).
- `mcp-server go test ./...` — pass.
- `frontend npm run build` — zero TypeScript errors, build succeeds.

### Known Issues

- Quality gate checks are static (no LLM-based analysis); relies on existing contract check and output validation results.
- No real-time SSE push for quality gate status changes; user must manually refresh.
- Force pass does not override delivery packaging restrictions (e.g., `AllowExternalDeliveryTrigger`).
- Quality gate does not check for specific artifact types required by `delivery_type` (e.g., code_project should require code_file artifacts).
- No integration with self-optimization loop to auto-trigger quality gate after optimization rounds.

### Next Steps

- ~~Build VS Code/Cursor plugin MVP.~~ **Done** in 2026-05-16 update.
- MCP E2E documentation with real workflow scenarios.
- Quality gate integration with self-optimization loop (auto-run after optimization round).
- Quality gate artifact type validation based on `delivery_type`.
- Real-time SSE push for quality gate status.
- Quality gate check for specific required artifacts per delivery type.

## 2026-05-16 Demo Scripts and Version Rollback

### Demo Scripts

- Created `scripts/demo-external-mimo.ps1` (PowerShell) and `scripts/demo-external-mimo.sh` (Bash) for one-click external MiMo demo.
- Scripts perform: health check → external-agent-mock build check → MiMo API key check → JWT authentication → workflow creation → external control token generation → MiMo mode execution → delivery packaging → Web Canvas URL output.
- Scripts support parameters: base URL, JWT, MIMO_API_KEY, MIMO_MODEL, workflow ID, skip-create.
- Auto-login as `local` user if no JWT provided.
- Created `docs/demo-external-mimo.md` with full usage guide, manual steps, parameter table, troubleshooting, and architecture diagram.

### Node Output Version Rollback

- Added `NodeOutputVersion` model: tracks every output change with version number, output, output_summary, context_digest, executor_type, generated_by, output_origin, external_trace_id, restored_from, restore_reason.
- Added `ArtifactVersion` model: tracks every artifact change with version number, all artifact fields, restored_from, restore_reason.
- Both models registered in `db.go` AutoMigrate.
- Created `backend/internal/handler/rollback.go` with:
  - `GET /api/workflows/:id/nodes/:node_id/output-versions` — list output version history
  - `POST /api/workflows/:id/nodes/:node_id/output-versions/:version_id/rollback` — rollback node output to a previous version
  - `GET /api/artifacts/:id/versions` — list artifact version history
  - `POST /api/artifacts/:id/versions/:version_id/rollback` — rollback artifact to a previous version
  - `saveNodeOutputSnapshot()` — saves current node output before overwrite
  - `saveArtifactSnapshot()` — saves current artifact state before update
- Rollback behavior:
  - Before overwriting node output (external writeback), current state is saved as a version.
  - Before updating an existing artifact (same name/type/node), current state is saved as a version.
  - Rolling back restores the target version's content and marks `contract_check_status` as `not_checked` to trigger re-validation.
  - Rollback events are written to `ExternalEvent` audit log with `output_rolled_back` or `artifact_rolled_back` type.
  - Artifact deduplication: external writeback now checks if an artifact with the same name/type/node exists and updates it instead of creating duplicates.

### Frontend Version History

- `NodeControlPanel.vue`: Added "历史版本" button in output actions, collapsible version history panel showing all output versions with restore points, rollback confirmation dialog.
- `DeliveryCenter.vue`: Added "历史" button on artifact cards showing version history via dialog.
- Added 4 new API methods in `workbench.ts`: `listNodeOutputVersions`, `rollbackNodeOutput`, `listArtifactVersions`, `rollbackArtifact`.

### Verification

- `backend go test ./...` — all packages pass.
- `tools/external-agent-mock go test ./...` — pass (cached).
- `mcp-server go test ./...` — pass.
- `frontend npm run build` — zero TypeScript errors, build succeeds.

### Known Issues

- Demo scripts require a running Workbench backend and a valid MiMo API key.
- Version history is not paginated; very long histories may be slow.
- Artifact version display in DeliveryCenter shows a simple list dialog, not inline expandable.
- Rollback does not cascade to dependent nodes or contexts.

### Next Steps

- Build VS Code/Cursor plugin MVP.
- Add Quality Gate: automated contract consistency checks on rollback.
- MCP E2E documentation with real workflow scenarios.
- Version history pagination and inline diff view.
- Batch rollback support for multi-node workflows.

## 2026-05-15 MCP Server MVP

### Completed

- Created `mcp-server/` as a standalone Go project (not embedded in the main backend).
- Implemented MCP JSON-RPC 2.0 protocol layer over stdio transport (`protocol.go`, `main.go`).
- Implemented `initialize`, `tools/list`, `tools/call`, `resources/list`, `resources/read`, `ping` methods.
- Implemented Workbench external control API HTTP client (`client.go`) with `GetWorkflowState`, `ListWorkflowNodes`, `RequestContext`, `WriteNodeOutput`, `ReportEvent`, `PackageDelivery`.
- Implemented 6 MCP tools (`tools.go`):
  - `get_workflow_state` — reads workflow state via `GET /api/external/workflows/:id/state` (scope: `read_state`)
  - `list_workflow_nodes` — reads nodes and edges via `GET /api/external/workflows/:id/nodes` (scope: `read_nodes`)
  - `request_context` — requests progressive context via `POST /api/external/workflows/:id/context/request` (scope: `request_context`)
  - `write_node_output` — writes output and artifacts via `POST /api/external/workflows/:id/nodes/:node_id/output` (scope: `write_output` + `write_artifact`)
  - `report_external_event` — reports events via `POST /api/external/workflows/:id/events` (scope: `read_state`)
  - `package_delivery` — triggers packaging via `POST /api/external/workflows/:id/delivery/package` (scope: `trigger_delivery`)
- Implemented 3 MCP resources (documented, read via generic handler):
  - `workflow://{workflow_id}/state`
  - `workflow://{workflow_id}/nodes`
  - `workflow://{workflow_id}/delivery`
- Configuration via environment variables: `WORKBENCH_BASE_URL`, `WORKBENCH_EXTERNAL_TOKEN`, `WORKBENCH_TIMEOUT_SECONDS`, `MCP_VERBOSE`.
- `WORKBENCH_EXTERNAL_TOKEN` is required; MCP Server exits with a clear error if missing.
- All writes go through the Workbench external control API with token auth; MCP Server cannot bypass scopes.
- MCP Server sets `generated_by: "mcp-server"`, `executor_type: "mcp_tool"`, `executor_source: "mcp"` on writeback.
- Server info includes instructions explaining that the MCP Client is the orchestrator and the Workbench is the Harness.
- Updated `docs/mcp-design.md` with MVP status, tool table, resource list, configuration, security model, and integration examples.
- Created `mcp-server/README.md` with build instructions, configuration, tool usage examples, Claude Desktop and Cursor integration config, security notes, and known limitations.
- 18 unit tests in `server_test.go` covering: tool definitions, initialize, tools/list, resources/list, ping, unknown method, tool call (get_workflow_state, list_workflow_nodes, write_node_output), missing required params, unknown tool, resource read, workflow ID extraction, helper functions, and multi-request handling.

### Verification

- `mcp-server go test ./...` — 18 tests pass.
- `backend go test ./...` — all packages pass.
- `tools/external-agent-mock go test ./...` — all tests pass.
- `frontend npm run build` — zero TypeScript errors, build succeeds.

### Known Limitations (MVP)

- stdio transport only; no SSE or HTTP transport.
- Resources are read via a generic handler; no dynamic resource URI templates.
- Prompts endpoint not implemented (`external_orchestrator_prompt`, `vibe_coding_harness_prompt`, etc.).
- Missing tools from full design: `create_workflow`, `run_node`, `write_artifact` (standalone), `lock_contract`, `run_contract_check`, `start_self_optimization`.
- No session management or multi-workflow state tracking.
- No OAuth or dynamic token negotiation.
- `workflow://{workflow_id}/delivery` resource reads are not yet mapped to a Workbench API endpoint.

### Next TODO

- Implement remaining tools from the full MCP design (`create_workflow`, `run_node`, `lock_contract`, `run_contract_check`, `start_self_optimization`).
- Implement prompts endpoint with pre-built orchestrator/harness prompts.
- Add SSE or HTTP+SSE transport for streaming scenarios.
- Add resource URI template support for dynamic workflow discovery.
- Build VS Code / Cursor plugin MVP that uses the MCP Server or calls the external control API directly.

## 2026-05-15 External Token Scopes and Security Experience

### Completed

- Enhanced `verifyExternalAccess` to return structured scope denial responses with `error: "insufficient_scope"`, `required_scope`, and `current_scopes` fields.
- All scope denials now write `external_access_rejected` audit events with denial detail (required scope, current scopes, read-only status) serialized into `payload_json`.
- Added `response.ErrorDetail` helper for structured error responses with additional fields.
- Added `parseScopeCSV` helper for converting scope CSV to array in responses.
- Scope-to-endpoint mapping is now documented and enforced:
  - `GET /state` → `read_state`
  - `GET /nodes`, `GET /nodes/:id` → `read_nodes`
  - `POST /context/request` → `request_context`
  - `POST /nodes/:id/run` → `run_node`
  - `POST /nodes/:id/output` → `write_output` (+ `write_artifact` when artifacts present)
  - `POST /contracts/:id/lock` → `lock_contract`
  - `POST /contract-check` → `read_state`
  - `POST /delivery/package` → `trigger_delivery`
  - `POST /self-optimize/start` → `trigger_self_optimization`
  - `POST /events` → `read_state`
  - `admin` scope bypasses normal scope checks but not read-only/expiry/revocation.
- Frontend: Replaced simple "Generate token" / "Read-only token" buttons with a full dialog:
  - Scope preset templates: Read-only observer, External executor, External orchestrator, Admin, Custom.
  - Custom mode shows checkboxes for all 10 scopes.
  - Read-only switch automatically filters scopes to read-only compatible ones.
  - Orchestrator name, source, session ID, and expiry hours are configurable.
- Frontend: Enhanced token display after generation:
  - Shows read-only/writable tag, expiry time, and granted scopes.
  - Copy External API info now includes scopes, read-only status, expiry, and all endpoint references.
  - External control strip now shows current scopes and expiry tags.
- Frontend: Enhanced "External events" panel in WorkflowRightPanel:
  - Rejected events (`external_access_rejected`, `external_writeback_rejected`, etc.) are highlighted in a red card section at the top.
  - Each rejected event shows event type, message, timestamp, and formatted `payload_json` detail.
  - Normal events table includes a status dot column (green for ok, red for rejected).
  - Divider separates rejected summary from full event list.

### Verification

- `backend go test ./...` — all packages pass.
- `tools/external-agent-mock go test ./...` — all tests pass.
- `frontend npm run build` — zero TypeScript errors, build succeeds.

## 2026-05-15 external-agent-mock MiMo Provider Mode

### Completed

- Added `mimo.go`: MiMo API client supporting OpenAI-compatible chat completions (both sync and streaming). Reads configuration from `MIMO_BASE_URL`, `MIMO_API_KEY`, `MIMO_MODEL`, `MIMO_TIMEOUT_SECONDS` environment variables. Default model: `MiMo-7B-RL`, default base URL: `https://api.siliconflow.cn/v1`, default timeout: 120s.
- Added `runner.go`: Full execution flow orchestrator (`run` command). Steps: read workflow state → read nodes → select first pending/failed/blocked node (or `--node-id`) → request progressive context → call provider → parse output → write output + artifacts → report events. Supports `need_more_context` retry (max 2 rounds). Reports `external_progress`, `external_completed`, and `external_failed` events.
- Added `http.go`: Shared HTTP helper used by both individual commands and the runner.
- Updated `main.go`: Added `run` command with `-provider mock|mimo` flag and `-max-retries` flag. Refactored individual commands to use shared `httpRequest` helper. All existing commands (`state`, `nodes`, `request-context`, `event`, `write-output`, `package-delivery`) remain unchanged.
- Added `mimo_test.go`: 8 tests covering MiMoClient creation, chat success, API error, empty choices, streaming, maskKey, truncate, and config defaults.
- Added `runner_test.go`: 16 tests covering node selection (pending/preferred/failed/none), MiMo response parsing (valid JSON, need_more_context, invalid JSON, markdown-fenced), mock artifact generation by node type, provider name functions, data extraction (envelope/raw), API client get/post, error status, and HTTP request.
- Updated `README.md` with complete documentation: mock mode usage, mimo mode usage, environment variables, execution flow, MiMo response format, error reference table.
- MiMo prompt design emphasizes: external executor role, Harness boundary, use only disclosed context, no dangerous commands, structured JSON output with `need_more_context` fallback.

### Verification

- `tools/external-agent-mock go test ./...` — 24 tests pass.
- `backend go test ./...` — all packages pass.
- `frontend npm run build` — zero TypeScript errors, build succeeds.

### Important Notes

- **MiMo mode requires a real `MIMO_API_KEY` to run end-to-end.** Without it, the CLI exits with an error. Unit tests use httptest mock servers and do not require a real key.
- MiMo is NOT integrated into Workbench's internal model system. It is purely an external tool behavior through the standard external control protocol.
- The `run` command's mock mode (`--provider mock`) works without any external model and can be used for protocol verification.
- MiMo API key is never printed in full; only first 4 and last 4 characters are shown in logs.

## 2026-05-15 DeliveryCenter External Artifact Display Enhancement

### Completed

- Enhanced `Artifact` model with new fields: `GeneratedBy`, `ExecutorType`, `PreviewURL`, `DownloadURL`, `ContentJSON`, `ValidationStatus`. GORM AutoMigrate will add columns automatically.
- Updated `ExternalWriteNodeOutput` handler to propagate `generated_by`, `executor_type`, `preview_url`, `download_url`, `content_json`, and `validation_status` from external writeback requests to artifact records.
- Updated `createArtifactFromNode` to set `GeneratedBy: "internal_llm"` and `ExecutorType: "internal_llm"` for internally generated artifacts.
- Added `externalArtifactPayload` fields: `ContentJSON`, `PreviewURL`, `DownloadURL` for richer external artifact metadata.
- Added `GET /api/workflows/:id/artifacts` endpoint (`ListWorkflowArtifacts`) returning artifacts with joined `node_title` and `node_status`, plus workflow `delivery_type` and `delivery_status`.
- Updated `DownloadArtifact` handler to support `go` and `diff` format extensions.
- Created `frontend/src/components/workflow/DeliveryCenter.vue` with:
  - Filter bar: 全部, 代码, 文档, 图片, 视频, Prompt, 测试, 外部来源.
  - Type-specific rendering: code preview (dark theme), Markdown doc preview, image preview/placeholder, video player/placeholder, prompt cards with expand/collapse, storyboard shot cards, test report preview.
  - External source badge showing `generated_by`, `executor_type`, `external_trace_id`.
  - Each card displays: title, artifact_type tag, source node, created_at, validation_status, and action buttons (preview dialog, copy, download).
  - Empty state: "当前还没有交付物。可以运行工作流、回写外部结果或点击打包交付。"
- Added `Artifact` and `DeliveryInfo` types to `frontend/src/types/index.ts`.
- Added `workflowArtifacts` API method to `frontend/src/api/workbench.ts`.
- Integrated "交付中心" tab into `WorkflowRightPanel.vue` with `deliveryArtifacts`, `deliveryType`, `deliveryStatus` props and `refresh-delivery` event.
- Wired delivery data loading into `WorkflowCanvas.vue`: `loadDelivery()` called on panel tab change and on initial `loadEmbeddedData()`.
- Updated `docs/architecture.md` with DeliveryCenter artifact display documentation.
- Updated `docs/external-control-e2e.md` with section 12 "Viewing Artifacts In DeliveryCenter".

### Verification

- `backend go test ./...` — all packages pass.
- `tools/external-agent-mock go test ./...` — no test files (pass).
- `frontend npm run build` — zero TypeScript errors, build succeeds.

### Known Issues

- Code syntax highlighting uses plain `<pre><code>` without language-specific highlighting library; can be enhanced later with highlight.js or Prism.
- Markdown rendering uses a simple regex-based converter; can be replaced with a proper Markdown library (e.g., marked) for richer rendering.
- Image/video preview requires actual `preview_url` or `download_url` to be provided by external generators; placeholders shown otherwise.
- `ContentJSON` for storyboard parsing expects JSON array format; non-array content falls back to raw text display.

### Next TODO

- Add SSE real-time external event filtering and reconnect behavior.
- Build VS Code/Cursor plugin MVP on top of the external control protocol.
- Implement MCP Server MVP with the documented tools/resources/prompts.
- Replace placeholder contract checking with real locked-contract validation.

## 2026-05-15 External Control E2E Update

### Completed

- Added `docs/external-control-e2e.md` with end-to-end curl flows for enabling `web_external_controlled`, generating external tokens, reading workflow state, reading nodes, requesting context, writing output, writing artifacts, reporting external events, triggering delivery packaging, and checking failure cases.
- Added `tools/external-agent-mock`, a Go CLI that simulates an external Codex/Cursor/Antigravity-style controller without calling a real model.
- `external-agent-mock` supports `state`, `nodes`, `request-context`, `event`, `write-output`, `package-delivery`, and `run` commands.
- `external-agent-mock` `run` command supports `--provider mock` (protocol simulation) and `--provider mimo` (real MiMo model calls via OpenAI-compatible API).
- Implemented external token scopes: `read_state`, `read_nodes`, `request_context`, `run_node`, `write_output`, `write_artifact`, `lock_contract`, `trigger_delivery`, `trigger_self_optimization`, and `admin`.
- External writeback validation now checks `artifact_type`, `executor_type`, per-artifact size, total artifact size, and JSON validity for `context_updates` and `contract_candidates`.
- Contract candidates remain unlocked ProjectContext candidates and are not auto-locked.
- External code artifacts are stored only and never auto-executed.
- Dangerous command patterns in output or code artifacts are marked as warnings and written to `ExternalEvent` audit logs.
- Rejections and writeback warnings are written to `ExternalEvent` audit logs.
- Updated `docs/architecture.md` with scope and writeback validation rules.

### Known Issues

- Real contract conflict detection is still backed by the existing placeholder checker.
- External events are persisted and pushed through the existing SSE workflow stream, but richer event filtering and WebSocket channels are not implemented yet.
- ~~`external-agent-mock` is a protocol simulator only; it does not authenticate to the Web API, create workflows, or call real AI models.~~ **Now supports real MiMo model calls** in `run --provider mimo` mode (2026-05-15 update).
- ~~Delivery packaging currently updates delivery status; richer package generation and artifact previews remain pending.~~ **DeliveryCenter artifact display enhanced** in 2026-05-15 update.

### Next TODO

- Add SSE/WebSocket real-time external event filtering and reconnect behavior.
- Build VS Code/Cursor plugin MVP on top of the external control protocol.
- Implement MCP Server MVP with the documented tools/resources/prompts.
- ~~Enhance DeliveryCenter external artifact display for images, videos, zips, patches, and generated docs.~~ **Done** in 2026-05-15 update.
- Replace placeholder contract checking with real locked-contract validation.

Current positioning update: AI Workflow Workbench is a visual AI Workflow Harness. It supports Web internal control, Web external controlled mode, IDE-controlled mode, MCP-controlled mode, API-controlled mode, and manual mode. External Codex/Cursor/Antigravity/Gemini/Claude Code/MCP Clients can act as orchestrator or executor through the protocol documented in the 2026-05-15 Harness Positioning Update section below.

Updated: 2026-05-14 (Element Plus 按需引入)

## 1. Project Overview

AI Workflow Workbench 是一个基于总控 Agent、结构化上下文记忆、API 契约锁定、渐进式披露和模型马桶塞的可视化 AI 工作流平台。目标是把复杂 AI 任务拆解为可运行、可观察、可恢复、可导出的工作流节点，并让用户在画布上下文中完成主要操作。

## 2. Current Architecture

- Frontend: Vue 3 + Vite + TypeScript + Element Plus + Vue Flow。
- Backend: Go + Gin + GORM + SQLite/MySQL/PostgreSQL 可配置。
- Model Plunger integration: 后端通过 `internal/modelplunger` 代理远程模型网关，前端已有嵌入页和模型调用记录入口。
- Orchestrator Agent: `OrchestratorService` 支持节点级总控运行、全工作流总控运行（`RunWorkflowWithOrchestrator`）和决策记录。
- ProjectContext Memory: `ProjectContext` 保存结构化上下文、摘要、锁定状态和披露等级。
- Contract Lock: `ContractService` 支持锁定上下文、解锁、契约一致性检查。
- Progressive Disclosure: `ContextDisclosureService` 支持最小上下文包、请求更多上下文、披露日志和审批流。
- Execution Log: `ExecutionLog` 记录请求、响应、耗时、token、模型网关诊断和错误信息。
- Workflow Canvas: `WorkflowCanvas.vue` 是当前主要操作中心，已加入顶部操作栏、右侧统一面板、下一步建议和命令面板。

## 3. Completed Features

- 工作流创建、列表、详情、删除、模板导入和保存为模板。
- Vue Flow 工作流画布、节点拖拽、节点展开/折叠、SSE 进度刷新。
- 节点运行、跳过、继续拆分、Prompt 编辑、Token 预估。
- 总控 Agent 节点级执行、总控决策记录、AgentState 查询。
- 总控 Agent 全局规划 `PlanNextAction`，自动选择下一个可执行节点生成决策。
- 总控 Agent 全工作流执行（`POST /api/workflows/:id/orchestrator-run`），支持拓扑排序顺序执行、completed/skipped 跳过、failed/blocked 恢复、ContextRequest waiting_user 暂停、ctx 取消、AgentState 全程更新。
- 总控 Agent 全局规划（`PlanNextAction`），自动选择下一个可执行节点并调用 LLM 生成决策。
- 前端"总控运行"按钮已接通 orchestrator-run API，支持 waiting_user / failed / completed 状态展示。
- ContextRequest 批准/拒绝按钮已接通右侧面板，批准后可重新触发总控运行恢复执行。
- 后端单元测试覆盖 RunWorkflowWithOrchestrator 核心场景（13 个测试用例）。
- NodeControlPanel 模型配置：模型平台/模型选择、保存偏好、测试连接。
- SSE 实时联动：节点/工作流事件自动刷新右侧日志、AgentState、ContextRequests、Suggestion。
- 前端全路由 dynamic import 代码分割。
- Element Plus 按需引入（unplugin-vue-components + unplugin-auto-import），主包 1.4MB → 306KB。
- ProjectContext 上下文记忆、API 契约锁定、契约一致性检查。
- 渐进式披露：ContextRequest、ContextDisclosureLog、最小上下文包。
- Model Plunger 远程调用、健康检查、模型调用记录代理。
- ExecutionLog 执行日志和节点级执行日志接口。
- Markdown/JSON 及场景化导出。
- 本次新增：`WorkflowActionBar`、`WorkflowRightPanel`、`NodeControlPanel`、`NextStepSuggestion`、`CommandPalette`、`useWorkflowActions`、`POST /api/workflows/:id/suggest-next-action`。

## 4. Latest Changes

**本轮新增（Element Plus 按需引入）：**
- 安装 `unplugin-vue-components@0.27.0` + `unplugin-auto-import@0.18.0`。
- 修改 `vite.config.ts`：配置 `AutoImport`（vue/vue-router/ElMessage/ElMessageBox/ElNotification）+ `Components`（ElementPlusResolver），生成 `auto-imports.d.ts` 和 `components.d.ts`。
- 修改 `main.ts`：移除 `import ElementPlus from 'element-plus'` 和 `import 'element-plus/dist/index.css'` 全量导入。
- 修复 `ExecutionLogs.vue`、`WorkflowAudit.vue`、`WorkflowContexts.vue` 的 `el-tag` type 属性类型注解。
- 效果：主包 JS 1,036KB → 258KB（-75%），CSS 376KB → 49KB（-87%），总主包 ~1,412KB → ~306KB（-78%）。

**上一轮（drawer 清理 + 错误恢复增强）：**
- 修改 `WorkflowCanvas.vue`：删除旧 `<el-drawer>` 节点详情面板（~100 行模板 + 相关 CSS/JS），节点操作完全由 `NodeControlPanel` + `WorkflowRightPanel` 承接；清理 `drawer`、`templates`、`selectedTemplateId`、`nodeEstimation`、`nodeRequests`、`dependencies`、`recommendedTemplates` 等未使用变量和 `applyTemplate`、`sceneForNodeType`、`templateLabel`、`updateNodeEstimation`、`onNodeParamsChange` 函数。
- 修改 `service.go`：`friendlyAIError` 重写为基于 `categorizeError` 的结构化错误分类（auth_failed/rate_limited/timeout/quota_exceeded/server_error/network_error/model_not_found），返回用户友好消息和恢复建议。
- 修改 `suggestion_service.go`：失败节点建议根据 ExecutionLog 错误日志动态生成恢复动作（认证失败→管理平台、频率超限→稍后重试、超时→重试或跳过、额度不足→切换平台）。

**上一轮（模型切换 + SSE 联动 + 代码分割）：**
- 修改 `NodeControlPanel.vue`：新增"模型配置"区域，支持选择模型平台/模型、保存模型偏好、测试连接；调用 `api.mpProviders()`、`api.mpModels()`、`api.mpTest()`、`api.updateNode()`。
- 修改 `WorkflowCanvas.vue`：`applySnapshot`/`applyNode` 新增 `debouncedRefreshPanel`（800ms），SSE 事件自动刷新 AgentState、ContextRequests、Logs、Suggestion。
- 修改 `router/index.ts`：所有路由改为 `() => import(...)` 动态导入，主包从 1,327KB 降至 1,036KB。

**上一轮（TS 构建修复）：**
- 修复 `WorkflowAudit.vue`：`ref([])` → `ref<any[]>([])`，函数参数加类型注解。
- 修复 `WorkflowContexts.vue`：`ref([])` → `ref<any[]>([])`，`currentCtx` 改为 `ref<any>`，函数参数加类型注解，`handleAdd` 补全字段。
- 修复 `WorkflowContracts.vue`：`ref([])` → `ref<any[]>([])`，函数参数加类型注解。
- `npm run build`（`vue-tsc -b && vite build`）零错误通过。

**上一轮（Orchestrator 全链路接通）：**
- 实现 `PlanNextAction`（`orchestrator_service.go`）：自动选择下一个可执行节点并调用 LLM 生成决策，替代原 `not implemented` 占位。
- 修改 `WorkflowCanvas.vue`：`handleWorkflowAction('runWorkflow')` 改为调用 `orchestratorRun()`（总控 API），`orchestratorRun()` 重写支持成功/失败/waiting_user 三种状态处理；新增 `approveContextRequest`、`rejectContextRequest`、`resumeAfterContextApproved` 函数；底部总控面板支持 `waiting_user` 状态显示。
- 修改 `WorkflowRightPanel.vue`：上下文请求标签页新增批准/拒绝按钮和"批准后继续总控运行"操作；新增 `approve-request`、`reject-request`、`resume-orchestrator` 事件；新增 `hasPendingRequests` 计算属性。
- 修改 `useWorkflowActions.ts`：新增 `isWaitingUser` 计算属性；`runWorkflow` 按钮在 `waiting_user` 状态下显示为"继续总控运行"并使用 warning 色调。
- 新增 `orchestrator_service_test.go`：13 个测试用例，覆盖 workflow 不存在、无模型平台、归属校验、全部完成、跳过节点、依赖阻塞、失败重置、并发阻止、ctx 取消、AgentState 创建/更新等场景。

**上一轮：**
- 实现 `RunWorkflowWithOrchestrator` + `upsertAgentState`（`orchestrator_service.go`）。
- 修改 `OrchestratorRunWorkflow` handler 从 501 → 真实调用；修复 userID 取值 bug。
- 新增 `frontend/src/components/workflow/WorkflowActionBar.vue`：画布顶部统一操作栏，集中总控运行、暂停、失败继续、当前节点运行、契约检查、上下文、契约、日志、模型调用、导出、模型马桶塞等入口。
- 新增 `frontend/src/components/workflow/WorkflowRightPanel.vue`：右侧可折叠、可拖拽调整宽度的统一 Tabs 面板，包含节点详情、上下文、契约、日志、模型调用、总控决策、诊断、导出、上下文请求和披露记录。
- 新增 `frontend/src/components/workflow/NodeControlPanel.vue`：节点控制台，集中节点信息、Prompt/Input/Output 编辑、运行、总控运行、拆分、请求上下文、查看日志、查看模型调用、打开模型马桶塞、契约检查、复制和导出节点结果。
- 新增 `frontend/src/components/workflow/NextStepSuggestion.vue`：显示下一步建议和可执行按钮。
- 新增 `frontend/src/components/common/CommandPalette.vue`：Ctrl + K 命令面板，支持当前画布上下文下的快捷命令。
- 新增 `frontend/src/composables/useWorkflowActions.ts`：根据 workflow、selectedNode、ContextRequest、Model Plunger 状态计算操作可用性。
- 修改 `frontend/src/views/WorkflowCanvas.vue`：把画布页改造成主操作中心，常用查看操作优先在右侧面板完成。
- 修改 `frontend/src/api/http.ts`：兼容标准 `{code,data}` 响应和旧接口直接返回数组/对象的响应。
- 修改 `frontend/src/api/workbench.ts`：新增 `suggestNextAction` 和 `nodeLogs` API。
- 修改 `frontend/src/types/index.ts`：补充 WorkflowNode、ExecutionLog、WorkflowSuggestion 相关字段。
- 新增 `backend/internal/service/suggestion_service.go`：按工作流状态、失败节点、上下文请求、契约状态、数据库结构上下文和完成状态生成下一步建议。
- 新增 `backend/internal/handler/suggestion.go`：暴露 `POST /api/workflows/:id/suggest-next-action`。
- 修改 `backend/internal/handler/log.go`：新增节点级执行日志 `GET /api/workflows/:id/nodes/:node_id/execution-logs`。
- 修改 `backend/internal/handler/router.go` 和 `backend/internal/service/service.go`：挂载新接口和 SuggestionService。

## 5. Important Files

- `frontend/src/views/WorkflowCanvas.vue`
- `frontend/src/components/workflow/WorkflowActionBar.vue`
- `frontend/src/components/workflow/WorkflowRightPanel.vue`
- `frontend/src/components/workflow/NodeControlPanel.vue`
- `frontend/src/components/workflow/NextStepSuggestion.vue`
- `frontend/src/components/workflow/DeliveryCenter.vue`
- `frontend/src/components/common/CommandPalette.vue`
- `frontend/src/composables/useWorkflowActions.ts`
- `frontend/src/api/workbench.ts`
- `frontend/src/api/http.ts`
- `frontend/src/types/index.ts`
- `backend/internal/service/suggestion_service.go`
- `backend/internal/handler/suggestion.go`
- `backend/internal/handler/log.go`
- `backend/internal/handler/artifact.go`
- `backend/internal/handler/external_control.go`
- `backend/internal/handler/router.go`
- `backend/internal/model/models.go`
- `backend/pkg/response/response.go`
- `backend/internal/service/orchestrator_service.go`：OrchestratorService，含 RunWorkflowWithOrchestrator、PlanNextAction
- `backend/internal/service/orchestrator_service_test.go`：13 个测试用例
- `frontend/vite.config.ts`：Element Plus 按需引入配置
- `frontend/src/main.ts`：移除全量 Element Plus 导入
- `backend/internal/handler/orchestrator.go`：OrchestratorRunWorkflow 已接通
- `project_status.md`
- `tools/external-agent-mock/main.go`：CLI 入口，支持 state/nodes/request-context/event/write-output/package-delivery/run 命令
- `tools/external-agent-mock/runner.go`：run 命令执行流程编排（mock/mimo 模式）
- `tools/external-agent-mock/mimo.go`：MiMo API 客户端（OpenAI-compatible chat completions）
- `tools/external-agent-mock/http.go`：共享 HTTP 工具函数
- `tools/external-agent-mock/mimo_test.go`：MiMo 客户端单元测试（8 个）
- `tools/external-agent-mock/runner_test.go`：Runner 逻辑单元测试（16 个）
- `mcp-server/main.go`：MCP Server 入口，stdio 传输，MCP 协议循环
- `mcp-server/protocol.go`：MCP JSON-RPC 2.0 类型定义
- `mcp-server/client.go`：Workbench 外部控制 API HTTP 客户端
- `mcp-server/tools.go`：6 个 MCP 工具定义和处理器
- `mcp-server/server_test.go`：18 个单元测试
- `mcp-server/README.md`：MCP Server 使用文档
- `scripts/demo-external-mimo.ps1`：一键 Demo 脚本（PowerShell）
- `scripts/demo-external-mimo.sh`：一键 Demo 脚本（Bash）
- `docs/demo-external-mimo.md`：Demo 使用文档
- `backend/internal/handler/rollback.go`：节点输出和成果资产版本回滚处理器
- `backend/internal/service/quality_gate_service.go`：交付质量门禁服务
- `backend/internal/handler/quality_gate.go`：质量门禁 API 处理器
- `frontend/src/components/workflow/QualityGatePanel.vue`：质量门禁前端组件
- `ide-plugins/vscode-workbench-companion/package.json`：VS Code 插件配置
- `ide-plugins/vscode-workbench-companion/src/extension.ts`：VS Code 插件入口
- `ide-plugins/vscode-workbench-companion/src/api/workbenchClient.ts`：Workbench API 客户端
- `ide-plugins/vscode-workbench-companion/src/views/WorkflowTreeProvider.ts`：工作流状态树视图
- `ide-plugins/vscode-workbench-companion/src/views/EventTreeProvider.ts`：外部事件树视图
- `ide-plugins/vscode-workbench-companion/src/commands/writeBackSelection.ts`：回写选中文本命令
- `ide-plugins/vscode-workbench-companion/src/commands/writeBackCurrentFile.ts`：回写当前文件命令
- `ide-plugins/vscode-workbench-companion/README.md`：插件使用文档

## 6. API Summary

- `POST /api/workflows/:id/suggest-next-action`: 返回下一步建议。
- `GET /api/workflows/:id/contexts`: 工作流上下文记忆。
- `GET /api/workflows/:id/contracts`: 已锁定 API 契约/契约上下文。
- `POST /api/workflows/:id/contracts/check`: 契约一致性检查。
- `GET /api/execution-logs?workflow_id=:id`: 工作流执行日志。
- `GET /api/workflows/:id/execution-logs`: 工作流执行日志。
- `GET /api/workflows/:id/nodes/:node_id/execution-logs`: 节点级执行日志。
- `GET /api/model-plunger/health`: 模型马桶塞健康检查。
- `GET /api/model-plunger/model-call-logs?workflow_id=:id&node_id=:node_id`: 模型调用记录代理。
- `POST /api/workflows/:id/orchestrator-run`: 全工作流总控执行（已实现）。
- `POST /api/workflows/:id/orchestrator/plan`: 总控全局规划（已实现）。
- `POST /api/workflows/:id/nodes/:node_id/orchestrator-run`: 节点级总控执行。
- `POST /api/workflows/:id/context-requests/:request_id/approve`: 批准上下文请求。
- `POST /api/workflows/:id/context-requests/:request_id/reject`: 拒绝上下文请求。
- `GET /api/workflows/:id/orchestrator-decisions`: 总控决策记录。
- `GET /api/workflows/:id/context-requests`: 上下文请求。
- `GET /api/workflows/:id/nodes/:node_id/context/disclosures`: 披露记录。
- `GET /api/workflows/:id/export?format=markdown|json|development_plan|video_plan|code_tasks|test_cases|thesis_outline`: 导出。
- `GET /api/workflows/:id/artifacts`: 工作流交付产物列表（含 node_title、node_status、delivery_type、delivery_status）。
- `GET /api/workflows/:id/nodes/:node_id/output-versions`: 节点输出版本历史。
- `POST /api/workflows/:id/nodes/:node_id/output-versions/:version_id/rollback`: 回滚节点输出到指定版本。
- `GET /api/artifacts/:id/versions`: 成果资产版本历史。
- `POST /api/artifacts/:id/versions/:version_id/rollback`: 回滚成果资产到指定版本。
- `POST /api/workflows/:id/quality-gate/run`: 运行交付质量门禁检查。
- `GET /api/workflows/:id/quality-gate/latest`: 获取最新质量门禁结果。
- `GET /api/workflows/:id/quality-gate/issues`: 获取质量门禁问题列表。
- `POST /api/workflows/:id/quality-gate/force`: 强制通过质量门禁。
- MCP Server (`mcp-server/`): 独立 Go 服务，通过 stdio MCP 协议暴露 15 个工具（get_workflow_state, list_workflow_nodes, get_node_detail, suggest_next_action, request_context, write_node_output, report_external_event, package_delivery, run_quality_gate, get_quality_gate, list_quality_gate_issues, rollback_node_output, rollback_artifact, get_delivery_artifacts）。
- VS Code Plugin (`ide-plugins/vscode-workbench-companion/`): TypeScript VS Code Extension，通过 External Control API 连接 Workbench，提供侧边栏工作流状态和事件视图，支持回写选中文本/文件、触发交付、查看质量门禁。
- External API 新增：`POST /suggest-next-action`, `POST /quality-gate/run`, `GET /quality-gate/latest`, `GET /quality-gate/issues`, `POST /nodes/:id/output-versions/:vid/rollback`, `POST /artifacts/:id/versions/:vid/rollback`, `GET /artifacts`。
- 通用外部总控 Agent 支持：不再写死 Codex，支持 Codex/Gemini/MiMo/Cursor/Claude Code/Antigravity/MCP Client/Custom Agent。

## 7. Known Issues

- ~~`POST /api/workflows/:id/orchestrator-run` 仍是后端占位接口~~ **已实现**。
- ~~右侧面板"批准/拒绝 ContextRequest"未接通~~ **已接通**。
- ~~前端"总控运行"按钮调用普通 run API~~ **已修正为调用 orchestrator-run**。
- ~~`PlanNextAction` 未实现~~ **已实现**。
- 右侧面板"申请修改契约""修复输出"等按钮仍需要接真实操作。
- Model Plunger iframe/嵌入页可能受部署、跨域或服务未启动影响；画布顶部现在会提示不可用并提供入口。
- ~~前端 `npm run build` 被 TypeScript 错误阻塞~~ **已修复**。
- ~~右侧面板数据不自动刷新~~ **已修复**：SSE 事件通过 debouncedRefreshPanel 自动刷新 AgentState、Logs、ContextRequests、Suggestion。
- ~~模型切换/测试未接通~~ **已接通**：NodeControlPanel 新增模型平台/模型选择、保存偏好、测试连接。
- ~~Element Plus 按需引入~~ **已实现**：`unplugin-vue-components` + `unplugin-auto-import`，主包从 1.4MB 降至 306KB。

## 8. Next TODO

- 补充 PlanNextAction 和 ContextRequest 审批流的端到端测试。
- 后续每轮开发结束继续更新 `project_status.md`。
- 添加插件 TypeScript 编译到 CI 流程。

## 9. How to Continue

- 后续 Codex 会话请先阅读 `project_status.md`。
- 再阅读 `README.md` 和旧版 `PROJECT_STATUS.md`，确认历史背景。
- 再检查当前 `git diff`，避免覆盖用户或其他会话已有改动。
- 不要重写已有架构，优先保持最小侵入式修改。
- 画布页是新的主操作中心，新增功能优先嵌入右侧面板或顶部操作栏。
- 如果某功能只是前端占位，必须在本文件标明“占位”。
- 如果某接口尚未接通，必须在 Known Issues 标明“未接通”。
- 新功能完成后必须再次更新 `project_status.md`。
# 2026-05-15 Harness Positioning Update

## Project Overview

AI Workflow Workbench is now defined as a visual AI Workflow Harness engineering platform that can be controlled from Web, IDE plugins, MCP Clients, external Agent APIs, or manual operation. It is responsible for workflow modeling, node decomposition, dependency orchestration, node state tracking, context memory, contract locking, progressive disclosure, execution logs, error recovery, bounded self-optimization, DeliveryCenter artifacts, and visual progress.

It is not a closed AI chat tool and not a single AI generator. External Codex, Cursor, Antigravity, Gemini, Claude Code, MCP Client, webhook executor, image service, video service, or another external Agent can be the orchestrator or executor.

## Architecture

- Web can run in `web_internal` mode with the built-in Orchestrator Agent, or in `web_external_controlled` mode where an external tool controls the workflow while the Web canvas shows state.
- IDE and MCP modes treat the IDE model or MCP Client model as the external orchestrator.
- Code, image, video, document, and test nodes can be executed by external executors and written back through the unified writeback protocol.
- Workbench owns state, context, contract checks, visualization, execution logs, delivery, and bounded optimization records.
- Model Plunger is only a model connectivity/configuration test tool. It is not the workflow gateway, orchestrator, executor, delivery system, or optimization loop.

## Completed Features In This Update

- Added Workflow control fields: `orchestrator_mode`, `executor_mode`, `control_mode`, external orchestrator/session/trace fields, external permission flags, delivery status fields, and external control token metadata.
- Added WorkflowNode executor fields: `executor_type`, `executor_source`, external executor/task/trace fields, `generated_by`, `output_origin`, `output_validation_status`, `artifact_type`, and `expected_delivery_type`.
- Added `ExternalEvent` audit model and GORM AutoMigrate registration.
- Added external controlled Web API foundation under `/api/external/workflows/:id/...`.
- Added one-time external control token generation and revoke endpoints for authenticated Web users.
- Added external output writeback protocol support for node output, summary, artifacts, context updates, contract candidates, issues, execution log, contract check metadata, progress refresh, and SSE refresh.
- Added external event API and frontend external event display.
- Updated Workflow canvas to show current control mode, external controller, trace id, external token controls, read-only/writeable state, and external event panel.
- Updated DeliveryCenter artifact persistence to accept external artifact types and source metadata.
- Added `docs/architecture.md`, `docs/mcp-design.md`, and `docs/ide-plugin-design.md`.
- Updated README with Harness-first positioning and Model Plunger boundary.

## Known Issues

- External Codex/Cursor/Antigravity/Gemini IDE plugins are not implemented yet.
- ~~MCP Server tools/resources/prompts are documented but not fully implemented.~~ **MCP Server MVP implemented** with 6 tools and 3 resources in 2026-05-15 update. Prompts and remaining tools still TODO.
- External image/video generators are not actually integrated yet.
- Self-optimization external API is a bounded placeholder that returns `max_iterations: 3`; full OptimizationRun/OptimizationIssue execution is still TODO.
- External API token authorization exists, but production hardening still needs rate limiting, token scopes, and richer audit filtering.
- Contract check logic still uses the existing placeholder checker.

## Next TODO

- Harden external API auth with scoped tokens, rate limits, token rotation history, and operation-level audit views.
- Add WebSocket/SSE external event filtering and richer real-time displays.
- Build VS Code/Cursor plugin MVP.
- ~~Implement MCP Server tools/resources/prompts.~~ **MCP Server MVP done** in 2026-05-15 update. Remaining tools and prompts still TODO.
- Connect real image and video generation executors.
- ~~Improve DeliveryCenter display for external artifacts, including preview/rendering for images, videos, zips, and patches.~~ **Done** in 2026-05-15 DeliveryCenter update.
- Implement real bounded OptimizationRun and OptimizationIssue records.
