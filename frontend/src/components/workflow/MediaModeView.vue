<template>
  <main class="media-mode">
    <section class="hero">
      <div>
        <p class="eyebrow">Media Mode</p>
        <h1>{{ workflow.title }}</h1>
        <div class="meta-row">
          <el-tag>{{ taskTypeLabel }}</el-tag>
          <el-tag type="success">{{ agentLabel }}</el-tag>
          <el-tag :type="sseConnected ? 'success' : 'info'">{{ sseConnected ? 'SSE 已连接' : 'SSE 未连接' }}</el-tag>
        </div>
      </div>
      <div class="progress-block">
        <span>{{ progress }}%</span>
        <el-progress :percentage="progress" :stroke-width="10" :show-text="false" />
        <small>{{ latestEvent?.message || '等待媒体生成事件' }}</small>
      </div>
    </section>

    <el-alert
      v-if="!realMediaReady && promptArtifacts.length"
      class="notice"
      type="warning"
      show-icon
      :closable="false"
      title="当前仅生成 Prompt / 分镜，尚未生成真实图片或视频。"
    />

    <section v-if="isImageMode" class="image-layout">
      <div class="preview">
        <img v-if="selectedImageUrl" :src="selectedImageUrl" alt="generated image" />
        <el-empty v-else description="暂无可预览图片" />
      </div>
      <aside class="side-panel">
        <div class="section-title">
          <span>图片变体</span>
          <el-button size="small" @click="$emit('refresh')">刷新</el-button>
        </div>
        <div class="thumb-grid">
          <button
            v-for="item in images"
            :key="itemKey(item)"
            :class="{ active: selectedMediaKey === itemKey(item) }"
            @click="selectedMediaKey = itemKey(item)"
          >
            <img v-if="mediaUrl(item)" :src="mediaUrl(item)" alt="" />
            <span v-else>{{ item.name }}</span>
          </button>
        </div>
        <el-button v-if="selectedImageUrl" type="primary" @click="openMedia(selectedImageUrl)">放大查看</el-button>
        <el-button v-if="downloadUrl(selectedImage)" @click="openMedia(downloadUrl(selectedImage))">下载原图</el-button>
        <el-button @click="$emit('regenerate')">重新生成</el-button>
      </aside>
    </section>

    <section v-else class="video-layout">
      <div class="video-box">
        <video v-if="selectedVideoUrl" :src="selectedVideoUrl" controls />
        <el-empty v-else description="暂无可播放视频" />
      </div>
      <aside class="side-panel">
        <div class="section-title">
          <span>视频交付</span>
          <el-button size="small" @click="$emit('refresh')">刷新</el-button>
        </div>
        <div v-for="item in videos" :key="itemKey(item)" class="media-link">
          <strong>{{ item.name }}</strong>
          <el-button size="small" @click="openMedia(mediaUrl(item) || downloadUrl(item))">在线预览</el-button>
        </div>
        <el-alert
          v-if="!selectedVideoUrl"
          type="info"
          :closable="false"
          title="视频未生成完成时，这里会展示分镜、片段和外部进度。"
        />
      </aside>
    </section>

    <section class="prompt-grid">
      <article>
        <div class="section-title"><span>Prompt</span></div>
        <pre>{{ promptText || '暂无 Prompt' }}</pre>
      </article>
      <article>
        <div class="section-title"><span>参数 / Seed</span></div>
        <pre>{{ paramsText || '暂无参数' }}</pre>
      </article>
      <article v-if="storyboardText || scriptText">
        <div class="section-title"><span>分镜 / 脚本</span></div>
        <pre>{{ storyboardText || scriptText }}</pre>
      </article>
    </section>

    <section class="events">
      <div class="section-title">
        <span>外部 Agent 事件</span>
        <el-tag>{{ latestEvent?.event_type || 'idle' }}</el-tag>
      </div>
      <div v-for="event in visibleEvents" :key="event.id" class="event-row">
        <span>{{ event.message }}</span>
        <el-progress v-if="event.progress" :percentage="event.progress" :stroke-width="6" />
        <small>{{ event.external_name || event.external_source || event.executor_type || agentLabel }}</small>
        <small>{{ formatTime(event.created_at) }}</small>
      </div>
      <el-empty v-if="visibleEvents.length === 0" description="暂无外部生成事件" />
    </section>

    <el-collapse class="advanced">
      <el-collapse-item title="高级详情 / 调试模式" name="debug">
        <p>原始 Artifact JSON、上下文和历史 Prompt 默认折叠。需要排查时请切换到 Debug Mode。</p>
        <pre>{{ rawPreview }}</pre>
        <el-button @click="$emit('open-debug')">进入 Debug Mode</el-button>
      </el-collapse-item>
    </el-collapse>
  </main>
</template>

<script setup lang="ts">
import { computed, ref, watchEffect } from 'vue'
import type { Artifact, ExternalEvent, Workflow } from '../../types'

const props = defineProps<{
  workflow: Workflow
  externalEvents: ExternalEvent[]
  artifacts: Artifact[]
  displaySummary?: any
  mediaPreview?: any
  sseConnected: boolean
}>()

defineEmits<{
  (e: 'open-debug'): void
  (e: 'refresh'): void
  (e: 'regenerate'): void
}>()

const selectedMediaKey = ref('')

const previewItems = computed<any[]>(() => props.mediaPreview?.items?.length ? props.mediaPreview.items : props.artifacts)
const progress = computed(() => Number(props.displaySummary?.progress ?? props.workflow.progress ?? 0))
const latestEvent = computed(() => props.displaySummary?.latest_external_event?.id ? props.displaySummary.latest_external_event : props.externalEvents[0])
const visibleEvents = computed(() => props.externalEvents.slice(0, 8))
const isImageMode = computed(() => props.workflow.delivery_type !== 'video_result')
const taskTypeLabel = computed(() => props.workflow.delivery_type === 'video_result' ? '视频生成' : '图片生成')
const agentLabel = computed(() => props.workflow.external_orchestrator_name || props.workflow.external_orchestrator_source || 'External Agent')
const images = computed(() => previewItems.value.filter(item => ['image', 'image_variation'].includes(item.artifact_type)))
const videos = computed(() => previewItems.value.filter(item => item.artifact_type === 'video'))
const promptArtifacts = computed(() => previewItems.value.filter(item => ['prompt', 'negative_prompt', 'shot_prompt', 'storyboard', 'video_script'].includes(item.artifact_type)))
const realMediaReady = computed(() => Boolean(props.mediaPreview?.real_media_ready || images.value.some(mediaUrl) || videos.value.some(mediaUrl)))

watchEffect(() => {
  const first = isImageMode.value ? images.value[0] : videos.value[0]
  if (!selectedMediaKey.value && first) selectedMediaKey.value = itemKey(first)
})

const selectedImage = computed(() => images.value.find(item => itemKey(item) === selectedMediaKey.value) || images.value[0])
const selectedImageUrl = computed(() => mediaUrl(selectedImage.value))
const selectedVideo = computed(() => videos.value.find(item => itemKey(item) === selectedMediaKey.value) || videos.value[0])
const selectedVideoUrl = computed(() => mediaUrl(selectedVideo.value))
const promptText = computed(() => textByTypes(['prompt', 'negative_prompt', 'shot_prompt']))
const paramsText = computed(() => textByTypes(['image_params', 'video_params']))
const storyboardText = computed(() => textByTypes(['storyboard']))
const scriptText = computed(() => textByTypes(['video_script', 'voiceover']))
const rawPreview = computed(() => JSON.stringify(previewItems.value.slice(0, 8), null, 2))

function textByTypes(types: string[]) {
  return previewItems.value
    .filter(item => types.includes(item.artifact_type))
    .map(item => item.content || item.content_preview || item.content_json)
    .filter(Boolean)
    .join('\n\n')
}

function itemKey(item: any) {
  return String(item?.artifact_id || item?.id || item?.name || item?.preview_url || item?.download_url || '')
}

function mediaUrl(item: any) {
  if (!item) return ''
  return item.preview_url || item.download_url || (String(item.content || '').startsWith('http') ? item.content : '')
}

function downloadUrl(item: any) {
  return item?.download_url || mediaUrl(item)
}

function openMedia(url: string) {
  if (!url) return
  window.open(url, '_blank', 'noopener,noreferrer')
}

function formatTime(value?: string) {
  if (!value) return ''
  return new Date(value).toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit', second: '2-digit' })
}
</script>

<style scoped>
.media-mode {
  flex: 1;
  overflow: auto;
  padding: 18px;
  background: #f6f8fb;
}
.hero,
.preview,
.side-panel,
.prompt-grid article,
.events,
.advanced,
.video-box {
  background: #fff;
  border: 1px solid #e5e7eb;
  border-radius: 8px;
}
.hero {
  display: flex;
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
h1 {
  margin: 0;
  color: #111827;
}
.meta-row {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
  margin-top: 10px;
}
.progress-block {
  width: 280px;
}
.progress-block span {
  font-size: 28px;
  font-weight: 800;
}
.notice,
.events,
.advanced {
  margin-top: 14px;
}
.image-layout,
.video-layout {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 340px;
  gap: 14px;
  margin-top: 14px;
}
.preview,
.video-box {
  min-height: 460px;
  display: grid;
  place-items: center;
  overflow: hidden;
}
.preview img,
.video-box video {
  max-width: 100%;
  max-height: 640px;
}
.side-panel,
.prompt-grid article,
.events {
  padding: 16px;
}
.section-title {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 12px;
  margin-bottom: 12px;
  font-weight: 700;
}
.thumb-grid {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 8px;
  margin-bottom: 12px;
}
.thumb-grid button {
  aspect-ratio: 1;
  border: 1px solid #e5e7eb;
  border-radius: 6px;
  background: #f8fafc;
  overflow: hidden;
  cursor: pointer;
}
.thumb-grid button.active {
  border-color: #2563eb;
  box-shadow: 0 0 0 2px rgba(37, 99, 235, 0.14);
}
.thumb-grid img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}
.media-link {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 8px;
  padding: 10px 0;
  border-bottom: 1px solid #f1f5f9;
}
.prompt-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 14px;
  margin-top: 14px;
}
pre {
  max-height: 260px;
  overflow: auto;
  padding: 12px;
  border-radius: 6px;
  background: #0f172a;
  color: #e2e8f0;
  white-space: pre-wrap;
}
.event-row {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 180px 160px 100px;
  gap: 10px;
  padding: 9px 0;
  border-top: 1px solid #f1f5f9;
  align-items: center;
}
@media (max-width: 980px) {
  .hero,
  .image-layout,
  .video-layout,
  .prompt-grid {
    display: block;
  }
  .progress-block,
  .side-panel {
    width: auto;
    margin-top: 14px;
  }
}
</style>
