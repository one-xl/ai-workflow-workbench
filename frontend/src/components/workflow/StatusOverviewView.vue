<template>
  <main class="status-overview">
    <section class="hero">
      <div>
        <p class="eyebrow">Status Overview</p>
        <h1>{{ workflow.title }}</h1>
        <div class="meta-row">
          <el-tag>{{ controlModeLabel }}</el-tag>
          <el-tag type="info">{{ agentControlStyleLabel }}</el-tag>
          <el-tag type="success">{{ agentLabel }}</el-tag>
          <el-tag :type="sseConnected ? 'success' : 'info'">{{ sseConnected ? 'SSE 已连接' : 'SSE 未连接' }}</el-tag>
        </div>
        <p class="hint">当前由外部 Agent 控制 · 模式：轻量进度上报 · Web 端仅展示状态与交付结果</p>
      </div>
      <div class="hero-actions">
        <el-button type="primary" @click="showConnectDialog = true">复制给外部 Agent</el-button>
        <div class="progress-block">
          <span>{{ progress }}%</span>
          <el-progress :percentage="progress" :stroke-width="10" :show-text="false" />
          <small>{{ currentStage }}</small>
        </div>
      </div>
    </section>

    <section class="info-grid">
      <div class="info-card">
        <span class="label">当前节点</span>
        <strong>{{ currentNode?.title || '等待执行' }}</strong>
        <el-tag size="small" :type="statusTag(currentNode?.status)">{{ currentNode?.status || 'idle' }}</el-tag>
      </div>
      <div class="info-card">
        <span class="label">交付类型</span>
        <strong>{{ deliveryTypeLabel }}</strong>
      </div>
      <div class="info-card">
        <span class="label">交付状态</span>
        <el-tag :type="deliveryStatusTag">{{ deliveryStatusLabel }}</el-tag>
      </div>
      <div class="info-card">
        <span class="label">最近更新</span>
        <strong>{{ latestUpdateTime }}</strong>
      </div>
    </section>

    <section class="timeline-section">
      <div class="section-title">
        <span>节点时间线</span>
        <el-tag type="info">{{ nodes.length }} 个节点</el-tag>
      </div>
      <div class="timeline">
        <div v-for="node in nodes" :key="node.id" class="timeline-item" :class="[node.status, { 'input-dirty': node.input_dirty }]">
          <span class="dot"></span>
          <div class="timeline-content">
            <div class="timeline-header">
              <strong>{{ node.title }}</strong>
              <el-tag size="small" :type="statusTag(node.status)">{{ node.status }}</el-tag>
              <el-tag v-if="nodeHasArtifact(node)" size="small" type="success">有产物</el-tag>
              <el-tag v-if="node.input_dirty" size="small" type="warning">输入已变更</el-tag>
            </div>
            <p v-if="node.blocked_reason" class="summary warning-text">{{ node.blocked_reason }}</p>
            <p v-else-if="node.input_dirty && node.dirty_reason" class="summary warning-text">{{ node.dirty_reason }}</p>
            <p v-else-if="node.output_summary" class="summary">{{ truncate(node.output_summary, 80) }}</p>
          </div>
        </div>
      </div>
    </section>

    <section class="events-section">
      <div class="section-title">
        <span>最新外部事件</span>
        <el-button size="small" @click="$emit('refresh')">刷新</el-button>
      </div>
      <div v-for="event in visibleEvents" :key="event.id" class="event-row">
        <el-tag size="small" :type="eventTypeTag(event.event_type)">{{ event.event_type }}</el-tag>
        <span class="event-msg">{{ truncate(event.message, 60) }}</span>
        <small class="event-agent">{{ event.external_name || agentLabel }}</small>
        <small class="event-time">{{ formatTime(event.created_at) }}</small>
      </div>
      <el-empty v-if="visibleEvents.length === 0" description="暂无外部事件" />
    </section>

    <section class="delivery-section">
      <div class="section-title">
        <span>交付物摘要</span>
        <el-tag>{{ deliveryTypeLabel }}</el-tag>
      </div>
      <div class="delivery-actions">
        <template v-if="canOpenFolder">
          <el-button type="primary" @click="explainOpenFolder">打开文件夹</el-button>
          <el-button @click="copyPath">复制路径</el-button>
        </template>
        <template v-if="canDownload">
          <el-button type="success" @click="$emit('refresh-delivery')">刷新下载</el-button>
        </template>
      </div>
      <div v-if="workspacePath" class="path-box">
        <span>{{ workspacePath }}</span>
      </div>
      <div v-if="artifacts.length > 0" class="artifact-list">
        <div v-for="art in artifacts" :key="art.id" class="artifact-item">
          <el-tag size="small">{{ art.artifact_type }}</el-tag>
          <span>{{ art.name }}</span>
          <el-tag v-if="art.validation_status === 'warning'" size="small" type="warning">warning</el-tag>
        </div>
      </div>
      <el-empty v-if="artifacts.length === 0 && !workspacePath" description="暂无交付物" />
    </section>

    <section class="quality-section">
      <div class="section-title">
        <span>Quality Gate</span>
        <el-tag :type="qualityTag">{{ qualityStatusLabel }}</el-tag>
      </div>
      <div class="quality-info">
        <span v-if="qualityIssueCount > 0">{{ qualityIssueCount }} 个问题</span>
        <span v-else>无阻塞问题</span>
      </div>
      <el-button type="primary" size="small" @click="$emit('run-quality-gate')">运行质量检查</el-button>
    </section>

    <section class="plunger-section">
      <div class="section-title">
        <span>模型马桶塞</span>
        <el-tag :type="plungerOk ? 'success' : 'danger'">{{ plungerOk ? '连接正常' : '连接异常' }}</el-tag>
      </div>
      <p class="hint">模型马桶塞仅用于模型连接测试，不参与正式执行。</p>
      <el-button size="small" @click="$emit('open-model-plunger')">打开模型马桶塞</el-button>
    </section>

    <AgentConnectDialog v-model="showConnectDialog" :workflow-id="workflow.id" @refresh="$emit('refresh')" />
  </main>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { ElMessage } from 'element-plus'
import type { Artifact, ExternalEvent, Workflow, WorkflowNode } from '../../types'
import AgentConnectDialog from './AgentConnectDialog.vue'

const showConnectDialog = ref(false)

const props = defineProps<{
  workflow: Workflow
  nodes: WorkflowNode[]
  externalEvents: ExternalEvent[]
  artifacts: Artifact[]
  displaySummary?: any
  sseConnected: boolean
  plungerOk: boolean
}>()

defineEmits<{
  (e: 'refresh'): void
  (e: 'refresh-delivery'): void
  (e: 'run-quality-gate'): void
  (e: 'open-model-plunger'): void
  (e: 'open-debug'): void
  (e: 'open-full-canvas'): void
}>()

const progress = computed(() => Number(props.displaySummary?.progress ?? props.workflow.progress ?? 0))
const latestEvent = computed(() => props.displaySummary?.latest_external_event?.id ? props.displaySummary.latest_external_event : props.externalEvents[0])
const currentNode = computed(() => {
  const summaryNode = props.displaySummary?.current_node
  if (summaryNode?.id) return summaryNode
  return props.nodes.find(n => ['running', 'waiting_user', 'blocked', 'failed'].includes(n.status)) ||
    props.nodes.find(n => n.status === 'pending') ||
    props.nodes[0]
})
const currentStage = computed(() => currentNode.value?.title || latestEvent.value?.message || '等待执行')

const controlModeLabel = computed(() => {
  const map: Record<string, string> = {
    web_internal: 'Web 内置总控',
    web_external_controlled: 'Web 外部受控',
    ide_controlled: 'IDE 外部总控',
    mcp_controlled: 'MCP 外部总控',
    api_controlled: 'API 外部总控',
    manual: '手动模式',
  }
  return map[props.workflow.control_mode || 'web_internal'] || props.workflow.control_mode || '未知模式'
})

const agentControlStyleLabel = computed(() => {
  const map: Record<string, string> = {
    telemetry: '轻量上报',
    executor: '执行器',
    orchestrator: '总控 Agent',
  }
  return map[props.workflow.agent_control_style || 'orchestrator'] || props.workflow.agent_control_style || '总控 Agent'
})

const agentLabel = computed(() => props.workflow.external_orchestrator_name || props.workflow.external_orchestrator_source || 'External Agent')

const deliveryTypeLabel = computed(() => {
  const map: Record<string, string> = {
    code_project: '代码项目',
    image_result: '图片生成',
    video_result: '视频生成',
    document_result: '文档交付',
    mixed: '混合交付',
  }
  return map[props.workflow.delivery_type || ''] || props.workflow.delivery_type || '未指定'
})

const deliveryStatusLabel = computed(() => {
  const map: Record<string, string> = {
    not_started: '未开始',
    in_progress: '进行中',
    packaged: '已打包',
    delivered: '已交付',
  }
  return map[props.workflow.delivery_status || 'not_started'] || props.workflow.delivery_status || '未开始'
})

const deliveryStatusTag = computed(() => {
  const s = props.workflow.delivery_status
  if (s === 'packaged' || s === 'delivered') return 'success'
  if (s === 'in_progress') return 'warning'
  return 'info'
})

const latestUpdateTime = computed(() => {
  const t = latestEvent.value?.created_at || props.workflow.updated_at
  return t ? formatTime(t) : '--'
})

const visibleEvents = computed(() => props.externalEvents.slice(0, 10))

const workspacePath = computed(() => props.displaySummary?.workspace?.path || props.workflow.local_workspace_path || props.workflow.external_workspace_path || '')
const deliveryOpenMode = computed(() => props.displaySummary?.delivery_open_mode || props.workflow.delivery_open_mode || 'none')
const canOpenFolder = computed(() => ['open_folder', 'both'].includes(deliveryOpenMode.value) && !!workspacePath.value)
const canDownload = computed(() => ['download', 'both'].includes(deliveryOpenMode.value) || props.artifacts.some(a => a.download_url))

const qualityStatus = computed(() => props.displaySummary?.quality_gate?.status || 'not_checked')
const qualityTag = computed(() => qualityStatus.value === 'pass' || qualityStatus.value === 'force_passed' ? 'success' : qualityStatus.value === 'not_checked' ? 'info' : 'danger')
const qualityStatusLabel = computed(() => {
  const map: Record<string, string> = { pass: '通过', fail: '未通过', force_passed: '强制通过', not_checked: '未检查' }
  return map[qualityStatus.value] || qualityStatus.value
})
const qualityIssueCount = computed(() => props.displaySummary?.quality_gate?.issue_count || 0)

function nodeHasArtifact(node: WorkflowNode) {
  return node.artifact_type || node.output_summary
}

function statusTag(status?: string) {
  if (status === 'completed') return 'success'
  if (status === 'failed' || status === 'blocked') return 'danger'
  if (status === 'running') return 'warning'
  return 'info'
}

function eventTypeTag(type: string) {
  if (type.includes('failed') || type.includes('rejected')) return 'danger'
  if (type.includes('completed') || type.includes('success')) return 'success'
  if (type.includes('progress') || type.includes('running')) return 'warning'
  return 'info'
}

function truncate(text: string, max: number) {
  if (!text) return ''
  return text.length > max ? text.slice(0, max) + '...' : text
}

function formatTime(value?: string) {
  if (!value) return ''
  return new Date(value).toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit', second: '2-digit' })
}

async function copyPath() {
  if (!workspacePath.value) return
  await navigator.clipboard.writeText(workspacePath.value)
  ElMessage.success('路径已复制')
}

function explainOpenFolder() {
  ElMessage.info('Web 后端不会直接打开本地目录。请复制路径，或通过已连接的 IDE 插件打开。')
}
</script>

<style scoped>
.status-overview {
  flex: 1;
  overflow: auto;
  padding: 18px;
  background: #f6f8fb;
}
.hero,
.info-card,
.timeline-section,
.events-section,
.delivery-section,
.quality-section,
.plunger-section {
  background: #fff;
  border: 1px solid #e5e7eb;
  border-radius: 8px;
}
.hero {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 24px;
  padding: 20px;
}
.eyebrow {
  margin: 0 0 6px;
  color: #64748b;
  font-size: 12px;
  text-transform: uppercase;
}
h1 {
  margin: 0;
  color: #111827;
}
.meta-row {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 8px;
}
.hint {
  margin: 8px 0 0;
  color: #94a3b8;
  font-size: 13px;
}
.progress-block {
  width: 260px;
  text-align: right;
}
.hero-actions {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 12px;
}
.progress-block span {
  font-size: 28px;
  font-weight: 700;
}
.info-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 14px;
  margin-top: 14px;
}
.info-card {
  padding: 16px;
  text-align: center;
}
.info-card .label {
  display: block;
  color: #64748b;
  font-size: 12px;
  margin-bottom: 6px;
}
.info-card strong {
  display: block;
  font-size: 15px;
  margin-bottom: 6px;
}
.timeline-section,
.events-section,
.delivery-section,
.quality-section,
.plunger-section {
  padding: 16px;
  margin-top: 14px;
}
.section-title {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 12px;
  font-weight: 700;
}
.timeline {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.timeline-item {
  display: flex;
  gap: 12px;
  align-items: flex-start;
  padding: 10px;
  border-radius: 6px;
  background: #f8fafc;
}
.timeline-item.completed { border-left: 3px solid #22c55e; }
.timeline-item.running { border-left: 3px solid #f59e0b; }
.timeline-item.failed, .timeline-item.blocked { border-left: 3px solid #ef4444; }
.timeline-item.pending { border-left: 3px solid #cbd5e1; }
.timeline-item.input-dirty { border-left: 3px solid #f59e0b; background: #fffbeb; }
.warning-text { color: #d97706 !important; font-weight: 500; }
.dot {
  width: 10px;
  height: 10px;
  margin-top: 4px;
  border-radius: 50%;
  background: #cbd5e1;
  flex-shrink: 0;
}
.timeline-item.running .dot { background: #f59e0b; }
.timeline-item.completed .dot { background: #22c55e; }
.timeline-item.failed .dot, .timeline-item.blocked .dot { background: #ef4444; }
.timeline-content { flex: 1; }
.timeline-header {
  display: flex;
  align-items: center;
  gap: 8px;
}
.summary {
  margin: 4px 0 0;
  color: #64748b;
  font-size: 13px;
}
.event-row {
  display: grid;
  grid-template-columns: 140px minmax(0, 1fr) 120px 100px;
  gap: 10px;
  padding: 8px 0;
  border-top: 1px solid #f1f5f9;
  align-items: center;
}
.event-msg { color: #334155; }
.event-agent { color: #64748b; }
.event-time { color: #94a3b8; text-align: right; }
.delivery-actions {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
  margin-bottom: 10px;
}
.path-box {
  padding: 10px;
  border: 1px dashed #cbd5e1;
  border-radius: 6px;
  color: #334155;
  word-break: break-all;
  margin-bottom: 10px;
}
.artifact-list {
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.artifact-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px;
  background: #f8fafc;
  border-radius: 4px;
}
.quality-info {
  margin-bottom: 10px;
  font-size: 14px;
}
@media (max-width: 768px) {
  .hero { display: block; }
  .progress-block { width: auto; text-align: left; margin-top: 14px; }
  .info-grid { grid-template-columns: repeat(2, 1fr); }
  .event-row { grid-template-columns: 1fr; gap: 4px; }
}
</style>
