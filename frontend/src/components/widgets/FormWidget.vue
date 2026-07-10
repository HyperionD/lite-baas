<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { listCollections, createData, updateData } from '../../api'

const props = defineProps<{ config: Record<string, any>; preview?: boolean }>()

const title = computed(() => props.config.title ?? '表单')
const labelWidth = computed(() => props.config.labelWidth ?? 100)

const fields = ref<any[]>([])
const collectionSlug = ref('')
const formData = ref<Record<string, any>>({})
const loading = ref(false)
const editingId = ref<number | null>(null)

async function loadCollectionInfo() {
  if (!props.config.dataSource) return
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
}

async function handleSubmit() {
  if (!collectionSlug.value || props.preview) return
  loading.value = true
  try {
    if (editingId.value) {
      await updateData(collectionSlug.value, editingId.value, formData.value)
    } else {
      await createData(collectionSlug.value, formData.value)
    }
    formData.value = {}
  } catch { /* ignore */ }
  finally { loading.value = false }
}

onMounted(loadCollectionInfo)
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
        <el-input v-model="formData[f.column_name || f.name]" :placeholder="'请输入' + f.name" />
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
