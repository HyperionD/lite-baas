<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { listMyTasks, getWorkflowInstance, approveTask, rejectTask } from '../../api'

const props = defineProps<{ config: Record<string, any>; preview?: boolean }>()
const emit = defineEmits<{
  trigger: [eventName: string, payload?: any]
}>()

const title = computed(() => props.config.title ?? '待办任务')

import { computed } from 'vue'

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
  } catch { tasks.value = [] }
  finally { loading.value = false }
}

async function openApprove(task: any) {
  currentTask.value = task
  approveComment.value = ''
  try {
    const resp = await getWorkflowInstance(task.instance_id)
    const inst = resp.data
    businessData.value = inst?.business_data ? JSON.parse(inst.business_data) : {}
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
    emit('trigger', 'workflow_task_completed')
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
    emit('trigger', 'workflow_task_completed')
  } catch { /* ignore */ }
}

defineExpose({ reload: loadTasks })
onMounted(loadTasks)
</script>

<template>
  <div class="approve-widget">
    <div class="widget-title">{{ title }}</div>
    <div v-if="preview" class="preview-placeholder">流程审批组件（运行时展示待办任务）</div>
    <template v-else>
      <el-table :data="tasks" v-loading="loading" stripe size="small" style="width:100%">
        <el-table-column prop="node_name" label="节点" min-width="100" />
        <el-table-column prop="instance_name" label="流程" min-width="120" />
        <el-table-column prop="created_at" label="时间" width="160" />
        <el-table-column label="操作" width="80" fixed="right">
          <template #default="{ row }">
            <el-button size="small" type="primary" link @click="openApprove(row)">审批</el-button>
          </template>
        </el-table-column>
      </el-table>

      <el-dialog v-model="dialogVisible" title="审批任务" width="500px">
        <template v-if="currentTask">
          <div class="task-info">
            <div class="info-row"><strong>节点：</strong>{{ currentTask.node_name }}</div>
            <div class="info-row"><strong>流程：</strong>{{ currentTask.instance_name }}</div>
          </div>
          <div v-if="Object.keys(businessData).length > 0" class="section">
            <div class="section-title">业务数据</div>
            <div class="data-list">
              <div v-for="(v, k) in businessData" :key="k" class="data-row">{{ k }}: {{ v }}</div>
            </div>
          </div>
          <div class="section">
            <div class="section-title">审批意见</div>
            <el-input v-model="approveComment" type="textarea" :rows="3" placeholder="可选" />
          </div>
        </template>
        <template #footer>
          <el-button @click="dialogVisible = false">取消</el-button>
          <el-button type="danger" @click="handleReject">驳回</el-button>
          <el-button type="primary" @click="handleApprove">通过</el-button>
        </template>
      </el-dialog>
    </template>
  </div>
</template>

<style scoped>
.approve-widget { padding: 12px; }
.widget-title { font-size: 15px; font-weight: 600; margin-bottom: 12px; }
.preview-placeholder { padding: 40px; text-align: center; color: #c0c4cc; border: 1px dashed #e8e8e8; border-radius: 6px; }
.task-info { margin-bottom: 12px; }
.info-row { margin-bottom: 6px; font-size: 14px; }
.section { margin-bottom: 12px; }
.section-title { font-size: 13px; font-weight: 600; margin-bottom: 6px; color: #333; }
.data-list { background: #f5f7fa; padding: 8px 12px; border-radius: 4px; }
.data-row { font-size: 13px; margin-bottom: 2px; }
</style>
