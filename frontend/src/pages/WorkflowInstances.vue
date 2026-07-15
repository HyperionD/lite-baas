<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { listWorkflowInstances, listWorkflows, cancelWorkflowInstance } from '../api'
import { useAuthStore } from '../stores/auth'

const router = useRouter()
const instances = ref<any[]>([])
const authStore = useAuthStore()
const workflows = ref<any[]>([])
const loading = ref(false)
const filterDefId = ref<number | null>(null)
const filterStatus = ref('')

const filterMine = ref(false)
const statusOptions = [
  { value: 'running', label: '运行中' },
  { value: 'completed', label: '已完成' },
  { value: 'cancelled', label: '已取消' },
  { value: 'rejected', label: '已驳回' },
]

const statusTypeMap: Record<string, string> = {
  running: 'primary',
  completed: 'success',
  cancelled: 'info',
  rejected: 'danger',
}

async function fetchInstances() {
  loading.value = true
  try {
    const params: Record<string, any> = {}
    if (filterDefId.value) params.definition_id = filterDefId.value
    if (filterStatus.value) params.status = filterStatus.value
    if (filterMine.value && authStore.user?.id) params.initiated_by = authStore.user.id
    const resp = await listWorkflowInstances(params)
    instances.value = resp.data || []
  } catch { /* ignore */ }
  finally { loading.value = false }
}

async function fetchWorkflows() {
  try {
    const resp = await listWorkflows()
    workflows.value = resp.data || []
  } catch { workflows.value = [] }
}

async function handleCancel(id: number) {
  try {
    await ElMessageBox.confirm('确定要取消此流程实例吗？', '提示', { type: 'warning' })
    await cancelWorkflowInstance(id)
    ElMessage.success('已取消')
    await fetchInstances()
  } catch { /* ignore */ }
}

onMounted(() => { fetchWorkflows(); fetchInstances() })
</script>

<template>
  <div class="page-shell">
    <el-card class="page-card">
      <div class="page-header">
        <span class="page-title">流程实例</span>
      </div>

      <div class="filter-bar">
        <el-select v-model="filterDefId" size="small" clearable placeholder="按流程筛选" style="width:200px;margin-right:12px" @change="fetchInstances">
          <el-option v-for="wf in workflows" :key="wf.id" :label="wf.name" :value="wf.id" />
        </el-select>
        <el-select v-model="filterStatus" size="small" clearable placeholder="按状态筛选" style="width:140px;margin-right:12px" @change="fetchInstances">
          <el-option v-for="s in statusOptions" :key="s.value" :label="s.label" :value="s.value" />
        </el-select>
        <el-switch v-model="filterMine" active-text="我的发起" @change="fetchInstances" style="margin-left:12px" />
      </div>

      <el-table :data="instances" v-loading="loading" stripe style="width:100%">
        <el-table-column prop="definition_name" label="流程定义" min-width="160" />
        <el-table-column prop="initiator_name" label="发起人" width="120" />
        <el-table-column prop="business_key" label="记录 ID" width="120" />
        <el-table-column prop="source_collection" label="来源集合" width="140" />
        <el-table-column label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="statusTypeMap[row.status] || 'info'" size="small">
              {{ statusOptions.find(s => s.value === row.status)?.label || row.status }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="创建时间" width="180" />
        <el-table-column label="操作" width="180" fixed="right">
          <template #default="{ row }">
            <el-button size="small" type="primary" link @click="router.push(`/workflow-instances/${row.id}`)">详情</el-button>
            <el-button v-if="row.status === 'running'" size="small" type="danger" link @click="handleCancel(row.id)">取消</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>
  </div>
</template>

<style scoped>
.page-shell { padding: 24px; }
.page-card { margin-bottom: 24px; }
.page-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 16px; }
.page-title { font-size: 18px; font-weight: 600; }
.filter-bar { display: flex; align-items: center; margin-bottom: 16px; }
</style>
