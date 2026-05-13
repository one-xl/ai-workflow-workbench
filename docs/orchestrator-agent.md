# 总控智能体 (Orchestrator Agent)

## 职责

总控智能体是工作流的“项目经理”。它的核心职责不是直接写代码，而是：
1. **规划 (Planning)**：根据当前进度决定下一步该做什么。
2. **审查 (Reviewing)**：在节点执行前检查上下文是否充足。
3. **约束 (Constraining)**：确保节点输出不违反已锁定的契约。
4. **决策 (Deciding)**：当出现冲突或缺失信息时，向用户反馈。

## 决策类型 (OrchestratorDecision)

- **run_node**: 上下文充足，契约无冲突，可以执行。
- **need_more_context**: 缺少必要的上下文（例如尝试生成后端代码但尚未定义数据库结构）。
- **contract_conflict**: 发现潜在的契约违背。
- **decompose_node**: 认为当前节点任务过重，建议进一步拆分。
- **stop_workflow**: 遇到无法自动解决的问题，暂停工作流。

## 总控运行流程

1. **构建上下文包**：提取所有相关 ProjectContext。
2. **总控决策**：调用总控模型（System Prompt 强化契约意识）。
3. **执行节点**：如果决策为 `run_node`，则带入上下文执行具体任务。
4. **结果提取**：从任务输出中提取新事实，更新 ProjectContext。
5. **一致性检查**：验证输出是否符合锁定契约。

## 如何处理 contract_conflict

当总控返回 `contract_conflict` 时，系统会标记该节点为 `failed`。用户需要：
1. 查看冲突原因。
2. 修改节点 Prompt 或输入。
3. 或者解锁契约并进行合法的变更。
