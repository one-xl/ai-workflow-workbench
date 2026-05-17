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
exports.EventTreeProvider = exports.EventTreeItem = void 0;
const vscode = __importStar(require("vscode"));
const workbenchClient_1 = require("../api/workbenchClient");
class EventTreeItem extends vscode.TreeItem {
    label;
    collapsibleState;
    eventType;
    event;
    constructor(label, collapsibleState, eventType, event) {
        super(label, collapsibleState);
        this.label = label;
        this.collapsibleState = collapsibleState;
        this.eventType = eventType;
        this.event = event;
        this.contextValue = 'event';
    }
}
exports.EventTreeItem = EventTreeItem;
class EventTreeProvider {
    _onDidChangeTreeData = new vscode.EventEmitter();
    onDidChangeTreeData = this._onDidChangeTreeData.event;
    events = [];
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
        if (element) {
            return [];
        }
        if (!(0, workbenchClient_1.isConfigured)() || !this.client) {
            return [new EventTreeItem('未配置连接', vscode.TreeItemCollapsibleState.None, 'unconfigured')];
        }
        try {
            const cfg = (0, workbenchClient_1.getConfig)();
            this.events = await this.client.listExternalEvents(cfg.workflowId);
        }
        catch (e) {
            return [new EventTreeItem(`加载失败: ${e.message}`, vscode.TreeItemCollapsibleState.None, 'error')];
        }
        if (this.events.length === 0) {
            return [new EventTreeItem('暂无外部事件', vscode.TreeItemCollapsibleState.None, 'empty')];
        }
        return this.events.slice(0, 50).map((evt) => {
            const icon = this.eventIcon(evt.event_type);
            const time = evt.created_at ? new Date(evt.created_at).toLocaleTimeString() : '';
            const label = `${icon} [${time}] ${evt.event_type}`;
            const item = new EventTreeItem(label, vscode.TreeItemCollapsibleState.None, evt.event_type, evt);
            item.description = evt.node_id ? `node #${evt.node_id}` : '';
            item.tooltip = [
                `类型: ${evt.event_type}`,
                `消息: ${evt.message}`,
                evt.node_id ? `节点: #${evt.node_id}` : '',
                evt.external_trace_id ? `Trace: ${evt.external_trace_id}` : '',
                `时间: ${evt.created_at}`,
            ].filter(Boolean).join('\n');
            return item;
        });
    }
    eventIcon(eventType) {
        if (eventType.includes('rejected') || eventType.includes('error') || eventType.includes('failed')) {
            return '🔴';
        }
        if (eventType.includes('warning')) {
            return '🟡';
        }
        if (eventType.includes('completed') || eventType.includes('success')) {
            return '🟢';
        }
        return '🔵';
    }
}
exports.EventTreeProvider = EventTreeProvider;
//# sourceMappingURL=EventTreeProvider.js.map