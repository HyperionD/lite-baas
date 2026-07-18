<script setup lang="ts">
import { ref, watch, computed } from 'vue'
import { ElMessage } from 'element-plus'
import { listDataSources, listDataSourceTables, inspectTableColumns } from '../api'

const props = defineProps<{ visible: boolean }>()
const emit = defineEmits(['update:visible', 'imported'])

const dsId = ref<number | null>(null)
const sources = ref<any[]>([])
const tables = ref<string[]>([])
const table = ref('')
const columns = ref<any[]>([])
const loadingCols = ref(false)
const autoAddId = ref(true)
const hasID = computed(() => columns.value.some((c: any) => c.Name?.toLowerCase() === 'id'))

const open = computed({
  get: () => props.visible,
  set: v => emit('update:visible', v),
})

async function loadSources() {
  const res = await listDataSources()
  sources.value = (res.data || []).filter((s: any) => s.driver !== 'sqlite' || s.id === 0)
}
watch(() => props.visible, v => { if (v) loadSources() })

async function onDsChange() {
  if (!dsId.value) { tables.value = []; return }
  const res = await listDataSourceTables(dsId.value)
  tables.value = res.data || []
  table.value = ''
  columns.value = []
}

async function onTableChange() {
  if (!dsId.value || !table.value) return
  loadingCols.value = true
  try {
    const res = await inspectTableColumns(dsId.value, table.value)
    columns.value = res.data || []
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error?.message || '反射失败')
  } finally {
    loadingCols.value = false
  }
}

function confirm() {
  if (!dsId.value || !table.value) {
    ElMessage.warning('请选择数据源和表')
    return
  }
  emit('imported', { datasource_id: dsId.value, source_table: table.value, columns: columns.value, auto_add_id: autoAddId.value })
  open.value = false
}
</script>

<template>
  <el-dialog v-model="open" title="导入已有表" width="640px">
    <el-form label-width="80px">
      <el-form-item label="数据源">
        <el-select v-model="dsId" placeholder="选择数据源" @change="onDsChange" filterable>
          <el-option v-for="s in sources" :key="s.id" :label="`${s.name} (${s.driver})`" :value="s.id" />
        </el-select>
      </el-form-item>
      <el-form-item label="表名">
        <el-select v-model="table" filterable @change="onTableChange" v-loading="loadingCols">
          <el-option v-for="t in tables" :key="t" :label="t" :value="t" />
        </el-select>
      </el-form-item>
      <el-form-item label="字段预览" v-if="columns.length">
        <el-table :data="columns" border size="small" height="240">
          <el-table-column prop="Name" label="列名" />
          <el-table-column prop="DataType" label="原生类型" width="160" />
          <el-table-column prop="LogicalType" label="逻辑类型" width="120" />
          <el-table-column label="可空" width="80">
            <template #default="{ row }">{{ row.IsNullable ? '是' : '否' }}</template>
          </el-table-column>
        </el-table>
      </el-form-item>
      <el-form-item v-if="columns.length > 0 && !hasID">
        <el-alert :closable="false" type="warning" show-icon style="margin-bottom:8px">
          <template #title>源表缺少 id 主键列，编辑和删除功能不可用</template>
        </el-alert>
        <el-checkbox v-model="autoAddId">
          自动添加 id 列作为主键（建议启用）
        </el-checkbox>
      </el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="open = false">取消</el-button>
      <el-button type="primary" @click="confirm">导入</el-button>
    </template>
  </el-dialog>
</template>