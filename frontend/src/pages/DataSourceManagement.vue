<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus, Delete, Edit, Connection } from '@element-plus/icons-vue'
import {
  listDataSources, createDataSource, updateDataSource, deleteDataSource, testDataSource,
} from '../api'
import { useAuthStore } from '../stores/auth'

const list = ref<any[]>([])
const loading = ref(false)

const dialogVisible = ref(false)
const isEdit = ref(false)
const form = ref({
  id: 0, name: '', driver: 'mysql' as 'sqlite'|'mysql'|'postgres'|'dm',
  host: '', port: 3306, db_name: '', username: '', password: '',
  ssl_mode: 'disable', conn_params: '',
})

async function fetchList() {
  loading.value = true
  try {
    const res = await listDataSources()
    list.value = res.data || []
  } catch {
    ElMessage.error('获取数据源列表失败')
  } finally {
    loading.value = false
  }
}

function openCreate() {
  if (!useAuthStore().hasPermission('datasource:write')) {
    ElMessage.warning('无权限：暂无数据源创建权限')
    return
  }
  isEdit.value = false
  form.value = { id: 0, name: '', driver: 'mysql', host: '', port: 3306,
    db_name: '', username: '', password: '', ssl_mode: 'disable', conn_params: '' }
  dialogVisible.value = true
}

function openEdit(row: any) {
  if (!useAuthStore().hasPermission('datasource:write')) {
    ElMessage.warning('无权限：暂无数据源编辑权限')
    return
  }
  isEdit.value = true
  form.value = { ...row, password: '' }
  dialogVisible.value = true
}

async function submit() {
  try {
    if (isEdit.value) {
      const { id, ...data } = form.value
      await updateDataSource(id, data)
      ElMessage.success('已更新')
    } else {
      await createDataSource(form.value as any)
      ElMessage.success('已创建')
    }
    dialogVisible.value = false
    fetchList()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error?.message || '操作失败')
  }
}

async function testConn(row: any) {
  try {
    await testDataSource(row.id)
    ElMessage.success('连接成功')
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error?.message || '连接失败')
  }
}

async function remove(row: any) {
  if (!useAuthStore().hasPermission('datasource:write')) {
    ElMessage.warning('无权限：暂无数据源删除权限')
    return
  }
  try {
    await ElMessageBox.confirm(`确认删除数据源「${row.name}」？`, '提示', { type: 'warning' })
    await deleteDataSource(row.id)
    ElMessage.success('已删除')
    fetchList()
  } catch { /* 取消 */ }
}

onMounted(fetchList)
</script>

<template>
  <div class="page-container">
    <div class="page-header">
      <el-button type="primary" :icon="Plus" @click="openCreate">新建</el-button>
    </div>
    <div class="page-body">
    <el-table v-loading="loading" :data="list" border>
      <el-table-column prop="id" label="ID" width="60" />
      <el-table-column prop="name" label="名称" />
      <el-table-column prop="driver" label="类型" width="100" />
      <el-table-column label="连接">
        <template #default="{ row }">
          {{ row.host }}:{{ row.port }}/{{ row.db_name }}
        </template>
      </el-table-column>
      <el-table-column prop="status" label="状态" width="80" />
      <el-table-column label="操作" width="280">
        <template #default="{ row }">
          <el-button size="small" type="success" :icon="Connection" @click="testConn(row)">测试</el-button>
          <el-button size="small" type="primary" :icon="Edit" @click="openEdit(row)">编辑</el-button>
          <el-button size="small" type="danger" :icon="Delete" @click="remove(row)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-dialog v-model="dialogVisible" :title="isEdit ? '编辑数据源' : '新建数据源'" width="520px">
      <el-form :model="form" label-width="100px">
        <el-form-item label="名称"><el-input v-model="form.name" /></el-form-item>
        <el-form-item label="类型">
          <el-select v-model="form.driver" :disabled="isEdit">
            <el-option label="MySQL" value="mysql" />
            <el-option label="PostgreSQL" value="postgres" />
            <el-option label="达梦" value="dm" />
            <el-option label="SQLite" value="sqlite" />
          </el-select>
        </el-form-item>
        <template v-if="form.driver !== 'sqlite'">
          <el-form-item label="主机"><el-input v-model="form.host" /></el-form-item>
          <el-form-item label="端口"><el-input-number v-model="form.port" :min="1" :max="65535" /></el-form-item>
          <el-form-item label="数据库"><el-input v-model="form.db_name" /></el-form-item>
          <el-form-item label="用户名"><el-input v-model="form.username" /></el-form-item>
          <el-form-item :label="isEdit ? '密码(留空不改)' : '密码'">
            <el-input v-model="form.password" type="password" show-password />
          </el-form-item>
          <el-form-item v-if="form.driver === 'postgres'" label="SSL模式">
            <el-select v-model="form.ssl_mode">
              <el-option label="disable" value="disable" />
              <el-option label="require" value="require" />
              <el-option label="verify-full" value="verify-full" />
            </el-select>
          </el-form-item>
          <el-form-item label="连接参数"><el-input v-model="form.conn_params" placeholder="key=value&key2=value2" /></el-form-item>
        </template>
        <template v-else>
          <el-form-item label="文件路径"><el-input v-model="form.db_name" placeholder="data/local.db" /></el-form-item>
        </template>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="submit">确定</el-button>
      </template>
    </el-dialog>
    </div>
  </div>
</template>