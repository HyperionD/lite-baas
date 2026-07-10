<script setup lang="ts">
import { computed } from 'vue'

const props = defineProps<{ config: Record<string, any>; preview?: boolean }>()
const title = computed(() => props.config.title ?? '图表')

defineExpose({ reload: () => {} })
</script>

<template>
  <div v-if="preview" class="chart-preview">
    <div class="title">{{ title }}</div>
    <div class="placeholder">图表预览区域</div>
  </div>
  <div v-else class="chart-widget">
    <div class="title">{{ title }}</div>
    <div class="placeholder">
      <p>{{ props.config.chartType || '未选择图表类型' }}</p>
      <p>X: {{ props.config.xField || '—' }} | Y: {{ props.config.yField || '—' }}</p>
    </div>
  </div>
</template>

<style scoped>
.chart-widget, .chart-preview { padding: 16px; background: #fff; border-radius: 8px; min-height: 200px; }
.title { font-size: 16px; font-weight: 600; margin-bottom: 12px; }
.placeholder { display: flex; flex-direction: column; align-items: center; justify-content: center; height: 160px; background: #fafafa; border: 1px dashed #e8e8e8; border-radius: 6px; color: #8c8c8c; font-size: 13px; }
</style>
