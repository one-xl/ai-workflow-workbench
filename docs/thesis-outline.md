# 毕业论文大纲

## AI Workflow Workbench：面向复杂 AI 任务的可视化 Harness 工程平台

---

## 第一章 绪论

### 1.1 研究背景
- 大语言模型在复杂任务中的局限性（上下文窗口、幻觉、缺乏结构化编排）
- 现有 AI 工作流工具的不足（封闭式、缺乏外部 Agent 受控执行机制）
- 可视化编排在软件工程中的价值

### 1.2 研究意义
- 提出"可视化 Harness"概念：AI 工作流的约束、追踪、交付平台
- 解决外部 AI 工具与内部工作流状态同步的问题
- 提供渐进式上下文披露，避免 Token 浪费

### 1.3 研究内容与目标
- 设计并实现一个可视化 AI Workflow Harness 工程平台
- 支持 Web/IDE/MCP/外部 Agent 多种控制模式
- 实现外部 Agent 受控执行、上下文记忆、契约锁定、交付中心、质量门禁

### 1.4 论文组织结构

---

## 第二章 相关技术与综述

### 2.1 大语言模型与 AI 工作流
- LLM 能力与局限
- AI 工作流编排的需求

### 2.2 现有 AI 工作流平台分析
- Dify：模型平台 + 工作流，但缺乏外部 Agent 受控执行
- Open WebUI：聊天 UI，不是工作流平台
- LangChain/LangGraph：框架级工具，非可视化 Harness
- 本项目的差异化定位

### 2.3 MCP 协议
- Model Context Protocol 概览
- MCP 在外部 Agent 集成中的角色

### 2.4 可视化工作流引擎
- Vue Flow 在工作流可视化中的应用
- DAG（有向无环图）在节点依赖编排中的作用

---

## 第三章 需求分析

### 3.1 功能需求
- 工作流创建与可视化
- 节点拆解与依赖编排
- 外部 Agent 受控执行
- 上下文记忆与渐进式披露
- API 契约锁定
- 交付中心与质量门禁
- 版本回滚
- IDE 插件与 MCP 集成

### 3.2 非功能需求
- 多用户隔离
- 多数据库支持
- 外部 Token 安全（scopes、过期、撤销）
- SSE 实时推送
- 执行审计

### 3.3 用例分析
- Web 内置模式用例
- Web 外部受控模式用例
- IDE 插件模式用例
- MCP 模式用例

---

## 第四章 系统总体设计

### 4.1 系统架构
- 前端：Vue 3 + Vite + TypeScript + Element Plus + Vue Flow
- 后端：Go + Gin + GORM + SQLite/MySQL/PostgreSQL
- 外部控制 API（External Control Protocol）
- MCP Server（协议桥）
- VS Code 插件（外部控制入口）

### 4.2 控制模式设计
- `web_internal`：内置总控 Agent
- `web_external_controlled`：外部 Agent 控制
- `ide_controlled`：IDE 插件控制
- `mcp_controlled`：MCP Client 控制
- `manual`：手动推进

### 4.3 数据模型设计
- Workflow、WorkflowNode、WorkflowEdge
- ProjectContext、ContractChange
- ExternalEvent、ExecutionLog
- NodeOutputVersion、ArtifactVersion
- QualityGateResult、QualityGateIssue

### 4.4 安全设计
- External Token 鉴权与 Scopes
- 哈希存储 + 一次性显示
- 只读模式与写入模式
- 危险命令检测

---

## 第五章 核心模块设计与实现

### 5.1 工作流引擎
- 工作流拆解（LLM 调用 + JSON 校验）
- 节点依赖编排（DAG 拓扑排序）
- 节点执行（单节点 + 全工作流）

### 5.2 总控 Agent（Orchestrator）
- PlanNextAction 全局规划
- 节点级与全工作流执行
- AgentState 状态追踪
- ContextRequest 审批流

### 5.3 ProjectContext 外置记忆
- 结构化上下文存储
- 渐进式披露（Level 0-4）
- 上下文请求与审批

### 5.4 API 契约锁定
- 契约创建与锁定
- 契约一致性检查
- 契约变更审计

---

## 第六章 外部 Agent 控制机制

### 6.1 External Control API 设计
- Token 生成与鉴权
- Scopes 权限体系
- 端点与 Scope 映射

### 6.2 External Output Writeback Protocol
- output / output_summary / artifacts 回写
- context_updates / contract_candidates 提交
- 写入验证（artifact_type、大小、危险命令）
- 版本快照保存

### 6.3 SSE 实时状态推送
- 事件类型与数据格式
- 前端自动刷新机制
- 断线重连

### 6.4 外部 Agent 工具
- external-agent-mock（mock 模式 + MiMo 模式）
- MCP Server（6 个工具 + 3 个资源）
- VS Code 插件（侧边栏 Companion）

---

## 第七章 交付中心与质量门禁

### 7.1 DeliveryCenter
- Artifact 类型与展示
- 外部来源标记
- 版本历史与回滚
- 多类型渲染（代码、文档、图片、视频）

### 7.2 Quality Gate
- 7 项检查规则
- 严重级别与问题分类
- 强制通过机制
- 审计日志

### 7.3 版本回滚
- NodeOutputVersion 快照
- ArtifactVersion 快照
- 回滚后契约重新检查

---

## 第八章 系统测试

### 8.1 单元测试
- 后端 Go 测试（orchestrator、quality_gate、suggestion）
- external-agent-mock 测试（24 个）
- MCP Server 测试（18 个）

### 8.2 集成测试
- External Control E2E 流程
- 外部回写 → DeliveryCenter → Quality Gate 完整链路

### 8.3 演示验证
- 模板离线演示
- external-agent-mock mock 模式
- external-agent-mock MiMo 模式
- VS Code 插件连接与回写
- MCP Server 工具调用

---

## 第九章 总结与展望

### 9.1 工作总结
- 实现了可视化 AI Workflow Harness 工程平台
- 支持 6 种控制模式
- 实现了完整的外部 Agent 受控执行链路
- 实现了上下文记忆、契约锁定、交付中心、质量门禁

### 9.2 创新点
- "可视化 Harness" 概念：不替代 AI，而是约束和追踪 AI
- 渐进式上下文披露：按需提供上下文，避免 Token 浪费
- 外部 Agent 受控执行协议：标准化的外部工具集成
- Quality Gate 交付质量门禁：交付前自动检查

### 9.3 不足与展望
- 合同检查仍为占位实现
- 自优化循环未完整实现
- IDE 插件功能有限
- 未来可扩展：多工作流协同、团队协作、更多外部 Agent 集成
