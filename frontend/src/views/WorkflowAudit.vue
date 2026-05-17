<template>
  <div class="audit-container">
    <div class="header">
      <div class="title-section">
        <el-button @click="$router.push(`/workflows/${workflowId}`)" icon="ArrowLeft" circle />
        <h1>全量披露审计 (Full Audit)</h1>
      </div>
    </div>

    <el-tabs v-model="activeTab" class="premium-tabs">
      <el-tab-pane label="披露历史" name="disclosures">
        <el-table :data="disclosures" style="width: 100%" class="premium-table">
          <el-table-column prop="created_at" label="时间" width="180">
            <template #default="{ row }">{{ formatDate(row.created_at) }}</template>
          </el-table-column>
          <el-table-column prop="node_id" label="节点 ID" width="100" />
          <el-table-column prop="disclosure_level" label="等级" width="80" align="center">
            <template #default="{ row }">
              <el-tag size="small">L{{ row.disclosure_level }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="requested_by" label="请求者" width="120" />
          <el-table-column prop="disclosure_reason" label="原因" />
        </el-table>
      </el-tab-pane>

      <el-tab-pane label="上下文请求" name="requests">
        <el-table :data="requests" style="width: 100%" class="premium-table">
          <el-table-column prop="created_at" label="时间" width="180">
            <template #default="{ row }">{{ formatDate(row.created_at) }}</template>
          </el-table-column>
          <el-table-column prop="request_type" label="类型" width="150" />
          <el-table-column prop="target_level" label="目标等级" width="100" align="center">
            <template #default="{ row }">L{{ row.target_level }}</template>
          </el-table-column>
          <el-table-column prop="reason" label="原因" />
          <el-table-column prop="status" label="状态" width="120">
            <template #default="{ row }">
              <el-tag :type="getStatusTag(row.status)">{{ row.status }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column label="操作" width="150">
            <template #default="{ row }">
              <el-button v-if="row.status === 'pending'" link type="success" @click="handleApprove(row.id)">批准</el-button>
              <el-button v-if="row.status === 'pending'" link type="danger" @click="handleReject(row.id)">拒绝</el-button>
            </template>
          </el-table-column>
        </el-table>
      </el-tab-pane>
    </el-tabs>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import { api } from '../api/workbench'

const route = useRoute()
const workflowId = Number(route.params.id)
const activeTab = ref('disclosures')
const disclosures = ref<any[]>([])
const requests = ref<any[]>([])

const fetchData = async () => {
  try {
    // We need an endpoint for all disclosures of a workflow
    // For now, let's assume we can fetch them or we'll need to add it
    // Using a placeholder or listing all nodes' disclosures
    requests.value = await api.contextRequests(workflowId)
  } catch (err) {
    ElMessage.error('获取审计数据失败')
  }
}

const formatDate = (dateStr: string) => new Date(dateStr).toLocaleString()

const getStatusTag = (status: string): 'success' | 'warning' | 'info' | 'danger' => {
  const map: Record<string, 'success' | 'warning' | 'info' | 'danger'> = { pending: 'warning', approved: 'success', rejected: 'danger', fulfilled: 'info' }
  return map[status] || 'info'
}

const handleApprove = async (id: number) => {
  await api.approveRequest(workflowId, id)
  ElMessage.success('已批准')
  fetchData()
}

const handleReject = async (id: number) => {
  await api.rejectRequest(workflowId, id)
  ElMessage.success('已拒绝')
  fetchData()
}

onMounted(fetchData)
</script>

<style scoped>
.audit-container {
  padding: 24px;
  background: #f8fafc;
  min-height: 100vh;
}

.header {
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

.premium-tabs {
  background: #fff;
  padding: 20px;
  border-radius: 12px;
  box-shadow: 0 4px 6px -1px rgba(0, 0, 0, 0.1);
}
</style>
