import * as vscode from 'vscode';
import { WorkbenchClient, ExternalEvent, getConfig, isConfigured } from '../api/workbenchClient';

export class EventTreeItem extends vscode.TreeItem {
  constructor(
    public readonly label: string,
    public readonly collapsibleState: vscode.TreeItemCollapsibleState,
    public readonly eventType: string,
    public readonly event?: ExternalEvent,
  ) {
    super(label, collapsibleState);
    this.contextValue = 'event';
  }
}

export class EventTreeProvider implements vscode.TreeDataProvider<EventTreeItem> {
  private _onDidChangeTreeData = new vscode.EventEmitter<EventTreeItem | undefined | void>();
  readonly onDidChangeTreeData = this._onDidChangeTreeData.event;

  private events: ExternalEvent[] = [];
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

  getTreeItem(element: EventTreeItem): vscode.TreeItem {
    return element;
  }

  async getChildren(element?: EventTreeItem): Promise<EventTreeItem[]> {
    if (element) {
      return [];
    }

    if (!isConfigured() || !this.client) {
      return [new EventTreeItem('未配置连接', vscode.TreeItemCollapsibleState.None, 'unconfigured')];
    }

    try {
      const cfg = getConfig();
      this.events = await this.client.listExternalEvents(cfg.workflowId);
    } catch (e: any) {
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

  private eventIcon(eventType: string): string {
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
