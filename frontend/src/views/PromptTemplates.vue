<template>
  <div>
    <div class="page-head"><h1>Prompt 模板</h1><el-button type="primary" @click="open()">新增模板</el-button></div>
    <el-table :data="items" class="panel">
      <el-table-column prop="name" label="名称" width="220" />
      <el-table-column prop="scene" label="场景" width="180" />
      <el-table-column prop="version" label="版本" width="90" />
      <el-table-column prop="content" label="内容" show-overflow-tooltip />
      <el-table-column label="操作" width="160">
        <template #default="{ row }">
          <el-button size="small" @click="open(row)">编辑</el-button>
          <el-button size="small" type="danger" @click="remove(row.id)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>
    <el-dialog v-model="dialog" title="Prompt 模板" width="760px">
      <el-form label-width="80px">
        <el-form-item label="名称"><el-input v-model="form.name" /></el-form-item>
        <el-form-item label="场景"><el-input v-model="form.scene" /></el-form-item>
        <el-form-item label="版本"><el-input v-model="form.version" /></el-form-item>
        <el-form-item label="内容"><el-input v-model="form.content" type="textarea" :rows="12" /></el-form-item>
      </el-form>
      <template #footer><el-button @click="dialog=false">取消</el-button><el-button type="primary" @click="save">保存</el-button></template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { api } from '../api/workbench'
import type { PromptTemplate } from '../types'

const items = ref<PromptTemplate[]>([])
const dialog = ref(false)
const editingId = ref<number>()
const form = reactive<Partial<PromptTemplate>>({ name: '', scene: '', version: 'v1', content: '' })
async function load() { items.value = await api.templates() }
function open(row?: PromptTemplate) {
  editingId.value = row?.id
  Object.assign(form, row || { name: '', scene: '', version: 'v1', content: '' })
  dialog.value = true
}
async function save() {
  editingId.value ? await api.updateTemplate(editingId.value, form) : await api.createTemplate(form)
  dialog.value = false; ElMessage.success('已保存'); load()
}
async function remove(id: number) {
  try {
    await ElMessageBox.confirm('确定要删除该 Prompt 模板吗？', '删除确认', { type: 'warning' })
    await api.deleteTemplate(id)
    ElMessage.success('已删除')
    load()
  } catch (e: any) {
    if (e === 'cancel' || e === 'close') return
    ElMessage.error(e.response?.data?.message || e.response?.data?.error || e.message || '删除失败')
  }
}
onMounted(load)
</script>
