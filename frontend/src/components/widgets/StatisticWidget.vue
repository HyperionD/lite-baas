<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { listData } from '../../api'

const props = defineProps<{ config: Record<string, any>; preview?: boolean }>()
const title = computed(() => props.config.title ?? '统计项')
const value = ref<string>('—')

async function loadValue() {
  if (props.preview || !props.config.dataSource) return
  try {
    const slug = props.config.dataSource
    const resp = await listData(slug, { page_size: 1 })
    value.value = String(resp.meta?.total ?? '—')
  } catch { value.value = '—' }
}

onMounted(loadValue)
defineExpose({ reload: loadValue })
</script>

<template>
  <div v-if="preview" class="stat-preview">
    <div class="stat-title">{{ title }}</div>
    <div class="stat-value">—</div>
  </div>
  <div v-else class="stat-widget">
    <div class="stat-title">{{ title }}</div>
    <div class="stat-value">{{ props.config.prefix || '' }}{{ value }}{{ props.config.suffix || '' }}</div>
  </div>
</template>

<style scoped>
.stat-widget, .stat-preview { padding: 20px; background: #fff; border-radius: 8px; text-align: center; }
.stat-title { font-size: 14px; color: #8c8c8c; margin-bottom: 8px; }
.stat-value { font-size: 32px; font-weight: 700; color: var(--baas-primary, #2563eb); }
</style>
