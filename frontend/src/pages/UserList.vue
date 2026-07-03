<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus } from '@element-plus/icons-vue'
import { listUsers, createUser, updateUser, deleteUser, setUserRoles, listRoles } from '../api'

const loading = ref(false)
const users = ref<any[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)

// 创建/编辑对话框
const dialogVisible = ref(false)
const dialogTitle = ref('创建用户')
const editingUser = ref<any>(null)
const form = ref({
  username: '', password: '', email: '', display_name: '', organization_id: null as number | null,
})

// 角色分配对话框
const roleDialogVisible = ref(false)
const roleUserId = ref(0)
const roleForm = ref({ role_id: 0 })
const roles = ref<any[]>([])

async function fetchUsers() {
  loading.value = true
  try {
    const resp = await listUsers({ page: page.value, page_size: pageSize.value })
    users.value = resp.data || []
    total.value = resp.meta?.total || 0
  } catch {
    ElMessage.error('获取用户列表失败')
  } finally {
    loading.value = false
  }
}

function openCreate() {
  dialogTitle.value = '创建用户'
  editingUser.value = null
  form.value = { username: '', password: '', email: '', display_name: '', organization_id: null }
  dialogVisible.value = true
}

function openEdit(user: any) {
  dialogTitle.value = '编辑用户'
  editingUser.value = user
  form.value = {
    username: user.username,
    password: '',
    email: user.email || '',
    display_name: user.display_name || '',
    organization_id: user.organization_id || null,
  }
  dialogVisible.value = true
}

async function handleSave() {
  try {
    if (editingUser.value) {
      const data: Record<string, any> = {}
      if (form.value.email !== editingUser.value.email) data.email = form.value.email
      if (form.value.display_name !== editingUser.value.display_name) data.display_name = form.value.display_name
      if (form.value.password) data.password = form.value.password
      if (form.value.organization_id !== editingUser.value.organization_id) data.organization_id = form.value.organization_id
      await updateUser(editingUser.value.id, data)
      ElMessage.success('用户更新成功')
    } else {
      await createUser(form.value as any)
      ElMessage.success('用户创建成功')
    }
    dialogVisible.value = false
    fetchUsers()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error?.message || '操作失败')
  }
}

async function handleDelete(user: any) {
  try {
    await ElMessageBox.confirm(`确定要删除用户 "${user.display_name || user.username}" 吗？`, '删除确认', {
      type: 'warning', confirmButtonText: '删除', cancelButtonText: '取消',
    })
    await deleteUser(user.id)
    ElMessage.success('用户已删除')
    fetchUsers()
  } catch { /* cancelled */ }
}

async function openRoleDialog(user: any) {
  roleUserId.value = user.id
  roleForm.value = { role_id: 0 }
  try {
    const rResp = await listRoles()
    roles.value = rResp.data || []
  } catch {
    ElMessage.error('获取角色列表失败')
  }
  roleDialogVisible.value = true
}

async function handleAssignRole() {
  if (!roleForm.value.role_id) {
    ElMessage.warning('请选择角色')
    return
  }
  try {
    await setUserRoles(roleUserId.value, roleForm.value.role_id)
    ElMessage.success('角色分配成功')
    roleDialogVisible.value = false
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error?.message || '角色分配失败')
  }
}

function onPageChange(p: number) {
  page.value = p
  fetchUsers()
}

onMounted(fetchUsers)
</script>

<template>
  <div class="admin-page">
    <div class="page-header">
      <h2>用户管理</h2>
      <el-button type="primary" :icon="Plus" @click="openCreate">创建用户</el-button>
    </div>

    <el-table v-loading="loading" :data="users" stripe border style="width:100%">
      <el-table-column prop="id" label="ID" width="70" />
      <el-table-column prop="username" label="用户名" min-width="120" />
      <el-table-column prop="display_name" label="显示名" min-width="120" />
      <el-table-column prop="email" label="邮箱" min-width="160" />
      <el-table-column label="组织" min-width="120">
        <template #default="{ row }">
          {{ row.organization?.name || '-' }}
        </template>
      </el-table-column>
      <el-table-column prop="status" label="状态" width="90">
        <template #default="{ row }">
          <el-tag :type="row.status === 'active' ? 'success' : 'danger'" size="small">
            {{ row.status === 'active' ? '正常' : '禁用' }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column label="操作" width="220" fixed="right">
        <template #default="{ row }">
          <el-button size="small" type="primary" link @click="openRoleDialog(row)">分配角色</el-button>
          <el-button size="small" link @click="openEdit(row)">编辑</el-button>
          <el-button size="small" type="danger" link @click="handleDelete(row)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>

    <div class="page-pagination">
      <el-pagination
        v-model:current-page="page"
        :page-size="pageSize"
        :total="total"
        layout="prev, pager, next, total"
        @current-change="onPageChange"
      />
    </div>

    <!-- 创建/编辑对话框 -->
    <el-dialog v-model="dialogVisible" :title="dialogTitle" width="480px" destroy-on-close>
      <el-form label-width="80px">
        <el-form-item label="用户名" required>
          <el-input v-model="form.username" :disabled="!!editingUser" maxlength="64" />
        </el-form-item>
        <el-form-item label="密码">
          <el-input v-model="form.password" type="password" show-password
            :placeholder="editingUser ? '留空则不修改' : '至少6位'"
            maxlength="128" />
        </el-form-item>
        <el-form-item label="显示名">
          <el-input v-model="form.display_name" maxlength="128" />
        </el-form-item>
        <el-form-item label="邮箱">
          <el-input v-model="form.email" maxlength="128" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleSave"
          :disabled="!editingUser && (!form.username || !form.password)">
          {{ editingUser ? '保存' : '创建' }}
        </el-button>
      </template>
    </el-dialog>

    <!-- 角色分配对话框 -->
    <el-dialog v-model="roleDialogVisible" title="分配角色" width="440px" destroy-on-close>
      <el-form label-width="80px">
        <el-form-item label="选择角色">
          <el-select v-model="roleForm.role_id" placeholder="请选择角色" style="width:100%">
            <el-option v-for="r in roles" :key="r.id" :label="r.name" :value="r.id">
              <span>{{ r.name }}</span>
              <span style="float:right;color:var(--el-text-color-secondary);font-size:13px">
                {{ r.project?.name || r.project_id ? '项目角色' : '全局' }}
              </span>
            </el-option>
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="roleDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleAssignRole">确定分配</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.admin-page {
  padding: 24px;
}

.page-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 20px;
}

.page-header h2 {
  margin: 0;
  font-size: 20px;
  font-weight: 600;
}

.page-pagination {
  display: flex;
  justify-content: flex-end;
  margin-top: 16px;
}
</style>
