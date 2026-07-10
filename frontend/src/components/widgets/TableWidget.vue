<script setup lang="ts">
import { ref, watch, onMounted, computed } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus, Edit, Delete } from '@element-plus/icons-vue'
import { listData, listCollections, createData, updateData, deleteData } from '../../api'

const props = defineProps<{
  config: Record<string, any>
  preview?: boolean
}>()

const loading = ref(false)
const data = ref<any[]>([])
const total = ref(0)
const page = ref(1)
const collectionSlug = ref('')
const fields = ref<any[]>([])
const searchKeyword = ref('')

const pageSize = ref(props.config.pageSize ?? 20)
const title = computed(() => props.config.title ?? '数据表格')
const limitHeight = computed(() => {
  if (props.preview) return undefined
  return (props.config._limitHeight ?? 0) || undefined
})
const enableSearch = computed(() => props.config.enableSearch ?? false)
const enableSort = computed(() => props.config.enableSort ?? false)
const showActions = computed(() => props.config.showActions ?? false)
const sortField = ref('')

// CRUD 对话框
const formDialogVisible = ref(false)
const formDialogTitle = ref('')
const formData = ref<Record<string, any>>({})
const editingId = ref<number | null>(null)

const visibleColumns = computed(() => {
  const systemCols = ['created_at', 'updated_at']
  if (!props.config.columns || props.config.columns.length === 0) {
    // 默认所有自定义字段可见 + 系统时间列
    return [...fields.value.map((f: any) => f.column_name || f.name), ...systemCols]
  }
  return props.config.columns
})

function formatSystemTime(val: any): string {
  if (!val) return ''
  return String(val)
}

async function loadCollectionInfo() {
  if (!props.config.dataSource) return
  try {
    const resp = await listCollections()
    const collections = resp.data || []
    const col = collections.find((c: any) => c.api_slug === props.config.dataSource)
    if (col) {
      collectionSlug.value = col.api_slug || col.table_name
      fields.value = col.fields || []
    }
  } catch { /* ignore */ }
}

async function fetchData() {
  if (props.preview || !collectionSlug.value) return
  loading.value = true
  try {
    const params: Record<string, any> = { page: page.value, page_size: pageSize.value }
    if (enableSearch.value && searchKeyword.value) {
      const firstField = fields.value[0]
      if (firstField) {
        const fname = firstField.column_name || firstField.name
        params[`${fname}__contains`] = searchKeyword.value
      }
    }
    if (enableSort.value && sortField.value) { params.sort = sortField.value }
    const resp = await listData(collectionSlug.value, params)
    data.value = resp.data || []
    total.value = resp.meta?.total || 0
  } catch { /* ignore */ }
  finally { loading.value = false }
}

function onPageChange(p: number) { page.value = p; fetchData() }

function openCreate() {
  editingId.value = null
  formDialogTitle.value = '新建记录'
  formData.value = {}
  formDialogVisible.value = true
}

function openEdit(row: any) {
  editingId.value = row.id
  formDialogTitle.value = '编辑记录'
  formData.value = {}
  for (const f of fields.value) {
    const key = f.column_name || f.name
    formData.value[key] = row[key] ?? ''
  }
  formDialogVisible.value = true
}

async function handleDelete(row: any) {
  if (!collectionSlug.value) return
  try {
    await ElMessageBox.confirm('确定要删除该记录吗？', '删除确认', {
      type: 'warning', confirmButtonText: '删除', cancelButtonText: '取消',
    })
    await deleteData(collectionSlug.value, row.id)
    ElMessage.success('记录已删除')
    fetchData()
  } catch { /* cancelled */ }
}

async function handleFormSubmit() {
  if (!collectionSlug.value) return
  try {
    if (editingId.value) {
      await updateData(collectionSlug.value, editingId.value, formData.value)
      ElMessage.success('记录已更新')
    } else {
      await createData(collectionSlug.value, formData.value)
      ElMessage.success('记录已创建')
    }
    formDialogVisible.value = false
    fetchData()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error?.message || '操作失败')
  }
}

watch(() => props.config.dataSource, loadCollectionInfo)
onMounted(loadCollectionInfo)
defineExpose({ reload: fetchData })
watch(collectionSlug, (slug) => { if (slug) fetchData() })
</script>

<template>
  <div v-if="preview" class="table-preview">
    <div class="table-preview-title">{{ title }}</div>
    <el-table :data="[]" size="small" border style="width:100%">
      <el-table-column type="index" label="#" width="50" />
      <el-table-column prop="col1" label="列1" />
      <el-table-column prop="col2" label="列2" />
    </el-table>
    <div class="table-preview-footer">
      <span class="text-muted">数据源: {{ config.dataSource || '未绑定' }}</span>
    </div>
  </div>

  <div v-else class="table-widget" :style="limitHeight ? { maxHeight: limitHeight + 'px', display: 'flex', flexDirection: 'column' } : {}">
    <div class="tw-header">
      <h3 class="tw-title">{{ title }}</h3>
      <div class="tw-toolbar">
        <el-input v-if="enableSearch" v-model="searchKeyword" placeholder="搜索..." style="width:220px"
          clearable @keyup.enter="fetchData" @clear="fetchData" />
        <el-select v-if="enableSort && fields.length > 0" v-model="sortField" placeholder="排序项" style="width:160px"
          clearable @change="fetchData">
          <el-option v-for="f in fields" :key="f.column_name||f.name" :label="f.name" :value="f.column_name||f.name" />
        </el-select>
        <el-button v-if="showActions" type="primary" :icon="Plus" @click="openCreate">新建</el-button>
      </div>
    </div>
    <div class="tw-scroll-area">
      <el-table v-loading="loading" :data="data" :stripe="props.config.stripe" :bordered="props.config.bordered" style="width:100%">
        <el-table-column type="index" label="#" width="55" />
        <el-table-column v-for="f in fields.filter((f: any) => visibleColumns.includes(f.column_name||f.name))"
          :key="f.column_name||f.name" :prop="f.column_name||f.name" :label="f.name" min-width="120" />
        <el-table-column v-if="visibleColumns.includes('created_at')" prop="created_at" label="创建时间" width="170">
          <template #default="{ row }">{{ formatSystemTime(row.created_at) }}</template>
        </el-table-column>
        <el-table-column v-if="visibleColumns.includes('updated_at')" prop="updated_at" label="更新时间" width="170">
          <template #default="{ row }">{{ formatSystemTime(row.updated_at) }}</template>
        </el-table-column>
        <el-table-column v-if="showActions" label="操作" width="140" fixed="right">
          <template #default="{ row }">
            <el-button link :icon="Edit" @click="openEdit(row)">编辑</el-button>
            <el-button link type="danger" :icon="Delete" @click="handleDelete(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </div>
    <div class="tw-pagination">
      <el-pagination v-model:current-page="page" v-model:page-size="pageSize" :total="total"
        :page-sizes="[10,20,50,100,200]" layout="total, sizes, prev, pager, next"
        @current-change="onPageChange" @size-change="onPageChange" />
    </div>

    <el-dialog v-model="formDialogVisible" :title="formDialogTitle" width="500px" destroy-on-close>
      <el-form v-if="fields.length > 0" label-width="100px">
        <el-form-item v-for="f in fields" :key="f.column_name||f.name" :label="f.name">
          <el-input v-model="formData[f.column_name||f.name]" :placeholder="'请输入'+f.name" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="formDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleFormSubmit">{{ editingId ? '保存' : '创建' }}</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.table-widget { width: 100%; height: 100%; background: #fff; border-radius: 8px; padding: 20px 24px; box-sizing: border-box; }
.tw-header { display: flex; align-items: center; justify-content: space-between; margin-bottom: 12px; flex-shrink: 0; }
.tw-scroll-area { flex: 1; overflow: auto; min-height: 0; }
.tw-title { margin: 0; font-size: 18px; font-weight: 600; }
.tw-toolbar { display: flex; gap: 8px; }
.tw-pagination { display: flex; justify-content: flex-end; padding-top: 10px; border-top: 1px solid #f0f0f0; flex-shrink: 0; }
.table-widget :deep(.el-table td .cell) { white-space: nowrap; }
.table-widget :deep(.el-table .el-button + .el-button) { margin-left: 4px; }

.table-preview { padding: 4px; }
.table-preview-title { font-size: 14px; font-weight: 600; margin-bottom: 6px; }
.table-preview-footer { margin-top: 6px; font-size: 11px; }
.text-muted { color: #8c8c8c; }
</style>
