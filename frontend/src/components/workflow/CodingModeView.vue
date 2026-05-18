<template>
  <main class="coding-mode">
    <section class="hero">
      <div>
        <p class="eyebrow">Coding Mode</p>
        <h1>{{ workflow.title }}</h1>
        <div class="meta-row">
          <el-tag>{{ controlModeLabel }}</el-tag>
          <el-tag type="success">{{ agentLabel }}</el-tag>
          <el-tag :type="sseConnected ? 'success' : 'info'">{{ sseConnected ? 'SSE 已连接' : 'SSE 未连接' }}</el-tag>
        </div>
      </div>
      <div class="progress-block">
        <span>{{ progress }}%</span>
        <el-progress :percentage="progress" :stroke-width="10" :show-text="false" />
        <small>{{ currentStage }}</small>
      </div>
    </section>

    <section class="main-grid">
      <div class="timeline">
        <div v-for="stage in stages" :key="stage.key" class="stage" :class="stage.status">
          <span class="dot"></span>
          <div>
            <strong>{{ stage.label }}</strong>
            <small>{{ stage.status }}</small>
          </div>
        </div>
      </div>

      <section class="current-card">
        <div class="section-title">
          <span>当前执行</span>
          <el-tag :type="statusTag(currentNode?.status)">{{ currentNode?.status || 'idle' }}</el-tag>
        </div>
        <h2>{{ currentNode?.title || '等待外部 Agent 推进' }}</h2>
        <p>{{ latestEvent?.message || currentNode?.description || '还没有新的外部事件。' }}</p>
        <div class="event-meta">
          <span>执行者：{{ currentNode?.generated_by || currentNode?.executor_type || agentLabel }}</span>
          <span v-if="latestEvent?.external_trace_id">Trace：{{ latestEvent.external_trace_id }}</span>
          <span v-if="latestEvent?.created_at">更新：{{ formatTime(latestEvent.created_at) }}</span>
        </div>
        <el-progress v-if="latestEvent?.progress" :percentage="latestEvent.progress" />
      </section>
    </section>

    <section class="delivery">
      <div class="section-title">
        <span>交付物</span>
        <el-tag>{{ openModeLabel }}</el-tag>
      </div>
      <div class="delivery-actions">
        <template v-if="canOpenFolder">
          <el-button type="primary" @click="explainOpenFolder">打开文件夹</el-button>
          <el-button @click="copyPath">复制路径</el-button>
          <el-button @click="explainPluginOpen('VS Code')">在 VS Code 打开</el-button>
          <el-button @click="explainPluginOpen('Cursor')">在 Cursor 打开</el-button>
        </template>
        <template v-if="canDownload">
          <el-button type="success" @click="$emit('refresh-delivery')">刷新下载</el-button>
          <el-button @click="$emit('export', 'markdown')">下载 Markdown</el-button>
          <el-button @click="$emit('export', 'json')">下载 JSON</el-button>
        </template>
        <el-empty v-if="!canOpenFolder && !canDownload && codeArtifacts.length === 0" description="暂无交付物" />
      </div>
      <div v-if="workspacePath" class="path-box">
        <span>{{ workspacePath }}</span>
      </div>
    </section>

    <section class="file-and-quality">
      <div class="file-tree">
        <div class="section-title">
          <span>文件树预览</span>
          <el-tag type="info">{{ codeArtifacts.length }} files</el-tag>
        </div>
        <div class="file-layout" v-if="codeArtifacts.length">
          <nav>
            <button
              v-for="file in codeArtifacts"
              :key="file.artifact_id || file.id"
              :class="{ active: selectedFileKey === fileKey(file) }"
              @click="selectedFileKey = fileKey(file)"
            >
              {{ file.path || file.name }}
            </button>
          </nav>
          <article>
            <div class="preview-actions">
              <strong>{{ selectedFile?.path || selectedFile?.name }}</strong>
              <el-button size="small" @click="copyFile">复制</el-button>
            </div>
            <pre>{{ selectedFileContent }}</pre>
          </article>
        </div>
        <el-empty v-else description="外部 Agent 尚未回写代码文件" />
      </div>

      <div class="quality">
        <div class="section-title">
          <span>Quality Gate</span>
          <el-tag :type="qualityTag">{{ qualityStatus }}</el-tag>
        </div>
        <div class="score">{{ qualityScore }}</div>
        <p>{{ qualityText }}</p>
        <el-button type="primary" @click="$emit('run-quality-gate')">重新检查</el-button>
        <el-button @click="$emit('refresh')">修复后刷新</el-button>
      </div>
    </section>

    <section class="events">
      <div class="section-title">
        <span>外部 Agent 事件</span>
        <el-button size="small" @click="$emit('refresh')">刷新</el-button>
      </div>
      <div v-for="event in visibleEvents" :key="event.id" class="event-row">
        <el-tag size="small">{{ event.event_type }}</el-tag>
        <span>{{ event.message }}</span>
        <small>{{ event.external_name || event.external_source || event.executor_type || agentLabel }}</small>
        <small>{{ formatTime(event.created_at) }}</small>
      </div>
      <el-empty v-if="visibleEvents.length === 0" description="暂无外部事件" />
    </section>

    <el-collapse class="advanced">
      <el-collapse-item title="高级详情 / 调试模式" name="debug">
        <p>Prompt、上下文、契约、原始输出和完整日志默认不在 Coding Mode 展示。需要排查时请切换到 Debug Mode。</p>
        <el-button @click="$emit('open-debug')">进入 Debug Mode</el-button>
      </el-collapse-item>
    </el-collapse>
  </main>
</template>

<script setup lang="ts">
import { computed, ref, watchEffect } from 'vue'
import { ElMessage } from 'element-plus'
import type { Artifact, ExternalEvent, Workflow, WorkflowNode } from '../../types'

const props = defineProps<{
  workflow: Workflow
  nodes: WorkflowNode[]
  externalEvents: ExternalEvent[]
  artifacts: Artifact[]
  displaySummary?: any
  artifactTree?: any
  sseConnected: boolean
}>()

defineEmits<{
  (e: 'open-debug'): void
  (e: 'refresh'): void
  (e: 'refresh-delivery'): void
  (e: 'run-quality-gate'): void
  (e: 'export', format: string): void
}>()

const selectedFileKey = ref('')

const progress = computed(() => Number(props.displaySummary?.progress ?? props.workflow.progress ?? 0))
const latestEvent = computed(() => props.displaySummary?.latest_external_event?.id ? props.displaySummary.latest_external_event : props.externalEvents[0])
const currentNode = computed(() => {
  const summaryNode = props.displaySummary?.current_node
  if (summaryNode?.id) return summaryNode
  return props.nodes.find(n => ['running', 'waiting_user', 'blocked', 'failed'].includes(n.status)) ||
    props.nodes.find(n => n.status === 'pending') ||
    props.nodes[0]
})
const controlModeLabel = computed(() => {
  const map: Record<string, string> = {
    web_internal: 'Web 内置总控',
    web_external_controlled: 'Web 外部受控',
    ide_controlled: 'IDE 外部总控',
    mcp_controlled: 'MCP 外部总控',
    api_controlled: 'API 外部总控',
    manual: '手动模式',
  }
  return map[props.workflow.control_mode || 'web_internal'] || props.workflow.control_mode || '未知模式'
})
const agentLabel = computed(() => props.workflow.external_orchestrator_name || props.workflow.external_orchestrator_source || 'External Agent')
const workspacePath = computed(() => props.displaySummary?.workspace?.path || props.workflow.local_workspace_path || props.workflow.external_workspace_path || '')
const deliveryOpenMode = computed(() => props.displaySummary?.delivery_open_mode || props.workflow.delivery_open_mode || 'none')
const canOpenFolder = computed(() => ['open_folder', 'both'].includes(deliveryOpenMode.value) && !!workspacePath.value)
const canDownload = computed(() => ['download', 'both'].includes(deliveryOpenMode.value) || props.artifacts.some(a => a.download_url))
const openModeLabel = computed(() => {
  const labels: Record<string, string> = { download: '下载交付', open_folder: '本地文件夹', both: '下载 + 本地文件夹', none: '暂无交付' }
  return labels[String(deliveryOpenMode.value)] || String(deliveryOpenMode.value)
})
const visibleEvents = computed(() => props.externalEvents.slice(0, 8))

const codeArtifacts = computed<any[]>(() => {
  const treeFiles = props.artifactTree?.files || []
  if (treeFiles.length) return treeFiles
  return props.artifacts
    .filter(a => ['code_file', 'code_patch', 'readme', 'api_doc', 'database_design', 'deployment_doc', 'test_case'].includes(a.artifact_type))
    .map(a => ({ ...a, artifact_id: a.id, path: a.name, content_preview: a.content }))
})

watchEffect(() => {
  if (!selectedFileKey.value && codeArtifacts.value.length) {
    selectedFileKey.value = fileKey(codeArtifacts.value[0])
  }
})

const selectedFile = computed(() => codeArtifacts.value.find(file => fileKey(file) === selectedFileKey.value))
const selectedFileContent = computed(() => selectedFile.value?.content_preview || selectedFile.value?.content || '暂无预览内容')

const stages = computed(() => {
  const labels = ['需求分析', '架构设计', 'API 契约', '数据库设计', '后端生成', '前端生成', '测试验证', '打包交付', 'Quality Gate']
  return labels.map((label, index) => {
    const node = props.nodes[index]
    return { key: label, label, status: normalizeStatus(node?.status, index) }
  })
})
const currentStage = computed(() => currentNode.value?.title || latestEvent.value?.message || '等待执行')
const qualityStatus = computed(() => props.displaySummary?.quality_gate?.status || 'not_checked')
const qualityTag = computed(() => qualityStatus.value === 'pass' || qualityStatus.value === 'force_passed' ? 'success' : qualityStatus.value === 'not_checked' ? 'info' : 'danger')
const qualityScore = computed(() => qualityStatus.value === 'pass' || qualityStatus.value === 'force_passed' ? '100' : qualityStatus.value === 'not_checked' ? '--' : '60')
const qualityText = computed(() => {
  const count = props.displaySummary?.quality_gate?.issue_count || 0
  if (qualityStatus.value === 'not_checked') return '尚未运行质量门禁。'
  if (count > 0) return `发现 ${count} 个阻塞或警告问题。`
  return '当前交付通过质量门禁。'
})

function normalizeStatus(status: string | undefined, index: number) {
  if (status) return status
  const progressIndex = Math.floor(progress.value / 12)
  if (index < progressIndex) return 'completed'
  if (index === progressIndex) return 'running'
  return 'pending'
}

function statusTag(status?: string) {
  if (status === 'completed') return 'success'
  if (status === 'failed' || status === 'blocked') return 'danger'
  if (status === 'running') return 'warning'
  return 'info'
}

function fileKey(file: any) {
  return String(file.artifact_id || file.id || file.path || file.name)
}

async function copyPath() {
  if (!workspacePath.value) return
  await navigator.clipboard.writeText(workspacePath.value)
  ElMessage.success('路径已复制')
}

function explainOpenFolder() {
  ElMessage.info('Web 后端不会直接打开本地目录。请复制路径，或通过已连接的 IDE 插件打开。')
}

function explainPluginOpen(name: string) {
  ElMessage.info(`${name} 打开动作需要 IDE 插件或本地桥接执行。`)
}

async function copyFile() {
  await navigator.clipboard.writeText(selectedFileContent.value)
  ElMessage.success('文件内容已复制')
}

function formatTime(value?: string) {
  if (!value) return ''
  return new Date(value).toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit', second: '2-digit' })
}
</script>

<style scoped>
.coding-mode {
  flex: 1;
  overflow: auto;
  padding: 18px;
  background: #f6f8fb;
}
.hero,
.current-card,
.delivery,
.file-tree,
.quality,
.events,
.advanced {
  background: #fff;
  border: 1px solid #e5e7eb;
  border-radius: 8px;
}
.hero {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 24px;
  padding: 20px;
}
.eyebrow {
  margin: 0 0 6px;
  color: #64748b;
  font-size: 12px;
  text-transform: uppercase;
}
h1,
h2 {
  margin: 0;
  color: #111827;
}
.meta-row,
.event-meta,
.delivery-actions,
.preview-actions {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}
.progress-block {
  width: 260px;
}
.progress-block span {
  font-size: 28px;
  font-weight: 700;
}
.main-grid,
.file-and-quality {
  display: grid;
  grid-template-columns: 320px minmax(0, 1fr);
  gap: 14px;
  margin-top: 14px;
}
.timeline {
  background: #0f172a;
  border-radius: 8px;
  padding: 14px;
  color: #e5e7eb;
}
.stage {
  display: flex;
  gap: 10px;
  padding: 10px 0;
}
.stage small {
  display: block;
  color: #94a3b8;
}
.dot {
  width: 10px;
  height: 10px;
  margin-top: 4px;
  border-radius: 50%;
  background: #64748b;
}
.stage.running .dot { background: #f59e0b; }
.stage.completed .dot { background: #22c55e; }
.stage.failed .dot,
.stage.blocked .dot { background: #ef4444; }
.current-card,
.delivery,
.file-tree,
.quality,
.events {
  padding: 16px;
}
.section-title {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 12px;
  font-weight: 700;
}
.path-box {
  margin-top: 10px;
  padding: 10px;
  border: 1px dashed #cbd5e1;
  border-radius: 6px;
  color: #334155;
  word-break: break-all;
}
.file-layout {
  display: grid;
  grid-template-columns: 260px minmax(0, 1fr);
  gap: 12px;
}
.file-layout nav {
  max-height: 360px;
  overflow: auto;
  border-right: 1px solid #e5e7eb;
}
.file-layout button {
  width: 100%;
  padding: 8px;
  border: 0;
  background: transparent;
  color: #334155;
  text-align: left;
  cursor: pointer;
}
.file-layout button.active {
  background: #eff6ff;
  color: #1d4ed8;
}
pre {
  max-height: 340px;
  overflow: auto;
  padding: 12px;
  border-radius: 6px;
  background: #0f172a;
  color: #e2e8f0;
  white-space: pre-wrap;
}
.quality .score {
  font-size: 44px;
  font-weight: 800;
  color: #2563eb;
}
.events,
.advanced {
  margin-top: 14px;
}
.event-row {
  display: grid;
  grid-template-columns: 180px minmax(0, 1fr) 160px 100px;
  gap: 10px;
  padding: 9px 0;
  border-top: 1px solid #f1f5f9;
  align-items: center;
}
@media (max-width: 980px) {
  .hero,
  .main-grid,
  .file-and-quality,
  .file-layout {
    display: block;
  }
  .progress-block {
    width: auto;
    margin-top: 14px;
  }
}
</style>
