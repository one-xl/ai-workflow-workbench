# 与 Dify / Open WebUI / 普通 Agent 的对比

## 核心定位对比

| 维度 | AI Workflow Workbench | Dify | Open WebUI | 普通 Agent |
|------|----------------------|------|------------|-----------|
| **定位** | 可视化 AI Workflow Harness | 模型平台 + 工作流 | 聊天 UI | 单一 AI 执行器 |
| **核心能力** | 约束、追踪、交付 | 模型调用链编排 | 对话交互 | 任务执行 |
| **外部 Agent** | 受控执行（标准协议） | 有限集成 | 无 | 无 |
| **上下文管理** | 外置记忆 + 渐进式披露 | 内置上下文 | 对话历史 | 模型上下文窗口 |
| **契约锁定** | ✅ API 契约锁定 | ❌ | ❌ | ❌ |
| **质量门禁** | ✅ 7 项自动检查 | ❌ | ❌ | ❌ |
| **版本回滚** | ✅ output + artifact | ❌ | ❌ | ❌ |
| **IDE 集成** | ✅ VS Code 插件 + MCP | 有限 | ❌ | ❌ |
| **交付中心** | ✅ 多类型 Artifact | 基础 | ❌ | ❌ |

---

## 详细对比

### 1. 和 Dify 的区别

| 方面 | AI Workflow Workbench | Dify |
|------|----------------------|------|
| **模型调用** | 外部 Agent 调用，Workbench 不直接调用 | 平台内置模型调用链 |
| **工作流控制** | 内置总控 + 外部 Agent 受控 | 内置总控 |
| **上下文** | 外置 ProjectContext + 渐进式披露 | 内置上下文变量 |
| **契约** | API 契约锁定 + 一致性检查 | 无 |
| **交付** | DeliveryCenter + Quality Gate | 基础输出 |
| **外部集成** | 标准 External Control API | 插件系统 |
| **安全** | Token Scopes + 审计日志 | 基础鉴权 |

**关键差异**：Dify 让用户在平台上配置 Prompt 和模型，平台负责调用。Workbench 让外部 AI 工具通过标准 API 受控执行，Workbench 负责状态、审计和交付。

### 2. 和 Open WebUI 的区别

| 方面 | AI Workflow Workbench | Open WebUI |
|------|----------------------|------------|
| **本质** | 工作流 Harness | 聊天 UI |
| **工作流** | DAG 可视化编排 | 无 |
| **外部控制** | ✅ 标准 API | ❌ |
| **上下文管理** | 结构化 ProjectContext | 对话历史 |
| **交付** | DeliveryCenter | 无 |

**关键差异**：Open WebUI 是聊天界面，Workbench 是工程平台。

### 3. 和普通 Agent 的区别

| 方面 | AI Workflow Workbench | 普通 Agent |
|------|----------------------|-----------|
| **执行方式** | 节点级受控执行 | 全权自治 |
| **上下文** | 外置记忆 + 渐进式披露 | 模型上下文窗口 |
| **约束** | 契约锁定 + 质量门禁 | 无 |
| **可恢复** | 版本回滚 | 无 |
| **可审计** | ExternalEvent 审计日志 | 有限日志 |
| **多工具协作** | 多个外部 Agent 可协作 | 单一 Agent |

**关键差异**：普通 Agent 全权自治，缺乏约束和追踪。Workbench 让 Agent 在 Harness 中受控执行。

---

## 本项目的独特价值

1. **"Harness" 概念**：不替代 AI，而是约束和追踪 AI
2. **外部 Agent 受控执行**：标准化的外部工具集成协议
3. **渐进式上下文披露**：按需提供上下文，避免 Token 浪费
4. **API 契约锁定**：防止前后端不一致
5. **Quality Gate**：交付前自动检查质量
6. **版本回滚**：安全恢复
7. **多入口**：Web/IDE/MCP/外部 Agent

---

## 适用场景

| 场景 | 推荐工具 | 原因 |
|------|---------|------|
| 简单聊天 | Open WebUI | 轻量、直接 |
| 模型调用链 | Dify | 模型平台内置 |
| 复杂 AI 项目 | **AI Workflow Workbench** | 需要约束、追踪、交付 |
| 外部 Agent 协作 | **AI Workflow Workbench** | 标准化受控执行 |
| IDE 内 AI 辅助 | VS Code 插件 + MCP | 连接 Harness |
