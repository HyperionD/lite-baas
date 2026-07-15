<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { listMyTasks, getWorkflowInstance, approveTask, rejectTask } from '../api'

const tasks = ref<any[]>([])
const loading = ref(false)
const dialogVisible = ref(false)
const currentTask = ref<any>(null)
const approveComment = ref('')
const businessData = ref<Record<string, any>>({})

async function loadTasks() {
  loading.value = true
  try {
    const resp = await listMyTasks()
    tasks.value = resp.data || []
  } catch { /* ignore */ }
  finally { loading.value = false }
}

async function openApprove(task: any) {
  currentTask.value = task
  approveComment.value = ''
  try {
    const resp = await getWorkflowInstance(task.instance_id)
    const inst = resp.data
    if (inst?.business_data) {
      businessData.value = JSON.parse(inst.business_data)
    } else {
      businessData.value = {}
    }
  } catch { businessData.value = {} }
  dialogVisible.value = true
}

async function handleApprove() {
  if (!currentTask.value) return
  try {
    await approveTask(currentTask.value.id, { comment: approveComment.value })
    ElMessage.success('已通过')
    dialogVisible.value = false
    await loadTasks()
  } catch (e: any) {
    ElMessage.error(e?.response?.data?.error?.message || '操作失败')
  }
}

async function handleReject() {
  if (!currentTask.value) return
  try {
    await ElMessageBox.confirm('确定要驳回此任务吗？', '提示', { type: 'warning' })
    await rejectTask(currentTask.value.id, { comment: approveComment.value })
    ElMessage.success('已驳回')
    dialogVisible.value = false
    await loadTasks()
  } catch { /* ignore */ }
}

onMounted(loadTasks)
</script>

<template>
  <div class="page-shell">
    <el-card class="page-card">
      <div class="page-header">
        <span class="page-title">我的待办</span>
      </div>
      <el-table :data="tasks" v-loading="loading" stripe style="width:100%">
        <el-table-column prop="node_name" label="节点名称" min-width="160" />
        <el-table-column prop="instance_name" label="所属流程" min-width="160" />
        <el-table-column prop="assignee_name" label="审批人" width="120" />
        <el-table-column label="状态" width="100">
          <template #default>
            <el-tag type="warning" size="small">待审批</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="创建时间" width="180" />
        <el-table-column label="操作" width="120" fixed="right">
          <template #default="{ row }">
            <el-button size="small" type="primary" @click="openApprove(row)">审批</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <el-dialog v-model="dialogVisible" title="审批任务" width="600px">
      <template v-if="currentTask">
        <div class="task-info">
          <div class="info-row"><span class="info-label">节点：</span>{{ currentTask.node_name }}</div>
          <div class="info-row"><span class="info-label">流程：</span>{{ currentTask.instance_name }}</div>
        </div>
        <div v-if="Object.keys(businessData).length > 0" class="business-data-section">
          <div class="section-title">业务数据</div>
          <div class="data-list">
            <div v-for="(v, k) in businessData" :key="k" class="data-row">
              <span class="data-key">{{ k }}：</span>
              <span class="data-val">{{ v }}</span>
            </div>
          </div>
        </div>
        <div class="comment-section">
          <div class="section-title">审批意见</div>
          <el-input v-model="approveComment" type="textarea" :rows="3" placeholder="请输入审批意见（可选）" />
        </div>
      </template>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="danger" @click="handleReject">驳回</el-button>
        <el-button type="primary" @click="handleApprove">通过</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.page-shell { padding: 24px; }
.page-card { margin-bottom: 24px; }
.page-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 16px; }
.page-title { font-size: 18px; font-weight: 600; }
.task-info { margin-bottom: 16px; }
.info-row { font-size: 14px; margin-bottom: 8px; color: #333; }
.info-label { color: #999; margin-right: 8px; }
.business-data-section, .comment-section { margin-bottom: 16px; }
.section-title { font-size: 14px; font-weight: 600; margin-bottom: 8px; color: #333; }
.data-list { background: #f5f7fa; padding: 12px; border-radius: 6px; }
.data-row { font-size: 13px; margin-bottom: 4px; }
.data-key { color: #666; }
.data-val { color: #333; }
</style>
