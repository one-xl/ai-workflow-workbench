"use strict";
var __createBinding = (this && this.__createBinding) || (Object.create ? (function(o, m, k, k2) {
    if (k2 === undefined) k2 = k;
    var desc = Object.getOwnPropertyDescriptor(m, k);
    if (!desc || ("get" in desc ? !m.__esModule : desc.writable || desc.configurable)) {
      desc = { enumerable: true, get: function() { return m[k]; } };
    }
    Object.defineProperty(o, k2, desc);
}) : (function(o, m, k, k2) {
    if (k2 === undefined) k2 = k;
    o[k2] = m[k];
}));
var __setModuleDefault = (this && this.__setModuleDefault) || (Object.create ? (function(o, v) {
    Object.defineProperty(o, "default", { enumerable: true, value: v });
}) : function(o, v) {
    o["default"] = v;
});
var __importStar = (this && this.__importStar) || (function () {
    var ownKeys = function(o) {
        ownKeys = Object.getOwnPropertyNames || function (o) {
            var ar = [];
            for (var k in o) if (Object.prototype.hasOwnProperty.call(o, k)) ar[ar.length] = k;
            return ar;
        };
        return ownKeys(o);
    };
    return function (mod) {
        if (mod && mod.__esModule) return mod;
        var result = {};
        if (mod != null) for (var k = ownKeys(mod), i = 0; i < k.length; i++) if (k[i] !== "default") __createBinding(result, mod, k[i]);
        __setModuleDefault(result, mod);
        return result;
    };
})();
Object.defineProperty(exports, "__esModule", { value: true });
exports.writeBackSelection = writeBackSelection;
const vscode = __importStar(require("vscode"));
const workbenchClient_1 = require("../api/workbenchClient");
async function writeBackSelection(client) {
    if (!(0, workbenchClient_1.isConfigured)()) {
        vscode.window.showErrorMessage('请先配置 Workbench 连接（Base URL、Workflow ID、Token）');
        return;
    }
    const editor = vscode.window.activeTextEditor;
    if (!editor) {
        vscode.window.showErrorMessage('请先在编辑器中选中文本');
        return;
    }
    const selection = editor.document.getText(editor.selection);
    if (!selection.trim()) {
        vscode.window.showErrorMessage('选中文本为空');
        return;
    }
    const cfg = (0, workbenchClient_1.getConfig)();
    if (!client) {
        client = new workbenchClient_1.WorkbenchClient(cfg.baseUrl, cfg.externalToken);
    }
    // Get nodes for user to select target
    let nodes;
    try {
        const resp = await client.listWorkflowNodes(cfg.workflowId);
        nodes = resp.nodes;
    }
    catch (e) {
        vscode.window.showErrorMessage(`获取节点列表失败: ${e.message}`);
        return;
    }
    if (!nodes || nodes.length === 0) {
        vscode.window.showErrorMessage('工作流中没有节点');
        return;
    }
    const items = nodes.map((n) => ({
        label: `#${n.id} ${n.title} [${n.status}]`,
        description: `${n.node_type} · ${n.executor_type}`,
        node: n,
    }));
    const picked = await vscode.window.showQuickPick(items, {
        placeHolder: '选择目标节点回写选中文本',
    });
    if (!picked) {
        return;
    }
    const summary = selection.length > 180 ? selection.substring(0, 180) + '...' : selection;
    try {
        await client.writeNodeOutput(cfg.workflowId, String(picked.node.id), {
            output: selection,
            output_summary: summary,
            context_digest: '',
            generated_by: 'vscode-workbench-companion',
            executor_type: 'external_agent',
            executor_source: 'ide',
            external_executor_name: 'VS Code Companion',
            external_task_id: `vscode-${Date.now()}`,
            external_trace_id: `vscode-${Date.now()}`,
            artifacts: [],
        });
        vscode.window.showInformationMessage(`已回写选中文本到节点 #${picked.node.id} "${picked.node.title}"`);
        await client.reportEvent(cfg.workflowId, 'external_completed', `VS Code companion wrote selection to node #${picked.node.id}`, picked.node.id, 100);
    }
    catch (e) {
        vscode.window.showErrorMessage(`回写失败: ${e.message}`);
    }
}
//# sourceMappingURL=writeBackSelection.js.map