<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { listCollections } from '../../api'

const props = defineProps<{ config: Record<string, any>; events?: any[] }>()
const emit = defineEmits<{ 'update:config': [config: Record<string, any>] }>()

const collections = ref<any[]>([])
const form = ref({
  title: props.config.title ?? '表单',
  dataSource: props.config.dataSource ?? '',
  labelWidth: props.config.labelWidth ?? 100,
  submitLabel: props.config.submitLabel ?? '提交',
  submitEvent: props.config.submitEvent ?? 'form_submit_success',
  fields: [...(props.config.fields || [])] as string[],
})


const eventOptions = (props.events || []).map((e: any) => ({
  value: e.name,
  label: e.label ? `${e.label} (${e.name})` : e.name,
}))
const currentFields = ref<any[]>([])

function emitUpdate() {
  emit('update:config', { ...form.value })
}

async function loadCollections() {
  try {
    const resp = await listCollections()
    collections.value = resp.data || []
    if (form.value.dataSource) {
      const col = collections.value.find((c: any) => c.api_slug === form.value.dataSource)
      currentFields.value = col?.fields || []
    }
  } catch { /* ignore */ }
}

function onDataSourceChange(val: string) {
  form.value.dataSource = val
  currentFields.value = []
  form.value.fields = []
  if (val) {
    const col = collections.value.find((c: any) => c.api_slug === val)
    currentFields.value = col?.fields || []
  }
  emitUpdate()
}

function onFieldToggle(fieldName: string, checked: boolean) {
  if (checked) { form.value.fields.push(fieldName) }
  else { form.value.fields = form.value.fields.filter(f => f !== fieldName) }
  emitUpdate()
}

onMounted(loadCollections)
</script>

<template>
  <div class="form-editor">
    <div class="editor-section">
      <div class="editor-label">数据源</div>
      <el-select :model-value="form.dataSource" placeholder="选择数据集合" style="width:100%" clearable @change="onDataSourceChange">
        <el-option v-for="col in collections" :key="col.api_slug" :label="`${col.table_name}`" :value="col.api_slug" />
      </el-select>
    </div>
    <div class="editor-section">
      <div class="editor-label">标题</div>
      <el-input v-model="form.title" @input="emitUpdate" />
    </div>
    <div class="editor-section">
      <div class="editor-label">标签宽度</div>
      <el-input-number v-model="form.labelWidth" :min="60" :max="200" @change="emitUpdate" />
    </div>
    <div class="editor-section">
      <div class="editor-label">提交按钮文字</div>
      <el-input v-model="form.submitLabel" @input="emitUpdate" />
    </div>
    <div class="editor-section">
      <div class="editor-label">提交事件</div>
      <el-select v-model="form.submitEvent" style="width:100%" size="small" clearable placeholder="选择已定义的事件..." @change="emitUpdate">
        <el-option v-for="opt in eventOptions" :key="opt.value" :label="opt.label" :value="opt.value" />
      </el-select>
      <div v-if="eventOptions.length === 0" class="event-hint">暂无事件，请先在"事件"标签页中创建</div>
    </div>
    <div v-if="currentFields.length > 0" class="editor-section">
      <div class="editor-label">表单字段</div>
      <div class="column-checkboxes">
        <el-checkbox v-for="f in currentFields" :key="f.column_name||f.name"
          :model-value="form.fields.includes(f.column_name||f.name)" size="small"
          @change="(val: boolean) => onFieldToggle(f.column_name||f.name, val)">
          {{ f.name }}
        </el-checkbox>
      </div>
    </div>
  </div>
</template>

<style scoped>
.form-editor { display: flex; flex-direction: column; gap: 4px; }
.editor-section { margin-bottom: 12px; }
.editor-label { font-size: 12px; font-weight: 500; color: #595959; margin-bottom: 6px; }
.column-checkboxes { display: flex; flex-wrap: wrap; gap: 6px; max-height: 180px; overflow-y: auto; padding: 8px; background: #fff; border: 1px solid #e8e8e8; border-radius: 6px; }
.event-hint { font-size: 11px; color: #b0b0b0; margin-top: 4px; }
</style>
