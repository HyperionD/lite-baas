<script setup lang="ts">
import { ref, computed, watch, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus, Refresh, Delete, Edit, Search, Download, Collection, DataBoard } from '@element-plus/icons-vue'
import { useAuthStore } from '../stores/auth'
import {
  listCollections, createCollection, getCollection, updateCollection, deleteCollection,
  addField, updateField, deleteField,
  listData, createData, updateData as updateDataApi, deleteData as deleteDataApi,
  listDataSources, listDataSourceTables,
} from '../api'
import { formatTime } from '../utils/time'

// ============================================================
// 类型映射（用于字段标签颜色和图标展示）
// ============================================================
const fieldTypeMeta: Record<string, { label: string; color: string; bg: string }> = {
  text:    { label: '文本', color: '#6366F1', bg: '#EEF2FF' },
  integer: { label: '整数', color: '#059669', bg: '#ECFDF5' },
  real:    { label: '浮点', color: '#D97706', bg: '#FFFBEB' },
  boolean: { label: '布尔', color: '#DC2626', bg: '#FEF2F2' },
  time:    { label: '时间', color: '#0891B2', bg: '#ECFEFF' },
  blob:    { label: '二进制', color: '#6B7280', bg: '#F3F4F6' },
}

// ============================================================
// 集合管理
// ============================================================
const collections = ref<any[]>([])
const collectionsLoading = ref(false)
const activeCollectionId = ref<number | null>(null)
const dsList = ref<any[]>([])
const importDsId = ref<number | null>(null)
const importTables = ref<string[]>([])
const importLoadingTables = ref(false)
const importColumns = ref<any[]>([])
const importLoadingCols = ref(false)
const importAutoAddId = ref(true)
const importHasID = computed(() => importColumns.value.some((c: any) => c.Name?.toLowerCase() === 'id'))
const collectionSearch = ref('')

const filteredCollections = computed(() => {
  if (!collectionSearch.value) return collections.value
  const q = collectionSearch.value.toLowerCase()
  return collections.value.filter((c: any) =>
    c.table_name?.toLowerCase().includes(q) ||
    c.api_slug?.toLowerCase().includes(q) ||
    c.description?.toLowerCase().includes(q)
  )
})

const activeCollection = computed(() => {
  return collections.value.find(c => c.id === activeCollectionId.value) || null
})

async function fetchCollections() {
  collectionsLoading.value = true
  try {
    const res = await listCollections()
    collections.value = res.data || []
  } catch {
    ElMessage.error('获取数据表列表失败')
  } finally {
    collectionsLoading.value = false
  }
}

async function loadDs() {
  try {
    const res = await listDataSources()
    dsList.value = res.data || []
  } catch { /* ignore */ }
}

// ============================================================
// 创建集合
// ============================================================
const createDialogVisible = ref(false)
const createActiveStep = ref('basic')
const createForm = ref({
  table_name: '',
  api_slug: '',
  description: '',
  datasource_id: null as number | null,
  mode: 'create' as 'create'|'import',
  source_table: '',
  fields: [{ name: '', field_type: 'text', default_value: '' }] as any[],
})

function addFieldRow() {
  createForm.value.fields.push({ name: '', field_type: 'text', default_value: '' })
}

const typeDefaults: Record<string, string> = {
  text: '', integer: '0', real: '0.0',
  boolean: '0', time: '0', blob: '',
}

// 切换模式时清理相关状态
function onModeChange(mode: string) {
  createForm.value.mode = mode as 'create'|'import'
  if (mode === 'create') {
    importDsId.value = null
    importTables.value = []
    importColumns.value = []
    createForm.value.source_table = ''
    createForm.value.datasource_id = null
  } else {
    createForm.value.table_name = ''
    createForm.value.api_slug = ''
  }
}

function onFieldTypeChange(row: any) {
  row.default_value = typeDefaults[row.field_type] ?? ''
}
function onFieldAddTypeChange() {
  fieldAddForm.value.default_value = typeDefaults[fieldAddForm.value.field_type] ?? ''
}

function removeFieldRow(index: number) {
  createForm.value.fields.splice(index, 1)
}

async function handleCreateCollection() {
  try {
    if (createForm.value.mode === 'import') {
      await createCollection({
        table_name: createForm.value.source_table,
        api_slug: createForm.value.api_slug || createForm.value.source_table,
        description: createForm.value.description,
        datasource_id: createForm.value.datasource_id,
        mode: 'import',
        source_table: createForm.value.source_table,
        fields: [],
        auto_add_id: importAutoAddId.value,
      } as any)
    } else {
      await createCollection(createForm.value as any)
    }
    ElMessage.success('数据表创建成功')
    createDialogVisible.value = false
    resetCreateForm()
    fetchCollections()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error?.message || '创建失败')
  }
}

function handleCreateCollectionClick() {
  if (!useAuthStore().hasPermission('collection:write')) {
    ElMessage.warning('无权限：暂无数据表创建权限')
    return
  }
  createActiveStep.value = 'basic'
  createDialogVisible.value = true
}

function resetCreateForm() {
  createForm.value = {
    table_name: '', api_slug: '', description: '',
    datasource_id: null, mode: 'create', source_table: '',
    fields: [{ name: '', field_type: 'text', default_value: '' }],
  }
}

function onImported(payload: { datasource_id: number; source_table: string; auto_add_id?: boolean }) {
  createForm.value.datasource_id = payload.datasource_id
  createForm.value.source_table = payload.source_table
  if (payload.auto_add_id !== undefined) {
    importAutoAddId.value = payload.auto_add_id
  }
}

// 导入模式 - 选择数据源后加载表列表
async function onImportDsChange(dsId: number | null) {
  importDsId.value = dsId
  createForm.value.datasource_id = dsId
  if (!dsId) { importTables.value = []; importColumns.value = []; return }
  importLoadingTables.value = true
  try {
    const res = await listDataSourceTables(dsId)
    importTables.value = res.data || []
  } catch { importTables.value = [] }
  finally { importLoadingTables.value = false }
}

// 导入模式 - 选择表后自动填充表名、API 路径并预览字段
async function loadImportColumns(tableName: string) {
  if (!importDsId.value || !tableName) { importColumns.value = []; console.log('[debug] 无 importDsId 或 tableName'); return }
  importLoadingCols.value = true
  try {
    const res = await inspectTableColumns(importDsId.value, tableName)
    console.log('[debug] inspectTableColumns res:', res)
    importColumns.value = res.data || []
    console.log('[debug] importColumns.value:', importColumns.value)
    console.log('[debug] importHasID:', importHasID.value)
  } catch {
    importColumns.value = []
    console.error('[import] 加载列信息失败')
  } finally {
    importLoadingCols.value = false
  }
}

// 监听源表选择，自动加载列预览
watch(() => createForm.value.source_table, (tableName) => {
  if (!tableName) { importColumns.value = []; return }
  createForm.value.table_name = tableName
  if (!createForm.value.api_slug || createForm.value.api_slug === tableName) {
    createForm.value.api_slug = tableName
  }
  loadImportColumns(tableName)
})

// ============================================================
// 编辑集合
// ============================================================
const editDialogVisible = ref(false)
const editForm = ref({ api_slug: '', description: '' })
const editFields = ref<any[]>([])
const editingCollectionId = ref<number | null>(null)
const editNewField = ref({ name: '', field_type: 'text', default_value: '' })

function openEditDialog(col: any) {
  if (!useAuthStore().hasPermission('collection:write')) {
    ElMessage.warning('无权限：暂无数据表编辑权限')
    return
  }
  editingCollectionId.value = col.id
  activeCollectionId.value = col.id
  editForm.value = { api_slug: col.api_slug || '', description: col.description || '' }
  editFields.value = (col.fields || []).map((f: any) => ({ ...f }))
  editNewField.value = { name: '', field_type: 'text', default_value: '' }
  editDialogVisible.value = true
}

function onEditNewFieldTypeChange() {
  editNewField.value.default_value = typeDefaults[editNewField.value.field_type] ?? ''
}

async function handleAddFieldInEdit() {
  if (!editingCollectionId.value || !editNewField.value.name) return
  try {
    await addField(editingCollectionId.value, editNewField.value)
    ElMessage.success('字段已添加')
    await refreshActiveCollection()
    editFields.value = (activeCollection.value?.fields || []).map((f: any) => ({ ...f }))
    editNewField.value = { name: '', field_type: 'text', default_value: '' }
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error?.message || '添加字段失败')
  }
}

async function handleDeleteFieldInEdit(f: any) {
  if (!editingCollectionId.value) return
  try {
    await ElMessageBox.confirm(`确认删除字段「${f.name}」？将同时删除外部库中该列及数据，不可恢复。`, '危险操作', {
      type: 'warning', confirmButtonText: '确认删除', cancelButtonText: '取消',
    })
    await deleteField(editingCollectionId.value, f.id)
    ElMessage.success('字段已删除')
    editFields.value = editFields.value.filter(ef => ef.id !== f.id)
    await refreshActiveCollection()
  } catch { /* cancelled */ }
}

async function handleUpdateCollection() {
  if (!editingCollectionId.value) return
  try {
    await updateCollection(editingCollectionId.value, editForm.value)
    ElMessage.success('数据表更新成功')
    editDialogVisible.value = false
    fetchCollections()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error?.message || '更新失败')
  }
}

async function handleDeleteCollection(col: any) {
  if (!useAuthStore().hasPermission('collection:write')) {
    ElMessage.warning('无权限：暂无数据表删除权限')
    return
  }
  try {
    await ElMessageBox.confirm(`确定要删除数据表 "${col.table_name}" 吗？所有数据将丢失。`, '删除确认', {
      type: 'warning', confirmButtonText: '删除', cancelButtonText: '取消',
    })
    await deleteCollection(col.id)
    ElMessage.success('数据表已删除')
    if (activeCollectionId.value === col.id) {
      activeCollectionId.value = null
    }
    fetchCollections()
  } catch { /* cancelled */ }
}

function selectCollection(col: any) {
  activeCollectionId.value = col.id
  dataPage.value = 1
  dataSearchField.value = ''
  dataSearchQuery.value = ''
  selectedRows.value = []
  fetchData()
}

// ============================================================
// 字段管理
// ============================================================
const fieldAddDialogVisible = ref(false)
const fieldAddForm = ref({ name: '', field_type: 'text', default_value: '' })
const fieldEditDialogVisible = ref(false)
const fieldEditForm = ref({ name: '', default_value: '' })
const editingFieldId = ref<number | null>(null)

async function handleAddField() {
  if (!activeCollectionId.value) return
  try {
    await addField(activeCollectionId.value, fieldAddForm.value)
    ElMessage.success('字段已添加')
    fieldAddDialogVisible.value = false
    fieldAddForm.value = { name: '', field_type: 'text', default_value: '' }
    await refreshActiveCollection()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error?.message || '添加字段失败')
  }
}

function openFieldEdit(field: any) {
  editingFieldId.value = field.id
  fieldEditForm.value = { name: field.name, default_value: field.default_value || '' }
  fieldEditDialogVisible.value = true
}

async function handleUpdateField() {
  if (!editingFieldId.value || !activeCollectionId.value) return
  try {
    await updateField(activeCollectionId.value, editingFieldId.value, fieldEditForm.value)
    ElMessage.success('字段已更新')
    fieldEditDialogVisible.value = false
    refreshActiveCollection()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error?.message || '更新字段失败')
  }
}

async function handleDeleteField(fieldId: number) {
  if (!activeCollectionId.value) return
  try {
    await ElMessageBox.confirm('确认删除该字段？将同时删除外部库中该列及数据，不可恢复。', '危险操作', {
      type: 'warning', confirmButtonText: '确认删除', cancelButtonText: '取消',
    })
    await deleteField(activeCollectionId.value, fieldId)
    ElMessage.success('字段已删除')
    refreshActiveCollection()
  } catch { /* cancelled */ }
}

async function refreshActiveCollection() {
  if (!activeCollectionId.value) return
  try {
    const res = await getCollection(activeCollectionId.value)
    const idx = collections.value.findIndex(c => c.id === activeCollectionId.value)
    if (idx >= 0) collections.value[idx] = res.data
  } catch { /* ignore */ }
}

// ============================================================
// 数据浏览 - 搜索
// ============================================================
const dataRows = ref<any[]>([])
const dataTotal = ref(0)
const dataPage = ref(1)
const dataPageSize = ref(20)
const dataLoading = ref(false)
const dataSearchField = ref('')
const dataSearchQuery = ref('')

const apiSlug = computed(() => activeCollection.value?.api_slug || '')

// 所有可搜索字段（文本+整数+浮点+时间）
const searchableFields = computed(() => {
  if (!activeCollection.value?.fields) return []
  return activeCollection.value.fields.filter((f: any) =>
    ['text', 'integer', 'real', 'time'].includes(f.field_type)
  )
})

async function fetchData() {
  if (!activeCollection.value) return
  dataLoading.value = true
  try {
    const params: Record<string, any> = { page: dataPage.value, page_size: dataPageSize.value }
    if (dataSearchField.value && dataSearchQuery.value) {
      params[`${dataSearchField.value}__contains`] = dataSearchQuery.value
    } else if (dataSearchQuery.value && !dataSearchField.value) {
      // 未指定字段时，搜索第一个文本字段
      const firstStr = activeCollection.value.fields?.find((f: any) => f.field_type === 'text')
      if (firstStr) {
        params[`${firstStr.column_name}__contains`] = dataSearchQuery.value
      }
    }
    const res = await listData(apiSlug.value, params)
    dataRows.value = res.data || []
    dataTotal.value = res.meta?.total || 0
  } catch (e: any) {
    ElMessage.error('获取数据失败')
  } finally {
    dataLoading.value = false
  }
}

function onSearch() {
  dataPage.value = 1
  fetchData()
}

function onSearchClear() {
  dataSearchField.value = ''
  dataSearchQuery.value = ''
  dataPage.value = 1
  fetchData()
}

// ============================================================
// 行选择 + 批量操作
// ============================================================
const selectedRows = ref<number[]>([])

function handleSelectChange(selection: any[]) {
  selectedRows.value = selection.map((r: any) => r.id)
}

async function handleBatchDelete() {
  if (selectedRows.value.length === 0) return
  try {
    await ElMessageBox.confirm(
      `确定要删除选中的 ${selectedRows.value.length} 条记录吗？此操作不可恢复。`,
      '批量删除确认',
      { type: 'warning', confirmButtonText: '删除', cancelButtonText: '取消' }
    )
    for (const id of selectedRows.value) {
      await deleteDataApi(apiSlug.value, id)
    }
    ElMessage.success(`已删除 ${selectedRows.value.length} 条记录`)
    selectedRows.value = []
    fetchData()
  } catch { /* cancelled */ }
}

// ============================================================
// 数据导出 CSV
// ============================================================
function exportCSV() {
  if (!activeCollection.value || dataRows.value.length === 0) {
    ElMessage.warning('没有可导出的数据')
    return
  }
  const fields = activeCollection.value.fields || []
  const headers = ['ID', ...fields.map((f: any) => f.name), '创建时间', '更新时间']
  const rows = dataRows.value.map((row: any) => {
    return [
      row.id,
      ...fields.map((f: any) => {
        const val = row[f.column_name]
        if (f.field_type === 'time') return formatTimestamp(val)
        if (f.field_type === 'boolean') return val === 0 ? '否' : '是'
        return val ?? ''
      }),
      row.created_at || '',
      row.updated_at || '',
    ]
  })

  const csvContent = [
    headers.join(','),
    ...rows.map((r: any[]) => r.map(v => `"${String(v).replace(/"/g, '""')}"`).join(',')),
  ].join('\n')

  const blob = new Blob(['\uFEFF' + csvContent], { type: 'text/csv;charset=utf-8;' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `${activeCollection.value.table_name}_${new Date().toISOString().slice(0, 10)}.csv`
  a.click()
  URL.revokeObjectURL(url)
  ElMessage.success('数据已导出')
}

// ============================================================
// 数据 CRUD 对话框
// ============================================================
const dataDialogVisible = ref(false)
const dataDialogTitle = ref('创建记录')
const dataForm = ref<Record<string, any>>({})
const editingDataId = ref<number | null>(null)

function openCreateData() {
  editingDataId.value = null
  dataDialogTitle.value = '创建记录'
  dataForm.value = {}
  if (activeCollection.value?.fields) {
    const now = Math.floor(Date.now() / 1000)
    for (const f of activeCollection.value.fields) {
      if (f.field_type === 'time') {
        dataForm.value[f.column_name] = now
      }
    }
  }
  dataDialogVisible.value = true
}

function formatTimestamp(ts: any): string {
  if (ts === 0 || ts === null || ts === undefined) return ''
  if (typeof ts === 'number' || (typeof ts === 'string' && /^\d+$/.test(ts))) {
    const n = Number(ts)
    if (!n || isNaN(n)) return String(ts)
    const d = new Date(n * 1000)
    if (isNaN(d.getTime())) return String(ts)
    const pad = (n: number) => String(n).padStart(2, '0')
    const beijing = new Date(d.getTime() + 8 * 60 * 60 * 1000)
    return `${beijing.getUTCFullYear()}-${pad(beijing.getUTCMonth() + 1)}-${pad(beijing.getUTCDate())} ${pad(beijing.getUTCHours())}:${pad(beijing.getUTCMinutes())}:${pad(beijing.getUTCSeconds())}`
  }
  return formatTime(ts)
}

function timeFieldValue(columnName: string): any {
  const ts = dataForm.value[columnName]
  if (!ts || ts === 0) return null
  const n = typeof ts === 'string' ? parseInt(ts, 10) : Number(ts)
  if (!n || isNaN(n)) return null
  return n * 1000
}

function onTimeFieldChange(columnName: string, date: any) {
  dataForm.value[columnName] = date ? Math.floor(Number(date) / 1000) : 0
}

function openViewData(row: any) {
  editingDataId.value = row.id
  dataDialogTitle.value = '查看记录'
  dataForm.value = { ...row }
  dataDialogVisible.value = true
}

function openEditData(row: any) {
  editingDataId.value = row.id
  dataDialogTitle.value = '编辑记录'
  dataForm.value = { ...row }
  dataDialogVisible.value = true
}

async function handleSaveData() {
  if (!apiSlug.value) return
  try {
    const payload: Record<string, any> = {}
    for (const key of Object.keys(dataForm.value)) {
      if (!['id', 'created_at', 'updated_at'].includes(key)) {
        payload[key] = dataForm.value[key]
      }
    }

    if (editingDataId.value) {
      await updateDataApi(apiSlug.value, editingDataId.value, payload)
      ElMessage.success('记录已更新')
    } else {
      await createData(apiSlug.value, payload)
      ElMessage.success('记录已创建')
    }
    dataDialogVisible.value = false
    fetchData()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error?.message || '操作失败')
  }
}

async function handleDeleteData(id: number) {
  if (!apiSlug.value) return
  try {
    await ElMessageBox.confirm('确定要删除该记录吗？', '删除确认', {
      type: 'warning', confirmButtonText: '删除', cancelButtonText: '取消',
    })
    await deleteDataApi(apiSlug.value, id)
    ElMessage.success('记录已删除')
    fetchData()
  } catch { /* cancelled */ }
}

// ============================================================
// Schema & API Doc
// ============================================================
const schemaDialogVisible = ref(false)
const apiDocDialogVisible = ref(false)
const systemFields = [
  { name: 'id', column_name: 'id', field_type: 'integer', is_system: true },
  { name: '创建时间', column_name: 'created_at', field_type: 'datetime', is_system: true },
  { name: '更新时间', column_name: 'updated_at', field_type: 'datetime', is_system: true },
]

const dsMap = computed(() => {
  const map: Record<number, string> = {}
  for (const ds of dsList.value) {
    map[ds.id] = ds.name
  }
  return map
})

const queryParams = [
  { param: 'page', type: 'int', desc: '页码，从 1 开始（默认 1）' },
  { param: 'page_size', type: 'int', desc: '每页条数（默认 20，最大 100）' },
  { param: 'sort', type: 'string', desc: '排序字段，前缀 - 表示降序' },
  { param: '<field>__eq', type: 'any', desc: '等于' },
  { param: '<field>__neq', type: 'any', desc: '不等于' },
  { param: '<field>__gt', type: 'any', desc: '大于' },
  { param: '<field>__gte', type: 'any', desc: '大于等于' },
  { param: '<field>__lt', type: 'any', desc: '小于' },
  { param: '<field>__lte', type: 'any', desc: '小于等于' },
  { param: '<field>__contains', type: 'string', desc: '包含' },
  { param: '<field>__startswith', type: 'string', desc: '以...开头' },
  { param: '<field>__endswith', type: 'string', desc: '以...结尾' },
  { param: '<field>__in', type: 'string', desc: '在列表中（逗号分隔）' },
  { param: '<field>__isnull', type: 'bool', desc: '是否为空' },
]

const apiBaseURL = computed(() => `/api/v1/data/${apiSlug.value}`)

onMounted(() => {
  fetchCollections()
  loadDs()
})
</script>

<template>
  <div class="page-container">
    <div class="page-body">
    <div class="cm-body">
      <!-- ========== 左侧：集合列表 ========== -->
      <div class="cm-left">
        <div class="cm-left-header">
          <span class="cm-left-title">数据表</span>
          <div class="cm-left-actions">
            <el-button size="small" text :icon="Refresh" @click="fetchCollections" :loading="collectionsLoading" />
          </div>
        </div>
        <div class="cm-left-create">
          <el-button type="primary" :icon="Plus" @click="handleCreateCollectionClick" style="width:100%">创建数据表</el-button>
        </div>
        <!-- 集合搜索 -->
        <div class="cm-left-search">
          <el-input
            v-model="collectionSearch"
            placeholder="搜索数据表…"
            size="small"
            clearable
            :prefix-icon="Search"
          />
        </div>
        <el-scrollbar height="calc(100vh - 280px)">
          <div v-if="filteredCollections.length === 0 && !collectionsLoading" class="cm-empty">
            <template v-if="collectionSearch">未找到匹配的数据表</template>
            <template v-else>暂无数据表，点击上方按钮创建</template>
          </div>
          <div
            v-for="col in filteredCollections"
            :key="col.id"
            class="cm-col-item"
            :class="{ active: activeCollectionId === col.id }"
            @click="selectCollection(col)"
          >
            <div class="cm-col-name">{{ col.table_name }}</div>
            <div class="cm-col-meta">
              <span>{{ col.fields?.length || 0 }} 个字段</span>
              <span v-if="col.datasource_id" class="cm-col-ds">{{ dsMap[col.datasource_id] || '数据源' }}</span>
            </div>
            <div class="cm-col-actions">
              <el-button size="small" text :icon="Edit" @click.stop="openEditDialog(col)" />
              <el-button size="small" text type="danger" :icon="Delete" @click.stop="handleDeleteCollection(col)" />
            </div>
          </div>
        </el-scrollbar>
      </div>

      <!-- ========== 右侧：详情 + 数据 ========== -->
      <div class="cm-right">
        <template v-if="activeCollection">
          <!-- 表头信息 -->
          <div class="cm-detail-header">
            <div>
              <h3>{{ activeCollection.table_name }}</h3>
              <div class="cm-detail-meta">
                <span class="cm-api-slug">API: {{ apiBaseURL }}</span>
                <span v-if="activeCollection.datasource_id" class="cm-api-slug" style="margin-left:12px">
                  数据源: {{ dsMap[activeCollection.datasource_id] || '数据源#' + activeCollection.datasource_id }}
                </span>
              </div>
            </div>
            <div class="cm-detail-actions">
              <el-button size="small" @click="schemaDialogVisible = true">结构</el-button>
              <el-button size="small" @click="apiDocDialogVisible = true">API</el-button>
              <el-button size="small" :icon="Plus" @click="fieldAddDialogVisible = true">添加字段</el-button>
            </div>
          </div>

          <!-- 字段标签 -->
          <div class="cm-field-list">
            <el-tag
              v-for="f in activeCollection.fields"
              :key="f.id"
              size="small"
              :style="{
                cursor:'pointer', margin:'2px',
                background: fieldTypeMeta[f.field_type]?.bg || '#F3F4F6',
                borderColor: fieldTypeMeta[f.field_type]?.color || '#D1D5DB',
                color: fieldTypeMeta[f.field_type]?.color || '#374151'
              }"
              @click="openFieldEdit(f)"
            >
              {{ f.name }}
              <span style="opacity:0.6;margin-left:2px">{{ fieldTypeMeta[f.field_type]?.label || f.field_type }}</span>
            </el-tag>
            <el-tag v-for="f in systemFields" :key="f.column_name" size="small" type="info" style="margin:2px">
              {{ f.name }}
            </el-tag>
          </div>

          <!-- 数据操作栏 -->
          <div class="cm-data-toolbar">
            <div class="cm-search-group">
              <el-select
                v-model="dataSearchField"
                placeholder="字段"
                size="small"
                clearable
                style="width:140px"
                @change="onSearch"
              >
                <el-option
                  v-for="f in searchableFields"
                  :key="f.column_name"
                  :label="f.name"
                  :value="f.column_name"
                />
              </el-select>
              <el-input
                v-model="dataSearchQuery"
                :placeholder="dataSearchField ? '搜索 ' + (searchableFields.find(f=>f.column_name===dataSearchField)?.name || '') : '搜索…'"
                size="small"
                style="width:200px"
                clearable
                @keyup.enter="onSearch"
                @clear="onSearchClear"
              >
                <template #prefix><el-icon><Search /></el-icon></template>
              </el-input>
            </div>
            <div class="cm-toolbar-actions">
              <el-button v-if="selectedRows.length > 0" size="small" type="danger" :icon="Delete" @click="handleBatchDelete">
                删除 {{ selectedRows.length }} 项
              </el-button>
              <el-button size="small" :icon="Download" @click="exportCSV" :disabled="dataRows.length === 0">
                导出 CSV
              </el-button>
              <el-button size="small" :icon="Refresh" @click="fetchData" :loading="dataLoading" />
              <el-button size="small" type="primary" :icon="Plus" @click="openCreateData">创建</el-button>
            </div>
          </div>

          <!-- 数据表格 -->
          <el-table
            v-loading="dataLoading"
            :data="dataRows"
            stripe border size="small"
            style="flex:1;min-height:0"
            max-height="calc(100vh - 400px)"
            @selection-change="handleSelectChange"
          >
            <el-table-column type="selection" width="40" />
            <el-table-column type="index" width="45" label="#" />
            <el-table-column v-for="f in activeCollection.fields" :key="f.id" :label="f.name" min-width="120">
              <template #default="{ row }">
                <span v-if="f.field_type === 'time'">{{ formatTimestamp(row[f.column_name]) }}</span>
                <span v-else-if="f.field_type === 'boolean'">{{ row[f.column_name] === 0 ? '否' : '是' }}</span>
                <span v-else>{{ row[f.column_name] }}</span>
              </template>
            </el-table-column>
            <el-table-column label="创建时间" width="150">
              <template #default="{ row }">{{ formatTimestamp(row.created_at) }}</template>
            </el-table-column>
            <el-table-column label="操作" width="150" fixed="right">
              <template #default="{ row }">
                <el-button size="small" link @click="openViewData(row)">查看</el-button>
                <el-button size="small" link @click="openEditData(row)">编辑</el-button>
                <el-button size="small" link type="danger" @click="handleDeleteData(row.id)">删除</el-button>
              </template>
            </el-table-column>
          </el-table>

          <!-- 分页 + 总数 -->
          <div class="cm-pagination">
            <span class="cm-total-label">共 {{ dataTotal }} 条</span>
            <el-pagination
              v-model:current-page="dataPage"
              v-model:page-size="dataPageSize"
              :total="dataTotal"
              :page-sizes="[10, 20, 50, 100]"
              layout="sizes, prev, pager, next"
              small
              @change="fetchData"
            />
          </div>
        </template>

        <!-- 未选择集合 - 空状态引导 -->
        <div v-else class="cm-no-selection">
          <div class="cm-no-selection-icon">
            <el-icon :size="48" color="#D6D3D1"><Collection /></el-icon>
          </div>
          <h3>选择一个数据表</h3>
          <p>从左侧列表选择一个数据表，查看和编辑数据</p>
          <el-button type="primary" :icon="Plus" @click="handleCreateCollectionClick">创建新数据表</el-button>
        </div>
      </div>
    </div>

    <!-- ========== 创建集合对话框（两步） ========== -->
    <el-dialog v-model="createDialogVisible" title="创建数据表" width="600px" destroy-on-close>
      <el-steps :active="createActiveStep === 'basic' ? 0 : 1" simple style="margin-bottom:20px">
        <el-step title="基本信息" />
        <el-step :title="createForm.mode === 'import' ? '选择源表' : '字段定义'" />
      </el-steps>

      <!-- 步骤1: 基本信息 -->
      <template v-if="createActiveStep === 'basic'">
        <el-form label-width="100px">
          <el-form-item label="模式">
            <el-radio-group :model-value="createForm.mode" @change="onModeChange">
              <el-radio value="create">新建表</el-radio>
              <el-radio value="import">导入已有表</el-radio>
            </el-radio-group>
          </el-form-item>
          <template v-if="createForm.mode === 'create'">
            <el-form-item label="表名" required>
              <el-input v-model="createForm.table_name" maxlength="128" placeholder="支持中文，如：用户表" />
            </el-form-item>
            <el-form-item label="API路径">
              <el-input v-model="createForm.api_slug" maxlength="128" placeholder="默认同表名" />
            </el-form-item>
            <el-form-item label="描述">
              <el-input v-model="createForm.description" type="textarea" :rows="2" />
            </el-form-item>
          </template>
          <template v-else>
            <el-form-item label="数据源">
              <el-select v-model="createForm.datasource_id" clearable placeholder="选择数据源" style="width:100%" @change="onImportDsChange">
                <el-option v-for="s in dsList" :key="s.id" :label="s.name + ' (' + s.driver + ')'" :value="s.id" />
              </el-select>
            </el-form-item>
            <el-alert type="info" :closable="false" show-icon>
              <template #title>选择数据源后，下一步选择要导入的表，表名将自动填充</template>
            </el-alert>
          </template>
        </el-form>
      </template>

      <!-- 步骤2: 字段定义 / 导入 -->
      <template v-if="createActiveStep === 'fields'">
        <template v-if="createForm.mode === 'import'">
          <el-form label-width="100px">
            <el-form-item label="数据源">
              <el-select v-model="importDsId" placeholder="选择外部数据源" filterable style="width:100%" @change="onImportDsChange">
                <el-option v-for="s in dsList" :key="s.id" :label="s.name + ' (' + s.driver + ')'" :value="s.id" />
              </el-select>
            </el-form-item>
            <el-form-item label="源表">
              <el-select v-model="createForm.source_table" placeholder="选择要导入的表" filterable style="width:100%" :loading="importLoadingTables" :disabled="!importDsId">
                <el-option v-for="t in importTables" :key="t" :label="t" :value="t" />
              </el-select>
            </el-form-item>
            <el-form-item label="表名">
              <el-input v-model="createForm.table_name" disabled placeholder="自动填充自源表名" />
              <div style="font-size:11px;color:var(--baas-text-muted);margin-top:4px">表名和 API 路径已自动填充，可在上一步修改</div>
            </el-form-item>
            <el-form-item label="字段预览" v-if="importColumns.length > 0">
              <el-table :data="importColumns" border size="small" max-height="180px" style="width:100%">
                <el-table-column prop="Name" label="列名" min-width="120" />
                <el-table-column prop="DataType" label="类型" width="130" />
                <el-table-column prop="logical_type" label="逻辑类型" width="100" />
                <el-table-column label="可空" width="60">
                  <template #default="{ row }">{{ row.IsNullable ? '是' : '否' }}</template>
                </el-table-column>
              </el-table>
            </el-form-item>
            <el-form-item v-if="importColumns.length > 0 && !importHasID">
              <el-alert :closable="false" type="warning" show-icon style="margin-bottom:8px">
                <template #title>源表缺少 id 主键列，编辑和删除功能不可用</template>
              </el-alert>
              <el-checkbox v-model="importAutoAddId">
                自动添加 id 列作为主键（建议启用）
              </el-checkbox>
            </el-form-item>
          </el-form>
        </template>
        <template v-else>
          <el-form label-width="100px">
            <el-form-item label="字段定义">
              <div style="width:100%">
                <div v-for="(f, i) in createForm.fields" :key="i" style="display:flex;gap:8px;margin-bottom:4px">
                  <el-input v-model="f.name" placeholder="字段名" size="small" style="flex:2" />
                  <el-select v-model="f.field_type" size="small" style="flex:1" @change="onFieldTypeChange(f)">
                    <el-option label="文本" value="text" />
                    <el-option label="整数" value="integer" />
                    <el-option label="浮点数" value="real" />
                    <el-option label="布尔" value="boolean" />
                    <el-option label="时间" value="time" />
                    <el-option label="二进制" value="blob" />
                  </el-select>
                  <el-input v-model="f.default_value" placeholder="默认值" size="small" style="flex:1" />
                  <el-button size="small" text type="danger" @click="removeFieldRow(i)" :disabled="createForm.fields.length <= 1">×</el-button>
                </div>
                <el-button size="small" text @click="addFieldRow">+ 添加字段</el-button>
              </div>
            </el-form-item>
          </el-form>
        </template>
      </template>


      <template #footer>
        <el-button @click="createDialogVisible = false">取消</el-button>
        <el-button v-if="createActiveStep === 'fields'" @click="createActiveStep = 'basic'">上一步</el-button>
        <el-button v-if="createActiveStep === 'basic'" type="primary" @click="createActiveStep = 'fields'" :disabled="createForm.mode === 'create' ? !createForm.table_name : !createForm.datasource_id">
          下一步
        </el-button>
        <el-button v-if="createActiveStep === 'fields'" type="primary" @click="handleCreateCollection">
          创建
        </el-button>
      </template>
    </el-dialog>

    <!-- 编辑集合对话框 -->
    <el-dialog v-model="editDialogVisible" title="编辑数据表" width="580px" destroy-on-close>
      <el-form label-width="100px">
        <el-form-item label="API路径">
          <el-input v-model="editForm.api_slug" maxlength="128" />
        </el-form-item>
        <el-form-item label="描述">
          <el-input v-model="editForm.description" type="textarea" :rows="2" />
        </el-form-item>
        <el-form-item label="字段管理">
          <div style="width:100%">
            <div v-for="(f, i) in editFields" :key="i" style="display:flex;gap:8px;margin-bottom:4px;align-items:center">
              <span style="flex:2;font-size:13px">{{ f.name }}</span>
              <el-tag size="small" :style="{
                background: fieldTypeMeta[f.field_type]?.bg || '#F3F4F6',
                borderColor: fieldTypeMeta[f.field_type]?.color || '#D1D5DB',
                color: fieldTypeMeta[f.field_type]?.color || '#374151'
              }">{{ fieldTypeMeta[f.field_type]?.label || f.field_type }}</el-tag>
              <span style="font-size:12px;color:#A8A29E;flex:1;text-align:right">{{ f.default_value || '类型默认' }}</span>
              <el-button size="small" text type="danger" @click="handleDeleteFieldInEdit(f)">删除</el-button>
            </div>
            <div style="display:flex;gap:8px;margin-top:12px;padding-top:12px;border-top:1px dashed var(--baas-border-light)">
              <el-input v-model="editNewField.name" placeholder="字段名" size="small" style="flex:2" />
              <el-select v-model="editNewField.field_type" size="small" style="flex:1" @change="onEditNewFieldTypeChange">
                <el-option label="文本" value="text" />
                <el-option label="整数" value="integer" />
                <el-option label="浮点数" value="real" />
                <el-option label="布尔" value="boolean" />
                <el-option label="时间" value="time" />
                <el-option label="二进制" value="blob" />
              </el-select>
              <el-input v-model="editNewField.default_value" placeholder="默认值" size="small" style="flex:1" />
              <el-button size="small" type="primary" :disabled="!editNewField.name" @click="handleAddFieldInEdit">添加</el-button>
            </div>
          </div>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="editDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleUpdateCollection">保存</el-button>
      </template>
    </el-dialog>

    <!-- 添加字段对话框 -->
    <el-dialog v-model="fieldAddDialogVisible" title="添加字段" width="480px" destroy-on-close>
      <el-form label-width="80px">
        <el-form-item label="字段名" required>
          <el-input v-model="fieldAddForm.name" placeholder="如：姓名" />
        </el-form-item>
        <el-form-item label="类型" required>
          <el-select v-model="fieldAddForm.field_type" style="width:100%" @change="onFieldAddTypeChange">
            <el-option v-for="(meta, key) in fieldTypeMeta" :key="key" :label="meta.label" :value="key" />
          </el-select>
        </el-form-item>
        <el-form-item label="默认值">
          <el-input v-model="fieldAddForm.default_value" placeholder="留空使用类型默认值" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="fieldAddDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleAddField" :disabled="!fieldAddForm.name">添加</el-button>
      </template>
    </el-dialog>

    <!-- 编辑字段对话框 -->
    <el-dialog v-model="fieldEditDialogVisible" title="编辑字段" width="480px" destroy-on-close>
      <el-form label-width="80px">
        <el-form-item label="字段名">
          <el-input v-model="fieldEditForm.name" />
        </el-form-item>
        <el-form-item label="默认值">
          <el-input v-model="fieldEditForm.default_value" placeholder="留空使用类型默认值" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="fieldEditDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleUpdateField">保存</el-button>
        <el-button v-if="editingFieldId" type="danger" @click="handleDeleteField(editingFieldId!)">删除字段</el-button>
      </template>
    </el-dialog>

    <!-- Schema 对话框 -->
    <el-dialog v-model="schemaDialogVisible" title="数据表 Schema" width="560px">
      <template v-if="activeCollection">
        <h4>自定义字段</h4>
        <el-table :data="activeCollection.fields" size="small" stripe>
          <el-table-column prop="name" label="字段名" />
          <el-table-column prop="column_name" label="列名" />
          <el-table-column label="类型" width="100">
            <template #default="{ row }">
              <el-tag size="small" :style="{
                background: fieldTypeMeta[row.field_type]?.bg || '#F3F4F6',
                borderColor: fieldTypeMeta[row.field_type]?.color || '#D1D5DB',
                color: fieldTypeMeta[row.field_type]?.color || '#374151'
              }">{{ fieldTypeMeta[row.field_type]?.label || row.field_type }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="default_value" label="默认值" width="100">
            <template #default="{ row }">{{ row.default_value || '—' }}</template>
          </el-table-column>
        </el-table>
        <h4 style="margin-top:16px">系统字段</h4>
        <el-table :data="systemFields" size="small" stripe>
          <el-table-column prop="name" label="字段名" />
          <el-table-column prop="column_name" label="列名" />
          <el-table-column label="类型" width="100">
            <template #default="{ row }">
              <el-tag size="small" type="info">{{ row.field_type }}</el-tag>
            </template>
          </el-table-column>
        </el-table>
      </template>
    </el-dialog>

    <!-- API 文档对话框 -->
    <el-dialog v-model="apiDocDialogVisible" title="API 接口文档" width="580px">
      <template v-if="activeCollection">
        <div class="api-doc">
          <h4 style="margin-top:0">认证方式</h4>
          <div class="api-auth-info">
            <p>所有 API 均需在请求头中携带 JWT Token：</p>
            <div class="api-example"><code>Authorization: Bearer &lt;token&gt;</code></div>
            <p style="margin-top:8px">获取 Token（默认管理员账号）：</p>
            <div class="api-endpoint" style="border:none;padding:4px 0">
              <span class="api-method api-method-post">POST</span>
              <code>/api/v1/auth/login</code>
            </div>
            <div class="api-example">
              <code>curl -X POST http://localhost:8080/api/v1/auth/login \</code><br>
              <code>  -H 'Content-Type: application/json' \</code><br>
              <code>  -d '{"username":"admin","password":"admin123"}'</code>
            </div>
            <p style="margin-top:8px;font-size:12px;color:var(--baas-text-muted)">
              响应中的 <code>data.token</code> 即为 Bearer Token
            </p>
          </div>

          <h4 style="margin-top:20px">数据 CRUD 接口</h4>
          <div class="api-endpoint">
            <span class="api-method api-method-get">GET</span>
            <code>/api/v1/data/{{ activeCollection.api_slug }}</code>
            <span class="api-desc">列表查询</span>
          </div>
          <div class="api-endpoint">
            <span class="api-method api-method-post">POST</span>
            <code>/api/v1/data/{{ activeCollection.api_slug }}</code>
            <span class="api-desc">创建记录</span>
          </div>
          <div class="api-endpoint">
            <span class="api-method api-method-get">GET</span>
            <code>/api/v1/data/{{ activeCollection.api_slug }}/:id</code>
            <span class="api-desc">获取单条</span>
          </div>
          <div class="api-endpoint">
            <span class="api-method api-method-put">PUT</span>
            <code>/api/v1/data/{{ activeCollection.api_slug }}/:id</code>
            <span class="api-desc">更新</span>
          </div>
          <div class="api-endpoint">
            <span class="api-method api-method-delete">DELETE</span>
            <code>/api/v1/data/{{ activeCollection.api_slug }}/:id</code>
            <span class="api-desc">删除</span>
          </div>

          <h4 style="margin-top:20px">查询参数</h4>
          <el-table :data="queryParams" size="small" stripe>
            <el-table-column prop="param" label="参数" width="160" />
            <el-table-column prop="type" label="类型" width="80" />
            <el-table-column prop="desc" label="说明" />
          </el-table>

          <h4 style="margin-top:16px">字段过滤示例</h4>
          <div class="api-example">
            <code>?title__contains=hello&amp;price__gte=10&amp;sort=-created_at&amp;page=1&amp;page_size=20</code>
          </div>
        </div>
      </template>
    </el-dialog>

    <!-- 数据 CRUD 对话框 -->
    <el-dialog v-model="dataDialogVisible" :title="dataDialogTitle" width="520px" destroy-on-close>
      <el-form v-if="activeCollection" label-width="100px">
        <el-form-item v-for="f in activeCollection.fields" :key="f.id" :label="f.name + (f.required ? ' *' : '')">
          <template v-if="f.field_type === 'time'">
            <el-date-picker
              v-if="dataDialogTitle !== '查看记录'"
              :model-value="timeFieldValue(f.column_name)"
              type="datetime"
              placeholder="选择时间"
              format="YYYY-MM-DD HH:mm:ss"
              value-format="x"
              style="width:100%"
              @update:model-value="(v: any) => onTimeFieldChange(f.column_name, v)"
            />
            <el-input v-else :model-value="formatTimestamp(dataForm[f.column_name])" disabled />
          </template>
          <template v-else-if="f.field_type === 'boolean'">
            <el-select v-model="dataForm[f.column_name]" :disabled="dataDialogTitle === '查看记录'" style="width:100%">
              <el-option label="是" :value="1" />
              <el-option label="否" :value="0" />
            </el-select>
          </template>
          <el-input v-else v-model="dataForm[f.column_name]"
            :disabled="dataDialogTitle === '查看记录'"
            :placeholder="dataDialogTitle === '查看记录' ? '' : '请输入' + f.name" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dataDialogVisible = false">取消</el-button>
        <el-button v-if="dataDialogTitle !== '查看记录'" type="primary" @click="handleSaveData">
          {{ editingDataId ? '保存' : '创建' }}
        </el-button>
      </template>
    </el-dialog>
    </div>
  </div>
</template>

<style scoped>
.cm-body {
  display: flex;
  gap: 16px;
  flex: 1;
  min-height: 0;
}

/* ============================================================
   左侧面板
   ============================================================ */
.cm-left {
  width: 260px;
  flex-shrink: 0;
  border: 1px solid var(--baas-border);
  border-radius: var(--baas-radius-lg);
  background: var(--baas-bg-card);
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.cm-left-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 10px 12px;
  border-bottom: 1px solid var(--baas-border-light);
  font-weight: 600;
  font-size: 13px;
  color: var(--baas-text-primary);
}

.cm-left-create {
  padding: 8px;
  border-bottom: 1px solid var(--baas-border-light);
}

.cm-left-search {
  padding: 8px;
  border-bottom: 1px solid var(--baas-border-light);
}

.cm-col-item {
  padding: 10px 12px;
  cursor: pointer;
  border-bottom: 1px solid var(--baas-border-light);
  transition: background 0.12s;
  position: relative;
  color: var(--baas-text-secondary);
}

.cm-col-item:hover { background: var(--baas-bg-hover); }
.cm-col-item.active { background: var(--baas-accent-subtle); color: var(--baas-accent); }

.cm-col-name { font-weight: 500; font-size: 13.5px; }
.cm-col-meta { font-size: 11.5px; color: var(--baas-text-muted); margin-top: 2px; display: flex; gap: 8px; }

.cm-col-ds {
  color: var(--baas-accent-cyan, #06B6D4);
  opacity: 0.7;
}

.cm-col-actions {
  position: absolute;
  right: 6px;
  top: 50%;
  transform: translateY(-50%);
  display: none;
}

.cm-col-item:hover .cm-col-actions { display: flex; }

.cm-empty {
  padding: 32px 16px;
  text-align: center;
  color: var(--baas-text-muted);
  font-size: 13px;
}

/* ============================================================
   右侧面板
   ============================================================ */
.cm-right {
  flex: 1;
  display: flex;
  flex-direction: column;
  min-width: 0;
  border: 1px solid var(--baas-border);
  border-radius: var(--baas-radius-lg);
  background: var(--baas-bg-card);
  padding: 20px;
  overflow: hidden;
}

/* ---- 表头 ---- */
.cm-detail-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 10px;
}

.cm-detail-header h3 { margin: 0; font-size: 17px; color: var(--baas-text-primary); }

.cm-detail-meta { margin-top: 2px; }

.cm-api-slug {
  font-size: 11.5px;
  color: var(--baas-text-muted);
  font-family: var(--baas-code-font);
}

.cm-detail-actions {
  display: flex;
  gap: 6px;
  flex-shrink: 0;
}

/* ---- 字段标签 ---- */
.cm-field-list {
  margin-bottom: 10px;
  display: flex;
  flex-wrap: wrap;
  gap: 2px;
}

/* ---- 数据操作栏 ---- */
.cm-data-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 8px;
  gap: 8px;
  flex-wrap: wrap;
}

.cm-search-group {
  display: flex;
  align-items: center;
  gap: 6px;
}

.cm-toolbar-actions {
  display: flex;
  align-items: center;
  gap: 6px;
}

/* ---- 分页 ---- */
.cm-pagination {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding-top: 8px;
  flex-shrink: 0;
}

.cm-total-label {
  font-size: 12px;
  color: var(--baas-text-muted);
}

/* ---- 空状态 ---- */
.cm-no-selection {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  color: var(--baas-text-muted);
  gap: 8px;
}

.cm-no-selection h3 {
  margin: 0;
  color: var(--baas-text-primary);
  font-size: 17px;
}

.cm-no-selection p {
  font-size: 13.5px;
  margin: 0 0 12px;
}

/* ---- API 文档 ---- */
.api-doc { font-size: 14px; }
.api-endpoint {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px 0;
  border-bottom: 1px solid var(--baas-border-light);
}
.api-endpoint:last-child { border-bottom: none; }
.api-method {
  display: inline-block;
  width: 64px;
  padding: 2px 8px;
  border-radius: 6px;
  text-align: center;
  font-weight: 700;
  font-size: 11px;
  color: #fff;
  letter-spacing: 0.02em;
}
.api-method-get { background: #059669; }
.api-method-post { background: var(--baas-accent, #6366F1); }
.api-method-put { background: #D97706; }
.api-method-delete { background: #DC2626; }
.api-endpoint code { flex: 1; font-size: 13px; color: var(--baas-text-primary); font-weight: 500; }
.api-desc { font-size: 12px; color: var(--baas-text-secondary); }
.api-example {
  background: rgba(255, 255, 255, 0.03);
  padding: 10px 14px;
  border-radius: 8px;
  margin-top: 6px;
  border: 1px solid var(--baas-border-light);
}
.api-example code { font-size: 12.5px; word-break: break-all; }
</style>
