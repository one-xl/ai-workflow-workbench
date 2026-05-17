# Demo 演示脚本

## 演示目标

展示 AI Workflow Workbench 作为「可视化 AI Workflow Harness」的完整能力链路：

**Web 画布 → 外部 Agent 控制 → IDE 插件回写 → 实时 SSE → DeliveryCenter → Quality Gate → 回滚 → 导出**

核心要传达的定位：Workbench 不是聊天工具，不是模型网关，而是一个让外部 AI 工具在可视化 Harness 中受控执行复杂任务的工程平台。

---

## 演示前准备

### 环境

- Go 1.22+
- Node.js 18+
- VS Code（安装插件 MVP）
- 可选：MiMo API Key（用于真实模型演示）

### 启动后端

```bash
cd backend
cp .env.example .env
go run ./cmd/server
# 默认 http://localhost:8080
```

### 启动前端

```bash
cd frontend
npm install
npm run dev
# 默认 http://localhost:5173
```

### 构建 VS Code 插件

```bash
cd ide-plugins/vscode-workbench-companion
npm install
npm run compile
# F5 启动 Extension Development Host
```

### 构建 external-agent-mock

```bash
cd tools/external-agent-mock
go build .
```

---

## 演示流程（约 15 分钟）

### 阶段 1：Web 内置模式演示（3 分钟）

**目标**：展示 Workbench 作为可视化 Harness 的核心能力。

1. 打开 http://localhost:5173，登录
2. 点击「📋 模板库」→ 打开「离线演示模式」→ 导入「💻 Vibe Coding 项目开发」模板
3. 在画布中展示：
   - 节点拆解结构（需求分析 → 架构设计 → 编码 → 测试 → 总结）
   - 节点依赖关系（DAG 可视化）
   - 点击节点查看详情（Prompt、Input、Output）
4. 切换到右侧面板：
   - 「上下文记忆」标签页 → 展示 ProjectContext
   - 「API 契约」标签页 → 展示锁定的契约
   - 「执行日志」标签页 → 展示执行记录
5. 导出：点击「导出结果」→ Markdown / JSON

**讲解要点**：Workbench 拆解任务为节点，管理依赖、上下文、契约，而不是自己生成一切。

---

### 阶段 2：外部 Agent 控制演示（5 分钟）

**目标**：展示 Web 外部受控模式，外部 Agent 通过 API 控制工作流。

1. 在 Web UI 中打开工作流
2. 点击「Generate token」→ 选择「External orchestrator」预设 → 生成 token
3. 复制 token，在终端演示：

```bash
cd tools/external-agent-mock

# 查看工作流状态
./external-agent-mock state \
  -base-url http://localhost:8080 \
  -workflow-id 1 \
  -token <token>

# 查看节点列表
./external-agent-mock nodes \
  -base-url http://localhost:8080 \
  -workflow-id 1 \
  -token <token>

# 回写节点 output
./external-agent-mock write-output \
  -base-url http://localhost:8080 \
  -workflow-id 1 \
  -token <token> \
  -node-id 1 \
  -output "外部 Agent 生成的实现方案：采用 RESTful API 设计，使用 Go Gin 框架..." \
  -output-summary "外部 Agent 完成 API 设计方案"

# 回写 artifact
./external-agent-mock write-output \
  -base-url http://localhost:8080 \
  -workflow-id 1 \
  -token <token> \
  -node-id 2 \
  -output "代码生成完成" \
  -artifact-type code_file \
  -artifact-title handler.go \
  -artifact-text "package handler\n\nfunc HandleRequest() {}\n" \
  -executor-type external_codex

# 上报事件
./external-agent-mock event \
  -base-url http://localhost:8080 \
  -workflow-id 1 \
  -token <token> \
  -node-id 2 \
  -event-type external_progress \
  -message "Codex 正在生成 handler.go" \
  -progress 60

# 触发交付打包
./external-agent-mock package-delivery \
  -base-url http://localhost:8080 \
  -workflow-id 1 \
  -token <token>
```

4. 回到 Web 画布，展示：
   - SSE 实时推送的外部事件（External Events 面板）
   - 节点 output 已更新
   - DeliveryCenter 中出现了回写的 artifact
   - 交付状态变为「packaged」

**讲解要点**：外部 Agent 通过标准 API 控制工作流，Workbench 负责状态、审计、交付。不执行外部代码，不修改 locked contract。

---

### 阶段 3：VS Code 插件演示（3 分钟）

**目标**：展示 IDE 插件作为外部控制入口。

1. 在 VS Code 中打开 Extension Development Host
2. 侧边栏点击「AI Workbench」图标
3. 运行命令「AI Workbench: Configure Connection」：
   - Base URL: http://localhost:8080
   - Workflow ID: 1
   - Token: <刚才的 token>
4. 侧边栏展示：
   - Workflow 状态树（标题、进度、节点列表）
   - External Events 树（刚才上报的事件）
5. 在编辑器中写一段代码，选中它
6. 运行「AI Workbench: Write Selection to Node Output」→ 选择节点
7. 运行「AI Workbench: Write Current File as Artifact」→ 选择节点
8. 回到 Web 画布，展示：
   - 新的 external event 出现
   - 节点 output 已更新
   - DeliveryCenter 新增了 artifact

**讲解要点**：IDE 插件是外部控制入口和观察面板，不负责模型调用。

---

### 阶段 4：Quality Gate 演示（2 分钟）

**目标**：展示交付质量门禁。

1. 在 Web 画布右侧面板切换到「质量门禁」标签
2. 点击「运行质量门禁」
3. 展示检查结果：
   - 节点完成状态
   - 契约检查状态
   - 危险命令检测
   - 产物存在性
4. 如果有 critical/high 问题，点击「强制通过」→ 输入原因
5. 展示强制通过后的审计记录

**讲解要点**：Quality Gate 是交付前的最后一道检查，保证交付质量。

---

### 阶段 5：回滚演示（1 分钟）

**目标**：展示版本回滚能力。

1. 在节点详情中点击「历史版本」
2. 展示版本列表（外部回写前自动保存的版本）
3. 选择一个旧版本 → 点击「回滚」→ 确认
4. 展示：
   - 节点 output 已恢复
   - contract_check_status 变为 not_checked
   - ExternalEvent 审计日志记录了回滚操作

**讲解要点**：每次外部回写都会保存版本快照，支持任意回滚。

---

### 阶段 6：导出与总结（1 分钟）

1. 点击「导出结果」→ 选择「JSON」→ 下载
2. 展示导出的完整工作流结构
3. 总结核心定位：

> AI Workflow Workbench 是给 AI 做复杂任务用的可视化 Harness，而不是封闭式 AI Agent。Workbench 管流程、状态、上下文、契约、审计和交付。外部 AI 工具可以管思考、生成和执行。

---

## 演示备选方案

### 如果没有 MiMo API Key

使用 external-agent-mock 的 mock 模式（默认）：
```bash
./external-agent-mock run \
  -base-url http://localhost:8080 \
  -workflow-id 1 \
  -token <token>
```

mock 模式会生成模拟 output 和 artifact，不需要真实模型。

### 如果时间紧张

跳过阶段 5（回滚演示），直接从 Quality Gate 进入导出总结。

### 如果需要更震撼的效果

在阶段 2 中使用 MiMo 模式：
```bash
export MIMO_API_KEY=your_key
./external-agent-mock run \
  -base-url http://localhost:8080 \
  -workflow-id 1 \
  -token <token> \
  -provider mimo
```
这会调用真实模型生成代码，效果更真实。
