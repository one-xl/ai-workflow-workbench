# AI Workflow Workbench Companion (VS Code / Cursor)

VS Code / Cursor 侧边栏 Companion 插件，用于连接 AI Workflow Workbench，观察工作流状态，并将 IDE 中的内容回写到 Workbench。

## 定位

本插件是 **外部控制入口和观察面板**，不是完整 Web 画布：

- ✅ 观察工作流状态和节点列表
- ✅ 查看外部事件日志
- ✅ 将编辑器选中文本回写为节点 output
- ✅ 将当前文件回写为 code_file artifact
- ✅ 触发交付打包
- ✅ 查看质量门禁状态
- ✅ 手动上报外部事件
- ❌ 不实现总控 Agent
- ❌ 不调用模型
- ❌ 不保存模型 API Key

## 安装

### 开发模式安装

```bash
cd ide-plugins/vscode-workbench-companion
npm install
npm run compile
```

在 VS Code 中按 `F5` 启动 Extension Development Host。

### 打包安装

```bash
npm install
npm run compile
npx @vscode/vsce package
```

生成 `.vsix` 文件后在 VS Code 中安装。

## 配置

在 VS Code Settings 中配置（或使用命令面板 `AI Workbench: Configure Connection`）：

| 设置项 | 默认值 | 说明 |
|--------|--------|------|
| `aiWorkflowWorkbench.baseUrl` | `http://localhost:8080` | Workbench 后端地址 |
| `aiWorkflowWorkbench.workflowId` | `""` | 工作流 ID |
| `aiWorkflowWorkbench.externalToken` | `""` | External Control Token |
| `aiWorkflowWorkbench.autoRefreshIntervalSeconds` | `10` | 自动刷新间隔（秒），0 禁用 |

### 获取 Token

1. 在 Workbench Web UI 中打开目标工作流
2. 点击 "Generate token"
3. 选择 "External orchestrator" 或自定义 scopes
4. 复制 token（仅显示一次）

### 所需 Token Scopes

推荐 scopes：

- `read_state` — 读取工作流状态
- `read_nodes` — 读取节点列表
- `write_output` — 回写节点 output
- `write_artifact` — 回写 artifact
- `trigger_delivery` — 触发交付打包
- `read_state` — 上报外部事件

## 使用

### 侧边栏

Activity Bar 中点击 "AI Workbench" 图标打开侧边栏，包含：

1. **Workflow 状态** — 工作流标题、状态、进度、控制模式、交付状态、质量门禁、节点列表
2. **External Events** — 最近 50 条外部事件日志

### 命令

| 命令 | 说明 |
|------|------|
| `AI Workbench: Refresh` | 刷新工作流状态、节点、事件 |
| `AI Workbench: Open Web Canvas` | 在浏览器中打开 Web 画布 |
| `AI Workbench: Write Selection to Node Output` | 将选中文本回写到指定节点 output |
| `AI Workbench: Write Current File as Artifact` | 将当前文件作为 code_file artifact 回写 |
| `AI Workbench: Package Delivery` | 触发交付打包 |
| `AI Workbench: Show Quality Gate` | 显示最新质量门禁状态 |
| `AI Workbench: Report External Event` | 手动上报外部事件 |
| `AI Workbench: Configure Connection` | 配置 Workbench 连接 |

### 回写选中文本

1. 在编辑器中选中文本
2. 运行 `AI Workbench: Write Selection to Node Output`
3. 从 Quick Pick 列表中选择目标节点
4. 选中文本将作为节点 output 回写

### 回写当前文件

1. 打开目标文件
2. 运行 `AI Workbench: Write Current File as Artifact`
3. 选择目标节点
4. 文件内容将作为 `code_file` artifact 回写

### 质量门禁

运行 `AI Workbench: Show Quality Gate` 查看最新质量门禁结果。如需运行新的检查，请在 Web UI 中操作。

## 回写协议

插件使用标准 External Output Writeback Protocol 回写数据：

```json
{
  "output": "...",
  "output_summary": "...",
  "generated_by": "vscode-workbench-companion",
  "executor_type": "external_agent",
  "external_trace_id": "vscode-{timestamp}",
  "artifacts": [...]
}
```

所有回写都通过 External Control API 进行，受 token scopes 控制。

## 常见错误

| 错误 | 原因 | 解决 |
|------|------|------|
| `请先配置 Workbench 连接` | 未配置 baseUrl/workflowId/token | 运行 `AI Workbench: Configure Connection` |
| `HTTP 401: external control token expired` | Token 已过期 | 在 Web UI 重新生成 token |
| `Scope 不足: 需要 write_output` | Token 缺少 write_output scope | 在 Web UI 重新生成包含 write_output 的 token |
| `Workbench 请求失败: connect ECONNREFUSED` | Workbench 后端未启动 | 启动 Workbench 后端 |
| `获取节点列表失败: HTTP 404` | Workflow ID 错误 | 检查配置中的 workflowId |

## 安全

- Token 存储在 VS Code 全局设置中（加密存储由 VS Code 管理）
- Token 不会打印到日志或输出面板
- 所有 API 调用使用 Bearer token 鉴权
- 插件不保存模型 API Key
- 插件不执行外部回写的代码
- 插件不修改 locked contract

## 已知限制（MVP）

- 不支持 SSE 实时推送（依赖定时刷新）
- 不支持上下文请求浏览/审批
- 不支持节点运行触发
- 不支持质量门禁运行（只能查看最新结果）
- 不支持多工作流同时观察

## 依赖

- VS Code >= 1.85.0
- AI Workflow Workbench 后端运行中
- 有效的 External Control Token
