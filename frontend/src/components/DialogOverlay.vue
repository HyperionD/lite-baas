<script setup lang="ts">
import { inject, ref } from 'vue'
import { type LayoutConfig } from '../utils/canvas'
import DialogWidget from './widgets/DialogWidget.vue'

const props = defineProps<{
  config: Record<string, any>
  componentId: string
  children?: any[]
  layout?: LayoutConfig
}>()

const eventBus = inject('eventBus') as any
const widgetRef = ref<any>(null)

function handleTrigger(eventName: string) {
  if (eventBus && eventName) {
    eventBus.emit(eventName)
  }
}

function open() { widgetRef.value?.open() }
function close() { widgetRef.value?.close() }
function toggle() { widgetRef.value?.toggle() }

defineExpose({ open, close, toggle })
</script>

<template>
  <DialogWidget
    ref="widgetRef"
    :config="config"
    :component-id="componentId"
    :children="children"
    :layout="layout"
    @trigger="handleTrigger"
  />
</template>
