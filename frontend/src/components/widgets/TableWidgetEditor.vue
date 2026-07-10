<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { listCollections } from '../../api'

const props = defineProps<{ config: Record<string, any> }>()
const emit = defineEmits<{ 'update:config': [config: Record<string, any>] }>()

const collections = ref<any[]>([])
const currentFields = ref<any[]>([])

const form = ref({
  title: props.config.title ?? '数据表格',
  dataSource: props.config.dataSource ?? '',
  columns: [...(props.config.columns || [])] as string[],
  pageSize: props.config.pageSize ?? 20,
  bordered: props.config.bordered ?? true,
  stripe: props.config.stripe ?? false,
  showActions: props.config.showActions ?? false,
})

function emitUpdate() {
  emit('update:config', { ...form.value })
}

let debounceTimer: ReturnType<typeof setTimeout> | null = null
function debouncedEmit() {
  if (debounceTimer) clearTimeout(debounceTimer)
  debounceTimer = setTimeout(emitUpdate, 300)
}

async function loadCollections() {
  try {
    const resp = await listCollections()
    collections.value = resp.data || []
    if (form.value.dataSource) {
      const col = collections.value.find((c: any) => c.api_slug === form.value.dataSource)
      currentFields.value = col?.fields || []
    }
  } catch { /* ignore */ }
}

function onDataSourceChange(slug: string | null) {
  form.value.dataSource = slug || ''
  currentFields.value = []
  form.value.columns = []
  if (slug) {
    const col = collections.value.find((c: any) => c.api_slug === slug)
    currentFields.value = col?.fields || []
    form.value.columns = currentFields.value.map((f: any) => f.column_name || f.name)
    // 默认选中系统时间列
    form.value.columns.push('created_at', 'updated_at')
  }
  emitUpdate()
}

function onColumnToggle(fieldName: string, checked: boolean) {
  if (checked) {
    if (!form.value.columns.includes(fieldName)) form.value.columns.push(fieldName)
  } else {
    form.value.columns = form.value.columns.filter(c => c !== fieldName)
  }
  debouncedEmit()
}

function toggleAllColumns(checked: boolean) {
  const custom = currentFields.value.map((f: any) => f.column_name || f.name)
  form.value.columns = checked ? [...custom, 'created_at', 'updated_at'] : []
  debouncedEmit()
}

onMounted(loadCollections)
</script>

<template>
  <div class="table-editor">
    <div class="editor-section">
      <div class="editor-label">数据源</div>
      <el-select :model-value="form.dataSource" placeholder="选择数据集合" style="width:100%" clearable @change="onDataSourceChange">
        <el-option v-for="col in collections" :key="col.api_slug" :label="`${col.table_name} (${col.fields?.length || 0} 字段)`" :value="col.api_slug" />
      </el-select>
    </div>

    <div class="editor-section">
      <div class="editor-label">组件标题</div>
      <el-input v-model="form.title" maxlength="128" placeholder="如：用户列表" @input="debouncedEmit" />
    </div>

    <div v-if="currentFields.length > 0" class="editor-section">
      <div class="editor-label">
        可见列
        <el-button size="small" link style="margin-left:8px" @click="toggleAllColumns(form.columns.length < currentFields.length)">
          {{ form.columns.length >= currentFields.length ? '取消全选' : '全选' }}
        </el-button>
      </div>
      <div class="column-checkboxes">
        <el-checkbox v-for="f in currentFields" :key="f.column_name||f.name"
          :model-value="form.columns.includes(f.column_name||f.name)" size="small"
          @change="(val: boolean) => onColumnToggle(f.column_name||f.name, val)">
          {{ f.name }}
        </el-checkbox>
        <div class="system-col-divider">系统列</div>
        <el-checkbox :model-value="form.columns.includes('created_at')" size="small"
          @change="(val: boolean) => onColumnToggle('created_at', val)">
          创建时间
        </el-checkbox>
        <el-checkbox :model-value="form.columns.includes('updated_at')" size="small"
          @change="(val: boolean) => onColumnToggle('updated_at', val)">
          更新时间
        </el-checkbox>
      </div>
    </div>

    <div class="editor-section">
      <div class="editor-label">每页条数</div>
      <el-select v-model="form.pageSize" style="width:100%" @change="emitUpdate">
        <el-option :value="10" label="10 条/页" />
        <el-option :value="20" label="20 条/页" />
        <el-option :value="50" label="50 条/页" />
        <el-option :value="100" label="100 条/页" />
        <el-option :value="200" label="200 条/页" />
      </el-select>
    </div>

    <div class="editor-section">
      <div class="editor-label">样式</div>
      <div class="switch-list">
        <div class="switch-item"><span>斑马纹</span><el-switch v-model="form.stripe" size="small" @change="emitUpdate" /></div>
        <div class="switch-item"><span>边框</span><el-switch v-model="form.bordered" size="small" @change="emitUpdate" /></div>
      </div>
    </div>

    <div class="editor-section">
      <div class="editor-label">操作列</div>
      <div class="switch-list">
        <div class="switch-item"><span>显示操作列 (新建/编辑/删除)</span><el-switch v-model="form.showActions" size="small" @change="emitUpdate" /></div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.table-editor { display: flex; flex-direction: column; gap: 4px; }
.editor-section { margin-bottom: 12px; }
.editor-label { font-size: 12px; font-weight: 500; color: #595959; margin-bottom: 6px; }
.column-checkboxes { display: flex; flex-wrap: wrap; gap: 6px; max-height: 200px; overflow-y: auto; padding: 8px; background: #fff; border: 1px solid #e8e8e8; border-radius: 6px; }
.system-col-divider { width: 100%; font-size: 11px; color: #b0b0b0; padding-top: 6px; margin-top: 4px; border-top: 1px dashed #e8e8e8; }
.switch-list { display: flex; flex-direction: column; gap: 8px; }
.switch-item { display: flex; align-items: center; justify-content: space-between; padding: 6px 10px; background: #fff; border: 1px solid #e8e8e8; border-radius: 6px; font-size: 13px; }
</style>
