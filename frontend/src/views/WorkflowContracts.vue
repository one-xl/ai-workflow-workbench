<template>
  <div class="contracts-container">
    <div class="header">
      <div class="title-section">
        <el-button @click="$router.push(`/workflows/${workflowId}`)" icon="ArrowLeft" circle />
        <h1>API 契约锁定 (Contract Lock)</h1>
      </div>
      <el-button type="warning" icon="Check" @click="runConsistencyCheck">运行一致性检查</el-button>
    </div>

    <div class="contracts-grid">
      <el-card v-for="contract in contracts" :key="contract.id" class="contract-card">
        <template #header>
          <div class="card-header">
            <span class="key">{{ contract.key }}</span>
            <el-tag size="small" type="success">LOCKED</el-tag>
          </div>
        </template>
        <div class="content">
          <pre>{{ formatJSON(contract.value_json) }}</pre>
        </div>
        <div class="footer">
          <span>版本: v{{ contract.version }}</span>
          <el-button link type="primary" @click="viewHistory(contract)">查看变更记录</el-button>
        </div>
      </el-card>
    </div>

    <el-dialog v-model="historyVisible" title="变更历史" width="700px">
      <el-timeline>
        <el-timeline-item
          v-for="change in currentHistory"
          :key="change.id"
          :timestamp="formatDate(change.created_at)"
          placement="top"
        >
          <el-card>
            <h4>变更原因: {{ change.reason }}</h4>
            <p>操作人: {{ change.changed_by }}</p>
            <div class="diff-view">
              <el-row :gutter="20">
                <el-col :span="12">
                  <div class="diff-box old">
                    <h5>旧版本</h5>
                    <pre>{{ formatJSON(change.old_value_json) }}</pre>
                  </div>
                </el-col>
                <el-col :span="12">
                  <div class="diff-box new">
                    <h5>新版本</h5>
                    <pre>{{ formatJSON(change.new_value_json) }}</pre>
                  </div>
                </el-col>
              </el-row>
            </div>
          </el-card>
        </el-timeline-item>
      </el-timeline>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import axios from 'axios'

const route = useRoute()
const workflowId = route.params.id
const contracts = ref<any[]>([])
const historyVisible = ref(false)
const currentHistory = ref<any[]>([])

const fetchContracts = async () => {
  try {
    const res = await axios.get(`/api/workflows/${workflowId}/contracts`)
    contracts.value = res.data
  } catch (err) {
    ElMessage.error('获取契约失败')
  }
}

const runConsistencyCheck = async () => {
  try {
    const res = await axios.post(`/api/workflows/${workflowId}/contracts/check`)
    if (res.data.passed) {
      ElMessage.success('契约检查通过')
    } else {
      ElMessage.warning('契约检查发现不一致')
    }
  } catch (err) {
    ElMessage.error('检查失败')
  }
}

const formatJSON = (jsonStr: string) => {
  try {
    return JSON.stringify(JSON.parse(jsonStr), null, 2)
  } catch (e) {
    return jsonStr
  }
}

const formatDate = (dateStr: string) => {
  return new Date(dateStr).toLocaleString()
}

const viewHistory = async (contract: any) => {
  // We'll need an endpoint for this, or just filter from a general history
  // For now, let's assume we can fetch it
  historyVisible.value = true
  // Mocking history for now
  currentHistory.value = [
    {
      id: 1,
      reason: '初始锁定',
      changed_by: 'system',
      old_value_json: '{}',
      new_value_json: contract.value_json,
      created_at: contract.created_at
    }
  ]
}

onMounted(fetchContracts)
</script>

<style scoped>
.contracts-container {
  padding: 24px;
  background: #f1f5f9;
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
}

.contracts-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(400px, 1fr));
  gap: 20px;
}

.contract-card {
  border-radius: 12px;
  transition: transform 0.2s;
}

.contract-card:hover {
  transform: translateY(-4px);
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.card-header .key {
  font-weight: 600;
  font-family: monospace;
}

.content pre {
  background: #1e293b;
  color: #e2e8f0;
  padding: 12px;
  border-radius: 8px;
  font-size: 12px;
  max-height: 300px;
  overflow-y: auto;
}

.footer {
  margin-top: 12px;
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-size: 13px;
  color: #64748b;
}

.diff-box {
  background: #f8fafc;
  padding: 8px;
  border-radius: 4px;
}

.diff-box h5 {
  margin: 0 0 8px 0;
  font-size: 12px;
  color: #64748b;
}

.diff-box pre {
  font-size: 10px;
  margin: 0;
  white-space: pre-wrap;
}
</style>
