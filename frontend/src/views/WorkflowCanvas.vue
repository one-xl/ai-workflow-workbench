<template>
  <div class="canvas-page" v-if="detail">
    <div class="canvas-toolbar">
      <div>
        <strong>{{ detail.workflow.title }}</strong>
        <span class="muted"> {{ detail.workflow.status }} / {{ detail.workflow.progress }}%</span>
        <el-tag size="small" :type="sseConnected ? 'success' : 'info'" style="margin-left: 10px">
          {{ sseConnected ? '实时同步' : '轮询备用' }}
        </el-tag>
      </div>
      <div>
        <el-button @click="load">刷新</el-button>
        <el-button type="primary" :loading="runningWorkflow" @click="runWorkflow">运行工作流</el-button>
        <el-button type="warning" :disabled="!isWorkflowRunning" @click="cancelWorkflow">取消运行</el-button>
        <el-button @click="expandAll">全部展开</el-button>
        <el-button @click="collapseAll">折叠子节点</el-button>
        <el-dropdown @command="handleExport" style="margin-left: 12px">
          <el-button type="info" plain>导出结果 <el-icon class="el-icon--right"><arrow-down /></el-icon></el-button>
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item command="markdown">标准 Markdown</el-dropdown-item>
              <el-dropdown-item command="json">原始 JSON</el-dropdown-item>
              <el-dropdown-divider />
              <el-dropdown-item command="development_plan">项目开发计划</el-dropdown-item>
              <el-dropdown-item command="video_plan">视频制作方案</el-dropdown-item>
              <el-dropdown-item command="code_tasks">代码任务清单</el-dropdown-item>
              <el-dropdown-item command="test_cases">测试用例表格</el-dropdown-item>
              <el-dropdown-item command="thesis_outline">毕业论文大纲</el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
        <el-button type="success" plain @click="saveAsTemplate" style="margin-left: 12px">保存为模板</el-button>
        <el-divider direction="vertical" />
        <el-button type="primary" bg @click="orchestratorPlan">总控规划</el-button>
        <el-button type="warning" bg @click="orchestratorRun">总控运行</el-button>
        <el-button @click="$router.push(`/workflows/${workflowId}/contexts`)">上下文记忆</el-button>
        <el-button @click="$router.push(`/workflows/${workflowId}/contracts`)">契约锁定</el-button>
        <el-button @click="$router.push(`/workflows/${workflowId}/audit`)">审计披露</el-button>
      </div>
    </div>

    <div class="flow-wrap">
      <div v-if="!loading && detail.nodes.length === 0" class="canvas-empty-guide">
        <el-empty description="当前工作流暂无模块">
          <p class="muted">这可能是因为初始化拆解失败，或者您清空了所有节点。</p>
          <el-button type="primary" @click="$router.push('/workflows/new')">返回重新创建</el-button>
        </el-empty>
      </div>
      <VueFlow
        v-else
        :nodes="flowNodes"
        :edges="flowEdges"
        fit-view-on-init
        @node-click="onNodeClick"
        @node-drag-stop="onDragStop"
      >
        <template #node-workbench="props">
          <div class="node-card" :class="`status-${props.data.status}`">
            <div class="node-title-row">
              <h4>{{ props.data.label }}</h4>
              <button
                v-if="props.data.hasChildren"
                class="node-toggle"
                :title="props.data.expanded ? '折叠子节点' : '展开子节点'"
                @click.stop="toggleNode(props.data.nodeId)"
              >
                {{ props.data.expanded ? '-' : '+' }}
              </button>
            </div>
            <p>{{ props.data.description }}</p>
            <div class="node-meta">
              <span>L{{ props.data.level }}</span>
              <el-tooltip v-if="props.data.contractStatus" :content="props.data.contractResult">
                <el-tag size="small" :type="props.data.contractStatus === 'pass' ? 'success' : (props.data.contractStatus === 'warning' ? 'warning' : 'danger')">
                  契约: {{ props.data.contractStatus }}
                </el-tag>
              </el-tooltip>
              <span>{{ props.data.childCount ? `${props.data.childCount} 子节点` : props.data.status }}</span>
            </div>
          </div>
        </template>
      </VueFlow>
    </div>

    <el-drawer v-model="drawer" size="42%" title="模块详情">
      <template v-if="selected">
        <el-form label-position="top">
          <el-form-item label="标题">
            <el-input v-model="selected.title" />
          </el-form-item>
          <el-form-item label="描述">
            <el-input v-model="selected.description" type="textarea" :rows="3" />
          </el-form-item>
          <el-form-item label="Prompt 模板">
            <el-space style="width: 100%" alignment="center">
              <el-select
                v-model="selectedTemplateId"
                filterable
                placeholder="选择模板填入 Prompt"
                style="width: 340px"
              >
                <el-option
                  v-for="template in recommendedTemplates"
                  :key="template.id"
                  :label="templateLabel(template)"
                  :value="template.id"
                />
              </el-select>
              <el-button :disabled="!selectedTemplateId" @click="applyTemplate">填入</el-button>
            </el-space>
          </el-form-item>
          <el-form-item label="Prompt">
            <el-input v-model="selected.prompt" type="textarea" :rows="6" @input="onNodeParamsChange" />
          </el-form-item>
          <el-form-item label="Input">
            <el-input v-model="selected.input" type="textarea" :rows="4" @input="onNodeParamsChange" />
          </el-form-item>
          <div class="node-token-estimate" v-if="nodeEstimation">
            预计输入: <strong>{{ nodeEstimation.input_tokens }}</strong> tokens | 
            预计消耗: <strong>{{ nodeEstimation.total_token_range[0] }}-{{ nodeEstimation.total_token_range[1] }}</strong>
            <span v-if="nodeEstimation.estimated_cost"> | 约 <strong>¥{{ nodeEstimation.estimated_cost.toFixed(4) }}</strong></span>
          </div>
          <el-form-item v-if="dependencies.length > 0" label="引用上下文">
            <div style="display:flex; flex-wrap: wrap; gap: 4px">
              <el-tag v-for="dep in dependencies" :key="dep.id" size="small" :type="dep.status === 'completed' ? 'success' : 'info'">
                {{ dep.title }}
              </el-tag>
            </div>
            <div class="muted" style="font-size: 11px; margin-top: 4px">执行时将自动组合上述节点的输出作为背景上下文</div>
          </el-form-item>
          <el-form-item label="Output" style="margin-top: 10px">
            <el-input v-model="selected.output" type="textarea" :rows="8" />
          </el-form-item>
        </el-form>
        <el-space>
          <el-button @click="saveNode">保存</el-button>
          <el-button type="primary" :loading="runningNode" :disabled="selected.status === 'skipped'" @click="runNode">
            {{ selected.status === 'failed' || selected.status === 'canceled' ? '重新运行' : '运行节点' }}
          </el-button>
          <el-button
            type="warning"
            :disabled="selected.status === 'running' || selected.status === 'completed'"
            @click="skipNode"
          >
            跳过节点
          </el-button>
          <el-button :loading="decomposing" @click="decompose">继续拆分</el-button>
          <el-button type="primary" bg @click="orchestratorRunNode">总控执行</el-button>
        </el-space>

        <div v-if="selected.output_summary" class="output-summary">
          <h4>输出摘要</h4>
          <p>{{ selected.output_summary }}</p>
        </div>

        <el-form-item label="上下文摘要 (Context Digest)" style="margin-top: 16px">
          <el-input v-model="selected.context_digest" type="textarea" :rows="3" placeholder="节点生成的新事实摘要" />
        </el-form-item>

        <el-tabs type="border-card" style="margin-top: 20px">
          <el-tab-pane label="披露记录">
            <el-table :data="nodeDisclosures" size="small">
              <el-table-column prop="disclosure_level" label="等级" width="60" />
              <el-table-column prop="disclosure_reason" label="原因" />
              <el-table-column prop="requested_by" label="请求者" width="100" />
            </el-table>
          </el-tab-pane>
          <el-tab-pane label="上下文请求">
            <el-table :data="nodeRequests" size="small">
              <el-table-column prop="target_level" label="等级" width="60" />
              <el-table-column prop="request_type" label="类型" width="120" />
              <el-table-column prop="status" label="状态" width="80" />
            </el-table>
            <el-button type="primary" size="small" style="margin-top: 10px" @click="showManualRequest = true">手动请求更多上下文</el-button>
          </el-tab-pane>
        </el-tabs>
      </template>
    </el-drawer>

    <el-dialog v-model="showManualRequest" title="手动请求上下文" width="500px">
      <el-form :model="manualReq" label-width="100px">
        <el-form-item label="请求类型">
          <el-select v-model="manualReq.request_type" style="width: 100%">
            <el-option label="API 契约" value="need_api_contract" />
            <el-option label="数据库结构" value="need_database_schema" />
            <el-option label="依赖节点详情" value="need_dependency_detail" />
          </el-select>
        </el-form-item>
        <el-form-item label="目标等级">
          <el-radio-group v-model="manualReq.target_level">
            <el-radio :label="1">Level 1</el-radio>
            <el-radio :label="2">Level 2</el-radio>
            <el-radio :label="3">Level 3</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="目标键名">
          <el-input v-model="manualReq.target_key" placeholder="例如 API 路径或节点 ID" />
        </el-form-item>
        <el-form-item label="原因">
          <el-input v-model="manualReq.reason" type="textarea" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showManualRequest = false">取消</el-button>
        <el-button type="primary" @click="submitManualRequest">提交请求</el-button>
      </template>
    </el-dialog>

    <div class="orchestrator-panel" :class="{ collapsed: orchestratorCollapsed }">
      <div class="panel-header" @click="orchestratorCollapsed = !orchestratorCollapsed">
        <span>总控智能体状态: {{ agentState?.status || '未激活' }}</span>
        <el-tag v-if="agentState?.state_json" size="small" type="info" effect="dark" style="margin-left: 10px">
          Rounds: {{ JSON.parse(agentState.state_json).rounds || 0 }}
        </el-tag>
        <el-icon><ArrowUp v-if="orchestratorCollapsed" /><ArrowDown v-else /></el-icon>
      </div>
      <div class="panel-body" v-if="!orchestratorCollapsed">
        <div v-for="decision in recentDecisions" :key="decision.id" class="decision-item">
          <el-tag size="small">{{ decision.decision_type }}</el-tag>
          <span class="reason">{{ decision.reason }}</span>
          <span class="time">{{ formatDate(decision.created_at) }}</span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { VueFlow, type Edge, type Node, type NodeDragEvent, type NodeMouseEvent } from '@vue-flow/core'
import { ElMessage, ElMessageBox } from 'element-plus'
import { api } from '../api/workbench'
import type { PromptTemplate, Workflow, WorkflowDetail, WorkflowNode } from '../types'

interface ProgressSnapshot {
  workflow: Workflow
  nodes: WorkflowNode[]
}

import { debounce } from 'lodash-es'

const route = useRoute()
const workflowId = Number(route.params.id)
const detail = ref<WorkflowDetail>()
const drawer = ref(false)
const selected = ref<WorkflowNode>()
const loading = ref(false)
const runningNode = ref(false)
const runningWorkflow = ref(false)
const decomposing = ref(false)
const sseConnected = ref(false)
const expandedNodeIds = ref<Set<number>>(new Set())
const templates = ref<PromptTemplate[]>([])
const selectedTemplateId = ref<number>()
const nodeEstimation = ref<any>(null)
const agentState = ref<any>(null)
const recentDecisions = ref<any[]>([])
const orchestratorCollapsed = ref(true)
const nodeDisclosures = ref([])
const nodeRequests = ref([])
const showManualRequest = ref(false)
const manualReq = ref({ request_type: 'need_api_contract', target_level: 1, target_key: '', reason: '' })
let eventSource: EventSource | undefined

const isWorkflowRunning = computed(() => ['running', 'canceling'].includes(detail.value?.workflow.status || ''))

const dependencies = computed(() => {
  if (!selected.value || !detail.value) return []
  const edges = detail.value.edges.filter(e => e.target_node_id === selected.value?.id)
  return edges.map(e => detail.value?.nodes.find(n => n.id === e.source_node_id)).filter(Boolean) as WorkflowNode[]
})

const childrenByParent = computed(() => {
  const groups = new Map<number, WorkflowNode[]>()
  for (const node of detail.value?.nodes || []) {
    if (!node.parent_node_id) continue
    const children = groups.get(node.parent_node_id) || []
    children.push(node)
    groups.set(node.parent_node_id, children)
  }
  return groups
})

const visibleNodeIds = computed(() => {
  const visible = new Set<number>()
  const byId = new Map((detail.value?.nodes || []).map(node => [node.id, node]))

  function isVisible(node: WorkflowNode): boolean {
    if (!node.parent_node_id) return true
    const parent = byId.get(node.parent_node_id)
    if (!parent || !expandedNodeIds.value.has(parent.id)) return false
    return isVisible(parent)
  }

  for (const node of detail.value?.nodes || []) {
    if (isVisible(node)) visible.add(node.id)
  }
  return visible
})

const recommendedTemplates = computed(() => {
  if (!selected.value) return templates.value
  const scene = sceneForNodeType(selected.value.node_type)
  const exact = templates.value.filter(template => template.scene === scene || template.scene === selected.value?.node_type)
  const general = templates.value.filter(template => template.scene === 'node_run')
  const rest = templates.value.filter(template => !exact.includes(template) && !general.includes(template))
  return [...exact, ...general, ...rest]
})

const flowNodes = computed<Node[]>(() => (detail.value?.nodes || [])
  .filter(node => visibleNodeIds.value.has(node.id))
  .map(node => {
    const childCount = childrenByParent.value.get(node.id)?.length || 0
    return {
      id: String(node.id),
      type: 'workbench',
      position: { x: node.x_position, y: node.y_position },
      data: {
        nodeId: node.id,
        label: node.title,
        description: node.description,
        status: node.status,
        level: node.level,
        childCount,
        hasChildren: childCount > 0,
        expanded: expandedNodeIds.value.has(node.id),
        contractStatus: node.contract_check_status,
        contractResult: node.contract_check_result_json
      }
    }
  }))

const flowEdges = computed<Edge[]>(() => (detail.value?.edges || [])
  .filter(edge => visibleNodeIds.value.has(edge.source_node_id) && visibleNodeIds.value.has(edge.target_node_id))
  .map(edge => ({
    id: String(edge.id),
    source: String(edge.source_node_id),
    target: String(edge.target_node_id),
    animated: edge.edge_type === 'dependency'
  })))

async function load() {
  loading.value = true
  try {
    detail.value = await api.workflow(workflowId)
    syncSelected()
  } finally {
    loading.value = false
  }
}

async function loadTemplates() {
  templates.value = await api.templates()
}

function onNodeClick(e: NodeMouseEvent) {
  selected.value = detail.value?.nodes.find(node => String(node.id) === e.node.id)
  selectedTemplateId.value = recommendedTemplates.value[0]?.id
  drawer.value = true
  updateNodeEstimation()
  fetchNodeDisclosureInfo()
}

async function fetchNodeDisclosureInfo() {
  if (!selected.value) return
  try {
    nodeDisclosures.value = await api.disclosureLogs(workflowId, selected.value.id)
    nodeRequests.value = (await api.contextRequests(workflowId)).filter(r => r.node_id === selected.value?.id)
  } catch (e) {}
}

async function submitManualRequest() {
  if (!selected.value) return
  try {
    await api.requestContext(workflowId, selected.value.id, manualReq.value)
    ElMessage.success('请求已提交')
    showManualRequest.value = false
    fetchNodeDisclosureInfo()
  } catch (err) {
    ElMessage.error('请求失败: ' + err.response?.data?.error)
  }
}

async function onDragStop(e: NodeDragEvent) {
  await api.updatePosition(workflowId, Number(e.node.id), e.node.position.x, e.node.position.y)
}

function toggleNode(nodeId: number) {
  const next = new Set(expandedNodeIds.value)
  next.has(nodeId) ? next.delete(nodeId) : next.add(nodeId)
  expandedNodeIds.value = next
}

function expandAll() {
  expandedNodeIds.value = new Set((detail.value?.nodes || [])
    .filter(node => childrenByParent.value.has(node.id))
    .map(node => node.id))
}

function collapseAll() {
  expandedNodeIds.value = new Set()
}

function applyTemplate() {
  if (!selected.value || !selectedTemplateId.value) return
  const template = templates.value.find(item => item.id === selectedTemplateId.value)
  if (!template) return
  selected.value.prompt = template.content
  ElMessage.success('模板已填入 Prompt，保存后生效')
  updateNodeEstimation()
}

async function saveNode() {
  if (!selected.value) return
  await api.updateNode(workflowId, selected.value.id, selected.value)
  ElMessage.success('节点已保存')
  await load()
}

async function runNode() {
  if (!selected.value) return
  runningNode.value = true
  try {
    selected.value = await api.runNode(workflowId, selected.value.id)
    ElMessage.success('节点执行完成')
    await load()
  } finally {
    runningNode.value = false
  }
}

async function skipNode() {
  if (!selected.value) return
  selected.value = await api.skipNode(workflowId, selected.value.id)
  ElMessage.success('节点已跳过')
  await load()
}

async function decompose() {
  if (!selected.value) return
  decomposing.value = true
  try {
    await api.decomposeNode(workflowId, selected.value.id)
    expandedNodeIds.value = new Set(expandedNodeIds.value).add(selected.value.id)
    ElMessage.success('拆分完成')
    await load()
  } catch (e: any) {
    const msg = e.response?.data?.message || e.message
    ElMessageBox.alert(msg, '拆分失败', {
      type: 'error',
      confirmButtonText: '确定',
      dangerouslyUseHTMLString: true,
      customStyle: { maxWidth: '600px' }
    })
  } finally {
    decomposing.value = false
  }
}

async function runWorkflow() {
  runningWorkflow.value = true
  try {
    await api.runWorkflow(workflowId)
    ElMessage.success('工作流执行完成')
    await load()
  } catch (error) {
    ElMessage.warning('工作流已停止或执行失败，请查看节点状态和执行日志')
    await load()
  } finally {
    runningWorkflow.value = false
  }
}

async function cancelWorkflow() {
  const result = await api.cancelWorkflow(workflowId)
  if (result.canceled) {
    ElMessage.success('已请求取消运行')
  } else {
    ElMessage.info('当前没有运行中的工作流')
  }
  await load()
}

async function handleExport(format: string) {
  const res = await api.exportWorkflow(workflowId, format)
  const extension = format === 'json' ? 'json' : 'md'
  const blob = new Blob([res.data], { type: (res.headers['content-type'] as string) || 'text/markdown' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `workflow-${workflowId}-${format}.${extension}`
  a.click()
  URL.revokeObjectURL(url)
  ElMessage.success(`导出 ${format} 成功`)
}

async function saveAsTemplate() {
  try {
    await api.saveAsTemplate(workflowId)
    ElMessage.success('已成功保存为个人模板，可在模板库中查看')
  } catch (e: any) {
    ElMessage.error(e.response?.data?.message || '保存失败')
  }
}

function connectEvents() {
  eventSource?.close()
  eventSource = new EventSource(`/api/workflows/${workflowId}/events`)
  eventSource.onopen = () => { sseConnected.value = true }
  eventSource.onerror = () => { sseConnected.value = false }
  eventSource.addEventListener('snapshot', event => applySnapshot(JSON.parse(event.data)))
  eventSource.addEventListener('workflow', event => applySnapshot(JSON.parse(event.data)))
  eventSource.addEventListener('final', event => {
    applySnapshot(JSON.parse(event.data))
    runningWorkflow.value = false
  })
  eventSource.addEventListener('node', event => applyNode(JSON.parse(event.data)))
}

function applySnapshot(snapshot: ProgressSnapshot) {
  if (!detail.value) return
  detail.value.workflow = snapshot.workflow
  detail.value.nodes = snapshot.nodes
  syncSelected()
}

function applyNode(node: WorkflowNode) {
  if (!detail.value) return
  const index = detail.value.nodes.findIndex(item => item.id === node.id)
  if (index >= 0) detail.value.nodes[index] = node
  if (selected.value?.id === node.id) selected.value = { ...node }
}

function syncSelected() {
  if (!selected.value || !detail.value) return
  const fresh = detail.value.nodes.find(node => node.id === selected.value?.id)
  if (fresh) selected.value = { ...fresh }
}

async function orchestratorPlan() {
  try {
    const res = await api.orchestratorPlan(workflowId)
    ElMessage.success(`规划建议: ${res.reason}`)
    fetchOrchestratorData()
  } catch (err) {
    ElMessage.error('总控规划失败')
  }
}

async function orchestratorRun() {
  ElMessage.info('总控全流程运行中...')
  // Simplified: run entire workflow with orchestrator
  await api.orchestratorRunWorkflow(workflowId)
  await load()
}

async function orchestratorRunNode() {
  if (!selected.value) return
  runningNode.value = true
  try {
    await api.orchestratorRunNode(workflowId, selected.value.id)
    ElMessage.success('总控节点执行完成')
    await load()
    fetchOrchestratorData()
  } catch (err) {
    ElMessage.error('总控执行失败')
  } finally {
    runningNode.value = false
  }
}

async function fetchOrchestratorData() {
  try {
    agentState.value = await api.agentState(workflowId)
    recentDecisions.value = await api.orchestratorDecisions(workflowId)
  } catch (e) {}
}

function formatDate(dateStr: string) {
  if (!dateStr) return ''
  return new Date(dateStr).toLocaleTimeString()
}

const updateNodeEstimation = debounce(async () => {
  if (!selected.value || !detail.value) return
  try {
    const providerId = detail.value.workflow.model_provider_id
    const providers = await api.providers()
    const provider = providers.find(p => p.id === providerId)
    nodeEstimation.value = await api.estimateToken({
      model: provider?.default_model,
      messages: [
        { role: 'system', content: 'You are a helpful assistant.' },
        { role: 'user', content: `Prompt: ${selected.value.prompt}\nInput: ${selected.value.input}` }
      ],
      task_type: 'node_run'
    })
  } catch (e) {
    console.error('Node token estimation failed', e)
  }
}, 500)

function onNodeParamsChange() {
  updateNodeEstimation()
}

function sceneForNodeType(nodeType: string) {
  const map: Record<string, string> = {
    code_generation: 'code_generation',
    video_script: 'video_script_generation',
    video_script_generation: 'video_script_generation',
    image_prompt: 'image_prompt_generation',
    image_prompt_generation: 'image_prompt_generation',
    test_case_generation: 'test_case_generation',
    review: 'review_summary',
    summary: 'review_summary'
  }
  return map[nodeType] || 'node_run'
}

function templateLabel(template: PromptTemplate) {
  return `${template.name} / ${template.scene} / ${template.version}`
}

onMounted(async () => {
  await Promise.all([load(), loadTemplates(), fetchOrchestratorData()])
  connectEvents()
})

onUnmounted(() => eventSource?.close())
</script>

<style scoped>
.canvas-page {
  height: calc(100vh - 40px);
  display: flex;
  flex-direction: column;
}

.canvas-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 12px;
}

.flow-wrap {
  flex: 1;
  min-height: 620px;
  border: 1px solid #dcdfe6;
  border-radius: 8px;
  overflow: hidden;
  background: #f7f9fc;
  position: relative;
}

.canvas-empty-guide {
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  text-align: center;
  z-index: 10;
}

.node-card {
  width: 240px;
  min-height: 120px;
  padding: 12px;
  border-radius: 8px;
  border: 1px solid #dcdfe6;
  background: #fff;
  box-shadow: 0 4px 14px rgb(31 45 61 / 8%);
}

.node-title-row {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 8px;
}

.node-card h4 {
  margin: 0 0 8px;
  font-size: 15px;
}

.node-card p {
  margin: 0 0 10px;
  color: #606266;
  font-size: 12px;
  line-height: 1.5;
}

.node-toggle {
  width: 24px;
  height: 24px;
  border: 1px solid #dcdfe6;
  border-radius: 6px;
  background: #fff;
  cursor: pointer;
  line-height: 20px;
}

.node-meta {
  display: flex;
  justify-content: space-between;
  color: #909399;
  font-size: 12px;
}

.status-running {
  border-color: #409eff;
}

.status-completed {
  border-color: #67c23a;
}

.status-failed {
  border-color: #f56c6c;
}

.status-skipped {
  border-color: #e6a23c;
  opacity: 0.75;
}
.status-blocked {
  border-color: #909399;
  background: #f4f4f5;
  opacity: 0.7;
}

.muted {
  color: #909399;
}
.node-token-estimate {
  font-size: 12px;
  color: #606266;
  background: #f0f2f5;
  padding: 6px 10px;
  border-radius: 4px;
}
.node-token-estimate strong {
  color: #409eff;
}

.output-summary {
  margin-top: 20px;
  padding: 12px;
  background: #fdf6ec;
  border-left: 4px solid #e6a23c;
  border-radius: 4px;
}

.output-summary h4 {
  margin: 0 0 8px 0;
  font-size: 14px;
}

.output-summary p {
  margin: 0;
  font-size: 13px;
  color: #64748b;
}

.orchestrator-panel {
  position: fixed;
  bottom: 0;
  right: 20px;
  width: 360px;
  background: #fff;
  border: 1px solid #dcdfe6;
  border-bottom: none;
  border-radius: 12px 12px 0 0;
  box-shadow: 0 -4px 12px rgba(0, 0, 0, 0.1);
  z-index: 1000;
  transition: all 0.3s;
}

.orchestrator-panel.collapsed {
  transform: translateY(calc(100% - 40px));
}

.panel-header {
  height: 40px;
  padding: 0 16px;
  display: flex;
  justify-content: space-between;
  align-items: center;
  cursor: pointer;
  background: #1e293b;
  color: #fff;
  border-radius: 12px 12px 0 0;
}

.panel-body {
  max-height: 300px;
  overflow-y: auto;
  padding: 12px;
}

.decision-item {
  margin-bottom: 12px;
  padding-bottom: 12px;
  border-bottom: 1px solid #f1f5f9;
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.decision-item .reason {
  font-size: 13px;
  color: #1e293b;
}

.decision-item .time {
  font-size: 11px;
  color: #94a3b8;
  align-self: flex-end;
}
</style>
