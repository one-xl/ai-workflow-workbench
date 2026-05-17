<template>
  <div>
    <div class="page-head">
      <h1>执行日志</h1>
      <el-space>
        <el-select v-model="filter.status" placeholder="状态筛选" clearable @change="load" style="width: 120px">
          <el-option label="成功" value="completed" />
          <el-option label="失败" value="failed" />
          <el-option label="已取消" value="canceled" />
          <el-option label="已跳过" value="skipped" />
        </el-select>
        <el-input v-model="filter.workflow_id" placeholder="工作流 ID" clearable @change="load" style="width: 120px" />
        <el-button type="primary" @click="load" :loading="loading">刷新</el-button>
      </el-space>
    </div>

    <el-table :data="items" class="panel" v-loading="loading">
      <el-table-column prop="id" label="ID" width="70" />
      <el-table-column label="工作流/节点" width="160">
        <template #default="{ row }">
          <div class="muted" style="font-size: 12px">WF: {{ row.workflow_id }}</div>
          <div v-if="row.node_id">Node: {{ row.node_id }}</div>
          <div v-else class="muted">全局任务</div>
        </template>
      </el-table-column>
      <el-table-column prop="status" label="状态" width="110">
        <template #default="{ row }">
          <el-tag :type="statusType(row.status)">{{ row.status }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column label="耗时/Token" width="160">
        <template #default="{ row }">
          <div>{{ row.duration_ms }} ms</div>
          <div class="muted" style="font-size: 12px">{{ row.token_usage }} tokens</div>
        </template>
      </el-table-column>
      <el-table-column prop="error_message" label="错误信息" min-width="200" show-overflow-tooltip>
        <template #default="{ row }">
          <span :class="{ 'error-text': row.status === 'failed' }">{{ row.error_message || '-' }}</span>
        </template>
      </el-table-column>
      <el-table-column prop="created_at" label="时间" width="160">
        <template #default="{ row }">{{ formatDate(row.created_at) }}</template>
      </el-table-column>
      <el-table-column label="操作" width="90" fixed="right">
        <template #default="{ row }">
          <el-button size="small" @click="viewDetail(row)">详情</el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-drawer v-model="drawer" size="50%" title="日志详情">
      <template v-if="current">
        <div class="detail-info">
          <el-descriptions :column="2" border>
            <el-descriptions-item label="日志 ID">{{ current.id }}</el-descriptions-item>
            <el-descriptions-item label="状态"><el-tag :type="statusType(current.status)">{{ current.status }}</el-tag></el-descriptions-item>
            <el-descriptions-item label="耗时">{{ current.duration_ms }} ms</el-descriptions-item>
            <el-descriptions-item label="Token 使用">{{ current.token_usage }}</el-descriptions-item>
          </el-descriptions>
        </div>

        <el-collapse v-model="activeNames" style="margin-top: 20px">
          <el-collapse-item title="请求 Payload (Request)" name="1">
            <div class="payload-box">
              <pre>{{ formatJson(current.request_payload) }}</pre>
            </div>
          </el-collapse-item>
          <el-collapse-item title="响应 Payload (Response)" name="2">
            <div class="payload-box">
              <pre>{{ formatJson(current.response_payload) }}</pre>
            </div>
          </el-collapse-item>
          <el-collapse-item title="完整错误信息" name="3" v-if="current.error_message">
            <div class="payload-box error-box">
              <pre>{{ current.error_message }}</pre>
            </div>
          </el-collapse-item>
        </el-collapse>
      </template>
    </el-drawer>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { api } from '../api/workbench'
import type { ExecutionLog } from '../types'

const items = ref<ExecutionLog[]>([])
const loading = ref(false)
const drawer = ref(false)
const current = ref<ExecutionLog>()
const activeNames = ref(['2', '3'])
const filter = reactive({
  status: '',
  workflow_id: ''
})

async function load() {
  loading.value = true
  try {
    // Note: Backend currently returns all logs, we filter on frontend for now 
    // or we could add query params to backend later.
    let logs = await api.logs()
    if (filter.status) {
      logs = logs.filter(l => l.status === filter.status)
    }
    if (filter.workflow_id) {
      logs = logs.filter(l => l.workflow_id === Number(filter.workflow_id))
    }
    items.value = logs
  } finally {
    loading.value = false
  }
}

function viewDetail(row: ExecutionLog) {
  current.value = row
  drawer.value = true
}

function statusType(status: string): 'success' | 'warning' | 'info' | 'danger' {
  const map: Record<string, 'success' | 'warning' | 'info' | 'danger'> = {
    completed: 'success',
    failed: 'danger',
    canceled: 'warning',
    skipped: 'info',
    running: 'info'
  }
  return map[status] || 'info'
}

function formatDate(dateStr: string) {
  if (!dateStr) return '-'
  const date = new Date(dateStr)
  return date.toLocaleString()
}

function formatJson(str: string) {
  if (!str) return '无'
  try {
    const obj = JSON.parse(str)
    return JSON.stringify(obj, null, 2)
  } catch (e) {
    return str
  }
}

onMounted(load)
</script>

<style scoped>
.muted { color: #909399; }
.error-text { color: #f56c6c; }
.detail-info { margin-bottom: 20px; }
.payload-box {
  background: #f8f9fa;
  padding: 12px;
  border-radius: 4px;
  max-height: 500px;
  overflow-y: auto;
}
.error-box {
  background: #fff0f0;
  color: #c00;
}
pre {
  margin: 0;
  font-family: 'Cascadia Code', 'Fira Code', monospace;
  font-size: 12px;
  line-height: 1.5;
  white-space: pre-wrap;
  word-break: break-all;
}
</style>
