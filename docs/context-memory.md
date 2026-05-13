# 结构化上下文记忆 (Project Context Memory)

## 为什么需要结构化上下文记忆？

在复杂的 AI 工作流执行过程中，传统的“聊天历史”模式容易出现以下问题：
1. **上下文漂移**：随着节点执行增多，AI 可能会忘记最初的命名规范或技术选型。
2. **字段不一致**：后端生成的 JSON 字段与前端调用的不一致。
3. **API 路径偏移**：多个节点生成的 API 路径不统一（例如 `/api/user` vs `/api/users`）。
4. **数据库结构脱节**：代码生成的结构体与数据库表结构对不上。

通过**结构化上下文记忆**，我们将项目中的“关键事实”提取出来，以结构化的形式保存，并强制 AI 在执行新任务前读取这些事实。

## ProjectContext 核心字段

- **workflow_id**: 所属工作流。
- **context_type**: 上下文类型（如 `api_contract`, `database_schema`, `naming_rule`）。
- **scope**: 作用域（`global`, `backend`, `frontend` 等）。
- **key**: 键名（如 `user_login_api`）。
- **value_json**: 具体的结构化内容。
- **is_locked**: 是否锁定。一旦锁定，AI 节点不能擅自修改，修改必须由用户确认并提供原因。

## API 契约锁定

当一个 API 契约被定义并锁定后，所有后续的代码生成节点、前端调用节点都必须遵循该契约。
如果 AI 试图生成不符合契约的代码，总控智能体会拦截并报错。

## 渐进式披露机制 (Progressive Disclosure)

为了防止上下文过载和 Token 浪费，记忆库采用了渐进式披露机制。

### 披露层级 (Disclosure Levels)

- **Level 0: Minimal Context** (默认)：基础规则、当前节点信息、依赖节点摘要。
- **Level 1: Contract Summary**：相关 API、数据库结构的摘要，不包含具体字段。
- **Level 2: Focused Contract Detail**：指定 API 或数据库表的完整详情（按需获取）。
- **Level 3: Dependency Detail**：指定前置依赖节点的完整输出（按需获取）。
- **Level 4: Full Audit Context**：全量记忆，仅用于审计或 `contract_check` 节点。

### 敏感信息保护

系统在披露上下文前会自动识别并脱敏敏感字段（如 `api_key`, `token`, `password`），确保信息安全。
