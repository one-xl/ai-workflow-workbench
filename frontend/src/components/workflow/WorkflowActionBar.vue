<template>
  <div class="workflow-action-bar">
    <!-- Left: Workflow status info -->
    <div class="wab-left">
      <div class="wab-title">{{ workflow?.title || '工作流' }}</div>
      <div class="wab-status-row">
        <el-tag
          :type="statusTagType"
          size="small"
          effect="dark"
          class="wab-status-badge"
        >{{ statusLabel }}</el-tag>
        <span class="wab-progress">{{ workflow?.progress || 0 }}%</span>
        <el-tag size="small" type="info" class="wab-mode-badge">{{ currentViewLabel }}</el-tag>
        <el-tag size="small" :type="sseConnected ? 'success' : 'info'" class="wab-sse-badge">
          <span class="sse-dot" :class="{ connected: sseConnected }"></span>
          {{ sseConnected ? 'SSE' : 'SSE 断开' }}
        </el-tag>
      </div>
      <div class="wab-controller">
        <span class="controller-label">控制者：</span>
        <span class="controller-value">{{ controlModeLabel }}</span>
      </div>
    </div>

    <!-- Center: Primary actions (context-sensitive) -->
    <div class="wab-center">
      <!-- Pending state -->
      <template v-if="workflowStatus === 'pending'">
        <el-button type="primary" size="large" class="wab-primary-btn" @click="$emit('action', 'runWorkflow')">
          <el-icon style="margin-right: 6px"><VideoPlay /></el-icon>
          开始运行
        </el-button>
        <el-button size="default" @click="$emit('open-agent-dialog')">
          外部 Agent 接入
        </el-button>
      </template>

      <!-- Running state -->
      <template v-else-if="workflowStatus === 'running' || workflowStatus === 'canceling'">
        <el-button type="warning" size="large" class="wab-primary-btn" @click="$emit('action', 'cancelWorkflow')">
          暂停运行
        </el-button>
        <el-button size="default" @click="$emit('view-switch', 'status_overview')">
          查看进度
        </el-button>
      </template>

      <!-- Paused / waiting_user state -->
      <template v-else-if="workflowStatus === 'waiting_user' || workflowStatus === 'paused'">
        <el-button type="warning" size="large" class="wab-primary-btn" @click="$emit('action', 'runWorkflow')">
          继续运行
        </el-button>
      </template>

      <!-- Completed state -->
      <template v-else-if="workflowStatus === 'completed'">
        <el-button type="success" size="large" class="wab-primary-btn" @click="$emit('open-panel', 'delivery')">
          查看交付物
        </el-button>
        <el-button size="default" @click="$emit('open-panel', 'qualityGate')">
          运行质量检查
        </el-button>
      </template>

      <!-- Failed state -->
      <template v-else-if="workflowStatus === 'failed'">
        <el-button type="danger" size="large" class="wab-primary-btn" @click="$emit('action', 'continueFailed')">
          从失败处继续
        </el-button>
        <el-button size="default" @click="$emit('open-panel', 'logs')">
          查看日志
        </el-button>
      </template>

      <!-- Fallback -->
      <template v-else>
        <el-button type="primary" size="large" class="wab-primary-btn" :disabled="!actions.runWorkflow.available" @click="$emit('action', 'runWorkflow')">
          开始运行
        </el-button>
      </template>

      <!-- External telemetry override -->
      <template v-if="isExternalTelemetry">
        <el-button size="default" @click="$emit('view-switch', 'status_overview')">
          查看状态概览
        </el-button>
        <el-button size="default" @click="$emit('open-agent-dialog')">
          外部 Agent 接入
        </el-button>
      </template>
    </div>

    <!-- Right: More actions dropdown -->
    <div class="wab-right">
      <el-dropdown @command="handleMore" trigger="click">
        <el-button class="wab-more-btn">
          更多操作 <el-icon class="el-icon--right"><ArrowDown /></el-icon>
        </el-button>
        <template #dropdown>
          <el-dropdown-menu>
            <el-dropdown-item class="dropdown-group-title" disabled>运行控制</el-dropdown-item>
            <el-dropdown-item command="runNode" :disabled="!actions.runNode.available">运行当前节点</el-dropdown-item>
            <el-dropdown-item command="checkContracts">契约检查</el-dropdown-item>
            <el-dropdown-item divided class="dropdown-group-title" disabled>调试与检查</el-dropdown-item>
            <el-dropdown-item command="viewContexts">查看上下文</el-dropdown-item>
            <el-dropdown-item command="viewContracts">查看 API 契约</el-dropdown-item>
            <el-dropdown-item command="viewLogs">查看执行日志</el-dropdown-item>
            <el-dropdown-item command="viewModelCalls">查看模型调用</el-dropdown-item>
            <el-dropdown-item divided class="dropdown-group-title" disabled>交付与导出</el-dropdown-item>
            <el-dropdown-item command="exportMarkdown">导出 Markdown</el-dropdown-item>
            <el-dropdown-item command="exportJSON">导出 JSON</el-dropdown-item>
            <el-dropdown-item divided class="dropdown-group-title" disabled>模型与连接</el-dropdown-item>
            <el-dropdown-item command="openModelPlunger">模型连接测试</el-dropdown-item>
            <el-dropdown-item command="checkModelPlunger">检查连接</el-dropdown-item>
            <el-dropdown-item divided class="dropdown-group-title" disabled>系统</el-dropdown-item>
            <el-dropdown-item command="refresh">刷新状态</el-dropdown-item>
            <el-dropdown-item command="decisions">总控决策</el-dropdown-item>
            <el-dropdown-item command="contextRequests">上下文请求</el-dropdown-item>
          </el-dropdown-menu>
        </template>
      </el-dropdown>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { ArrowDown, VideoPlay } from '@element-plus/icons-vue'
import type { Workflow } from '../../types'
import type { WorkflowActionState } from '../../composables/useWorkflowActions'

const props = defineProps<{
  workflow?: Workflow
  actions: Record<string, WorkflowActionState>
  selectedNodeId?: number
  failedCount: number
  modelPlungerStatus?: any
  sseConnected?: boolean
  currentViewMode?: string
}>()

const emit = defineEmits<{
  action: [key: string]
  'open-panel': [tab: string]
  'open-agent-dialog': []
  'view-switch': [mode: string]
}>()

const workflowStatus = computed(() => props.workflow?.status || 'pending')

const isExternalTelemetry = computed(() =>
  props.workflow?.agent_control_style === 'telemetry' &&
  props.workflow?.control_mode === 'web_external_controlled'
)

const statusLabel = computed(() => {
  const map: Record<string, string> = {
    pending: '待运行',
    running: '运行中',
    completed: '已完成',
    failed: '已失败',
    canceling: '取消中',
    waiting_user: '等待操作',
    paused: '已暂停',
  }
  return map[workflowStatus.value] || workflowStatus.value
})

const statusTagType = computed(() => {
  const map: Record<string, string> = {
    pending: 'info',
    running: 'primary',
    completed: 'success',
    failed: 'danger',
    canceling: 'warning',
    waiting_user: 'warning',
    paused: 'warning',
  }
  return (map[workflowStatus.value] || 'info') as 'info' | 'primary' | 'success' | 'danger' | 'warning'
})

const currentViewLabel = computed(() => {
  const labels: Record<string, string> = {
    status_overview: '状态概览',
    debug: '完整画布',
    full_canvas: '完整画布',
    coding: '完整画布',
    media: '完整画布',
    document: '完整画布',
  }
  return labels[props.currentViewMode || ''] || '完整画布'
})

const controlModeLabel = computed(() => {
  const mode = props.workflow?.control_mode || 'web_internal'
  const map: Record<string, string> = {
    web_internal: 'Web 内部编排',
    web_external_controlled: '外部 Agent 控制',
    ide_controlled: 'IDE 外部编排',
    mcp_controlled: 'MCP 外部编排',
    api_controlled: 'API 控制',
    manual: '手动模式',
  }
  return map[mode] || mode
})

function handleMore(command: string) {
  if (command === 'viewContexts') return emit('open-panel', 'contexts')
  if (command === 'viewContracts') return emit('open-panel', 'contracts')
  if (command === 'viewLogs') return emit('open-panel', 'logs')
  if (command === 'viewModelCalls') return emit('open-panel', 'modelCalls')
  if (command === 'decisions') return emit('open-panel', 'decisions')
  if (command === 'contextRequests') return emit('open-panel', 'contextRequests')
  emit('action', command)
}

void props
</script>

<style scoped>
.workflow-action-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 12px 16px;
  border: 1px solid rgba(99, 102, 241, 0.12);
  border-radius: 12px;
  background: linear-gradient(135deg, rgba(255,255,255,0.97), rgba(248,250,252,0.95));
  backdrop-filter: blur(8px);
  box-shadow: 0 2px 12px rgba(15, 23, 42, 0.06);
}

.wab-left {
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-width: 220px;
  max-width: 320px;
}

.wab-title {
  font-size: 15px;
  font-weight: 700;
  color: #1e293b;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.wab-status-row {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}

.wab-progress {
  font-size: 13px;
  font-weight: 600;
  color: #6366f1;
}

.wab-mode-badge {
  font-size: 11px;
}

.wab-sse-badge {
  font-size: 11px;
  display: inline-flex;
  align-items: center;
  gap: 4px;
}

.sse-dot {
  display: inline-block;
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: #94a3b8;
  transition: background 0.3s;
}
.sse-dot.connected {
  background: #22c55e;
  box-shadow: 0 0 4px #22c55e;
}

.wab-controller {
  font-size: 12px;
  color: #64748b;
}
.controller-label {
  color: #94a3b8;
}
.controller-value {
  color: #475569;
  font-weight: 500;
}

.wab-center {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 10px;
  flex: 1;
}

.wab-primary-btn {
  font-weight: 600;
  padding: 0 28px;
  height: 42px;
  font-size: 15px;
  border-radius: 10px;
  box-shadow: 0 4px 14px rgba(99, 102, 241, 0.18);
  transition: all 0.2s;
}
.wab-primary-btn:hover {
  transform: translateY(-1px);
  box-shadow: 0 6px 20px rgba(99, 102, 241, 0.25);
}

.wab-right {
  display: flex;
  align-items: center;
}

.wab-more-btn {
  border-radius: 8px;
}

.dropdown-group-title {
  font-size: 11px;
  font-weight: 700;
  color: #94a3b8 !important;
  text-transform: uppercase;
  letter-spacing: 0.5px;
  cursor: default !important;
}
</style>
