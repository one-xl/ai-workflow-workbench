<template>
  <div v-if="node" class="node-control">
    <!-- Alerts -->
    <el-alert
      v-if="pendingRequests.length > 0"
      type="warning"
      show-icon
      :closable="false"
      :title="`当前节点有 ${pendingRequests.length} 个待处理上下文请求`"
      class="node-alert"
    >
      <template #default>
        <el-button size="small" type="warning" @click="$emit('open-panel', 'contextRequests')">查看上下文请求</el-button>
      </template>
    </el-alert>

    <el-alert
      v-if="node.status === 'failed'"
      type="error"
      show-icon
      :closable="false"
      title="节点执行失败"
      :description="latestError || '请查看执行日志或模型调用记录定位原因。'"
      class="node-alert"
    >
      <template #default>
        <el-button size="small" type="danger" @click="$emit('run-node')">重试</el-button>
        <el-button size="small" @click="$emit('open-panel', 'logs')">查看错误</el-button>
      </template>
    </el-alert>

    <!-- ==================== TIER 1: Basic Info (always visible) ==================== -->
    <div class="tier-basic">
      <el-descriptions :column="2" border size="small" class="node-info-desc">
        <el-descriptions-item label="节点标题" :span="2">
          <strong>{{ node.title }}</strong>
        </el-descriptions-item>
        <el-descriptions-item label="状态">
          <el-tag :type="statusType(node.status)" size="small">{{ node.status }}</el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="类型">{{ node.node_type }}</el-descriptions-item>
        <el-descriptions-item label="契约状态">
          <el-tag :type="contractType(node.contract_check_status)" size="small">{{ node.contract_check_status || 'not_checked' }}</el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="实际模型">{{ node.actual_model || '未记录' }}</el-descriptions-item>
      </el-descriptions>

      <!-- Primary action buttons -->
      <div class="tier-basic-actions">
        <el-button
          type="primary"
          :disabled="!actions.runNode.available"
          :loading="node.status === 'running'"
          @click="$emit('run-node')"
          class="main-run-btn"
        >
          <el-icon style="margin-right: 4px"><VideoPlay /></el-icon>
          {{ node.status === 'failed' ? '重试生成' : '运行此节点' }}
        </el-button>
        <div class="token-estimate-inline" v-if="estimation">
          <span class="label">预计消耗</span>
          <span class="value">{{ estimation.input_tokens }} + ({{ estimation.output_token_range[0] }}-{{ estimation.output_token_range[1] }})</span>
          <span class="unit">tokens</span>
        </div>
      </div>
    </div>

    <!-- ==================== TIER 2: Node Operations (collapsed by default) ==================== -->
    <el-collapse v-model="activeCollapse" class="tier-collapse">
      <el-collapse-item title="节点操作" name="operations">
        <div class="operations-grid">
          <el-button size="small" :disabled="!actions.orchestratorRunNode.available" @click="$emit('orchestrator-run-node')">总控代理执行</el-button>
          <el-button size="small" :disabled="!actions.decomposeNode.available" @click="$emit('decompose-node')">任务二次拆分</el-button>
          <el-button size="small" :disabled="node.status === 'running'" @click="$emit('save-node')">仅保存修改</el-button>
          <el-button v-if="node.status === 'failed' || node.status === 'pending'" size="small" type="warning" plain @click="$emit('skip-node')">跳过此节点</el-button>
          <el-button size="small" @click="$emit('open-panel', 'nodeInputs')">查看输入来源</el-button>
          <el-button size="small" @click="loadVersions">历史版本</el-button>
        </div>
      </el-collapse-item>

      <!-- ==================== Prompt / Input (collapsed by default) ==================== -->
      <el-collapse-item title="Prompt / Input" name="prompt_input">
        <el-form label-position="top" class="node-form">
          <el-form-item label="Prompt">
            <el-input v-model="draft.prompt" type="textarea" :rows="6" :disabled="node.status === 'running'" placeholder="输入当前节点的执行指令..." />
          </el-form-item>
          <el-form-item label="Input (参考输入)">
            <el-input v-model="draft.input" type="textarea" :rows="3" :disabled="node.status === 'running'" placeholder="节点处理的原始数据或上游输出..." />
          </el-form-item>
        </el-form>
      </el-collapse-item>

      <!-- ==================== Output section ==================== -->
      <el-collapse-item title="执行输出 (Output)" name="output">
        <el-input v-model="draft.output" type="textarea" :rows="8" placeholder="模型生成的产出内容..." />
        <div class="output-actions">
          <el-button size="small" link @click="copyOutput">复制输出</el-button>
          <el-button size="small" link @click="exportNode">导出 Markdown</el-button>
        </div>
        <el-collapse class="version-history-panel" v-if="versions.length > 0">
          <el-collapse-item title="版本历史 (Output)" name="versions">
            <div v-for="v in versions" :key="v.id" class="version-item">
              <div class="version-header">
                <el-tag size="small" :type="v.restored_from ? 'warning' : 'info'">v{{ v.version }}</el-tag>
                <span class="version-time">{{ formatDate(v.created_at) }}</span>
                <span class="version-by" v-if="v.generated_by">{{ v.generated_by }}</span>
                <el-button size="small" type="primary" link @click="rollbackVersion(v)">回滚</el-button>
              </div>
              <div class="version-preview" v-if="v.output_summary">{{ v.output_summary }}</div>
              <div class="version-preview" v-else>{{ (v.output || '').slice(0, 120) }}{{ v.output?.length > 120 ? '...' : '' }}</div>
              <div class="version-restored" v-if="v.restored_from">
                <el-tag size="small" type="warning">回滚自版本 {{ v.restored_from }}</el-tag>
                <span v-if="v.restore_reason" class="restore-reason">{{ v.restore_reason }}</span>
              </div>
            </div>
          </el-collapse-item>
        </el-collapse>
      </el-collapse-item>

      <!-- ==================== TIER 3: Debug (collapsed by default, auto-expand in debug mode) ==================== -->
      <el-collapse-item title="调试详情" name="debug_details">
        <!-- Model selection -->
        <div class="model-selection-top">
          <h5 class="debug-section-title">模型选择</h5>
          <div style="display: flex; gap: 8px; margin-bottom: 8px">
            <el-select v-model="selectedProviderId" placeholder="选择模型来源" style="flex: 1" @change="onProviderChange" clearable size="small">
              <el-option-group label="已配置模型">
                <el-option v-for="p in configuredProviders" :key="configuredProviderValue(p)" :label="`${p.name} / ${p.default_model}`" :value="configuredProviderValue(p)" />
              </el-option-group>
              <el-option-group label="模型网关">
                <el-option v-for="p in mpProviders" :key="mpProviderValue(p)" :label="p.name" :value="mpProviderValue(p)" />
              </el-option-group>
            </el-select>
            <el-select v-model="selectedModelId" placeholder="选择或临时输入模型名" style="flex: 1" :disabled="!selectedProviderId" clearable filterable allow-create default-first-option size="small">
              <el-option v-for="m in models" :key="m.id || m.name" :label="m.name || m.id" :value="m.id || m.name" />
            </el-select>
          </div>
          <el-input
            v-model="orchestratorAgentLabel"
            placeholder="总控标识，例如 planner / reviewer / coder"
            clearable
            size="small"
            class="orchestrator-agent-label"
          />
          <div style="display: flex; justify-content: space-between; align-items: center">
            <el-button type="primary" size="small" link :disabled="!selectedProviderId" :loading="savingModel" @click="savePreferredModel">锁定为此节点偏好模型</el-button>
            <el-button size="small" link :disabled="!selectedProviderId" :loading="testingModel" @click="testModel">
              模型连接测试
            </el-button>
          </div>
          <p class="model-test-hint">仅用于测试模型连接，不参与正式节点执行。</p>
        </div>

        <!-- Advanced params -->
        <div class="debug-section">
          <h5 class="debug-section-title">更多参数与摘要</h5>
          <el-form label-position="top" size="small">
            <el-form-item label="输出摘要 (用于上下文)">
              <el-input v-model="draft.output_summary" type="textarea" :rows="2" />
            </el-form-item>
            <el-form-item label="Context Digest">
              <el-input v-model="draft.context_digest" type="textarea" :rows="2" />
            </el-form-item>
            <el-form-item label="契约检查结果">
              <el-input v-model="draft.contract_check_result_json" type="textarea" :rows="4" readonly />
            </el-form-item>
          </el-form>
        </div>

        <!-- Debug links -->
        <div class="debug-links">
          <el-button link size="small" @click="$emit('open-panel', 'logs')">查看执行日志</el-button>
          <el-button link size="small" @click="$emit('open-panel', 'modelCalls')">查看模型调用</el-button>
          <el-button link size="small" @click="$emit('open-model-plunger')">模型连接测试</el-button>
          <el-button link size="small" @click="$emit('check-contracts')">契约一致性检查</el-button>
        </div>
      </el-collapse-item>
    </el-collapse>
  </div>
  <el-empty v-else description="请选择画布上的一个节点" />
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { VideoPlay } from '@element-plus/icons-vue'
import { api } from '../../api/workbench'
import { debounce } from 'lodash-es'
import type { ExecutionLog, ModelProvider, WorkflowNode } from '../../types'
import type { WorkflowActionState } from '../../composables/useWorkflowActions'

const props = defineProps<{
  node?: WorkflowNode
  actions: Record<string, WorkflowActionState>
  logs?: ExecutionLog[]
  contextRequests?: any[]
  viewMode?: string
}>()

const emit = defineEmits<{
  'update-node': [patch: Partial<WorkflowNode>]
  'save-node': []
  'run-node': []
  'orchestrator-run-node': []
  'decompose-node': []
  'skip-node': []
  'request-context': []
  'open-panel': [tab: string]
  'open-model-plunger': []
  'check-contracts': []
}>()

const draft = reactive<Partial<WorkflowNode>>({})

// Collapse state: debug mode opens debug_details by default
const activeCollapse = ref<string[]>([])

watch(() => props.viewMode, (mode) => {
  if (mode === 'debug') {
    // Auto-expand debug details in debug mode
    if (!activeCollapse.value.includes('debug_details')) {
      activeCollapse.value = [...activeCollapse.value, 'debug_details', 'prompt_input']
    }
  }
}, { immediate: true })

const configuredProviders = ref<ModelProvider[]>([])
const mpProviders = ref<any[]>([])
const models = ref<any[]>([])
const selectedProviderId = ref('')
const selectedModelId = ref<number | string | undefined>(undefined)
const orchestratorAgentLabel = ref('')
const savingModel = ref(false)
const testingModel = ref(false)
const estimation = ref<any>(null)
const versions = ref<any[]>([])

watch(
  () => props.node,
  node => {
    Object.assign(draft, node ? { ...node } : {})
    selectedProviderId.value = node?.preferred_provider_id || ''
    selectedModelId.value = node?.preferred_model_item_id || undefined
    orchestratorAgentLabel.value = node?.orchestrator_agent_label || ''
    if (selectedProviderId.value) loadModels(selectedProviderId.value)
  },
  { immediate: true }
)

watch(
  draft,
  value => {
    emit('update-node', { ...value })
    updateEstimation()
  },
  { deep: true }
)

const updateEstimation = debounce(async () => {
  if (!draft.prompt || !props.node) return
  const provider = configuredProviders.value.find(p => configuredProviderValue(p) === selectedProviderId.value)
  try {
    estimation.value = await api.estimateToken({
      model: String(selectedModelId.value || provider?.default_model || ''),
      messages: [
        { role: 'system', content: 'You are a task node.' },
        { role: 'user', content: `Prompt: ${draft.prompt}\nInput: ${draft.input || ''}` }
      ],
      task_type: props.node.node_type
    })
  } catch (e) {
    console.error('Estimation failed', e)
  }
}, 800)

const nodeLogs = computed(() => (props.logs || []).filter(log => log.node_id === props.node?.id))
const latestLog = computed(() => nodeLogs.value[0])
const latestError = computed(() => latestLog.value?.error_message)
const pendingRequests = computed(() => (props.contextRequests || []).filter(req => req.node_id === props.node?.id && req.status === 'pending'))

onMounted(async () => {
  try {
    configuredProviders.value = await api.providers()
  } catch {
    configuredProviders.value = []
  }
  try {
    mpProviders.value = await api.mpProviders()
  } catch {
    mpProviders.value = []
  }
})

function rawProviderId(row: any) {
  return String(row?.id ?? row?.provider_id ?? '')
}

function configuredProviderValue(row: ModelProvider) {
  return `configured:${row.id}`
}

function mpProviderValue(row: any) {
  return `mp:${rawProviderId(row)}`
}

function providerSource(value: string) {
  if (value.startsWith('configured:')) return 'configured'
  if (value.startsWith('mp:')) return 'mp'
  return value ? 'mp' : ''
}

function stripProviderPrefix(value: string) {
  return value.replace(/^configured:/, '').replace(/^mp:/, '')
}

async function onProviderChange(providerIdValue: string) {
  models.value = []
  selectedModelId.value = undefined
  if (providerIdValue) await loadModels(providerIdValue)
}

async function loadModels(providerIdValue: string) {
  if (providerSource(providerIdValue) === 'configured') {
    const provider = configuredProviders.value.find(item => configuredProviderValue(item) === providerIdValue)
    models.value = provider?.default_model ? [{ id: provider.default_model, name: provider.default_model }] : []
    if (!selectedModelId.value && provider?.default_model) selectedModelId.value = provider.default_model
    return
  }
  try {
    models.value = await api.mpModels(stripProviderPrefix(providerIdValue))
  } catch {
    models.value = []
  }
}

async function savePreferredModel() {
  if (!props.node) return
  savingModel.value = true
  try {
    await api.updateNode(props.node.workflow_id, props.node.id, {
      preferred_provider_id: selectedProviderId.value || undefined,
      preferred_model_item_id: selectedModelId.value ? String(selectedModelId.value) : undefined,
      orchestrator_agent_label: orchestratorAgentLabel.value.trim(),
    })
    emit('update-node', { orchestrator_agent_label: orchestratorAgentLabel.value.trim() })
    ElMessage.success('模型偏好和总控标识已保存，下次运行时生效')
  } catch (e: any) {
    ElMessage.error('保存失败: ' + (e.response?.data?.message || e.message))
  } finally {
    savingModel.value = false
  }
}

async function testModel() {
  if (!selectedProviderId.value) return
  testingModel.value = true
  try {
    let message = '连接正常'
    if (providerSource(selectedProviderId.value) === 'configured') {
      await api.testProvider(Number(stripProviderPrefix(selectedProviderId.value)))
      if (selectedModelId.value) message = `已配置模型平台连通正常。运行节点时将临时使用模型：${selectedModelId.value}`
    } else {
      const res = await api.mpTest(stripProviderPrefix(String(selectedProviderId.value)), {
        model: typeof selectedModelId.value === 'string' ? selectedModelId.value : undefined,
      })
      message = res.message || res.diagnosis || message
    }
    await ElMessageBox.alert(message, '连接测试成功', {
      type: 'success',
      confirmButtonText: '知道了',
    })
  } catch (e: any) {
    await ElMessageBox.alert(e.response?.data?.message || e.response?.data?.error || e.message || '测试失败', '连接测试失败', {
      type: 'error',
      confirmButtonText: '知道了',
    })
  } finally {
    testingModel.value = false
  }
}

function statusType(status?: string) {
  if (status === 'completed') return 'success'
  if (status === 'failed') return 'danger'
  if (status === 'running') return 'primary'
  if (status === 'skipped') return 'warning'
  return 'info'
}

function contractType(status?: string) {
  if (status === 'pass') return 'success'
  if (status === 'warning') return 'warning'
  if (status === 'failed') return 'danger'
  return 'info'
}

function formatDate(dateStr: string) {
  return new Date(dateStr).toLocaleString()
}

async function copyOutput() {
  await navigator.clipboard.writeText(draft.output || '')
  ElMessage.success('节点输出已复制')
}

function exportNode() {
  const body = `# ${props.node?.title || 'node'}\n\n## Prompt\n${draft.prompt || ''}\n\n## Input\n${draft.input || ''}\n\n## Output\n${draft.output || ''}`
  const blob = new Blob([body], { type: 'text/markdown' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `node-${props.node?.id || 'output'}.md`
  a.click()
  URL.revokeObjectURL(url)
}

async function loadVersions() {
  if (!props.node) return
  try {
    const res = await api.listNodeOutputVersions(props.node.workflow_id, props.node.id)
    versions.value = Array.isArray(res) ? res : []
  } catch {
    versions.value = []
  }
}

async function rollbackVersion(version: any) {
  if (!props.node) return
  try {
    await ElMessageBox.confirm(
      `确认回滚到版本 v${version.version}？当前输出将被保存为历史版本。`,
      '确认回滚',
      { type: 'warning', confirmButtonText: '回滚', cancelButtonText: '取消' }
    )
    const res = await api.rollbackNodeOutput(props.node.workflow_id, props.node.id, version.id, { reason: 'manual rollback from UI' })
    if (res?.node) {
      Object.assign(draft, res.node)
      emit('update-node', res.node)
    }
    ElMessage.success('已回滚到版本 ' + version.version)
    await loadVersions()
  } catch (e: any) {
    if (e !== 'cancel') {
      ElMessage.error('回滚失败: ' + (e.response?.data?.message || e.message))
    }
  }
}
</script>

<style scoped>
.node-control {
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding-top: 10px;
}
.node-alert {
  margin-bottom: 0;
}

/* Tier 1: Basic info */
.tier-basic {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.tier-basic-actions {
  display: flex;
  align-items: center;
  gap: 16px;
}
.main-run-btn {
  padding: 0 24px;
  height: 40px;
  font-weight: 600;
  font-size: 14px;
  border-radius: 8px;
  box-shadow: 0 2px 10px rgba(99, 102, 241, 0.15);
}
.token-estimate-inline {
  display: flex;
  flex-direction: column;
  line-height: 1.2;
}
.token-estimate-inline .label {
  font-size: 11px;
  color: #94a3b8;
}
.token-estimate-inline .value {
  font-size: 14px;
  font-weight: 600;
  color: #6366f1;
}
.token-estimate-inline .unit {
  font-size: 11px;
  color: #94a3b8;
}
.node-info-desc {
  background: #fff;
}

/* Tier 2: Collapse sections */
.tier-collapse {
  border: 1px solid #e2e8f0;
  border-radius: 10px;
  overflow: hidden;
}

.operations-grid {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

/* Tier 3: Debug */
.model-selection-top {
  background: #f8fafc;
  padding: 12px;
  border-radius: 8px;
  border: 1px solid #e2e8f0;
  margin-bottom: 12px;
}
.orchestrator-agent-label {
  margin-bottom: 8px;
}
.model-test-hint {
  margin: 6px 0 0;
  font-size: 11px;
  color: #94a3b8;
  font-style: italic;
}
.debug-section {
  margin-bottom: 12px;
}
.debug-section-title {
  margin: 0 0 8px;
  font-size: 13px;
  font-weight: 600;
  color: #475569;
}
.debug-links {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  padding: 8px 0;
  border-top: 1px solid #f1f5f9;
}

.output-actions {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
  margin-top: 4px;
}

.node-form {
  /* already styled by el-form */
}

.version-history-panel {
  border: 1px solid #e2e8f0;
  border-radius: 8px;
  overflow: hidden;
  margin-top: 8px;
}
.version-item {
  padding: 8px 0;
  border-bottom: 1px solid #f1f5f9;
}
.version-item:last-child {
  border-bottom: none;
}
.version-header {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 4px;
}
.version-time {
  font-size: 12px;
  color: #94a3b8;
}
.version-by {
  font-size: 12px;
  color: #64748b;
}
.version-preview {
  font-size: 12px;
  color: #64748b;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.version-restored {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-top: 4px;
}
.restore-reason {
  font-size: 12px;
  color: #94a3b8;
}
</style>
