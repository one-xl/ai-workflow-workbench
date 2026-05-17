# Demo 固定数据

## 推荐 Demo 场景：个人订阅管理系统

使用「个人订阅管理系统」作为 vibe coding demo，因为它：
- 需求清晰（CRUD + 订阅周期管理）
- 涉及前后端（可以展示契约锁定）
- 节点数量适中（4-6 个）
- 可以展示外部 Agent 回写代码

---

## 用户原始需求

```
构建一个个人订阅管理系统，支持：
1. 订阅列表展示（名称、价格、周期、状态）
2. 添加/编辑/删除订阅
3. 订阅到期提醒
4. 月度/年度费用统计
5. RESTful API + 简单前端页面
```

---

## 推荐节点列表

| 节点 | 类型 | 说明 | 状态 |
|------|------|------|------|
| 需求分析与拆解 | requirement_analysis | 分析需求，定义数据模型和 API 契约 | completed |
| API 契约定义 | contract_check | 锁定 API 路径、请求/响应字段 | completed |
| 后端实现 | code_generation | Go Gin + GORM 实现 CRUD API | pending (外部回写) |
| 前端实现 | code_generation | Vue 3 前端页面 | pending (外部回写) |
| 测试用例 | test_case_generation | 接口测试用例 | pending |
| 文档总结 | review_summary | README + API 文档 | pending |

---

## 推荐 artifact

### 外部 Agent 回写的 artifact

| 节点 | artifact_type | title | 内容摘要 |
|------|--------------|-------|---------|
| 后端实现 | code_file | subscription_handler.go | Go Gin handler，CRUD API |
| 后端实现 | code_file | subscription_model.go | GORM model 定义 |
| 后端实现 | api_doc | api_reference.md | RESTful API 文档 |
| 前端实现 | code_file | SubscriptionList.vue | Vue 3 列表页 |
| 前端实现 | code_file | SubscriptionForm.vue | Vue 3 表单组件 |
| 测试用例 | test_case | subscription_test.go | 接口测试 |
| 文档总结 | readme | README.md | 项目说明 |

---

## 推荐质量门禁检查点

| 检查项 | 预期结果 | 说明 |
|--------|---------|------|
| 节点完成 | 所有节点 completed 或 skipped | 不能有 pending/failed |
| 契约检查 | 无 critical/high 问题 | API 契约一致 |
| 危险命令 | 无 warning | 无 rm -rf 等危险命令 |
| 产物存在 | 有 code_file artifact | 代码已回写 |
| 交付状态 | packaged | 已打包交付 |

---

## 预期演示结果

1. **Web 画布**：6 个节点，依赖关系清晰
2. **外部回写**：external-agent-mock 或 VS Code 插件回写代码 artifact
3. **SSE 实时**：External Events 面板实时显示外部操作
4. **DeliveryCenter**：显示所有 artifact，可预览/下载
5. **Quality Gate**：检查通过或有可修复的问题
6. **导出**：JSON 格式包含完整工作流结构

---

## 备选场景

如果没有足够时间演示完整流程，可以使用模板库的离线演示模式：

1. 模板库 → 离线演示模式 → 导入「💻 Vibe Coding 项目开发」
2. 系统自动填充演示数据
3. 直接展示画布、节点详情、DeliveryCenter

这是最安全的演示方式，不需要模型连接。
