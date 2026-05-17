# 技术亮点

## 1. 可视化 AI Workflow Harness

**核心理念**：Workbench 不替代 AI，而是为 AI 任务提供可视化约束、追踪和交付平台。

**实现**：
- Vue Flow 实现 DAG 工作流画布，支持节点拖拽、展开折叠、依赖关系可视化
- 节点状态实时追踪（pending → running → completed/failed/skipped）
- SSE 实时推送，Web 画布自动刷新
- 顶部操作栏 + 右侧统一面板 + 命令面板，操作中心化

**技术栈**：Vue 3 + TypeScript + Vue Flow + Element Plus（按需引入，主包 306KB）

---

## 2. 外部 Agent 受控执行

**核心理念**：外部 AI 工具（Codex/Cursor/MiMo/Claude Code/MCP Client）可以作为执行器或总控，通过标准 API 控制工作流。

**实现**：
- External Control API（`/api/external/workflows/:id/*`）
- Token 鉴权：SHA-256 哈希存储、一次性显示、过期、撤销
- Scopes 权限体系：10 种 scope，端点级访问控制
- External Output Writeback Protocol：统一的 output/artifact/context/contract 回写协议
- 写入验证：artifact_type 白名单、大小限制、危险命令检测

**安全**：
- Token 不明文存储
- Scope 不足返回结构化错误（`insufficient_scope` + `required_scope` + `current_scopes`）
- 所有拒绝写入 ExternalEvent 审计日志

---

## 3. ProjectContext 外置记忆

**核心理念**：大模型不是长期记忆。长期记忆必须保存在结构化数据中。

**实现**：
- `ProjectContext` 模型：保存技术栈、命名规则、API 契约、设计决策等
- 结构化字段：context_type、scope、key、value_json、is_locked、version
- 上下文按模块组织，支持锁定防止意外修改

**价值**：模型只负责当次推理，ProjectContext 才是项目长期记忆。

---

## 4. API 契约锁定

**核心理念**：涉及代码生成的任务，必须先有契约，再生成实现。

**实现**：
- `ContractService`：锁定上下文、解锁、契约一致性检查
- 锁定内容：API 路径、请求字段、响应字段、数据库结构
- 契约变更审计：`ContractChange` 记录每次变更
- 外部回写时自动检查契约一致性

**效果**：防止"前后端对不上"，外部 Agent 不能自动修改 locked contract。

---

## 5. 渐进式上下文披露

**核心理念**：上下文不能一次性全部给模型，按需披露。

**实现**：
- 4 级披露：Level 0（最小上下文）→ Level 1（契约摘要）→ Level 2（聚焦详情）→ Level 3（依赖详情）
- `ContextDisclosureService`：BuildMinimalContextPack、BuildContextPackByLevel、RequestMoreContext
- `ContextDisclosureLog`：记录每次披露的等级、原因、请求者
- `ContextRequest`：支持审批流（pending → approved/rejected/fulfilled）

**价值**：避免 Token 浪费和无关信息干扰。

---

## 6. External Output Writeback Protocol

**核心理念**：外部工具回写结果必须遵守统一协议。

**实现**：
- 支持回写：output、output_summary、artifacts、context_updates、contract_candidates、issues
- 写入验证：executor_type 白名单、artifact_type 白名单、大小限制（256KB/artifact, 1MB 总计）
- 危险命令检测：`security.DetectDangerousOutput` 标记 warning
- 版本快照：写入前自动保存 NodeOutputVersion 和 ArtifactVersion
- 审计日志：所有写入记录 ExternalEvent

**协议**：外部代码存储但不自动执行，contract candidates 不自动锁定。

---

## 7. DeliveryCenter 交付中心

**核心理念**：Web 端最终需要交付结果。

**实现**：
- 多类型 Artifact 展示：代码（暗色主题预览）、文档（Markdown 渲染）、图片、视频、Prompt、测试报告
- 外部来源标记：`generated_by`、`executor_type`、`external_trace_id`
- 版本历史：每个 artifact 支持查看历史版本和回滚
- 过滤筛选：全部、代码、文档、图片、视频、Prompt、测试、外部来源
- 每个卡片支持：预览、复制、下载

---

## 8. Quality Gate 交付质量门禁

**核心理念**：交付前检查工作流是否满足交付条件。

**实现**：
- 7 项检查：节点完成、契约问题、危险命令、产物存在、自优化状态、阻塞问题、输出验证
- 严重级别：critical / high / medium / low / info
- 强制通过：需要输入原因，记录审计日志
- 问题解决：支持标记单个问题为已解决

**价值**：交付前最后一道检查，保证交付质量。

---

## 9. VS Code / Cursor 插件

**核心理念**：IDE 插件是外部控制入口和观察面板，不是完整 Web 画布。

**实现**：
- Activity Bar 入口 + 两个 Tree View（Workflow 状态、External Events）
- 8 个命令：刷新、打开 Web 画布、回写选中文本、回写文件 artifact、打包交付、质量门禁、上报事件、配置连接
- 通过 External Control API 连接 Workbench
- 回写遵循标准 Writeback Protocol

**技术栈**：TypeScript + VS Code Extension API，无外部依赖

---

## 10. MCP Server

**核心理念**：MCP Server 是协议桥，不是总控 Agent。

**实现**：
- 独立 Go 服务，stdio MCP JSON-RPC 2.0 协议
- 6 个 MCP 工具：get_workflow_state、list_workflow_nodes、request_context、write_node_output、report_external_event、package_delivery
- 通过 External Control API 与 Workbench 通信
- 18 个单元测试

**价值**：让 MCP Client（Claude Desktop、Cursor 等）可以控制 Workbench 工作流。

---

## 11. external-agent-mock

**核心理念**：模拟外部 Agent，验证协议完整性。

**实现**：
- mock 模式：协议模拟，不需要真实模型
- MiMo 模式：调用真实 MiMo 模型生成输出
- 完整执行流程：读取状态 → 选择节点 → 请求上下文 → 生成输出 → 回写 → 上报事件
- 24 个单元测试

**价值**：端到端验证外部控制协议，不需要真实 AI 模型即可演示。

---

## 12. 版本回滚

**核心理念**：每次外部回写都保存版本快照，支持任意回滚。

**实现**：
- `NodeOutputVersion`：跟踪每次 output 变更
- `ArtifactVersion`：跟踪每次 artifact 变更
- 回滚后自动标记 `contract_check_status = not_checked`
- 回滚操作写入 ExternalEvent 审计日志

**价值**：外部 Agent 的输出可以安全回滚，不会丢失历史状态。
