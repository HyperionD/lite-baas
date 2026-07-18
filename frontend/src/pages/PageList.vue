<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus, Document } from '@element-plus/icons-vue'
import { listPages, createPage, deletePage } from '../api'
import { useAuthStore } from '../stores/auth'

const router = useRouter()

const loading = ref(false)
const pages = ref<any[]>([])

// 创建对话框
const dialogVisible = ref(false)
const form = ref({ name: '', slug: '', description: '' })

async function fetchPages() {
  loading.value = true
  try {
    const resp = await listPages()
    pages.value = resp.data || []
  } catch {
    ElMessage.error('获取页面列表失败')
  } finally {
    loading.value = false
  }
}

function formatCompCount(page: any): string {
  try {
    const dsl = page.draft_dsl ? JSON.parse(page.draft_dsl) : null
    const count = dsl?.components?.length || 0
    return `${count} 个组件`
  } catch {
    return '0 个组件'
  }
}

function openCreate() {
  if (!useAuthStore().hasPermission('page:write')) {
    ElMessage.warning('无权限：暂无页面创建权限')
    return
  }
  form.value = { name: '', slug: '', description: '' }
  dialogVisible.value = true
}

function onNameInput(val: string) {
  if (!form.value.slug) {
    form.value.slug = val.toLowerCase().replace(/\s+/g, '-').replace(/[^a-z0-9-_]/g, '')
  }
}

async function handleCreate() {
  if (!form.value.name || !form.value.slug) {
    ElMessage.warning('请填写名称和标识')
    return
  }
  try {
    await createPage(form.value)
    ElMessage.success('页面创建成功')
    dialogVisible.value = false
    fetchPages()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error?.message || '创建失败')
  }
}

async function handleDelete(page: any) {
  if (!useAuthStore().hasPermission('page:write')) {
    ElMessage.warning('无权限：暂无页面删除权限')
    return
  }
  try {
    await ElMessageBox.confirm(`确定要删除页面 "${page.name}" 吗？`, '删除确认', {
      type: 'warning', confirmButtonText: '删除', cancelButtonText: '取消',
    })
    await deletePage(page.id)
    ElMessage.success('页面已删除')
    fetchPages()
  } catch { /* cancelled */ }
}

function goBuilder(pageId: number) {
  router.push(`/pages/${pageId}/builder`)
}

const statusLabels: Record<string, string> = { draft: '草稿', published: '已发布' }

onMounted(() => {
  fetchPages()
})
</script>

<template>
  <div class="page-container">
    <div class="page-header">
      <el-button type="primary" :icon="Plus" @click="openCreate">创建页面</el-button>
    </div>
    <div class="page-body">

    <div v-if="pages.length === 0 && !loading" class="empty-state">
      <el-empty description="暂无页面，点击上方按钮创建第一个页面" />
    </div>

    <div v-else class="page-grid">
      <div
        v-for="page in pages" :key="page.id"
        class="page-card"
        @click="goBuilder(page.id)"
      >
        <div class="page-card-icon">
          <el-icon :size="28"><Document /></el-icon>
        </div>
        <div class="page-card-body">
          <div class="page-card-title">{{ page.name }}</div>
          <div class="page-card-slug">/app/{{ page.slug }}</div>
          <div class="page-card-meta">
            <el-tag :type="page.status === 'published' ? 'success' : 'info'" size="small">
              {{ statusLabels[page.status] || page.status }}
            </el-tag>
            <span class="comp-count">{{ formatCompCount(page) }}</span>
          </div>
        </div>
        <el-button
          class="page-card-delete"
          size="small"
          type="danger"
          link
          @click.stop="handleDelete(page)"
        >删除</el-button>
      </div>
    </div>

    <!-- 创建对话框 -->
    <el-dialog v-model="dialogVisible" title="创建页面" width="440px" destroy-on-close>
      <el-form label-width="80px">
        <el-form-item label="页面名称" required>
          <el-input v-model="form.name" maxlength="128" placeholder="如：用户列表" @input="onNameInput" />
        </el-form-item>
        <el-form-item label="标识" required>
          <el-input v-model="form.slug" maxlength="128" placeholder="字母、数字、连字符和下划线" />
        </el-form-item>
        <el-form-item label="描述">
          <el-input v-model="form.description" type="textarea" maxlength="2000" :rows="2" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleCreate" :disabled="!form.name || !form.slug">创建</el-button>
      </template>
    </el-dialog>
    </div>
  </div>
</template>

<style scoped>
.page-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(340px, 1fr));
  gap: 16px;
}

.page-card {
  position: relative;
  display: flex;
  align-items: flex-start;
  gap: 16px;
  padding: 20px;
  background: #FFFFFF;
  border-radius: var(--glass-radius-lg);
  border: 1px solid #E2E8F0;
  box-shadow: 0 1px 3px rgba(0,0,0,0.04), 0 4px 16px rgba(0,0,0,0.03);
  cursor: pointer;
  transition: all 0.2s ease;
}

.page-card:hover {
  border-color: rgba(99, 102, 241, 0.25);
  box-shadow: 0 2px 8px rgba(0,0,0,0.05), 0 8px 24px rgba(0,0,0,0.04);
}

.page-card-icon {
  width: 48px;
  height: 48px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: #EEF2FF;
  color: #6366F1;
  border-radius: 8px;
  flex-shrink: 0;
}

.page-card-body {
  flex: 1;
  min-width: 0;
}

.page-card-title {
  font-size: 16px;
  font-weight: 600;
  color: #0F172A;
  margin-bottom: 4px;
}

.page-card-slug {
  font-size: 12px;
  color: #94A3B8;
  margin-bottom: 8px;
  font-family: var(--baas-code-font);
}

.page-card-meta {
  display: flex;
  align-items: center;
  gap: 8px;
}

.comp-count {
  font-size: 12px;
  color: #94A3B8;
}

.page-card-delete {
  position: absolute;
  top: 8px;
  right: 8px;
  opacity: 0;
  transition: opacity 0.15s;
}

.page-card:hover .page-card-delete {
  opacity: 1;
}

.empty-state {
  display: flex;
  justify-content: center;
  padding-top: 80px;
}
</style>
