# Demo 检查清单

演示前逐项检查，确保演示顺利进行。

---

## 基础环境

| # | 检查项 | 状态 | 备注 |
|---|--------|------|------|
| 1 | Go 1.22+ 已安装 | ☐ | `go version` |
| 2 | Node.js 18+ 已安装 | ☐ | `node --version` |
| 3 | VS Code 已安装 | ☐ | 用于插件演示 |
| 4 | 数据库可用 | ☐ | SQLite 默认，无需额外配置 |

## 服务启动

| # | 检查项 | 状态 | 备注 |
|---|--------|------|------|
| 5 | 后端已启动 | ☐ | `curl http://localhost:8080/health` 返回 200 |
| 6 | 前端已启动 | ☐ | 浏览器打开 http://localhost:5173 可访问 |
| 7 | 前端可登录 | ☐ | 使用 local/local 或已注册账号登录成功 |
| 8 | Demo 模板可用 | ☐ | 模板库中「Vibe Coding 项目开发」可导入 |

## External Agent Mock

| # | 检查项 | 状态 | 备注 |
|---|--------|------|------|
| 9 | external-agent-mock 已构建 | ☐ | `cd tools/external-agent-mock && go build .` |
| 10 | mock 模式可用 | ☐ | `./external-agent-mock state -base-url http://localhost:8080 -workflow-id 1 -token <token>` 返回数据 |
| 11 | MiMo 模式可用（可选） | ☐ | `MIMO_API_KEY` 已设置，模型可达 |

## Token 与权限

| # | 检查项 | 状态 | 备注 |
|---|--------|------|------|
| 12 | 已生成 external token | ☐ | Web UI → 工作流 → Generate token |
| 13 | Token scopes 足够 | ☐ | 至少包含：read_state, read_nodes, write_output, write_artifact, trigger_delivery |
| 14 | Token 未过期 | ☐ | 检查 expires_at |
| 15 | Token 非只读 | ☐ | 确保 read_only = false |

## VS Code 插件

| # | 检查项 | 状态 | 备注 |
|---|--------|------|------|
| 16 | 插件已编译 | ☐ | `cd ide-plugins/vscode-workbench-companion && npm install && npm run compile` |
| 17 | Extension Development Host 可启动 | ☐ | F5 启动，侧边栏出现「AI Workbench」 |
| 18 | 插件已连接 Workbench | ☐ | Configure Connection 后，Workflow 状态树显示数据 |
| 19 | 插件可回写 | ☐ | Write Selection / Write Current File 命令可用 |

## SSE 实时推送

| # | 检查项 | 状态 | 备注 |
|---|--------|------|------|
| 20 | SSE 连接正常 | ☐ | Web 画布右上角显示 SSE 状态 |
| 21 | 外部事件可推送 | ☐ | external-agent-mock 执行后，External Events 面板实时更新 |

## DeliveryCenter

| # | 检查项 | 状态 | 备注 |
|---|--------|------|------|
| 22 | DeliveryCenter 有 artifact | ☐ | 外部回写后，交付中心标签页显示产物 |
| 23 | Artifact 预览可用 | ☐ | 代码文件可预览，文档可渲染 |
| 24 | Artifact 下载可用 | ☐ | 点击下载按钮可获取文件 |

## Quality Gate

| # | 检查项 | 状态 | 备注 |
|---|--------|------|------|
| 25 | Quality Gate 可运行 | ☐ | 右侧面板 → 质量门禁 → 运行质量门禁 |
| 26 | 质量门禁结果可显示 | ☐ | pass/fail/force_passed 状态正确显示 |
| 27 | 强制通过可用 | ☐ | 输入原因后可强制通过 |

## 版本回滚

| # | 检查项 | 状态 | 备注 |
|---|--------|------|------|
| 28 | 节点有版本历史 | ☐ | 节点详情 → 历史版本 → 显示版本列表 |
| 29 | 回滚可用 | ☐ | 选择旧版本 → 回滚 → output 恢复 |

## 导出

| # | 检查项 | 状态 | 备注 |
|---|--------|------|------|
| 30 | Markdown 导出可用 | ☐ | 导出结果 → Markdown → 下载文件 |
| 31 | JSON 导出可用 | ☐ | 导出结果 → JSON → 下载文件 |

## 演示文稿

| # | 检查项 | 状态 | 备注 |
|---|--------|------|------|
| 32 | Demo 脚本已阅读 | ☐ | docs/demo-script.md |
| 33 | Demo 数据已准备 | ☐ | docs/demo-data.md |
| 34 | 演示时间控制在 15 分钟内 | ☐ | |
| 35 | 备选方案已准备 | ☐ | 无 MiMo Key 时使用 mock 模式 |

---

## 快速验证脚本

```bash
# 1. 检查后端
curl -s http://localhost:8080/health

# 2. 检查前端
curl -s http://localhost:5173 | head -5

# 3. 检查 external-agent-mock
cd tools/external-agent-mock && ./external-agent-mock state -base-url http://localhost:8080 -workflow-id 1 -token <token>

# 4. 检查 VS Code 插件
cd ide-plugins/vscode-workbench-companion && ls out/extension.js

# 5. 检查 Quality Gate
curl -s http://localhost:8080/api/workflows/1/quality-gate/latest -H "Authorization: Bearer <jwt>"
```
