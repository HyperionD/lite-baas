<script setup lang="ts">
import { ref } from 'vue'
import { type LayoutConfig } from '../utils/canvas'
import DialogWidget from './widgets/DialogWidget.vue'

const props = defineProps<{
  config: Record<string, any>
  componentId: string
  children?: any[]
  layout?: LayoutConfig
}>()

const widgetRef = ref<any>(null)

const emit = defineEmits<{
  trigger: [eventName: string, payload?: any]
}>()

function handleTrigger(eventName: string, payload?: any) {
  if (eventName) {
    emit('trigger', eventName, payload)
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
