<script setup lang="ts">
import { ref } from 'vue'

const props = defineProps<{ config: Record<string, any>; events?: any[] }>()
const emit = defineEmits<{ 'update:config': [config: Record<string, any>] }>()

const label = ref(props.config.label ?? '按钮')
const btnType = ref(props.config.type ?? 'primary')
const actionEvent = ref(props.config.action?.event ?? '')

const colorOptions = [
  { value: 'primary', label: '蓝色', color: '#409eff' },
  { value: 'success', label: '绿色', color: '#67c23a' },
  { value: 'warning', label: '橙色', color: '#e6a23c' },
  { value: 'danger', label: '红色', color: '#f56c6c' },
  { value: 'default', label: '默认', color: '#dcdfe6' },
]

const eventOptions = (props.events || []).map((e: any) => ({
  value: e.name,
  label: e.label ? `${e.label} (${e.name})` : e.name,
}))

function update() {
  const action: any = {}
  if (actionEvent.value) action.event = actionEvent.value
  emit('update:config', { label: label.value, type: btnType.value, action: Object.keys(action).length > 0 ? action : undefined })
}

function selectColor(value: string) {
  btnType.value = value
  update()
}

function onEventChange() {
  update()
}
</script>

<template>
  <div class="btn-editor">
    <div class="editor-section">
      <div class="editor-label">按钮文字</div>
      <el-input v-model="label" @input="update" maxlength="32" />
    </div>
    <div class="editor-section">
      <div class="editor-label">按钮颜色</div>
      <div class="color-grid">
        <div
          v-for="c in colorOptions"
          :key="c.value"
          class="color-item"
          :class="{ active: btnType === c.value }"
          @click="selectColor(c.value)"
        >
          <span class="color-swatch" :style="{ background: c.color }"></span>
          <span class="color-name">{{ c.label }}</span>
        </div>
      </div>
      <div class="color-preview">
        <span class="preview-label">预览</span>
        <el-button :type="btnType" size="small" disabled>{{ label || '按钮' }}</el-button>
      </div>
    </div>
    <div class="editor-section">
      <div class="editor-label">点击事件</div>
      <el-select v-model="actionEvent" style="width:100%" size="small" clearable placeholder="选择已定义的事件..." @change="onEventChange">
        <el-option v-for="opt in eventOptions" :key="opt.value" :label="opt.label" :value="opt.value" />
      </el-select>
      <div v-if="eventOptions.length === 0" class="event-hint">暂无事件，请先在"事件"标签页中创建</div>
    </div>
  </div>
</template>

<style scoped>
.btn-editor { display: flex; flex-direction: column; gap: 4px; }
.editor-section { margin-bottom: 12px; }
.editor-label { font-size: 12px; font-weight: 500; color: #595959; margin-bottom: 6px; }
.color-grid { display: flex; gap: 8px; flex-wrap: wrap; }
.color-item {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 4px 8px;
  border-radius: 6px;
  cursor: pointer;
  border: 2px solid transparent;
  transition: all 0.15s;
}
.color-item:hover { background: #f5f7fa; }
.color-item.active { border-color: var(--baas-primary, #409eff); background: #ecf5ff; }
.color-swatch {
  width: 18px;
  height: 18px;
  border-radius: 50%;
  flex-shrink: 0;
  box-shadow: inset 0 1px 2px rgba(0,0,0,0.1);
}
.color-name { font-size: 12px; color: #595959; }
.color-preview {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-top: 10px;
  padding: 8px 10px;
  background: #fafafa;
  border-radius: 6px;
}
.preview-label { font-size: 11px; color: #b0b0b0; flex-shrink: 0; }
.event-hint { font-size: 11px; color: #b0b0b0; margin-top: 4px; }
</style>
