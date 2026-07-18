<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus, Refresh, Delete, Edit, Search } from '@element-plus/icons-vue'
import ImportCollectionDialog from '../components/ImportCollectionDialog.vue'
import { useAuthStore } from '../stores/auth'
import {
  listCollections, createCollection, getCollection, updateCollection, deleteCollection,
  addField, updateField, deleteField,
  listData, createData, updateData as updateDataApi, deleteData as deleteDataApi,
  listDataSources,
} from '../api'
import { formatTime } from '../utils/time'

// ===== 集合管理 =====
const collections = ref<any[]>([])
const collectionsLoading = ref(false)
const activeCollectionId = ref<number | null>(null)
const dsList = ref<any[]>([])
const importVisible = ref(false)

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

// ===== 创建集合对话框 =====
const createDialogVisible = ref(false)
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
  createDialogVisible.value = true
}

function resetCreateForm() {
  createForm.value = {
    table_name: '', api_slug: '', description: '',
    datasource_id: null, mode: 'create', source_table: '',
    fields: [{ name: '', field_type: 'text', default_value: '' }],
  }
}

function onImported(payload: { datasource_id: number; source_table: string }) {
  createForm.value.datasource_id = payload.datasource_id
  createForm.value.source_table = payload.source_table
}

// ===== 编辑集合对话框 =====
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
  activeCollectionId.value = col.id  // 确保选中该集合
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
    // 刷新字段列表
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
  fetchData()
}

// ===== 字段管理 =====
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

// ===== 数据浏览 =====
const dataRows = ref<any[]>([])
const dataTotal = ref(0)
const dataPage = ref(1)
const dataPageSize = ref(20)
const dataLoading = ref(false)
const dataSearch = ref('')

const apiSlug = computed(() => activeCollection.value?.api_slug || '')

async function fetchData() {
  if (!activeCollection.value) return
  dataLoading.value = true
  try {
    const params: Record<string, any> = { page: dataPage.value, page_size: dataPageSize.value }
    if (dataSearch.value) {
      // 对第一个字符串类型字段做模糊搜索
      const firstStr = activeCollection.value.fields?.find((f: any) => f.field_type === 'text')
      if (firstStr) {
        params[`${firstStr.column_name}__contains`] = dataSearch.value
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

// ===== 数据 CRUD 对话框 =====
const dataDialogVisible = ref(false)
const dataDialogTitle = ref('创建记录')
const dataForm = ref<Record<string, any>>({})
const editingDataId = ref<number | null>(null)

function openCreateData() {
  editingDataId.value = null
  dataDialogTitle.value = '创建记录'
  dataForm.value = {}
  // 时间字段默认值为当前时间戳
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

// 时间戳格式化（支持 Unix 秒时间戳或 ISO 字符串）
function formatTimestamp(ts: any): string {
  if (ts === 0 || ts === null || ts === undefined) return ''
  // Unix 秒时间戳
  if (typeof ts === 'number' || (typeof ts === 'string' && /^\d+$/.test(ts))) {
    const n = Number(ts)
    if (!n || isNaN(n)) return String(ts)
    const d = new Date(n * 1000)
    if (isNaN(d.getTime())) return String(ts)
    const pad = (n: number) => String(n).padStart(2, '0')
    const beijing = new Date(d.getTime() + 8 * 60 * 60 * 1000)
    return `${beijing.getUTCFullYear()}-${pad(beijing.getUTCMonth() + 1)}-${pad(beijing.getUTCDate())} ${pad(beijing.getUTCHours())}:${pad(beijing.getUTCMinutes())}:${pad(beijing.getUTCSeconds())}`
  }
  // ISO 字符串
  return formatTime(ts)
}

function timeFieldValue(columnName: string): any {
  const ts = dataForm.value[columnName]
  if (!ts || ts === 0) return null
  const n = typeof ts === 'string' ? parseInt(ts, 10) : Number(ts)
  if (!n || isNaN(n)) return null
  // el-date-picker with value-format="x" expects milliseconds
  return n * 1000
}

function onTimeFieldChange(columnName: string, date: any) {
  // el-date-picker with value-format="x" returns Unix milliseconds or null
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
    // 过滤掉系统字段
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

// ===== Schema 信息 =====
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
  { param: 'sort', type: 'string', desc: '排序字段，前缀 - 表示降序，如 -created_at' },
  { param: '<field>__eq', type: 'any', desc: '等于' },
  { param: '<field>__neq', type: 'any', desc: '不等于' },
  { param: '<field>__gt', type: 'any', desc: '大于' },
  { param: '<field>__gte', type: 'any', desc: '大于等于' },
  { param: '<field>__lt', type: 'any', desc: '小于' },
  { param: '<field>__lte', type: 'any', desc: '小于等于' },
  { param: '<field>__contains', type: 'string', desc: '包含（LIKE %%val%%）' },
  { param: '<field>__startswith', type: 'string', desc: '以...开头' },
  { param: '<field>__endswith', type: 'string', desc: '以...结尾' },
  { param: '<field>__in', type: 'string', desc: '在列表中（逗号分隔）' },
  { param: '<field>__isnull', type: 'bool', desc: '是否为空' },
]

const apiBaseURL = computed(() => {
  return `/api/v1/data/${apiSlug.value}`
})

onMounted(() => {
  fetchCollections()
  loadDs()
})
</script>

<template>
  <div class="page-container">
    <div class="page-header">
      <el-button type="primary" :icon="Plus" @click="handleCreateCollectionClick">创建数据表</el-button>
    </div>
    <div class="page-body">
    <div class="cm-body">
      <!-- 左侧：集合列表 -->
      <div class="cm-left">
        <div class="cm-left-header">
          <span class="cm-left-title">数据表列表</span>
          <el-button size="small" text :icon="Refresh" @click="fetchCollections" :loading="collectionsLoading" />
        </div>
        <el-scrollbar height="calc(100vh - 200px)">
          <div v-if="!collections.length && !collectionsLoading" class="cm-empty">暂无数据表，点击上方按钮创建</div>
          <div
            v-for="col in collections"
            :key="col.id"
            class="cm-col-item"
            :class="{ active: activeCollectionId === col.id }"
            @click="selectCollection(col)"
          >
            <div class="cm-col-name">{{ col.table_name }}</div>
            <div class="cm-col-meta">{{ col.fields?.length || 0 }} 个字段</div>
            <div class="cm-col-meta" v-if="col.datasource_id" style="font-size:11px;color:#74b9ff">
              {{ dsMap[col.datasource_id] || '数据源#' + col.datasource_id }}
            </div>
            <div class="cm-col-actions">
              <el-button size="small" text :icon="Edit" @click.stop="openEditDialog(col)" />
              <el-button size="small" text type="danger" :icon="Delete" @click.stop="handleDeleteCollection(col)" />
            </div>
          </div>
        </el-scrollbar>
      </div>

      <!-- 右侧：详情 + 数据 -->
      <div class="cm-right">
        <template v-if="activeCollection">
          <div class="cm-detail-header">
            <div>
              <h3>{{ activeCollection.table_name }}</h3>
              <span class="cm-api-slug">API: {{ apiBaseURL }}</span>
              <span v-if="activeCollection.datasource_id" class="cm-api-slug" style="margin-left:12px">
                数据源: {{ dsMap[activeCollection.datasource_id] || '数据源#' + activeCollection.datasource_id }}
              </span>
            </div>
            <div style="display:flex;gap:8px">
              <el-button size="small" @click="schemaDialogVisible = true">Schema</el-button>
              <el-button size="small" @click="apiDocDialogVisible = true">API 文档</el-button>
              <el-button size="small" @click="fieldAddDialogVisible = true" :icon="Plus">添加字段</el-button>
            </div>
          </div>

          <!-- 字段列表 -->
          <div class="cm-field-list">
            <el-tag v-for="f in activeCollection.fields" :key="f.id" size="small" style="margin:2px;cursor:pointer"
              @click="openFieldEdit(f)">
              {{ f.name }} <span style="color:#8c8c8c">({{ f.field_type }})</span>
            </el-tag>
            <el-tag v-for="f in systemFields" :key="f.column_name" size="small" type="info" style="margin:2px">
              {{ f.name }} (系统)
            </el-tag>
          </div>

          <!-- 数据操作栏 -->
          <div class="cm-data-toolbar">
            <el-input v-model="dataSearch" placeholder="搜索..." size="small" style="width:200px" clearable
              @keyup.enter="fetchData" @clear="fetchData">
              <template #prefix><el-icon><Search /></el-icon></template>
            </el-input>
            <div style="display:flex;gap:8px">
              <el-button size="small" :icon="Refresh" @click="fetchData" :loading="dataLoading" />
              <el-button size="small" type="primary" :icon="Plus" @click="openCreateData">创建记录</el-button>
            </div>
          </div>

          <!-- 数据表格 -->
          <el-table v-loading="dataLoading" :data="dataRows" stripe border size="small"
            style="flex:1;min-height:0" max-height="calc(100vh - 380px)">
            <el-table-column type="index" width="50" label="#" />
            <el-table-column v-for="f in activeCollection.fields" :key="f.id" :label="f.name" min-width="120">
              <template #default="{ row }">
                <span v-if="f.field_type === 'time'">{{ formatTimestamp(row[f.column_name]) }}</span>
                <span v-else-if="f.field_type === 'boolean'">{{ row[f.column_name] === 0 ? '否' : '是' }}</span>
                <span v-else>{{ row[f.column_name] }}</span>
              </template>
            </el-table-column>
            <el-table-column label="创建时间" width="160">
              <template #default="{ row }">{{ formatTimestamp(row.created_at) }}</template>
            </el-table-column>
            <el-table-column label="操作" width="160" fixed="right">
              <template #default="{ row }">
                <el-button size="small" link @click="openViewData(row)">查看</el-button>
                <el-button size="small" link @click="openEditData(row)">编辑</el-button>
                <el-button size="small" link type="danger" @click="handleDeleteData(row.id)">删除</el-button>
              </template>
            </el-table-column>
          </el-table>

          <!-- 分页 -->
          <div class="cm-pagination">
            <el-pagination v-model:current-page="dataPage" v-model:page-size="dataPageSize"
              :total="dataTotal" :page-sizes="[10, 20, 50]" layout="total, sizes, prev, pager, next"
              small @change="fetchData" />
          </div>
        </template>

        <!-- 未选择集合 -->
        <div v-else class="cm-no-selection">
          <p>选择一个数据表查看详情和数据</p>
        </div>
      </div>
    </div>

    <!-- 创建集合对话框 -->
    <el-dialog v-model="createDialogVisible" title="创建数据表" width="600px" destroy-on-close>
      <el-form label-width="100px">
        <el-form-item label="表名" required>
          <el-input v-model="createForm.table_name" maxlength="128" placeholder="支持中文，如：用户表" />
        </el-form-item>
        <el-form-item label="API路径">
          <el-input v-model="createForm.api_slug" maxlength="128" placeholder="默认同表名" />
        </el-form-item>
        <el-form-item label="描述">
          <el-input v-model="createForm.description" type="textarea" :rows="2" />
        </el-form-item>
        <el-form-item label="模式">
          <el-radio-group v-model="createForm.mode">
            <el-radio value="create">新建表</el-radio>
            <el-radio value="import">导入已有表</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="数据源">
          <el-select v-model="createForm.datasource_id" clearable placeholder="本地 SQLite" style="width:100%">
            <el-option v-for="s in dsList" :key="s.id" :label="s.name" :value="s.id" />
          </el-select>
        </el-form-item>
        <template v-if="createForm.mode === 'import'">
          <el-form-item label="源表">
            <el-button @click="importVisible = true">选择已有表…</el-button>
            <span v-if="createForm.source_table" class="ml-2" style="margin-left:8px;color:#909399">{{ createForm.source_table }}</span>
          </el-form-item>
        </template>
        <template v-if="createForm.mode === 'create'">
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
      </template>
      </el-form>

      <ImportCollectionDialog v-model:visible="importVisible" @imported="onImported" />
      <template #footer>
        <el-button @click="createDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleCreateCollection" :disabled="!createForm.table_name">创建</el-button>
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
              <el-tag size="small" type="info">{{ f.field_type }}</el-tag>
              <span style="font-size:12px;color:#8c8c8c;flex:1;text-align:right">{{ f.default_value || '类型默认' }}</span>
              <el-button size="small" text type="danger" @click="handleDeleteFieldInEdit(f)">删除</el-button>
            </div>
            <!-- 内联添加字段 -->
            <div style="display:flex;gap:8px;margin-top:12px;padding-top:12px;border-top:1px dashed #e8e8e8">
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
            <el-option label="文本" value="text" />
            <el-option label="整数" value="integer" />
            <el-option label="浮点数" value="real" />
            <el-option label="布尔" value="boolean" />
            <el-option label="时间" value="time" />
            <el-option label="二进制" value="blob" />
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
          <el-table-column prop="field_type" label="类型" width="100" />
          <el-table-column prop="default_value" label="默认值" width="100">
            <template #default="{ row }">{{ row.default_value || '（类型默认）' }}</template>
          </el-table-column>
        </el-table>
        <h4 style="margin-top:16px">系统字段</h4>
        <el-table :data="systemFields" size="small" stripe>
          <el-table-column prop="name" label="字段名" />
          <el-table-column prop="column_name" label="列名" />
          <el-table-column prop="field_type" label="类型" width="100" />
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
            <div class="api-example">
              <code>Authorization: Bearer &lt;token&gt;</code>
            </div>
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
            <p style="margin-top:8px;font-size:12px;color:#8c8c8c">
              响应中的 <code>data.token</code> 即为 Bearer Token
            </p>
          </div>

          <h4 style="margin-top:20px">数据 CRUD 接口</h4>
          <div class="api-endpoint">
            <span class="api-method api-method-get">GET</span>
            <code>/api/v1/data/{{ activeCollection.api_slug }}</code>
            <span class="api-desc">列表查询（支持过滤、排序、分页）</span>
          </div>
          <div class="api-endpoint">
            <span class="api-method api-method-post">POST</span>
            <code>/api/v1/data/{{ activeCollection.api_slug }}</code>
            <span class="api-desc">创建记录</span>
          </div>
          <div class="api-endpoint">
            <span class="api-method api-method-get">GET</span>
            <code>/api/v1/data/{{ activeCollection.api_slug }}/:id</code>
            <span class="api-desc">获取单条记录</span>
          </div>
          <div class="api-endpoint">
            <span class="api-method api-method-put">PUT</span>
            <code>/api/v1/data/{{ activeCollection.api_slug }}/:id</code>
            <span class="api-desc">更新记录（部分更新）</span>
          </div>
          <div class="api-endpoint">
            <span class="api-method api-method-delete">DELETE</span>
            <code>/api/v1/data/{{ activeCollection.api_slug }}/:id</code>
            <span class="api-desc">删除记录</span>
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
    <el-dialog v-model="dataDialogVisible" :title="dataDialogTitle" width="520px" destroy-on-close>
      <el-form v-if="activeCollection" label-width="100px">
        <el-form-item v-for="f in activeCollection.fields" :key="f.id" :label="f.name">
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

.cm-left {
  width: 260px;
  flex-shrink: 0;
  border: 1px solid #E2E8F0;
  border-radius: var(--glass-radius-lg);
  background: #FFFFFF;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.cm-left-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 16px;
  border-bottom: 1px solid #F1F5F9;
  font-weight: 600;
  font-size: 14px;
  color: #0F172A;
}

.cm-col-item {
  padding: 10px 16px;
  cursor: pointer;
  border-bottom: 1px solid #F8FAFC;
  transition: background 0.15s;
  position: relative;
  color: #475569;
}

.cm-col-item:hover { background: #F8FAFC; }
.cm-col-item.active { background: #EEF2FF; color: #6366F1; }

.cm-col-name { font-weight: 500; font-size: 14px; }
.cm-col-meta { font-size: 12px; color: #94A3B8; margin-top: 2px; }

.cm-col-actions {
  position: absolute;
  right: 8px;
  top: 50%;
  transform: translateY(-50%);
  display: none;
}

.cm-col-item:hover .cm-col-actions { display: flex; }

.cm-empty {
  padding: 40px 16px;
  text-align: center;
  color: #94A3B8;
  font-size: 14px;
}

.cm-right {
  flex: 1;
  display: flex;
  flex-direction: column;
  min-width: 0;
  border: 1px solid #E2E8F0;
  border-radius: var(--glass-radius-lg);
  background: #FFFFFF;
  padding: 20px;
  overflow: hidden;
}

.cm-detail-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 12px;
}

.cm-detail-header h3 { margin: 0; font-size: 18px; color: #0F172A; }

.cm-api-slug {
  font-size: 12px;
  color: #64748B;
  font-family: var(--baas-code-font);
}

.cm-field-list { margin-bottom: 12px; }

.cm-data-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 8px;
}

.cm-pagination {
  display: flex;
  justify-content: flex-end;
  padding-top: 8px;
  flex-shrink: 0;
}

.cm-no-selection {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #94A3B8;
  font-size: 16px;
}

/* API 文档 */
.api-doc { font-size: 14px; }
.api-endpoint {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px 0;
  border-bottom: 1px solid #F1F5F9;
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
.api-method-get { background: #10B981; }
.api-method-post { background: #6366F1; }
.api-method-put { background: #F59E0B; }
.api-method-delete { background: #EF4444; }
.api-endpoint code { flex: 1; font-size: 13px; color: #334155; font-weight: 500; }
.api-desc { font-size: 12px; color: #64748B; }
.api-example {
  background: #F8FAFC;
  padding: 12px 16px;
  border-radius: 8px;
  margin-top: 8px;
  border: 1px solid #F1F5F9;
}
.api-example code { font-size: 13px; word-break: break-all; }
</style>
