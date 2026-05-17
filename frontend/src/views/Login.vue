<template>
  <div class="login-page">
    <div class="login-card panel">
      <div class="brand">
        <div class="brand-mark">AI</div>
        <h2>积木工作流</h2>
      </div>
      
      <el-tabs v-model="mode">
        <el-tab-pane label="用户登录" name="login">
          <el-form :model="form" @submit.prevent="submit" label-position="top">
            <el-form-item label="用户名">
              <el-input v-model="form.username" placeholder="请输入用户名" />
            </el-form-item>
            <el-form-item label="密码">
              <el-input v-model="form.password" type="password" placeholder="请输入密码" show-password />
            </el-form-item>
            <el-button type="primary" native-type="button" :loading="loading" class="full-width" @click="submit">登录</el-button>
          </el-form>
        </el-tab-pane>
        
        <el-tab-pane label="快速注册" name="register">
          <el-form :model="form" @submit.prevent="submit" label-position="top">
            <el-form-item label="用户名">
              <el-input v-model="form.username" placeholder="设置用户名" />
            </el-form-item>
            <el-form-item label="密码">
              <el-input v-model="form.password" type="password" placeholder="设置密码" show-password />
            </el-form-item>
            <el-button type="success" native-type="button" :loading="loading" class="full-width" @click="submit">注册并登录</el-button>
          </el-form>
        </el-tab-pane>
      </el-tabs>
      
      <div class="footer muted">
        提示：这是一个私有化部署的工作流平台
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { api } from '../api/workbench'

const router = useRouter()
const mode = ref('login')
const loading = ref(false)
const form = reactive({ username: '', password: '' })

async function submit() {
  if (!form.username || !form.password) return
  loading.value = true
  try {
    const data = mode.value === 'login' 
      ? await api.login(form) 
      : await api.register(form)
    
    localStorage.setItem('token', data.token)
    localStorage.setItem('username', data.username)
    ElMessage.success(mode.value === 'login' ? '登录成功' : '注册成功')
    router.push('/')
  } catch (e: any) {
    ElMessage.error(e.response?.data?.message || e.response?.data?.error || e.message || '操作失败，请检查网络连接')
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.login-page {
  height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: #f0f2f5;
}
.login-card {
  width: 380px;
  padding: 30px;
}
.brand {
  text-align: center;
  margin-bottom: 30px;
}
.brand-mark {
  width: 48px;
  height: 48px;
  background: var(--el-color-primary);
  color: white;
  border-radius: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-weight: bold;
  font-size: 24px;
  margin: 0 auto 15px;
}
.full-width { width: 100%; margin-top: 10px; }
.footer { text-align: center; margin-top: 30px; font-size: 12px; }
.muted { color: #909399; }
</style>
