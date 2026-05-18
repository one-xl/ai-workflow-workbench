import * as vscode from 'vscode';
import { WorkbenchClient, getConfig, isConfigured } from './api/workbenchClient';
import { WorkflowTreeProvider } from './views/WorkflowTreeProvider';
import { EventTreeProvider } from './views/EventTreeProvider';
import { writeBackSelection } from './commands/writeBackSelection';
import { writeBackCurrentFile } from './commands/writeBackCurrentFile';

let workflowTreeProvider: WorkflowTreeProvider;
let eventTreeProvider: EventTreeProvider;
let refreshTimer: ReturnType<typeof setInterval> | null = null;

export function activate(context: vscode.ExtensionContext) {
  // Register tree providers
  workflowTreeProvider = new WorkflowTreeProvider();
  eventTreeProvider = new EventTreeProvider();

  context.subscriptions.push(
    vscode.window.registerTreeDataProvider('workflowState', workflowTreeProvider),
    vscode.window.registerTreeDataProvider('externalEvents', eventTreeProvider),
  );

  // Register commands
  context.subscriptions.push(
    vscode.commands.registerCommand('workbenchCompanion.refresh', () => {
      workflowTreeProvider.refresh();
      eventTreeProvider.refresh();
      vscode.window.showInformationMessage('AI Workbench: 已刷新');
    }),

    vscode.commands.registerCommand('workbenchCompanion.openWebCanvas', () => {
      const cfg = getConfig();
      if (!cfg.workflowId) {
        vscode.window.showErrorMessage('请先配置 Workflow ID');
        return;
      }
      const url = `${cfg.baseUrl}/workflows/${cfg.workflowId}`;
      vscode.env.openExternal(vscode.Uri.parse(url));
    }),

    vscode.commands.registerCommand('workbenchCompanion.writeSelection', async () => {
      const cfg = getConfig();
      const client = isConfigured() ? new WorkbenchClient(cfg.baseUrl, cfg.externalToken) : null;
      await writeBackSelection(client);
      workflowTreeProvider.refresh();
      eventTreeProvider.refresh();
    }),

    vscode.commands.registerCommand('workbenchCompanion.writeCurrentFile', async () => {
      const cfg = getConfig();
      const client = isConfigured() ? new WorkbenchClient(cfg.baseUrl, cfg.externalToken) : null;
      await writeBackCurrentFile(client);
      workflowTreeProvider.refresh();
      eventTreeProvider.refresh();
    }),

    vscode.commands.registerCommand('workbenchCompanion.packageDelivery', async () => {
      if (!isConfigured()) {
        vscode.window.showErrorMessage('请先配置 Workbench 连接');
        return;
      }
      const cfg = getConfig();
      const client = new WorkbenchClient(cfg.baseUrl, cfg.externalToken);
      try {
        await client.packageDelivery(cfg.workflowId);
        vscode.window.showInformationMessage('AI Workbench: 交付打包已触发');
        workflowTreeProvider.refresh();
      } catch (e: any) {
        vscode.window.showErrorMessage(`打包失败: ${e.message}`);
      }
    }),

    vscode.commands.registerCommand('workbenchCompanion.showQualityGate', async () => {
      if (!isConfigured()) {
        vscode.window.showErrorMessage('请先配置 Workbench 连接');
        return;
      }
      const cfg = getConfig();
      const client = new WorkbenchClient(cfg.baseUrl, cfg.externalToken);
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
        vscode.window.showInformationMessage(
          `质量门禁: ${statusLabel}\n问题数: ${result.issue_count}\n${issueList}`,
          { modal: true },
        );
      } catch (e: any) {
        vscode.window.showErrorMessage(`获取质量门禁失败: ${e.message}`);
      }
    }),

    vscode.commands.registerCommand('workbenchCompanion.reportEvent', async () => {
      if (!isConfigured()) {
        vscode.window.showErrorMessage('请先配置 Workbench 连接');
        return;
      }

      const eventType = await vscode.window.showQuickPick(
        ['external_progress', 'external_completed', 'external_failed', 'external_waiting'],
        { placeHolder: '选择事件类型' },
      );
      if (!eventType) { return; }

      const message = await vscode.window.showInputBox({
        prompt: '输入事件消息',
        placeHolder: '例如: 正在生成代码...',
      });
      if (!message) { return; }

      const cfg = getConfig();
      const client = new WorkbenchClient(cfg.baseUrl, cfg.externalToken);
      try {
        await client.reportEvent(cfg.workflowId, eventType, message, undefined, eventType === 'external_completed' ? 100 : 50);
        vscode.window.showInformationMessage(`AI Workbench: 事件 ${eventType} 已上报`);
        eventTreeProvider.refresh();
      } catch (e: any) {
        vscode.window.showErrorMessage(`上报失败: ${e.message}`);
      }
    }),

    vscode.commands.registerCommand('aiWorkflowWorkbench.createFromPrompt', async () => {
      vscode.window.showInformationMessage('AI Workbench: Create Workflow from Prompt — not yet implemented');
    }),

    vscode.commands.registerCommand('aiWorkflowWorkbench.reportProgress', async () => {
      vscode.window.showInformationMessage('AI Workbench: Report Progress — not yet implemented');
    }),

    vscode.commands.registerCommand('aiWorkflowWorkbench.completeNode', async () => {
      vscode.window.showInformationMessage('AI Workbench: Complete Node — not yet implemented');
    }),

    vscode.commands.registerCommand('aiWorkflowWorkbench.openStatusOverview', async () => {
      vscode.window.showInformationMessage('AI Workbench: Open Status Overview — not yet implemented');
    }),

    vscode.commands.registerCommand('aiWorkflowWorkbench.openFullCanvas', async () => {
      vscode.window.showInformationMessage('AI Workbench: Open Full Canvas — not yet implemented');
    }),

    vscode.commands.registerCommand('aiWorkflowWorkbench.generateAgentPrompt', async () => {
      vscode.window.showInformationMessage('Generate Agent Prompt - use Web UI');
    }),

    vscode.commands.registerCommand('aiWorkflowWorkbench.createConnectionCode', async () => {
      vscode.window.showInformationMessage('Create Connection Code - use Web UI');
    }),

    vscode.commands.registerCommand('aiWorkflowWorkbench.exchangeConnectionCode', async () => {
      const code = await vscode.window.showInputBox({
        prompt: 'Enter connection code',
        placeHolder: 'e.g. ABC123',
      });
      if (!code) { return; }
      vscode.window.showInformationMessage(`Exchange Connection Code: ${code} — use Web UI`);
    }),

    vscode.commands.registerCommand('workbenchCompanion.configure', async () => {
      const baseUrl = await vscode.window.showInputBox({
        prompt: 'Workbench Base URL',
        value: getConfig().baseUrl,
        placeHolder: 'http://localhost:8080',
      });
      if (baseUrl === undefined) { return; }

      const workflowId = await vscode.window.showInputBox({
        prompt: 'Workflow ID',
        value: getConfig().workflowId,
        placeHolder: '1',
      });
      if (workflowId === undefined) { return; }

      const externalToken = await vscode.window.showInputBox({
        prompt: 'External Control Token',
        value: '',
        password: true,
        placeHolder: '从 Workbench Web UI 生成的 external control token',
      });
      if (externalToken === undefined) { return; }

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
    }),
  );

  // Setup auto-refresh
  setupAutoRefresh(context);

  // Check initial configuration
  if (!isConfigured()) {
    vscode.window.showInformationMessage(
      'AI Workbench Companion: 请配置 Workbench 连接。点击侧边栏设置按钮或运行 "AI Workbench: Configure Connection"',
    );
  }
}

function setupAutoRefresh(context: vscode.ExtensionContext) {
  if (refreshTimer) {
    clearInterval(refreshTimer);
    refreshTimer = null;
  }

  const cfg = getConfig();
  if (cfg.autoRefreshIntervalSeconds > 0 && isConfigured()) {
    refreshTimer = setInterval(() => {
      workflowTreeProvider.refresh();
      eventTreeProvider.refresh();
    }, cfg.autoRefreshIntervalSeconds * 1000);
  }
}

export function deactivate() {
  if (refreshTimer) {
    clearInterval(refreshTimer);
    refreshTimer = null;
  }
}
