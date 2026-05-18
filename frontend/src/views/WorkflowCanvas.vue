<template>
  <div class="canvas-page" v-if="detail">
    <WorkflowActionBar
      :workflow="detail.workflow"
      :actions="workflowActions"
      :selected-node-id="selected?.id"
      :failed-count="failedNodes.length"
      :model-plunger-status="modelPlungerStatus"
      :sse-connected="sseConnected"
      :current-view-mode="activeDisplayMode"
      @action="handleWorkflowAction"
      @open-panel="openPanel"
      @open-agent-dialog="showAgentConnectDialog = true"
      @view-switch="changeDisplayMode"
    />

    <section v-if="detail.workflow.external_control_enabled || detail.workflow.orchestrator_mode === 'external'" class="external-control-strip">
      <div class="strip-info">
        <strong>{{ controlModeLabel }}</strong>
        <span v-if="externalToolLabel" class="external-muted">Agent: {{ externalToolLabel }}</span>
        <span v-if="detail.workflow.external_orchestrator_source && detail.workflow.external_orchestrator_source !== 'unknown'" class="external-muted">Source: {{ detail.workflow.external_orchestrator_source }}</span>
        <span v-if="detail.workflow.external_trace_id" class="external-muted">Trace: {{ detail.workflow.external_trace_id }}</span>
        <span v-if="!externalToolLabel && detail.workflow.orchestrator_mode === 'external'" class="external-muted external-unspecified">External Agent not specified</span>
      </div>
      <div class="external-actions">
        <el-tag v-if="detail.workflow.external_control_enabled" size="small" :type="detail.workflow.external_control_read_only ? 'warning' : 'success'">
          {{ detail.workflow.external_control_read_only ? 'Read only' : 'Writable' }}
        </el-tag>
        <el-tag v-if="detail.workflow.external_control_scopes" size="small" type="info">
          Scopes: {{ detail.workflow.external_control_scopes }}
        </el-tag>
        <el-tag v-if="detail.workflow.external_control_expires_at" size="small" type="info">
          Expires: {{ formatExpiry(detail.workflow.external_control_expires_at) }}
        </el-tag>
        <el-button size="small" type="primary" @click="showAgentConnectDialog = true">外部 Agent 接入</el-button>
      </div>
    </section>

    <el-dialog v-model="showExternalControlDialog" title="Generate External Control Token" width="560px" :close-on-click-modal="false">
      <el-form label-width="120px">
        <el-form-item label="Read-only">
          <el-switch v-model="extCtrlForm.read_only" @change="onReadOnlyChange" />
          <span class="form-hint">Read-only tokens can only read state and request context.</span>
        </el-form-item>
        <el-form-item label="Orchestrator">
          <el-input v-model="extCtrlForm.external_orchestrator_name" placeholder="e.g. Codex, Cursor, MiMo" />
        </el-form-item>
        <el-form-item label="Source">
          <el-select v-model="extCtrlForm.external_orchestrator_source" style="width: 100%">
            <el-option label="codex" value="codex" />
            <el-option label="gemini" value="gemini" />
            <el-option label="mimo" value="mimo" />
            <el-option label="cursor" value="cursor" />
            <el-option label="claude_code" value="claude_code" />
            <el-option label="antigravity" value="antigravity" />
            <el-option label="mcp_client" value="mcp_client" />
            <el-option label="ide_plugin" value="ide_plugin" />
            <el-option label="api" value="api" />
            <el-option label="custom_agent" value="custom_agent" />
            <el-option label="unknown" value="unknown" />
          </el-select>
        </el-form-item>
        <el-form-item label="Session ID">
          <el-input v-model="extCtrlForm.external_session_id" placeholder="optional session id" />
        </el-form-item>
        <el-form-item label="Expiry (hours)">
          <el-input-number v-model="extCtrlForm.expires_in_hours" :min="1" :max="168" />
        </el-form-item>
        <el-form-item label="Permission">
          <el-radio-group v-model="scopePreset" @change="onPresetChange">
            <el-radio value="readonly">Read-only observer</el-radio>
            <el-radio value="executor">External executor</el-radio>
            <el-radio value="orchestrator">External orchestrator</el-radio>
            <el-radio value="admin">Admin</el-radio>
            <el-radio value="custom">Custom</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item v-if="scopePreset === 'custom'" label="Scopes">
          <el-checkbox-group v-model="extCtrlForm.scopes">
            <el-checkbox v-for="s in allScopes" :key="s" :value="s" :disabled="extCtrlForm.read_only && !readOnlyScopes.includes(s)">{{ s }}</el-checkbox>
          </el-checkbox-group>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showExternalControlDialog = false">Cancel</el-button>
        <el-button type="primary" @click="submitExternalControl">Generate Token</el-button>
      </template>
    </el-dialog>

    <el-alert
      v-if="lastExternalToken"
      type="warning"
      show-icon
      :closable="true"
      class="canvas-status-alert"
      title="External control token is shown once. Copy it now and store it securely."
      @close="lastExternalToken = ''"
    >
      <template #default>
        <div class="token-detail">
          <div class="token-line">
            <code>{{ lastExternalToken }}</code>
            <el-button size="small" @click="copyExternalInfo">Copy External API info</el-button>
          </div>
          <div class="token-meta">
            <el-tag size="small" :type="lastExternalReadOnly ? 'warning' : 'success'">{{ lastExternalReadOnly ? 'Read only' : 'Writable' }}</el-tag>
            <el-tag size="small" type="info">Expires: {{ lastExternalExpiresAt }}</el-tag>
            <el-tag size="small" type="info">Scopes: {{ lastExternalScopes.join(', ') }}</el-tag>
          </div>
        </div>
      </template>
    </el-alert>

    <el-alert
      v-if="modelPlungerStatus?.ok === false"
      type="error"
      show-icon
      :closable="false"
      title="模型马桶塞服务不可用"
      :description="modelPlungerStatus.message"
      class="canvas-status-alert"
    >
      <template #default>
        <el-button size="small" type="danger" @click="checkModelPlunger">检查连接</el-button>
        <el-button size="small" @click="openModelPlunger">打开模型马桶塞</el-button>
        <el-button size="small" @click="openPanel('modelCalls')">查看模型调用</el-button>
      </template>
    </el-alert>

    <section class="display-mode-bar">
      <div>
        <strong>视图</strong>
        <span class="display-mode-current">{{ activeDisplayModeLabel }}</span>
      </div>
      <el-radio-group v-model="displayModeSelection" size="small" @change="changeDisplayMode">
        <el-radio-button value="status_overview">状态概览</el-radio-button>
        <el-radio-button value="debug">完整画布</el-radio-button>
        <el-radio-button value="debug_detail">调试详情</el-radio-button>
      </el-radio-group>
    </section>

    <NextStepSuggestion
      v-if="showDebugCanvas"
      class="canvas-suggestion"
      :suggestion="suggestion"
      @run-action="runSuggestionAction"
      @refresh="loadSuggestion"
    />

    <StatusOverviewView
      v-if="activeDisplayMode === 'status_overview'"
      :workflow="detail.workflow"
      :nodes="detail.nodes"
      :external-events="externalEvents"
      :artifacts="deliveryArtifacts"
      :display-summary="displaySummary"
      :sse-connected="sseConnected"
      :plunger-ok="modelPlungerStatus.ok"
      @open-debug="changeDisplayMode('debug')"
      @open-full-canvas="changeDisplayMode('debug')"
      @refresh="refreshDisplayData"
      @refresh-delivery="loadDelivery"
      @run-quality-gate="runQualityGateFromMode"
      @open-model-plunger="openModelPlunger"
    />

    <CodingModeView
      v-if="activeDisplayMode === 'coding'"
      :workflow="detail.workflow"
      :nodes="detail.nodes"
      :external-events="externalEvents"
      :artifacts="deliveryArtifacts"
      :display-summary="displaySummary"
      :artifact-tree="artifactTree"
      :sse-connected="sseConnected"
      @open-debug="changeDisplayMode('debug')"
      @refresh="refreshDisplayData"
      @refresh-delivery="loadDelivery"
      @run-quality-gate="runQualityGateFromMode"
      @export="handleExport"
    />

    <MediaModeView
      v-else-if="activeDisplayMode === 'media'"
      :workflow="detail.workflow"
      :external-events="externalEvents"
      :artifacts="deliveryArtifacts"
      :display-summary="displaySummary"
      :media-preview="mediaPreview"
      :sse-connected="sseConnected"
      @open-debug="changeDisplayMode('debug')"
      @refresh="refreshDisplayData"
      @regenerate="openPanel('delivery')"
    />

    <div v-if="showDebugCanvas" class="canvas-workspace">
      <div class="flow-wrap">
        <!-- Canvas Progress Overlay -->
        <div class="canvas-progress-overlay">
          <div class="progress-info">
            <span class="label">工作流总进度</span>
            <span class="percentage">{{ detail.workflow.progress }}%</span>
          </div>
          <el-progress 
            :percentage="detail.workflow.progress" 
            :stroke-width="10" 
            :show-text="false"
            :status="detail.workflow.status === 'completed' ? 'success' : (detail.workflow.status === 'failed' ? 'exception' : '')"
            class="main-progress"
          />
        </div>

        <div v-if="!loading && detail.nodes.length === 0" class="canvas-empty-guide">
          <el-empty description="当前工作流暂无节点">
            <p class="muted">这可能是因为初始化拆解失败，或者你清空了所有节点。</p>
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
            <div
              class="node-card"
              :class="`status-${props.data.status}`"
              @contextmenu.prevent="openNodeContextMenu($event, props.data.nodeId)"
            >
              <div class="status-indicator"></div>
              <div class="node-content">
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
                  <el-tag v-if="props.data.inputDirty" size="small" type="warning">输入已变更</el-tag>
                  <span>{{ props.data.childCount ? `${props.data.childCount} 子节点` : props.data.status }}</span>
                </div>
              </div>
            </div>
          </template>
        </VueFlow>
      </div>

      <WorkflowRightPanel
        v-model="activePanel"
        :workflow-id="workflowId"
        :selected-node="selected"
        :actions="workflowActions"
        :contexts="contexts"
        :contracts="contracts"
        :logs="logs"
        :model-calls="modelCalls"
        :decisions="recentDecisions"
        :context-requests="contextRequests"
        :disclosures="nodeDisclosures"
        :external-events="externalEvents"
        :delivery-artifacts="deliveryArtifacts"
        :delivery-type="deliveryType"
        :delivery-status="deliveryStatus"
        :node-inputs="nodeInputs"
        :view-mode="activeDisplayMode"
        @tab-change="loadPanelData"
        @update-node="updateSelectedDraft"
        @save-node="saveNode"
        @run-node="runNode"
        @orchestrator-run-node="orchestratorRunNode"
        @decompose-node="decompose"
        @skip-node="skipNode"
        @request-context="showManualRequest = true"
        @open-model-plunger="openModelPlunger"
        @check-contracts="checkContracts"
        @approve-request="approveContextRequest"
        @reject-request="rejectContextRequest"
        @resume-orchestrator="resumeAfterContextApproved"
        @refresh-delivery="loadDelivery"
        @refresh-quality-gate="loadQualityGate"
        @delete-node="openDeleteNode"
      >
        <template #diagnostics>
          <NextStepSuggestion :suggestion="suggestion" @run-action="runSuggestionAction" @refresh="loadSuggestion" />
        </template>
        <template #exports>
          <el-space wrap>
            <el-button type="primary" @click="handleExport('markdown')">导出 Markdown</el-button>
            <el-button @click="handleExport('json')">导出 JSON</el-button>
            <el-button @click="handleExport('development_plan')">项目开发计划</el-button>
            <el-button @click="handleExport('code_tasks')">代码任务清单</el-button>
          </el-space>
        </template>
      </WorkflowRightPanel>
    </div>

    <CommandPalette v-if="showDebugCanvas" :commands="commands" @run="handleWorkflowAction" />

    <el-dialog v-if="showDebugCanvas" v-model="showManualRequest" title="手动请求上下文" width="500px">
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

    <el-dialog v-model="showDeleteNodeDialog" title="删除节点" width="520px" :close-on-click-modal="false">
      <div v-if="deleteNodeImpact">
        <el-alert type="warning" show-icon :closable="false" style="margin-bottom: 16px">
          <template #title>
            确认删除节点「{{ deleteNodeImpact.title }}」？
          </template>
          <template #default>
            <p v-if="deleteNodeImpact.downstreamCount > 0">
              该节点有 <strong>{{ deleteNodeImpact.downstreamCount }}</strong> 个下游连线，删除后下游节点将标记为需要重新检查。
            </p>
            <p v-else>该节点没有下游依赖，可以安全删除。</p>
          </template>
        </el-alert>
        <el-form label-width="100px">
          <el-form-item label="删除模式">
            <el-radio-group v-model="deleteNodeForm.delete_mode">
              <el-radio value="delete_and_mark_downstream_dirty">删除并标记下游脏</el-radio>
              <el-radio value="delete_node_and_edges">删除节点和所有连线</el-radio>
              <el-radio value="disable_node">仅禁用节点</el-radio>
            </el-radio-group>
          </el-form-item>
          <el-form-item label="删除原因">
            <el-input v-model="deleteNodeForm.reason" type="textarea" placeholder="可选：说明为什么删除该节点" />
          </el-form-item>
        </el-form>
      </div>
      <template #footer>
        <el-button @click="showDeleteNodeDialog = false">取消</el-button>
        <el-button type="danger" @click="confirmDeleteNode">确认删除</el-button>
      </template>
    </el-dialog>

    <div
      v-if="showDebugCanvas && orchestratorVisible"
      class="orchestrator-panel"
      :class="{ collapsed: orchestratorCollapsed }"
      :style="{ left: `${orchestratorPosition.x}px`, top: `${orchestratorPosition.y}px` }"
    >
      <div class="panel-header" @mousedown="startOrchestratorDrag">
        <span>总控智能体状态: {{ agentStateStatusLabel }}</span>
        <el-tag v-if="agentState?.status === 'waiting_user'" size="small" type="warning" effect="dark" style="margin-left: 10px">
          需要操作
        </el-tag>
        <el-tag v-else-if="agentState?.state_json" size="small" type="info" effect="dark" style="margin-left: 10px">
          {{ agentStatePhase }}
        </el-tag>
        <div class="panel-header-actions">
          <el-tooltip content="配置总控策略">
            <el-icon class="setting-icon" @mousedown.stop @click.stop="openOrchestratorConfig"><Setting /></el-icon>
          </el-tooltip>
          <el-button text size="small" class="panel-text-btn" @mousedown.stop @click.stop="orchestratorCollapsed = !orchestratorCollapsed">
            {{ orchestratorCollapsed ? '展开' : '收起' }}
          </el-button>
          <el-button text size="small" class="panel-text-btn" @mousedown.stop @click.stop="orchestratorVisible = false">隐藏</el-button>
        </div>
      </div>
      <div class="panel-body" v-if="!orchestratorCollapsed">
        <div v-for="decision in recentDecisions" :key="decision.id" class="decision-item">
          <el-tag size="small">{{ decision.decision_type }}</el-tag>
          <span class="reason">{{ decision.reason }}</span>
          <span class="time">{{ formatDate(decision.created_at) }}</span>
        </div>
      </div>
    </div>
    <el-button
      v-else-if="showDebugCanvas"
      class="orchestrator-restore"
      type="primary"
      size="small"
      @click="orchestratorVisible = true"
    >
      显示总控状态
    </el-button>

    <AgentConnectDialog v-model="showAgentConnectDialog" :workflow-id="workflowId" @refresh="load" />

    <!-- Node Context Menu -->
    <teleport to="body">
      <div
        v-if="nodeContextMenu.visible"
        class="node-context-menu"
        :style="{ left: nodeContextMenu.x + 'px', top: nodeContextMenu.y + 'px' }"
        @click="nodeContextMenu.visible = false"
      >
        <div class="ctx-item" @click="onNodeCtxAction('detail')">查看详情</div>
        <div class="ctx-item" @click="onNodeCtxAction('run')">运行节点</div>
        <div class="ctx-item" @click="onNodeCtxAction('decompose')">拆分节点</div>
        <div class="ctx-item" @click="onNodeCtxAction('inputs')">查看输入来源</div>
        <div class="ctx-separator"></div>
        <div class="ctx-item ctx-danger" @click="onNodeCtxAction('delete')">删除节点</div>
      </div>
    </teleport>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { VueFlow, type Edge, type Node, type NodeDragEvent, type NodeMouseEvent } from '@vue-flow/core'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Setting } from '@element-plus/icons-vue'
import { api } from '../api/workbench'
import type { ExecutionLog, ExternalEvent, Workflow, WorkflowDetail, WorkflowNode, WorkflowSuggestion } from '../types'
import WorkflowActionBar from '../components/workflow/WorkflowActionBar.vue'
import WorkflowRightPanel from '../components/workflow/WorkflowRightPanel.vue'
import CodingModeView from '../components/workflow/CodingModeView.vue'
import MediaModeView from '../components/workflow/MediaModeView.vue'
import StatusOverviewView from '../components/workflow/StatusOverviewView.vue'
import NextStepSuggestion from '../components/workflow/NextStepSuggestion.vue'
import AgentConnectDialog from '../components/workflow/AgentConnectDialog.vue'
import CommandPalette from '../components/common/CommandPalette.vue'
import { useWorkflowActions } from '../composables/useWorkflowActions'

interface ProgressSnapshot {
  workflow: Workflow
  nodes: WorkflowNode[]
}

interface CommandPaletteItem {
  key: string
  label: string
  hint?: string
  disabled?: boolean
  reason?: string
}

import { debounce } from 'lodash-es'

const route = useRoute()
const router = useRouter()
const workflowId = Number(route.params.id)
const detail = ref<WorkflowDetail>()
const selected = ref<WorkflowNode>()
const loading = ref(false)
const runningNode = ref(false)
const runningWorkflow = ref(false)
const decomposing = ref(false)
const sseConnected = ref(false)
const expandedNodeIds = ref<Set<number>>(new Set())
const agentState = ref<any>(null)
const recentDecisions = ref<any[]>([])
const orchestratorCollapsed = ref(true)
const orchestratorVisible = ref(true)
const orchestratorPosition = ref({ x: Math.max(window.innerWidth - 400, 24), y: Math.max(window.innerHeight - 360, 80) })
const nodeDisclosures = ref<any[]>([])
const nodeInputs = ref<any>(null)
const contexts = ref<any[]>([])
const contracts = ref<any[]>([])
const logs = ref<ExecutionLog[]>([])
const modelCalls = ref<any[]>([])
const contextRequests = ref<any[]>([])
const externalEvents = ref<ExternalEvent[]>([])
const deliveryArtifacts = ref<any[]>([])
const deliveryType = ref('')
const deliveryStatus = ref('not_started')
const displaySummary = ref<any>(null)
const artifactTree = ref<any>(null)
const mediaPreview = ref<any>(null)
const displayModeSelection = ref('debug')
const lastExternalToken = ref('')
const lastExternalApiBase = ref('')
const lastExternalReadOnly = ref(false)
const lastExternalExpiresAt = ref('')
const lastExternalScopes = ref<string[]>([])
const showExternalControlDialog = ref(false)
const showAgentConnectDialog = ref(false)
const nodeContextMenu = ref({ visible: false, x: 0, y: 0, nodeId: 0 })
const scopePreset = ref('orchestrator')
const allScopes = ['read_state', 'read_nodes', 'request_context', 'run_node', 'write_output', 'write_artifact', 'lock_contract', 'trigger_delivery', 'trigger_self_optimization', 'trigger_quality_gate', 'admin']
const readOnlyScopes = ['read_state', 'read_nodes', 'request_context', 'admin']
const scopePresets: Record<string, string[]> = {
  readonly: ['read_state', 'read_nodes'],
  executor: ['read_state', 'read_nodes', 'request_context', 'write_output', 'write_artifact'],
  orchestrator: ['read_state', 'read_nodes', 'request_context', 'run_node', 'write_output', 'write_artifact', 'trigger_delivery', 'trigger_quality_gate'],
  admin: ['read_state', 'read_nodes', 'request_context', 'run_node', 'write_output', 'write_artifact', 'lock_contract', 'trigger_delivery', 'trigger_self_optimization', 'trigger_quality_gate', 'admin'],
}
const extCtrlForm = ref({
  read_only: false,
  external_orchestrator_name: 'External Agent',
  external_orchestrator_source: 'unknown',
  external_session_id: '',
  expires_in_hours: 24,
  scopes: [...scopePresets.orchestrator],
})
const modelPlungerStatus = ref<any>({ ok: true, message: '' })
const suggestion = ref<WorkflowSuggestion | null>(null)
const activePanel = ref('node')
const showManualRequest = ref(false)
const manualReq = ref({ request_type: 'need_api_contract', target_level: 1, target_key: '', reason: '' })
let eventSource: EventSource | undefined

const isWorkflowRunning = computed(() => ['running', 'canceling'].includes(detail.value?.workflow.status || ''))

const controlModeLabel = computed(() => {
  const mode = detail.value?.workflow.control_mode || 'web_internal'
  const map: Record<string, string> = {
    web_internal: 'Web internal orchestrator',
    web_external_controlled: 'Web externally controlled',
    ide_controlled: 'IDE external orchestrator',
    mcp_controlled: 'MCP external orchestrator',
    api_controlled: 'API controlled',
    manual: 'Manual mode',
  }
  return map[mode] || mode
})

const externalToolLabel = computed(() => {
  const name = detail.value?.workflow.external_orchestrator_name
  const source = detail.value?.workflow.external_orchestrator_source
  return name || (source && source !== 'unknown' ? source : '')
})

const hasAny = (text: string, needles: string[]) => needles.some(item => text.includes(item))

const activeDisplayMode = computed(() => {
  const queryView = route.query.view as string
  if (queryView && ['status_overview', 'full_canvas', 'coding', 'media', 'document', 'debug', 'debug_detail'].includes(queryView)) {
    if (queryView === 'full_canvas') return 'debug'
    return queryView
  }
  const configured = displayModeSelection.value || detail.value?.workflow.display_mode || 'debug'
  if (configured === 'auto') {
    const workflow = detail.value?.workflow
    if (workflow?.agent_control_style === 'telemetry' && workflow?.control_mode === 'web_external_controlled') {
      return 'status_overview'
    }
    return 'debug'
  }
  if (configured === 'full_canvas') return 'debug'
  if (configured === 'status_overview') return 'status_overview'
  if (configured === 'debug_detail') return 'debug_detail'
  // Coding/media/document map to their internal views via status_overview sub-content
  if (configured === 'coding') return 'coding'
  if (configured === 'media') return 'media'
  return configured
})

const showDebugCanvas = computed(() => ['debug', 'debug_detail', 'document'].includes(activeDisplayMode.value))

const activeDisplayModeLabel = computed(() => {
  const labels: Record<string, string> = {
    status_overview: '\u72b6\u6001\u6982\u89c8',
    coding: '\u5b8c\u6574\u753b\u5e03',
    media: '\u5b8c\u6574\u753b\u5e03',
    document: '\u5b8c\u6574\u753b\u5e03',
    debug: '\u5b8c\u6574\u753b\u5e03',
    debug_detail: '\u8c03\u8bd5\u8be6\u60c5',
  }
  return labels[activeDisplayMode.value] || activeDisplayMode.value
})
const agentStateStatusLabel = computed(() => {
  const map: Record<string, string> = {
    idle: '空闲',
    running: '运行中',
    planning: '规划中',
    waiting_user: '等待用户操作',
    failed: '已失败',
    completed: '已完成',
  }
  return map[agentState.value?.status] || '未激活'
})

const agentStatePhase = computed(() => {
  if (!agentState.value?.state_json) return ''
  try {
    const parsed = JSON.parse(agentState.value.state_json)
    return parsed.phase || parsed.rounds ? `Rounds: ${parsed.rounds}` : ''
  } catch { return '' }
})

const {
  actions: workflowActions,
  failedNodes,
  pendingRequests
} = useWorkflowActions({
  workflow: computed(() => detail.value?.workflow),
  selectedNode: selected,
  agentState,
  modelPlungerStatus,
  contextRequests,
  nodes: computed(() => detail.value?.nodes || [])
})

const commands = computed<CommandPaletteItem[]>(() => [
  command('runWorkflow', '运行工作流', '从当前状态继续执行'),
  command('runNode', '运行当前节点', workflowActions.value.runNode.reason),
  command('viewContexts', '查看上下文', '打开右侧上下文记忆'),
  command('viewContracts', '查看 API 契约', '打开右侧契约列表'),
  command('viewLogs', '查看日志', '打开右侧执行日志'),
  command('viewModelCalls', '查看模型调用', '打开模型调用记录'),
  command('openModelPlunger', '打开模型马桶塞', '在当前系统中检查模型连接'),
  command('exportMarkdown', '导出 Markdown', '导出当前工作流结果'),
  command('exportJSON', '导出 JSON', '导出当前工作流结果'),
  command('checkContracts', '运行契约检查', '检查上下文契约一致性'),
  command('requestContext', '请求更多上下文', workflowActions.value.requestContext.reason),
  command('dashboard', '打开 Dashboard', '跳转系统控制台'),
  command('decisions', '查看总控决策', '打开右侧总控决策'),
  command('contextRequests', '查看上下文请求', pendingRequests.value.length ? `${pendingRequests.value.length} 个待处理请求` : '打开右侧上下文请求'),
  command('disclosures', '查看披露记录', '打开当前节点披露记录'),
  command('externalEvents', '外部事件', '查看外部工具上报和写回记录')
])

function command(key: string, label: string, hint?: string): CommandPaletteItem {
  const state = workflowActions.value[key]
  return {
    key,
    label,
    hint,
    disabled: state ? !state.available : false,
    reason: state?.reason
  }
}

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
        contractResult: node.contract_check_result_json,
        inputDirty: node.input_dirty,
      }
    }
  }))

const flowEdges = computed<Edge[]>(() => (detail.value?.edges || [])
  .filter(edge => visibleNodeIds.value.has(edge.source_node_id) && visibleNodeIds.value.has(edge.target_node_id))
  .map(edge => {
    const style = edgeTypeStyle(edge.edge_type || 'data_dependency', edge.status)
    return {
      id: String(edge.id),
      source: String(edge.source_node_id),
      target: String(edge.target_node_id),
      animated: edge.status !== 'disabled' && edge.edge_type !== 'control_dependency',
      style: style.line,
      label: edgeTypeLabel(edge.edge_type || 'data_dependency'),
      labelStyle: style.label,
      labelBgStyle: style.labelBg,
    }
  }))

async function load() {
  loading.value = true
  try {
    detail.value = await api.workflow(workflowId)
    displayModeSelection.value = detail.value.workflow.display_mode || 'auto'
    syncSelected()
    await loadSuggestion()
  } finally {
    loading.value = false
  }
}

function onNodeClick(e: NodeMouseEvent) {
  selected.value = detail.value?.nodes.find(node => String(node.id) === e.node.id)
  activePanel.value = 'node'
  fetchNodeDisclosureInfo()
  loadSuggestion()
}

function edgeTypeStyle(edgeType: string, status?: string) {
  if (status === 'disabled' || status === 'broken') {
    return { line: { stroke: '#ef4444', strokeDasharray: '5,5', strokeWidth: 1.5 }, label: { fontSize: '10px', fill: '#ef4444' }, labelBg: { fill: '#fef2f2', stroke: '#fecaca' } }
  }
  switch (edgeType) {
    case 'artifact_dependency':
      return { line: { stroke: '#8b5cf6', strokeWidth: 3 }, label: { fontSize: '10px', fill: '#8b5cf6' }, labelBg: { fill: '#f5f3ff', stroke: '#ddd6fe' } }
    case 'contract_dependency':
      return { line: { stroke: '#3b82f6', strokeWidth: 2 }, label: { fontSize: '10px', fill: '#3b82f6' }, labelBg: { fill: '#eff6ff', stroke: '#bfdbfe' } }
    case 'context_dependency':
      return { line: { stroke: '#f59e0b', strokeDasharray: '8,4', strokeWidth: 1.5 }, label: { fontSize: '10px', fill: '#f59e0b' }, labelBg: { fill: '#fffbeb', stroke: '#fde68a' } }
    case 'quality_dependency':
      return { line: { stroke: '#22c55e', strokeWidth: 2 }, label: { fontSize: '10px', fill: '#22c55e' }, labelBg: { fill: '#f0fdf4', stroke: '#bbf7d0' } }
    case 'control_dependency':
      return { line: { stroke: '#94a3b8', strokeDasharray: '3,3', strokeWidth: 1 }, label: { fontSize: '10px', fill: '#94a3b8' }, labelBg: { fill: '#f8fafc', stroke: '#e2e8f0' } }
    default: // data_dependency
      return { line: { stroke: '#6366f1', strokeWidth: 2 }, label: { fontSize: '10px', fill: '#6366f1' }, labelBg: { fill: '#eef2ff', stroke: '#c7d2fe' } }
  }
}

function edgeTypeLabel(edgeType: string): string {
  const map: Record<string, string> = {
    data_dependency: '数据',
    artifact_dependency: '产物',
    contract_dependency: '契约',
    context_dependency: '上下文',
    quality_dependency: '质量',
    control_dependency: '控制',
    dependency: '依赖',
  }
  return map[edgeType] || edgeType
}

const showDeleteNodeDialog = ref(false)
const deleteNodeForm = ref({ delete_mode: 'delete_and_mark_downstream_dirty', reason: '' })
const deleteNodeImpact = ref<{ nodeId: number; title: string; downstreamCount: number } | null>(null)

function openDeleteNode() {
  if (!selected.value) return
  const downstreamEdges = (detail.value?.edges || []).filter(e => e.source_node_id === selected.value!.id)
  deleteNodeImpact.value = {
    nodeId: selected.value.id,
    title: selected.value.title,
    downstreamCount: downstreamEdges.length,
  }
  deleteNodeForm.value = { delete_mode: 'delete_and_mark_downstream_dirty', reason: '' }
  showDeleteNodeDialog.value = true
}

function selectAndDelete(nodeId: number) {
  selected.value = detail.value?.nodes.find(n => n.id === nodeId)
  openDeleteNode()
}

function openNodeContextMenu(event: MouseEvent, nodeId: number) {
  selected.value = detail.value?.nodes.find(n => n.id === nodeId)
  nodeContextMenu.value = { visible: true, x: event.clientX, y: event.clientY, nodeId }
  const closeMenu = () => {
    nodeContextMenu.value.visible = false
    document.removeEventListener('click', closeMenu)
  }
  setTimeout(() => document.addEventListener('click', closeMenu), 0)
}

function onNodeCtxAction(action: string) {
  nodeContextMenu.value.visible = false
  const nodeId = nodeContextMenu.value.nodeId
  selected.value = detail.value?.nodes.find(n => n.id === nodeId)
  if (action === 'detail') {
    activePanel.value = 'node'
    fetchNodeDisclosureInfo()
  }
  if (action === 'run') runNode()
  if (action === 'decompose') decompose()
  if (action === 'inputs') openPanel('nodeInputs')
  if (action === 'delete') openDeleteNode()
}

async function confirmDeleteNode() {
  if (!selected.value) return
  try {
    const result = await api.deleteNode(workflowId, selected.value.id, deleteNodeForm.value)
    showDeleteNodeDialog.value = false
    ElMessage.success(`节点已删除${result.affected_downstream_nodes?.length ? `，${result.affected_downstream_nodes.length} 个下游节点已标记` : ''}`)
    selected.value = undefined
    await load()
  } catch (err: any) {
    ElMessage.error('删除失败: ' + (err.response?.data?.error || err.response?.data?.message || err.message))
  }
}

async function fetchNodeDisclosureInfo() {
  if (!selected.value) return
  try {
    nodeDisclosures.value = await api.disclosureLogs(workflowId, selected.value.id)
    contextRequests.value = await api.contextRequests(workflowId)
  } catch (e) {}
}

async function submitManualRequest() {
  if (!selected.value) return
  try {
    await api.requestContext(workflowId, selected.value.id, manualReq.value)
    ElMessage.success('请求已提交')
    showManualRequest.value = false
    fetchNodeDisclosureInfo()
  } catch (err: any) {
    ElMessage.error('请求失败: ' + (err.response?.data?.error || err.response?.data?.message || err.message))
  }
}

async function approveContextRequest(requestId: number) {
  try {
    await api.approveRequest(workflowId, requestId)
    await ElMessageBox.alert('请求已批准', '操作成功', { type: 'success' })
    await loadPanelData('contextRequests')
    fetchOrchestratorData()
  } catch (err: any) {
    ElMessage.error('批准失败: ' + (err.response?.data?.error || err.response?.data?.message || err.message))
  }
}

async function rejectContextRequest(requestId: number) {
  try {
    await api.rejectRequest(workflowId, requestId)
    ElMessage.success('请求已拒绝')
    await loadPanelData('contextRequests')
  } catch (err: any) {
    ElMessage.error('拒绝失败: ' + (err.response?.data?.error || err.response?.data?.message || err.message))
  }
}

async function resumeAfterContextApproved() {
  await orchestratorRun()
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

async function saveNode() {
  if (!selected.value) return
  await api.updateNode(workflowId, selected.value.id, selected.value)
  await ElMessageBox.alert('节点已保存', '操作成功', { type: 'success' })
  await load()
  await loadPanelData(activePanel.value)
}

async function runNode() {
  if (!selected.value) return
  runningNode.value = true
  try {
    selected.value = await api.runNode(workflowId, selected.value.id)
    await ElMessageBox.alert('节点执行完成', '执行成功', { type: 'success' })
    await load()
    await Promise.allSettled([loadPanelData('logs'), loadModelCalls(), loadSuggestion()])
  } finally {
    runningNode.value = false
  }
}

async function skipNode() {
  if (!selected.value) return
  selected.value = await api.skipNode(workflowId, selected.value.id)
  await ElMessageBox.alert('节点已跳过', '操作成功', { type: 'success' })
  await load()
  await loadSuggestion()
}

async function decompose() {
  if (!selected.value) return
  decomposing.value = true
  try {
    await api.decomposeNode(workflowId, selected.value.id)
    expandedNodeIds.value = new Set(expandedNodeIds.value).add(selected.value.id)
    ElMessage.success('拆分完成')
    await load()
    await loadSuggestion()
  } catch (e: any) {
    const msg = e.response?.data?.message || e.message
    ElMessageBox.alert(msg, '拆分失败', {
      type: 'error',
      confirmButtonText: '确定',
      dangerouslyUseHTMLString: true,
      customStyle: { maxWidth: '800px', wordBreak: 'break-all' }
    })
  } finally {
    decomposing.value = false
  }
}

async function runWorkflow() {
  runningWorkflow.value = true
  try {
    await api.runWorkflow(workflowId)
    await ElMessageBox.alert('工作流执行完成', '执行成功', { type: 'success' })
    await load()
    await Promise.allSettled([loadPanelData('logs'), loadModelCalls(), loadSuggestion()])
  } catch (error) {
    ElMessage.warning('工作流已停止或执行失败，请查看节点状态和执行日志')
    await load()
    await loadSuggestion()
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
  await loadSuggestion()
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
  eventSource.addEventListener('external_event', event => {
    externalEvents.value = [JSON.parse(event.data), ...externalEvents.value].slice(0, 100)
    loadDisplayData()
  })
}

function applySnapshot(snapshot: ProgressSnapshot) {
  if (!detail.value) return
  detail.value.workflow = snapshot.workflow
  detail.value.nodes = snapshot.nodes
  syncSelected()
  debouncedRefreshPanel()
  loadDisplayData()
}

function applyNode(node: WorkflowNode) {
  if (!detail.value) return
  const index = detail.value.nodes.findIndex(item => item.id === node.id)
  if (index >= 0) detail.value.nodes[index] = node
  if (selected.value?.id === node.id) selected.value = { ...node }
  debouncedRefreshPanel()
  loadDisplayData()
}

const debouncedRefreshPanel = debounce(async () => {
  await Promise.allSettled([
    fetchOrchestratorData(),
    loadPanelData('contextRequests'),
    loadPanelData('logs'),
    loadSuggestion(),
  ])
  if (activePanel.value === 'modelCalls') await loadModelCalls()
  if (activePanel.value === 'disclosures' && selected.value) await fetchNodeDisclosureInfo()
}, 800)

function syncSelected() {
  if (!selected.value || !detail.value) return
  const fresh = detail.value.nodes.find(node => node.id === selected.value?.id)
  if (fresh) selected.value = { ...fresh }
}

async function orchestratorPlan() {
  try {
    const res = await api.orchestratorPlan(workflowId)
    await ElMessageBox.alert(`规划建议: ${res.reason}`, '总控规划', { type: 'info' })
    fetchOrchestratorData()
  } catch (err) {
    await ElMessageBox.alert('总控规划失败', '错误', { type: 'error' })
  }
}

async function orchestratorRun() {
  runningWorkflow.value = true
  try {
    await api.orchestratorRunWorkflow(workflowId)
    await ElMessageBox.alert('总控运行完成', '执行成功', { type: 'success' })
    await load()
    await Promise.allSettled([loadPanelData('logs'), fetchOrchestratorData(), loadSuggestion()])
  } catch (e: any) {
    const msg = e.response?.data?.error || e.response?.data?.message || e.message || '总控运行失败'
    if (msg.includes('waiting_user') || msg.includes('等待用户审批')) {
      ElMessage.warning(msg)
      await load()
      await Promise.allSettled([fetchOrchestratorData(), loadPanelData('contextRequests')])
      openPanel('contextRequests')
    } else if (msg.includes('已取消')) {
      ElMessage.info('总控运行已取消')
      await load()
    } else {
      await ElMessageBox.alert(msg, '错误', { type: 'error' })
      await load()
      await Promise.allSettled([loadPanelData('logs'), fetchOrchestratorData(), loadSuggestion()])
    }
  } finally {
    runningWorkflow.value = false
  }
}

async function orchestratorRunNode() {
  if (!selected.value) return
  runningNode.value = true
  try {
    await api.orchestratorRunNode(workflowId, selected.value.id)
    await ElMessageBox.alert('总控节点执行完成', '执行成功', { type: 'success' })
    await load()
    fetchOrchestratorData()
    loadSuggestion()
  } catch (err) {
    await ElMessageBox.alert('总控执行失败', '错误', { type: 'error' })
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

async function loadPanelData(tab = activePanel.value) {
  try {
    if (tab === 'contexts') contexts.value = await api.contexts(workflowId)
    if (tab === 'contracts') contracts.value = await api.contracts(workflowId)
    if (tab === 'logs') logs.value = await api.logs(workflowId)
    if (tab === 'modelCalls') await loadModelCalls()
    if (tab === 'decisions') await fetchOrchestratorData()
    if (tab === 'contextRequests') contextRequests.value = await api.contextRequests(workflowId)
    if (tab === 'disclosures') await fetchNodeDisclosureInfo()
    if (tab === 'externalEvents') externalEvents.value = await api.externalEvents(workflowId)
    if (tab === 'delivery') await loadDelivery()
    if (tab === 'qualityGate') await loadQualityGate()
    if (tab === 'nodeInputs' && selected.value) nodeInputs.value = await api.listNodeInputs(workflowId, selected.value.id)
  } catch (e: any) {
    await ElMessageBox.alert(e.response?.data?.message || e.response?.data?.error || '面板数据加载失败', '警告', { type: 'warning' })
  }
}

async function loadEmbeddedData() {
  await Promise.allSettled([
    loadPanelData('contexts'),
    loadPanelData('contracts'),
    loadPanelData('logs'),
    loadPanelData('contextRequests'),
    loadPanelData('externalEvents'),
    loadPanelData('delivery'),
    loadDisplayData(),
    fetchOrchestratorData(),
    checkModelPlunger()
  ])
}

async function loadModelCalls() {
  try {
    modelCalls.value = await api.mpLogs({
      workflow_id: workflowId,
      node_id: selected.value?.id || undefined
    })
  } catch (e: any) {
    modelCalls.value = []
    modelPlungerStatus.value = { ok: false, message: e.response?.data?.message || e.message || '模型马桶塞不可用' }
  }
}

async function loadDelivery() {
  try {
    const info = await api.workflowArtifacts(workflowId)
    deliveryArtifacts.value = info.artifacts || []
    deliveryType.value = info.delivery_type || ''
    deliveryStatus.value = info.delivery_status || 'not_started'
  } catch {
    deliveryArtifacts.value = []
  }
}

async function loadDisplayData() {
  const tasks = [
    api.displaySummary(workflowId).then(res => { displaySummary.value = res }),
    api.artifactTree(workflowId).then(res => { artifactTree.value = res }),
    api.mediaPreview(workflowId).then(res => { mediaPreview.value = res }),
  ]
  await Promise.allSettled(tasks)
}

async function refreshDisplayData() {
  await Promise.allSettled([
    load(),
    loadPanelData('externalEvents'),
    loadDelivery(),
    loadDisplayData(),
  ])
}

async function changeDisplayMode(value: string | number | boolean | undefined) {
  const mode = String(value || 'auto')
  displayModeSelection.value = mode
  try {
    await api.setDisplayMode(workflowId, { display_mode: mode })
    await refreshDisplayData()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.message || e.response?.data?.error || '展示模式切换失败')
  }
}

async function runQualityGateFromMode() {
  try {
    await api.runQualityGate(workflowId)
    ElMessage.success('Quality Gate 已完成')
    await refreshDisplayData()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.message || e.response?.data?.error || 'Quality Gate 执行失败')
  }
}

async function loadQualityGate() {
  // QualityGatePanel handles its own data loading internally
  // This function exists as an external refresh trigger
}

async function checkModelPlunger() {
  try {
    await api.mpHealth()
    modelPlungerStatus.value = { ok: true, message: 'ok' }
  } catch (e: any) {
    modelPlungerStatus.value = { ok: false, message: e.response?.data?.message || e.message || '模型马桶塞不可用' }
  }
}

async function loadSuggestion() {
  if (!detail.value) return
  try {
    suggestion.value = await api.suggestNextAction(workflowId, selected.value?.id)
  } catch (e) {
    suggestion.value = null
  }
}

function openPanel(tab: string) {
  activePanel.value = tab
  loadPanelData(tab)
}

function updateSelectedDraft(patch: Partial<WorkflowNode>) {
  if (!selected.value) return
  selected.value = { ...selected.value, ...patch }
}

async function handleWorkflowAction(key: string) {
  if (key === 'runWorkflow') return orchestratorRun()
  if (key === 'cancelWorkflow') return cancelWorkflow()
  if (key === 'continueFailed') return runWorkflow()
  if (key === 'runNode') return runNode()
  if (key === 'decomposeNode') return decompose()
  if (key === 'skipNode') return skipNode()
  if (key === 'requestContext') {
    if (!selected.value) return ElMessageBox.alert('请先选择节点', '提示', { type: 'info' })
    showManualRequest.value = true
    return
  }
  if (key === 'viewContexts') return openPanel('contexts')
  if (key === 'viewContracts') return openPanel('contracts')
  if (key === 'viewLogs') return openPanel('logs')
  if (key === 'viewModelCalls') return openPanel('modelCalls')
  if (key === 'decisions') return openPanel('decisions')
  if (key === 'contextRequests') return openPanel('contextRequests')
  if (key === 'disclosures') return openPanel('disclosures')
  if (key === 'externalEvents') return openPanel('externalEvents')
  if (key === 'checkContracts') return checkContracts()
  if (key === 'checkModelPlunger') return checkModelPlunger()
  if (key === 'openModelPlunger') return openModelPlunger()
  if (key === 'exportMarkdown') return handleExport('markdown')
  if (key === 'exportJSON') return handleExport('json')
  if (key === 'refresh') {
    await load()
    await loadEmbeddedData()
    return
  }
  if (key === 'dashboard') return router.push('/dashboard')
}

async function runSuggestionAction(action: string) {
  const failed = detail.value?.nodes.find(node => node.status === 'failed')
  if (action === 'run_workflow') return runWorkflow()
  if (action === 'run_selected_node') return runNode()
  if (action === 'retry_failed_node' && failed) {
    selected.value = { ...failed }
    activePanel.value = 'node'
    return runNode()
  }
  if (action === 'run_first_pending_node') {
    const first = detail.value?.nodes.find(node => node.status === 'pending')
    if (first) {
      selected.value = { ...first }
      activePanel.value = 'node'
      return runNode()
    }
  }
  if (action === 'open_context_panel') return openPanel('contexts')
  if (action === 'open_contract_panel') return openPanel('contracts')
  if (action === 'open_logs_panel') return openPanel('logs')
  if (action === 'open_context_requests_panel') return openPanel('contextRequests')
  if (action === 'open_node_panel') return openPanel('node')
  if (action === 'open_model_plunger') return openModelPlunger()
  if (action === 'run_contract_check') return checkContracts()
  if (action === 'export_markdown') return handleExport('markdown')
  if (action === 'export_json') return handleExport('json')
}

function onReadOnlyChange(val: string | number | boolean) {
  if (val) {
    extCtrlForm.value.scopes = extCtrlForm.value.scopes.filter(s => readOnlyScopes.includes(s))
    if (extCtrlForm.value.scopes.length === 0) {
      extCtrlForm.value.scopes = ['read_state', 'read_nodes']
    }
  }
}

function onPresetChange(val: string | number | boolean | undefined) {
  const preset = String(val || 'orchestrator')
  if (preset !== 'custom') {
    extCtrlForm.value.scopes = [...(scopePresets[preset] || scopePresets.orchestrator)]
  }
  if (extCtrlForm.value.read_only) {
    extCtrlForm.value.scopes = extCtrlForm.value.scopes.filter(s => readOnlyScopes.includes(s))
  }
}

function formatExpiry(expiry: string): string {
  if (!expiry) return ''
  try {
    const d = new Date(expiry)
    return d.toLocaleString('zh-CN', { month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit' })
  } catch { return expiry }
}

async function submitExternalControl() {
  try {
    const payload: any = {
      read_only: extCtrlForm.value.read_only,
      external_orchestrator_name: extCtrlForm.value.external_orchestrator_name,
      external_orchestrator_source: extCtrlForm.value.external_orchestrator_source,
      external_session_id: extCtrlForm.value.external_session_id,
      expires_in_hours: extCtrlForm.value.expires_in_hours,
      scopes: extCtrlForm.value.scopes,
    }
    const res = await api.enableExternalControl(workflowId, payload)
    lastExternalToken.value = res.token
    lastExternalApiBase.value = res.api_base
    lastExternalReadOnly.value = res.read_only
    lastExternalExpiresAt.value = res.expires_at
    lastExternalScopes.value = res.scopes || []
    showExternalControlDialog.value = false
    await load()
    await loadPanelData('externalEvents')
    ElMessage.success('External control token generated')
  } catch (e: any) {
    ElMessage.error(e.response?.data?.message || 'Failed to enable external control')
  }
}

async function revokeExternalControl() {
  await api.revokeExternalControl(workflowId)
  lastExternalToken.value = ''
  lastExternalApiBase.value = ''
  await load()
  await loadPanelData('externalEvents')
  ElMessage.success('External control revoked')
}

async function copyExternalInfo() {
  const text = [
    `API base: ${lastExternalApiBase.value || `/api/external/workflows/${workflowId}`}`,
    `Authorization: Bearer ${lastExternalToken.value}`,
    `Read-only: ${lastExternalReadOnly.value}`,
    `Scopes: ${lastExternalScopes.value.join(', ')}`,
    `Expires: ${lastExternalExpiresAt.value}`,
    '',
    'Endpoints:',
    'State: GET /state',
    'Nodes: GET /nodes',
    'Context request: POST /context/request',
    'Run node: POST /nodes/:node_id/run',
    'Write output: POST /nodes/:node_id/output',
    'Events: POST /events',
    'Delivery: POST /delivery/package',
  ].join('\n')
  await navigator.clipboard.writeText(text)
  ElMessage.success('External API info copied')
}

async function checkContracts() {
  try {
    const res = await api.checkContracts(workflowId)
    await ElMessageBox.alert(`契约检查完成：${res.status || 'ok'}`, '检查完成', { type: 'success' })
    activePanel.value = 'contracts'
    await Promise.allSettled([load(), loadPanelData('contracts'), loadSuggestion()])
  } catch (e: any) {
    await ElMessageBox.alert(e.response?.data?.message || e.response?.data?.error || '契约检查失败', '检查失败', { type: 'error' })
  }
}

function openModelPlunger() {
  router.push('/model-plunger')
}

function openOrchestratorConfig() {
  router.push({
    path: '/orchestrator',
    query: {
      workflow_id: String(workflowId),
      node_id: selected.value?.id ? String(selected.value.id) : undefined,
    },
  })
}

function formatDate(dateStr: string) {
  if (!dateStr) return ''
  return new Date(dateStr).toLocaleTimeString()
}

function startOrchestratorDrag(event: MouseEvent) {
  if ((event.target as HTMLElement).closest('button, .el-icon')) return
  const startX = event.clientX
  const startY = event.clientY
  const initial = { ...orchestratorPosition.value }

  const move = (e: MouseEvent) => {
    const nextX = initial.x + e.clientX - startX
    const nextY = initial.y + e.clientY - startY
    orchestratorPosition.value = {
      x: Math.min(window.innerWidth - 380, Math.max(16, nextX)),
      y: Math.min(window.innerHeight - 80, Math.max(56, nextY)),
    }
  }

  const up = () => {
    window.removeEventListener('mousemove', move)
    window.removeEventListener('mouseup', up)
  }

  window.addEventListener('mousemove', move)
  window.addEventListener('mouseup', up)
}

onMounted(async () => {
  await Promise.all([load(), fetchOrchestratorData()])
  await loadEmbeddedData()
  connectEvents()
})

onUnmounted(() => eventSource?.close())
</script>

<style scoped>
.node-context-menu {
  position: fixed;
  background: #fff;
  border: 1px solid #e2e8f0;
  border-radius: 8px;
  box-shadow: 0 4px 12px rgba(0,0,0,0.1);
  padding: 4px 0;
  min-width: 140px;
  z-index: 9999;
  font-size: 13px;
  color: #334155;
}
.ctx-item {
  padding: 8px 16px;
  cursor: pointer;
  transition: background 0.15s;
}
.ctx-item:hover {
  background: #f1f5f9;
}
.ctx-danger {
  color: #ef4444;
}
.ctx-danger:hover {
  background: #fef2f2;
}
.ctx-separator {
  height: 1px;
  background: #e2e8f0;
  margin: 4px 0;
}

.canvas-page {
  height: calc(100vh - 40px);
  display: flex;
  flex-direction: column;
  gap: 10px;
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

.canvas-workspace {
  flex: 1;
  min-height: 0;
  display: flex;
  gap: 0;
  border: 1px solid #e5e7eb;
  border-radius: 8px;
  overflow: hidden;
  background: #fff;
}

.canvas-workspace .flow-wrap {
  border: none;
  border-radius: 0;
  min-height: 0;
}

.canvas-status-alert {
  flex: 0 0 auto;
}

.external-control-strip {
  flex: 0 0 auto;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 8px 12px;
  border: 1px solid #dbe3ef;
  border-radius: 8px;
  background: #f8fafc;
  color: #1f2937;
}

.strip-info {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 4px;
}

.external-muted {
  margin-left: 8px;
  color: #64748b;
  font-size: 12px;
}

.external-unspecified {
  color: #94a3b8;
  font-style: italic;
}

.external-actions {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.display-mode-bar {
  flex: 0 0 auto;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 12px 14px;
  border: 1px solid #bfdbfe;
  border-radius: 8px;
  background: #eff6ff;
  color: #1e3a8a;
  box-shadow: 0 8px 18px rgba(37, 99, 235, 0.08);
}

.display-mode-bar > div {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}

.display-mode-current {
  padding: 2px 8px;
  border-radius: 999px;
  background: #2563eb;
  color: #fff;
  font-size: 12px;
}

.token-line {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}

.token-line code {
  max-width: 720px;
  overflow: hidden;
  text-overflow: ellipsis;
}

.token-detail {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.token-meta {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.form-hint {
  margin-left: 8px;
  color: #909399;
  font-size: 12px;
}

.canvas-suggestion {
  flex: 0 0 auto;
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
  padding: 0;
  border-radius: 10px;
  border: 1px solid #e2e8f0;
  background: #fff;
  box-shadow: 0 4px 14px rgb(31 45 61 / 6%);
  display: flex;
  overflow: hidden;
  transition: all 0.2s;
}

.status-indicator {
  width: 6px;
  flex: 0 0 auto;
  background: #cbd5e1;
}

.node-content {
  flex: 1;
  padding: 12px;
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
  color: #1e293b;
}

.node-card p {
  margin: 0 0 10px;
  color: #64748b;
  font-size: 12px;
  line-height: 1.5;
}

.node-toggle {
  width: 24px;
  height: 24px;
  border: 1px solid #e2e8f0;
  border-radius: 6px;
  background: #fff;
  cursor: pointer;
  line-height: 20px;
  color: #64748b;
}

.node-meta {
  display: flex;
  justify-content: space-between;
  align-items: center;
  color: #94a3b8;
  font-size: 11px;
}

.node-actions {
  display: flex;
  justify-content: flex-end;
  margin-top: 4px;
}

.node-action-btn {
  border: none;
  background: transparent;
  cursor: pointer;
  font-size: 14px;
  padding: 2px 6px;
  border-radius: 4px;
  color: #94a3b8;
  transition: all 0.15s;
}

.node-action-btn.delete:hover {
  background: #fef2f2;
  color: #ef4444;
}

.status-running .status-indicator {
  background: #3b82f6;
}
.status-running {
  border-color: #3b82f6;
  box-shadow: 0 0 0 2px rgba(59, 130, 246, 0.1);
}

.status-completed .status-indicator {
  background: #10b981;
}
.status-completed {
  border-color: #10b981;
}

.status-failed .status-indicator {
  background: #ef4444;
}
.status-failed {
  border-color: #ef4444;
}

.status-pending .status-indicator {
  background: #f87171; /* Objective red-ish for uncompleted */
}
.status-pending {
  border-color: #fca5a5;
}

.status-skipped {
  border-color: #e2e8f0;
  opacity: 0.6;
}
.status-skipped .status-indicator {
  background: #94a3b8;
}

.status-blocked .status-indicator {
  background: #64748b;
}
.status-blocked {
  border-color: #94a3b8;
  background: #f8fafc;
}

.status-waiting_user .status-indicator {
  background: #f59e0b;
}
.status-waiting_user {
  border-color: #f59e0b;
}

.canvas-progress-overlay {
  position: absolute;
  top: 20px;
  left: 20px;
  width: 280px;
  padding: 12px 16px;
  background: rgba(255, 255, 255, 0.95);
  backdrop-filter: blur(8px);
  border: 1px solid #e2e8f0;
  border-radius: 12px;
  box-shadow: 0 8px 30px rgba(0, 0, 0, 0.08);
  z-index: 100;
}

.progress-info {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 8px;
}

.progress-info .label {
  font-size: 13px;
  font-weight: 600;
  color: #475569;
}

.progress-info .percentage {
  font-size: 16px;
  font-weight: 700;
  color: #3b82f6;
}

.main-progress {
  border-radius: 5px;
  overflow: hidden;
}

.muted {
  color: #909399;
}

.orchestrator-panel {
  position: fixed;
  width: 360px;
  background: #fff;
  border: 1px solid #dcdfe6;
  border-radius: 12px;
  box-shadow: 0 12px 28px rgba(15, 23, 42, 0.16);
  z-index: 1000;
  transition: all 0.3s;
}

.orchestrator-panel.collapsed {
  height: 40px;
  overflow: hidden;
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
  user-select: none;
  cursor: move;
}

.panel-header-actions {
  display: flex;
  align-items: center;
  gap: 6px;
}
.panel-text-btn {
  color: #dbeafe;
  padding: 2px 4px;
}
.panel-text-btn:hover {
  color: #fff;
  background: rgba(255, 255, 255, 0.12);
}
.setting-icon {
  font-size: 16px;
  color: #94a3b8;
  transition: color 0.2s;
}
.setting-icon:hover {
  color: #3b82f6;
}

.panel-body {
  max-height: 300px;
  overflow-y: auto;
  padding: 12px;
}

.orchestrator-restore {
  position: fixed;
  right: 24px;
  bottom: 24px;
  z-index: 1000;
  box-shadow: 0 10px 24px rgba(37, 99, 235, 0.22);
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

