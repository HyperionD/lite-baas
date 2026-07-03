<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { listProjects, createProject, deleteProject } from '../api'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus, FolderOpened, Delete, Right } from '@element-plus/icons-vue'

const router = useRouter()
const projects = ref<any[]>([])
const loading = ref(true)
const showDialog = ref(false)
const submitting = ref(false)
const form = ref({ name: '', slug: '', description: '' })

async function load() {
  loading.value = true
  try {
    const res = await listProjects()
    projects.value = res.data || []
  } catch {
    ElMessage.error('加载项目列表失败')
  } finally {
    loading.value = false
  }
}

async function handleCreate() {
  if (!form.value.name || !form.value.slug) return
  submitting.value = true
  try {
    await createProject(form.value)
    ElMessage.success('项目创建成功')
    showDialog.value = false
    form.value = { name: '', slug: '', description: '' }
    await load()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error?.message || '创建失败')
  } finally {
    submitting.value = false
  }
}

async function handleDelete(id: number, name: string) {
  try {
    await ElMessageBox.confirm(
      `确定要删除项目「${name}」吗？删除后该项目下的所有数据表和数据将被永久清除。`,
      '删除项目',
      { confirmButtonText: '确定删除', cancelButtonText: '取消', type: 'warning' },
    )
    await deleteProject(id)
    ElMessage.success('项目已删除')
    await load()
  } catch { /* cancelled */ }
}

function goDetail(id: number) {
  router.push(`/projects/${id}`)
}

function onSlugInput(val: string) {
  form.value.slug = val.toLowerCase().replace(/[^a-z0-9_-]/g, '').slice(0, 64)
}

function getStatusType(status: string) {
  return status === 'active' ? 'success' : 'info'
}

function getStatusLabel(status: string) {
  return status === 'active' ? '运行中' : '已归档'
}

onMounted(load)
</script>

<template>
  <div class="project-page">
    <!-- Page Header -->
    <div class="page-header">
      <div class="page-header-left">
        <h1 class="page-title">项目管理</h1>
        <span class="page-subtitle">{{ projects.length }} 个项目</span>
      </div>
      <el-button type="primary" size="large" @click="showDialog = true">
        <el-icon style="margin-right: 4px;"><Plus /></el-icon>
        新建项目
      </el-button>
    </div>

    <!-- Loading -->
    <div v-if="loading" class="loading-state">
      <el-skeleton :rows="3" animated />
    </div>

    <!-- Empty State -->
    <div v-else-if="!projects.length" class="empty-state">
      <el-empty description="暂无项目">
        <el-button type="primary" @click="showDialog = true">
          <el-icon style="margin-right: 4px;"><Plus /></el-icon>
          创建第一个项目
        </el-button>
      </el-empty>
    </div>

    <!-- Project Grid -->
    <div v-else class="project-grid">
      <div
        v-for="p in projects"
        :key="p.id"
        class="project-card"
        @click="goDetail(p.id)"
      >
        <div class="card-top">
          <div class="card-icon">
            <FolderOpened />
          </div>
          <div class="card-info">
            <h3 class="card-name">{{ p.name }}</h3>
            <p class="card-slug">{{ p.slug }}</p>
          </div>
          <el-tag
            :type="getStatusType(p.status)"
            size="small"
            effect="plain"
          >
            {{ getStatusLabel(p.status) }}
          </el-tag>
        </div>

        <p v-if="p.description" class="card-desc">{{ p.description }}</p>
        <p v-else class="card-desc text-muted">暂无描述</p>

        <div class="card-bottom">
          <span class="card-action">
            进入管理 <el-icon style="vertical-align: -2px;"><Right /></el-icon>
          </span>
          <el-button
            type="danger"
            text
            size="small"
            @click.stop="handleDelete(p.id, p.name)"
          >
            <el-icon style="margin-right: 2px;"><Delete /></el-icon>
            删除
          </el-button>
        </div>
      </div>
    </div>

    <!-- Create Dialog -->
    <el-dialog
      v-model="showDialog"
      title="新建项目"
      width="520px"
      :close-on-click-modal="false"
      destroy-on-close
    >
      <el-form :model="form" label-position="top" class="create-form">
        <el-form-item label="项目名称" required>
          <el-input
            v-model="form.name"
            placeholder="输入项目名称，如：我的博客系统"
            maxlength="64"
            show-word-limit
            size="large"
          />
        </el-form-item>
        <el-form-item label="URL 标识 (Slug)" required>
          <el-input
            :model-value="form.slug"
            @update:model-value="onSlugInput"
            placeholder="英文标识，如：my-blog"
            maxlength="64"
            show-word-limit
            size="large"
          />
          <span class="form-hint">仅支持小写字母、数字、连字符和下划线，用于生成 API 地址</span>
        </el-form-item>
        <el-form-item label="项目描述">
          <el-input
            v-model="form.description"
            type="textarea"
            :rows="3"
            placeholder="可选，简要描述项目用途"
            maxlength="500"
            show-word-limit
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showDialog = false" size="large">取消</el-button>
        <el-button
          type="primary"
          @click="handleCreate"
          :loading="submitting"
          :disabled="!form.name || !form.slug"
          size="large"
        >
          确认创建
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.project-page {
  padding: var(--baas-content-padding);
  max-width: 1280px;
}

/* ===== Page Header ===== */
.page-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 24px;
}

.page-header-left {
  display: flex;
  align-items: baseline;
  gap: 12px;
}

.page-title {
  font-size: 24px;
  font-weight: 600;
  color: #1a1a1a;
  margin: 0;
  letter-spacing: -0.5px;
}

.page-subtitle {
  font-size: 13px;
  color: #8c8c8c;
}

/* ===== Loading & Empty ===== */
.loading-state {
  background: #fff;
  border-radius: var(--baas-card-radius);
  padding: 24px;
  box-shadow: var(--baas-card-shadow);
}

.empty-state {
  background: #fff;
  border-radius: var(--baas-card-radius);
  padding: 60px 24px;
  box-shadow: var(--baas-card-shadow);
}

/* ===== Project Grid ===== */
.project-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(340px, 1fr));
  gap: 16px;
}

/* ===== Project Card ===== */
.project-card {
  background: #fff;
  border-radius: var(--baas-card-radius);
  border: 1px solid var(--baas-border-color);
  padding: 20px 24px;
  cursor: pointer;
  transition: all 0.2s cubic-bezier(0.4, 0, 0.2, 1);
}

.project-card:hover {
  border-color: var(--baas-primary);
  box-shadow: var(--baas-card-shadow-hover);
  transform: translateY(-1px);
}

.card-top {
  display: flex;
  align-items: flex-start;
  gap: 14px;
}

.card-icon {
  width: 40px;
  height: 40px;
  border-radius: 10px;
  background: var(--baas-primary-bg);
  color: var(--baas-primary);
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 20px;
  flex-shrink: 0;
}

.card-info {
  flex: 1;
  min-width: 0;
}

.card-name {
  font-size: 16px;
  font-weight: 600;
  color: #1a1a1a;
  margin: 0 0 4px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.card-slug {
  font-size: 12px;
  color: #8c8c8c;
  font-family: 'SF Mono', Menlo, monospace;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.card-desc {
  font-size: 13px;
  color: #595959;
  margin: 14px 0;
  line-height: 1.5;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.card-bottom {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding-top: 12px;
  border-top: 1px solid #f0f0f0;
}

.card-action {
  font-size: 13px;
  color: var(--baas-primary);
  font-weight: 500;
}

/* ===== Form ===== */
.create-form :deep(.el-form-item__label) {
  font-weight: 500;
}

.form-hint {
  font-size: 12px;
  color: #8c8c8c;
  margin-top: 4px;
  display: block;
}
</style>
