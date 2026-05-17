<template>
  <el-dialog v-model="visible" title="命令面板" width="640px" class="command-palette">
    <el-input v-model="query" placeholder="搜索命令，例如：运行节点、查看契约、导出 Markdown" autofocus />
    <div class="command-list">
      <button
        v-for="command in filteredCommands"
        :key="command.key"
        class="command-item"
        :class="{ disabled: command.disabled }"
        @click="run(command)"
      >
        <span>{{ command.label }}</span>
        <small>{{ command.disabled ? command.reason : command.hint }}</small>
      </button>
      <el-empty v-if="filteredCommands.length === 0" description="没有匹配命令" />
    </div>
    <template #footer>
      <span class="palette-hint">Ctrl + K 打开或关闭</span>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { ElMessage } from 'element-plus'

interface CommandPaletteItem {
  key: string
  label: string
  hint?: string
  disabled?: boolean
  reason?: string
}

const props = defineProps<{ commands: CommandPaletteItem[] }>()
const emit = defineEmits<{ run: [key: string] }>()

const visible = ref(false)
const query = ref('')

const filteredCommands = computed(() => {
  const q = query.value.trim().toLowerCase()
  if (!q) return props.commands
  return props.commands.filter(command => `${command.label} ${command.hint || ''}`.toLowerCase().includes(q))
})

function run(command: CommandPaletteItem) {
  if (command.disabled) {
    ElMessage.info(command.reason || '当前命令不可用')
    return
  }
  emit('run', command.key)
  visible.value = false
  query.value = ''
}

function onKeydown(event: KeyboardEvent) {
  if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === 'k') {
    event.preventDefault()
    visible.value = !visible.value
  }
}

onMounted(() => window.addEventListener('keydown', onKeydown))
onUnmounted(() => window.removeEventListener('keydown', onKeydown))
</script>

<style scoped>
.command-list {
  margin-top: 12px;
  max-height: 420px;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.command-item {
  width: 100%;
  border: 1px solid #e5e7eb;
  border-radius: 8px;
  background: #fff;
  padding: 12px;
  text-align: left;
  cursor: pointer;
}
.command-item:hover {
  border-color: #409eff;
  background: #f8fbff;
}
.command-item.disabled {
  opacity: 0.55;
  cursor: not-allowed;
}
.command-item span {
  display: block;
  font-weight: 600;
}
.command-item small {
  display: block;
  margin-top: 4px;
  color: #64748b;
}
.palette-hint {
  color: #909399;
  font-size: 12px;
}
</style>
