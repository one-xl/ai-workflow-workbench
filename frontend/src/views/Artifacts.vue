<template>
  <div>
    <div class="page-head">
      <h1>成果资产</h1>
      <el-space>
        <el-input v-model="filter.workflow_id" placeholder="按工作流 ID 筛选" clearable @change="load" style="width: 180px" />
        <el-button type="primary" @click="load" :loading="loading">刷新</el-button>
      </el-space>
    </div>

    <el-table :data="items" class="panel" v-loading="loading">
      <el-table-column prop="id" label="ID" width="70" />
      <el-table-column prop="name" label="名称" min-width="180" />
      <el-table-column prop="artifact_type" label="类型" width="130">
        <template #default="{ row }">
          <el-tag size="small">{{ row.artifact_type }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="format" label="格式" width="100" />
      <el-table-column prop="workflow_id" label="工作流" width="90" />
      <el-table-column prop="created_at" label="生成时间" width="160">
        <template #default="{ row }">{{ new Date(row.created_at).toLocaleString() }}</template>
      </el-table-column>
      <el-table-column label="操作" width="220" fixed="right">
        <template #default="{ row }">
          <el-button size="small" @click="view(row)">详情</el-button>
          <el-button size="small" type="success" plain @click="download(row)">下载</el-button>
          <el-button size="small" type="danger" plain @click="remove(row.id)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-drawer v-model="drawer" size="50%" :title="`资产详情 - ${current?.name}`">
      <template v-if="current">
        <div class="detail-meta">
          <el-tag>{{ current.artifact_type }}</el-tag>
          <el-tag type="info" style="margin-left: 10px">{{ current.format }}</el-tag>
          <span class="muted" style="margin-left: 20px">生成于 {{ new Date(current.created_at).toLocaleString() }}</span>
        </div>
        <div class="artifact-content">
          <pre v-if="current.format !== 'markdown'">{{ current.content }}</pre>
          <div v-else class="markdown-body" v-html="renderMarkdown(current.content)"></div>
        </div>
      </template>
      <template #footer>
        <el-button type="primary" @click="download(current!)">下载文件</el-button>
        <el-button @click="drawer = false">关闭</el-button>
      </template>
    </el-drawer>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { api } from '../api/workbench'

const items = ref<any[]>([])
const loading = ref(false)
const drawer = ref(false)
const current = ref<any>()
const filter = reactive({ workflow_id: '' })

async function load() {
  loading.value = true
  try {
    items.value = await api.artifacts(filter.workflow_id ? Number(filter.workflow_id) : undefined)
  } finally {
    loading.value = false
  }
}

function view(row: any) {
  current.value = row
  drawer.value = true
}

function download(row: any) {
  window.open(`${import.meta.env.VITE_API_BASE || ''}/api/artifacts/${row.id}/download`, '_blank')
}

async function remove(id: number) {
  try {
    await ElMessageBox.confirm('确定要删除该成果资产吗？', '提示', { type: 'warning' })
    await api.deleteArtifact(id)
    ElMessage.success('已删除')
    load()
  } catch (e: any) {
    if (e === 'cancel' || e === 'close') return
    ElMessage.error(e.response?.data?.message || e.response?.data?.error || e.message || '删除失败')
  }
}

function renderMarkdown(content: string) {
  // Simple rendering or just use a pre tag for now if no marked.js
  return `<pre style="white-space: pre-wrap; background: none; border: none; padding: 0">${content}</pre>`
}

onMounted(load)
</script>

<style scoped>
.detail-meta { margin-bottom: 20px; }
.artifact-content {
  background: #f8f9fa;
  padding: 20px;
  border-radius: 8px;
  border: 1px solid #e9ecef;
  min-height: 300px;
  max-height: 70vh;
  overflow-y: auto;
}
pre {
  margin: 0;
  font-family: 'Cascadia Code', 'Fira Code', monospace;
  font-size: 13px;
  line-height: 1.6;
  white-space: pre-wrap;
  word-break: break-all;
}
.muted { color: #909399; font-size: 13px; }
</style>
