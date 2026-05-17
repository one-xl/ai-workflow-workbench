import * as vscode from 'vscode';
import { ExternalEvent } from '../api/workbenchClient';
export declare class EventTreeItem extends vscode.TreeItem {
    readonly label: string;
    readonly collapsibleState: vscode.TreeItemCollapsibleState;
    readonly eventType: string;
    readonly event?: ExternalEvent | undefined;
    constructor(label: string, collapsibleState: vscode.TreeItemCollapsibleState, eventType: string, event?: ExternalEvent | undefined);
}
export declare class EventTreeProvider implements vscode.TreeDataProvider<EventTreeItem> {
    private _onDidChangeTreeData;
    readonly onDidChangeTreeData: vscode.Event<void | EventTreeItem | undefined>;
    private events;
    private client;
    constructor();
    refreshConfig(): void;
    refresh(): void;
    getTreeItem(element: EventTreeItem): vscode.TreeItem;
    getChildren(element?: EventTreeItem): Promise<EventTreeItem[]>;
    private eventIcon;
}
//# sourceMappingURL=EventTreeProvider.d.ts.map