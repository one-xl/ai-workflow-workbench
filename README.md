# AI Workflow Workbench / AI 工作流积木台

> 部署说明已按当前仓库真实文件整理，详见下方“本地开发启动与部署说明”。

## 本地开发启动与部署说明

本节按当前仓库真实文件整理，避免把尚未完成的部署方式写成已完成能力。

### 已识别模块

| 模块 | 目录 / 文件 | 当前状态 |
|------|-------------|----------|
| 后端模块 | `backend/`, `backend/go.mod`, `backend/cmd/server/main.go` | Go + Gin + GORM，入口为 `go run ./cmd/server` |
| 前端模块 | `frontend/`, `frontend/package.json`, `frontend/vite.config.ts` | Vue 3 + Vite，开发命令为 `npm run dev` |
| MCP Server | `mcp-server/`, `mcp-server/go.mod` | Go stdio MCP Server，可 `go build .` |
| external-agent-mock | `tools/external-agent-mock/`, `tools/external-agent-mock/go.mod` | Go CLI，可 `go build .` |
| VS Code / Cursor 插件 | `ide-plugins/vscode-workbench-companion/package.json` | TypeScript VS Code Extension，可 `npm run compile` |
| Docker | `docker-compose.yml`, `backend/Dockerfile`, `frontend/Dockerfile` | 已有 Docker 雏形，见下方“Docker 部署状态” |
| Nginx | `frontend/nginx.conf` | 仅用于前端 Docker 镜像内的静态站点和反向代理 |
| PM2 / systemd | 未发现 | 暂未提供，属于待完善部署方式 |
| 环境变量示例 | `backend/.env.example`, `model-plunger/.env.example` | 后端和 Model Plunger 有示例；前端未发现 `.env.example` |

### 环境要求

- Go：后端 `backend/go.mod` 标记为 `go 1.25.0`，建议使用 Go 1.25 或更新版本；`mcp-server` 和 `external-agent-mock` 的 `go.mod` 标记为 Go 1.22。
- Node.js：前端 Dockerfile 使用 `node:20-alpine`，VS Code 插件依赖 `@types/node ^20.11.0`，建议 Node.js 20 LTS。
- npm：当前仓库使用 `package.json` / `package-lock.json`，未发现 pnpm/yarn 配置。
- 数据库：默认 SQLite，后端通过 GORM 也预留 MySQL/PostgreSQL 驱动。默认数据文件为 `workbench.db`。
- Git：用于获取仓库和版本管理。
- VS Code / Cursor：可选，仅在调试或使用 `ide-plugins/vscode-workbench-companion` 时需要。
- Docker：可选；当前 Docker 配置仍需按下方说明检查后使用。

### 一键启动（Windows / PowerShell）

仓库根目录提供了一键启停脚本：

```powershell
.\start-all.ps1
```

默认会尝试启动：

- Model Plunger API：`http://localhost:8090`
- Workbench 后端：`http://localhost:8080`
- Workbench 前端：`http://localhost:5173`

常用命令：

```powershell
.\start-all.ps1 -Restart
.\start-all.ps1 -SkipModelPlunger
.\start-all.ps1 -Visible
.\stop-all.ps1
```

日志和 PID 文件会写入 `.run/`。如果在受限沙箱或安全软件环境下启动前端时出现 `esbuild spawn EPERM`，请在本机正常 PowerShell 中重试。

### 手动启动后端

后端入口来自 `backend/cmd/server/main.go`，默认端口来自 `APP_PORT`，默认是 `8080`。

```bash
cd backend
go mod download
go run ./cmd/server
```

健康检查：

```bash
curl http://localhost:8080/health
```

后端可用环境变量见 `backend/.env.example` 和 `backend/internal/config/config.go`：

| 变量 | 默认值 | 说明 |
|------|--------|------|
| `APP_PORT` | `8080` | 后端监听端口 |
| `APP_ENV` | `development` | 运行环境标记 |
| `DB_DRIVER` | `sqlite` | `sqlite` / `mysql` / `postgres` |
| `DB_DSN` | `workbench.db` | 数据库连接字符串或 SQLite 文件路径 |
| `AES_SECRET` | `change-me-to-a-32-byte-secret-key` | 加密密钥，生产环境必须修改 |
| `JWT_SECRET` | `jwt-secret-key-123` | JWT 密钥，生产环境必须修改 |
| `LLM_TIMEOUT_SECONDS` | `90` | LLM 调用超时 |
| `MODEL_PLUNGER_MODE` | `disabled` | Model Plunger 集成模式 |
| `MODEL_PLUNGER_BASE_URL` | `http://localhost:8090` | Model Plunger API 地址 |
| `MODEL_PLUNGER_API_KEY` | 空 | Model Plunger API Key |
| `MODEL_PLUNGER_TIMEOUT_SECONDS` | `60` | Model Plunger 请求超时 |

生产环境至少应设置新的 `AES_SECRET` 和 `JWT_SECRET`，并把 SQLite 文件或外部数据库持久化。

### 手动启动前端

前端脚本来自 `frontend/package.json`：

```bash
cd frontend
npm install
npm run dev
```

默认访问：

```text
http://localhost:5173
```

开发模式下，`frontend/vite.config.ts` 将以下路径代理到后端 `http://127.0.0.1:8080`：

- `/api`
- `/auth`
- `/health`

构建生产静态文件：

```bash
cd frontend
npm run build
```

本地预览构建结果：

```bash
npm run preview
```

### MCP Server

MCP Server 是协议桥，不是总控 Agent。构建命令：

```bash
cd mcp-server
go build -o mcp-server .
```

运行时环境变量来自 `mcp-server/README.md`：

| 变量 | 默认值 | 说明 |
|------|--------|------|
| `WORKBENCH_BASE_URL` | `http://localhost:8080` | Workbench 后端地址 |
| `WORKBENCH_EXTERNAL_TOKEN` | 无，必填 | Web UI 生成的一次性外部控制 token |
| `WORKBENCH_TIMEOUT_SECONDS` | `30` | HTTP 超时 |
| `MCP_VERBOSE` | `false` | 是否输出详细 stderr 日志 |

示例：

```bash
export WORKBENCH_BASE_URL=http://localhost:8080
export WORKBENCH_EXTERNAL_TOKEN=your_external_control_token
./mcp-server
```

### external-agent-mock

`tools/external-agent-mock` 用于模拟外部 Codex / Cursor / Gemini / MiMo 等工具调用 Workbench External Control API。

```bash
cd tools/external-agent-mock
go build .
```

常用环境变量 / 参数：

| 变量 | 默认值 | 说明 |
|------|--------|------|
| `WORKBENCH_BASE_URL` | `http://localhost:8080` | Workbench 后端地址 |
| `WORKBENCH_WORKFLOW_ID` | 无，必填 | 工作流 ID |
| `WORKBENCH_EXTERNAL_TOKEN` | 无，必填 | 外部控制 token |
| `WORKBENCH_NODE_ID` | `0` | 节点 ID，`0` 表示自动选择 |
| `WORKBENCH_TRACE_ID` | 自动生成 | 外部 trace id |

示例：

```bash
external-agent-mock run \
  -base-url http://localhost:8080 \
  -workflow-id 1 \
  -token your_external_control_token
```

MiMo 模式是可选能力，需要额外配置 `MIMO_API_KEY`，不要把它视为默认部署依赖。

### VS Code / Cursor 插件

插件目录：

```text
ide-plugins/vscode-workbench-companion/
```

编译：

```bash
cd ide-plugins/vscode-workbench-companion
npm install
npm run compile
```

插件配置项来自 `package.json`：

- `aiWorkflowWorkbench.baseUrl`，默认 `http://localhost:8080`
- `aiWorkflowWorkbench.workflowId`
- `aiWorkflowWorkbench.externalToken`
- `aiWorkflowWorkbench.autoRefreshIntervalSeconds`，默认 `10`

当前插件是 Companion / 观察与回写入口。部分新命令在 `PROJECT_STATUS.md` 中标记为 placeholder 或待完善时，应以状态文档为准。

### Docker 部署状态

仓库存在：

- `docker-compose.yml`
- `backend/Dockerfile`
- `frontend/Dockerfile`
- `frontend/nginx.conf`

但当前 Docker 部署应视为“可选 / 待完善”，原因：

1. `backend/go.mod` 标记 `go 1.25.0`，而 `backend/Dockerfile` 使用 `golang:1.22-alpine`，正式使用前需要统一 Go 版本。
2. `docker-compose.yml` 的 `model-plunger-backend.build.context` 指向 `../../model-plunger`，这依赖当前机器的相邻目录结构，不是完全自包含部署。
3. `frontend/nginx.conf` 已代理 `/api/` 和 `/health`，但前端登录接口使用 `/auth`，如用 Docker 前端镜像部署，需要确认并补充 `/auth` 反向代理。

因此不建议把下面命令当作已验证的生产部署：

```bash
docker compose up --build
```

可作为后续完善方向：

- 将 `backend/Dockerfile` 的 Go 镜像版本与 `backend/go.mod` 对齐；
- 将 `model-plunger` build context 改为仓库内明确路径或改为外部可配置服务；
- 在 `frontend/nginx.conf` 中补齐 `/auth` 代理；
- 增加生产环境 `.env` 示例；
- 增加 CI 中的 Docker build 验证。

### 生产部署建议（当前未提供脚本）

当前仓库未发现 systemd、PM2、独立 Nginx 站点配置或 CI/CD 部署脚本。若手动部署，可按以下方式拆分，但这些属于部署建议，不代表仓库已经提供完整自动化：

1. 后端：`go build -o workbench-server ./cmd/server` 后以 systemd、Supervisor 或容器运行。
2. 前端：`npm run build` 后用 Nginx 托管 `frontend/dist`，并反向代理 `/api`、`/auth`、`/health` 到后端。
3. 数据：SQLite 文件需挂载持久化目录；如果改用 MySQL/PostgreSQL，设置 `DB_DRIVER` 和 `DB_DSN`。
4. 安全：生产环境必须替换 `AES_SECRET`、`JWT_SECRET`、`MODEL_PLUNGER_API_KEY` 等默认值。
5. 外部入口：MCP Server、external-agent-mock、VS Code/Cursor 插件都依赖 Web UI 生成的 external control token。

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
