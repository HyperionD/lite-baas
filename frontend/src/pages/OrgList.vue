<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus } from '@element-plus/icons-vue'
import { listOrganizations, createOrganization, updateOrganization, deleteOrganization } from '../api'
import { useAuthStore } from '../stores/auth'

const loading = ref(false)
const orgs = ref<any[]>([])

// 创建/编辑对话框
const dialogVisible = ref(false)
const dialogTitle = ref('创建组织')
const editingOrg = ref<any>(null)
const form = ref({ name: '', slug: '', description: '' })

async function fetchOrgs() {
  loading.value = true
  try {
    const resp = await listOrganizations()
    orgs.value = resp.data || []
  } catch {
    ElMessage.error('获取组织列表失败')
  } finally {
    loading.value = false
  }
}

function openCreate() {
  if (!useAuthStore().hasPermission('org:write')) {
    ElMessage.warning('无权限：暂无组织创建权限')
    return
  }
  dialogTitle.value = '创建组织'
  editingOrg.value = null
  form.value = { name: '', slug: '', description: '' }
  dialogVisible.value = true
}

function openEdit(org: any) {
  if (!useAuthStore().hasPermission('org:write')) {
    ElMessage.warning('无权限：暂无组织编辑权限')
    return
  }
  dialogTitle.value = '编辑组织'
  editingOrg.value = org
  form.value = {
    name: org.name,
    slug: org.slug,
    description: org.description || '',
  }
  dialogVisible.value = true
}

async function handleSave() {
  try {
    if (editingOrg.value) {
      await updateOrganization(editingOrg.value.id, form.value)
      ElMessage.success('组织更新成功')
    } else {
      await createOrganization(form.value)
      ElMessage.success('组织创建成功')
    }
    dialogVisible.value = false
    fetchOrgs()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error?.message || '操作失败')
  }
}

async function handleDelete(org: any) {
  if (!useAuthStore().hasPermission('org:write')) {
    ElMessage.warning('无权限：暂无组织删除权限')
    return
  }
  try {
    await ElMessageBox.confirm(`确定要删除组织 "${org.name}" 吗？该组织下的用户将取消关联。`, '删除确认', {
      type: 'warning', confirmButtonText: '删除', cancelButtonText: '取消',
    })
    await deleteOrganization(org.id)
    ElMessage.success('组织已删除')
    fetchOrgs()
  } catch { /* cancelled */ }
}

onMounted(fetchOrgs)
</script>

<template>
  <div class="page-container">
    <div class="page-header">
      <el-button type="primary" :icon="Plus" @click="openCreate">创建组织</el-button>
    </div>
    <div class="page-body">
      <div v-if="orgs.length === 0 && !loading" class="empty-state">
        <el-empty description="暂无组织">
          <el-button type="primary" :icon="Plus" @click="openCreate">创建第一个组织</el-button>
        </el-empty>
      </div>

      <el-table v-else v-loading="loading" :data="orgs" stripe border style="width:100%">
      <el-table-column prop="id" label="ID" width="70" />
      <el-table-column prop="name" label="组织名" min-width="140" />
      <el-table-column prop="slug" label="标识" min-width="120" />
      <el-table-column prop="description" label="描述" min-width="260" />
      <el-table-column label="操作" width="160" fixed="right">
        <template #default="{ row }">
          <el-button size="small" link @click="openEdit(row)">编辑</el-button>
          <el-button size="small" type="danger" link @click="handleDelete(row)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>

    <!-- 创建/编辑对话框 -->
    <el-dialog v-model="dialogVisible" :title="dialogTitle" width="480px" destroy-on-close>
      <el-form label-width="80px">
        <el-form-item label="组织名" required>
          <el-input v-model="form.name" maxlength="128" placeholder="如：技术部" />
        </el-form-item>
        <el-form-item label="标识" required>
          <el-input v-model="form.slug" maxlength="128" placeholder="如：tech" />
        </el-form-item>
        <el-form-item label="描述">
          <el-input v-model="form.description" type="textarea" maxlength="2000" :rows="2" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleSave" :disabled="!editingOrg && (!form.name || !form.slug)">
          {{ editingOrg ? '保存' : '创建' }}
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
</style>
