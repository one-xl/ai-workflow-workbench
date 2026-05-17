import * as vscode from 'vscode';
export declare class WorkflowTreeItem extends vscode.TreeItem {
    readonly label: string;
    readonly collapsibleState: vscode.TreeItemCollapsibleState;
    readonly itemType: string;
    readonly data?: any | undefined;
    constructor(label: string, collapsibleState: vscode.TreeItemCollapsibleState, itemType: string, data?: any | undefined);
}
export declare class WorkflowTreeProvider implements vscode.TreeDataProvider<WorkflowTreeItem> {
    private _onDidChangeTreeData;
    readonly onDidChangeTreeData: vscode.Event<void | WorkflowTreeItem | undefined>;
    private workflowState;
    private nodes;
    private client;
    constructor();
    refreshConfig(): void;
    refresh(): void;
    getTreeItem(element: WorkflowTreeItem): vscode.TreeItem;
    getChildren(element?: WorkflowTreeItem): Promise<WorkflowTreeItem[]>;
    private getRootItems;
    private getWorkflowInfoItems;
    private getNodeItems;
    private loadData;
    private statusIcon;
    private nodeStatusIcon;
}
//# sourceMappingURL=WorkflowTreeProvider.d.ts.map