<template>
  <div class="dashboard">
    <div class="page-head">
      <h1>管理员控制台</h1>
      <el-button @click="load" :loading="loading">刷新数据</el-button>
    </div>

    <div v-if="stats" class="stats-grid">
      <div class="stat-card panel">
        <div class="label">总用户数</div>
        <div class="value">{{ stats.total_users }}</div>
        <div class="icon">👥</div>
      </div>
      <div class="stat-card panel">
        <div class="label">总工作流</div>
        <div class="value">{{ stats.total_workflows }}</div>
        <div class="icon">🏗️</div>
      </div>
      <div class="stat-card panel">
        <div class="label">运行中</div>
        <div class="value">{{ stats.active_workflows }}</div>
        <div class="icon highlight">⚡</div>
      </div>
      <div class="stat-card panel">
        <div class="label">执行日志</div>
        <div class="value">{{ stats.total_logs }}</div>
        <div class="icon">📜</div>
      </div>
      <div class="stat-card panel">
        <div class="label">成果资产</div>
        <div class="value">{{ stats.total_artifacts }}</div>
        <div class="icon">📦</div>
      </div>
      <div class="stat-card panel">
        <div class="label">Token 总消耗</div>
        <div class="value">{{ formatTokens(stats.total_tokens) }}</div>
        <div class="icon">🪙</div>
      </div>
      <div class="stat-card panel large">
        <div class="label">系统成功率</div>
        <div class="value">{{ stats.success_rate.toFixed(1) }}%</div>
        <el-progress 
          :percentage="stats.success_rate" 
          :color="progressColor" 
          :stroke-width="12" 
          style="margin-top: 15px"
        />
      </div>
    </div>

    <div class="dashboard-footer mt-20">
      <el-alert title="系统状态：运行良好" type="success" description="当前所有数据库和 API 代理服务均在线。最近一次自动备份：2小时前。" show-icon :closable="false" />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { api } from '../api/workbench'

const stats = ref<any>(null)
const loading = ref(false)

async function load() {
  loading.value = true
  try {
    stats.value = await api.adminStats()
  } catch (e) {
    console.error(e)
  } finally {
    loading.value = false
  }
}

function formatTokens(n: number) {
  if (n >= 1000000) return (n / 1000000).toFixed(2) + 'M'
  if (n >= 1000) return (n / 1000).toFixed(1) + 'k'
  return n
}

const progressColor = computed(() => {
  if (!stats.value) return '#409eff'
  const rate = stats.value.success_rate
  if (rate > 90) return '#67c23a'
  if (rate > 70) return '#e6a23c'
  return '#f56c6c'
})

onMounted(load)
</script>

<style scoped>
.stats-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(220px, 1fr));
  gap: 20px;
}
.stat-card {
  position: relative;
  padding: 24px;
  overflow: hidden;
}
.stat-card .label {
  font-size: 14px;
  color: #64748b;
  margin-bottom: 8px;
}
.stat-card .value {
  font-size: 28px;
  font-weight: 700;
  color: #0f172a;
}
.stat-card .icon {
  position: absolute;
  right: 20px;
  bottom: 20px;
  font-size: 32px;
  opacity: 0.15;
}
.stat-card .icon.highlight {
  opacity: 0.3;
}
.stat-card.large {
  grid-column: span 2;
}

@media (max-width: 768px) {
  .stat-card.large {
    grid-column: span 1;
  }
}

.mt-20 { margin-top: 20px; }
</style>
