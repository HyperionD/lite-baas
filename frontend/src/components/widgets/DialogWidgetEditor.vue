<script setup lang="ts">
import { reactive, computed } from 'vue'

const props = defineProps<{
  config: Record<string, any>
  events?: { name: string; label?: string }[]
}>()

const emit = defineEmits<{
  'update:config': [config: Record<string, any>]
}>()

const form = reactive({
  title: props.config.title ?? '提示',
  content: props.config.content ?? '',
  confirmText: props.config.confirmText ?? '确定',
  cancelText: props.config.cancelText ?? '取消',
  showCancel: props.config.showCancel ?? true,
  width: props.config.width ?? '480px',
  fullscreen: props.config.fullscreen ?? false,
  closeOnClickModal: props.config.closeOnClickModal ?? true,
  triggers: {
    onConfirm: props.config.triggers?.onConfirm ?? '',
    onCancel: props.config.triggers?.onCancel ?? '',
    onOpen: props.config.triggers?.onOpen ?? '',
    onClose: props.config.triggers?.onClose ?? '',
  },
})

function update() {
  emit('update:config', { ...form })
}

const availableEvents = computed(() => {
  return props.events?.map(e => ({ value: e.name, label: e.label || e.name })) || []
})

</script>

<template>
  <div class="dialog-editor">
    <!-- 基础设置 -->
    <div class="editor-section">
      <div class="editor-label">标题</div>
      <el-input v-model="form.title" @input="update" maxlength="32" />
    </div>
    <div class="editor-section">
      <div class="editor-label">内容</div>
      <el-input v-model="form.content" type="textarea" :rows="3" @input="update" />
    </div>
    <div class="editor-section">
      <div class="editor-label">宽度</div>
      <el-input v-model="form.width" @input="update" placeholder="如 480px 或 50%" />
    </div>
    <div class="editor-section">
      <div class="editor-label">全屏</div>
      <el-switch v-model="form.fullscreen" @change="update" />
    </div>
    <div class="editor-section">
      <div class="editor-label">点击弹窗外部关闭</div>
      <el-switch v-model="form.closeOnClickModal" @change="update" />
    </div>

    <!-- 按钮设置 -->
    <div class="editor-divider">按钮设置</div>
    <div class="editor-section">
      <div class="editor-label">确认按钮文字</div>
      <el-input v-model="form.confirmText" @input="update" maxlength="8" />
    </div>
    <div class="editor-section">
      <div class="editor-label">显示取消按钮</div>
      <el-switch v-model="form.showCancel" @change="update" />
    </div>
    <div class="editor-section" v-if="form.showCancel">
      <div class="editor-label">取消按钮文字</div>
      <el-input v-model="form.cancelText" @input="update" maxlength="8" />
    </div>

    <!-- 事件触发器 -->
    <div class="editor-divider">事件触发器</div>
    <div class="editor-section">
      <div class="editor-label">确认后触发事件</div>
      <el-select v-model="form.triggers.onConfirm" style="width:100%" clearable @change="update" placeholder="选择事件">
        <el-option v-for="evt in availableEvents" :key="evt.value" :label="evt.label" :value="evt.value" />
      </el-select>
    </div>
    <div class="editor-section">
      <div class="editor-label">取消后触发事件</div>
      <el-select v-model="form.triggers.onCancel" style="width:100%" clearable @change="update" placeholder="选择事件">
        <el-option v-for="evt in availableEvents" :key="evt.value" :label="evt.label" :value="evt.value" />
      </el-select>
    </div>
    <div class="editor-section">
      <div class="editor-label">打开时触发事件</div>
      <el-select v-model="form.triggers.onOpen" style="width:100%" clearable @change="update" placeholder="选择事件">
        <el-option v-for="evt in availableEvents" :key="evt.value" :label="evt.label" :value="evt.value" />
      </el-select>
    </div>
    <div class="editor-section">
      <div class="editor-label">关闭时触发事件</div>
      <el-select v-model="form.triggers.onClose" style="width:100%" clearable @change="update" placeholder="选择事件">
        <el-option v-for="evt in availableEvents" :key="evt.value" :label="evt.label" :value="evt.value" />
      </el-select>
    </div>
  </div>
</template>
