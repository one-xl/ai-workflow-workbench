import * as vscode from 'vscode';
import { WorkbenchClient, WorkflowState, WorkflowNode, getConfig, isConfigured } from '../api/workbenchClient';

export class WorkflowTreeItem extends vscode.TreeItem {
  constructor(
    public readonly label: string,
    public readonly collapsibleState: vscode.TreeItemCollapsibleState,
    public readonly itemType: string,
    public readonly data?: any,
  ) {
    super(label, collapsibleState);
    this.contextValue = itemType;
  }
}

export class WorkflowTreeProvider implements vscode.TreeDataProvider<WorkflowTreeItem> {
  private _onDidChangeTreeData = new vscode.EventEmitter<WorkflowTreeItem | undefined | void>();
  readonly onDidChangeTreeData = this._onDidChangeTreeData.event;

  private workflowState: WorkflowState | null = null;
  private nodes: WorkflowNode[] = [];
  private client: WorkbenchClient | null = null;

  constructor() {
    this.refreshConfig();
  }

  refreshConfig() {
    const cfg = getConfig();
    if (isConfigured()) {
      this.client = new WorkbenchClient(cfg.baseUrl, cfg.externalToken);
    } else {
      this.client = null;
    }
  }

  refresh(): void {
    this._onDidChangeTreeData.fire();
  }

  getTreeItem(element: WorkflowTreeItem): vscode.TreeItem {
    return element;
  }

  async getChildren(element?: WorkflowTreeItem): Promise<WorkflowTreeItem[]> {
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

  private async getRootItems(): Promise<WorkflowTreeItem[]> {
    if (!isConfigured()) {
      return [
        new WorkflowTreeItem('未配置连接', vscode.TreeItemCollapsibleState.None, 'unconfigured'),
        new WorkflowTreeItem('点击下方命令配置 Workbench 连接', vscode.TreeItemCollapsibleState.None, 'hint'),
      ];
    }

    try {
      await this.loadData();
    } catch (e: any) {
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

  private getWorkflowInfoItems(): WorkflowTreeItem[] {
    if (!this.workflowState) { return []; }
    const s = this.workflowState;
    const items: WorkflowTreeItem[] = [];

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

    const rwItem = new WorkflowTreeItem(
      s.external_control_read_only ? '只读模式' : '可写模式',
      vscode.TreeItemCollapsibleState.None,
      'info-field',
    );
    items.push(rwItem);

    return items;
  }

  private getNodeItems(): WorkflowTreeItem[] {
    return this.nodes.map((node) => {
      const icon = this.nodeStatusIcon(node.status);
      const dirtyMark = (node as any).input_dirty ? ' ⚠️' : '';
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
      if ((node as any).input_dirty) {
        tooltipLines.push(`⚠ 输入已变更: ${(node as any).dirty_reason || '需要重新检查'}`);
      }
      if ((node as any).blocked_reason) {
        tooltipLines.push(`🚫 阻塞: ${(node as any).blocked_reason}`);
      }
      item.tooltip = tooltipLines.join('\n');
      return item;
    });
  }

  private async loadData(): Promise<void> {
    if (!this.client) { return; }
    const cfg = getConfig();
    const [state, nodesResp] = await Promise.all([
      this.client.getWorkflowState(cfg.workflowId),
      this.client.listWorkflowNodes(cfg.workflowId),
    ]);
    this.workflowState = state;
    this.nodes = nodesResp.nodes;
  }

  private statusIcon(status: string): string {
    switch (status) {
      case 'completed': return '✅';
      case 'running': return '🔄';
      case 'failed': return '❌';
      case 'pending': return '⏳';
      default: return '📋';
    }
  }

  private nodeStatusIcon(status: string): string {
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
