<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus } from '@element-plus/icons-vue'
import { listRoles, createRole, updateRole, deleteRole, listPermissions, listProjects } from '../api'

const loading = ref(false)
const roles = ref<any[]>([])

// 创建/编辑对话框
const dialogVisible = ref(false)
const dialogTitle = ref('创建角色')
const editingRole = ref<any>(null)
const form = ref({ name: '', slug: '', description: '', project_id: null as number | null })
const projects = ref<any[]>([])

// 权限编辑
const allPermissions = ref<any[]>([])
const selectedPermissions = ref<number[]>([])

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

async function loadPermissions() {
  try {
    const resp = await listPermissions()
    allPermissions.value = resp.data || []
  } catch { /* ignore */ }
}

async function loadProjects() {
  try {
    const resp = await listProjects()
    projects.value = resp.data || []
  } catch { /* ignore */ }
}

function openCreate() {
  dialogTitle.value = '创建角色'
  editingRole.value = null
  form.value = { name: '', slug: '', description: '', project_id: null }
  selectedPermissions.value = []
  dialogVisible.value = true
}

function openEdit(role: any) {
  dialogTitle.value = '编辑角色'
  editingRole.value = role
  form.value = {
    name: role.name,
    slug: role.slug,
    description: role.description || '',
    project_id: role.project_id || null,
  }
  selectedPermissions.value = (role.permissions || []).map((p: any) => p.id)
  dialogVisible.value = true
}

async function handleSave() {
  try {
    const data = {
      name: form.value.name,
      slug: form.value.slug,
      description: form.value.description,
      permission_ids: selectedPermissions.value,
      project_id: form.value.project_id || undefined,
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

// 按 resource 分组权限
const groupedPermissions = () => {
  const groups: Record<string, any[]> = {}
  for (const p of allPermissions.value) {
    const r = p.resource
    if (!groups[r]) groups[r] = []
    groups[r].push(p)
  }
  return groups
}

const resourceLabels: Record<string, string> = {
  project: '项目',
  collection: '数据表',
  data: '数据',
  rbac: '权限管理',
}

onMounted(() => {
  fetchRoles()
  loadPermissions()
  loadProjects()
})
</script>

<template>
  <div class="admin-page">
    <div class="page-header">
      <h2>角色管理</h2>
      <el-button type="primary" :icon="Plus" @click="openCreate">创建角色</el-button>
    </div>

    <el-table v-loading="loading" :data="roles" stripe border style="width:100%">
      <el-table-column prop="id" label="ID" width="70" />
      <el-table-column prop="name" label="角色名" min-width="120" />
      <el-table-column prop="slug" label="标识" min-width="100" />
      <el-table-column prop="description" label="描述" min-width="200" />
      <el-table-column label="权限数" width="90">
        <template #default="{ row }">
          <el-tag size="small">{{ (row.permissions || []).length }} 项</el-tag>
        </template>
      </el-table-column>
      <el-table-column label="所属项目" min-width="120">
        <template #default="{ row }">
          {{ row.project?.name || '全局' }}
        </template>
      </el-table-column>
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
    <el-dialog v-model="dialogVisible" :title="dialogTitle" width="640px" destroy-on-close>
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
        <el-form-item label="所属项目">
          <el-select v-model="form.project_id" placeholder="选择项目（留空为全局角色）" style="width:100%" clearable>
            <el-option v-for="p in projects" :key="p.id" :label="p.name" :value="p.id" />
          </el-select>
          <div style="color:#999;font-size:12px;margin-top:4px">留空则创建全局角色（对所有项目生效）</div>
        </el-form-item>

        <!-- 权限选择 -->
        <el-form-item label="权限">
          <div class="permission-groups">
            <div v-for="(perms, resource) in groupedPermissions()" :key="resource" class="permission-group">
              <div class="perm-group-title">{{ resourceLabels[resource] || resource }}</div>
              <el-checkbox-group v-model="selectedPermissions" class="perm-checkboxes">
                <el-checkbox v-for="p in perms" :key="p.id" :value="p.id" :label="p.id">
                  {{ p.name }}
                </el-checkbox>
              </el-checkbox-group>
            </div>
          </div>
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

.permission-groups {
  display: flex;
  flex-direction: column;
  gap: 12px;
  width: 100%;
}

.permission-group {
  border: 1px solid #e8e8e8;
  border-radius: 6px;
  padding: 12px;
}

.perm-group-title {
  font-weight: 600;
  font-size: 13px;
  color: #595959;
  margin-bottom: 8px;
  padding-bottom: 6px;
  border-bottom: 1px solid #f0f0f0;
}

.perm-checkboxes {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
}
</style>
