<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { listWorkflows, createWorkflow, publishWorkflow, deleteWorkflow } from '../api'
import { useAuthStore } from '../stores/auth'
import { formatTime } from '../utils/time'

const router = useRouter()
const workflows = ref<any[]>([])
const loading = ref(false)
const dialogVisible = ref(false)
const form = ref({ name: '', slug: '', description: '' })
const activeTab = ref('definitions')

async function fetchList() {
  loading.value = true
  try {
    const resp = await listWorkflows()
    workflows.value = resp.data || []
  } catch { /* ignore */ }
  finally { loading.value = false }
}

function openCreateDialog() {
  if (!useAuthStore().hasPermission('workflow:write')) {
    ElMessage.warning('无权限：暂无流程创建权限')
    return
  }
  form.value = { name: '', slug: '', description: '' }
  dialogVisible.value = true
}

async function handleCreate() {
  if (!form.value.name.trim() || !form.value.slug.trim()) {
    ElMessage.warning('名称和标识不能为空')
    return
  }
  try {
    await createWorkflow(form.value)
    ElMessage.success('创建成功')
    dialogVisible.value = false
    await fetchList()
  } catch (e: any) {
    ElMessage.error(e?.response?.data?.error?.message || '创建失败')
  }
}

async function handlePublish(id: number) {
  try {
    await publishWorkflow(id)
    ElMessage.success('发布成功')
    await fetchList()
  } catch (e: any) {
    ElMessage.error(e?.response?.data?.error?.message || '发布失败')
  }
}

async function handleDelete(id: number) {
  if (!useAuthStore().hasPermission('workflow:write')) {
    ElMessage.warning('无权限：暂无流程删除权限')
    return
  }
  try {
    await ElMessageBox.confirm('确定要删除此流程吗？', '提示', { type: 'warning' })
    await deleteWorkflow(id)
    ElMessage.success('删除成功')
    await fetchList()
  } catch { /* ignore */ }
}

onMounted(fetchList)
</script>

<template>
  <div class="page-container">
    <el-tabs v-model="activeTab">
      <el-tab-pane label="流程定义" name="definitions">
          <div class="page-header">
            <el-button type="primary" size="small" @click="openCreateDialog">新建流程</el-button>
          </div>
          <div class="page-body">
          <el-table :data="workflows" v-loading="loading" stripe style="width:100%">
            <el-table-column prop="name" label="名称" min-width="160" />
            <el-table-column prop="slug" label="标识" min-width="120" />
            <el-table-column prop="version" label="版本" width="80" />
            <el-table-column label="状态" width="100">
              <template #default="{ row }">
                <el-tag :type="row.status === 'published' ? 'success' : 'info'" size="small">
                  {{ row.status === 'published' ? '已发布' : '草稿' }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column label="创建时间" width="180">
              <template #default="{ row }">{{ formatTime(row.created_at) }}</template>
            </el-table-column>
            <el-table-column label="操作" width="240" fixed="right">
              <template #default="{ row }">
                <el-button size="small" type="primary" link @click="router.push(`/workflows/${row.id}/designer`)">设计</el-button>
                <el-button v-if="row.status !== 'published'" size="small" type="success" link @click="handlePublish(row.id)">发布</el-button>
                <el-button size="small" type="danger" link @click="handleDelete(row.id)">删除</el-button>
              </template>
            </el-table-column>
          </el-table>
        </div>
      </el-tab-pane>
    </el-tabs>

    <el-dialog v-model="dialogVisible" title="新建流程" width="500px">
      <el-form :model="form" label-width="80px">
        <el-form-item label="名称" required>
          <el-input v-model="form.name" placeholder="如：请假审批" maxlength="128" />
        </el-form-item>
        <el-form-item label="标识" required>
          <el-input v-model="form.slug" placeholder="如：leave-approval" maxlength="128" />
        </el-form-item>
        <el-form-item label="描述">
          <el-input v-model="form.description" type="textarea" :rows="3" maxlength="2000" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleCreate">创建</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
</style>
