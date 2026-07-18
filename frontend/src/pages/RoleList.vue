<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus, Lock } from '@element-plus/icons-vue'
import { listRoles, createRole, updateRole, deleteRole, listPermissions, getRolePermissions, setRolePermissions, getRoleObjectPermissions, setRoleObjectPermissions, listCollections, listMenus, getUserPermissions } from '../api'
import { useAuthStore } from '../stores/auth'

const loading = ref(false)
const roles = ref<any[]>([])

// 创建/编辑对话框
const dialogVisible = ref(false)
const dialogTitle = ref('创建角色')
const editingRole = ref<any>(null)
const activeTab = ref('basic')
const saving = ref(false)

// 表单
const form = ref({ name: '', slug: '', description: '' })

// 权限数据
const allPermissions = ref<any[]>([])
const selectedCodes = ref<string[]>([])
const collectionObjectPerms = ref<{ object_identifier: string; read: boolean; write: boolean }[]>([])
const collections = ref<any[]>([])

// 按模块分组
const groupedPermissions = computed(() => {
  const groups: Record<string, any[]> = {}
  for (const p of allPermissions.value) {
    if (!groups[p.module]) groups[p.module] = []
    groups[p.module].push(p)
  }
  return groups
})

// 集合 write 已勾选时，忽略对象级权限
const hasCollectionWrite = computed(() => selectedCodes.value.includes('collection:write'))

// 菜单列表
const allMenus = ref<any[]>([])

// 拍平菜单树为列表（排除 header，排除已在模块级显示的权限）
const flatMenuItems = computed(() => {
  // 系统预置的权限 code 集合
  const systemCodes = new Set(allPermissions.value.map((p: any) => p.code))
  const result: any[] = []
  function flatten(items: any[]) {
    for (const item of items) {
      if (!item.is_header) {
        // 只保留系统权限表中不存在的 permission_code（即用户自定义的菜单权限）
        if (item.permission_code && !systemCodes.has(item.permission_code)) {
          result.push(item)
        } else if (!item.permission_code) {
          // 公开菜单（无 permission_code）也保留
          result.push(item)
        }
      }
      if (item.children && item.children.length > 0) {
        flatten(item.children)
      }
    }
  }
  flatten(allMenus.value)
  return result
})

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

async function fetchPermissions() {
  try {
    const resp = await listPermissions()
    allPermissions.value = resp.data || []
  } catch {
    allPermissions.value = []
  }
}

async function fetchMenus() {
  try {
    const resp = await listMenus()
    allMenus.value = resp.data || []
  } catch {
    allMenus.value = []
  }
}

async function fetchCollections() {
  try {
    const resp = await listCollections()
    collections.value = resp.data || []
  } catch {
    collections.value = []
  }
}

async function openCreate() {
  if (!useAuthStore().hasPermission('role:write')) {
    ElMessage.warning('无权限：暂无角色创建权限')
    return
  }
  dialogTitle.value = '创建角色'
  editingRole.value = null
  activeTab.value = 'basic'
  form.value = { name: '', slug: '', description: '' }
  selectedCodes.value = []
  collectionObjectPerms.value = []
  await fetchPermissions()
  await fetchMenus()
  await fetchCollections()
  dialogVisible.value = true
}

async function openEdit(role: any) {
  if (!useAuthStore().hasPermission('role:write')) {
    ElMessage.warning('无权限：暂无角色编辑权限')
    return
  }
  dialogTitle.value = '编辑角色'
  editingRole.value = role
  activeTab.value = 'basic'
  form.value = {
    name: role.name,
    slug: role.slug,
    description: role.description || '',
  }
  await fetchPermissions()
  await fetchMenus()
  await fetchCollections()

  // 加载角色权限
  try {
    const resp = await getRolePermissions(role.id)
    selectedCodes.value = resp.data || []
  } catch {
    selectedCodes.value = []
  }

  // 加载集合对象级权限
  try {
    const resp = await getRoleObjectPermissions(role.id, 'collection')
    const perms = resp.data || []
    // 构建表格
    const objMap: Record<string, { read: boolean; write: boolean }> = {}
    for (const p of perms) {
      if (!objMap[p.object_identifier]) objMap[p.object_identifier] = { read: false, write: false }
      if (p.action === 'read') objMap[p.object_identifier].read = true
      if (p.action === 'write') objMap[p.object_identifier].write = true
    }
    collectionObjectPerms.value = Object.entries(objMap).map(([id, v]) => ({
      object_identifier: id,
      read: v.read,
      write: v.write,
    }))
  } catch {
    collectionObjectPerms.value = []
  }

  dialogVisible.value = true
}

function togglePermission(code: string) {
  const idx = selectedCodes.value.indexOf(code)
  if (idx >= 0) {
    selectedCodes.value.splice(idx, 1)
  } else {
    selectedCodes.value.push(code)
  }
}

function toggleObjectPerm(identifier: string, action: 'read' | 'write') {
  const item = collectionObjectPerms.value.find(c => c.object_identifier === identifier)
  if (item) {
    if (action === 'read') item.read = !item.read
    if (action === 'write') item.write = !item.write
  }
}

async function handleSave() {
  if (!form.value.name || !form.value.slug) {
    ElMessage.warning('请填写角色名和标识')
    return
  }
  saving.value = true
  try {
    let roleId: number
    const data = {
      name: form.value.name,
      slug: form.value.slug,
      description: form.value.description,
    }

    if (editingRole.value) {
      await updateRole(editingRole.value.id, data)
      roleId = editingRole.value.id
    } else {
      const resp = await createRole(data)
      roleId = resp.data.id
    }

    // 保存模块级权限
    await setRolePermissions(roleId, selectedCodes.value)

    // 保存对象级权限（仅当 collection:write 未勾选时）
    if (!hasCollectionWrite.value) {
      const objPerms = collectionObjectPerms.value.flatMap(c => {
        const perms: { object_identifier: string; action: string }[] = []
        if (c.read) perms.push({ object_identifier: c.object_identifier, action: 'read' })
        if (c.write) perms.push({ object_identifier: c.object_identifier, action: 'write' })
        return perms
      })
      await setRoleObjectPermissions(roleId, 'collection', objPerms)
    }

    // 刷新当前用户的权限缓存
    const authStore = useAuthStore()
    try {
      const permResp = await getUserPermissions()
      authStore.setPermissions(permResp.data?.permissions || [])
    } catch { /* 非当前用户修改权限时忽略 */ }

    ElMessage.success(editingRole.value ? '角色更新成功' : '角色创建成功')
    dialogVisible.value = false

    // 检查当前用户是否仍有 role:read（留在当前页面所需权限）
    // 若无，则导航到首页而非停留在可能崩溃的页面
    if (!authStore.hasPermission('role:read')) {
      const { useRouter } = await import('vue-router')
      const router = useRouter()
      ElMessage.info('部分权限已变更，已返回首页')
      router.push('/home')
    } else {
      fetchRoles()
    }
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error?.message || '操作失败')
  } finally {
    saving.value = false
  }
}

async function handleDelete(role: any) {
  if (!useAuthStore().hasPermission('role:write')) {
    ElMessage.warning('无权限：暂无角色删除权限')
    return
  }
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
  <div class="page-container">
    <div class="page-header">
      <el-button type="primary" :icon="Plus" @click="openCreate">创建角色</el-button>
    </div>
    <div class="page-body">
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
      <el-dialog v-model="dialogVisible" :title="dialogTitle" width="640px" destroy-on-close>
        <el-tabs v-model="activeTab">
          <el-tab-pane label="基本信息" name="basic">
            <el-form label-width="80px" style="margin-top:12px">
              <el-form-item label="角色名" required>
                <el-input v-model="form.name" maxlength="128" placeholder="如：编辑者" />
              </el-form-item>
              <el-form-item label="标识" required>
                <el-input v-model="form.slug" maxlength="128" placeholder="如：editor" :disabled="editingRole?.is_system" />
              </el-form-item>
              <el-form-item label="描述">
                <el-input v-model="form.description" type="textarea" maxlength="2000" :rows="2" />
              </el-form-item>
            </el-form>
          </el-tab-pane>

          <el-tab-pane label="权限分配" name="permissions">
            <div v-if="allPermissions.length === 0" class="empty-hint">暂无权限数据</div>
            <div v-else style="max-height:400px;overflow-y:auto;padding:4px 0">
              <!-- 模块级权限 -->
              <div v-for="(perms, module) in groupedPermissions" :key="module" class="perm-group">
                <div class="perm-group-title">{{ module }}</div>
                <div class="perm-grid">
                  <div v-for="p in perms" :key="p.code" class="perm-item">
                    <el-checkbox
                      :model-value="selectedCodes.includes(p.code)"
                      @change="togglePermission(p.code)"
                      :disabled="editingRole?.is_system"
                    >
                      {{ p.name }}
                    </el-checkbox>
                  </div>
                </div>
              </div>

              <!-- 菜单可见性 -->
              <div v-if="flatMenuItems.length > 0" class="perm-group" style="margin-top:16px">
                <div class="perm-group-title">菜单可见性</div>
                <div class="perm-hint" style="margin-bottom:8px;font-size:12px;color:#94A3B8">勾选后该菜单对角色可见</div>
                <div class="perm-grid">
                  <div v-for="m in flatMenuItems" :key="m.id" class="perm-item">
                    <el-checkbox
                      v-if="m.permission_code"
                      :model-value="selectedCodes.includes(m.permission_code)"
                      @change="togglePermission(m.permission_code)"
                      :disabled="editingRole?.is_system"
                    >
                      {{ m.name }}
                      <span style="color:#94A3B8;font-size:11px;margin-left:4px">({{ m.permission_code }})</span>
                    </el-checkbox>
                    <span v-else class="perm-public">{{ m.name }}（公开）</span>
                  </div>
                </div>
              </div>

              <!-- 集合对象级权限 -->
              <el-collapse v-if="!hasCollectionWrite && collections.length > 0" style="margin-top:16px">
                <el-collapse-item title="数据表级权限（按表细粒度控制）" name="object">
                  <div class="object-perm-table">
                    <div class="object-perm-header">
                      <span class="obj-name">数据表</span>
                      <span class="obj-action">读取</span>
                      <span class="obj-action">写入</span>
                    </div>
                    <div v-for="col in collections" :key="col.id" class="object-perm-row">
                      <span class="obj-name">{{ col.table_name || col.name }}</span>
                      <span class="obj-action">
                        <el-checkbox
                          :model-value="(collectionObjectPerms.find(c => c.object_identifier === (col.slug || col.api_slug))?.read) || false"
                          @change="toggleObjectPerm(col.slug || col.api_slug, 'read')"
                          :disabled="editingRole?.is_system"
                        />
                      </span>
                      <span class="obj-action">
                        <el-checkbox
                          :model-value="(collectionObjectPerms.find(c => c.object_identifier === (col.slug || col.api_slug))?.write) || false"
                          @change="toggleObjectPerm(col.slug || col.api_slug, 'write')"
                          :disabled="editingRole?.is_system"
                        />
                      </span>
                    </div>
                  </div>
                </el-collapse-item>
              </el-collapse>

              <div v-if="hasCollectionWrite" class="perm-hint">
                <el-tag size="small" type="success">「管理数据表」已勾选，自动拥有所有表的全部权限</el-tag>
              </div>

              <div v-if="editingRole?.is_system" class="perm-hint">
                <el-icon :size="14"><Lock /></el-icon>
                <span>系统预置角色权限不可修改</span>
              </div>
            </div>
          </el-tab-pane>
        </el-tabs>

        <template #footer>
          <el-button @click="dialogVisible = false">取消</el-button>
          <el-button type="primary" @click="handleSave" :loading="saving" :disabled="!form.name || !form.slug">
            {{ editingRole ? '保存' : '创建' }}
          </el-button>
        </template>
      </el-dialog>
    </div>
  </div>
</template>

<style scoped>
.empty-state {
  padding: 80px 0;
  display: flex;
  justify-content: center;
}

.empty-hint {
  padding: 40px;
  text-align: center;
  color: #94A3B8;
}

.perm-group {
  margin-bottom: 16px;
}

.perm-group-title {
  font-size: 12px;
  font-weight: 600;
  color: #6366F1;
  text-transform: uppercase;
  letter-spacing: 0.06em;
  margin-bottom: 8px;
  padding-bottom: 4px;
  border-bottom: 1px solid #F1F5F9;
}

.perm-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(180px, 1fr));
  gap: 6px;
}

.perm-item {
  padding: 4px 0;
  font-size: 13px;
}

.perm-public {
  color: #CBD5E1;
  font-size: 12px;
}

.perm-hint {
  margin-top: 12px;
  display: flex;
  align-items: center;
  gap: 6px;
  color: #94A3B8;
  font-size: 12px;
}

.object-perm-table {
  width: 100%;
  font-size: 13px;
}

.object-perm-header {
  display: flex;
  align-items: center;
  padding: 6px 8px;
  background: #F8FAFC;
  border-radius: 6px;
  font-weight: 600;
  font-size: 12px;
  color: #64748B;
}

.object-perm-row {
  display: flex;
  align-items: center;
  padding: 6px 8px;
  border-bottom: 1px solid #F1F5F9;
}

.object-perm-row:last-child {
  border-bottom: none;
}

.obj-name {
  flex: 1;
  min-width: 0;
}

.obj-action {
  width: 60px;
  text-align: center;
  flex-shrink: 0;
}
</style>
