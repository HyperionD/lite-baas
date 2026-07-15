<script setup lang="ts">
import { ref, computed } from 'vue'
import { componentRegistry } from './registry'

const props = defineProps<{
  componentType: string
  config: Record<string, any>
  preview?: boolean
}>()

const emit = defineEmits<{
  trigger: [eventName: string, payload?: any]
}>()

const widgetRef = ref<any>(null)

const widgetComponent = computed(() => {
  const def = componentRegistry[props.componentType]
  return def?.widget || null
})

function onWidgetTrigger(eventName: string, payload?: any) {
  emit('trigger', eventName, payload)
}

// 将内部 widget 的 expose 方法代理出去，供 EventBus 调用
defineExpose({
  reload: () => widgetRef.value?.reload?.(),
  setProp: (key: string, value: any) => widgetRef.value?.setProp?.(key, value),
})
</script>

<template>
  <component
    v-if="widgetComponent"
    ref="widgetRef"
    :is="widgetComponent"
    :config="config"
    :preview="preview"
    @trigger="onWidgetTrigger"
  />
  <div v-else class="unknown-component">
    <span>未知组件类型: {{ componentType }}</span>
  </div>
</template>

<style scoped>
.unknown-component {
  padding: 16px;
  background: #fff3cd;
  border: 1px dashed #ffc107;
  border-radius: 6px;
  color: #856404;
  font-size: 13px;
}
</style>
