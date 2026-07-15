<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { listCollections, createData, updateData } from '../../api'
import { ElMessage } from 'element-plus'

const props = defineProps<{ config: Record<string, any>; preview?: boolean }>()

const emit = defineEmits<{
  trigger: [eventName: string, payload?: any]
}>()

const title = computed(() => props.config.title ?? '表单')
const labelWidth = computed(() => props.config.labelWidth ?? 100)

const fields = ref<any[]>([])
const collectionSlug = ref('')
const formData = ref<Record<string, any>>({})
const loading = ref(false)
const editingId = ref<number | null>(null)
const collectionLoaded = ref(false)

async function loadCollectionInfo() {
  collectionLoaded.value = false
  if (!props.config.dataSource) {
    collectionLoaded.value = true
    return
  }
  try {
    const resp = await listCollections()
    const collections = resp.data || []
    const col = collections.find((c: any) => c.api_slug === props.config.dataSource)
    if (col) {
      collectionSlug.value = col.api_slug || col.table_name
      fields.value = (props.config.fields && props.config.fields.length > 0
        ? col.fields?.filter((f: any) => props.config.fields.includes(f.column_name || f.name))
        : col.fields) || []
    }
  } catch { /* ignore */ }
  finally { collectionLoaded.value = true }
}

async function handleSubmit() {
  if (props.preview) return
  if (!collectionSlug.value) {
    if (collectionLoaded.value) ElMessage.warning('数据源未加载，无法提交')
    return
  }
  loading.value = true
  try {
    if (editingId.value) {
      await updateData(collectionSlug.value, editingId.value, formData.value)
      ElMessage.success('保存成功')
      const submitEvent = props.config.submitEvent || 'form_submit_success'
      const submittedData = { ...formData.value, id: editingId.value }
      formData.value = {}
      editingId.value = null
      emit('trigger', submitEvent, submittedData)
      return
    } else {
      const resp = await createData(collectionSlug.value, formData.value)
      ElMessage.success('保存成功')
      const savedRecord = resp.data || {}
      const submitEvent = props.config.submitEvent || 'form_submit_success'
      const submittedData = { ...formData.value, ...savedRecord }
      formData.value = {}
      emit('trigger', submitEvent, submittedData)
      return
    }
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error?.message || '提交失败')
  } finally {
    loading.value = false
  }
}

function timeFieldValue(key: string): any {
  const ts = formData.value[key]
  if (!ts || ts === 0) return null
  const n = typeof ts === 'string' ? parseInt(ts, 10) : Number(ts)
  if (!n || isNaN(n)) return null
  return n * 1000 // el-date-picker value-format="x" expects milliseconds
}
function onTimeFieldChange(key: string, date: any) {
  formData.value[key] = date ? Math.floor(Number(date) / 1000) : 0 // ms → Unix seconds
}
onMounted(loadCollectionInfo)
watch(() => props.config.dataSource, loadCollectionInfo)
defineExpose({ reload: loadCollectionInfo })
</script>

<template>
  <div v-if="preview" class="form-preview">
    <div class="form-preview-title">{{ title }}</div>
    <div class="form-preview-body">表单预览区域</div>
  </div>
  <div v-else class="form-widget">
    <div class="form-widget-title">{{ title }}</div>
    <el-form :label-width="labelWidth + 'px'" :model="formData" class="form-body">
      <el-form-item v-for="f in fields" :key="f.column_name || f.name" :label="f.name">
        <template v-if="f.field_type === 'time'">
          <el-date-picker
            :model-value="timeFieldValue(f.column_name || f.name)"
            type="datetime"
            placeholder="选择时间"
            format="YYYY-MM-DD HH:mm:ss"
            value-format="x"
            style="width:100%"
            @update:model-value="(v: any) => onTimeFieldChange(f.column_name || f.name, v)"
          />
        </template>
        <template v-else-if="f.field_type === 'boolean'">
          <el-select v-model="formData[f.column_name || f.name]" style="width:100%">
            <el-option label="是" :value="1" />
            <el-option label="否" :value="0" />
          </el-select>
        </template>
        <el-input v-else v-model="formData[f.column_name || f.name]" :placeholder="'请输入' + f.name" />
      </el-form-item>
      <el-form-item>
        <el-button type="primary" :loading="loading" @click="handleSubmit">
          {{ props.config.submitLabel || '提交' }}
        </el-button>
      </el-form-item>
    </el-form>
  </div>
</template>

<style scoped>
.form-widget { padding: 20px 24px; background: #fff; border-radius: 8px; }
.form-preview { padding: 4px; }
.form-preview-title, .form-widget-title { font-size: 16px; font-weight: 600; margin-bottom: 16px; }
.form-preview-body { padding: 40px; text-align: center; color: #c0c4cc; border: 1px dashed #e8e8e8; border-radius: 6px; }
.form-body { max-width: 600px; }
</style>
