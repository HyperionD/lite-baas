<script setup lang="ts">
import { computed } from 'vue'

const props = defineProps<{ config: Record<string, any>; preview?: boolean }>()
const emit = defineEmits<{
  click: []
  trigger: [eventName: string, payload?: any]
}>()

const label = computed(() => props.config.label ?? '按钮')
const type = computed(() => props.config.type ?? 'primary')
const limitHeight = computed(() => {
  if (props.preview) return undefined
  return (props.config._limitHeight ?? 0) || undefined
})

function handleClick() {
  emit('click')
  const action = props.config.action
  if (action?.event) {
    emit('trigger', action.event, props.config.actionPayload || null)
  } else if (action?.type === 'reload' || action?.type === 'refresh') {
    emit('trigger', '_component_reload')
  }
}
</script>

<template>
  <div v-if="preview" class="btn-preview">
    <el-button :type="type" disabled size="small">{{ label }}</el-button>
  </div>
  <div v-else class="btn-widget" :style="{ height: limitHeight ? limitHeight + 'px' : undefined }">
    <el-button :type="type" class="btn-full" @click="handleClick">{{ label }}</el-button>
  </div>
</template>

<style scoped>
.btn-widget, .btn-preview {
  padding: 4px;
  background: transparent;
  display: flex;
  align-items: stretch;
  width: 100%;
  height: 100%;
}
.btn-preview :deep(.el-button),
.btn-full {
  flex: 1;
  width: 100%;
}
</style>
