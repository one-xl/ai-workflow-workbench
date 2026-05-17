<template>
  <div>
    <div class="page-head">
      <h1>工作流模板</h1>
      <el-switch v-model="demoMode" active-text="离线演示模式" inactive-text="正常模式" style="margin-left:16px" />
    </div>

    <el-alert v-if="demoMode" type="warning" title="离线演示模式已开启" description="导入模板时将自动填充演示结果，无需连接模型即可体验系统全部功能。" show-icon :closable="false" style="margin-bottom:20px" />

    <div class="template-grid" v-loading="loading">
      <div v-for="t in items" :key="t.id" class="template-card panel" @click="preview(t)">
        <div class="card-icon">{{ t.icon }}</div>
        <h3>{{ t.title }}</h3>
        <p class="muted">{{ t.description }}</p>
        <div class="card-meta">
          <el-tag size="small" type="info">{{ t.category }}</el-tag>
          <el-tag size="small" :type="diffColor(t.difficulty)">{{ diffLabel(t.difficulty) }}</el-tag>
        </div>
        <el-button type="primary" size="small" class="import-btn" @click.stop="doImport(t)" :loading="importing === t.id">
          {{ demoMode ? '演示导入' : '导入为工作流' }}
        </el-button>
        <el-button v-if="!t.is_built_in" type="danger" size="small" plain class="delete-btn" @click.stop="confirmDelete(t)">
          删除
        </el-button>
      </div>
    </div>

    <!-- Preview Drawer -->
    <el-drawer v-model="showPreview" :title="current?.title" size="520px">
      <template v-if="detail">
        <h4>节点列表（{{ detail.nodes?.length }} 个）</h4>
        <el-timeline>
          <el-timeline-item v-for="n in detail.nodes" :key="n.id" :type="n.node_type === 'review' ? 'warning' : 'primary'">
            <strong>{{ n.title }}</strong>
            <p class="muted" style="margin:4px 0 0">{{ n.description || n.prompt?.slice(0,80) }}</p>
            <el-tag size="small" style="margin-top:4px">{{ n.node_type }}</el-tag>
            <el-tag size="small" type="info" style="margin-left:6px">~{{ n.estimated_tokens }} tokens</el-tag>
          </el-timeline-item>
        </el-timeline>
        <el-button type="primary" @click="doImport(current!)" :loading="importing === current?.id" style="width:100%;margin-top:16px">
          {{ demoMode ? '以演示模式导入' : '导入为工作流' }}
        </el-button>
      </template>
    </el-drawer>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { api } from '../api/workbench'

const router = useRouter()
const items = ref<any[]>([])
const loading = ref(false)
const importing = ref<number | null>(null)
const demoMode = ref(false)
const showPreview = ref(false)
const current = ref<any>(null)
const detail = ref<any>(null)

onMounted(async () => {
  loading.value = true
  try { items.value = await api.workflowTemplates() } catch {}
  loading.value = false
})

async function preview(t: any) {
  current.value = t
  showPreview.value = true
  try { detail.value = await api.workflowTemplate(t.id) } catch {}
}

async function doImport(t: any) {
  importing.value = t.id
  try {
    const res = await api.importTemplate(t.id, demoMode.value)
    ElMessage.success(`已导入「${t.title}」${demoMode.value ? '（演示模式）' : ''}`)
    showPreview.value = false
    router.push(`/workflows/${res.workflow.id}`)
  } catch (e: any) {
    ElMessage.error(e.response?.data?.message || '导入失败')
  } finally {
    importing.value = null
  }
}

function diffColor(d: string) {
  return d === 'beginner' ? 'success' : d === 'advanced' ? 'danger' : 'warning'
}
function diffLabel(d: string) {
  return d === 'beginner' ? '入门' : d === 'advanced' ? '进阶' : '中级'
}

async function confirmDelete(t: any) {
  try {
    await ElMessageBox.confirm(`确定要删除模板「${t.title}」吗？`, '提示', { type: 'warning' })
    await api.deleteWorkflowTemplate(t.id)
    ElMessage.success('已删除')
    items.value = items.value.filter(item => item.id !== t.id)
  } catch (e: any) {
    if (e === 'cancel' || e === 'close') return
    ElMessage.error(e.response?.data?.message || e.response?.data?.error || e.message || '删除失败')
  }
}
</script>

<style scoped>
.template-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  gap: 20px;
}
.template-card {
  cursor: pointer;
  transition: transform 0.2s, box-shadow 0.2s;
  position: relative;
  padding-bottom: 56px;
}
.template-card:hover {
  transform: translateY(-3px);
  box-shadow: 0 8px 24px rgba(15,23,42,0.12);
}
.card-icon {
  font-size: 36px;
  margin-bottom: 12px;
}
.template-card h3 { margin: 0 0 8px; font-size: 16px; }
.template-card p { font-size: 13px; line-height: 1.5; margin: 0 0 12px; }
.card-meta { display: flex; gap: 8px; }
.import-btn {
  position: absolute;
  bottom: 18px;
  right: 18px;
}
.delete-btn {
  position: absolute;
  bottom: 18px;
  left: 18px;
}
</style>
