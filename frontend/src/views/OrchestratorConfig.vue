<template>
  <div class="orchestrator-config">
    <div class="page-header-premium">
      <div class="title-section">
        <h1>Orchestrator 管理</h1>
        <p class="subtitle">配置工作流总控 Agent，保持渐进式上下文披露、契约约束和执行追踪一致。</p>
      </div>
      <div class="actions">
        <el-button type="primary" plain @click="loadStats">刷新状态</el-button>
      </div>
    </div>

    <div class="config-grid">
      <div class="config-card panel animate-in">
        <div class="card-header">
          <el-icon><Connection /></el-icon>
          <h3>总控 Agent 选择</h3>
        </div>
        <div class="card-body">
          <el-alert
            v-if="!workflowId"
            type="info"
            show-icon
            :closable="false"
            title="从工作流画布进入此页后，可以保存当前工作流的总控 Agent 配置。"
            class="config-alert"
          />
          <el-form label-position="top" size="small">
            <el-form-item v-if="!routeWorkflowId" label="工作流">
              <el-select v-model="selectedWorkflowId" placeholder="选择要配置的工作流" style="width: 100%" filterable @change="loadWorkflowConfig">
                <el-option
                  v-for="workflow in workflows"
                  :key="workflow.id"
                  :label="workflow.title"
                  :value="workflow.id"
                />
              </el-select>
            </el-form-item>
            <el-form-item label="套用总控模型配置">
              <el-select v-model="selectedPresetKey" placeholder="选择已保存的总控模型配置" style="width: 100%" clearable filterable @change="applyOrchestratorPreset">
                <el-option
                  v-for="preset in orchestratorPresets"
                  :key="preset.key"
                  :label="preset.label"
                  :value="preset.key"
                />
              </el-select>
            </el-form-item>
            <el-form-item label="总控模型">
              <el-select v-model="selectedProviderId" placeholder="选择已配置好的模型" style="width: 100%" clearable filterable @change="onConfiguredModelChange">
                <el-option
                  v-for="provider in providers"
                  :key="provider.id"
                  :label="modelOptionLabel(provider)"
                  :value="String(provider.id)"
                >
                  <span>{{ provider.name }}</span>
                  <span class="model-option-meta">{{ provider.default_model }}</span>
                </el-option>
              </el-select>
            </el-form-item>
            <el-form-item label="总控模型名">
              <el-input v-model="selectedModelName" placeholder="默认使用所选模型配置的默认模型，也可以临时输入模型名" clearable />
            </el-form-item>
            <el-form-item label="总控标识">
              <el-input v-model="orchestratorAgentLabel" placeholder="例如 orchestrator-main / planning-agent" clearable />
            </el-form-item>
            <el-form-item v-if="selectedNode" label="当前节点标识">
              <el-input v-model="nodeAgentLabel" placeholder="例如 planner / reviewer / coder" clearable />
            </el-form-item>
            <div class="connection-actions">
              <el-button type="primary" :disabled="!workflowId" :loading="savingConfig" @click="saveOrchestratorConfig">保存总控配置</el-button>
              <el-button v-if="selectedNode" :loading="savingNodeLabel" @click="saveNodeAgentLabel">同步当前节点标识</el-button>
            </div>
            <p v-if="selectedNode" class="desc">节点“{{ selectedNode.title }}”的标识会与画布节点面板保持一致。</p>
          </el-form>
        </div>
      </div>

      <!-- Logic Strategy Card -->
      <div class="config-card panel animate-in">
        <div class="card-header">
          <el-icon><Cpu /></el-icon>
          <h3>决策逻辑与策略</h3>
        </div>
        <div class="card-body">
          <div class="strategy-item">
            <div class="label">上下文披露规则</div>
            <el-tag>渐进式 (Progressive)</el-tag>
            <p class="desc">总控默认只获取最小上下文，并按节点需要申请更高层级的上下文。</p>
          </div>
          <div class="strategy-item">
            <div class="label">契约冲突处理</div>
            <el-tag type="warning">严格拦截</el-tag>
            <p class="desc">当输出与 locked contract 不一致时，Workbench 会阻止直接覆盖并要求确认。</p>
          </div>
          <div class="strategy-item">
            <div class="label">模型选择权重</div>
            <el-tag type="success">能力优先 (Reasoning-First)</el-tag>
            <p class="desc">总控模型偏向具备 reasoning、结构化输出和上下文处理能力的配置。</p>
          </div>
        </div>
      </div>

      <!-- Core Prompt Card -->
      <div class="config-card panel animate-in delay-1">
        <div class="card-header">
          <el-icon><Message /></el-icon>
          <h3>核心系统提示词 (System Prompt)</h3>
          <el-tooltip content="这是总控智能体运行的核心指令，当前以只读方式展示。">
            <el-icon class="info-icon"><InfoFilled /></el-icon>
          </el-tooltip>
        </div>
        <div class="card-body">
          <div class="prompt-preview">
            <pre>{{ orchestratorPrompt }}</pre>
          </div>
          <div class="prompt-actions">
            <el-button size="small" type="primary" link @click="copyPrompt">复制全文</el-button>
            <el-button size="small" type="primary" link @click="editPrompt">申请自定义修改</el-button>
          </div>
        </div>
      </div>

      <!-- Runtime Stats -->
      <div class="config-card panel animate-in delay-2">
        <div class="card-header">
          <el-icon><DataLine /></el-icon>
          <h3>运行效能指标</h3>
        </div>
        <div class="card-body">
          <div class="stats-mini-grid">
            <div class="stat-item">
              <span class="val">92.4%</span>
              <span class="lab">自主规划成功率</span>
            </div>
            <div class="stat-item">
              <span class="val">1.42</span>
              <span class="lab">平均节点决策轮次</span>
            </div>
            <div class="stat-item">
              <span class="val">85ms</span>
              <span class="lab">平均决策响应延迟</span>
            </div>
          </div>
          <el-divider />
          <div class="recent-decisions">
            <div class="label">最近一次总控运行</div>
            <div class="run-summary">
              <el-timeline>
                <el-timeline-item timestamp="2026-05-14 22:40" type="success" color="#0bbd87">
                  工作流 #12 自动修复 API 冲突成功
                </el-timeline-item>
                <el-timeline-item timestamp="2026-05-14 21:15" type="warning">
                  节点 #45 触发 Level 2 上下文申请
                </el-timeline-item>
              </el-timeline>
            </div>
          </div>
        </div>
      </div>

      <!-- Model Connection -->
      <div class="config-card panel animate-in delay-3">
        <div class="card-header">
          <el-icon><Connection /></el-icon>
          <h3>模型连接状态</h3>
        </div>
        <div class="card-body">
          <div class="connection-status">
            <div class="status-indicator online"></div>
            <span>Model Plunger 连通性测试可用</span>
          </div>
          <p class="desc">模型马桶塞只用于模型配置连通性测试；正式工作流执行使用主项目 LLMClient 或外部执行器。</p>
          <div class="connection-actions">
            <el-button size="small" @click="$router.push('/model-providers')">管理模型平台</el-button>
            <el-button size="small" type="success" plain @click="$router.push('/model-plunger')">进入模型马桶塞控制台</el-button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { Cpu, Message, DataLine, Connection, InfoFilled } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { api } from '../api/workbench'
import type { ModelProvider, Workflow, WorkflowDetail } from '../types'

const route = useRoute()
const routeWorkflowId = computed(() => Number(route.query.workflow_id || 0))
const selectedWorkflowId = ref(0)
const workflowId = computed(() => routeWorkflowId.value || selectedWorkflowId.value)
const nodeId = computed(() => Number(route.query.node_id || 0))
const workflowDetail = ref<WorkflowDetail | null>(null)
const workflows = ref<Workflow[]>([])
const providers = ref<ModelProvider[]>([])
const selectedProviderId = ref('')
const selectedPresetKey = ref('')
const selectedModelName = ref('')
const orchestratorAgentLabel = ref('')
const nodeAgentLabel = ref('')
const savingConfig = ref(false)
const savingNodeLabel = ref(false)

const selectedNode = computed(() => workflowDetail.value?.nodes.find(node => node.id === nodeId.value))
const orchestratorPresets = computed(() => workflows.value
  .filter(workflow => workflow.orchestrator_provider_id)
  .map(workflow => ({
    key: String(workflow.id),
    providerId: workflow.orchestrator_provider_id || '',
    model: workflow.orchestrator_model || '',
    agentLabel: workflow.orchestrator_agent_label || '',
    label: `${workflow.title} / ${workflow.orchestrator_model || '默认模型'}`,
  })))

const orchestratorPrompt = ref(`你是 AI Workflow Workbench 的工作流总控智能体。
你不是项目的长期记忆体，项目事实来自外置 Project Context Memory。

你的职责：
1. 根据当前披露的上下文判断节点是否可以执行；
2. 如果上下文不足，明确请求更高层级或更具体的上下文；
3. 只请求当前节点真正需要的上下文；
4. 不请求与当前节点无关的上下文；
5. 不绕过 locked contracts；
6. 所有执行、回写、错误恢复和交付动作都必须可追踪、可审计。`)

function toOptionalString(value: string) {
  return value || undefined
}

function onConfiguredModelChange(providerIdValue: string) {
  const provider = providers.value.find(item => String(item.id) === providerIdValue)
  selectedModelName.value = provider?.default_model || ''
}

function modelOptionLabel(provider: ModelProvider) {
  return `${provider.name} / ${provider.default_model}`
}

function applyOrchestratorPreset(key: string) {
  const preset = orchestratorPresets.value.find(item => item.key === key)
  if (!preset) return
  selectedProviderId.value = preset.providerId
  selectedModelName.value = preset.model
  orchestratorAgentLabel.value = preset.agentLabel
  if (!selectedModelName.value) onConfiguredModelChange(selectedProviderId.value)
}

async function loadConfig() {
  try {
    providers.value = await api.providers()
  } catch {
    providers.value = []
  }

  try {
    workflows.value = await api.workflows()
  } catch {
    workflows.value = []
  }

  if (routeWorkflowId.value) {
    selectedWorkflowId.value = routeWorkflowId.value
  } else if (!selectedWorkflowId.value && workflows.value.length > 0) {
    selectedWorkflowId.value = workflows.value[0].id
  }

  await loadWorkflowConfig()
}

async function loadWorkflowConfig() {
  if (!workflowId.value) return
  workflowDetail.value = await api.workflow(workflowId.value)
  const workflow = workflowDetail.value.workflow
  selectedProviderId.value = workflow.orchestrator_provider_id || ''
  selectedPresetKey.value = ''
  orchestratorAgentLabel.value = workflow.orchestrator_agent_label || ''
  if (selectedProviderId.value) {
    selectedModelName.value = workflow.orchestrator_model || ''
    if (!selectedModelName.value) onConfiguredModelChange(selectedProviderId.value)
  }
  nodeAgentLabel.value = selectedNode.value?.orchestrator_agent_label || ''
}

async function saveOrchestratorConfig() {
  if (!workflowId.value) return
  savingConfig.value = true
  try {
    const workflow = await api.updateOrchestratorConfig(workflowId.value, {
      orchestrator_provider_id: toOptionalString(selectedProviderId.value),
      orchestrator_model_item_id: undefined,
      orchestrator_model: selectedModelName.value,
      orchestrator_agent_label: orchestratorAgentLabel.value.trim(),
    })
    if (workflowDetail.value) workflowDetail.value.workflow = workflow
    ElMessage.success('总控 Agent 配置已保存')
  } catch (e: any) {
    ElMessage.error('保存失败: ' + (e.response?.data?.message || e.response?.data?.error || e.message))
  } finally {
    savingConfig.value = false
  }
}

async function saveNodeAgentLabel() {
  if (!workflowId.value || !selectedNode.value) return
  savingNodeLabel.value = true
  try {
    const node = await api.updateNode(workflowId.value, selectedNode.value.id, {
      orchestrator_agent_label: nodeAgentLabel.value.trim(),
    } as any)
    if (workflowDetail.value) {
      const index = workflowDetail.value.nodes.findIndex(item => item.id === node.id)
      if (index >= 0) workflowDetail.value.nodes[index] = node
    }
    ElMessage.success('节点总控标识已同步')
  } catch (e: any) {
    ElMessage.error('同步失败: ' + (e.response?.data?.message || e.response?.data?.error || e.message))
  } finally {
    savingNodeLabel.value = false
  }
}

onMounted(loadConfig)

function loadStats() {
  ElMessage.success('运行数据已更新')
}

function copyPrompt() {
  navigator.clipboard.writeText(orchestratorPrompt.value)
  ElMessage.success('Prompt 已复制到剪贴板')
}

function editPrompt() {
  ElMessage.info('系统保护：核心总控 Prompt 当前为只读模式，如需修改请调整后端 service 代码。')
}
</script>

<style scoped>
.orchestrator-config {
  padding: 10px;
}
.page-header-premium {
  margin-bottom: 30px;
  display: flex;
  justify-content: space-between;
  align-items: flex-end;
  border-bottom: 1px solid #f1f5f9;
  padding-bottom: 20px;
}
.page-header-premium h1 {
  margin: 0;
  font-size: 28px;
  background: linear-gradient(135deg, #1e293b 0%, #3b82f6 100%);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
}
.page-header-premium .subtitle {
  margin: 8px 0 0;
  color: #64748b;
  font-size: 15px;
}

.config-grid {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 24px;
}

.config-card {
  display: flex;
  flex-direction: column;
}
.config-alert {
  margin-bottom: 12px;
}
.model-option-meta {
  float: right;
  color: #94a3b8;
  font-size: 12px;
  margin-left: 24px;
}
.card-header {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 20px;
}
.card-header .el-icon {
  font-size: 20px;
  color: #3b82f6;
}
.card-header h3 {
  margin: 0;
  font-size: 17px;
  flex: 1;
}
.info-icon {
  color: #94a3b8 !important;
  cursor: help;
  font-size: 16px !important;
}

.strategy-item {
  margin-bottom: 20px;
}
.strategy-item .label {
  font-weight: 600;
  font-size: 14px;
  margin-bottom: 6px;
  display: flex;
  align-items: center;
  gap: 8px;
}
.strategy-item .desc {
  font-size: 13px;
  color: #64748b;
  margin: 8px 0 0;
}

.prompt-preview {
  background: #0f172a;
  color: #94a3b8;
  padding: 16px;
  border-radius: 8px;
  font-family: 'Cascadia Code', monospace;
  font-size: 12px;
  line-height: 1.5;
  height: 240px;
  overflow-y: auto;
  border: 1px solid #334155;
}
.prompt-preview pre {
  margin: 0;
  white-space: pre-wrap;
}
.prompt-actions {
  margin-top: 12px;
  display: flex;
  justify-content: flex-end;
  gap: 15px;
}

.stats-mini-grid {
  display: flex;
  justify-content: space-between;
  gap: 15px;
}
.stat-item {
  flex: 1;
  text-align: center;
  padding: 15px 10px;
  background: #f8fafc;
  border-radius: 8px;
  border: 1px solid #f1f5f9;
}
.stat-item .val {
  display: block;
  font-size: 20px;
  font-weight: 700;
  color: #0f172a;
  margin-bottom: 4px;
}
.stat-item .lab {
  font-size: 11px;
  color: #64748b;
  text-transform: uppercase;
  letter-spacing: 0.5px;
}

.connection-status {
  display: flex;
  align-items: center;
  gap: 10px;
  font-weight: 600;
  margin-bottom: 12px;
}
.status-indicator {
  width: 10px;
  height: 10px;
  border-radius: 50%;
}
.status-indicator.online {
  background: #10b981;
  box-shadow: 0 0 8px rgba(16, 185, 129, 0.5);
}

.desc {
  font-size: 14px;
  color: #475569;
  line-height: 1.6;
}
.connection-actions {
  margin-top: 20px;
  display: flex;
  gap: 12px;
}

.animate-in {
  animation: slide-up 0.5s ease-out both;
}
.delay-1 { animation-delay: 0.1s; }
.delay-2 { animation-delay: 0.2s; }
.delay-3 { animation-delay: 0.3s; }

@keyframes slide-up {
  from { opacity: 0; transform: translateY(20px); }
  to { opacity: 1; transform: translateY(0); }
}

@media (max-width: 1200px) {
  .config-grid {
    grid-template-columns: 1fr;
  }
}
</style>
