# AI Workflow Workbench 项目状态记录

更新时间：2026-05-13

项目名称：AI Workflow Workbench  
中文名：AI 工作流积木台  
项目路径：`C:\Users\a1028\Desktop\vibecoding\aiALL-work-flow\ai-workflow-workbench`

## 一、项目定位

本项目不是普通聊天机器人，而是一个面向复杂 AI 任务的「AI 工作流拆解 + 可视化模块编排 + 多模型接入 + 任务进度管理 + 结果沉淀」平台。

用户输入一个较大的 AI 任务需求后，系统调用大语言模型，将任务拆解为多个可执行工作单元。每个工作单元在前端画布中显示为可拖拽模块，并支持继续拆分、单独执行、按依赖顺序执行和结果导出。

## 二、当前技术栈

后端：

- Go
- Gin
- GORM
- SQLite，当前使用纯 Go SQLite 驱动，避免 Windows CGO 编译问题
- RESTful API
- OpenAI-compatible API 调用封装

前端：

- Vue 3
- Vite
- TypeScript
- Element Plus
- Vue Flow
- Axios

部署：

- 后端 Dockerfile
- 前端 Dockerfile
- docker-compose.yml

## 三、已完成部分

### 1. 项目目录结构

已生成标准前后端分离目录：

```text
ai-workflow-workbench/
  backend/
    cmd/server/main.go
    internal/
      config/
      handler/
      service/
      repository/
      model/
      dto/
      middleware/
      llm/
      workflow/
      security/
      exporter/
    pkg/
      response/
      logger/
      utils/
    migrations/
  frontend/
    src/
      api/
      components/
      views/
      router/
      stores/
      types/
      utils/
  docker-compose.yml
  README.md
```

### 2. 数据库模型

已完成以下实体模型：

- User
- ModelProvider
- Workflow
- WorkflowNode
- WorkflowEdge
- ExecutionLog
- PromptTemplate

说明：

- 当前为本地单用户模式；
- 数据库表结构已预留 `user_id`；
- GORM AutoMigrate 启动时自动建表；
- API Key 字段不会直接返回前端。

### 3. 模型平台配置

已完成：

- 新增模型平台；
- 编辑模型平台；
- 删除模型平台；
- 查询模型平台列表；
- 测试模型连通性；
- 生成工具配置片段；
- 支持自定义 OpenAI-compatible API；
- API Key 使用 AES 加密保存；
- 配置片段不会返回真实 API Key。

已实现接口：

- `GET /api/model-providers`
- `POST /api/model-providers`
- `PUT /api/model-providers/:id`
- `DELETE /api/model-providers/:id`
- `POST /api/model-providers/:id/test`
- `POST /api/model-providers/:id/generate-config`

### 4. LLMClient

已完成 OpenAI-compatible API 客户端封装：

- 支持 `base_url`;
- 支持 `endpoint_path`;
- 支持 `Authorization: Bearer`;
- 支持超时控制；
- 支持 token usage 读取；
- 支持错误捕获；
- 支持连通性测试；
- 请求和响应会写入 ExecutionLog；
- 日志中会进行敏感信息脱敏。

### 5. 需求输入与 AI 自动拆解

已完成：

- 用户输入复杂需求；
- 选择模型平台；
- 调用大模型生成工作流拆解 JSON；
- 校验 AI 返回 JSON；
- 保存 workflow、nodes、edges；
- AI JSON 解析失败时返回友好错误；
- 失败日志写入 ExecutionLog。

已实现接口：

- `POST /api/workflows/analyze`

### 6. 工作流管理

已完成：

- 查询工作流列表；
- 查询工作流详情；
- 删除工作流；
- 查询进度；
- 导出工作流结果。

已实现接口：

- `GET /api/workflows`
- `GET /api/workflows/:id`
- `DELETE /api/workflows/:id`
- `GET /api/workflows/:id/progress`
- `GET /api/workflows/:id/export?format=markdown`
- `GET /api/workflows/:id/export?format=json`

### 7. 工作流节点管理

已完成：

- 查询节点列表；
- 查询节点详情；
- 编辑节点内容；
- 保存节点画布位置；
- 单节点执行；
- 节点继续拆分。

已实现接口：

- `GET /api/workflows/:id/nodes`
- `GET /api/workflows/:id/nodes/:node_id`
- `PUT /api/workflows/:id/nodes/:node_id`
- `PUT /api/workflows/:id/nodes/:node_id/position`
- `POST /api/workflows/:id/nodes/:node_id/run`
- `POST /api/workflows/:id/nodes/:node_id/decompose`

### 8. 工作流执行

已完成基础版本：

- 根据 WorkflowEdge 进行拓扑排序；
- 按依赖顺序执行节点；
- 节点失败时工作流标记为 failed；
- 节点完成后刷新进度；
- 所有执行过程写入 ExecutionLog。

已实现接口：

- `POST /api/workflows/:id/run`

### 9. Prompt 模板管理

已完成：

- 内置需求拆解 Prompt；
- 内置节点二次拆解 Prompt；
- 内置单节点执行 Prompt；
- 内置代码生成、视频脚本、图片提示词、测试用例、审查总结等 Prompt；
- 支持新增、编辑、删除、查询 Prompt 模板。

已实现接口：

- `GET /api/prompt-templates`
- `POST /api/prompt-templates`
- `PUT /api/prompt-templates/:id`
- `DELETE /api/prompt-templates/:id`

### 10. 执行日志

已完成：

- 记录需求拆解日志；
- 记录节点执行日志；
- 记录模型调用失败日志；
- 记录请求体；
- 记录响应体；
- 记录耗时；
- 记录 token usage；
- 记录错误信息；
- API Key 脱敏。

已实现接口：

- `GET /api/execution-logs`
- `GET /api/workflows/:id/execution-logs`

### 11. 前端页面

已完成页面：

- 首页 / 工作流列表；
- 新建工作流页面；
- 工作流画布页面；
- 节点详情抽屉；
- 模型配置页面；
- 执行日志页面；
- Prompt 模板页面。

### 12. 可视化画布

已完成：

- 使用 Vue Flow 展示节点；
- 节点显示标题、描述、状态、层级；
- 节点颜色根据状态变化；
- 节点可拖拽；
- 拖拽后保存节点位置；
- 点击节点打开详情抽屉；
- 支持运行单节点；
- 支持继续拆分节点；
- 支持运行整个工作流；
- 支持导出 Markdown。

### 13. 部署文件

已完成：

- `backend/Dockerfile`
- `frontend/Dockerfile`
- `frontend/nginx.conf`
- `docker-compose.yml`
- `.gitignore`
- `README.md`

### 14. 构建验证

已验证：

- 后端 `go build ./cmd/server` 成功；
- 前端 `npm run build` 成功；
- 后端健康检查 `http://localhost:8080/health` 正常；
- 前端 `http://localhost:5173` 正常返回页面。

### 15. 安全基线优化

已根据 `docs/ai_workflow_workbench_security_risks.md` 完成第一轮安全加固：

- 日志统一脱敏：Authorization、API Key、Token、Secret、Password、常见模型 API Key 会被替换为 `***`；
- 日志长度限制：请求、响应、错误信息写入 ExecutionLog 前会截断，降低日志表膨胀风险；
- API Key 解密增加长度校验，避免异常密文导致 panic；
- 模型平台 Base URL 增加基础校验，只允许 http/https，禁止 URL 内嵌用户名密码，禁止云 metadata 地址；
- 用户需求增加 Prompt 注入风险扫描，发现读取系统 Prompt、API Key、环境变量、危险删除等高风险指令时拒绝提交；
- AI 拆解结果增加节点数量、层级、重复 temp_id、edge 引用、自依赖、estimated_tokens 校验；
- 工作流保存前增加 DAG 校验，发现循环依赖会拒绝保存；
- 单个工作流最多 100 个节点；
- 单次节点二次拆分最多 20 个子节点；
- 节点最大拆分层级为 3；
- `max_once_solvable=true` 的节点禁止继续拆分；
- 节点执行前检查依赖节点状态，依赖未完成时拒绝执行；
- 工作流执行使用严格拓扑排序，发现循环依赖会终止；
- 模型输出中如检测到危险命令，会在节点 output 顶部添加安全提示；
- Markdown / JSON 导出前统一脱敏，避免导出文件泄露密钥。

### 16. Token 预估接口

已完成：

- 新增 `POST /token/estimate`；
- 同时兼容 `POST /api/token/estimate`；
- 使用 `github.com/pkoukk/tiktoken-go` 估算输入消息 token；
- 支持 `model`、`messages`、`task_type` 输入；
- 输出 `input_tokens`、`output_token_range`、`total_token_range`、`estimated_cost`；
- 根据任务类型估算输出 token 区间；
- 内置少量常见模型价格表，未知模型仍返回 token 区间，但 `estimated_cost` 为 `null`；
- 已修正主工作流拆解和节点二次拆分各自使用正确的 JSON 校验函数。

### 17. SSE 实时进度推送

已完成：

- 新增内存事件 Hub：`backend/internal/realtime/hub.go`；
- 新增 SSE 接口：`GET /api/workflows/:id/events`；
- 接口首次连接会推送 `snapshot` 事件；
- 工作流状态变化时推送 `workflow` 事件；
- 节点进入 running / completed / failed 时推送 `node` 事件；
- 工作流 completed / failed 时推送 `final` 事件；
- `GET /api/workflows/:id/progress` 保留为 fallback，并复用统一快照结构；
- 前端 `WorkflowCanvas.vue` 已使用 `EventSource` 订阅事件；
- 画布右上角显示 `实时同步 / 轮询备用` 状态；
- 运行单节点和运行整个工作流时，节点状态可通过 SSE 自动刷新；
- 顺手修复了画布页面部分乱码文案。

### 18. 画布节点展开 / 折叠

已完成：

- 一级节点默认显示；
- 有子节点的父节点显示 `+ / -` 展开折叠按钮；
- 展开父节点后显示直接子节点；
- 多层父子节点会按祖先展开状态递归显示；
- 折叠父节点后隐藏其所有后代节点；
- 与隐藏节点相关的连线会同步隐藏；
- 提供「全部展开」和「折叠子节点」两个快捷操作；
- 展开状态保存在前端本地状态，不修改后端表结构；
- 拖拽保存位置、点击节点打开详情、SSE 实时刷新仍保持可用；
- `frontend/src/views/WorkflowCanvas.vue` 页面文案已恢复为正常中文。

### 19. 工作流执行增强

已完成：

- 新增 `POST /api/workflows/:id/cancel`，支持取消正在运行的工作流；
- 新增 `POST /api/workflows/:id/nodes/:node_id/skip`，支持手动跳过节点；
- 工作流运行时会注册内存级 cancel function；
- 取消运行会通过 context 尽量中断正在进行的大模型请求；
- 取消后工作流状态会进入 `canceling` / `canceled`；
- 如果节点执行被取消，节点状态会标记为 `canceled`；
- 工作流继续执行时仍会跳过 `completed` 和 `skipped` 节点，支持从失败节点继续；
- 依赖节点未完成时，后续节点保持未执行，工作流标记为 failed；
- 跳过节点会写入 ExecutionLog，并重新计算进度；
- 前端画布新增「取消运行」按钮；
- 节点详情抽屉新增「跳过节点」按钮；
- failed / canceled 节点的运行按钮显示为「重新运行」；
- 前端新增 `skipped`、`canceled`、`canceling` 状态样式。

### 20. Prompt 模板与节点执行联动

已完成：

- 节点详情抽屉新增 `Prompt 模板` 选择器；
- 前端进入画布时会加载 `GET /api/prompt-templates`；
- 根据节点 `node_type` 自动把相关模板排在前面；
- 支持一键把模板内容填入当前节点 `prompt`；
- 用户保存节点后，后续单节点执行会使用最终保存的 prompt 内容；
- 第一版不新增数据库字段，不强制记录模板 ID，保持表结构轻量；
- 修正 Vite 开发代理为 `127.0.0.1:8080`，减少 Windows 下 `localhost` 解析差异导致的代理 500；
- 已执行 `npm run build`，前端构建通过。

### 21. 模型配置增强

已完成：

- 新增常见模型平台预设：OpenAI、DeepSeek、通义千问、Kimi、硅基流动、Ollama；
- 支持选择预设后自动填充 Base URL、Endpoint、默认模型；
- 增强连通性测试错误提示，使用对话框展示详细错误；
- 支持生成 Cursor (Custom Model)、Continue (config.json)、Open WebUI 三种工具的配置片段；
- 配置片段中 API Key 保持脱敏状态。

### 22. 导出能力增强

已完成：

- 扩展了导出格式，除了标准 Markdown 和 JSON 外，新增了 5 种场景化导出：
  - **项目开发计划 (Development Plan)**：侧重任务阶段和执行状态；
  - **视频制作方案 (Video Plan)**：侧重脚本和素材规划；
  - **代码任务清单 (Code Tasks)**：侧重 TODO List 和实现细节；
  - **测试用例表格 (Test Cases)**：以表格形式展示测试点；
  - **毕业论文大纲 (Thesis Outline)**：按章节结构组织内容。
- 前端画布新增“导出结果”下拉菜单，支持一键切换格式。

### 23. 执行日志增强

已完成：

- 新增状态筛选（成功、失败、取消、跳过）和工作流 ID 筛选；
- 表格新增“工作流/节点”合并显示，逻辑更清晰；
- 详情抽屉使用 `el-collapse` 折叠显示请求/响应 Payload；
- 自动尝试对 Payload 进行 JSON 格式化，提升可读性；
- 显式展示 Token 消耗和执行耗时；
- 失败日志中的错误信息高亮显示。

### 24. Token 预估前端接入

已完成：

- API 客户端新增 `estimateToken` 方法；
- **新建工作流页**：输入需求或更改模型时，实时展示预计输入 Token、总消耗区间及预估成本（需匹配价格表）；
- **节点详情抽屉**：编辑 Prompt 或 Input 时，实时更新该节点的 Token 消耗预估；
- 引入 `debounce` 优化，避免输入时频繁触发 API 调用。

### 25. 后端基础测试

已完成：

- 新增 `backend/internal/workflow/topology_test.go`：测试拓扑排序和循环依赖检测；
- 新增 `backend/internal/security/crypto_test.go`：测试 API Key 的加密与解密逻辑；
- 新增 `backend/pkg/utils/json_test.go`：测试 AI 返回内容的 JSON Fence 清理逻辑；
- 所有测试均通过 `go test ./...` 验证。

### 26. 空状态与错误提示优化

已完成：

- **工作流列表**：无数据时显示引导页及“立即新建”按钮；
- **新建工作流**：未配置模型平台时显示全局告警，并提供跳转配置链接；
- **画布界面**：无节点时显示空状态引导，避免空白画布误导用户；
- **错误诊断升级**：拆解任务失败时，使用对话框展示详细错误，支持显示原始响应，提升调试效率。

### 27. Artifact 成果沉淀系统

已完成：

- **后端架构**：新增 `Artifact` 模型，支持存储代码、脚本、文档、测试用例等多种生成产物；
- **自动沉淀**：节点执行完成后，系统根据节点类型（如代码生成、视频脚本）自动提取 Output 并存入资产库；
- **管理界面**：新增“成果资产”页面，支持按工作流筛选、在线查看详情及文件下载；
- **路由扩展**：后端新增资产列表、详情、删除及文件下载流（Stream）接口。

## 三、已完成部分（续）

### 28. 多用户登录与鉴权系统

已完成：

- **安全加固**：引入 JWT 鉴权与 Bcrypt 密码哈希，确保用户信息安全；
- **数据隔离**：重构后端 Service 与 Handler，所有资源（工作流、模型配置、日志、资产）均基于 `user_id` 进行物理隔离；
- **前端集成**：新增登录/注册页面，接入请求拦截器自动处理 Token，完善了侧边栏用户信息展示与退出逻辑。

### 29. 数据库兼容性扩展

已完成：

- **多驱动支持**：后端 Open 接口已兼容 SQLite、MySQL 和 PostgreSQL；
- **动态配置**：支持通过 `DB_DRIVER` 和 `DB_DSN` 环境变量灵活切换底层数据库，无需修改代码。

### 30. 工作流模板与演示案例系统

已完成：

- **模板数据模型**：新增 `WorkflowTemplate`、`TemplateNode`、`TemplateEdge` 三张表，支持完整的模板蓝图定义；
- **内置 5 个模板**：AI 视频生成 🎬、AI 图片生成 🎨、Vibe Coding 项目开发 💻、接口测试用例生成 🧪、毕业设计辅助 🎓；
- **一键导入**：用户可将模板一键导入为正式工作流，自动创建节点和依赖关系；
- **离线演示模式**：开启后导入模板将直接填充演示结果并标记为“已完成”，无需模型连接即可展示系统全流程；
- **真实引擎优先**：移除了模拟执行逻辑，所有后续运行操作均通过真实 LLM API 执行，确保生产可用性；
- **模板预览**：前端支持模板库浏览、节点预览和详情抽屉；
- **公开接口**：模板列表和详情接口无需登录即可访问，方便展示；
- **用户自定义模板**：新增“保存为模板”功能，用户可将自己的工作流存入私有模板库，并支持删除管理。

### 31. 管理员控制台 (Admin Dashboard)

已完成：

- **系统数据统计**：新增 `SystemStats` DTO 和后端 Handler，支持统计总用户数、总工作流、总节点、Token 总消耗及系统成功率；
- **可视化面板**：前端新增“控制台”页面，使用卡片、图标和进度条直观展示系统核心运行数据；
- **实时刷新**：支持手动刷新数据，并实时展示当前正在运行中的工作流数量；
- **导航集成**：侧边栏新增“📊 控制台”入口，方便快速查看系统全局状态。

### 32. 依赖上下文引用机制 (Dependency Context)

已完成：

- **自动依赖溯源**：节点执行前自动检索所有前置节点的输出；
- **智能上下文构建**：按依赖顺序自动组合前置结果，支持 **上下文截断与压缩**（单节点 3000 字，总计 12000 字上限），避免 Token 溢出；
- **执行拦截**：强制依赖一致性，前置节点未完成时禁止运行当前节点；
- **可视化引用展示**：节点详情页新增“引用上下文”板块，动态展示当前执行所参考的节点列表；
- **全流程日志溯源**：在执行日志（ExecutionLog）中完整保存所引用的上下文快照，方便回溯 AI 的推理背景。

## 四、待完成部分

目前主要功能已全部交付。后续可根据实际运营需求，考虑以下方向：

1. **分布式部署优化**：如使用 Redis 存储 Event Hub 状态；
2. **共享模板社区**：允许用户公开发布自己的模板供他人使用；
3. **插件系统**：支持用户自定义 Node 节点执行逻辑；
4. **知识库集成 (RAG)**：支持将本地文档关联到工作流节点。

## 五、开发 Prompt 记录

说明：Prompt 2、Prompt 3、Prompt 4、Prompt 5 对应功能已完成，保留在本文档中作为交接记录；后续优先使用 Prompt 6、Prompt 7、Prompt 8。

下面的 Prompt 可以直接发给其他 agent 使用。

### Prompt 1：通用接手开发

```text
你现在接手一个已生成的 Web 项目：AI Workflow Workbench / AI 工作流积木台。

项目路径：
C:\Users\a1028\Desktop\vibecoding\aiALL-work-flow\ai-workflow-workbench

技术栈：
- 后端：Go + Gin + GORM + SQLite
- 前端：Vue 3 + Vite + TypeScript + Element Plus + Vue Flow
- 架构：前后端分离

请先阅读：
- README.md
- PROJECT_STATUS.md
- backend/cmd/server/main.go
- backend/internal/model/models.go
- backend/internal/service/service.go
- backend/internal/llm/client.go
- frontend/src/api/workbench.ts
- frontend/src/views/WorkflowCanvas.vue

当前项目已经实现 MVP：
1. 模型平台配置；
2. API Key AES 加密存储；
3. 模型连通性测试；
4. 用户输入需求；
5. AI 自动拆解工作流；
6. 工作流节点保存到 SQLite；
7. Vue Flow 画布展示节点；
8. 单节点执行；
9. 工作流按依赖顺序执行；
10. 节点二次拆分；
11. 执行日志保存；
12. Prompt 模板管理；
13. Markdown / JSON 导出；
14. Dockerfile 和 docker-compose。

你的任务是继续开发/优化这个项目。

开发要求：
- 不要重写整个项目；
- 不要破坏现有目录结构；
- 保持 Go 后端分层结构清晰；
- 保持统一 API 返回格式；
- API Key 不允许明文返回前端；
- 执行日志中必须脱敏敏感信息；
- AI 返回 JSON 必须校验；
- 前端页面保持简洁，适合毕业设计展示；
- 修改后请运行后端构建和前端构建验证。

请先给出你准备修改的文件和实现计划，然后开始编码。
```

### Prompt 2：实现 SSE 实时进度

```text
请在 AI Workflow Workbench 中实现工作流实时进度推送。

项目路径：
C:\Users\a1028\Desktop\vibecoding\aiALL-work-flow\ai-workflow-workbench

目标：
1. 后端新增 SSE 接口：GET /api/workflows/:id/events
2. 工作流执行时推送 workflow 状态、progress、节点状态变化、错误信息；
3. 前端 WorkflowCanvas.vue 使用 EventSource 订阅事件；
4. 运行单节点和运行整个工作流时，画布节点状态可以实时更新；
5. 保留现有 GET /api/workflows/:id/progress 接口作为 fallback。

要求：
- 不要引入复杂消息队列；
- MVP 阶段可以使用内存 pub/sub；
- 注意并发安全；
- 工作流结束或失败后推送 final 事件；
- 修改后运行 go build ./cmd/server 和 npm run build。
```

### Prompt 3：实现节点展开折叠

```text
请为 AI Workflow Workbench 的画布实现父子节点展开/折叠功能。

项目路径：
C:\Users\a1028\Desktop\vibecoding\aiALL-work-flow\ai-workflow-workbench

重点文件：
- frontend/src/views/WorkflowCanvas.vue
- frontend/src/types/index.ts
- frontend/src/api/workbench.ts

目标：
1. 一级节点默认显示；
2. 父节点显示展开/折叠按钮；
3. 展开后显示它的子节点；
4. 折叠后隐藏子节点以及与隐藏节点相关的边；
5. 点击节点仍然可以打开详情抽屉；
6. 不修改后端数据结构，展开状态先保存在前端本地状态。

要求：
- 画布交互要保持简单；
- 不要破坏拖拽保存位置；
- 节点样式要保持现有简洁风格；
- 修改后运行 npm run build。
```

### Prompt 4：增强工作流执行逻辑

```text
请增强 AI Workflow Workbench 的工作流执行逻辑。

项目路径：
C:\Users\a1028\Desktop\vibecoding\aiALL-work-flow\ai-workflow-workbench

重点文件：
- backend/internal/service/service.go
- backend/internal/workflow/topology.go
- backend/internal/model/models.go
- frontend/src/views/WorkflowCanvas.vue

目标：
1. 支持只运行 pending / failed 节点，不重复运行 completed 节点；
2. 如果某个节点失败，依赖它的后续节点保持 pending 或标记 blocked；
3. 支持跳过节点；
4. 支持从失败节点继续执行；
5. progress 计算要排除 skipped 节点或合理处理 skipped 节点；
6. 前端增加“重新运行失败节点”和“跳过节点”按钮。

要求：
- 保持现有 status 枚举兼容；
- 如需新增 blocked 状态，请同步前端样式；
- 每次状态变化都要写入 ExecutionLog 或至少保证最终错误可查；
- 修改后运行 go build ./cmd/server 和 npm run build。
```

### Prompt 5：Prompt 模板与节点执行联动

```text
请让 AI Workflow Workbench 的 Prompt 模板真正参与节点执行。

项目路径：
C:\Users\a1028\Desktop\vibecoding\aiALL-work-flow\ai-workflow-workbench

目标：
1. 节点详情抽屉中增加 Prompt 模板选择器；
2. 按 node_type 推荐相关模板；
3. 用户选择模板后，可以一键填充到当前节点 prompt；
4. 执行节点时保留最终 prompt 内容；
5. 可选：在节点表中记录使用过的模板 ID 或模板版本。

要求：
- 第一版可以只做前端选择和填充，不强制修改数据库；
- 保持 PromptTemplates 页面现有功能；
- 修改后运行 npm run build；
- 如果改后端，也运行 go build ./cmd/server。
```

### Prompt 6：增强模型配置模块

```text
请增强 AI Workflow Workbench 的模型配置模块。

项目路径：
C:\Users\a1028\Desktop\vibecoding\aiALL-work-flow\ai-workflow-workbench

目标：
1. 前端新增常见模型平台预设：
   - OpenAI
   - DeepSeek
   - 通义千问
   - Kimi
   - 硅基流动
   - Ollama
   - 自定义 OpenAI-compatible
2. 选择预设后自动填充 base_url、endpoint_path、provider_type；
3. 增强连通性测试错误提示；
4. 生成 Cursor、Continue、Open WebUI 三种配置片段；
5. 配置片段不能包含真实 API Key。

重点文件：
- frontend/src/views/ModelProviders.vue
- backend/internal/handler/provider.go

要求：
- API Key 不允许明文返回；
- 错误提示要适合毕业设计演示；
- 修改后运行 go build ./cmd/server 和 npm run build。
```

### Prompt 7：增强导出能力

```text
请增强 AI Workflow Workbench 的结果导出能力。

项目路径：
C:\Users\a1028\Desktop\vibecoding\aiALL-work-flow\ai-workflow-workbench

现有接口：
- GET /api/workflows/:id/export?format=markdown
- GET /api/workflows/:id/export?format=json

目标：
新增以下 format：
1. development_plan：项目开发计划；
2. video_plan：视频生成方案；
3. code_tasks：代码任务清单；
4. test_cases：测试用例清单；
5. thesis_outline：毕业设计文档提纲。

要求：
- 第一版可以根据节点类型和输出内容拼接 Markdown；
- 不需要额外调用大模型；
- 前端画布增加导出格式选择；
- 修改后运行 go build ./cmd/server 和 npm run build。
```

### Prompt 8：补充测试

```text
请为 AI Workflow Workbench 补充基础测试。

项目路径：
C:\Users\a1028\Desktop\vibecoding\aiALL-work-flow\ai-workflow-workbench

优先测试：
1. backend/internal/workflow/topology.go 的拓扑排序；
2. backend/internal/security/crypto.go 的加密解密；
3. backend/pkg/utils/json.go 的 JSON fence 清理；
4. backend/internal/service/service.go 中 AI JSON 校验逻辑；
5. handler 的基础 API 返回结构。

要求：
- 不调用真实大模型；
- LLMClient 使用 mock；
- 测试应能通过 go test ./...；
- 不要为了测试大幅重构业务代码。
```

## 六、推荐下一步

建议下一轮优先做：

1. **社区模板中心**：支持用户发布个人模板到社区，实现资源共享；
2. **管理员控制台**：系统级运行数据统计（用户数、Token 消耗、系统日志）；
3. **插件化扩展**：初步支持“工具型”节点（如本地文件读写、Python 代码执行）；
4. **知识库集成 (RAG)**：支持将本地文档关联到工作流节点，提供背景上下文。
