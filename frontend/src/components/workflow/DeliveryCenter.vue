<template>
  <div class="delivery-center">
    <div class="dc-header">
      <div class="dc-status">
        <el-tag v-if="deliveryStatus === 'packaged'" type="success" size="small">已打包</el-tag>
        <el-tag v-else-if="deliveryStatus === 'not_started'" type="info" size="small">未开始</el-tag>
        <el-tag v-else size="small">{{ deliveryStatus }}</el-tag>
        <span v-if="deliveryType" class="dc-type-label">{{ deliveryType }}</span>
        <span class="dc-count">共 {{ total }} 项</span>
      </div>
      <el-button size="small" :icon="Refresh" circle @click="$emit('refresh')" />
    </div>

    <div class="dc-filters">
      <el-radio-group v-model="filter" size="small">
        <el-radio-button value="all">全部</el-radio-button>
        <el-radio-button value="code">代码</el-radio-button>
        <el-radio-button value="doc">文档</el-radio-button>
        <el-radio-button value="image">图片</el-radio-button>
        <el-radio-button value="video">视频</el-radio-button>
        <el-radio-button value="prompt">Prompt</el-radio-button>
        <el-radio-button value="test">测试</el-radio-button>
        <el-radio-button value="external">外部来源</el-radio-button>
      </el-radio-group>
    </div>

    <div v-if="filtered.length" class="dc-list">
      <div v-for="a in filtered" :key="a.id" class="dc-card">
        <div class="dc-card-header">
          <div class="dc-card-title">
            <el-tag :type="typeTagColor(a.artifact_type)" size="small" disable-transitions>{{ typeLabel(a.artifact_type) }}</el-tag>
            <span class="dc-name">{{ a.name }}</span>
          </div>
          <div class="dc-card-actions">
            <el-button size="small" text @click="preview(a)">预览</el-button>
            <el-button size="small" text @click="copyContent(a)">复制</el-button>
            <el-button size="small" text @click="download(a)">下载</el-button>
            <el-button size="small" text @click="loadArtifactVersions(a)">历史</el-button>
          </div>
        </div>

        <div v-if="a.source === 'external'" class="dc-external-badge">
          <el-tag type="warning" size="small" disable-transitions>外部生成</el-tag>
          <span v-if="a.generated_by">{{ a.generated_by }}</span>
          <span v-if="a.executor_type" class="dc-muted">/ {{ a.executor_type }}</span>
          <span v-if="a.external_trace_id" class="dc-muted">trace: {{ a.external_trace_id }}</span>
        </div>

        <div class="dc-card-meta">
          <span v-if="a.node_title" class="dc-meta-item">节点: {{ a.node_title }}</span>
          <span class="dc-meta-item">{{ formatTime(a.created_at) }}</span>
          <el-tag v-if="a.validation_status && a.validation_status !== 'not_checked'" :type="a.validation_status === 'pass' ? 'success' : a.validation_status === 'warning' ? 'warning' : 'danger'" size="small" disable-transitions>{{ a.validation_status }}</el-tag>
        </div>

        <div class="dc-card-body">
          <template v-if="isCodeType(a.artifact_type)">
            <pre class="dc-code-preview"><code>{{ truncatedContent(a) }}</code></pre>
          </template>
          <template v-else-if="isDocType(a.artifact_type)">
            <div class="dc-doc-preview" v-html="renderMarkdown(a.content)"></div>
          </template>
          <template v-else-if="a.artifact_type === 'image'">
            <div v-if="a.preview_url" class="dc-image-preview">
              <img :src="a.preview_url" :alt="a.name" />
            </div>
            <div v-else class="dc-placeholder">
              <span>图片占位 — 生成后将在此显示预览</span>
            </div>
          </template>
          <template v-else-if="a.artifact_type === 'video'">
            <div v-if="a.preview_url" class="dc-video-preview">
              <video :src="a.preview_url" controls preload="none"></video>
            </div>
            <div v-else-if="a.download_url" class="dc-video-link">
              <a :href="a.download_url" target="_blank">打开视频链接</a>
            </div>
            <div v-else class="dc-placeholder">
              <span>视频占位 — 生成后将在此显示播放器或链接</span>
            </div>
          </template>
          <template v-else-if="isPromptType(a.artifact_type)">
            <div class="dc-prompt-card">
              <div class="dc-prompt-content" :class="{ collapsed: !expandedIds.has(a.id) }">{{ a.content }}</div>
              <el-button v-if="a.content.length > 300" size="small" text @click="toggleExpand(a.id)">
                {{ expandedIds.has(a.id) ? '收起' : '展开全部' }}
              </el-button>
            </div>
          </template>
          <template v-else-if="a.artifact_type === 'storyboard'">
            <div v-if="a.content_json" class="dc-storyboard">
              <div v-for="(shot, idx) in parseStoryboard(a.content_json)" :key="idx" class="dc-shot-card">
                <div class="dc-shot-header">镜头 {{ idx + 1 }}</div>
                <div class="dc-shot-body">{{ shot }}</div>
              </div>
            </div>
            <div v-else class="dc-doc-preview" v-html="renderMarkdown(a.content)"></div>
          </template>
          <template v-else-if="a.artifact_type === 'test_report' || a.artifact_type === 'test_case'">
            <div v-if="a.format === 'json'" class="dc-code-preview"><code>{{ truncatedContent(a) }}</code></div>
            <div v-else class="dc-doc-preview" v-html="renderMarkdown(a.content)"></div>
          </template>
          <template v-else>
            <div class="dc-generic-preview">{{ truncatedContent(a) }}</div>
          </template>
        </div>
      </div>
    </div>

    <el-empty v-else description="当前还没有交付物。可以运行工作流、回写外部结果或点击打包交付。" />

    <el-dialog v-model="previewVisible" :title="previewTitle" width="70%" top="5vh" destroy-on-close>
      <div class="dc-preview-dialog">
        <pre v-if="previewIsCode" class="dc-code-preview dc-code-full"><code>{{ previewContent }}</code></pre>
        <div v-else class="dc-doc-preview dc-doc-full" v-html="renderMarkdown(previewContent)"></div>
      </div>
      <template #footer>
        <el-button @click="copyText(previewContent)">复制全部</el-button>
        <el-button type="primary" @click="previewVisible = false">关闭</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { Refresh } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { api } from '../../api/workbench'
import type { Artifact } from '../../types'

const props = defineProps<{
  artifacts: Artifact[]
  deliveryType: string
  deliveryStatus: string
  total: number
}>()

defineEmits<{ refresh: [] }>()

const filter = ref('all')
const expandedIds = ref(new Set<number>())
const previewVisible = ref(false)
const previewTitle = ref('')
const previewContent = ref('')
const previewIsCode = ref(false)

const codeTypes = new Set(['code_file', 'code_patch', 'code_zip'])
const docTypes = new Set(['readme', 'api_doc', 'deployment_doc', 'database_design', 'document', 'markdown', 'json', 'pdf'])
const promptTypes = new Set(['prompt', 'negative_prompt', 'shot_prompt', 'image_prompt'])

const filtered = computed(() => {
  const f = filter.value
  if (f === 'all') return props.artifacts
  if (f === 'code') return props.artifacts.filter(a => codeTypes.has(a.artifact_type))
  if (f === 'doc') return props.artifacts.filter(a => docTypes.has(a.artifact_type))
  if (f === 'image') return props.artifacts.filter(a => a.artifact_type === 'image' || a.artifact_type === 'image_variation')
  if (f === 'video') return props.artifacts.filter(a => a.artifact_type === 'video' || a.artifact_type === 'storyboard' || a.artifact_type === 'video_script')
  if (f === 'prompt') return props.artifacts.filter(a => promptTypes.has(a.artifact_type))
  if (f === 'test') return props.artifacts.filter(a => a.artifact_type === 'test_case' || a.artifact_type === 'test_report')
  if (f === 'external') return props.artifacts.filter(a => a.source === 'external')
  return props.artifacts
})

function isCodeType(t: string) { return codeTypes.has(t) }
function isDocType(t: string) { return docTypes.has(t) }
function isPromptType(t: string) { return promptTypes.has(t) }

function typeLabel(t: string): string {
  const map: Record<string, string> = {
    code_file: '代码文件', code_patch: '代码补丁', code_zip: '代码包',
    readme: 'README', api_doc: 'API 文档', deployment_doc: '部署文档',
    database_design: '数据库设计', document: '文档', markdown: 'Markdown',
    json: 'JSON', pdf: 'PDF',
    image: '图片', image_variation: '图片变体', image_params: '图片参数',
    video: '视频', storyboard: '分镜', video_script: '视频脚本',
    voiceover: '配音', video_params: '视频参数',
    prompt: 'Prompt', negative_prompt: '反向 Prompt', shot_prompt: '镜头 Prompt', image_prompt: '图片 Prompt',
    test_case: '测试用例', test_report: '测试报告',
  }
  return map[t] || t
}

function typeTagColor(t: string): 'primary' | 'success' | 'warning' | 'info' | 'danger' {
  if (codeTypes.has(t)) return 'primary'
  if (docTypes.has(t)) return 'success'
  if (t === 'image' || t === 'image_variation') return 'warning'
  if (t === 'video' || t === 'storyboard') return 'danger'
  if (promptTypes.has(t)) return 'info'
  if (t === 'test_case' || t === 'test_report') return 'warning'
  return 'info'
}

function truncatedContent(a: Artifact, max = 500): string {
  if (!a.content) return ''
  return a.content.length > max ? a.content.slice(0, max) + '…' : a.content
}

function renderMarkdown(text: string): string {
  if (!text) return ''
  return text
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/^### (.+)$/gm, '<h4>$1</h4>')
    .replace(/^## (.+)$/gm, '<h3>$1</h3>')
    .replace(/^# (.+)$/gm, '<h2>$1</h2>')
    .replace(/\*\*(.+?)\*\*/g, '<strong>$1</strong>')
    .replace(/\*(.+?)\*/g, '<em>$1</em>')
    .replace(/`([^`]+)`/g, '<code>$1</code>')
    .replace(/\n/g, '<br>')
}

function parseStoryboard(json: string): string[] {
  try {
    const parsed = JSON.parse(json)
    if (Array.isArray(parsed)) return parsed.map(s => typeof s === 'string' ? s : JSON.stringify(s))
    return [json]
  } catch { return [json] }
}

function toggleExpand(id: number) {
  const s = new Set(expandedIds.value)
  if (s.has(id)) s.delete(id); else s.add(id)
  expandedIds.value = s
}

function preview(a: Artifact) {
  previewTitle.value = `${typeLabel(a.artifact_type)} — ${a.name}`
  previewContent.value = a.content || ''
  previewIsCode.value = isCodeType(a.artifact_type) || a.format === 'json'
  previewVisible.value = true
}

function copyContent(a: Artifact) { copyText(a.content) }

function copyText(text: string) {
  navigator.clipboard.writeText(text).then(
    () => ElMessage.success('已复制到剪贴板'),
    () => ElMessage.error('复制失败')
  )
}

function download(a: Artifact) {
  const extMap: Record<string, string> = { markdown: 'md', json: 'json', python: 'py', javascript: 'js', go: 'go', diff: 'patch' }
  const ext = extMap[a.format] || 'txt'
  const blob = new Blob([a.content || ''], { type: 'text/plain;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const el = document.createElement('a')
  el.href = url
  el.download = `${a.name}.${ext}`
  el.click()
  URL.revokeObjectURL(url)
}

async function loadArtifactVersions(a: Artifact) {
  try {
    const versions = await api.listArtifactVersions(a.id)
    if (!versions || versions.length === 0) {
      ElMessage.info('暂无历史版本')
      return
    }
    const versionList = (versions as any[]).map(v => `v${v.version} — ${new Date(v.created_at).toLocaleString()} — ${v.generated_by || 'unknown'}`).join('\n')
    await ElMessageBox.alert(versionList, `历史版本 (${a.name})`, { type: 'info', confirmButtonText: '关闭', dangerouslyUseHTMLString: false })
  } catch {
    ElMessage.error('获取历史版本失败')
  }
}

function formatTime(t: string): string {
  if (!t) return ''
  try { return new Date(t).toLocaleString('zh-CN', { month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit' }) }
  catch { return t }
}
</script>

<style scoped>
.delivery-center {
  display: flex;
  flex-direction: column;
  gap: 10px;
  height: 100%;
  overflow-y: auto;
}
.dc-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-shrink: 0;
}
.dc-status {
  display: flex;
  align-items: center;
  gap: 8px;
}
.dc-type-label {
  color: #64748b;
  font-size: 13px;
}
.dc-count {
  color: #94a3b8;
  font-size: 12px;
}
.dc-filters {
  flex-shrink: 0;
  overflow-x: auto;
}
.dc-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
}
.dc-card {
  border: 1px solid #e5e7eb;
  border-radius: 8px;
  padding: 12px;
  background: #fff;
}
.dc-card-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 6px;
}
.dc-card-title {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}
.dc-name {
  font-weight: 600;
  font-size: 14px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.dc-card-actions {
  flex-shrink: 0;
}
.dc-external-badge {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  color: #b45309;
  margin-bottom: 6px;
}
.dc-muted {
  color: #94a3b8;
}
.dc-card-meta {
  display: flex;
  align-items: center;
  gap: 10px;
  font-size: 12px;
  color: #94a3b8;
  margin-bottom: 8px;
}
.dc-meta-item {
  white-space: nowrap;
}
.dc-card-body {
  max-height: 320px;
  overflow-y: auto;
}
.dc-code-preview {
  background: #1e293b;
  color: #e2e8f0;
  border-radius: 6px;
  padding: 10px;
  font-size: 12px;
  line-height: 1.5;
  overflow-x: auto;
  white-space: pre-wrap;
  word-break: break-all;
}
.dc-code-full {
  max-height: 60vh;
}
.dc-doc-preview {
  font-size: 13px;
  line-height: 1.6;
  color: #334155;
}
.dc-doc-full {
  max-height: 60vh;
  overflow-y: auto;
}
.dc-doc-preview :deep(h2),
.dc-doc-preview :deep(h3),
.dc-doc-preview :deep(h4) {
  margin: 12px 0 6px;
}
.dc-doc-preview :deep(code) {
  background: #f1f5f9;
  padding: 1px 4px;
  border-radius: 3px;
  font-size: 12px;
}
.dc-image-preview img {
  max-width: 100%;
  max-height: 240px;
  border-radius: 6px;
  object-fit: contain;
}
.dc-video-preview video {
  max-width: 100%;
  max-height: 240px;
  border-radius: 6px;
}
.dc-video-link a {
  color: #3b82f6;
  text-decoration: underline;
}
.dc-placeholder {
  background: #f8fafc;
  border: 1px dashed #cbd5e1;
  border-radius: 6px;
  padding: 24px;
  text-align: center;
  color: #94a3b8;
  font-size: 13px;
}
.dc-prompt-card {
  background: #f8fafc;
  border-radius: 6px;
  padding: 10px;
}
.dc-prompt-content {
  font-size: 13px;
  line-height: 1.6;
  color: #334155;
  white-space: pre-wrap;
  word-break: break-all;
}
.dc-prompt-content.collapsed {
  max-height: 120px;
  overflow: hidden;
  mask-image: linear-gradient(to bottom, black 60%, transparent 100%);
  -webkit-mask-image: linear-gradient(to bottom, black 60%, transparent 100%);
}
.dc-storyboard {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.dc-shot-card {
  border: 1px solid #e5e7eb;
  border-radius: 6px;
  padding: 8px;
}
.dc-shot-header {
  font-weight: 600;
  font-size: 12px;
  color: #6366f1;
  margin-bottom: 4px;
}
.dc-shot-body {
  font-size: 13px;
  color: #334155;
  white-space: pre-wrap;
}
.dc-generic-preview {
  font-size: 13px;
  color: #475569;
  white-space: pre-wrap;
  word-break: break-all;
}
.dc-preview-dialog {
  max-height: 70vh;
  overflow-y: auto;
}
</style>
