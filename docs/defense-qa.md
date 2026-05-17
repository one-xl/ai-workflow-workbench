# 答辩问答

## Q1: 你的系统和 Dify 有什么区别？

**A**: 核心定位不同。

- **Dify** 是模型平台 + 工作流。它侧重于模型调用链编排，用户在平台上配置 Prompt 和模型，平台负责调用。外部工具难以受控参与。
- **AI Workflow Workbench** 是可视化 Harness 工程平台。它不替代模型，而是为复杂 AI 任务提供约束、追踪、上下文、契约和交付。外部 AI 工具（Codex/Cursor/MiMo/Claude Code/MCP Client）可以通过标准 API 受控执行。

Workbench 的核心价值是"管流程、管状态、管契约、管交付"，而不是"自己生成一切"。

---

## Q2: 为什么叫 Harness？

**A**: Harness 是"线束"或"约束装置"的意思。在 AI 工作流场景中：

- AI 模型有能力生成内容，但缺乏结构化约束
- Harness 提供：可视化编排、节点依赖、状态追踪、上下文记忆、契约锁定、质量门禁
- 外部 AI 工具在 Harness 中执行，受约束、可追踪、可回滚、可审计

类比：赛车手（AI）有能力驾驶，但需要赛道（Harness）来约束路线、记录成绩、保证安全。

---

## Q3: 为什么不让一个模型全权自治？

**A**: 因为复杂 AI 任务有以下问题：

1. **上下文窗口限制**：大模型无法一次性处理整个项目的上下文
2. **幻觉风险**：模型可能编造不存在的 API、字段、数据库结构
3. **缺乏约束**：模型可能输出危险命令、不一致的代码
4. **不可恢复**：模型的输出如果错误，难以回滚
5. **不可审计**：模型的决策过程不透明

Workbench 的解决方案：
- ProjectContext 外置记忆，不依赖模型上下文窗口
- API 契约锁定，强制一致性
- 渐进式上下文披露，按需提供信息
- 版本回滚，支持恢复
- ExternalEvent 审计，记录所有操作

---

## Q4: 模型马桶塞是什么？

**A**: Model Plunger 是一个模型连通性测试工具。

- 它只负责测试模型 API 是否可达、API Key 是否正确、模型名称是否存在
- 它不是模型网关，不负责正式模型调用
- 它不是工作流执行器，不参与节点执行
- 主项目通过 Model Plunger 测试模型连通性后，使用自己的 LLM Client 或外部 Agent 执行节点

Model Plunger 的价值是：在配置模型平台时快速验证连通性，避免在工作流执行时才发现模型不可用。

---

## Q5: 如何防止上下文漂移？

**A**: 通过 ProjectContext 外置记忆 + API 契约锁定。

1. **ProjectContext**：保存项目级事实（技术栈、命名规则、API 契约、数据库结构），不依赖模型上下文窗口
2. **API 契约锁定**：锁定 API 路径、字段、响应格式，防止后续修改导致不一致
3. **渐进式上下文披露**：模型只获取当前节点需要的上下文，不获取全部记忆，减少干扰
4. **契约一致性检查**：每次外部回写后自动检查输出是否违反已锁定的契约

---

## Q6: 如何防止 API 字段不一致？

**A**: 通过 API 契约锁定机制。

1. 在需求分析阶段，总控 Agent 会生成 API 契约并锁定
2. 锁定的契约保存在 `ProjectContext` 中，`is_locked = true`
3. 外部 Agent 回写 output 时，系统自动检查是否违反锁定的契约
4. 如果违反，标记为 `contract_conflict`，写入审计日志
5. 外部 Agent 不能自动修改 locked contract，只能提交 contract_candidates（待确认）

---

## Q7: 外部 Agent 如何受控？

**A**: 通过 External Control API + Token Scopes。

1. 用户在 Web UI 生成 External Control Token（一次性显示，哈希存储）
2. Token 携带 Scopes（权限范围），如 `read_state`、`write_output`、`trigger_delivery`
3. 外部 Agent 使用 Token 调用 `/api/external/workflows/:id/*` 接口
4. 每个接口检查对应 Scope，Scope 不足返回结构化错误
5. 所有操作写入 ExternalEvent 审计日志
6. Token 可以设置过期时间，可以撤销

---

## Q8: 如何保证安全？

**A**: 多层安全机制：

1. **Token 安全**：SHA-256 哈希存储、一次性显示、不打印到日志
2. **Scope 权限**：10 种 scope，端点级访问控制
3. **只读模式**：read-only token 只能读取和上报事件
4. **写入验证**：artifact_type 白名单、大小限制、危险命令检测
5. **契约保护**：锁定的 contract 不能被外部修改
6. **审计日志**：所有外部操作记录 ExternalEvent
7. **代码不执行**：外部回写的代码存储但不自动执行

---

## Q9: 如何回滚？

**A**: 通过 NodeOutputVersion 和 ArtifactVersion。

1. 每次外部回写 output 前，自动保存当前 output 到 `NodeOutputVersion`
2. 每次 artifact 更新前，自动保存当前 artifact 到 `ArtifactVersion`
3. 用户在节点详情中点击"历史版本"，查看所有版本
4. 选择旧版本 → 点击"回滚" → 确认
5. 回滚后：output 恢复、contract_check_status 标记为 not_checked（触发重新检查）
6. 回滚操作写入 ExternalEvent 审计日志（`output_rolled_back` / `artifact_rolled_back`）

---

## Q10: 如何判断能否交付？

**A**: 通过 Quality Gate 交付质量门禁。

运行 `POST /api/workflows/:id/quality-gate/run` 执行 7 项检查：

1. **节点完成**：所有节点必须 completed 或 skipped
2. **契约检查**：无 critical/high 契约问题
3. **危险命令**：无未处理的 dangerous command warning
4. **产物存在**：code/test 节点必须有 artifact
5. **自优化状态**：失败节点建议先自优化
6. **阻塞问题**：无 blocked 节点
7. **输出验证**：无 warning 状态的 output

如果全部通过 → `status: pass`，允许交付。
如果有 critical/high 问题 → `status: fail`，需要修复或强制通过。
强制通过需要输入原因，记录审计日志。

---

## Q11: MCP Server 的定位是什么？

**A**: MCP Server 是协议桥，不是总控 Agent。

- MCP Client（Claude Desktop、Cursor 等）或外部模型是总控
- MCP Server 只是把 Workbench 的能力通过 MCP 协议暴露出去
- MCP Server 通过 External Control API 与 Workbench 通信，不能绕过 Scopes
- MCP Server 设置 `generated_by: "mcp-server"`，Workbench 知道是 MCP 工具产生的

---

## Q12: VS Code 插件做了什么？

**A**: IDE 插件是外部控制入口和观察面板。

- 侧边栏显示工作流状态和外部事件
- 可以将编辑器选中文本回写为节点 output
- 可以将当前文件回写为 code_file artifact
- 可以触发交付打包、查看质量门禁
- 通过 External Control API 连接 Workbench，不直接调用模型
- 插件不负责总控 Agent，不负责模型调用
