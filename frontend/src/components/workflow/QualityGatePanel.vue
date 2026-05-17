<template>
  <div class="quality-gate-panel">
    <div v-if="loading" class="qg-loading">
      <el-icon class="is-loading"><Loading /></el-icon>
      <span>检查中...</span>
    </div>

    <template v-else-if="result">
      <div class="qg-status-bar">
        <el-tag :type="result.status === 'pass' ? 'success' : result.status === 'force_passed' ? 'warning' : 'danger'" size="large">
          {{ result.status === 'pass' ? '✅ 通过' : result.status === 'force_passed' ? '⚠️ 强制通过' : '❌ 未通过' }}
        </el-tag>
        <span class="qg-issue-count">{{ result.issue_count }} 个问题</span>
      </div>

      <div v-if="result.status === 'fail' && issues.length > 0" class="qg-force-section">
        <el-button type="warning" size="small" @click="showForceDialog = true">
          强制通过
        </el-button>
      </div>

      <div v-if="issues.length === 0" class="qg-empty">
        <el-empty description="所有检查通过，可以安全交付" :image-size="60" />
      </div>

      <div v-else class="qg-issues">
        <div v-for="issue in issues" :key="issue.id" class="qg-issue-card" :class="'severity-' + issue.severity">
          <div class="qg-issue-header">
            <el-tag :type="severityColor(issue.severity)" size="small">{{ severityLabel(issue.severity) }}</el-tag>
            <span class="qg-issue-title">{{ issue.title }}</span>
            <el-tag v-if="issue.resolved" type="success" size="small">已解决</el-tag>
          </div>
          <div class="qg-issue-desc">{{ issue.description }}</div>
          <div class="qg-issue-meta">
            <span class="qg-category">{{ categoryLabel(issue.category) }}</span>
            <span v-if="issue.node_id" class="qg-node-id">节点 #{{ issue.node_id }}</span>
          </div>
        </div>
      </div>
    </template>

    <template v-else>
      <div class="qg-empty-state">
        <el-empty description="尚未运行质量门禁" :image-size="60">
          <el-button type="primary" @click="runQualityGate" :loading="running">
            运行质量门禁
          </el-button>
        </el-empty>
      </div>
    </template>

    <div class="qg-actions">
      <el-button v-if="result" size="small" @click="runQualityGate" :loading="running">
        重新检查
      </el-button>
      <el-button v-if="result" size="small" @click="$emit('refresh')">
        刷新
      </el-button>
    </div>

    <!-- Force Pass Dialog -->
    <el-dialog v-model="showForceDialog" title="强制通过质量门禁" width="480px">
      <el-alert type="warning" show-icon :closable="false" style="margin-bottom: 16px">
        强制通过将跳过所有未解决问题直接允许交付。此操作会记录审计日志。
      </el-alert>
      <el-form label-position="top">
        <el-form-item label="强制通过原因" required>
          <el-input v-model="forceReason" type="textarea" :rows="3" placeholder="说明为什么需要强制通过..." />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showForceDialog = false">取消</el-button>
        <el-button type="warning" @click="forcePass" :loading="forceLoading" :disabled="!forceReason.trim()">
          确认强制通过
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { Loading } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { api } from '../../api/workbench'

const props = defineProps<{
  workflowId: number
}>()

defineEmits<{ refresh: [] }>()

const loading = ref(false)
const running = ref(false)
const result = ref<any>(null)
const issues = ref<any[]>([])
const showForceDialog = ref(false)
const forceReason = ref('')
const forceLoading = ref(false)

async function runQualityGate() {
  running.value = true
  try {
    const res = await api.runQualityGate(props.workflowId)
    result.value = res.result
    issues.value = res.issues || []
    ElMessage.success(res.result.status === 'pass' ? '质量门禁通过' : `质量门禁发现 ${res.issues?.length || 0} 个问题`)
  } catch (e: any) {
    ElMessage.error('质量门禁检查失败: ' + (e.response?.data?.message || e.message))
  } finally {
    running.value = false
  }
}

async function loadLatest() {
  loading.value = true
  try {
    const res = await api.getLatestQualityGate(props.workflowId)
    result.value = res.result
    issues.value = res.issues || []
  } catch {
    result.value = null
    issues.value = []
  } finally {
    loading.value = false
  }
}

async function forcePass() {
  if (!forceReason.value.trim()) return
  forceLoading.value = true
  try {
    await api.forceQualityGate(props.workflowId, { reason: forceReason.value })
    ElMessage.success('已强制通过')
    showForceDialog.value = false
    forceReason.value = ''
    await loadLatest()
  } catch (e: any) {
    ElMessage.error('操作失败: ' + (e.response?.data?.message || e.message))
  } finally {
    forceLoading.value = false
  }
}

function severityColor(s: string): 'success' | 'warning' | 'info' | 'danger' {
  if (s === 'critical') return 'danger'
  if (s === 'high') return 'warning'
  if (s === 'medium') return 'info'
  return 'success'
}

function severityLabel(s: string): string {
  const map: Record<string, string> = { critical: '严重', high: '高', medium: '中', low: '低', info: '信息' }
  return map[s] || s
}

function categoryLabel(c: string): string {
  const map: Record<string, string> = {
    node_incomplete: '节点未完成',
    contract_issue: '契约问题',
    dangerous_warning: '危险命令警告',
    no_artifact: '缺少产物',
    blocking_issue: '阻塞问题',
    self_optimization_pending: '待自优化',
  }
  return map[c] || c
}

onMounted(loadLatest)
</script>

<style scoped>
.quality-gate-panel {
  padding: 8px 0;
}
.qg-loading {
  display: flex;
  align-items: center;
  gap: 8px;
  justify-content: center;
  padding: 20px;
  color: #909399;
}
.qg-status-bar {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 12px;
}
.qg-issue-count {
  font-size: 13px;
  color: #909399;
}
.qg-force-section {
  margin-bottom: 12px;
}
.qg-empty {
  padding: 12px 0;
}
.qg-issues {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.qg-issue-card {
  border: 1px solid #e4e7ed;
  border-radius: 8px;
  padding: 12px;
  background: #fafafa;
}
.qg-issue-card.severity-critical {
  border-color: #f56c6c;
  background: #fef0f0;
}
.qg-issue-card.severity-high {
  border-color: #e6a23c;
  background: #fdf6ec;
}
.qg-issue-header {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 6px;
}
.qg-issue-title {
  font-size: 14px;
  font-weight: 500;
  color: #303133;
  flex: 1;
}
.qg-issue-desc {
  font-size: 13px;
  color: #606266;
  line-height: 1.5;
  margin-bottom: 6px;
}
.qg-issue-meta {
  display: flex;
  gap: 12px;
  font-size: 12px;
  color: #909399;
}
.qg-category {
  font-weight: 500;
}
.qg-empty-state {
  padding: 20px 0;
}
.qg-actions {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
  margin-top: 12px;
  padding-top: 12px;
  border-top: 1px solid #ebeef5;
}
</style>
