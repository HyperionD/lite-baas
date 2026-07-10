<script setup lang="ts">
import { ref } from 'vue'
import { listCollections } from '../../api'

const props = defineProps<{ config: Record<string, any> }>()
const emit = defineEmits<{ 'update:config': [config: Record<string, any>] }>()

const collections = ref<any[]>([])

const form = ref({
  title: props.config.title ?? '图表',
  dataSource: props.config.dataSource ?? '',
  chartType: props.config.chartType ?? 'bar',
  xField: props.config.xField ?? '',
  yField: props.config.yField ?? '',
  height: props.config.height ?? 400,
})

const currentFields = ref<any[]>([])

function emitUpdate() { emit('update:config', { ...form.value }) }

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
  form.value.xField = ''
  form.value.yField = ''
  if (val) {
    const col = collections.value.find((c: any) => c.api_slug === val)
    currentFields.value = col?.fields || []
  }
  emitUpdate()
}

import('../../api').then(() => loadCollections())
</script>

<template>
  <div class="chart-editor">
    <div class="editor-section">
      <div class="editor-label">数据源</div>
      <el-select :model-value="form.dataSource" placeholder="选择数据集合" style="width:100%" clearable @change="onDataSourceChange">
        <el-option v-for="col in collections" :key="col.api_slug" :label="col.table_name" :value="col.api_slug" />
      </el-select>
    </div>
    <div class="editor-section">
      <div class="editor-label">标题</div>
      <el-input v-model="form.title" @input="emitUpdate" />
    </div>
    <div class="editor-section">
      <div class="editor-label">图表类型</div>
      <el-select v-model="form.chartType" @change="emitUpdate" style="width:100%">
        <el-option label="柱状图" value="bar" />
        <el-option label="折线图" value="line" />
        <el-option label="饼图" value="pie" />
      </el-select>
    </div>
    <div class="editor-section">
      <div class="editor-label">X 轴字段</div>
      <el-select v-model="form.xField" @change="emitUpdate" style="width:100%" clearable>
        <el-option v-for="f in currentFields" :key="f.column_name||f.name" :label="f.name" :value="f.column_name||f.name" />
      </el-select>
    </div>
    <div class="editor-section">
      <div class="editor-label">Y 轴字段</div>
      <el-select v-model="form.yField" @change="emitUpdate" style="width:100%" clearable>
        <el-option v-for="f in currentFields" :key="f.column_name||f.name" :label="f.name" :value="f.column_name||f.name" />
      </el-select>
    </div>
    <div class="editor-section">
      <div class="editor-label">高度 (px)</div>
      <el-input-number v-model="form.height" :min="200" :max="1200" @change="emitUpdate" />
    </div>
  </div>
</template>

<style scoped>
.chart-editor { display: flex; flex-direction: column; gap: 4px; }
.editor-section { margin-bottom: 12px; }
.editor-label { font-size: 12px; font-weight: 500; color: #595959; margin-bottom: 6px; }
</style>
