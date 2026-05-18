<template>
  <el-dialog v-model="visible" title="外部 Agent 接入" width="700px" @close="onClose">
    <el-form label-width="120px">
      <el-form-item label="Agent 类型">
        <el-select v-model="form.agent_type" style="width: 100%">
          <el-option label="通用 Agent" value="generic" />
          <el-option label="Codex" value="codex" />
          <el-option label="Gemini" value="gemini" />
          <el-option label="MiMo" value="mimo" />
          <el-option label="Cursor" value="cursor" />
          <el-option label="Claude Code" value="claude_code" />
          <el-option label="Antigravity" value="antigravity" />
          <el-option label="Custom Agent" value="custom" />
        </el-select>
      </el-form-item>

      <el-form-item label="接入模式">
        <el-radio-group v-model="form.mode">
          <el-radio value="telemetry">轻量执行器 Telemetry</el-radio>
          <el-radio value="orchestrator">外部总控 Orchestrator</el-radio>
        </el-radio-group>
      </el-form-item>

      <el-form-item label="权限模板">
        <el-select v-model="form.permission_template" style="width: 100%">
          <el-option label="只读观察" value="readonly" />
          <el-option label="只上报进度" value="telemetry_progress" />
          <el-option label="执行并提交产物 (推荐)" value="telemetry_executor" />
          <el-option label="外部总控" value="external_orchestrator" />
        </el-select>
      </el-form-item>

      <el-form-item label="Token 有效期">
        <el-select v-model="form.expires_in_seconds" style="width: 100%">
          <el-option label="1 小时" :value="3600" />
          <el-option label="6 小时" :value="21600" />
          <el-option label="24 小时 (推荐)" :value="86400" />
          <el-option label="7 天" :value="604800" />
        </el-select>
      </el-form-item>
    </el-form>

    <el-alert type="warning" :closable="false" style="margin-bottom: 16px">
      <template #title>
        <div style="font-size: 13px">
          <p style="margin: 0 0 4px"><strong>安全提示</strong></p>
          <ul style="margin: 0; padding-left: 16px">
            <li>Token 只显示一次，请立即保存</li>
            <li>不要把 Token 发给不可信 Agent</li>
            <li>Telemetry 模式下 Agent 不能创建或拆解 Workflow</li>
            <li>Orchestrator 模式权限更高，请谨慎使用</li>
            <li>可以随时撤销 Token</li>
          </ul>
        </div>
      </template>
    </el-alert>

    <div v-if="result" class="result-section">
      <el-tabs v-model="resultTab">
        <el-tab-pane label="Prompt" name="prompt">
          <div class="prompt-box">
            <pre>{{ result.agent_prompt }}</pre>
          </div>
          <el-button type="primary" @click="copyPrompt" style="margin-top: 8px">复制 Prompt</el-button>
        </el-tab-pane>

        <el-tab-pane label="连接 JSON" name="json">
          <div class="prompt-box">
            <pre>{{ formattedJSON }}</pre>
          </div>
          <el-button @click="copyJSON" style="margin-top: 8px">复制 JSON</el-button>
        </el-tab-pane>

        <el-tab-pane label="Token" name="token">
          <el-alert type="error" :closable="false" style="margin-bottom: 12px">
            请立即保存 Token，关闭后无法再次查看。
          </el-alert>
          <div class="prompt-box">
            <pre>{{ result.external_token_once }}</pre>
          </div>
          <el-button @click="copyToken" style="margin-top: 8px">复制 Token</el-button>
        </el-tab-pane>
      </el-tabs>
    </div>

    <div v-if="connectionCode" class="code-section">
      <el-divider />
      <h4>一次性连接码</h4>
      <div class="code-display">{{ connectionCode }}</div>
      <p class="hint">外部 Agent 使用此连接码自动换取 Token</p>
    </div>

    <template #footer>
      <div class="dialog-footer">
        <el-button @click="onClose">关闭</el-button>
        <el-button type="warning" @click="revokeToken" :loading="revoking">撤销当前 Token</el-button>
        <el-button @click="generateCode" :loading="generatingCode">生成连接码</el-button>
        <el-button type="primary" @click="generate" :loading="loading">生成并复制 Prompt</el-button>
      </div>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { api } from '../../api/workbench'

const props = defineProps<{
  modelValue: boolean
  workflowId: number
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
  (e: 'refresh'): void
}>()

const visible = computed({
  get: () => props.modelValue,
  set: (v) => emit('update:modelValue', v),
})

const form = ref({
  agent_type: 'generic',
  mode: 'telemetry',
  permission_template: 'telemetry_executor',
  expires_in_seconds: 86400,
})

const loading = ref(false)
const revoking = ref(false)
const generatingCode = ref(false)
const result = ref<any>(null)
const connectionCode = ref('')
const resultTab = ref('prompt')

const agentTypeMap: Record<string, { name: string; source: string; executor: string }> = {
  generic: { name: 'External Agent', source: 'api', executor: 'external_agent' },
  codex: { name: 'Codex', source: 'codex', executor: 'external_codex' },
  gemini: { name: 'Gemini', source: 'gemini', executor: 'external_gemini' },
  mimo: { name: 'MiMo', source: 'mimo', executor: 'external_mimo' },
  cursor: { name: 'Cursor', source: 'cursor', executor: 'external_cursor' },
  claude_code: { name: 'Claude Code', source: 'claude_code', executor: 'external_claude_code' },
  antigravity: { name: 'Antigravity', source: 'antigravity', executor: 'external_antigravity' },
  custom: { name: 'Custom Agent', source: 'custom', executor: 'external_agent' },
}

const formattedJSON = computed(() => {
  if (!result.value?.connection_json) return ''
  return JSON.stringify(result.value.connection_json, null, 2)
})

async function generate() {
  loading.value = true
  try {
    const agentInfo = agentTypeMap[form.value.agent_type] || agentTypeMap.generic
    const resp = await api.generateConnectPrompt(props.workflowId, {
      agent_type: form.value.agent_type,
      agent_name: agentInfo.name,
      agent_source: agentInfo.source,
      executor_type: agentInfo.executor,
      mode: form.value.mode,
      permission_template: form.value.permission_template,
      expires_in_seconds: form.value.expires_in_seconds,
    })
    result.value = resp
    resultTab.value = 'prompt'
    await navigator.clipboard.writeText(resp.agent_prompt)
    ElMessage.success('Prompt 已复制到剪贴板')
  } catch (e: any) {
    ElMessage.error(e.response?.data?.message || '生成失败')
  } finally {
    loading.value = false
  }
}

async function generateCode() {
  generatingCode.value = true
  try {
    const agentInfo = agentTypeMap[form.value.agent_type] || agentTypeMap.generic
    const resp = await api.createConnectionCode(props.workflowId, {
      agent_name: agentInfo.name,
      agent_source: agentInfo.source,
      executor_type: agentInfo.executor,
      mode: form.value.mode,
      permission_template: form.value.permission_template,
      expires_in_seconds: 300,
    })
    connectionCode.value = resp.connection_code
    ElMessage.success('连接码已生成')
  } catch (e: any) {
    ElMessage.error(e.response?.data?.message || '生成失败')
  } finally {
    generatingCode.value = false
  }
}

async function revokeToken() {
  try {
    await ElMessageBox.confirm('确定撤销当前 Token？撤销后外部 Agent 将无法访问此 Workflow。', '确认撤销', { type: 'warning' })
    revoking.value = true
    await api.revokeExternalControl(props.workflowId)
    result.value = null
    connectionCode.value = ''
    ElMessage.success('Token 已撤销')
    emit('refresh')
  } catch (e: any) {
    if (e !== 'cancel') {
      ElMessage.error(e.response?.data?.message || '撤销失败')
    }
  } finally {
    revoking.value = false
  }
}

async function copyPrompt() {
  if (!result.value?.agent_prompt) return
  await navigator.clipboard.writeText(result.value.agent_prompt)
  ElMessage.success('Prompt 已复制')
}

async function copyJSON() {
  if (!result.value?.connection_json) return
  await navigator.clipboard.writeText(JSON.stringify(result.value.connection_json, null, 2))
  ElMessage.success('JSON 已复制')
}

async function copyToken() {
  if (!result.value?.external_token_once) return
  await navigator.clipboard.writeText(result.value.external_token_once)
  ElMessage.success('Token 已复制')
}

function onClose() {
  visible.value = false
}
</script>

<style scoped>
.result-section {
  margin-top: 16px;
}
.prompt-box {
  max-height: 300px;
  overflow: auto;
  background: #0f172a;
  border-radius: 6px;
  padding: 12px;
}
.prompt-box pre {
  margin: 0;
  color: #e2e8f0;
  font-size: 12px;
  white-space: pre-wrap;
  word-break: break-all;
}
.code-section {
  text-align: center;
}
.code-display {
  font-size: 32px;
  font-weight: 800;
  letter-spacing: 6px;
  color: #2563eb;
  padding: 16px;
  background: #eff6ff;
  border-radius: 8px;
  display: inline-block;
}
.hint {
  color: #64748b;
  font-size: 13px;
  margin-top: 8px;
}
.dialog-footer {
  display: flex;
  gap: 8px;
  justify-content: flex-end;
}
</style>
