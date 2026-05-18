# Status Overview + Telemetry E2E

## 1. 功能目标

让外部 Agent 用最少调用完成 Workflow 进度上报和产物提交，Web 端默认显示轻量 Status Overview 视图。

核心流程：

```
workflow_entry → create_workflow_from_prompt → report_progress → complete_node → (Web 查看)
```

## 2. 什么时候进入 Status Overview Mode

| 条件 | 默认视图 |
|------|----------|
| `control_mode = web_external_controlled` 且 `agent_control_style = telemetry` | status_overview |
| `control_mode = web_external_controlled` 且 `agent_control_style = orchestrator` | full_canvas (debug) |
| `control_mode = web_internal` | full_canvas (debug) |
| URL 带 `?view=status_overview` | status_overview |
| 用户手动切换 | 按选择 |

判断逻辑在 `WorkflowCanvas.vue` 的 `activeDisplayMode` computed 中：

```
if agent_control_style == 'telemetry' && control_mode == 'web_external_controlled'
  → status_overview
```

## 3. 三种视图模式区别

| 模式 | 展示内容 | 隐藏内容 |
|------|----------|----------|
| **Status Overview** | 进度、节点状态、外部事件、产物摘要、Quality Gate、模型马桶塞入口 | prompt、context、contract、raw output、execution log |
| **Full Canvas** (debug) | 完整画布、节点拖拽、右侧面板、所有详情 | 无 |
| **Debug** | 同 Full Canvas，额外展示 prompt/context/contract/raw JSON | 无 |

切换方式：
- 顶部视图切换栏：自动 / 状态概览 / Coding 看板 / Media 预览 / Debug 调试
- URL 参数：`?view=status_overview` / `?view=full_canvas` / `?view=debug`

## 4. 三种 agent_control_style 区别

| Style | 谁创建 Workflow | 谁拆节点 | Agent 做什么 |
|-------|----------------|----------|-------------|
| **telemetry** | Workbench 模板 | Workbench 模板 | 只上报进度和产物 |
| **executor** | Workbench 或用户 | Workbench 或总控 | 执行指定节点 |
| **orchestrator** | Agent 自定义 | Agent 自定义 | 全流程控制 |

推荐：默认使用 `telemetry`，省 token、稳定。

## 5. workflow_entry 调用示例

```bash
curl -X POST http://localhost:8080/api/external/workflow-entry \
  -H "Content-Type: application/json" \
  -d '{
    "user_prompt": "帮我做一个个人订阅管理系统",
    "agent_name": "MiMo",
    "agent_source": "api"
  }'
```

返回：

```json
{
  "code": 0,
  "data": {
    "entry_state": "need_action_selection",
    "detected_task_type": "coding",
    "recommended_display_mode": "status_overview",
    "recommended_delivery_type": "code_project",
    "recommended_agent_control_style": "telemetry",
    "available_actions": [
      {"action": "create_workflow_from_prompt", "label": "新建 Workflow"},
      {"action": "view_recent_workflows", "label": "查看最近 Workflow"},
      {"action": "attach_to_workflow", "label": "绑定已有 Workflow"}
    ],
    "message": "请选择要新建、查看还是绑定 Workflow"
  }
}
```

## 6. create_workflow_from_prompt 调用示例

```bash
curl -X POST http://localhost:8080/api/external/workflows/create-from-prompt \
  -H "Content-Type: application/json" \
  -d '{
    "user_prompt": "帮我做一个个人订阅管理系统",
    "agent_name": "MiMo",
    "agent_source": "api"
  }'
```

返回：

```json
{
  "code": 0,
  "data": {
    "workflow": {
      "workflow_id": 123,
      "title": "帮我做一个个人订阅管理系统",
      "display_mode": "status_overview",
      "delivery_type": "code_project",
      "agent_control_style": "telemetry",
      "web_url": "http://localhost:8080/workflows/123?view=status_overview",
      "next_action": "report_progress",
      "message": "Workflow 已创建，可以在 Web 端查看进度"
    },
    "token": "<external_control_token_once>"
  }
}
```

保存返回的 `token` 和 `workflow_id`，后续调用使用。

## 7. report_progress 调用示例

```bash
# 需求分析 20%
curl -X POST http://localhost:8080/api/external/workflows/123/telemetry/progress \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{
    "node_id": 36,
    "status": "running",
    "progress": 20,
    "message": "正在分析需求",
    "agent_name": "MiMo",
    "executor_type": "external_mimo"
  }'

# 代码生成 70%
curl -X POST http://localhost:8080/api/external/workflows/123/telemetry/progress \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{
    "node_id": 39,
    "status": "running",
    "progress": 70,
    "message": "正在生成后端代码",
    "agent_name": "MiMo",
    "executor_type": "external_mimo"
  }'
```

约束：
- `message` 最多 100 字符
- `progress` 范围 0-100
- `status` 必填（running / failed）
- 写入 ExternalEvent，推送 SSE

## 8. complete_node 调用示例

```bash
curl -X POST http://localhost:8080/api/external/workflows/123/telemetry/complete \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{
    "node_id": 39,
    "status": "completed",
    "output_summary": "后端代码生成完成，包含 main.go、handler、model、middleware 共 9 个文件",
    "workspace": {
      "mode": "local_folder",
      "path": "C:\\Users\\xxx\\Desktop\\todo-api"
    },
    "delivery": {
      "open_mode": "open_folder"
    },
    "artifacts": [
      {
        "artifact_type": "code_file",
        "title": "Backend Source Code",
        "content_text": "package main\n\nimport (...)\n\nfunc main() { ... }",
        "format": "go"
      }
    ],
    "agent_name": "MiMo",
    "executor_type": "external_mimo"
  }'
```

效果：
- 节点状态更新为 completed
- output_summary 保存到节点
- workspace 路径保存到 Workflow
- artifacts 进入 DeliveryCenter
- 写入 ExecutionLog 和 ExternalEvent
- 推送 SSE，Web 端实时更新

## 9. create_custom_workflow 高级模式

仅当 `agent_control_style = orchestrator` 时可用。

```bash
curl -X POST http://localhost:8080/api/external/workflows/create-custom \
  -H "Content-Type: application/json" \
  -d '{
    "user_prompt": "自定义工作流",
    "agent_name": "MiMo",
    "agent_control_style": "orchestrator",
    "workflow_schema": {
      "nodes": [
        {"title": "需求分析", "node_type": "planning", "order_index": 1},
        {"title": "代码生成", "node_type": "code_generation", "order_index": 2},
        {"title": "测试", "node_type": "testing", "order_index": 3}
      ],
      "edges": [
        {"source_index": 0, "target_index": 1},
        {"source_index": 1, "target_index": 2}
      ]
    }
  }'
```

校验规则：
- nodes 非空
- node_type 在白名单内
- title 不为空
- edges 引用的 index 必须存在
- 不允许自环
- 不允许环

## 10. Web 查看链接

创建 Workflow 后，返回的 `web_url` 格式：

```
http://localhost:5173/workflows/{id}?view=status_overview
```

打开后默认显示 Status Overview Mode。

也可以手动切换：
- `?view=status_overview` — 略缩状态
- `?view=full_canvas` — 完整画布
- `?view=debug` — 调试详情

## 11. MCP Tools 调用流程

```
1. workflow_entry(user_prompt="帮我做一个订阅系统")
   → 返回 detected_task_type, recommended modes, available_actions

2. create_workflow_from_prompt(user_prompt="帮我做一个订阅系统", agent_name="MiMo")
   → 返回 workflow_id, token, web_url

3. report_progress(workflow_id="123", node_id="36", status="running", progress=20, message="分析需求中")
   → Web 端实时更新

4. report_progress(workflow_id="123", node_id="39", status="running", progress=70, message="生成代码中")
   → Web 端实时更新

5. complete_node(workflow_id="123", node_id="39", output_summary="代码完成", artifacts=[...])
   → 节点完成，产物进入 DeliveryCenter

6. get_workflow_state(workflow_id="123")
   → 确认状态
```

## 12. VS Code 插件操作流程

1. **AI Workbench: Configure Connection** — 配置 base URL、workflow ID、token
2. **AI Workbench: Create Workflow from Prompt** — 输入需求，自动创建 Workflow，打开 Web
3. **AI Workbench: Report Progress** — 选择节点，输入 message 和 progress
4. **AI Workbench: Complete Node** — 选择节点，提交 output_summary 和当前文件为 artifact
5. **AI Workbench: Open Status Overview** — 打开 `?view=status_overview`
6. **AI Workbench: Open Full Canvas** — 打开 `?view=full_canvas`

## 13. Coding 示例

需求："帮我做一个 Todo List API"

```
workflow_entry → detected_task_type=coding, delivery_type=code_project
create_workflow_from_prompt → 创建 9 个节点（需求分析→架构→API→数据库→后端→前端→测试→交付→QG）
report_progress node=需求分析 status=running progress=20 message="分析需求中"
report_progress node=后端生成 status=running progress=70 message="生成 Go 代码"
complete_node node=后端生成 status=completed artifacts=[code_file:main.go, code_file:handler.go]
```

Web 端 Status Overview 显示：
- 进度 70%
- 节点时间线：需求分析✓ 架构设计✓ API 契约✓ 数据库✓ 后端生成✓ 前端生成⏳ 测试⏳ 交付⏳ QG⏳
- 产物：main.go, handler.go
- Quality Gate：未检查

## 14. Media Image 示例

需求："生成一张赛博朋克风格的城市海报"

```
workflow_entry → detected_task_type=media_image, delivery_type=image_result
create_workflow_from_prompt → 创建 7 个节点（需求→风格→Prompt→图片→变体→交付→QG）
report_progress node=Prompt生成 status=running progress=50 message="生成 Prompt"
complete_node node=Prompt生成 status=completed artifacts=[prompt:赛博朋克城市 Prompt]
```

Web 端 Status Overview 显示：
- 交付类型：图片生成
- 产物：Prompt 文本（尚未生成真实图片）
- 提示：当前仅生成 Prompt，尚未生成真实图片

## 15. Media Video 示例

需求："生成一个产品宣传视频"

```
workflow_entry → detected_task_type=media_video, delivery_type=video_result
create_workflow_from_prompt → 创建 7 个节点（需求→脚本→分镜→Prompt→视频→交付→QG）
report_progress node=分镜生成 status=running progress=40 message="生成分镜表"
complete_node node=分镜生成 status=completed artifacts=[storyboard:分镜表 JSON]
```

Web 端 Status Overview 显示：
- 交付类型：视频生成
- 产物：分镜表（尚未生成真实视频）

## 16. 常见错误

### token scope 不足

```json
{"code": 403, "message": "insufficient_scope", "required_scope": "write_output", "current_scopes": ["read_state"]}
```

解决：重新生成 token，确保包含所需 scope。

### workflow_id 错误

```json
{"code": 404, "message": "Workflow not found"}
```

解决：检查 workflow_id 是否正确，是否属于当前用户。

### progress 超出 0-100

```json
{"code": 400, "message": "progress must be 0-100"}
```

解决：后端自动 clamp 到 0-100，但建议 Agent 端也做校验。

### message 超长

后端自动截断到 100 字符，但建议 Agent 端控制在 30 字以内。

### artifact 类型非法

```json
{"code": 400, "message": "invalid artifact_type"}
```

解决：使用合法类型（code_file, markdown, image, video, prompt, storyboard 等）。

### complete_node 没有产物

可以不传 artifacts，但建议至少传 output_summary，否则节点完成但无内容。

### Status Overview 没自动显示

检查：
1. `agent_control_style` 是否为 `telemetry`
2. `control_mode` 是否为 `web_external_controlled`
3. 手动切换到状态概览：顶部视图切换栏
4. URL 加 `?view=status_overview`
