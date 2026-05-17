# 简历项目描述

## 100 字版本

**AI Workflow Workbench** — 可视化 AI Workflow Harness 工程平台。将复杂 AI 任务拆解为可执行节点，支持外部 AI 工具（Codex/Cursor/MiMo/MCP Client）通过标准 API 受控执行。实现上下文记忆、API 契约锁定、渐进式披露、交付中心、质量门禁和版本回滚。支持 Web/IDE/MCP/外部 Agent 多种控制模式。

---

## 300 字版本

**AI Workflow Workbench** 是一个可视化 AI Workflow Harness 工程平台，核心定位是为复杂 AI 任务提供约束、追踪和交付能力，而非替代 AI 模型。

平台将用户需求自动拆解为 DAG 工作流节点，支持内置总控 Agent 和外部 AI 工具（Codex/Cursor/MiMo/Claude Code/MCP Client）通过 External Control API 受控执行。外部工具通过 Token + Scopes 鉴权，遵循统一的 Output Writeback Protocol 回写结果，所有操作记录审计日志。

核心模块包括：ProjectContext 外置记忆（解决大模型上下文窗口限制）、API 契约锁定（防止前后端不一致）、渐进式上下文披露（按需提供 Level 0-4 上下文）、DeliveryCenter 交付中心（多类型 Artifact 展示）、Quality Gate 交付质量门禁（7 项自动检查）。

技术栈：Go + Gin + GORM 后端，Vue 3 + TypeScript + Vue Flow 前端，独立 MCP Server（Go），VS Code 插件（TypeScript）。支持 SQLite/MySQL/PostgreSQL，多用户隔离，JWT 鉴权。

项目亮点：提出"可视化 Harness"概念——AI 工作流的约束、追踪、交付平台，外部 AI 工具在 Harness 中受控执行，而非封闭式自治。

---

## 技术栈版本

**项目名称**：AI Workflow Workbench — 可视化 AI Workflow Harness 工程平台

**技术栈**：
- 后端：Go 1.22 + Gin + GORM + SQLite/MySQL/PostgreSQL
- 前端：Vue 3 + Vite + TypeScript + Element Plus（按需引入）+ Vue Flow
- MCP Server：Go（独立服务，stdio JSON-RPC 2.0）
- IDE 插件：TypeScript（VS Code Extension API）
- 外部工具：Go CLI（external-agent-mock，支持 mock/MiMo 模式）

**核心功能**：
- 可视化 DAG 工作流画布（Vue Flow，支持拖拽、依赖可视化）
- 外部 Agent 受控执行（Token + Scopes + Writeback Protocol）
- ProjectContext 外置记忆 + 渐进式上下文披露（Level 0-4）
- API 契约锁定 + 一致性检查
- DeliveryCenter 交付中心（多类型 Artifact 展示、版本历史、回滚）
- Quality Gate 交付质量门禁（7 项自动检查 + 强制通过）
- SSE 实时状态推送
- MCP Server（6 个工具 + 3 个资源）
- VS Code/Cursor 插件（侧边栏 Companion）

---

## 面试讲解版本

### 一句话介绍

"我做了一个可视化 AI Workflow Harness 工程平台，让外部 AI 工具在可视化工作流中受控执行复杂任务。"

### 核心问题

**Q: 为什么做这个？**
A: 现有 AI 工作流工具要么是封闭式的（模型全权自治），要么是聊天 UI（缺乏结构化编排）。我提出的"Harness"概念是：AI 有能力生成内容，但需要一个可视化平台来约束、追踪、审计和交付。

**Q: 和 Dify 有什么区别？**
A: Dify 是模型平台 + 工作流，侧重模型调用链。Workbench 是 Harness，侧重外部 Agent 受控执行、上下文记忆、契约锁定、交付质量。

**Q: 技术难点是什么？**
A: 三个核心难点：
1. 渐进式上下文披露——如何按需提供上下文，避免 Token 浪费
2. 外部 Agent 受控执行协议——如何让外部工具在标准协议下安全回写
3. Quality Gate——如何自动判断工作流是否可以交付

**Q: 用了什么技术？**
A: Go + Gin 后端，Vue 3 + TypeScript 前端，独立 MCP Server，VS Code 插件。核心是 External Control API + Token Scopes + Writeback Protocol。

### 项目成果

- 完整的 Web 工作流画布 + 右侧操作面板
- External Control API 支持 6 种控制模式
- MCP Server 暴露 6 个工具给 MCP Client
- VS Code 插件支持 IDE 内回写和观察
- Quality Gate 自动检查交付质量
- 版本回滚支持安全恢复
- 所有验证通过：后端 Go 测试、前端 TypeScript 构建、MCP 18 个测试、插件编译
