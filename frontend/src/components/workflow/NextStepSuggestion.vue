<template>
  <div class="next-step-card" :class="cardClass">
    <div class="nsc-header">
      <div class="nsc-icon">
        <span v-if="cardType === 'pending'">🚀</span>
        <span v-else-if="cardType === 'external'">🔗</span>
        <span v-else-if="cardType === 'failed'">⚠️</span>
        <span v-else-if="cardType === 'completed'">📦</span>
        <span v-else-if="cardType === 'quality'">✅</span>
        <span v-else>💡</span>
      </div>
      <div class="nsc-title-block">
        <h3 class="nsc-title">下一步建议</h3>
        <p class="nsc-reason">{{ suggestion?.reason || '可以继续运行总控 Agent，或选择一个节点单独处理。' }}</p>
      </div>
      <el-tag v-if="suggestion?.suggested_action" size="small" type="info" class="nsc-action-tag">
        {{ suggestion.suggested_action }}
      </el-tag>
    </div>

    <el-alert
      v-for="warning in suggestion?.warnings || []"
      :key="warning"
      :title="warning"
      type="warning"
      :closable="false"
      show-icon
      class="nsc-warning"
    />

    <div class="nsc-actions">
      <el-button
        v-if="suggestion?.primary_button"
        type="primary"
        class="nsc-primary-btn"
        @click="$emit('run-action', suggestion.primary_button.action, suggestion.primary_button.target)"
      >
        {{ suggestion.primary_button.label }}
      </el-button>
      <el-button
        v-for="button in suggestion?.secondary_buttons || []"
        :key="`${button.action}-${button.target || ''}`"
        @click="$emit('run-action', button.action, button.target)"
      >
        {{ button.label }}
      </el-button>
      <el-button text size="small" class="nsc-refresh" @click="$emit('refresh')">
        刷新建议
      </el-button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { WorkflowSuggestion } from '../../types'

const props = defineProps<{ suggestion?: WorkflowSuggestion | null }>()
defineEmits<{
  'run-action': [action: string, target?: string]
  refresh: []
}>()

const cardType = computed(() => {
  const action = props.suggestion?.suggested_action || ''
  if (action.includes('run_first') || action.includes('run_workflow')) return 'pending'
  if (action.includes('external') || action.includes('agent')) return 'external'
  if (action.includes('retry') || action.includes('failed')) return 'failed'
  if (action.includes('delivery') || action.includes('package') || action.includes('export')) return 'completed'
  if (action.includes('quality')) return 'quality'
  return 'default'
})

const cardClass = computed(() => `nsc-type-${cardType.value}`)
</script>

<style scoped>
.next-step-card {
  padding: 16px 20px;
  border-radius: 12px;
  border: 1px solid #dbeafe;
  background: linear-gradient(135deg, #f0f7ff 0%, #faf5ff 100%);
  box-shadow: 0 4px 16px rgba(99, 102, 241, 0.06);
  transition: all 0.2s;
}
.next-step-card:hover {
  box-shadow: 0 6px 24px rgba(99, 102, 241, 0.1);
}

.nsc-type-failed {
  border-color: #fecaca;
  background: linear-gradient(135deg, #fef2f2 0%, #fff5f5 100%);
}
.nsc-type-completed {
  border-color: #bbf7d0;
  background: linear-gradient(135deg, #f0fdf4 0%, #fafff7 100%);
}
.nsc-type-external {
  border-color: #c7d2fe;
  background: linear-gradient(135deg, #eef2ff 0%, #f5f3ff 100%);
}
.nsc-type-quality {
  border-color: #bae6fd;
  background: linear-gradient(135deg, #f0f9ff 0%, #ecfdf5 100%);
}

.nsc-header {
  display: flex;
  align-items: flex-start;
  gap: 12px;
}

.nsc-icon {
  font-size: 24px;
  flex-shrink: 0;
  line-height: 1;
  margin-top: 2px;
}

.nsc-title-block {
  flex: 1;
  min-width: 0;
}

.nsc-title {
  margin: 0;
  font-size: 15px;
  font-weight: 700;
  color: #1e293b;
}

.nsc-reason {
  margin: 4px 0 0;
  color: #64748b;
  font-size: 13px;
  line-height: 1.5;
}

.nsc-action-tag {
  flex-shrink: 0;
}

.nsc-warning {
  margin-top: 10px;
}

.nsc-actions {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
  margin-top: 14px;
  align-items: center;
}

.nsc-primary-btn {
  font-weight: 600;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(99, 102, 241, 0.15);
}

.nsc-refresh {
  color: #94a3b8;
  margin-left: auto;
}
</style>
