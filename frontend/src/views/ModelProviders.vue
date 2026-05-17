<template>
  <div>
    <div class="page-head">
      <h1>模型配置</h1>
      <el-button type="primary" @click="open()">新增平台</el-button>
    </div>

    <el-alert title="安全提示" type="info" description="API Key 将以 AES 加密方式存储在本地数据库中，且不会明文返回给前端。" show-icon :closable="false" style="margin-bottom: 20px" />

    <el-table :data="items" class="panel" v-loading="loading">
      <el-table-column prop="name" label="名称" min-width="120" />
      <el-table-column prop="provider_type" label="类型" width="120">
        <template #default="{ row }">
          <el-tag size="small">{{ row.provider_type }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="base_url" label="Base URL" show-overflow-tooltip />
      <el-table-column prop="default_model" label="默认模型" width="180" />
      <el-table-column label="操作" width="350" fixed="right">
        <template #default="{ row }">
          <el-button size="small" type="success" plain @click="test(row.id)">连通性测试</el-button>
          <el-dropdown @command="(cmd: string) => config(row.id, cmd)" style="margin-left: 12px; margin-right: 12px">
            <el-button size="small">配置片段 <el-icon class="el-icon--right"><arrow-down /></el-icon></el-button>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item command="cursor">Cursor</el-dropdown-item>
                <el-dropdown-item command="continue">Continue (VSCode/JetBrains)</el-dropdown-item>
                <el-dropdown-item command="openwebui">Open WebUI</el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
          <el-button size="small" @click="open(row)">编辑</el-button>
          <el-button size="small" type="danger" plain @click="remove(row.id)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-dialog v-model="dialog" :title="editingId ? '编辑平台' : '新增平台'" width="640px">
      <el-form label-width="120px" :model="form">
        <el-form-item label="快捷预设" v-if="!editingId">
          <el-select v-model="selectedPreset" placeholder="选择预设以快速填充" @change="applyPreset" style="width: 100%">
            <el-option v-for="p in presets" :key="p.name" :label="p.name" :value="p.name" />
          </el-select>
        </el-form-item>
        <el-form-item label="名称" required><el-input v-model="form.name" placeholder="例如：DeepSeek 官方" /></el-form-item>
        <el-form-item label="平台类型" required>
          <el-select v-model="form.provider_type" style="width: 100%">
            <el-option label="DeepSeek" value="deepseek" />
            <el-option label="OpenAI" value="openai" />
            <el-option label="通义千问 (Qwen)" value="qwen" />
            <el-option label="Kimi (Moonshot)" value="kimi" />
            <el-option label="硅基流动 (SiliconFlow)" value="siliconflow" />
            <el-option label="Ollama" value="ollama" />
            <el-option label="其他 (OpenAI 兼容)" value="openai-compatible" />
          </el-select>
        </el-form-item>
        <el-form-item label="Base URL" required><el-input v-model="form.base_url" placeholder="https://api.example.com" /></el-form-item>
        <el-form-item label="Endpoint"><el-input v-model="form.endpoint_path" placeholder="/v1/chat/completions" /></el-form-item>
        <el-form-item label="默认模型" required><el-input v-model="form.default_model" placeholder="gpt-4o / deepseek-chat" /></el-form-item>
        <el-form-item label="API Key">
          <el-input v-model="form.api_key" type="password" show-password :placeholder="editingId ? '留空表示不修改' : '填入 API Key'" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialog=false">取消</el-button>
        <el-button type="primary" @click="save" :loading="saving">保存配置</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="configDialog" :title="`工具配置片段 - ${configTool.toUpperCase()}`" width="600px">
      <div class="config-box">
        <pre>{{ configText }}</pre>
      </div>
      <template #footer>
        <el-button type="primary" @click="copyConfig">复制到剪贴板</el-button>
        <el-button @click="configDialog=false">关闭</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { ArrowDown } from '@element-plus/icons-vue'
import { api } from '../api/workbench'
import type { ModelProvider } from '../types'

const items = ref<ModelProvider[]>([])
const loading = ref(false)
const saving = ref(false)
const dialog = ref(false)
const configDialog = ref(false)
const configText = ref('')
const configTool = ref('')
const editingId = ref<number>()
const selectedPreset = ref('')

const form = reactive<any>({ 
  name: '', 
  provider_type: 'openai-compatible', 
  base_url: '', 
  endpoint_path: '/v1/chat/completions', 
  default_model: '', 
  api_key: '', 
  is_active: true 
})

const presets = [
  { name: 'DeepSeek', type: 'deepseek', url: 'https://api.deepseek.com', endpoint: '/v1/chat/completions', model: 'deepseek-chat' },
  { name: 'OpenAI', type: 'openai', url: 'https://api.openai.com', endpoint: '/v1/chat/completions', model: 'gpt-4o' },
  { name: '通义千问 (Qwen)', type: 'qwen', url: 'https://dashscope.aliyuncs.com/compatible-mode', endpoint: '/v1/chat/completions', model: 'qwen-max' },
  { name: 'Kimi (Moonshot)', type: 'kimi', url: 'https://api.moonshot.cn', endpoint: '/v1/chat/completions', model: 'moonshot-v1-8k' },
  { name: '硅基流动 (SiliconFlow)', type: 'siliconflow', url: 'https://api.siliconflow.cn', endpoint: '/v1/chat/completions', model: 'deepseek-ai/DeepSeek-V3' },
  { name: 'Ollama (Local)', type: 'ollama', url: 'http://localhost:11434', endpoint: '/v1/chat/completions', model: 'llama3' },
]

function applyPreset(name: string) {
  const p = presets.find(item => item.name === name)
  if (p) {
    form.name = p.name
    form.provider_type = p.type
    form.base_url = p.url
    form.endpoint_path = p.endpoint
    form.default_model = p.model
  }
}

async function load() {
  loading.value = true
  try {
    items.value = await api.providers()
  } finally {
    loading.value = false
  }
}

function open(row?: ModelProvider) {
  editingId.value = row?.id
  selectedPreset.value = ''
  Object.assign(form, row ? { ...row, api_key: '' } : { 
    name: '', 
    provider_type: 'openai-compatible', 
    base_url: '', 
    endpoint_path: '/v1/chat/completions', 
    default_model: '', 
    api_key: '', 
    is_active: true 
  })
  dialog.value = true
}

async function save() {
  if (!form.name || !form.base_url || !form.default_model) {
    ElMessage.warning('请填写必填项')
    return
  }
  saving.value = true
  try {
    editingId.value ? await api.updateProvider(editingId.value, form) : await api.createProvider(form)
    dialog.value = false
    ElMessage.success('已保存')
    load()
  } catch (e: any) {
    ElMessage.error('保存失败: ' + (e.response?.data?.message || e.message))
  } finally {
    saving.value = false
  }
}

async function test(id: number) {
  try {
    await api.testProvider(id)
    ElMessage.success('连通性测试通过！')
  } catch (e: any) {
    const msg = e.response?.data?.message || e.message
    ElMessageBox.alert(msg, '连通性测试失败', { type: 'error', confirmButtonText: '知道了' })
  }
}

async function config(id: number, tool: string) {
  try {
    const res = await api.generateConfig(id, tool)
    configText.value = res.config
    configTool.value = tool
    configDialog.value = true
  } catch (e: any) {
    ElMessage.error('获取配置片段失败')
  }
}

function copyConfig() {
  navigator.clipboard.writeText(configText.value)
  ElMessage.success('已复制到剪贴板')
}

async function remove(id: number) {
  try {
    await ElMessageBox.confirm('确定要删除该模型平台吗？', '警告', { type: 'warning' })
    await api.deleteProvider(id)
    ElMessage.success('已删除')
    load()
  } catch (e: any) {
    if (e === 'cancel' || e === 'close') return
    ElMessage.error(e.response?.data?.message || e.response?.data?.error || e.message || '删除失败')
  }
}

onMounted(load)
</script>

<style scoped>
.config-box {
  background: #f8f9fa;
  padding: 15px;
  border-radius: 4px;
  border: 1px solid #e9ecef;
  max-height: 400px;
  overflow-y: auto;
}
pre {
  margin: 0;
  font-family: 'Cascadia Code', 'Fira Code', monospace;
  font-size: 13px;
  line-height: 1.5;
  white-space: pre-wrap;
  word-break: break-all;
}
</style>

