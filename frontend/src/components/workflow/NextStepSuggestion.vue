<template>
  <el-card class="next-step" shadow="never">
    <div class="suggestion-head">
      <div>
        <strong>{{ suggestion?.title || '当前工作流暂无阻塞，可继续执行' }}</strong>
        <p>{{ suggestion?.reason || '可以继续运行总控 Agent，或选择一个节点单独处理。' }}</p>
      </div>
      <el-tag v-if="suggestion?.suggested_action" size="small">{{ suggestion.suggested_action }}</el-tag>
    </div>
    <el-alert
      v-for="warning in suggestion?.warnings || []"
      :key="warning"
      :title="warning"
      type="warning"
      :closable="false"
      show-icon
      class="suggestion-warning"
    />
    <div class="suggestion-actions">
      <el-button v-if="suggestion?.primary_button" type="primary" @click="$emit('run-action', suggestion.primary_button.action, suggestion.primary_button.target)">
        {{ suggestion.primary_button.label }}
      </el-button>
      <el-button
        v-for="button in suggestion?.secondary_buttons || []"
        :key="`${button.action}-${button.target || ''}`"
        @click="$emit('run-action', button.action, button.target)"
      >
        {{ button.label }}
      </el-button>
      <el-button text @click="$emit('refresh')">刷新建议</el-button>
    </div>
  </el-card>
</template>

<script setup lang="ts">
import type { WorkflowSuggestion } from '../../types'

defineProps<{ suggestion?: WorkflowSuggestion | null }>()
defineEmits<{
  'run-action': [action: string, target?: string]
  refresh: []
}>()
</script>

<style scoped>
.next-step {
  border-color: #dbeafe;
  background: #f8fbff;
}
.suggestion-head {
  display: flex;
  justify-content: space-between;
  gap: 12px;
}
.suggestion-head p {
  margin: 6px 0 0;
  color: #64748b;
  font-size: 13px;
  line-height: 1.5;
}
.suggestion-warning {
  margin-top: 10px;
}
.suggestion-actions {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
  margin-top: 12px;
}
</style>
