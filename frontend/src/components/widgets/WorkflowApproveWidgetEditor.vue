<script setup lang="ts">
const props = defineProps<{ config: Record<string, any>; events?: any[] }>()
const emit = defineEmits<{
  'update:config': [config: Record<string, any>]
}>()

function update(key: string, value: any) {
  emit('update:config', { ...props.config, [key]: value })
}
</script>

<template>
  <div class="editor-section">
    <div class="editor-label">组件标题</div>
    <el-input v-model="props.config.title" size="small" placeholder="待办任务" @input="update('title', props.config.title)" />
  </div>
</template>
