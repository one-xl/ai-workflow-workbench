<template>
  <aside
    class="workflow-right-panel"
    :class="{ collapsed }"
    :style="panelStyle"
  >
    <div v-if="!collapsed" class="resize-handle" @mousedown="startResize" />
    <button class="collapse-btn" @click="collapsed = !collapsed">{{ collapsed ? '<' : '>' }}</button>

    <div v-if="!collapsed" class="panel-drag-header" @mousedown="startDrag">
      <span>{{ panelTitle }}</span>
      <span class="drag-hint">拖动面板</span>
    </div>

    <div v-if="!collapsed" class="panel-inner">
      <el-tabs v-model="active" class="panel-tabs" @tab-change="$emit('tab-change', active)">
        <el-tab-pane label="节点详情" name="node">
          <NodeControlPanel
            :node="selectedNode"
            :actions="actions"
            :logs="logs"
            :context-requests="contextRequests"
            @update-node="$emit('update-node', $event)"
            @save-node="$emit('save-node')"
            @run-node="$emit('run-node')"
            @orchestrator-run-node="$emit('orchestrator-run-node')"
            @decompose-node="$emit('decompose-node')"
            @skip-node="$emit('skip-node')"
            @request-context="$emit('request-context')"
            @open-panel="active = $event"
            @open-model-plunger="$emit('open-model-plunger')"
            @check-contracts="$emit('check-contracts')"
          />
        </el-tab-pane>

        <el-tab-pane label="上下文记忆" name="contexts">
          <el-table v-if="contexts.length" :data="contexts" size="small" height="520">
            <el-table-column prop="context_type" label="类型" width="120" />
            <el-table-column prop="key" label="Key" width="140" />
            <el-table-column prop="summary" label="摘要" show-overflow-tooltip />
            <el-table-column label="锁定" width="70">
              <template #default="{ row }">
                <el-tag size="small" :type="row.is_locked ? 'success' : 'info'">{{ row.is_locked ? '是' : '否' }}</el-tag>
              </template>
            </el-table-column>
          </el-table>
          <el-empty v-else description="暂无上下文记忆" />
        </el-tab-pane>

        <el-tab-pane label="API 契约" name="contracts">
          <el-table v-if="contracts.length" :data="contracts" size="small" height="520">
            <el-table-column prop="context_type" label="类型" width="120" />
            <el-table-column prop="key" label="契约" width="140" />
            <el-table-column prop="value_json" label="内容" show-overflow-tooltip />
          </el-table>
          <el-empty v-else description="暂无已锁定 API 契约" />
        </el-tab-pane>

        <el-tab-pane label="执行日志" name="logs">
          <el-table v-if="filteredLogs.length" :data="filteredLogs" size="small" height="520">
            <el-table-column prop="status" label="状态" width="90" />
            <el-table-column prop="error_message" label="错误" show-overflow-tooltip />
            <el-table-column prop="duration_ms" label="耗时" width="90" />
            <el-table-column prop="created_at" label="时间" width="150" />
          </el-table>
          <el-empty v-else :description="selectedNode ? '当前节点暂无执行日志' : '当前工作流暂无执行日志'" />
        </el-tab-pane>

        <el-tab-pane label="模型调用" name="modelCalls">
          <el-table v-if="modelCalls.length" :data="modelCalls" size="small" height="520">
            <el-table-column prop="model" label="模型" width="150" />
            <el-table-column prop="status" label="状态" width="90" />
            <el-table-column prop="diagnosis" label="诊断" show-overflow-tooltip />
            <el-table-column prop="latency_ms" label="耗时" width="90" />
          </el-table>
          <el-empty v-else description="暂无模型调用记录，或模型马桶塞未开启" />
        </el-tab-pane>

        <el-tab-pane label="总控决策" name="decisions">
          <div v-if="decisions.length" class="list-stack">
            <div v-for="item in decisions" :key="item.id" class="mini-card">
              <el-tag size="small">{{ item.decision_type }}</el-tag>
              <strong>{{ item.next_action || item.reason }}</strong>
              <p>{{ item.reason }}</p>
            </div>
          </div>
          <el-empty v-else description="暂无总控决策记录" />
        </el-tab-pane>

        <el-tab-pane label="问题诊断" name="diagnostics">
          <slot name="diagnostics" />
        </el-tab-pane>

        <el-tab-pane label="导出结果" name="exports">
          <slot name="exports" />
        </el-tab-pane>

        <el-tab-pane label="上下文请求" name="contextRequests">
          <div v-if="contextRequests.length" style="margin-bottom: 8px">
            <el-button size="small" type="primary" :disabled="!hasPendingRequests" @click="$emit('resume-orchestrator')">
              批准后继续总控运行
            </el-button>
          </div>
          <el-table v-if="contextRequests.length" :data="contextRequests" size="small" height="480">
            <el-table-column prop="node_id" label="节点" width="70" />
            <el-table-column prop="request_type" label="类型" width="130" />
            <el-table-column prop="reason" label="原因" show-overflow-tooltip />
            <el-table-column prop="status" label="状态" width="80">
              <template #default="{ row }">
                <el-tag size="small" :type="row.status === 'pending' ? 'warning' : row.status === 'fulfilled' ? 'success' : 'info'">{{ row.status }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column label="操作" width="130">
              <template #default="{ row }">
                <template v-if="row.status === 'pending'">
                  <el-button size="small" type="success" @click="$emit('approve-request', row.id)">批准</el-button>
                  <el-button size="small" type="danger" @click="$emit('reject-request', row.id)">拒绝</el-button>
                </template>
                <span v-else class="muted">-</span>
              </template>
            </el-table-column>
          </el-table>
          <el-empty v-else description="暂无上下文请求" />
        </el-tab-pane>

        <el-tab-pane label="披露记录" name="disclosures">
          <el-table v-if="disclosures.length" :data="disclosures" size="small" height="520">
            <el-table-column prop="disclosure_level" label="等级" width="70" />
            <el-table-column prop="disclosure_reason" label="原因" show-overflow-tooltip />
            <el-table-column prop="requested_by" label="请求者" width="100" />
          </el-table>
          <el-empty v-else description="当前节点暂无披露记录" />
        </el-tab-pane>

        <el-tab-pane label="外部事件" name="externalEvents">
          <div v-if="rejectedEvents.length" class="rejected-events-section">
            <div class="section-header">
              <el-tag type="danger" size="small">Rejected ({{ rejectedEvents.length }})</el-tag>
            </div>
            <div v-for="evt in rejectedEvents" :key="evt.id" class="rejected-event-card">
              <div class="rejected-event-header">
                <el-tag type="danger" size="small">{{ evt.event_type }}</el-tag>
                <span class="rejected-event-time">{{ evt.created_at }}</span>
              </div>
              <div class="rejected-event-message">{{ evt.message }}</div>
              <div v-if="evt.payload_json" class="rejected-event-payload">
                <code>{{ formatPayload(evt.payload_json) }}</code>
              </div>
            </div>
          </div>
          <el-divider v-if="rejectedEvents.length && normalEvents.length" content-position="left">全部事件</el-divider>
          <el-table v-if="normalEvents.length" :data="normalEvents" size="small" :height="rejectedEvents.length ? 320 : 520">
            <el-table-column label="状态" width="40">
              <template #default="{ row }">
                <span :class="isRejectedEvent(row.event_type) ? 'evt-dot-rejected' : 'evt-dot-ok'" />
              </template>
            </el-table-column>
            <el-table-column prop="event_type" label="事件" width="160" />
            <el-table-column prop="node_id" label="节点" width="70" />
            <el-table-column prop="progress" label="进度" width="70" />
            <el-table-column prop="message" label="消息" show-overflow-tooltip />
            <el-table-column prop="external_trace_id" label="Trace" width="150" show-overflow-tooltip />
            <el-table-column prop="created_at" label="时间" width="150" />
          </el-table>
          <el-empty v-if="!externalEvents.length" description="暂无外部工具事件" />
        </el-tab-pane>

        <el-tab-pane label="交付中心" name="delivery">
          <DeliveryCenter
            :artifacts="deliveryArtifacts"
            :delivery-type="deliveryType"
            :delivery-status="deliveryStatus"
            :total="deliveryArtifacts.length"
            @refresh="$emit('refresh-delivery')"
          />
        </el-tab-pane>

        <el-tab-pane label="质量门禁" name="qualityGate">
          <QualityGatePanel
            :workflow-id="workflowId"
            @refresh="$emit('refresh-quality-gate')"
          />
        </el-tab-pane>
      </el-tabs>
    </div>
  </aside>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import type { Artifact, ExecutionLog, ExternalEvent, WorkflowNode } from '../../types'
import type { WorkflowActionState } from '../../composables/useWorkflowActions'
import NodeControlPanel from './NodeControlPanel.vue'
import DeliveryCenter from './DeliveryCenter.vue'
import QualityGatePanel from './QualityGatePanel.vue'

const props = defineProps<{
  modelValue: string
  workflowId: number
  selectedNode?: WorkflowNode
  actions: Record<string, WorkflowActionState>
  contexts: any[]
  contracts: any[]
  logs: ExecutionLog[]
  modelCalls: any[]
  decisions: any[]
  contextRequests: any[]
  disclosures: any[]
  externalEvents: ExternalEvent[]
  deliveryArtifacts: Artifact[]
  deliveryType: string
  deliveryStatus: string
}>()

const emit = defineEmits<{
  'update:modelValue': [tab: string]
  'tab-change': [tab: string]
  'update-node': [patch: Partial<WorkflowNode>]
  'save-node': []
  'run-node': []
  'orchestrator-run-node': []
  'decompose-node': []
  'skip-node': []
  'request-context': []
  'open-model-plunger': []
  'check-contracts': []
  'approve-request': [requestId: number]
  'reject-request': [requestId: number]
  'resume-orchestrator': []
  'refresh-delivery': []
  'refresh-quality-gate': []
}>()

const active = ref(props.modelValue)
const collapsed = ref(false)
const width = ref(520)
const position = ref({ x: Math.max(window.innerWidth - 560, 24), y: 96 })

watch(() => props.modelValue, value => { active.value = value })
watch(active, value => emit('update:modelValue', value))

const panelTitle = computed(() => props.selectedNode ? `节点详情：${props.selectedNode.title}` : '节点详情面板')
const panelStyle = computed(() => ({
  width: collapsed.value ? '44px' : `${width.value}px`,
  left: `${position.value.x}px`,
  top: `${position.value.y}px`,
}))

const filteredLogs = computed(() => {
  if (!props.selectedNode) return props.logs
  return props.logs.filter(log => log.node_id === props.selectedNode?.id)
})

const hasPendingRequests = computed(() => props.contextRequests.some(r => r.status === 'pending'))

const rejectedEventTypes = new Set([
  'external_access_rejected', 'external_writeback_rejected', 'external_delivery_rejected',
  'external_self_optimization_rejected', 'external_contract_lock_rejected',
])

const rejectedEvents = computed(() => props.externalEvents.filter(e => rejectedEventTypes.has(e.event_type)))
const normalEvents = computed(() => props.externalEvents)

function isRejectedEvent(eventType: string): boolean {
  return rejectedEventTypes.has(eventType)
}

function formatPayload(payloadJSON: string): string {
  try {
    const obj = JSON.parse(payloadJSON)
    return JSON.stringify(obj, null, 2)
  } catch {
    return payloadJSON
  }
}

function startResize(event: MouseEvent) {
  const startX = event.clientX
  const startWidth = width.value
  const move = (e: MouseEvent) => {
    width.value = Math.min(820, Math.max(380, startWidth - (e.clientX - startX)))
  }
  const up = () => {
    window.removeEventListener('mousemove', move)
    window.removeEventListener('mouseup', up)
  }
  window.addEventListener('mousemove', move)
  window.addEventListener('mouseup', up)
}

function startDrag(event: MouseEvent) {
  if ((event.target as HTMLElement).closest('button, .el-tabs__header')) return
  const startX = event.clientX
  const startY = event.clientY
  const initial = { ...position.value }
  const move = (e: MouseEvent) => {
    position.value = {
      x: Math.min(window.innerWidth - width.value - 16, Math.max(16, initial.x + e.clientX - startX)),
      y: Math.min(window.innerHeight - 120, Math.max(56, initial.y + e.clientY - startY)),
    }
  }
  const up = () => {
    window.removeEventListener('mousemove', move)
    window.removeEventListener('mouseup', up)
  }
  window.addEventListener('mousemove', move)
  window.addEventListener('mouseup', up)
}
</script>

<style scoped>
.workflow-right-panel {
  position: fixed;
  right: auto;
  bottom: auto;
  height: calc(100vh - 130px);
  min-height: 360px;
  border: 1px solid #e5e7eb;
  border-radius: 8px;
  background: #fff;
  transition: width 0.2s, height 0.2s;
  box-shadow: 0 16px 36px rgba(15, 23, 42, 0.12);
  z-index: 900;
  overflow: hidden;
}
.workflow-right-panel.collapsed {
  height: 44px;
  background: #f8fafc;
}
.panel-drag-header {
  height: 34px;
  padding: 0 12px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  border-bottom: 1px solid #eef2f7;
  background: #f8fafc;
  color: #334155;
  font-size: 13px;
  font-weight: 600;
  cursor: move;
  user-select: none;
}
.drag-hint {
  color: #94a3b8;
  font-size: 12px;
  font-weight: 400;
}
.panel-inner {
  height: calc(100% - 34px);
  overflow: hidden;
  padding: 0 12px 12px;
}
.panel-tabs {
  height: 100%;
}
.resize-handle {
  position: absolute;
  top: 0;
  left: -4px;
  width: 8px;
  height: 100%;
  cursor: col-resize;
  z-index: 2;
}
.collapse-btn {
  position: absolute;
  top: 6px;
  left: -19px;
  width: 19px;
  height: 34px;
  border: 1px solid #e5e7eb;
  border-right: none;
  border-radius: 6px 0 0 6px;
  background: #fff;
  cursor: pointer;
  z-index: 3;
}
.list-stack {
  display: flex;
  flex-direction: column;
  gap: 10px;
}
.mini-card {
  border: 1px solid #e5e7eb;
  border-radius: 8px;
  padding: 10px;
}
.mini-card strong {
  display: block;
  margin-top: 8px;
}
.mini-card p {
  margin: 6px 0 0;
  color: #64748b;
  font-size: 13px;
}
.rejected-events-section {
  margin-bottom: 8px;
}
.section-header {
  margin-bottom: 8px;
}
.rejected-event-card {
  border: 1px solid #fecaca;
  border-radius: 6px;
  padding: 8px 10px;
  margin-bottom: 6px;
  background: #fef2f2;
}
.rejected-event-header {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 4px;
}
.rejected-event-time {
  color: #909399;
  font-size: 12px;
}
.rejected-event-message {
  font-size: 13px;
  color: #64748b;
  margin-bottom: 4px;
}
.rejected-event-payload code {
  font-size: 11px;
  color: #909399;
  word-break: break-all;
  white-space: pre-wrap;
}
.evt-dot-ok,
.evt-dot-rejected {
  display: inline-block;
  width: 8px;
  height: 8px;
  border-radius: 50%;
}
.evt-dot-ok {
  background: #10b981;
}
.evt-dot-rejected {
  background: #ef4444;
}
@media (max-width: 900px) {
  .workflow-right-panel {
    left: 12px !important;
    right: 12px;
    width: calc(100vw - 24px) !important;
  }
}
</style>
