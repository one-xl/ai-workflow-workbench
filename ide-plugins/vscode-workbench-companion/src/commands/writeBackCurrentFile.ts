import * as vscode from 'vscode';
import * as path from 'path';
import { WorkbenchClient, getConfig, isConfigured } from '../api/workbenchClient';

export async function writeBackCurrentFile(client: WorkbenchClient | null) {
  if (!isConfigured()) {
    vscode.window.showErrorMessage('请先配置 Workbench 连接（Base URL、Workflow ID、Token）');
    return;
  }

  const editor = vscode.window.activeTextEditor;
  if (!editor) {
    vscode.window.showErrorMessage('请先打开一个文件');
    return;
  }

  const cfg = getConfig();
  if (!client) {
    client = new WorkbenchClient(cfg.baseUrl, cfg.externalToken);
  }

  const document = editor.document;
  const content = document.getText();
  const fileName = path.basename(document.fileName);

  if (!content.trim()) {
    vscode.window.showErrorMessage('当前文件内容为空');
    return;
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
    placeHolder: '选择目标节点回写当前文件',
  });

  if (!picked) { return; }

  try {
    await client.writeNodeOutput(cfg.workflowId, String(picked.node.id), {
      output: `已回写文件 ${fileName} 作为 artifact`,
      output_summary: `当前文件 ${fileName} 已作为 code_file artifact 回写`,
      context_digest: '',
      generated_by: 'vscode-workbench-companion',
      executor_type: 'external_agent',
      executor_source: 'ide',
      external_executor_name: 'VS Code Companion',
      external_task_id: `vscode-file-${Date.now()}`,
      external_trace_id: `vscode-file-${Date.now()}`,
      artifacts: [
        {
          artifact_type: 'code_file',
          title: fileName,
          content_text: content,
          format: document.languageId || 'plain',
        },
      ],
    });
    vscode.window.showInformationMessage(`已将文件 ${fileName} 作为 artifact 回写到节点 #${picked.node.id} "${picked.node.title}"`);
    await client.reportEvent(cfg.workflowId, 'external_completed', `VS Code companion wrote file ${fileName} as artifact to node #${picked.node.id}`, picked.node.id, 100);
  } catch (e: any) {
    vscode.window.showErrorMessage(`回写失败: ${e.message}`);
  }
}
