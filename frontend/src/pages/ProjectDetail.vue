<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  getProject,
  listCollections, createCollection, updateCollection, deleteCollection,
  listData, createData, updateData, deleteData,
  addField, deleteField,
} from '../api'
import {
  Plus, Edit, Delete, Search, Refresh,
  Grid, Coin, Document, CopyDocument,
} from '@element-plus/icons-vue'

const route = useRoute()
const router = useRouter()
const pid = Number(route.params.pid)

// ---- Project ----
const project = ref<any>(null)
const projectLoading = ref(true)

// ---- Tables ----
const tables = ref<any[]>([])
const tablesLoading = ref(true)
const activeTableId = ref<number | null>(null)

const activeTable = computed(() =>
  tables.value.find(t => t.id === activeTableId.value) || null,
)

// ---- Create Table ----
const showCreateForm = ref(false)
const creating = ref(false)
const newTable = ref({
  table_name: '',
  api_slug: '',
  description: '',
  fields: [{ name: '', field_type: 'string', required: false }] as any[],
})

// ---- Edit Table ----
const showEditDialog = ref(false)
const editingTable = ref<any>(null)
const editingNewField = ref({ name: '', field_type: 'string', required: false })
const savingTable = ref(false)
const addingField = ref(false)

// ---- Data Browsing ----
const dataRows = ref<any[]>([])
const dataLoading = ref(false)
const dataMeta = ref({ total: 0, page: 1, page_size: 20 })
const dataFilter = ref('')
const dataSort = ref('')

// ---- Data CRUD Dialog ----
const showDataForm = ref(false)
const isEdit = ref(false)
const editingId = ref<number | null>(null)
const dataForm = ref<Record<string, any>>({})
const savingData = ref(false)

// ---- Constants ----
const systemFields = [
  { name: 'id', column_name: 'id', field_type: 'integer', is_system: true, desc: '自增主键' },
  { name: '创建时间', column_name: 'created_at', field_type: 'datetime', is_system: true, desc: '自动生成' },
  { name: '更新时间', column_name: 'updated_at', field_type: 'datetime', is_system: true, desc: '自动更新' },
  { name: '删除标记', column_name: '_deleted_at', field_type: 'datetime', is_system: true, desc: '软删除' },
]

const fieldTypeOptions = [
  { label: '字符串', value: 'string' },
  { label: '文本', value: 'text' },
  { label: '整数', value: 'integer' },
  { label: '浮点数', value: 'float' },
  { label: '布尔值', value: 'boolean' },
  { label: '日期时间', value: 'datetime' },
  { label: 'JSON', value: 'json' },
]

// ---- Computed ----
const allColumns = computed(() => {
  const userCols = (activeTable.value?.fields || []).map((f: any) => ({
    prop: f.column_name, label: f.name, isSystem: false,
  }))
  const sysCols = [
    { prop: 'id', label: 'ID', isSystem: true },
    { prop: 'created_at', label: '创建时间', isSystem: true },
    { prop: 'updated_at', label: '更新时间', isSystem: true },
  ]
  return [...userCols, ...sysCols]
})

const visibleFields = computed(() => activeTable.value?.fields || [])

// ---- API Documentation ----
const showApiDoc = ref(false)
const copiedEndpoint = ref('')

const apiBaseURL = computed(() => {
  if (!project.value || !activeTable.value) return ''
  return `/api/v1/data/${project.value.slug}/${activeTable.value.api_slug}`
})

const apiDocFieldExample = computed(() => {
  const fields = visibleFields.value
  if (fields.length === 0) return { name: 'title', val: '"示例值"' }
  const f = fields[0]
  const val = f.field_type === 'integer' ? 1 : f.field_type === 'float' ? 3.14 : f.field_type === 'boolean' ? true : `"示例${f.name}"`
  return { name: f.column_name, val: typeof val === 'string' ? val : String(val) }
})

function exampleVal(fieldType: string): any {
  switch (fieldType) {
    case 'integer': return 1
    case 'float': return 3.14
    case 'boolean': return true
    case 'datetime': return '"2024-01-01T00:00:00Z"'
    default: return '"示例值"'
  }
}

const apiDocPostBody = computed(() => {
  const fields = visibleFields.value
  if (fields.length === 0) return '{}'
  const lines = fields.map((f: any) => {
    const val = exampleVal(f.field_type)
    return `    "${f.column_name}": ${val}`
  })
  return '{\n' + lines.join(',\n') + '\n  }'
})

const filterOperators = [
  { op: 'eq', syntax: '字段名__eq=值', sql: '="值"', desc: '等于（默认，可省略 __eq）' },
  { op: 'neq', syntax: '字段名__neq=值', sql: '!="值"', desc: '不等于' },
  { op: 'gt', syntax: '字段名__gt=值', sql: '>值', desc: '大于' },
  { op: 'gte', syntax: '字段名__gte=值', sql: '>=值', desc: '大于等于' },
  { op: 'lt', syntax: '字段名__lt=值', sql: '<值', desc: '小于' },
  { op: 'lte', syntax: '字段名__lte=值', sql: '<=值', desc: '小于等于' },
  { op: 'contains', syntax: '字段名__contains=关键词', sql: "LIKE '%关键词%'", desc: '模糊搜索' },
  { op: 'startswith', syntax: '字段名__startswith=前缀', sql: "LIKE '前缀%'", desc: '以…开头' },
  { op: 'endswith', syntax: '字段名__endswith=后缀', sql: "LIKE '%后缀'", desc: '以…结尾' },
  { op: 'in', syntax: '字段名__in=a,b,c', sql: 'IN (a,b,c)', desc: '在列表中' },
  { op: 'nin', syntax: '字段名__nin=a,b,c', sql: 'NOT IN (a,b,c)', desc: '不在列表中' },
  { op: 'isnull', syntax: '字段名__isnull=true', sql: 'IS NULL', desc: '为空/非空' },
]

const sortParam = { param: 'sort', syntax: 'sort=字段名', desc: '升序排列（前缀 - 表示降序，如 sort=-字段名）' }
const pageParams = [
  { param: 'page', syntax: 'page=1', desc: '页码（默认 1）' },
  { param: 'page_size', syntax: 'page_size=20', desc: '每页条数（默认 20，最大 100）' },
]

function copyToClipboard(text: string, label: string) {
  navigator.clipboard.writeText(text).then(() => {
    copiedEndpoint.value = label
    ElMessage.success('已复制到剪贴板')
    setTimeout(() => { copiedEndpoint.value = '' }, 2000)
  }).catch(() => {
    ElMessage.error('复制失败')
  })
}

// ---- Init ----
onMounted(async () => {
  try {
    projectLoading.value = true
    const res = await getProject(pid)
    project.value = res.data
  } catch {
    ElMessage.error('项目不存在')
    router.push('/projects')
    return
  } finally {
    projectLoading.value = false
  }
  await loadTables()
})

// ---- Table CRUD ----
async function loadTables() {
  tablesLoading.value = true
  try {
    const res = await listCollections(pid)
    tables.value = res.data || []
  } catch {
    ElMessage.error('加载数据表失败')
  } finally {
    tablesLoading.value = false
  }
}

function addFieldRow() {
  newTable.value.fields.push({ name: '', field_type: 'string', required: false })
}

function removeFieldRow(i: number) {
  if (newTable.value.fields.length > 1) newTable.value.fields.splice(i, 1)
}

async function handleCreateTable() {
  const t = newTable.value
  const validFields = t.fields.filter((f: any) => f.name.trim())
  if (!t.table_name.trim() || validFields.length === 0) return

  creating.value = true
  try {
    await createCollection(pid, {
      table_name: t.table_name.trim(),
      api_slug: t.api_slug.trim() || undefined,
      description: t.description.trim() || undefined,
      fields: validFields.map((f: any, i: number) => ({
        name: f.name.trim(), field_type: f.field_type, required: f.required, sort_order: i,
      })),
    })
    ElMessage.success('数据表创建成功，API 已自动生成')
    showCreateForm.value = false
    newTable.value = { table_name: '', api_slug: '', description: '', fields: [{ name: '', field_type: 'string', required: false }] }
    await loadTables()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error?.message || '创建失败')
  } finally {
    creating.value = false
  }
}

function openEditDialog(table: any) {
  editingTable.value = JSON.parse(JSON.stringify(table))
  showEditDialog.value = true
}

async function handleUpdateTable() {
  if (!editingTable.value) return
  savingTable.value = true
  try {
    await updateCollection(pid, editingTable.value.id, {
      api_slug: editingTable.value.api_slug,
      description: editingTable.value.description,
    })
    ElMessage.success('数据表已更新')
    showEditDialog.value = false
    await loadTables()
    // Refresh editing reference if still viewing the same table
    if (activeTableId.value === editingTable.value.id) {
      const fresh = tables.value.find(t => t.id === editingTable.value!.id)
      if (fresh) activeTableId.value = fresh.id
    }
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error?.message || '更新失败')
  } finally {
    savingTable.value = false
  }
}

async function handleDeleteTable(cid: number, tableName: string) {
  try {
    await ElMessageBox.confirm(
      `确定删除数据表「${tableName}」？该操作将永久删除物理表和所有数据。`,
      '删除数据表',
      { confirmButtonText: '确定删除', cancelButtonText: '取消', type: 'warning' },
    )
    await deleteCollection(pid, cid)
    ElMessage.success('已删除')
    if (activeTableId.value === cid) {
      activeTableId.value = null
      dataRows.value = []
    }
    await loadTables()
  } catch { /* cancelled */ }
}

// ---- Field Management ----
async function handleAddField() {
  if (!editingTable.value || !editingNewField.value.name.trim()) return
  addingField.value = true
  try {
    await addField(pid, editingTable.value.id, {
      name: editingNewField.value.name.trim(),
      field_type: editingNewField.value.field_type,
      required: editingNewField.value.required,
    })
    ElMessage.success('字段已添加')
    editingNewField.value = { name: '', field_type: 'string', required: false }
    await loadTables()
    const updated = tables.value.find(t => t.id === editingTable.value!.id)
    if (updated) editingTable.value = JSON.parse(JSON.stringify(updated))
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error?.message || '添加失败')
  } finally {
    addingField.value = false
  }
}

async function handleDeleteField(fieldId: number, fieldName: string) {
  if (!editingTable.value) return
  try {
    await ElMessageBox.confirm(
      `确定删除字段「${fieldName}」？该列的所有数据将被永久删除。`,
      '删除字段',
      { confirmButtonText: '确定删除', cancelButtonText: '取消', type: 'warning' },
    )
    await deleteField(pid, editingTable.value.id, fieldId)
    ElMessage.success('字段已删除')
    await loadTables()
    const updated = tables.value.find(t => t.id === editingTable.value!.id)
    if (updated) editingTable.value = JSON.parse(JSON.stringify(updated))
  } catch { /* cancelled */ }
}

// ---- Data Browsing ----
function selectTable(table: any) {
  activeTableId.value = table.id
  dataFilter.value = ''
  dataSort.value = ''
  dataMeta.value.page = 1
  loadData()
}

async function loadData() {
  if (!activeTable.value) return
  dataLoading.value = true
  const params: any = { page: dataMeta.value.page, page_size: dataMeta.value.page_size }
  if (dataFilter.value) {
    const parts = dataFilter.value.split('__')
    if (parts.length >= 2) {
      const field = parts[0]
      const rest = parts.slice(1).join('__')
      const eqIdx = rest.indexOf('=')
      if (eqIdx > 0) {
        params[`${field}__${rest.substring(0, eqIdx)}`] = rest.substring(eqIdx + 1)
      } else {
        params[dataFilter.value] = ''
      }
    }
  }
  if (dataSort.value) params.sort = dataSort.value
  try {
    const res = await listData(project.value.slug, activeTable.value.api_slug, params)
    dataRows.value = res.data || []
    dataMeta.value.total = res.meta?.total || 0
  } catch {
    ElMessage.error('查询数据失败')
  } finally {
    dataLoading.value = false
  }
}

// ---- Data CRUD Dialog ----
function openCreateForm() {
  isEdit.value = false
  editingId.value = null
  dataForm.value = {}
  showDataForm.value = true
}

function openEditForm(row: any) {
  isEdit.value = true
  editingId.value = row.id
  dataForm.value = { ...row }
  showDataForm.value = true
}

async function handleDataSubmit() {
  savingData.value = true
  try {
    const slug = project.value.slug
    const apiSlug = activeTable.value.api_slug
    const payload = { ...dataForm.value }
    delete payload.id; delete payload.created_at; delete payload.updated_at; delete payload._deleted_at

    if (isEdit.value && editingId.value) {
      await updateData(slug, apiSlug, editingId.value, payload)
      ElMessage.success('更新成功')
    } else {
      await createData(slug, apiSlug, payload)
      ElMessage.success('创建成功')
    }
    showDataForm.value = false
    await loadData()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error?.message || '操作失败')
  } finally {
    savingData.value = false
  }
}

async function handleDataDelete(id: number) {
  try {
    await ElMessageBox.confirm(
      '确定删除这条记录吗？此操作不可恢复。',
      '删除记录',
      { confirmButtonText: '确定删除', cancelButtonText: '取消', type: 'warning' },
    )
    await deleteData(project.value.slug, activeTable.value.api_slug, id)
    ElMessage.success('已删除')
    await loadData()
  } catch { /* cancelled */ }
}
</script>

<template>
  <div v-if="projectLoading" class="page-loading">
    <el-skeleton :rows="5" animated />
  </div>

  <div v-else-if="project" class="detail-page">
    <!-- ====== Page Header ====== -->
    <div class="detail-header">
      <div class="header-info">
        <div class="header-icon">
          <Grid />
        </div>
        <div>
          <h1 class="header-title">{{ project.name }}</h1>
          <span class="header-slug">{{ project.slug }}</span>
        </div>
        <el-tag
          :type="project.status === 'active' ? 'success' : 'info'"
          effect="plain"
          class="header-status"
        >
          {{ project.status === 'active' ? '运行中' : '已归档' }}
        </el-tag>
      </div>
    </div>

    <!-- ====== Two-Column Layout ====== -->
    <div class="detail-body">
      <!-- Left Panel: Table List -->
      <div class="panel panel-left">
        <div class="panel-header">
          <h3 class="panel-title">数据表</h3>
          <el-button
            type="primary"
            size="small"
            @click="showCreateForm = !showCreateForm"
          >
            <el-icon style="margin-right: 2px;"><Plus /></el-icon>
            新建
          </el-button>
        </div>

        <!-- Create Form -->
        <transition name="fade">
          <div v-if="showCreateForm" class="create-panel">
            <div class="create-panel-title">新建数据表</div>
            <el-form label-position="top" size="default">
              <el-form-item label="表名" required>
                <el-input
                  v-model="newTable.table_name"
                  placeholder="如：文章、用户"
                  maxlength="128"
                />
                <span class="form-hint">支持中文，不可含引号或分号</span>
              </el-form-item>
              <el-form-item label="API 路径">
                <el-input
                  v-model="newTable.api_slug"
                  placeholder="可选，默认同表名"
                  maxlength="128"
                />
              </el-form-item>
              <el-form-item label="字段定义">
                <div
                  v-for="(f, i) in newTable.fields"
                  :key="i"
                  class="field-row"
                >
                  <el-input
                    v-model="f.name"
                    placeholder="字段名"
                    size="small"
                    style="width: 130px;"
                  />
                  <el-select
                    v-model="f.field_type"
                    size="small"
                    style="width: 100px;"
                  >
                    <el-option
                      v-for="opt in fieldTypeOptions"
                      :key="opt.value"
                      :label="opt.label"
                      :value="opt.value"
                    />
                  </el-select>
                  <el-checkbox v-model="f.required" size="small" title="必填" />
                  <el-button
                    @click="removeFieldRow(i)"
                    type="danger"
                    text
                    size="small"
                    :disabled="newTable.fields.length <= 1"
                  >
                    移除
                  </el-button>
                </div>
                <el-button
                  @click="addFieldRow"
                  size="small"
                  type="primary"
                  text
                >
                  + 添加字段
                </el-button>
              </el-form-item>
            </el-form>

            <!-- System Fields Preview -->
            <div class="sys-fields">
              <span class="sys-fields-label">系统字段：</span>
              <el-tag
                v-for="sf in systemFields"
                :key="sf.column_name"
                size="small"
                type="info"
              >
                {{ sf.name }}
              </el-tag>
            </div>

            <el-button
              type="primary"
              @click="handleCreateTable"
              :loading="creating"
              :disabled="!newTable.table_name.trim() || !newTable.fields.some((f:any) => f.name.trim())"
              style="width: 100%; margin-top: 12px;"
            >
              创建数据表
            </el-button>
          </div>
        </transition>

        <!-- Table List -->
        <div v-if="tablesLoading" class="panel-loading">
          <el-skeleton :rows="3" animated />
        </div>
        <div v-else-if="!tables.length" class="panel-empty">
          <el-empty
            description="暂无数据表"
            :image-size="80"
          />
        </div>
        <div v-else class="table-list">
          <div
            v-for="t in tables"
            :key="t.id"
            class="table-item"
            :class="{ active: activeTableId === t.id }"
            @click="selectTable(t)"
          >
            <div class="table-item-main">
              <div class="table-item-icon">
                <Coin />
              </div>
              <div class="table-item-info">
                <span class="table-item-name">{{ t.table_name }}</span>
                <span class="table-item-fields">{{ t.fields?.length || 0 }} 个字段</span>
              </div>
            </div>
            <div class="table-item-actions">
              <el-button
                text
                size="small"
                @click.stop="openEditDialog(t)"
                title="编辑数据表"
              >
                <el-icon><Edit /></el-icon>
              </el-button>
              <el-button
                text
                size="small"
                type="danger"
                @click.stop="handleDeleteTable(t.id, t.table_name)"
                title="删除数据表"
              >
                <el-icon><Delete /></el-icon>
              </el-button>
            </div>
          </div>
        </div>
      </div>

      <!-- Right Panel: Data Browser -->
      <div class="panel panel-right">
        <!-- Empty -->
        <div v-if="!activeTable" class="panel-empty-state">
          <el-empty
            description="选择左侧数据表开始浏览数据"
            :image-size="100"
          />
        </div>

        <!-- Data Content -->
        <template v-else>
          <!-- Toolbar -->
          <div class="data-toolbar">
            <div class="data-toolbar-left">
              <h3 class="data-table-title">{{ activeTable.table_name }}</h3>
              <code class="data-api-path">
                /api/v1/data/{{ project.slug }}/{{ activeTable.api_slug }}
              </code>
            </div>
            <div class="data-toolbar-right">
              <el-button
                type="primary"
                size="small"
                @click="openCreateForm"
              >
                <el-icon style="margin-right: 2px;"><Plus /></el-icon>
                新增记录
              </el-button>
              <el-button
                size="small"
                @click="loadData"
                :loading="dataLoading"
              >
                <el-icon style="margin-right: 2px;"><Refresh /></el-icon>
                刷新
              </el-button>
              <el-button
                size="small"
                @click="showApiDoc = true"
              >
                <el-icon style="margin-right: 2px;"><Document /></el-icon>
                API 文档
              </el-button>
            </div>
          </div>

          <!-- Filter & Sort -->
          <div class="data-filters">
            <el-input
              v-model="dataFilter"
              placeholder="过滤条件，如：标题__contains=关键词"
              size="small"
              clearable
              style="width: 280px;"
              @clear="dataFilter=''; loadData()"
              @keydown.enter="loadData"
            >
              <template #prefix>
                <el-icon><Search /></el-icon>
              </template>
            </el-input>
            <el-select
              v-model="dataSort"
              placeholder="排序字段"
              size="small"
              clearable
              style="width: 200px;"
              @change="loadData"
              @clear="dataSort=''; loadData()"
            >
              <el-option
                v-for="f in visibleFields"
                :key="f.column_name"
                :label="f.name + ' ↑'"
                :value="f.column_name"
              />
              <el-option
                v-for="f in visibleFields"
                :key="'-'+f.column_name"
                :label="f.name + ' ↓'"
                :value="'-' + f.column_name"
              />
            </el-select>
            <el-button size="small" @click="loadData">
              <el-icon style="margin-right: 2px;"><Search /></el-icon>
              查询
            </el-button>
          </div>

          <!-- Data Table -->
          <div class="data-table-wrap" v-loading="dataLoading">
            <el-table
              :data="dataRows"
              border
              stripe
              size="small"
              max-height="calc(100vh - 440px)"
              style="width: 100%;"
              empty-text="暂无数据"
            >
              <el-table-column
                v-for="col in allColumns"
                :key="col.prop"
                :prop="col.prop"
                :label="col.label"
                :width="col.prop === 'id' ? 70 : undefined"
                :fixed="col.prop === 'id' ? 'left' : undefined"
                show-overflow-tooltip
              />
              <el-table-column
                label="操作"
                width="120"
                fixed="right"
              >
                <template #default="{ row }">
                  <el-button
                    size="small"
                    text
                    type="primary"
                    @click="openEditForm(row)"
                  >
                    编辑
                  </el-button>
                  <el-button
                    size="small"
                    text
                    type="danger"
                    @click="handleDataDelete(row.id)"
                  >
                    删除
                  </el-button>
                </template>
              </el-table-column>
            </el-table>
          </div>

          <!-- Pagination -->
          <div class="data-pagination">
            <span class="data-total">共 {{ dataMeta.total }} 条记录</span>
            <el-pagination
              v-model:current-page="dataMeta.page"
              :page-size="dataMeta.page_size"
              :total="dataMeta.total"
              layout="prev, pager, next"
              @current-change="loadData"
              small
              background
            />
          </div>
        </template>
      </div>
    </div>

    <!-- ====== API Documentation Drawer ====== -->
    <el-drawer
      v-model="showApiDoc"
      :title="`API 文档 · ${activeTable?.table_name || ''}`"
      direction="rtl"
      size="580px"
      destroy-on-close
    >
      <template v-if="activeTable">
        <!-- Base URL -->
        <div class="api-section">
          <div class="api-section-title">Base URL</div>
          <div class="api-base-url">
            <code>{{ apiBaseURL }}</code>
            <el-button
              size="small"
              text
              @click="copyToClipboard(apiBaseURL, 'base')"
            >
              <el-icon><CopyDocument /></el-icon>
            </el-button>
          </div>
        </div>

        <!-- Endpoints -->
        <div class="api-section">
          <div class="api-section-title">接口列表</div>

          <!-- GET List -->
          <div class="api-endpoint">
            <div class="api-method-row">
              <span class="api-method get">GET</span>
              <code class="api-url">{{ apiBaseURL }}</code>
            </div>
            <div class="api-desc">列表查询 — 支持过滤、排序、分页</div>
            <div class="api-curl">
              <div class="api-curl-label">curl 示例</div>
              <pre class="api-curl-code"><code>curl -X GET "{{ apiBaseURL }}?{{ apiDocFieldExample.name }}__gte=10&sort=-id&page=1&page_size=20"</code></pre>
            </div>
          </div>

          <!-- POST Create -->
          <div class="api-endpoint">
            <div class="api-method-row">
              <span class="api-method post">POST</span>
              <code class="api-url">{{ apiBaseURL }}</code>
            </div>
            <div class="api-desc">创建记录 — 请求体为 JSON 对象</div>
            <div class="api-curl">
              <div class="api-curl-label">curl 示例</div>
              <pre class="api-curl-code"><code>curl -X POST "{{ apiBaseURL }}" \
  -H "Content-Type: application/json" \
  -d '{{ apiDocPostBody }}'</code></pre>
            </div>
          </div>

          <!-- GET Single -->
          <div class="api-endpoint">
            <div class="api-method-row">
              <span class="api-method get">GET</span>
              <code class="api-url">{{ apiBaseURL }}/:id</code>
            </div>
            <div class="api-desc">获取单条记录 — 根据主键 ID 查询</div>
            <div class="api-curl">
              <div class="api-curl-label">curl 示例</div>
              <pre class="api-curl-code"><code>curl -X GET "{{ apiBaseURL }}/1"</code></pre>
            </div>
          </div>

          <!-- PUT Update -->
          <div class="api-endpoint">
            <div class="api-method-row">
              <span class="api-method put">PUT</span>
              <code class="api-url">{{ apiBaseURL }}/:id</code>
            </div>
            <div class="api-desc">更新记录 — 请求体为部分字段 JSON，仅发送需要更新的字段</div>
            <div class="api-curl">
              <div class="api-curl-label">curl 示例</div>
              <pre class="api-curl-code"><code>curl -X PUT "{{ apiBaseURL }}/1" \
  -H "Content-Type: application/json" \
  -d '{ "{{ apiDocFieldExample.name }}": "新值" }'</code></pre>
            </div>
          </div>

          <!-- DELETE -->
          <div class="api-endpoint">
            <div class="api-method-row">
              <span class="api-method delete">DEL</span>
              <code class="api-url">{{ apiBaseURL }}/:id</code>
            </div>
            <div class="api-desc">删除记录 — 软删除（设置 _deleted_at 标记）</div>
            <div class="api-curl">
              <div class="api-curl-label">curl 示例</div>
              <pre class="api-curl-code"><code>curl -X DELETE "{{ apiBaseURL }}/1"</code></pre>
            </div>
          </div>
        </div>

        <!-- Query Parameters -->
        <div class="api-section">
          <div class="api-section-title">查询参数参考（排序 & 分页）</div>
          <el-table :data="[sortParam]" border size="small" style="width: 100%; margin-bottom: 12px;">
            <el-table-column prop="param" label="参数" width="90" />
            <el-table-column prop="syntax" label="语法" />
            <el-table-column prop="desc" label="说明" />
          </el-table>
          <el-table :data="pageParams" border size="small" style="width: 100%; margin-bottom: 12px;">
            <el-table-column prop="param" label="参数" width="90" />
            <el-table-column prop="syntax" label="语法" />
            <el-table-column prop="desc" label="说明" />
          </el-table>
        </div>

        <div class="api-section">
          <div class="api-section-title">过滤操作符参考</div>
          <div class="api-filter-hint">
            格式：<code>?字段名__操作符=值</code>，多个条件可组合使用。仅限该表已定义的用户字段和系统字段（id, created_at, updated_at）。
          </div>
          <el-table :data="filterOperators" border size="small" style="width: 100%;">
            <el-table-column prop="op" label="操作符" width="100" />
            <el-table-column prop="syntax" label="语法" min-width="180" />
            <el-table-column prop="sql" label="SQL 等价" width="160" />
            <el-table-column prop="desc" label="说明" />
          </el-table>
        </div>

        <!-- Response Format -->
        <div class="api-section">
          <div class="api-section-title">响应格式</div>
          <div class="api-curl">
            <div class="api-curl-label">成功（列表）</div>
            <pre class="api-curl-code"><code>{
  "data": [ { "id": 1, ... }, ... ],
  "meta": { "total": 42, "page": 1, "page_size": 20 }
}</code></pre>
          </div>
          <div class="api-curl" style="margin-top: 8px;">
            <div class="api-curl-label">错误</div>
            <pre class="api-curl-code"><code>{
  "error": {
    "code": "NOT_FOUND",
    "message": "记录 不存在"
  }
}</code></pre>
          </div>
        </div>

        <!-- System Fields -->
        <div class="api-section">
          <div class="api-section-title">系统字段</div>
          <div style="display: flex; gap: 6px; flex-wrap: wrap;">
            <el-tag v-for="sf in systemFields" :key="sf.column_name" size="small" type="info">
              {{ sf.column_name }} ({{ sf.desc }})
            </el-tag>
          </div>
        </div>
      </template>
    </el-drawer>

    <!-- ====== Edit Table Dialog ====== -->
    <el-dialog
      v-model="showEditDialog"
      title="编辑数据表"
      width="620px"
      destroy-on-close
    >
      <el-form v-if="editingTable" label-position="top">
        <el-form-item label="表名">
          <el-input :model-value="editingTable.table_name" disabled />
          <span class="form-hint">表名创建后不可修改</span>
        </el-form-item>
        <el-row :gutter="16">
          <el-col :span="12">
            <el-form-item label="API 路径">
              <el-input v-model="editingTable.api_slug" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="描述">
              <el-input v-model="editingTable.description" placeholder="可选" />
            </el-form-item>
          </el-col>
        </el-row>

        <!-- Field Management Section -->
        <el-divider content-position="left">
          <span style="font-weight: 600; font-size: 14px;">字段管理</span>
        </el-divider>

        <el-table
          :data="editingTable.fields"
          border
          stripe
          size="small"
          max-height="260"
          style="width: 100%;"
        >
          <el-table-column prop="name" label="字段名" />
          <el-table-column prop="field_type" label="类型" width="100" />
          <el-table-column label="必填" width="70" align="center">
            <template #default="{ row }">
              <el-tag
                :type="row.required ? 'danger' : 'info'"
                size="small"
                effect="plain"
              >
                {{ row.required ? '必填' : '非必填' }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column label="操作" width="80" align="center">
            <template #default="{ row }">
              <el-button
                size="small"
                type="danger"
                text
                @click="handleDeleteField(row.id, row.name)"
              >
                删除
              </el-button>
            </template>
          </el-table-column>
        </el-table>

        <!-- Add Field Row -->
        <div class="add-field-row">
          <el-input
            v-model="editingNewField.name"
            placeholder="新字段名"
            size="small"
            style="width: 150px;"
            @keydown.enter="handleAddField"
          />
          <el-select
            v-model="editingNewField.field_type"
            size="small"
            style="width: 110px;"
          >
            <el-option
              v-for="opt in fieldTypeOptions"
              :key="opt.value"
              :label="opt.label"
              :value="opt.value"
            />
          </el-select>
          <el-checkbox v-model="editingNewField.required" size="small">
            必填
          </el-checkbox>
          <el-button
            size="small"
            type="primary"
            @click="handleAddField"
            :loading="addingField"
            :disabled="!editingNewField.name.trim()"
          >
            添加字段
          </el-button>
        </div>
      </el-form>

      <template #footer>
        <el-button @click="showEditDialog = false" size="large">取消</el-button>
        <el-button
          type="primary"
          @click="handleUpdateTable"
          :loading="savingTable"
          size="large"
        >
          保存
        </el-button>
      </template>
    </el-dialog>

    <!-- ====== Data CRUD Dialog ====== -->
    <el-dialog
      v-model="showDataForm"
      :title="isEdit ? '编辑记录' : '新增记录'"
      width="540px"
      destroy-on-close
    >
      <el-form label-position="top">
        <el-form-item
          v-for="f in visibleFields"
          :key="f.column_name"
          :label="f.name"
          :required="f.required && !isEdit"
        >
          <el-input
            v-if="f.field_type === 'string'"
            v-model="dataForm[f.column_name]"
          />
          <el-input
            v-else-if="f.field_type === 'text'"
            v-model="dataForm[f.column_name]"
            type="textarea"
            :rows="3"
          />
          <el-input-number
            v-else-if="f.field_type === 'integer'"
            v-model="dataForm[f.column_name]"
            :step="1"
            style="width: 100%;"
          />
          <el-input-number
            v-else-if="f.field_type === 'float'"
            v-model="dataForm[f.column_name]"
            :precision="2"
            style="width: 100%;"
          />
          <el-switch
            v-else-if="f.field_type === 'boolean'"
            v-model="dataForm[f.column_name]"
            active-text="是"
            inactive-text="否"
          />
          <el-input
            v-else
            v-model="dataForm[f.column_name]"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showDataForm = false" size="large">取消</el-button>
        <el-button
          type="primary"
          @click="handleDataSubmit"
          :loading="savingData"
          size="large"
        >
          {{ isEdit ? '保存修改' : '确认创建' }}
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.detail-page {
  padding: var(--baas-content-padding);
  height: 100%;
  display: flex;
  flex-direction: column;
}

.page-loading {
  padding: 24px;
  max-width: 800px;
}

/* ===== Header ===== */
.detail-header {
  margin-bottom: 20px;
}

.header-info {
  display: flex;
  align-items: center;
  gap: 14px;
}

.header-icon {
  width: 44px;
  height: 44px;
  border-radius: 12px;
  background: var(--baas-primary-bg);
  color: var(--baas-primary);
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 22px;
  flex-shrink: 0;
}

.header-title {
  font-size: 22px;
  font-weight: 600;
  color: #1a1a1a;
  margin: 0 0 2px;
}

.header-slug {
  font-size: 12px;
  color: #8c8c8c;
  font-family: 'SF Mono', Menlo, monospace;
}

.header-status {
  margin-left: 8px;
}

/* ===== Two-Column Body ===== */
.detail-body {
  flex: 1;
  display: flex;
  gap: 16px;
  min-height: 0;
}

/* ===== Panel ===== */
.panel {
  background: #fff;
  border-radius: var(--baas-card-radius);
  box-shadow: var(--baas-card-shadow);
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.panel-left {
  width: 360px;
  flex-shrink: 0;
}

.panel-right {
  flex: 1;
  min-width: 0;
}

.panel-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 16px 20px;
  border-bottom: 1px solid #f0f0f0;
  flex-shrink: 0;
}

.panel-title {
  font-size: 15px;
  font-weight: 600;
  margin: 0;
}

.panel-loading {
  padding: 16px 20px;
}

.panel-empty {
  padding: 40px 20px;
}

.panel-empty-state {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
}

/* ===== Create Panel ===== */
.create-panel {
  padding: 16px 20px;
  border-bottom: 1px solid #f0f0f0;
  background: #fafafa;
}

.create-panel-title {
  font-weight: 600;
  font-size: 13px;
  color: #595959;
  margin-bottom: 12px;
}

.field-row {
  display: flex;
  gap: 6px;
  align-items: center;
  margin-bottom: 6px;
}

.sys-fields {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
  padding: 10px 12px;
  background: #f0f5ff;
  border-radius: 6px;
  margin-top: 8px;
}

.sys-fields-label {
  font-size: 12px;
  color: #8c8c8c;
}

/* ===== Table List ===== */
.table-list {
  flex: 1;
  overflow-y: auto;
  padding: 8px;
}

.table-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 14px;
  border-radius: 8px;
  cursor: pointer;
  transition: all 0.15s ease;
  margin-bottom: 2px;
}

.table-item:hover {
  background: #f5f5f5;
}

.table-item.active {
  background: var(--baas-primary-bg);
  border: 1px solid #91caff;
}

.table-item-main {
  display: flex;
  align-items: center;
  gap: 12px;
  flex: 1;
  min-width: 0;
}

.table-item-icon {
  width: 36px;
  height: 36px;
  border-radius: 8px;
  background: #fff7e6;
  color: #fa8c16;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 16px;
  flex-shrink: 0;
}

.table-item.active .table-item-icon {
  background: #fff;
  color: var(--baas-primary);
}

.table-item-info {
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.table-item-name {
  font-size: 14px;
  font-weight: 500;
  color: #262626;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.table-item-fields {
  font-size: 12px;
  color: #8c8c8c;
}

.table-item-actions {
  display: flex;
  gap: 2px;
  opacity: 0;
  transition: opacity 0.15s;
}

.table-item:hover .table-item-actions {
  opacity: 1;
}

/* ===== Data Toolbar ===== */
.data-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 16px 20px;
  border-bottom: 1px solid #f0f0f0;
  flex-shrink: 0;
}

.data-toolbar-left {
  display: flex;
  align-items: center;
  gap: 12px;
}

.data-table-title {
  font-size: 16px;
  font-weight: 600;
  margin: 0;
}

.data-api-path {
  font-size: 12px;
  padding: 3px 8px;
  background: #f5f5f5;
  border-radius: 4px;
  color: #595959;
}

.data-toolbar-right {
  display: flex;
  gap: 8px;
}

/* ===== Data Filters ===== */
.data-filters {
  display: flex;
  gap: 8px;
  align-items: center;
  padding: 12px 20px;
  border-bottom: 1px solid #f0f0f0;
  flex-shrink: 0;
}

/* ===== Data Table ===== */
.data-table-wrap {
  flex: 1;
  padding: 0 20px;
  overflow: auto;
  min-height: 0;
}

/* ===== Pagination ===== */
.data-pagination {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 20px;
  border-top: 1px solid #f0f0f0;
  flex-shrink: 0;
}

.data-total {
  font-size: 13px;
  color: #8c8c8c;
}

/* ===== Form Helpers ===== */
.form-hint {
  font-size: 12px;
  color: #8c8c8c;
  margin-top: 4px;
  display: block;
}

/* ===== Add Field Row ===== */
.add-field-row {
  display: flex;
  gap: 8px;
  align-items: center;
  margin-top: 12px;
  padding: 12px;
  background: #fafafa;
  border-radius: 8px;
  border: 1px dashed #d9d9d9;
}

/* ===== API Doc Drawer ===== */
.api-section {
  margin-bottom: 24px;
}

.api-section-title {
  font-size: 14px;
  font-weight: 600;
  color: #1a1a1a;
  margin-bottom: 12px;
  padding-bottom: 8px;
  border-bottom: 1px solid #f0f0f0;
  display: flex;
  align-items: center;
  gap: 6px;
}

.api-base-url {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 10px 14px;
  background: #f5f5f5;
  border-radius: 6px;
}

.api-base-url code {
  font-size: 13px;
  color: #262626;
  padding: 0;
  background: none;
}

.api-endpoint {
  margin-bottom: 14px;
  padding: 14px;
  background: #fafafa;
  border-radius: 8px;
  border: 1px solid #f0f0f0;
}

.api-method-row {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 6px;
}

.api-method {
  display: inline-block;
  padding: 2px 8px;
  border-radius: 4px;
  font-size: 11px;
  font-weight: 700;
  font-family: 'SF Mono', Menlo, monospace;
  letter-spacing: 0.5px;
  color: #fff;
  flex-shrink: 0;
}

.api-method.get { background: #52c41a; }
.api-method.post { background: #1677ff; }
.api-method.put { background: #fa8c16; }
.api-method.delete { background: #ff4d4f; }

.api-url {
  font-size: 13px;
  color: #262626;
  font-family: 'SF Mono', Menlo, monospace;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.api-desc {
  font-size: 12px;
  color: #8c8c8c;
  margin-bottom: 8px;
}

.api-curl {
  margin-top: 6px;
}

.api-curl-label {
  font-size: 11px;
  color: #8c8c8c;
  margin-bottom: 4px;
  font-weight: 500;
}

.api-curl-code {
  background: #1e1e1e;
  color: #d4d4d4;
  padding: 10px 14px;
  border-radius: 6px;
  font-size: 12px;
  font-family: 'SF Mono', 'Fira Code', Menlo, monospace;
  line-height: 1.6;
  overflow-x: auto;
  white-space: pre;
  margin: 0;
}

.api-curl-code code {
  background: none;
  color: inherit;
  padding: 0;
  font-size: inherit;
}

.api-filter-hint {
  font-size: 12px;
  color: #8c8c8c;
  margin-bottom: 10px;
  line-height: 1.5;
}

.api-filter-hint code {
  font-size: 11px;
}

/* ===== Transitions ===== */
.fade-enter-active,
.fade-leave-active {
  transition: all 0.2s ease;
}

.fade-enter-from,
.fade-leave-to {
  opacity: 0;
  max-height: 0;
  overflow: hidden;
}

.fade-enter-to,
.fade-leave-from {
  opacity: 1;
  max-height: 800px;
}
</style>
