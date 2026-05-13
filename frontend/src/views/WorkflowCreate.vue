<template>
  <div>
    <div class="page-head">
      <h1>新建工作流</h1>
      <el-button @click="$router.push('/')">返回</el-button>
    </div>
    <div class="panel">
      <el-alert
        v-if="!loading && providers.length === 0"
        title="尚未配置模型平台"
        type="warning"
        description="在使用 AI 自动拆解功能前，请先前往「模型配置」添加一个 OpenAI 兼容的 API 平台。"
        show-icon
        :closable="false"
        style="margin-bottom: 20px"
      >
        <template #default>
          <div style="margin-top: 10px">
            <el-button type="primary" size="small" @click="$router.push('/model-providers')">立即去配置</el-button>
          </div>
        </template>
      </el-alert>

      <el-form label-width="100px">
        <el-form-item label="模型平台">
          <el-select v-model="modelProviderId" placeholder="请选择模型平台" style="width: 360px" @change="onParamsChange">
            <el-option v-for="p in providers" :key="p.id" :label="`${p.name} / ${p.default_model}`" :value="p.id" />
          </el-select>
          <el-button text type="primary" @click="$router.push('/model-providers')">去配置</el-button>
        </el-form-item>
        <el-form-item label="复杂需求">
          <el-input 
            v-model="requirement" 
            type="textarea" 
            :rows="10" 
            placeholder="例如：帮我生成一个 30 秒 AI 短视频，主题是大学生用 AI 做毕业设计..." 
            @input="onParamsChange"
          />
          <div class="token-estimate" v-if="estimation">
            <el-icon><info-filled /></el-icon>
            预计输入: <strong>{{ estimation.input_tokens }}</strong> tokens | 
            预计总消耗: <strong>{{ estimation.total_token_range[0] }} - {{ estimation.total_token_range[1] }}</strong> tokens
            <span v-if="estimation.estimated_cost"> | 预估成本: <strong>¥{{ estimation.estimated_cost.toFixed(4) }}</strong></span>
          </div>
        </el-form-item>
        <el-form-item>
          <div style="margin-bottom: 12px">
            <el-checkbox v-model="autoJump" label="解析成功后直接进入画布" />
          </div>
          <el-button type="primary" size="large" :loading="loading" :disabled="!modelProviderId" @click="analyze">AI 自动拆解任务</el-button>
        </el-form-item>
      </el-form>

      <div v-if="loading" class="ai-thinking-wrap">
        <div v-for="(s, i) in thinkingSteps" :key="i" class="thinking-step" :class="{ active: currentStep === i, done: currentStep > i }">
          <el-icon v-if="currentStep > i"><circle-check /></el-icon>
          <el-icon v-else-if="currentStep === i" class="is-loading"><loading /></el-icon>
          <el-icon v-else><circle-close-filled style="opacity: 0.2" /></el-icon>
          <span>{{ s }}</span>
        </div>
      </div>
    </div>

    <div v-if="result" class="panel" style="margin-top:16px">
      <div class="result-header">
        <h2>{{ result.workflow.title }}</h2>
        <el-tag type="success">拆解成功</el-tag>
      </div>
      <p class="muted">{{ result.workflow.description }}</p>
      
      <el-table :data="result.nodes" style="margin-top: 15px">
        <el-table-column prop="title" label="任务节点" />
        <el-table-column prop="node_type" label="类型" width="160">
          <template #default="{ row }">
            <el-tag size="small" effect="plain">{{ row.node_type }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="level" label="层级" width="80" align="center" />
        <el-table-column label="最小单元" width="100" align="center">
          <template #default="{ row }">
            <el-icon v-if="row.max_once_solvable" color="#67c23a"><check /></el-icon>
            <span v-else>-</span>
          </template>
        </el-table-column>
      </el-table>
      
      <div style="margin-top: 20px; text-align: center">
        <el-button type="success" size="large" @click="$router.push(`/workflows/${result.workflow.id}`)">确认并进入画布</el-button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { InfoFilled, Check, CircleCheck, Loading, CircleCloseFilled } from '@element-plus/icons-vue'
import { api } from '../api/workbench'
import type { ModelProvider, WorkflowDetail } from '../types'
import { debounce } from 'lodash-es'

const router = useRouter()
const providers = ref<ModelProvider[]>([])
const modelProviderId = ref<number>()
const requirement = ref('帮我生成一个 30 秒的 AI 短视频，主题是大学生用 AI 做毕业设计，风格抽象幽默，包含分镜、旁白、画面提示词和剪辑节奏。')
const result = ref<WorkflowDetail>()
const loading = ref(false)
const estimation = ref<any>(null)
const autoJump = ref(true)
const thinkingSteps = ['正在理解您的项目需求...', '正在分析任务依赖关系...', '正在构建最优工作流拓扑...', '正在保存并部署工作流...']
const currentStep = ref(0)

let thinkingTimer: any = null
function startThinking() {
  currentStep.value = 0
  thinkingTimer = setInterval(() => {
    if (currentStep.value < thinkingSteps.length - 1) {
      currentStep.value++
    }
  }, 3500)
}
function stopThinking() {
  clearInterval(thinkingTimer)
  currentStep.value = thinkingSteps.length
}

async function analyze() {
  if (!modelProviderId.value || !requirement.value.trim()) return ElMessage.warning('请填写需求并选择模型平台')
  loading.value = true
  result.value = undefined
  startThinking()
  try { 
    const res = await api.analyze({ original_requirement: requirement.value, model_provider_id: modelProviderId.value }) 
    result.value = res
    stopThinking()
    ElMessage.success('任务拆解完成')
    if (autoJump.value) {
      router.push(`/workflows/${res.workflow.id}`)
    }
  } catch (e: any) {
    stopThinking()
    ElMessage.error('拆解失败: ' + (e.response?.data?.message || e.message))
  } finally {
    loading.value = false
  }
}

const updateEstimation = debounce(async () => {
  if (!requirement.value.trim()) {
    estimation.value = null
    return
  }
  const provider = providers.value.find(p => p.id === modelProviderId.value)
  try {
    estimation.value = await api.estimateToken({
      model: provider?.default_model,
      messages: [{ role: 'user', content: requirement.value }],
      task_type: 'workflow_analyze'
    })
  } catch (e) {
    console.error('Token estimation failed', e)
  }
}, 500)

function onParamsChange() {
  updateEstimation()
}

onMounted(async () => {
  providers.value = await api.providers()
  if (providers.value.length > 0) {
    modelProviderId.value = providers.value[0].id
    updateEstimation()
  }
})
</script>

<style scoped>
.token-estimate {
  margin-top: 8px;
  font-size: 13px;
  color: #606266;
  display: flex;
  align-items: center;
  gap: 5px;
}
.token-estimate strong {
  color: #409eff;
}
.result-header {
  display: flex;
  align-items: center;
  gap: 15px;
  margin-bottom: 10px;
}
.result-header h2 {
  margin: 0;
}
.ai-thinking-wrap {
  margin-top: 24px;
  padding-top: 24px;
  border-top: 1px dashed #e2e8f0;
}
.thinking-step {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 16px;
  color: #94a3b8;
  font-size: 14px;
  transition: all 0.3s;
}
.thinking-step.active {
  color: #3b82f6;
  font-weight: 600;
  transform: translateX(5px);
}
.thinking-step.done {
  color: #10b981;
}
.is-loading {
  animation: rotating 2s linear infinite;
}
@keyframes rotating {
  from { transform: rotate(0deg); }
  to { transform: rotate(360deg); }
}
</style>
