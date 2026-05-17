import { computed, unref, type MaybeRef } from 'vue'
import type { Workflow, WorkflowNode } from '../types'

export interface WorkflowActionState {
  key: string
  label: string
  available: boolean
  reason?: string
  tone?: 'primary' | 'success' | 'warning' | 'danger' | 'info'
}

interface WorkflowActionInputs {
  workflow: MaybeRef<Workflow | undefined>
  selectedNode: MaybeRef<WorkflowNode | undefined>
  agentState?: MaybeRef<any>
  modelPlungerStatus?: MaybeRef<any>
  contextRequests?: MaybeRef<any[]>
  nodes?: MaybeRef<WorkflowNode[]>
}

const runningStatuses = ['running', 'canceling']

export function useWorkflowActions(inputs: WorkflowActionInputs) {
  const workflow = computed(() => unref(inputs.workflow))
  const selectedNode = computed(() => unref(inputs.selectedNode))
  const contextRequests = computed(() => unref(inputs.contextRequests) || [])
  const nodes = computed(() => unref(inputs.nodes) || [])
  const modelPlungerStatus = computed(() => unref(inputs.modelPlungerStatus))

  const isWorkflowRunning = computed(() => runningStatuses.includes(workflow.value?.status || ''))
  const isWaitingUser = computed(() => workflow.value?.status === 'waiting_user')
  const failedNodes = computed(() => nodes.value.filter(node => node.status === 'failed'))
  const pendingRequests = computed(() => contextRequests.value.filter(item => item.status === 'pending'))
  const modelPlungerAvailable = computed(() => modelPlungerStatus.value?.ok !== false)

  const actions = computed<Record<string, WorkflowActionState>>(() => {
    const node = selectedNode.value
    const nodeStatus = node?.status
    const contractStatus = node?.contract_check_status
    const hasNode = Boolean(node)

    const canRunNode = hasNode && nodeStatus !== 'running' && nodeStatus !== 'skipped'
    const canEditNode = hasNode && nodeStatus !== 'running'
    const hasFailedNodes = failedNodes.value.length > 0
    const hasPendingRequests = pendingRequests.value.length > 0

    return {
      runWorkflow: {
        key: 'runWorkflow',
        label: isWaitingUser.value ? '继续总控运行' : '总控运行',
        available: !isWorkflowRunning.value,
        reason: isWorkflowRunning.value ? '工作流正在运行' : undefined,
        tone: isWaitingUser.value ? 'warning' : 'primary'
      },
      cancelWorkflow: {
        key: 'cancelWorkflow',
        label: '暂停运行',
        available: isWorkflowRunning.value,
        reason: isWorkflowRunning.value ? undefined : '当前工作流未运行',
        tone: 'warning'
      },
      continueFailed: {
        key: 'continueFailed',
        label: '从失败节点继续',
        available: hasFailedNodes && !isWorkflowRunning.value,
        reason: hasFailedNodes ? undefined : '没有失败节点',
        tone: 'warning'
      },
      runNode: {
        key: 'runNode',
        label: nodeStatus === 'failed' || nodeStatus === 'canceled' ? '重试节点' : '运行当前节点',
        available: canRunNode,
        reason: hasNode ? (canRunNode ? undefined : '当前节点不可运行') : '请先选择节点',
        tone: nodeStatus === 'failed' ? 'danger' : 'primary'
      },
      orchestratorRunNode: {
        key: 'orchestratorRunNode',
        label: '通过总控 Agent 运行',
        available: canRunNode,
        reason: hasNode ? (canRunNode ? undefined : '当前节点不可运行') : '请先选择节点',
        tone: 'primary'
      },
      decomposeNode: {
        key: 'decomposeNode',
        label: '继续拆分',
        available: hasNode && nodeStatus !== 'running' && !node?.max_once_solvable,
        reason: hasNode ? (node?.max_once_solvable ? '该节点已标记为最小可执行单元' : undefined) : '请先选择节点',
        tone: 'info'
      },
      editPrompt: {
        key: 'editPrompt',
        label: '编辑 Prompt',
        available: canEditNode,
        reason: hasNode ? (canEditNode ? undefined : '运行中不可编辑') : '请先选择节点'
      },
      skipNode: {
        key: 'skipNode',
        label: '跳过节点',
        available: hasNode && !['running', 'completed', 'skipped'].includes(nodeStatus || ''),
        reason: hasNode ? undefined : '请先选择节点',
        tone: 'warning'
      },
      viewLogs: { key: 'viewLogs', label: '查看执行日志', available: true },
      viewModelCalls: { key: 'viewModelCalls', label: '查看模型调用', available: true },
      openModelPlunger: {
        key: 'openModelPlunger',
        label: '打开模型马桶塞',
        available: true,
        tone: modelPlungerAvailable.value ? 'info' : 'danger'
      },
      checkModelPlunger: { key: 'checkModelPlunger', label: '检查连接', available: true },
      viewContexts: { key: 'viewContexts', label: '查看上下文', available: true },
      viewContracts: { key: 'viewContracts', label: '查看 API 契约', available: true },
      checkContracts: {
        key: 'checkContracts',
        label: '运行契约检查',
        available: Boolean(workflow.value),
        tone: contractStatus === 'failed' ? 'danger' : contractStatus === 'warning' ? 'warning' : 'info'
      },
      viewContractConflict: {
        key: 'viewContractConflict',
        label: contractStatus === 'warning' ? '查看警告' : '查看契约冲突',
        available: contractStatus === 'warning' || contractStatus === 'failed',
        reason: '当前节点没有契约冲突'
      },
      requestContext: {
        key: 'requestContext',
        label: '请求更多上下文',
        available: hasNode && nodeStatus !== 'running',
        reason: hasNode ? undefined : '请先选择节点'
      },
      viewContextRequests: {
        key: 'viewContextRequests',
        label: '查看上下文请求',
        available: true,
        tone: hasPendingRequests ? 'warning' : 'info'
      },
      exportMarkdown: {
        key: 'exportMarkdown',
        label: '导出 Markdown',
        available: Boolean(workflow.value),
        tone: workflow.value?.status === 'completed' ? 'success' : 'info'
      },
      exportJSON: { key: 'exportJSON', label: '导出 JSON', available: Boolean(workflow.value) },
      finalCheck: {
        key: 'finalCheck',
        label: '运行最终一致性检查',
        available: workflow.value?.status === 'completed'
      }
    }
  })

  return {
    actions,
    failedNodes,
    pendingRequests,
    isWorkflowRunning,
    isWaitingUser,
    modelPlungerAvailable
  }
}
