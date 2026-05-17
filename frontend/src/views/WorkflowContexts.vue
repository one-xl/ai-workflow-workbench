<template>
  <div class="contexts-container">
    <div class="header">
      <div class="title-section">
        <el-button @click="$router.push(`/workflows/${workflowId}`)" icon="ArrowLeft" circle />
        <h1>结构化上下文记忆 (Memory)</h1>
      </div>
      <el-button type="primary" icon="Plus" @click="handleAdd">新增上下文</el-button>
    </div>

    <div class="filters">
      <el-radio-group v-model="filterType" size="large">
        <el-radio-button label="all">全部</el-radio-button>
        <el-radio-button label="global">全局</el-radio-button>
        <el-radio-button label="api_contract">API 契约</el-radio-button>
        <el-radio-button label="database_schema">数据库</el-radio-button>
        <el-radio-button label="naming_rule">命名规则</el-radio-button>
      </el-radio-group>
      <el-divider direction="vertical" />
      <el-select v-model="filterLevel" placeholder="披露等级" clearable style="width: 120px">
        <el-option label="Level 0" :value="0" />
        <el-option label="Level 1" :value="1" />
        <el-option label="Level 2" :value="2" />
        <el-option label="Level 3" :value="3" />
        <el-option label="Level 4" :value="4" />
      </el-select>
    </div>

    <el-table :data="filteredContexts" style="width: 100%" class="premium-table">
      <el-table-column prop="context_type" label="类型" width="150">
        <template #default="{ row }">
          <el-tag :type="getTypeTag(row.context_type)">{{ row.context_type }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="scope" label="作用域" width="100" />
      <el-table-column prop="module" label="模块" width="120" />
      <el-table-column prop="key" label="键名" width="180" />
      <el-table-column label="披露等级" width="100" align="center">
        <template #default="{ row }">
          <el-tag :type="row.disclosure_level >= 2 ? 'danger' : 'info'" size="small">L{{ row.disclosure_level }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column label="重要性" width="80" align="center">
        <template #default="{ row }">
          <span :style="{ color: row.importance >= 8 ? '#f56c6c' : '#606266' }">{{ row.importance }}</span>
        </template>
      </el-table-column>
      <el-table-column label="版本" width="80" align="center">
        <template #default="{ row }">
          <span class="version-tag">v{{ row.version }}</span>
        </template>
      </el-table-column>
      <el-table-column label="锁定状态" width="100" align="center">
        <template #default="{ row }">
          <el-icon v-if="row.is_locked" color="#f56c6c"><Lock /></el-icon>
          <el-icon v-else color="#909399"><Unlock /></el-icon>
        </template>
      </el-table-column>
      <el-table-column label="操作">
        <template #default="{ row }">
          <el-button link type="primary" @click="viewDetail(row)">查看详情</el-button>
          <el-button link :type="row.is_locked ? 'warning' : 'danger'" @click="toggleLock(row)">
            {{ row.is_locked ? '解锁' : '锁定' }}
          </el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-dialog v-model="dialogVisible" :title="currentCtx.id ? '编辑上下文' : '新增上下文'" width="600px" custom-class="premium-dialog">
      <el-form :model="currentCtx" label-width="100px">
        <el-form-item label="类型">
          <el-select v-model="currentCtx.context_type" placeholder="请选择类型" style="width: 100%">
            <el-option label="全局" value="global" />
            <el-option label="API 契约" value="api_contract" />
            <el-option label="数据库结构" value="database_schema" />
            <el-option label="命名规则" value="naming_rule" />
          </el-select>
        </el-form-item>
        <el-form-item label="作用域">
          <el-select v-model="currentCtx.scope" style="width: 100%">
            <el-option label="Global" value="global" />
            <el-option label="Backend" value="backend" />
            <el-option label="Frontend" value="frontend" />
          </el-select>
        </el-form-item>
        <el-form-item label="模块">
          <el-input v-model="currentCtx.module" placeholder="例如 workflow, auth, payment" />
        </el-form-item>
        <el-form-item label="披露等级">
          <el-slider v-model="currentCtx.disclosure_level" :min="0" :max="4" show-stops />
        </el-form-item>
        <el-form-item label="重要性">
          <el-slider v-model="currentCtx.importance" :min="1" :max="10" />
        </el-form-item>
        <el-form-item label="摘要">
          <el-input v-model="currentCtx.summary" type="textarea" :rows="2" />
        </el-form-item>
        <el-form-item label="标签 (Tags)">
          <el-input v-model="currentCtx.tags" placeholder="逗号分隔" />
        </el-form-item>
        <el-form-item label="键名">
          <el-input v-model="currentCtx.key" />
        </el-form-item>
        <el-form-item label="内容 (JSON)">
          <el-input type="textarea" v-model="currentCtx.value_json" :rows="10" font-family="monospace" />
        </el-form-item>
        <el-form-item v-if="currentCtx.is_locked" label="变更原因">
          <el-input v-model="lockReason" placeholder="更新锁定内容必须填写原因" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="saveContext">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import axios from 'axios'

const route = useRoute()
const workflowId = route.params.id
const contexts = ref<any[]>([])
const filterType = ref('all')
const filterLevel = ref<number | null>(null)
const dialogVisible = ref(false)
const currentCtx = ref<any>({ context_type: 'global', scope: 'global', key: '', value_json: '{}', is_locked: false, disclosure_level: 0, importance: 5, module: '', summary: '', tags: '' })
const lockReason = ref('')

const fetchContexts = async () => {
  try {
    const res = await axios.get(`/api/workflows/${workflowId}/contexts`)
    contexts.value = res.data
  } catch (err) {
    ElMessage.error('获取上下文失败')
  }
}

const filteredContexts = computed(() => {
  let list = contexts.value
  if (filterType.value !== 'all') {
    list = list.filter(c => c.context_type === filterType.value)
  }
  if (filterLevel.value !== null) {
    list = list.filter(c => c.disclosure_level === filterLevel.value)
  }
  return list
})

const getTypeTag = (type: string): 'success' | 'warning' | 'info' | 'danger' => {
  const map: Record<string, 'success' | 'warning' | 'info' | 'danger'> = {
    global: 'info',
    api_contract: 'success',
    database_schema: 'warning',
    naming_rule: 'info'
  }
  return map[type] || 'info'
}

const handleAdd = () => {
  currentCtx.value = { context_type: 'global', scope: 'global', key: '', value_json: '{}', is_locked: false, disclosure_level: 0, importance: 5, module: '', summary: '', tags: '' }
  dialogVisible.value = true
}

const viewDetail = (row: any) => {
  currentCtx.value = { ...row }
  dialogVisible.value = true
}

const toggleLock = async (row: any) => {
  if (row.is_locked) {
    const { value: reason } = await ElMessageBox.prompt('请输入解锁原因', '解锁契约', {
      inputPattern: /.+/,
      inputErrorMessage: '原因不能为空'
    })
    try {
      await axios.post(`/api/workflows/${workflowId}/contexts/${row.id}/unlock`, { reason })
      ElMessage.success('已解锁')
      fetchContexts()
    } catch (err) {
      ElMessage.error('操作失败')
    }
  } else {
    try {
      await axios.post(`/api/workflows/${workflowId}/contexts/${row.id}/lock`)
      ElMessage.success('已锁定')
      fetchContexts()
    } catch (err) {
      ElMessage.error('操作失败')
    }
  }
}

const saveContext = async () => {
  try {
    if (currentCtx.value.id) {
      await axios.put(`/api/workflows/${workflowId}/contexts/${currentCtx.value.id}`, {
        value_json: currentCtx.value.value_json,
        reason: lockReason.value
      })
    } else {
      await axios.post(`/api/workflows/${workflowId}/contexts`, currentCtx.value)
    }
    ElMessage.success('保存成功')
    dialogVisible.value = false
    fetchContexts()
  } catch (err: any) {
    ElMessage.error(err.response?.data?.error || '保存失败')
  }
}

onMounted(fetchContexts)
</script>

<style scoped>
.contexts-container {
  padding: 24px;
  background: #f8fafc;
  min-height: 100vh;
}

.header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 24px;
}

.title-section {
  display: flex;
  align-items: center;
  gap: 16px;
}

.title-section h1 {
  margin: 0;
  font-size: 24px;
  font-weight: 600;
  color: #1e293b;
}

.filters {
  margin-bottom: 20px;
}

.premium-table {
  border-radius: 12px;
  overflow: hidden;
  box-shadow: 0 4px 6px -1px rgba(0, 0, 0, 0.1), 0 2px 4px -1px rgba(0, 0, 0, 0.06);
}

.version-tag {
  background: #e2e8f0;
  color: #475569;
  padding: 2px 6px;
  border-radius: 4px;
  font-size: 12px;
  font-weight: 600;
}
</style>
