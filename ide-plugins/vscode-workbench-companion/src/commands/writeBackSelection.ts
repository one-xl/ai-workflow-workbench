import * as vscode from 'vscode';
import { WorkbenchClient, getConfig, isConfigured } from '../api/workbenchClient';

export async function writeBackSelection(client: WorkbenchClient | null) {
  if (!isConfigured()) {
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

  const cfg = getConfig();
  if (!client) {
    client = new WorkbenchClient(cfg.baseUrl, cfg.externalToken);
  }

  // Get nodes for user to select target
  let nodes;
  try {
    const resp = await client.listWorkflowNodes(cfg.workflowId);
    nodes = resp.nodes;
  } catch (e: any) {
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

  if (!picked) { return; }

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
  } catch (e: any) {
    vscode.window.showErrorMessage(`回写失败: ${e.message}`);
  }
}
