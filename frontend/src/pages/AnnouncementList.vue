<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus } from '@element-plus/icons-vue'
import { listAnnouncements, createAnnouncement, updateAnnouncement, deleteAnnouncement } from '../api'
import { useAuthStore } from '../stores/auth'
import { formatTime } from '../utils/time'

const loading = ref(false)
const list = ref<any[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)

const dialogVisible = ref(false)
const isEdit = ref(false)
const editingId = ref(0)
const form = ref({ title: '', content: '', status: 'draft' })

async function fetchList() {
  loading.value = true
  try {
    const res = await listAnnouncements({ page: page.value, page_size: pageSize.value })
    list.value = res.data || []
    total.value = res.meta?.total || 0
  } catch { /* ignore */ }
  finally { loading.value = false }
}

function openCreate() {
  if (!useAuthStore().hasPermission('announcement:write')) {
    ElMessage.warning('无权限：暂无公告创建权限')
    return
  }
  isEdit.value = false
  editingId.value = 0
  form.value = { title: '', content: '', status: 'draft' }
  dialogVisible.value = true
}

function openEdit(row: any) {
  if (!useAuthStore().hasPermission('announcement:write')) {
    ElMessage.warning('无权限：暂无公告编辑权限')
    return
  }
  isEdit.value = true
  editingId.value = row.id
  form.value = { title: row.title, content: row.content, status: row.status }
  dialogVisible.value = true
}

async function handleSave() {
  try {
    if (isEdit.value) {
      await updateAnnouncement(editingId.value, form.value)
      ElMessage.success('已更新')
    } else {
      await createAnnouncement(form.value)
      ElMessage.success('已创建')
    }
    dialogVisible.value = false
    fetchList()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error?.message || '操作失败')
  }
}

async function handleDelete(row: any) {
  if (!useAuthStore().hasPermission('announcement:write')) {
    ElMessage.warning('无权限：暂无公告删除权限')
    return
  }
  try {
    await ElMessageBox.confirm(`确定删除公告「${row.title}」？`, '提示', { type: 'warning' })
    await deleteAnnouncement(row.id)
    ElMessage.success('已删除')
    fetchList()
  } catch { /* ignore */ }
}

function onPageChange(p: number) {
  page.value = p
  fetchList()
}

onMounted(fetchList)
</script>

<template>
  <div class="page-container">
    <div class="page-header">
      <el-button type="primary" :icon="Plus" @click="openCreate">创建公告</el-button>
    </div>
    <div class="page-body">
      <el-table v-loading="loading" :data="list" stripe border style="width:100%">
        <el-table-column prop="title" label="标题" min-width="160" />
        <el-table-column label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="row.status === 'published' ? 'success' : 'info'" size="small">
              {{ row.status === 'published' ? '已发布' : '草稿' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="发布时间" width="180">
          <template #default="{ row }">{{ formatTime(row.created_at) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="140" fixed="right">
          <template #default="{ row }">
            <el-button size="small" link @click="openEdit(row)">编辑</el-button>
            <el-button size="small" type="danger" link @click="handleDelete(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
      <div class="page-pagination" v-if="total > 0">
        <el-pagination
          v-model:current-page="page"
          :page-size="pageSize"
          :total="total"
          layout="prev, pager, next, total"
          @current-change="onPageChange"
        />
      </div>
    </div>

    <el-dialog v-model="dialogVisible" :title="isEdit ? '编辑公告' : '创建公告'" width="600px">
      <el-form label-width="80px">
        <el-form-item label="标题" required>
          <el-input v-model="form.title" maxlength="128" placeholder="公告标题" />
        </el-form-item>
        <el-form-item label="内容">
          <el-input v-model="form.content" type="textarea" :rows="6" maxlength="5000" placeholder="公告内容" />
        </el-form-item>
        <el-form-item label="状态">
          <el-switch v-model="form.status" active-value="published" inactive-value="draft" active-text="发布" inactive-text="草稿" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleSave">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.page-pagination {
  display: flex;
  justify-content: flex-end;
  padding: 12px 0 0;
}
</style>
