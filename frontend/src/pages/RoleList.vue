<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus } from '@element-plus/icons-vue'
import { listRoles, createRole, updateRole, deleteRole } from '../api'

const loading = ref(false)
const roles = ref<any[]>([])

// 创建/编辑对话框
const dialogVisible = ref(false)
const dialogTitle = ref('创建角色')
const editingRole = ref<any>(null)
const form = ref({ name: '', slug: '', description: '' })

async function fetchRoles() {
  loading.value = true
  try {
    const resp = await listRoles()
    roles.value = resp.data || []
  } catch {
    ElMessage.error('获取角色列表失败')
  } finally {
    loading.value = false
  }
}

function openCreate() {
  dialogTitle.value = '创建角色'
  editingRole.value = null
  form.value = { name: '', slug: '', description: '' }
  dialogVisible.value = true
}

function openEdit(role: any) {
  dialogTitle.value = '编辑角色'
  editingRole.value = role
  form.value = {
    name: role.name,
    slug: role.slug,
    description: role.description || '',
  }
  dialogVisible.value = true
}

async function handleSave() {
  try {
    const data = {
      name: form.value.name,
      slug: form.value.slug,
      description: form.value.description,
    }
    if (editingRole.value) {
      await updateRole(editingRole.value.id, data)
      ElMessage.success('角色更新成功')
    } else {
      await createRole(data)
      ElMessage.success('角色创建成功')
    }
    dialogVisible.value = false
    fetchRoles()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error?.message || '操作失败')
  }
}

async function handleDelete(role: any) {
  if (role.is_system) {
    ElMessage.warning('系统预置角色不可删除')
    return
  }
  try {
    await ElMessageBox.confirm(`确定要删除角色 "${role.name}" 吗？`, '删除确认', {
      type: 'warning', confirmButtonText: '删除', cancelButtonText: '取消',
    })
    await deleteRole(role.id)
    ElMessage.success('角色已删除')
    fetchRoles()
  } catch { /* cancelled */ }
}

onMounted(() => {
  fetchRoles()
})
</script>

<template>
  <div class="admin-page">
    <div class="page-header">
      <h2 class="page-header-title">角色管理</h2>
      <el-button type="primary" :icon="Plus" @click="openCreate">创建角色</el-button>
    </div>

    <div v-if="roles.length === 0 && !loading" class="empty-state">
      <el-empty description="暂无角色">
        <el-button type="primary" :icon="Plus" @click="openCreate">创建第一个角色</el-button>
      </el-empty>
    </div>

    <el-table v-else v-loading="loading" :data="roles" stripe border style="width:100%">
      <el-table-column prop="id" label="ID" width="70" />
      <el-table-column prop="name" label="角色名" min-width="120" />
      <el-table-column prop="slug" label="标识" min-width="100" />
      <el-table-column prop="description" label="描述" min-width="200" />
      <el-table-column label="系统" width="90">
        <template #default="{ row }">
          <el-tag v-if="row.is_system" type="info" size="small">系统</el-tag>
          <el-tag v-else size="small">自定义</el-tag>
        </template>
      </el-table-column>
      <el-table-column label="操作" width="160" fixed="right">
        <template #default="{ row }">
          <el-button size="small" link @click="openEdit(row)">编辑</el-button>
          <el-button size="small" type="danger" link @click="handleDelete(row)" :disabled="row.is_system">删除</el-button>
        </template>
      </el-table-column>
    </el-table>

    <!-- 创建/编辑对话框 -->
    <el-dialog v-model="dialogVisible" :title="dialogTitle" width="480px" destroy-on-close>
      <el-form label-width="80px">
        <el-form-item label="角色名" required>
          <el-input v-model="form.name" maxlength="128" placeholder="如：编辑者" />
        </el-form-item>
        <el-form-item label="标识" required>
          <el-input v-model="form.slug" maxlength="128" placeholder="如：editor" />
        </el-form-item>
        <el-form-item label="描述">
          <el-input v-model="form.description" type="textarea" maxlength="2000" :rows="2" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleSave" :disabled="!form.name || !form.slug">
          {{ editingRole ? '保存' : '创建' }}
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.admin-page {
  padding: 24px;
  max-width: 1440px;
}

.page-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 24px;
}

.empty-state {
  padding: 80px 0;
  display: flex;
  justify-content: center;
}
</style>
