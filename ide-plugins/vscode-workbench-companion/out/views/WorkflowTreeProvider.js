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
exports.WorkflowTreeProvider = exports.WorkflowTreeItem = void 0;
const vscode = __importStar(require("vscode"));
const workbenchClient_1 = require("../api/workbenchClient");
class WorkflowTreeItem extends vscode.TreeItem {
    label;
    collapsibleState;
    itemType;
    data;
    constructor(label, collapsibleState, itemType, data) {
        super(label, collapsibleState);
        this.label = label;
        this.collapsibleState = collapsibleState;
        this.itemType = itemType;
        this.data = data;
        this.contextValue = itemType;
    }
}
exports.WorkflowTreeItem = WorkflowTreeItem;
class WorkflowTreeProvider {
    _onDidChangeTreeData = new vscode.EventEmitter();
    onDidChangeTreeData = this._onDidChangeTreeData.event;
    workflowState = null;
    nodes = [];
    client = null;
    constructor() {
        this.refreshConfig();
    }
    refreshConfig() {
        const cfg = (0, workbenchClient_1.getConfig)();
        if ((0, workbenchClient_1.isConfigured)()) {
            this.client = new workbenchClient_1.WorkbenchClient(cfg.baseUrl, cfg.externalToken);
        }
        else {
            this.client = null;
        }
    }
    refresh() {
        this._onDidChangeTreeData.fire();
    }
    getTreeItem(element) {
        return element;
    }
    async getChildren(element) {
        if (!element) {
            return this.getRootItems();
        }
        if (element.itemType === 'workflow-info') {
            return this.getWorkflowInfoItems();
        }
        if (element.itemType === 'nodes-header') {
            return this.getNodeItems();
        }
        return [];
    }
    async getRootItems() {
        if (!(0, workbenchClient_1.isConfigured)()) {
            return [
                new WorkflowTreeItem('未配置连接', vscode.TreeItemCollapsibleState.None, 'unconfigured'),
                new WorkflowTreeItem('点击下方命令配置 Workbench 连接', vscode.TreeItemCollapsibleState.None, 'hint'),
            ];
        }
        try {
            await this.loadData();
        }
        catch (e) {
            return [
                new WorkflowTreeItem(`连接失败: ${e.message}`, vscode.TreeItemCollapsibleState.None, 'error'),
                new WorkflowTreeItem('检查 Base URL 和 Token 配置', vscode.TreeItemCollapsibleState.None, 'hint'),
            ];
        }
        if (!this.workflowState) {
            return [new WorkflowTreeItem('无法加载工作流状态', vscode.TreeItemCollapsibleState.None, 'error')];
        }
        return [
            new WorkflowTreeItem('工作流信息', vscode.TreeItemCollapsibleState.Expanded, 'workflow-info'),
            new WorkflowTreeItem(`节点 (${this.nodes.length})`, vscode.TreeItemCollapsibleState.Expanded, 'nodes-header'),
        ];
    }
    getWorkflowInfoItems() {
        if (!this.workflowState) {
            return [];
        }
        const s = this.workflowState;
        const items = [];
        const statusIcon = this.statusIcon(s.status);
        items.push(new WorkflowTreeItem(`${statusIcon} ${s.title}`, vscode.TreeItemCollapsibleState.None, 'info-title'));
        items.push(new WorkflowTreeItem(`状态: ${s.status}`, vscode.TreeItemCollapsibleState.None, 'info-field'));
        items.push(new WorkflowTreeItem(`进度: ${s.progress}%`, vscode.TreeItemCollapsibleState.None, 'info-field'));
        items.push(new WorkflowTreeItem(`控制模式: ${s.control_mode}`, vscode.TreeItemCollapsibleState.None, 'info-field'));
        if (s.delivery_status) {
            items.push(new WorkflowTreeItem(`交付状态: ${s.delivery_status}`, vscode.TreeItemCollapsibleState.None, 'info-field'));
        }
        if (s.external_orchestrator_name) {
            items.push(new WorkflowTreeItem(`外部总控: ${s.external_orchestrator_name}`, vscode.TreeItemCollapsibleState.None, 'info-field'));
        }
        const rwItem = new WorkflowTreeItem(s.external_control_read_only ? '只读模式' : '可写模式', vscode.TreeItemCollapsibleState.None, 'info-field');
        items.push(rwItem);
        return items;
    }
    getNodeItems() {
        return this.nodes.map((node) => {
            const icon = this.nodeStatusIcon(node.status);
            const dirtyMark = node.input_dirty ? ' ⚠️' : '';
            const label = `${icon} #${node.id} ${node.title}${dirtyMark} [${node.status}]`;
            const item = new WorkflowTreeItem(label, vscode.TreeItemCollapsibleState.None, 'node', node);
            item.description = `${node.node_type} · ${node.executor_type}`;
            const tooltipLines = [
                `ID: ${node.id}`,
                `类型: ${node.node_type}`,
                `状态: ${node.status}`,
                `执行器: ${node.executor_type}`,
                `契约: ${node.contract_check_status}`,
            ];
            if (node.input_dirty) {
                tooltipLines.push(`⚠ 输入已变更: ${node.dirty_reason || '需要重新检查'}`);
            }
            if (node.blocked_reason) {
                tooltipLines.push(`🚫 阻塞: ${node.blocked_reason}`);
            }
            item.tooltip = tooltipLines.join('\n');
            return item;
        });
    }
    async loadData() {
        if (!this.client) {
            return;
        }
        const cfg = (0, workbenchClient_1.getConfig)();
        const [state, nodesResp] = await Promise.all([
            this.client.getWorkflowState(cfg.workflowId),
            this.client.listWorkflowNodes(cfg.workflowId),
        ]);
        this.workflowState = state;
        this.nodes = nodesResp.nodes;
    }
    statusIcon(status) {
        switch (status) {
            case 'completed': return '✅';
            case 'running': return '🔄';
            case 'failed': return '❌';
            case 'pending': return '⏳';
            default: return '📋';
        }
    }
    nodeStatusIcon(status) {
        switch (status) {
            case 'completed': return '✅';
            case 'running': return '🔄';
            case 'failed': return '❌';
            case 'skipped': return '⏭️';
            case 'pending': return '⏳';
            default: return '📋';
        }
    }
}
exports.WorkflowTreeProvider = WorkflowTreeProvider;
//# sourceMappingURL=WorkflowTreeProvider.js.map