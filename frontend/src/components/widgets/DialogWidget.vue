<script setup lang="ts">
import { ref, computed } from 'vue'
import ComponentRenderer from '../ComponentRenderer.vue'
import { type LayoutConfig, colToPx, rowToPx, widthToPx, heightToPx } from '../../utils/canvas'

const props = defineProps<{
  config: Record<string, any>
  componentId?: string
  children?: any[]
  layout?: LayoutConfig
  preview?: boolean
}>()

const emit = defineEmits<{
  trigger: [eventName: string, payload?: any]
}>()

const visible = ref(false)

const title = computed(() => props.config.title ?? '提示')
const content = computed(() => props.config.content ?? '')
const confirmText = computed(() => props.config.confirmText ?? '确定')
const cancelText = computed(() => props.config.cancelText ?? '取消')
const showCancel = computed(() => props.config.showCancel ?? true)
const width = computed(() => props.config.width ?? '480px')
const fullscreen = computed(() => props.config.fullscreen ?? false)
const closeOnClickModal = computed(() => props.config.closeOnClickModal ?? true)

/** 暴露给事件总线的方法 */
defineExpose({
  open: () => { visible.value = true },
  close: () => { visible.value = false },
  toggle: () => { visible.value = !visible.value },
})

function handleConfirm() {
  visible.value = false
  if (props.config.triggers?.onConfirm) {
    emit('trigger', props.config.triggers.onConfirm)
  }
}

function handleCancel() {
  visible.value = false
  if (props.config.triggers?.onCancel) {
    emit('trigger', props.config.triggers.onCancel)
  }
}


const childrenBySlot = computed(() => {
  const map: Record<string, any[]> = {}
  for (const child of (props.children || [])) {
    const slot = child.slot || 'body'
    if (!map[slot]) map[slot] = []
    map[slot].push(child)
  }
  return map
})

const layout = computed(() => props.layout || { columns: 12, rowHeight: 40, gutter: 12 })

function childStyle(child: any): Record<string, string> {
  const gx = child.grid?.x ?? 0
  const gy = child.grid?.y ?? 0
  const gw = child.grid?.w ?? 4
  const gh = child.grid?.h ?? 4
  return {
    left: colToPx(gx, layout.value) + 'px',
    top: rowToPx(gy, layout.value) + 'px',
    width: widthToPx(gw, layout.value) + 'px',
    minHeight: heightToPx(gh, layout.value) + 'px',
  }
}

const bodyHeight = computed(() => {
  const children = childrenBySlot.value.body || []
  if (children.length === 0) return undefined
  let maxBottom = 200
  for (const child of children) {
    const bottom = rowToPx((child.grid?.y ?? 0) + (child.grid?.h ?? 4), layout.value)
    if (bottom > maxBottom) maxBottom = bottom
  }
  return (maxBottom + 20) + 'px'
})
</script>

<template>
  <!-- 编辑态占位符 -->
  <div v-if="preview" class="dialog-placeholder">
    <div class="placeholder-header">
      <span class="placeholder-title">{{ title }}</span>
      <span class="placeholder-close">✕</span>
    </div>
    <div class="placeholder-body">{{ content }}</div>
    <div class="placeholder-footer">
      <el-button v-if="showCancel" size="small" disabled>{{ cancelText }}</el-button>
      <el-button size="small" type="primary" disabled>{{ confirmText }}</el-button>
    </div>
  </div>

  <!-- 运行时模态弹窗 -->
  <el-dialog
    v-else
    v-model="visible"
    :title="title"
    :width="width"
    :fullscreen="fullscreen"
    :close-on-click-modal="closeOnClickModal"
    @open="props.config.triggers?.onOpen && emit('trigger', props.config.triggers.onOpen)"
    @close="props.config.triggers?.onClose && emit('trigger', props.config.triggers.onClose)"
  >
    <!-- body slot: children with absolute positioning -->
    <div class="dialog-body" :style="bodyHeight ? { position: 'relative', height: bodyHeight, overflow: 'hidden' } : undefined">
      <template v-if="childrenBySlot.body?.length">
        <div v-for="child in childrenBySlot.body" :key="child.id"
          class="dialog-child" :style="childStyle(child)">
          <ComponentRenderer
            :component-type="child.type"
            :config="child.props"
            @trigger="(name: string, payload?: any) => emit('trigger', name, payload)"
          />
        </div>
      </template>
      <div v-else class="dialog-content" v-html="content"></div>
    </div>
    <!-- footer slot: children or default buttons -->
    <template #footer>
      <template v-if="childrenBySlot.footer?.length">
        <div class="dialog-footer-children">
          <ComponentRenderer
            v-for="child in childrenBySlot.footer"
            :key="child.id"
            :component-type="child.type"
            :config="child.props"
            @trigger="(name: string, payload?: any) => emit('trigger', name, payload)"
          />
        </div>
      </template>
      <template v-else>
        <el-button v-if="showCancel" @click="handleCancel">{{ cancelText }}</el-button>
        <el-button type="primary" @click="handleConfirm">{{ confirmText }}</el-button>
      </template>
    </template>
  </el-dialog>
</template>

<style scoped>
.dialog-placeholder {
  width: 100%;
  height: 100%;
  display: flex;
  flex-direction: column;
  background: #fff;
  border-radius: 6px;
  overflow: hidden;
}
.placeholder-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 8px 12px;
  border-bottom: 1px solid #e8e8e8;
  background: #fafafa;
}
.dialog-content { font-size: 14px; color: #595959; line-height: 1.6; }
.dialog-child { position: absolute; background: #fff; border-radius: 6px; overflow: auto; }
.placeholder-title {
  font-size: 13px;
  font-weight: 600;
  color: #262626;
}
.placeholder-close {
  color: #bfbfbf;
  font-size: 14px;
  line-height: 1;
  cursor: default;
}
.placeholder-body {
  flex: 1;
  padding: 12px;
  font-size: 13px;
  color: #595959;
  overflow: hidden;
  text-overflow: ellipsis;
}
.placeholder-footer {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
  padding: 8px 12px;
  border-top: 1px solid #e8e8e8;
  background: #fafafa;
}
.dialog-content {
  font-size: 14px;
  color: #595959;
  line-height: 1.6;
}
</style>
