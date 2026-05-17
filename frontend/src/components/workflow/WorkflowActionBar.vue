<template>
  <div class="workflow-action-bar">
    <div class="workflow-title">
      <strong>{{ workflow?.title || '工作流' }}</strong>
      <span class="muted">{{ workflow?.status || 'unknown' }} / {{ workflow?.progress || 0 }}%</span>
      <el-tag size="small" :type="sseConnected ? 'success' : 'info'">{{ sseConnected ? '实时同步' : '轮询备用' }}</el-tag>
      <el-tag v-if="modelPlungerStatus?.ok === false" size="small" type="danger">模型马桶塞不可用</el-tag>
    </div>
    <div class="workflow-actions">
      <el-button type="primary" :disabled="!actions.runWorkflow.available" @click="$emit('action', 'runWorkflow')">
        总控运行
      </el-button>
      <el-button type="warning" :disabled="!actions.cancelWorkflow.available" @click="$emit('action', 'cancelWorkflow')">
        暂停运行
      </el-button>
      <el-button v-if="failedCount > 0" type="warning" plain :disabled="!actions.continueFailed.available" @click="$emit('action', 'continueFailed')">
        从失败节点继续
      </el-button>
      <el-button :disabled="!actions.runNode.available" @click="$emit('action', 'runNode')">
        运行当前节点
      </el-button>
      <el-button @click="$emit('action', 'checkContracts')">契约检查</el-button>
      <el-button @click="$emit('open-panel', 'contexts')">上下文</el-button>
      <el-button @click="$emit('open-panel', 'contracts')">API 契约</el-button>
      <el-button @click="$emit('open-panel', 'logs')">执行日志</el-button>
      <el-button @click="$emit('open-panel', 'modelCalls')">模型调用</el-button>
      <el-button type="success" plain @click="$emit('action', 'exportMarkdown')">导出 Markdown</el-button>
      <el-dropdown @command="handleMore">
        <el-button>
          更多操作 <el-icon class="el-icon--right"><arrow-down /></el-icon>
        </el-button>
        <template #dropdown>
          <el-dropdown-menu>
            <el-dropdown-item command="exportJSON">导出 JSON</el-dropdown-item>
            <el-dropdown-item command="openModelPlunger">打开模型马桶塞</el-dropdown-item>
            <el-dropdown-item command="suggest">下一步建议</el-dropdown-item>
            <el-dropdown-item command="refresh">刷新状态</el-dropdown-item>
            <el-dropdown-item command="decisions">总控决策</el-dropdown-item>
            <el-dropdown-item command="requests">上下文请求</el-dropdown-item>
          </el-dropdown-menu>
        </template>
      </el-dropdown>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ArrowDown } from '@element-plus/icons-vue'
import type { Workflow } from '../../types'
import type { WorkflowActionState } from '../../composables/useWorkflowActions'

const props = defineProps<{
  workflow?: Workflow
  actions: Record<string, WorkflowActionState>
  selectedNodeId?: number
  failedCount: number
  modelPlungerStatus?: any
  sseConnected?: boolean
}>()

const emit = defineEmits<{
  action: [key: string]
  'open-panel': [tab: string]
}>()

function handleMore(command: string) {
  if (command === 'suggest') return emit('open-panel', 'diagnostics')
  if (command === 'decisions') return emit('open-panel', 'decisions')
  if (command === 'requests') return emit('open-panel', 'contextRequests')
  emit('action', command)
}

void props
</script>

<style scoped>
.workflow-action-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 10px 12px;
  border: 1px solid #e5e7eb;
  border-radius: 8px;
  background: #fff;
}
.workflow-title {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 260px;
}
.workflow-actions {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 8px;
  flex-wrap: wrap;
}
.muted {
  color: #909399;
  font-size: 13px;
}
</style>
