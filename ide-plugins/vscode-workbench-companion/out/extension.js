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
exports.activate = activate;
exports.deactivate = deactivate;
const vscode = __importStar(require("vscode"));
const workbenchClient_1 = require("./api/workbenchClient");
const WorkflowTreeProvider_1 = require("./views/WorkflowTreeProvider");
const EventTreeProvider_1 = require("./views/EventTreeProvider");
const writeBackSelection_1 = require("./commands/writeBackSelection");
const writeBackCurrentFile_1 = require("./commands/writeBackCurrentFile");
let workflowTreeProvider;
let eventTreeProvider;
let refreshTimer = null;
function activate(context) {
    // Register tree providers
    workflowTreeProvider = new WorkflowTreeProvider_1.WorkflowTreeProvider();
    eventTreeProvider = new EventTreeProvider_1.EventTreeProvider();
    context.subscriptions.push(vscode.window.registerTreeDataProvider('workflowState', workflowTreeProvider), vscode.window.registerTreeDataProvider('externalEvents', eventTreeProvider));
    // Register commands
    context.subscriptions.push(vscode.commands.registerCommand('workbenchCompanion.refresh', () => {
        workflowTreeProvider.refresh();
        eventTreeProvider.refresh();
        vscode.window.showInformationMessage('AI Workbench: 已刷新');
    }), vscode.commands.registerCommand('workbenchCompanion.openWebCanvas', () => {
        const cfg = (0, workbenchClient_1.getConfig)();
        if (!cfg.workflowId) {
            vscode.window.showErrorMessage('请先配置 Workflow ID');
            return;
        }
        const url = `${cfg.baseUrl}/workflows/${cfg.workflowId}`;
        vscode.env.openExternal(vscode.Uri.parse(url));
    }), vscode.commands.registerCommand('workbenchCompanion.writeSelection', async () => {
        const cfg = (0, workbenchClient_1.getConfig)();
        const client = (0, workbenchClient_1.isConfigured)() ? new workbenchClient_1.WorkbenchClient(cfg.baseUrl, cfg.externalToken) : null;
        await (0, writeBackSelection_1.writeBackSelection)(client);
        workflowTreeProvider.refresh();
        eventTreeProvider.refresh();
    }), vscode.commands.registerCommand('workbenchCompanion.writeCurrentFile', async () => {
        const cfg = (0, workbenchClient_1.getConfig)();
        const client = (0, workbenchClient_1.isConfigured)() ? new workbenchClient_1.WorkbenchClient(cfg.baseUrl, cfg.externalToken) : null;
        await (0, writeBackCurrentFile_1.writeBackCurrentFile)(client);
        workflowTreeProvider.refresh();
        eventTreeProvider.refresh();
    }), vscode.commands.registerCommand('workbenchCompanion.packageDelivery', async () => {
        if (!(0, workbenchClient_1.isConfigured)()) {
            vscode.window.showErrorMessage('请先配置 Workbench 连接');
            return;
        }
        const cfg = (0, workbenchClient_1.getConfig)();
        const client = new workbenchClient_1.WorkbenchClient(cfg.baseUrl, cfg.externalToken);
        try {
            await client.packageDelivery(cfg.workflowId);
            vscode.window.showInformationMessage('AI Workbench: 交付打包已触发');
            workflowTreeProvider.refresh();
        }
        catch (e) {
            vscode.window.showErrorMessage(`打包失败: ${e.message}`);
        }
    }), vscode.commands.registerCommand('workbenchCompanion.showQualityGate', async () => {
        if (!(0, workbenchClient_1.isConfigured)()) {
            vscode.window.showErrorMessage('请先配置 Workbench 连接');
            return;
        }
        const cfg = (0, workbenchClient_1.getConfig)();
        const client = new workbenchClient_1.WorkbenchClient(cfg.baseUrl, cfg.externalToken);
        try {
            const { result, issues } = await client.getLatestQualityGate(cfg.workflowId);
            if (!result) {
                vscode.window.showInformationMessage('尚无质量门禁结果，请先运行质量门禁');
                return;
            }
            const statusLabel = result.status === 'pass' ? '✅ 通过' : result.status === 'force_passed' ? '⚠️ 强制通过' : '❌ 未通过';
            const issueList = issues.length > 0
                ? issues.map((i) => `  [${i.severity}] ${i.title}`).join('\n')
                : '  无问题';
            vscode.window.showInformationMessage(`质量门禁: ${statusLabel}\n问题数: ${result.issue_count}\n${issueList}`, { modal: true });
        }
        catch (e) {
            vscode.window.showErrorMessage(`获取质量门禁失败: ${e.message}`);
        }
    }), vscode.commands.registerCommand('workbenchCompanion.reportEvent', async () => {
        if (!(0, workbenchClient_1.isConfigured)()) {
            vscode.window.showErrorMessage('请先配置 Workbench 连接');
            return;
        }
        const eventType = await vscode.window.showQuickPick(['external_progress', 'external_completed', 'external_failed', 'external_waiting'], { placeHolder: '选择事件类型' });
        if (!eventType) {
            return;
        }
        const message = await vscode.window.showInputBox({
            prompt: '输入事件消息',
            placeHolder: '例如: 正在生成代码...',
        });
        if (!message) {
            return;
        }
        const cfg = (0, workbenchClient_1.getConfig)();
        const client = new workbenchClient_1.WorkbenchClient(cfg.baseUrl, cfg.externalToken);
        try {
            await client.reportEvent(cfg.workflowId, eventType, message, undefined, eventType === 'external_completed' ? 100 : 50);
            vscode.window.showInformationMessage(`AI Workbench: 事件 ${eventType} 已上报`);
            eventTreeProvider.refresh();
        }
        catch (e) {
            vscode.window.showErrorMessage(`上报失败: ${e.message}`);
        }
    }), vscode.commands.registerCommand('aiWorkflowWorkbench.createFromPrompt', async () => {
        vscode.window.showInformationMessage('AI Workbench: Create Workflow from Prompt — not yet implemented');
    }), vscode.commands.registerCommand('aiWorkflowWorkbench.reportProgress', async () => {
        vscode.window.showInformationMessage('AI Workbench: Report Progress — not yet implemented');
    }), vscode.commands.registerCommand('aiWorkflowWorkbench.completeNode', async () => {
        vscode.window.showInformationMessage('AI Workbench: Complete Node — not yet implemented');
    }), vscode.commands.registerCommand('aiWorkflowWorkbench.openStatusOverview', async () => {
        vscode.window.showInformationMessage('AI Workbench: Open Status Overview — not yet implemented');
    }), vscode.commands.registerCommand('aiWorkflowWorkbench.openFullCanvas', async () => {
        vscode.window.showInformationMessage('AI Workbench: Open Full Canvas — not yet implemented');
    }), vscode.commands.registerCommand('aiWorkflowWorkbench.generateAgentPrompt', async () => {
        vscode.window.showInformationMessage('Generate Agent Prompt - use Web UI');
    }), vscode.commands.registerCommand('aiWorkflowWorkbench.createConnectionCode', async () => {
        vscode.window.showInformationMessage('Create Connection Code - use Web UI');
    }), vscode.commands.registerCommand('aiWorkflowWorkbench.exchangeConnectionCode', async () => {
        const code = await vscode.window.showInputBox({
            prompt: 'Enter connection code',
            placeHolder: 'e.g. ABC123',
        });
        if (!code) {
            return;
        }
        vscode.window.showInformationMessage(`Exchange Connection Code: ${code} — use Web UI`);
    }), vscode.commands.registerCommand('workbenchCompanion.configure', async () => {
        const baseUrl = await vscode.window.showInputBox({
            prompt: 'Workbench Base URL',
            value: (0, workbenchClient_1.getConfig)().baseUrl,
            placeHolder: 'http://localhost:8080',
        });
        if (baseUrl === undefined) {
            return;
        }
        const workflowId = await vscode.window.showInputBox({
            prompt: 'Workflow ID',
            value: (0, workbenchClient_1.getConfig)().workflowId,
            placeHolder: '1',
        });
        if (workflowId === undefined) {
            return;
        }
        const externalToken = await vscode.window.showInputBox({
            prompt: 'External Control Token',
            value: '',
            password: true,
            placeHolder: '从 Workbench Web UI 生成的 external control token',
        });
        if (externalToken === undefined) {
            return;
        }
        const cfg = vscode.workspace.getConfiguration('aiWorkflowWorkbench');
        await cfg.update('baseUrl', baseUrl, vscode.ConfigurationTarget.Global);
        await cfg.update('workflowId', workflowId, vscode.ConfigurationTarget.Global);
        await cfg.update('externalToken', externalToken, vscode.ConfigurationTarget.Global);
        workflowTreeProvider.refreshConfig();
        eventTreeProvider.refreshConfig();
        workflowTreeProvider.refresh();
        eventTreeProvider.refresh();
        setupAutoRefresh(context);
        vscode.window.showInformationMessage('AI Workbench: 连接已配置');
    }));
    // Setup auto-refresh
    setupAutoRefresh(context);
    // Check initial configuration
    if (!(0, workbenchClient_1.isConfigured)()) {
        vscode.window.showInformationMessage('AI Workbench Companion: 请配置 Workbench 连接。点击侧边栏设置按钮或运行 "AI Workbench: Configure Connection"');
    }
}
function setupAutoRefresh(context) {
    if (refreshTimer) {
        clearInterval(refreshTimer);
        refreshTimer = null;
    }
    const cfg = (0, workbenchClient_1.getConfig)();
    if (cfg.autoRefreshIntervalSeconds > 0 && (0, workbenchClient_1.isConfigured)()) {
        refreshTimer = setInterval(() => {
            workflowTreeProvider.refresh();
            eventTreeProvider.refresh();
        }, cfg.autoRefreshIntervalSeconds * 1000);
    }
}
function deactivate() {
    if (refreshTimer) {
        clearInterval(refreshTimer);
        refreshTimer = null;
    }
}
//# sourceMappingURL=extension.js.map