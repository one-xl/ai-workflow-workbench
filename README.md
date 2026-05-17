# AI Workflow Workbench / AI 工作流积木台

> **一句话定位**：可视化 AI Workflow Harness 工程平台 —— 给 AI 做复杂任务用的可视化 Harness，而不是封闭式 AI Agent。

AI Workflow Workbench 不是普通 AI 聊天工具，也不是单一 AI 生成器。它是一个「可视化 AI Workflow Harness 工程平台」，负责：工作流拆解、节点依赖编排、状态追踪、上下文记忆、API 契约锁定、渐进式上下文披露、外部 AI 工具接入、外部结果回写、执行审计、交付中心、质量门禁、版本回滚。

Workbench 管流程、状态、上下文、契约、审计和交付。外部 AI 工具可以管思考、生成和执行。

## Demo 演示

- 📋 [Demo 演示脚本](docs/demo-script.md) — 完整 15 分钟演示流程
- ✅ [Demo 检查清单](docs/demo-checklist.md) — 演示前 35 项检查
- 📊 [Demo 固定数据](docs/demo-data.md) — 推荐 demo 场景和预期结果
- 🎬 离线演示：模板库 → 离线演示模式 → 导入模板（无需模型连接）

## 文档导航

| 文档 | 说明 |
|------|------|
| [架构图](docs/diagrams/architecture.mmd) | 总体架构 Mermaid 图 |
| [外部控制时序图](docs/diagrams/external-control-sequence.mmd) | 外部 Agent 控制流程 |
| [上下文披露时序图](docs/diagrams/context-disclosure-sequence.mmd) | 渐进式上下文披露流程 |
| [交付+质量门禁流程](docs/diagrams/delivery-quality-gate-flow.mmd) | DeliveryCenter + Quality Gate |
| [IDE 插件交互图](docs/diagrams/ide-plugin-flow.mmd) | VS Code 插件交互流程 |
| [技术亮点](docs/technical-highlights.md) | 12 项核心技术亮点 |
| [答辩问答](docs/defense-qa.md) | 12 个常见答辩问题 |
| [简历项目描述](docs/resume-project-description.md) | 100 字/300 字/技术栈/面试版本 |
| [与 Dify/OpenWebUI 对比](docs/comparison-with-dify-openwebui.md) | 差异化定位分析 |
| [毕业论文大纲](docs/thesis-outline.md) | 9 章论文结构 |

## 架构概览

```text
ai-workflow-workbench/
  backend/                    # Go + Gin + GORM 后端
    cmd/server/main.go
    internal/
      config/ handler/ service/ repository/ model/ dto/
      middleware/ llm/ workflow/ security/ exporter/
    pkg/response pkg/logger pkg/utils
  frontend/                   # Vue 3 + Vite + TypeScript + Element Plus + Vue Flow
    src/api src/components src/views src/router src/types
  mcp-server/                 # MCP Server（Go，stdio JSON-RPC 2.0）
  ide-plugins/
    vscode-workbench-companion/  # VS Code/Cursor 插件（TypeScript）
  tools/
    external-agent-mock/       # 外部 Agent 模拟器（Go CLI，mock/MiMo 模式）
  scripts/                    # Demo 脚本
  docs/                       # 文档和架构图
```

## 快速启动

### 后端

```bash
cd backend
cp .env.example .env
go mod tidy
go run ./cmd/server
# 默认 http://localhost:8080
```

### 前端

```bash
cd frontend
npm install
npm run dev
# 默认 http://localhost:5173
```

### external-agent-mock

```bash
cd tools/external-agent-mock
go build .
# mock 模式（无需模型）
./external-agent-mock run -base-url http://localhost:8080 -workflow-id 1 -token <token>
# MiMo 模式（需要 MIMO_API_KEY）
MIMO_API_KEY=your_key ./external-agent-mock run -provider mimo -base-url http://localhost:8080 -workflow-id 1 -token <token>
```

### VS Code 插件

```bash
cd ide-plugins/vscode-workbench-companion
npm install
npm run compile
# F5 启动 Extension Development Host
# 侧边栏 → AI Workbench → Configure Connection
```

### MCP Server

```bash
cd mcp-server
go build .
# 配置 Claude Desktop 或 Cursor 的 MCP 设置
```

### Docker

```bash
docker compose up --build
# 访问 http://localhost:5173
```

## 核心功能

### 可视化工作流画布
- Vue Flow DAG 可视化，支持节点拖拽、展开折叠
- 节点状态实时追踪（pending → running → completed/failed/skipped）
- SSE 实时推送，Web 画布自动刷新
- 顶部操作栏 + 右侧统一面板 + 命令面板（Ctrl+K）

### 外部 Agent 受控执行
- External Control API（`/api/external/workflows/:id/*`）
- Token 鉴权 + 10 种 Scopes 权限
- External Output Writeback Protocol：统一的 output/artifact/context/contract 回写
- 写入验证：artifact_type 白名单、大小限制、危险命令检测
- 版本快照：每次回写自动保存 NodeOutputVersion / ArtifactVersion

### 上下文记忆与契约锁定
- ProjectContext 外置记忆：技术栈、命名规则、API 契约、数据库结构
- 渐进式上下文披露：Level 0-4 按需提供
- API 契约锁定：防止前后端不一致
- 契约一致性检查：外部回写后自动验证

### 交付中心与质量门禁
- DeliveryCenter：多类型 Artifact 展示（代码/文档/图片/视频/Prompt/测试）
- 外部来源标记：generated_by、executor_type、external_trace_id
- 版本历史与回滚：每次回写保存快照，支持任意恢复
- Quality Gate：7 项自动检查 + 强制通过

### 外部工具集成
- external-agent-mock：mock 模式 + MiMo 模式
- MCP Server：6 个工具 + 3 个资源（stdio JSON-RPC 2.0）
- VS Code/Cursor 插件：侧边栏 Companion，回写选中文本/文件

### 控制模式

| 模式 | 说明 |
|------|------|
| `web_internal` | Web UI 使用内置总控 Agent |
| `web_external_controlled` | 外部工具通过 API 控制工作流 |
| `ide_controlled` | IDE 插件作为外部总控或执行器 |
| `mcp_controlled` | MCP Client 通过 MCP 协议控制 |
| `api_controlled` | 外部 Agent API 控制 |
| `manual` | 用户手动推进 |

## 模型马桶塞边界

**模型马桶塞 (Model Plunger) 只负责模型连通性测试。**

它不负责：正式模型调用、总控 Agent、节点执行、模型路由、模型选择、工作流执行、代码/图片/视频生成、交付中心、自优化。

主项目通过自己的 LLM Client 或外部 Agent 执行节点。Model Plunger 仅用于配置模型时测试连通性。

## 演示模式

系统内置 5 个工作流模板，可在不连接任何模型的情况下体验全部功能：

| 模板 | 类别 | 说明 |
|------|------|------|
| 🎬 AI 视频生成 | 创意内容 | 从选题到分镜、配音文案完整流程 |
| 🎨 AI 图片生成 | 创意内容 | 风格定义到提示词工程 |
| 💻 Vibe Coding 项目开发 | 软件开发 | 需求分析到代码生成、测试部署 |
| 🧪 接口测试用例生成 | 质量保障 | API 文档解析到测试报告 |
| 🎓 毕业设计辅助 | 学术研究 | 开题报告到论文撰写全流程 |

使用方式：模板库 → 离线演示模式 → 导入模板 → 系统自动填充演示数据。

## 技术栈

- **后端**：Go 1.22 + Gin + GORM + SQLite/MySQL/PostgreSQL
- **前端**：Vue 3 + Vite + TypeScript + Element Plus（按需引入）+ Vue Flow
- **MCP Server**：Go（独立服务，stdio JSON-RPC 2.0）
- **VS Code 插件**：TypeScript（VS Code Extension API）
- **外部工具**：Go CLI（external-agent-mock，mock/MiMo 模式）

## 验证状态

- `backend go test ./...` — ✅ 全部通过
- `tools/external-agent-mock go test ./...` — ✅ 24 个测试通过
- `mcp-server go test ./...` — ✅ 18 个测试通过
- `frontend npm run build` — ✅ 零 TypeScript 错误
- VS Code 插件编译 — ✅ TypeScript 编译通过

## 相关文档

- [架构图](docs/diagrams/architecture.mmd)
- [外部控制 API 设计](docs/architecture.md)
- [外部控制 E2E](docs/external-control-e2e.md)
- [MCP Server 设计](docs/mcp-design.md)
- [IDE 插件设计](docs/ide-plugin-design.md)
- [Demo 演示脚本](docs/demo-script.md)
- [技术亮点](docs/technical-highlights.md)
- [答辩问答](docs/defense-qa.md)
- [简历项目描述](docs/resume-project-description.md)
