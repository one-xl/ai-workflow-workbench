<template>
  <el-container class="app-shell" v-if="$route.path !== '/login'">
    <el-aside width="232px" class="sidebar">
      <div class="brand">
        <div class="brand-mark">AI</div>
        <div>
          <strong>AI 工作流积木台</strong>
          <span>Workflow Workbench</span>
        </div>
      </div>
      <el-menu router :default-active="$route.path" class="menu">
        <el-menu-item index="/">工作流列表</el-menu-item>
        <el-menu-item index="/workflows/new">新建工作流</el-menu-item>
        <el-menu-item index="/templates">📋 模板库</el-menu-item>
        <el-menu-item index="/model-providers">模型配置</el-menu-item>
        <el-menu-item index="/orchestrator">🤖 总控智能体</el-menu-item>
        <el-menu-item index="/model-plunger">🚽 模型马桶塞</el-menu-item>
        <el-menu-item index="/execution-logs">执行日志</el-menu-item>
        <el-menu-item index="/prompt-templates">Prompt 模板</el-menu-item>
        <el-menu-item index="/artifacts">成果资产</el-menu-item>
        <el-menu-item index="/dashboard">📊 控制台</el-menu-item>
      </el-menu>

      <div class="user-section">
        <div class="user-info">
          <el-avatar :size="24" class="avatar">{{ username?.charAt(0).toUpperCase() }}</el-avatar>
          <span>{{ username }}</span>
        </div>
        <el-button link @click="logout" size="small">退出登录</el-button>
      </div>
    </el-aside>
    <el-main class="main">
      <router-view />
    </el-main>
  </el-container>
  <router-view v-else />
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRouter } from 'vue-router'

const router = useRouter()
const username = computed(() => localStorage.getItem('username'))

function logout() {
  localStorage.removeItem('token')
  localStorage.removeItem('username')
  router.push('/login')
}
</script>

