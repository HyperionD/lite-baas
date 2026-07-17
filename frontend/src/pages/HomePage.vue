<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { listMyTasks, getWorkflowInstance, approveTask, rejectTask, listCollections, listPages, getLatestAnnouncements } from '../api'
import { formatTime, formatValue } from '../utils/time'

const router = useRouter()

const tasks = ref<any[]>([])
const announcements = ref<any[]>([])
const collectionCount = ref(0)
const pageCount = ref(0)
const loading = ref(true)

// 审批对话框
const approveVisible = ref(false)
const currentTask = ref<any>(null)
const approveComment = ref('')
const businessData = ref<Record<string, any>>({})

async function loadData() {
  loading.value = true
  try {
    const [taskRes, annRes, colRes, pageRes] = await Promise.all([
      listMyTasks(),
      getLatestAnnouncements(5),
      listCollections(),
      listPages(),
    ])
    tasks.value = Array.isArray(taskRes) ? taskRes : (taskRes.data || [])
    announcements.value = Array.isArray(annRes) ? annRes : (annRes.data || [])
    collectionCount.value = Array.isArray(colRes) ? colRes.length : (colRes.data?.length || 0)
    pageCount.value = Array.isArray(pageRes) ? pageRes.length : (pageRes.data?.length || 0)
  } catch { /* ignore */ }
  finally { loading.value = false }
}

async function openApprove(task: any) {
  currentTask.value = task
  approveComment.value = ''
  try {
    const resp = await getWorkflowInstance(task.instance_id)
    const inst = resp.data || resp
    businessData.value = inst?.business_data ? JSON.parse(inst.business_data) : {}
  } catch {
    businessData.value = {}
  }
  approveVisible.value = true
}

async function handleApprove() {
  if (!currentTask.value) return
  try {
    await approveTask(currentTask.value.id, { comment: approveComment.value })
    ElMessage.success('已审批通过')
    approveVisible.value = false
    loadData()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error?.message || '审批失败')
  }
}

async function handleReject() {
  if (!currentTask.value) return
  try {
    await rejectTask(currentTask.value.id, { comment: approveComment.value })
    ElMessage.success('已驳回')
    approveVisible.value = false
    loadData()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error?.message || '驳回失败')
  }
}

onMounted(loadData)
</script>

<template>
  <div class="home-page">
    <!-- 待办流程 -->
    <div class="section-card">
      <div class="section-header">
        <span class="section-title">待办流程</span>
        <el-button link type="primary" size="small" @click="router.push('/workflow-tasks')">去我的待办 →</el-button>
      </div>
      <el-table :data="tasks" v-loading="loading" stripe style="width:100%" v-if="tasks.length > 0">
        <el-table-column prop="node_name" label="节点名称" min-width="140" />
        <el-table-column prop="instance_name" label="所属流程" min-width="140" />
        <el-table-column label="创建时间" width="170">
          <template #default="{ row }">{{ formatTime(row.created_at) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="100" fixed="right">
          <template #default="{ row }">
            <el-button size="small" type="primary" @click="openApprove(row)">审批</el-button>
          </template>
        </el-table-column>
      </el-table>
      <div v-else-if="!loading" class="empty-hint">暂无待办流程</div>
    </div>

    <!-- 系统公告 -->
    <div class="section-card">
      <div class="section-header">
        <span class="section-title">系统公告</span>
      </div>
      <div v-if="announcements.length === 0 && !loading" class="empty-hint">暂无公告</div>
      <div v-for="ann in announcements" :key="ann.id" class="announcement-item">
        <div class="ann-title-row">
          <div class="ann-title">
            <el-tag size="small" type="info" style="margin-right:8px;flex-shrink:0">公告</el-tag>
            {{ ann.title }}
          </div>
          <div class="ann-meta">{{ formatTime(ann.created_at) }}</div>
        </div>
        <div class="ann-content" v-if="ann.content">{{ ann.content }}</div>
      </div>
    </div>

    <!-- 统计概览 -->
    <div class="stats-row">
      <div class="stat-card">
        <div class="stat-number">{{ tasks.length }}</div>
        <div class="stat-label">待办事项</div>
      </div>
      <div class="stat-card">
        <div class="stat-number">{{ collectionCount }}</div>
        <div class="stat-label">数据表</div>
      </div>
      <div class="stat-card">
        <div class="stat-number">{{ pageCount }}</div>
        <div class="stat-label">应用页面</div>
      </div>
    </div>

    <!-- 审批对话框 -->
    <el-dialog v-model="approveVisible" title="审批任务" width="600px">
      <template v-if="currentTask">
        <div class="task-info">
          <div class="info-row"><span class="info-label">节点：</span>{{ currentTask.node_name }}</div>
          <div class="info-row"><span class="info-label">流程：</span>{{ currentTask.instance_name }}</div>
        </div>
        <div v-if="Object.keys(businessData).length > 0" style="margin-bottom:16px">
          <div style="font-size:14px;font-weight:600;margin-bottom:8px;color:#0F172A">业务数据</div>
          <div class="data-list">
            <div v-for="(v, k) in businessData" :key="k" class="data-row">
              <span class="data-key">{{ k }}：</span>
              <span class="data-val">{{ formatValue(v) }}</span>
            </div>
          </div>
        </div>
        <div>
          <div style="font-size:14px;font-weight:600;margin-bottom:8px;color:#0F172A">审批意见</div>
          <el-input v-model="approveComment" type="textarea" :rows="3" placeholder="请输入审批意见（可选）" />
        </div>
      </template>
      <template #footer>
        <el-button @click="approveVisible = false">取消</el-button>
        <el-button type="danger" @click="handleReject">驳回</el-button>
        <el-button type="primary" @click="handleApprove">通过</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.home-page {
  padding: 16px;
  display: flex;
  flex-direction: column;
  gap: 16px;
  max-width: 1200px;
  margin: 0 auto;
}

.section-card {
  background: #FFFFFF;
  border-radius: 10px;
  border: 1px solid #E2E8F0;
  box-shadow: 0 1px 3px rgba(0,0,0,0.04);
  padding: 20px;
}

.section-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 16px;
}

.section-title {
  font-size: 16px;
  font-weight: 600;
  color: #0F172A;
}

.empty-hint {
  text-align: center;
  color: #94A3B8;
  padding: 32px 0;
  font-size: 14px;
}

.announcement-item {
  padding: 12px 0;
  border-bottom: 1px solid #F1F5F9;
}

.announcement-item:last-child {
  border-bottom: none;
}

.ann-title-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.ann-title {
  display: flex;
  align-items: center;
  font-size: 15px;
  font-weight: 500;
  color: #0F172A;
  min-width: 0;
}

.ann-meta {
  font-size: 12px;
  color: #94A3B8;
  white-space: nowrap;
  flex-shrink: 0;
  margin-left: 16px;
}

.ann-content {
  font-size: 13px;
  color: #64748B;
  margin-top: 8px;
  line-height: 1.6;
  white-space: pre-wrap;
}

.stats-row {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 16px;
}

.stat-card {
  background: #FFFFFF;
  border-radius: 10px;
  border: 1px solid #E2E8F0;
  box-shadow: 0 1px 3px rgba(0,0,0,0.04);
  padding: 20px;
  text-align: center;
}

.stat-number {
  font-size: 32px;
  font-weight: 700;
  color: #6366F1;
  line-height: 1.2;
}

.stat-label {
  font-size: 13px;
  color: #64748B;
  margin-top: 4px;
}

/* 审批对话框样式 */
.task-info { margin-bottom: 16px; }
.info-row { font-size: 14px; margin-bottom: 8px; color: #334155; }
.info-label { color: #94A3B8; margin-right: 8px; }
.data-list { background: #F8FAFC; padding: 12px 16px; border-radius: 8px; border: 1px solid #F1F5F9; }
.data-row { font-size: 13px; margin-bottom: 4px; }
.data-key { color: #64748B; }
.data-val { color: #0F172A; }
</style>
