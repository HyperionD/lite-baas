<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus } from '@element-plus/icons-vue'
import { listUsers, createUser, updateUser, deleteUser, listRoles, getUserRoles, setUserRoles } from '../api'
import { useAuthStore } from '../stores/auth'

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

// 角色选择
const allRoles = ref<any[]>([])
const selectedRoleIds = ref<number[]>([])

async function fetchAllRoles() {
  try {
    const resp = await listRoles()
    allRoles.value = resp.data || []
  } catch { allRoles.value = [] }
}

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
  if (!useAuthStore().hasPermission('user:write')) {
    ElMessage.warning('无权限：暂无用户创建权限')
    return
  }
  dialogTitle.value = '创建用户'
  editingUser.value = null
  form.value = { username: '', password: '', email: '', display_name: '', organization_id: null }
  selectedRoleIds.value = []
  fetchAllRoles()
  dialogVisible.value = true
}

function openEdit(user: any) {
  if (!useAuthStore().hasPermission('user:write')) {
    ElMessage.warning('无权限：暂无用户编辑权限')
    return
  }
  dialogTitle.value = '编辑用户'
  editingUser.value = user
  form.value = {
    username: user.username,
    password: '',
    email: user.email || '',
    display_name: user.display_name || '',
    organization_id: user.organization_id || null,
  }
  fetchAllRoles()
  // 加载用户角色
  getUserRoles(user.id).then(resp => {
    selectedRoleIds.value = (resp.data || []).map((r: any) => r.id)
  }).catch(() => {
    selectedRoleIds.value = []
  })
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
      await setUserRoles(editingUser.value.id, selectedRoleIds.value)
      ElMessage.success('用户更新成功')
    } else {
      const resp = await createUser(form.value as any)
      await setUserRoles(resp.data.id, selectedRoleIds.value)
      ElMessage.success('用户创建成功')
    }
    dialogVisible.value = false
    fetchUsers()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error?.message || '操作失败')
  }
}

async function handleDelete(user: any) {
  if (!useAuthStore().hasPermission('user:write')) {
    ElMessage.warning('无权限：暂无用户删除权限')
    return
  }
  try {
    await ElMessageBox.confirm(`确定要删除用户 "${user.display_name || user.username}" 吗？`, '删除确认', {
      type: 'warning', confirmButtonText: '删除', cancelButtonText: '取消',
    })
    await deleteUser(user.id)
    ElMessage.success('用户已删除')
    fetchUsers()
  } catch { /* cancelled */ }
}

function onPageChange(p: number) {
  page.value = p
  fetchUsers()
}

onMounted(fetchUsers)
</script>

<template>
  <div class="page-container">
    <div class="page-header">
      <el-button type="primary" :icon="Plus" @click="openCreate">创建用户</el-button>
    </div>
    <div class="page-body">
      <div v-if="users.length === 0 && !loading" class="empty-state">
        <el-empty description="暂无用户">
          <el-button type="primary" :icon="Plus" @click="openCreate">创建第一个用户</el-button>
        </el-empty>
      </div>

      <el-table v-else v-loading="loading" :data="users" stripe border style="width:100%">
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

    <!-- 创建/编辑对话框 -->
    <el-dialog v-model="dialogVisible" :title="dialogTitle" width="480px" destroy-on-close>
      <el-form label-width="80px">
        <el-form-item label="用户名" required>
          <el-input v-model="form.username" name="new-username" autocomplete="new-username" :disabled="!!editingUser" maxlength="64" />
        </el-form-item>
        <el-form-item label="密码">
          <el-input v-model="form.password" name="new-password" type="password" autocomplete="new-password" show-password
            :placeholder="editingUser ? '留空则不修改' : '至少6位'"
            maxlength="128" />
        </el-form-item>
        <el-form-item label="显示名">
          <el-input v-model="form.display_name" maxlength="128" />
        </el-form-item>
        <el-form-item label="邮箱">
          <el-input v-model="form.email" maxlength="128" />
        </el-form-item>
        <el-form-item label="角色">
          <el-select v-model="selectedRoleIds" multiple style="width:100%" placeholder="选择角色（多选）">
            <el-option v-for="role in allRoles" :key="role.id" :label="role.name" :value="role.id" />
          </el-select>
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
  </div>
</template>

<style scoped>
.empty-state {
  padding: 80px 0;
  display: flex;
  justify-content: center;
}

.page-pagination {
  display: flex;
  justify-content: flex-end;
  padding: 4px 0;
}
</style>
