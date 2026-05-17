<template>
  <div>
    <div class="page-head">
      <h1>工作流列表</h1>
      <el-button type="primary" @click="$router.push('/workflows/new')">新建工作流</el-button>
    </div>
    <div v-if="!loading && items.length === 0" class="panel">
      <el-empty description="暂无工作流，开始创建你的第一个 AI 任务吧">
        <el-button type="primary" @click="$router.push('/workflows/new')">立即新建</el-button>
      </el-empty>
    </div>
    <el-table v-else :data="items" class="panel" v-loading="loading">
      <el-table-column prop="title" label="标题" min-width="220" />
      <el-table-column prop="status" label="状态" width="120">
        <template #default="{ row }"><el-tag :type="tagType(row.status)">{{ row.status }}</el-tag></template>
      </el-table-column>
      <el-table-column label="进度" width="220">
        <template #default="{ row }"><el-progress :percentage="row.progress" /></template>
      </el-table-column>
      <el-table-column prop="created_at" label="创建时间" width="210">
        <template #default="{ row }">{{ new Date(row.created_at).toLocaleString() }}</template>
      </el-table-column>
      <el-table-column label="操作" width="220">
        <template #default="{ row }">
          <el-button size="small" @click="$router.push(`/workflows/${row.id}`)">进入画布</el-button>
          <el-button size="small" type="danger" @click="remove(row.id)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { api } from '../api/workbench'
import type { Workflow } from '../types'

const items = ref<Workflow[]>([])
const loading = ref(false)
const tagType = (s: string) => s === 'completed' ? 'success' : s === 'failed' ? 'danger' : s === 'running' ? 'primary' : 'info'
async function load() { loading.value = true; try { items.value = await api.workflows() } finally { loading.value = false } }
async function remove(id: number) {
  try {
    await ElMessageBox.confirm('确认删除该工作流和执行日志？', '删除确认', { type: 'warning' })
    await api.deleteWorkflow(id)
    ElMessage.success('已删除')
    load()
  } catch (e: any) {
    if (e === 'cancel' || e === 'close') return
    ElMessage.error(e.response?.data?.message || e.response?.data?.error || e.message || '删除失败')
  }
}
onMounted(load)
</script>
