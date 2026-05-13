# AI Workflow Workbench / AI 工作流积木台

一个面向毕业设计展示的 AI 工作流拆解、可视化模块编排、多模型接入、执行日志和结果沉淀平台。后端使用 Go + Gin + GORM + SQLite，前端使用 Vue 3 + Vite + TypeScript + Element Plus + Vue Flow。

## MVP 已实现

- 模型平台配置：OpenAI-compatible、DeepSeek、通义千问、Kimi、硅基流动、Ollama、自定义服务均可按 Base URL 接入。
- API Key AES 加密存储，返回前端和配置片段时不暴露明文。
- 模型连通性测试。
- 用户输入复杂需求后调用大模型自动拆解工作流。
- AI 返回 JSON 校验，失败时保存执行日志并返回友好错误。
- 工作流、节点、连线、日志、Prompt 模板持久化到 SQLite。
- Vue Flow 可视化画布，支持拖拽保存位置、点击节点查看详情、父子节点展开折叠。
- 单节点执行、工作流按依赖顺序执行、节点二次拆分、跳过节点和取消运行。
- 节点详情可选择 Prompt 模板，并一键填入当前节点 prompt。
- 执行日志查看，日志中请求和响应会脱敏。
- Markdown / JSON 导出。
- **多用户系统**：JWT 鉴权 + Bcrypt 密码哈希 + 用户数据物理隔离。
- **多数据库支持**：SQLite / MySQL / PostgreSQL 通过环境变量切换。
- **工作流模板库**：内置 5 个场景模板，支持一键导入和离线演示模式。
- **依赖上下文引用机制**：执行节点时自动溯源并注入前置节点的输出作为背景，支持智能长度截断（单节点 3k 字，总计 12k 字），确保 AI 推理的连贯性。
- **总控智能体 (Orchestrator)**：新增 Orchestrator Agent 机制，负责全局规划与节点执行前的契约审查。
- **结构化上下文记忆 (Context Memory)**：保存项目级事实，支持「渐进式披露」模式，按需提供 Level 0-4 不同深度的上下文，解决 Token 浪费和无关信息干扰。
- **API 契约锁定 (Contract Lock)**：支持锁定接口、数据库和前端协议，强制一致性，防止“前后端对不上”。

## 工作流模板与离线演示

系统内置 5 个工作流模板，可在不连接任何模型的情况下体验全部功能：

| 模板 | 类别 | 说明 |
|------|------|------|
| 🎬 AI 视频生成 | 创意内容 | 从选题到分镜、配音文案完整流程 |
| 🎨 AI 图片生成 | 创意内容 | 风格定义到提示词工程 |
| 💻 Vibe Coding 项目开发 | 软件开发 | 需求分析到代码生成、测试部署 |
| 🧪 接口测试用例生成 | 质量保障 | API 文档解析到测试报告 |
| 🎓 毕业设计辅助 | 学术研究 | 开题报告到论文撰写全流程 |

### 如何使用模板演示

1. 启动项目后注册/登录；
2. 点击侧边栏「📋 模板库」；
3. 打开右上角「离线演示模式」开关；
4. 点击任意模板的「演示导入」按钮；
5. 系统将自动创建工作流并填充演示结果，您可以在画布中查看节点详情和执行产出。

> 离线演示模式下，节点的 Output 将使用预设的演示数据填充，无需连接大模型即可展示系统的完整能力。

## 目录结构

```text
ai-workflow-workbench/
  backend/
    cmd/server/main.go
    internal/
      config/ handler/ service/ repository/ model/ dto/
      middleware/ llm/ workflow/ security/ exporter/
    pkg/response pkg/logger pkg/utils
    migrations/
    Dockerfile
  frontend/
    src/api src/components src/views src/router src/stores src/types src/utils
    Dockerfile
  docker-compose.yml
  README.md
```

## 本地启动

后端：

```bash
cd backend
cp .env.example .env
go mod tidy
go run ./cmd/server
```

前端：

```bash
cd frontend
npm install
npm run dev
```

访问：

- 前端：http://localhost:5173
- 后端健康检查：http://localhost:8080/health

## Docker 启动

```bash
docker compose up --build
```

访问：http://localhost:5173

## 模型平台示例

在「模型配置」中新增：

```text
名称：DeepSeek
平台类型：deepseek
Base URL：https://api.deepseek.com
Endpoint：/v1/chat/completions
默认模型：deepseek-chat
API Key：你的密钥
```

Ollama 示例：

```text
名称：Ollama
平台类型：ollama
Base URL：http://localhost:11434
Endpoint：/v1/chat/completions
默认模型：qwen2.5:7b
API Key：可留空
```

## 核心接口

Workflow:

- `POST /api/workflows/analyze`
- `GET /api/workflows`
- `GET /api/workflows/:id`
- `DELETE /api/workflows/:id`
- `POST /api/workflows/:id/run`
- `POST /api/workflows/:id/cancel`
- `GET /api/workflows/:id/progress`
- `GET /api/workflows/:id/events`
- `GET /api/workflows/:id/export?format=markdown`

Node:

- `GET /api/workflows/:id/nodes`
- `GET /api/workflows/:id/nodes/:node_id`
- `PUT /api/workflows/:id/nodes/:node_id`
- `PUT /api/workflows/:id/nodes/:node_id/position`
- `POST /api/workflows/:id/nodes/:node_id/decompose`
- `POST /api/workflows/:id/nodes/:node_id/run`
- `POST /api/workflows/:id/nodes/:node_id/skip`

ModelProvider:

- `GET /api/model-providers`
- `POST /api/model-providers`
- `PUT /api/model-providers/:id`
- `DELETE /api/model-providers/:id`
- `POST /api/model-providers/:id/test`
- `POST /api/model-providers/:id/generate-config`

PromptTemplate:

- `GET /api/prompt-templates`
- `POST /api/prompt-templates`
- `PUT /api/prompt-templates/:id`
- `DELETE /api/prompt-templates/:id`

ExecutionLog:

- `GET /api/execution-logs`
- `GET /api/workflows/:id/execution-logs`

Token:

- `POST /token/estimate`
- `POST /api/token/estimate`

示例：

```json
{
  "model": "gpt-4o-mini",
  "task_type": "workflow_analyze",
  "messages": [
    {"role": "system", "content": "你是 AI 工作流架构师。"},
    {"role": "user", "content": "帮我生成一个毕业设计项目工作流。"}
  ]
}
```

返回字段：

- `input_tokens`：输入消息 token 估算；
- `output_token_range`：按任务类型估算的输出 token 区间；
- `total_token_range`：输入 + 输出区间；
- `estimated_cost`：按内置模型价格表粗略估算的美元成本，未知模型返回 `null`。

## 数据库设计

GORM AutoMigrate 会创建以下表：

- `users`
- `model_providers`
- `workflows`
- `workflow_nodes`
- `workflow_edges`
- `execution_logs`
- `prompt_templates`

第一版使用本地单用户模式，默认用户为 `local`，所有核心表均预留 `user_id` 或工作流关联字段，后续可以扩展登录和权限。

## 未来扩展方向

- 更完整的模型配置预设和连通性错误诊断。
- 更多导出格式，例如项目计划、视频方案、代码任务清单和测试用例。
- 执行日志筛选、折叠显示和 JSON 格式化。
- 前端接入 Token 预估，执行前展示 token 区间和成本提示。
- Prompt 模板版本树和回滚。
- 多用户登录、角色权限、共享工作流。
- 节点输出版本管理和人工审批节点。
- 支持图片、视频、代码仓库等多类型 Artifact。
- 支持 MySQL/PostgreSQL，只需替换 GORM driver 和 DSN。
- 增加队列系统，让长任务后台执行。
