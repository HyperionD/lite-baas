<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { listCollections } from '../../api'

const props = defineProps<{ config: Record<string, any> }>()
const emit = defineEmits<{ 'update:config': [config: Record<string, any>] }>()

const collections = ref<any[]>([])
const form = ref({
  title: props.config.title ?? '统计项',
  dataSource: props.config.dataSource ?? '',
  aggregation: props.config.aggregation ?? 'count',
  prefix: props.config.prefix ?? '',
  suffix: props.config.suffix ?? '',
})

function emitUpdate() { emit('update:config', { ...form.value }) }

onMounted(async () => {
  try { const resp = await listCollections(); collections.value = resp.data || [] } catch {}
})
</script>

<template>
  <div class="stat-editor">
    <div class="editor-section">
      <div class="editor-label">数据源</div>
      <el-select v-model="form.dataSource" placeholder="选择数据集合" style="width:100%" clearable @change="emitUpdate">
        <el-option v-for="col in collections" :key="col.api_slug" :label="col.table_name" :value="col.api_slug" />
      </el-select>
    </div>
    <div class="editor-section">
      <div class="editor-label">标题</div>
      <el-input v-model="form.title" @input="emitUpdate" />
    </div>
    <div class="editor-section">
      <div class="editor-label">聚合方式</div>
      <el-select v-model="form.aggregation" @change="emitUpdate" style="width:100%">
        <el-option label="计数" value="count" />
        <el-option label="求和" value="sum" />
        <el-option label="平均值" value="avg" />
        <el-option label="最大值" value="max" />
        <el-option label="最小值" value="min" />
      </el-select>
    </div>
    <div class="editor-section">
      <div class="editor-label">前缀</div>
      <el-input v-model="form.prefix" @input="emitUpdate" />
    </div>
    <div class="editor-section">
      <div class="editor-label">后缀</div>
      <el-input v-model="form.suffix" @input="emitUpdate" />
    </div>
  </div>
</template>

<style scoped>
.stat-editor { display: flex; flex-direction: column; gap: 4px; }
.editor-section { margin-bottom: 12px; }
.editor-label { font-size: 12px; font-weight: 500; color: #595959; margin-bottom: 6px; }
</style>
