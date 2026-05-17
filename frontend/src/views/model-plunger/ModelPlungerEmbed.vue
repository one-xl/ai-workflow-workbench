<template>
  <div class="mp-page">
    <div class="mp-head">
      <div>
        <h1>模型马桶塞</h1>
        <p>模型接入、连通测试、错误诊断和配置生成已嵌入当前项目。</p>
      </div>
      <div class="mp-actions">
        <el-tag :type="healthOk ? 'success' : 'danger'" effect="light">
          {{ healthOk ? '网关在线' : '网关未连接' }}
        </el-tag>
        <el-button :loading="loadingHealth" @click="refreshAll">刷新</el-button>
      </div>
    </div>

    <el-alert
      v-if="healthError"
      class="mp-alert"
      type="warning"
      show-icon
      :closable="false"
      title="模型马桶塞后端暂不可用"
      :description="healthError"
    />

    <el-tabs v-model="activeTab" class="mp-tabs">
      <el-tab-pane label="连通测试" name="connectivity">
        <div class="mp-grid test-layout">
          <section class="panel test-card">
            <div class="section-title">一键连通测试</div>
            <el-form label-width="110px" class="form-surface">
              <el-form-item label="测试功能">
                <el-select v-model="testFunction" @change="clearTestResult">
                  <el-option label="网关健康检查" value="health" />
                  <el-option label="Provider 模型连通" value="provider" />
                  <el-option label="按能力选择模型" value="select_model" />
                </el-select>
              </el-form-item>

              <el-form-item v-if="testFunction !== 'health'" label="模型平台">
                <el-select
                  v-model="selectedProviderId"
                  filterable
                  placeholder="请选择模型平台"
                  @change="onSelectedProviderChange"
                >
                  <el-option
                    v-for="provider in providers"
                    :key="providerId(provider)"
                    :label="provider.name || providerId(provider)"
                    :value="providerId(provider)"
                  />
                </el-select>
              </el-form-item>

              <el-form-item v-if="testFunction === 'provider'" label="测试模型">
                <el-select v-model="selectedModelItemId" clearable filterable placeholder="默认使用平台首个模型">
                  <el-option
                    v-for="model in models"
                    :key="modelId(model)"
                    :label="model.name || model.model || modelId(model)"
                    :value="modelId(model)"
                  />
                </el-select>
              </el-form-item>

              <el-form-item v-if="testFunction === 'select_model'" label="所需能力">
                <el-select v-model="selectCapabilities" multiple clearable placeholder="选择能力标签">
                  <el-option label="reasoning" value="reasoning" />
                  <el-option label="code" value="code" />
                  <el-option label="json" value="json" />
                  <el-option label="vision" value="vision" />
                  <el-option label="tools" value="tools" />
                  <el-option label="instruct" value="instruct" />
                </el-select>
              </el-form-item>

              <el-form-item v-if="testFunction === 'select_model'" label="隐私模式">
                <el-switch v-model="selectPrivacyMode" />
              </el-form-item>

              <el-form-item>
                <el-button type="primary" :loading="testingProvider" @click="runConnectivityTest">
                  一键测试
                </el-button>
              </el-form-item>
            </el-form>

            <div class="test-hint">
              <el-icon><Connection /></el-icon>
              <span>{{ testHint }}</span>
            </div>
          </section>
        </div>
      </el-tab-pane>

      <el-tab-pane label="网关概览" name="overview">
        <div class="mp-grid two">
          <section class="panel">
            <div class="section-title">连接状态</div>
            <el-descriptions :column="1" border>
              <el-descriptions-item label="前端嵌入方式">Vue 原生页面</el-descriptions-item>
              <el-descriptions-item label="后端代理">/api/model-plunger/*</el-descriptions-item>
              <el-descriptions-item label="本地项目">C:\Users\a1028\Desktop\vibecoding\model-plunger</el-descriptions-item>
              <el-descriptions-item label="状态">{{ healthOk ? '可访问' : '不可访问' }}</el-descriptions-item>
            </el-descriptions>
          </section>

          <section class="panel">
            <div class="section-title">数据概览</div>
            <div class="metric-row">
              <div class="metric">
                <strong>{{ providers.length }}</strong>
                <span>Provider</span>
              </div>
              <div class="metric">
                <strong>{{ models.length }}</strong>
                <span>当前模型</span>
              </div>
              <div class="metric">
                <strong>{{ logItems.length }}</strong>
                <span>调用日志</span>
              </div>
            </div>
          </section>
        </div>
      </el-tab-pane>

      <el-tab-pane label="平台与模型" name="providers">
        <div class="mp-grid provider-layout">
          <section class="panel">
            <div class="section-title">模型平台</div>
            <el-table :data="providers" height="520" empty-text="暂无模型平台">
              <el-table-column label="名称" min-width="180">
                <template #default="{ row }">
                  <div class="provider-name">{{ row.name || row.slug || row.id }}</div>
                  <div class="muted small">{{ row.baseUrl || row.docsUrl || '未配置 Base URL' }}</div>
                </template>
              </el-table-column>
              <el-table-column label="模型数" width="90">
                <template #default="{ row }">{{ row.modelCount ?? row.model_count ?? '-' }}</template>
              </el-table-column>
              <el-table-column label="状态" width="110">
                <template #default="{ row }">
                  <el-tag size="small" :type="row.last_test_status === 'success' ? 'success' : 'info'">
                    {{ row.last_test_status || 'unknown' }}
                  </el-tag>
                </template>
              </el-table-column>
              <el-table-column width="96">
                <template #default="{ row }">
                  <el-button size="small" @click="selectProvider(providerId(row))">查看</el-button>
                </template>
              </el-table-column>
            </el-table>
          </section>

          <section class="panel">
            <div class="section-title">模型列表</div>
            <el-empty v-if="!selectedProviderId" description="请选择左侧模型平台" />
            <template v-else>
              <div class="toolbar-line">
                <span class="muted">Provider ID: {{ selectedProviderId }}</span>
                <el-button size="small" :loading="loadingModels" @click="loadModels">刷新模型</el-button>
              </div>
              <el-table :data="models" height="440" empty-text="暂无模型">
                <el-table-column label="模型" min-width="180">
                  <template #default="{ row }">
                    <div class="provider-name">{{ row.name || row.model || row.id }}</div>
                    <div class="muted small">{{ row.type || 'chat' }}</div>
                  </template>
                </el-table-column>
                <el-table-column label="能力" min-width="180">
                  <template #default="{ row }">
                    <el-tag v-for="tag in row.capability_tags || []" :key="tag" size="small" class="tag-gap">
                      {{ tag }}
                    </el-tag>
                  </template>
                </el-table-column>
                <el-table-column label="可用" width="90">
                  <template #default="{ row }">
                    <el-tag size="small" :type="row.is_available === false ? 'danger' : 'success'">
                      {{ row.is_available === false ? '否' : '是' }}
                    </el-tag>
                  </template>
                </el-table-column>
              </el-table>
            </template>
          </section>
        </div>
      </el-tab-pane>

      <el-tab-pane label="聊天测试" name="chat">
        <section class="panel">
          <div class="section-title">网关聊天调用</div>
          <el-form label-width="130px" class="form-surface">
            <el-form-item label="Provider">
              <el-select v-model="chatProviderId" placeholder="请选择模型平台" @change="onChatProviderChange">
                <el-option
                  v-for="provider in providers"
                  :key="providerId(provider)"
                  :label="provider.name || providerId(provider)"
                  :value="providerId(provider)"
                />
              </el-select>
            </el-form-item>
            <el-form-item label="Model">
              <el-select v-model="chatModelItemId" clearable placeholder="可选，默认使用平台首个模型">
                <el-option
                  v-for="model in chatModels"
                  :key="modelId(model)"
                  :label="model.name || model.model || modelId(model)"
                  :value="modelId(model)"
                />
              </el-select>
            </el-form-item>
            <el-form-item label="提示词">
              <el-input v-model="chatPrompt" type="textarea" :rows="5" placeholder="输入一条测试消息" />
            </el-form-item>
            <el-form-item label="JSON 模式">
              <el-switch v-model="chatJsonMode" />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" :loading="chatting" @click="sendChat">发送测试</el-button>
            </el-form-item>
          </el-form>
        </section>
      </el-tab-pane>

      <el-tab-pane label="配置生成" name="config">
        <section class="panel">
          <div class="section-title">生成客户端配置</div>
          <el-form label-width="130px" class="form-surface">
            <el-form-item label="Provider">
              <el-select v-model="configProviderId" placeholder="请选择模型平台">
                <el-option
                  v-for="provider in providers"
                  :key="providerId(provider)"
                  :label="provider.name || providerId(provider)"
                  :value="providerId(provider)"
                />
              </el-select>
            </el-form-item>
            <el-form-item label="目标工具">
              <el-select v-model="configTargetTool">
                <el-option label="Cursor" value="cursor" />
                <el-option label="Trae" value="trae" />
                <el-option label="Cline" value="cline" />
                <el-option label="Continue" value="continue" />
                <el-option label="Kilo Code" value="kiloCode" />
                <el-option label="Codex CLI" value="codexCli" />
                <el-option label="Chatbox" value="chatbox" />
                <el-option label="Cherry Studio" value="cherryStudio" />
              </el-select>
            </el-form-item>
            <el-form-item>
              <el-button type="primary" :loading="generatingConfig" @click="generateConfig">生成配置</el-button>
            </el-form-item>
          </el-form>
        </section>
      </el-tab-pane>

      <el-tab-pane label="调用日志" name="logs">
        <section class="panel">
          <div class="toolbar-line">
            <div class="section-title">模型调用日志</div>
            <el-button size="small" :loading="loadingLogs" @click="loadLogs">刷新日志</el-button>
          </div>
          <el-table :data="logItems" height="520" empty-text="暂无调用日志">
            <el-table-column prop="createdAt" label="时间" min-width="180" />
            <el-table-column prop="model" label="模型" min-width="150" />
            <el-table-column prop="caller" label="调用方" min-width="120" />
            <el-table-column prop="status" label="状态" width="100">
              <template #default="{ row }">
                <el-tag size="small" :type="row.status === 'success' ? 'success' : 'danger'">
                  {{ row.status || '-' }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column prop="latencyMs" label="耗时(ms)" width="110" />
            <el-table-column prop="diagnosis" label="诊断" min-width="220" show-overflow-tooltip />
          </el-table>
        </section>
      </el-tab-pane>
    </el-tabs>
  </div>
</template>

<script setup lang="ts">
import { Connection } from '@element-plus/icons-vue'
import { computed, onMounted, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { api } from '../../api/workbench'

const activeTab = ref('connectivity')
const healthOk = ref(false)
const healthError = ref('')
const loadingHealth = ref(false)

const providers = ref<any[]>([])
const models = ref<any[]>([])
const chatModels = ref<any[]>([])
const selectedProviderId = ref('')
const selectedModelItemId = ref('')
const loadingModels = ref(false)
const testingProvider = ref(false)
const testFunction = ref<'health' | 'provider' | 'select_model'>('provider')
const testResult = ref<any>(null)

const selectCapabilities = ref<string[]>(['reasoning'])
const selectPrivacyMode = ref(false)

const chatProviderId = ref('')
const chatModelItemId = ref('')
const chatPrompt = ref('用一句话确认模型马桶塞网关已接入。')
const chatJsonMode = ref(false)
const chatting = ref(false)
const chatResult = ref<any>(null)

const configProviderId = ref('')
const configTargetTool = ref('cursor')
const generatingConfig = ref(false)
const configResult = ref<any>(null)

const loadingLogs = ref(false)
const logsResult = ref<any>(null)
const logItems = computed(() => {
  const value = logsResult.value
  if (Array.isArray(value)) return value
  if (Array.isArray(value?.logs)) return value.logs
  if (Array.isArray(value?.items)) return value.items
  return []
})

const testHint = computed(() => {
  if (testFunction.value === 'health') return '只检查模型马桶塞后端是否在线，不调用真实模型。'
  if (testFunction.value === 'select_model') return '按能力标签检查网关是否能自动挑选合适模型，不发起真实聊天。'
  return '使用所选 Provider 和模型发起最小连通测试，可能触达真实上游模型。'
})

const testResultTitle = computed(() => {
  if (testFunction.value === 'health') return '网关健康检查'
  if (testFunction.value === 'select_model') return '模型选择结果'
  return 'Provider 连通测试'
})

const testSuccess = computed(() => {
  const result = testResult.value
  if (!result) return false
  if (result.status) return result.status === 'success'
  if (typeof result.ok === 'boolean') return result.ok
  if (result.provider_id || result.providerId) return true
  return healthOk.value && testFunction.value === 'health'
})

function providerId(row: any) {
  return String(row?.id ?? row?.provider_id ?? '')
}

function modelId(row: any) {
  return String(row?.id ?? row?.model_item_id ?? row?.name ?? row?.model ?? '')
}

function pretty(value: any) {
  return JSON.stringify(value, null, 2)
}

function escapeHtml(value: string) {
  return value
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#39;')
}

async function showResultDialog(title: string, value: any, type: 'success' | 'warning' | 'error' = 'success') {
  const text = typeof value === 'string' ? value : pretty(value)
  await ElMessageBox.alert(`<pre class="mp-result-dialog">${escapeHtml(text)}</pre>`, title, {
    type,
    dangerouslyUseHTMLString: true,
    confirmButtonText: '知道了',
  })
}

function errorText(err: any) {
  return err?.response?.data?.message || err?.message || '请求失败'
}

function clearTestResult() {
  testResult.value = null
}

async function loadHealth() {
  loadingHealth.value = true
  healthError.value = ''
  try {
    await api.mpHealth()
    healthOk.value = true
  } catch (err: any) {
    healthOk.value = false
    healthError.value = `${errorText(err)}。请确认本地模型马桶塞后端已从 C:\\Users\\a1028\\Desktop\\vibecoding\\model-plunger 启动，并且主项目后端配置了 MODEL_PLUNGER_MODE=remote、MODEL_PLUNGER_BASE_URL=http://127.0.0.1:8090。`
  } finally {
    loadingHealth.value = false
  }
}

async function loadProviders() {
  try {
    providers.value = await api.mpProviders()
    if (!selectedProviderId.value && providers.value.length > 0) {
      selectedProviderId.value = providerId(providers.value[0])
      chatProviderId.value = selectedProviderId.value
      configProviderId.value = selectedProviderId.value
      await loadModels()
      chatModels.value = [...models.value]
    }
  } catch (err: any) {
    ElMessage.error(errorText(err))
  }
}

async function loadModels() {
  if (!selectedProviderId.value) return
  loadingModels.value = true
  try {
    models.value = await api.mpModels(selectedProviderId.value)
    if (!selectedModelItemId.value && models.value.length > 0) {
      selectedModelItemId.value = modelId(models.value[0])
    }
  } catch (err: any) {
    ElMessage.error(errorText(err))
  } finally {
    loadingModels.value = false
  }
}

async function onSelectedProviderChange() {
  selectedModelItemId.value = ''
  clearTestResult()
  await loadModels()
}

async function selectProvider(id: string) {
  selectedProviderId.value = id
  await onSelectedProviderChange()
}

async function runConnectivityTest() {
  testingProvider.value = true
  try {
    if (testFunction.value === 'health') {
      await api.mpHealth()
      healthOk.value = true
      testResult.value = { ok: true, message: '模型马桶塞网关在线' }
      await showResultDialog('网关健康检查', testResult.value, 'success')
      return
    }

    if (!selectedProviderId.value) {
      ElMessage.warning('请先选择模型平台')
      return
    }

    if (testFunction.value === 'select_model') {
      testResult.value = await api.mpSelectModel({
        required_capabilities: selectCapabilities.value,
        preferred_provider_id: selectedProviderId.value,
        privacy_mode: selectPrivacyMode.value,
        caller: 'ai-workflow-workbench-connectivity-test'
      })
      await showResultDialog('模型选择结果', testResult.value, testSuccess.value ? 'success' : 'warning')
      return
    }

    testResult.value = await api.mpTest(selectedProviderId.value, {
      model_item_id: selectedModelItemId.value || undefined,
      test_type: 'chat_completion'
    })
    await showResultDialog('Provider 连通测试结果', testResult.value, testSuccess.value ? 'success' : 'warning')
    await loadLogs()
  } catch (err: any) {
    testResult.value = err?.response?.data?.data || { ok: false, message: errorText(err) }
    await showResultDialog('连通测试失败', testResult.value, 'error')
  } finally {
    testingProvider.value = false
  }
}

async function onChatProviderChange() {
  chatModelItemId.value = ''
  if (!chatProviderId.value) {
    chatModels.value = []
    return
  }
  try {
    chatModels.value = await api.mpModels(chatProviderId.value)
  } catch (err: any) {
    ElMessage.error(errorText(err))
  }
}

async function sendChat() {
  if (!chatProviderId.value) {
    ElMessage.warning('请选择模型平台')
    return
  }
  if (!chatPrompt.value.trim()) {
    ElMessage.warning('请输入测试消息')
    return
  }
  chatting.value = true
  try {
    chatResult.value = await api.mpChat({
      provider_id: chatProviderId.value,
      model_item_id: chatModelItemId.value || undefined,
      messages: [{ role: 'user', content: chatPrompt.value }],
      options: {
        temperature: 0.2,
        max_tokens: 128,
        json_mode: chatJsonMode.value,
        timeout_seconds: 60
      },
      metadata: {
        caller: 'ai-workflow-workbench-embedded-page'
      }
    })
    await loadLogs()
    await showResultDialog('聊天测试结果', chatResult.value, 'success')
  } catch (err: any) {
    if (err?.response?.data?.data) {
      chatResult.value = err.response.data.data
    }
    await showResultDialog('聊天测试失败', chatResult.value || errorText(err), 'error')
  } finally {
    chatting.value = false
  }
}

async function generateConfig() {
  if (!configProviderId.value) {
    ElMessage.warning('请选择模型平台')
    return
  }
  generatingConfig.value = true
  try {
    configResult.value = await api.mpGenerateConfig({
      provider_id: configProviderId.value,
      target_tool: configTargetTool.value,
      include_real_api_key: false
    })
    await showResultDialog('配置生成结果', configResult.value?.config || configResult.value, 'success')
  } catch (err: any) {
    await showResultDialog('配置生成失败', errorText(err), 'error')
  } finally {
    generatingConfig.value = false
  }
}

async function loadLogs() {
  loadingLogs.value = true
  try {
    logsResult.value = await api.mpLogs({ page: 1, page_size: 20 })
  } catch (err: any) {
    ElMessage.error(errorText(err))
  } finally {
    loadingLogs.value = false
  }
}

async function refreshAll() {
  await loadHealth()
  await loadProviders()
  await loadLogs()
}

onMounted(refreshAll)
</script>

<style scoped>
.mp-page {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.mp-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
}

.mp-head h1 {
  margin: 0;
  font-size: 24px;
}

.mp-head p {
  margin: 8px 0 0;
  color: #64748b;
}

.mp-actions,
.toolbar-line {
  display: flex;
  align-items: center;
  gap: 10px;
}

.mp-alert {
  max-width: 980px;
}

.mp-tabs {
  background: #fff;
  border: 1px solid #e5e7eb;
  border-radius: 8px;
  padding: 12px 16px 18px;
}

.mp-grid {
  display: grid;
  gap: 16px;
}

.mp-grid.two {
  grid-template-columns: repeat(2, minmax(0, 1fr));
}

.test-layout {
  grid-template-columns: minmax(360px, 720px);
}

.provider-layout {
  grid-template-columns: minmax(360px, 0.9fr) minmax(420px, 1.1fr);
}

.panel {
  border: 1px solid #e5e7eb;
  border-radius: 8px;
  background: #fff;
  padding: 16px;
}

.test-card {
  min-height: 420px;
}

.section-title {
  margin-bottom: 12px;
  font-weight: 700;
  color: #111827;
}

.metric-row {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 12px;
}

.metric {
  min-height: 96px;
  border: 1px solid #e5e7eb;
  border-radius: 8px;
  background: #f8fafc;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
}

.metric strong {
  font-size: 28px;
  color: #0f766e;
}

.metric span,
.muted {
  color: #64748b;
}

.small {
  margin-top: 3px;
  font-size: 12px;
}

.provider-name {
  font-weight: 650;
  color: #111827;
}

.tag-gap {
  margin: 2px 4px 2px 0;
}

.form-surface {
  max-width: 760px;
}

.form-surface .el-select {
  width: 100%;
}

.test-hint {
  display: flex;
  align-items: flex-start;
  gap: 8px;
  margin-top: 14px;
  padding: 12px;
  border-radius: 8px;
  background: #f8fafc;
  color: #475569;
  line-height: 1.55;
}

.result-summary {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 12px;
}

:global(.mp-result-dialog) {
  max-height: 56vh;
  overflow: auto;
  margin: 0;
  padding: 12px;
  border-radius: 6px;
  background: #0f172a;
  color: #e2e8f0;
  font-family: 'Cascadia Code', 'Fira Code', monospace;
  font-size: 12px;
  line-height: 1.5;
  white-space: pre-wrap;
  word-break: break-word;
}

pre {
  margin-top: 14px;
  max-height: 420px;
}

@media (max-width: 1080px) {
  .mp-grid.two,
  .test-layout,
  .provider-layout {
    grid-template-columns: 1fr;
  }
}
</style>
