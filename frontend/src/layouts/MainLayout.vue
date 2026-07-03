<script setup lang="ts">
import { ref, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  DataBoard, FolderOpened, Fold, Expand, Setting, User, UserFilled, SwitchButton, ArrowDown,
} from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useAuthStore } from '../stores/auth'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const collapsed = ref(false)

const sidebarWidth = computed(() => collapsed.value ? '64px' : '232px')

const isProjectDetail = computed(() => route.name === 'project-detail')
const currentProjectId = computed(() => route.params.pid as string)

const menuItems = computed(() => {
  const items: any[] = [
    { path: '/projects', icon: FolderOpened, title: '项目管理' },
  ]
  if (isProjectDetail.value) {
    items.push({ path: `/projects/${currentProjectId.value}`, icon: DataBoard, title: '数据表管理' })
  }
  // 管理菜单
  items.push(
    { path: '/users', icon: User, title: '用户管理', group: 'admin' },
    { path: '/roles', icon: Setting, title: '角色管理', group: 'admin' },
    { path: '/orgs', icon: DataBoard, title: '组织管理', group: 'admin' },
  )
  return items
})

const activeMenu = computed(() => route.path)

function navigate(path: string) {
  router.push(path)
}

function handleLogout() {
  ElMessageBox.confirm('确定要退出登录吗？', '提示', {
    confirmButtonText: '退出',
    cancelButtonText: '取消',
    type: 'warning',
  }).then(() => {
    authStore.clearAuth()
    ElMessage.success('已退出登录')
    router.push('/login')
  }).catch(() => {})
}
</script>

<template>
  <div class="app-shell">
    <!-- Sidebar -->
    <aside
      class="app-sidebar"
      :class="{ collapsed }"
      :style="{ width: sidebarWidth }"
    >
      <!-- Logo -->
      <div class="sidebar-logo" @click="router.push('/projects')">
        <div class="logo-icon">
          <svg viewBox="0 0 32 32" width="28" height="28" fill="none">
            <rect width="32" height="32" rx="8" fill="#1677ff"/>
            <path d="M8 12h16M8 20h10M8 16h14" stroke="#fff" stroke-width="2" stroke-linecap="round"/>
          </svg>
        </div>
        <transition name="fade">
          <span v-show="!collapsed" class="logo-text">lite-baas</span>
        </transition>
      </div>

      <!-- Navigation Menu -->
      <nav class="sidebar-nav">
        <template v-for="item in menuItems" :key="item.path">
          <div
            v-if="!item.group"
            class="nav-item"
            :class="{ active: activeMenu === item.path }"
            @click="navigate(item.path)"
            :title="item.title"
          >
            <component :is="item.icon" class="nav-icon" />
            <transition name="fade">
              <span v-show="!collapsed" class="nav-label">{{ item.title }}</span>
            </transition>
          </div>
        </template>
        <!-- 管理分组 -->
        <transition name="fade">
          <div v-show="!collapsed" class="nav-group-label">系统管理</div>
        </transition>
        <template v-for="item in menuItems" :key="'admin-' + item.path">
          <div
            v-if="item.group === 'admin'"
            class="nav-item"
            :class="{ active: activeMenu === item.path }"
            @click="navigate(item.path)"
            :title="item.title"
          >
            <component :is="item.icon" class="nav-icon" />
            <transition name="fade">
              <span v-show="!collapsed" class="nav-label">{{ item.title }}</span>
            </transition>
          </div>
        </template>
      </nav>

      <!-- Collapse toggle -->
      <div class="sidebar-footer">
        <div class="collapse-btn" @click="collapsed = !collapsed">
          <Fold v-if="!collapsed" class="nav-icon" />
          <Expand v-else class="nav-icon" />
          <transition name="fade">
            <span v-show="!collapsed" class="nav-label">收起菜单</span>
          </transition>
        </div>
      </div>
    </aside>

    <!-- Main Content Area -->
    <div class="app-main">
      <!-- Header -->
      <header class="app-header">
        <div class="header-left">
          <div class="breadcrumb">
            <span class="breadcrumb-item" @click="router.push('/projects')">首页</span>
            <template v-if="isProjectDetail">
              <span class="breadcrumb-sep">/</span>
              <span class="breadcrumb-item active">数据表管理</span>
            </template>
          </div>
        </div>
        <div class="header-right">
          <el-dropdown trigger="click" @command="(cmd: string) => { if (cmd === 'logout') handleLogout() }">
            <span class="user-dropdown-trigger">
              <el-icon><UserFilled /></el-icon>
              <span class="user-name">{{ authStore.user?.display_name || '用户' }}</span>
              <el-icon class="arrow"><ArrowDown /></el-icon>
            </span>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item disabled>
                  <span style="color:#8c8c8c">{{ authStore.user?.username }}</span>
                </el-dropdown-item>
                <el-dropdown-item divided command="logout">
                  <el-icon><SwitchButton /></el-icon>
                  <span>退出登录</span>
                </el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </div>
      </header>

      <!-- Page Content -->
      <main class="app-content">
        <slot />
      </main>
    </div>
  </div>
</template>

<style scoped>
.app-shell {
  display: flex;
  height: 100vh;
  overflow: hidden;
}

/* ===== Sidebar ===== */
.app-sidebar {
  display: flex;
  flex-direction: column;
  background: var(--baas-sidebar-bg);
  transition: width 0.2s cubic-bezier(0.4, 0, 0.2, 1);
  overflow: hidden;
  flex-shrink: 0;
  user-select: none;
}

.sidebar-logo {
  display: flex;
  align-items: center;
  gap: 10px;
  height: var(--baas-header-height);
  padding: 0 16px;
  cursor: pointer;
  border-bottom: 1px solid rgba(255, 255, 255, 0.06);
}

.logo-icon {
  flex-shrink: 0;
  display: flex;
  align-items: center;
}

.logo-text {
  font-size: 18px;
  font-weight: 700;
  color: #fff;
  white-space: nowrap;
  letter-spacing: -0.5px;
}

.sidebar-nav {
  flex: 1;
  padding: 8px;
  overflow-y: auto;
}

.nav-item {
  display: flex;
  align-items: center;
  gap: 10px;
  height: 40px;
  padding: 0 12px;
  margin-bottom: 2px;
  border-radius: 6px;
  color: var(--baas-sidebar-text);
  cursor: pointer;
  transition: all 0.15s ease;
  white-space: nowrap;
}

.nav-item:hover {
  background: var(--baas-sidebar-item-hover);
  color: var(--baas-sidebar-text-active);
}

.nav-item.active {
  background: var(--baas-sidebar-item-active);
  color: var(--baas-sidebar-text-active);
}

.nav-icon {
  width: 18px;
  height: 18px;
  flex-shrink: 0;
}

.nav-group-label {
  font-size: 11px;
  color: rgba(255,255,255,0.35);
  padding: 12px 12px 4px;
  text-transform: uppercase;
  letter-spacing: 1px;
  white-space: nowrap;
}

.nav-label {
  font-size: 14px;
}

.sidebar-footer {
  padding: 8px;
  border-top: 1px solid rgba(255, 255, 255, 0.06);
}

.collapse-btn {
  display: flex;
  align-items: center;
  gap: 10px;
  height: 40px;
  padding: 0 12px;
  border-radius: 6px;
  color: var(--baas-sidebar-text);
  cursor: pointer;
  transition: all 0.15s ease;
}

.collapse-btn:hover {
  background: var(--baas-sidebar-item-hover);
  color: var(--baas-sidebar-text-active);
}

/* ===== Main Area ===== */
.app-main {
  flex: 1;
  display: flex;
  flex-direction: column;
  min-width: 0;
  overflow: hidden;
}

/* ===== Header ===== */
.app-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  height: var(--baas-header-height);
  padding: 0 24px;
  background: var(--baas-header-bg);
  border-bottom: 1px solid var(--baas-header-border);
  flex-shrink: 0;
}

.header-left {
  display: flex;
  align-items: center;
}

.breadcrumb {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 14px;
}

.breadcrumb-item {
  color: #8c8c8c;
  cursor: pointer;
  transition: color 0.15s;
}

.breadcrumb-item:hover {
  color: var(--baas-primary);
}

.breadcrumb-item.active {
  color: #262626;
  font-weight: 500;
  cursor: default;
}

.breadcrumb-sep {
  color: #d9d9d9;
  margin: 0 2px;
}

.header-badge {
  font-size: 12px;
  color: #8c8c8c;
  padding: 4px 10px;
  background: #f5f5f5;
  border-radius: 4px;
  border: 1px solid #e8e8e8;
}

.user-dropdown-trigger {
  display: flex;
  align-items: center;
  gap: 6px;
  cursor: pointer;
  padding: 6px 12px;
  border-radius: 6px;
  transition: background 0.15s;
  font-size: 14px;
  color: #595959;
}

.user-dropdown-trigger:hover {
  background: #f5f5f5;
}

.user-name {
  max-width: 100px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.arrow {
  font-size: 12px;
  color: #8c8c8c;
  transition: transform 0.2s;
}

/* ===== Content ===== */
.app-content {
  flex: 1;
  overflow-y: auto;
  background: var(--baas-content-bg);
}
</style>
