<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  DataBoard, FolderOpened, Fold, Expand, Setting, User, UserFilled, SwitchButton, ArrowDown, Document, ArrowRight, Menu, HomeFilled, Grid, Collection, Close, Share, Bell, Connection,
} from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useAuthStore } from '../stores/auth'
import { useTabStore } from '../stores/tabs'
import { getMyMenus } from '../api'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const tabStore = useTabStore(router)
const collapsed = ref(false)

const sidebarWidth = computed(() => collapsed.value ? '64px' : '232px')

// 开发分类菜单
const devMenuItems = [
  { path: '/collections', icon: Collection, title: '数据表管理' },
  { path: '/pages', icon: Document, title: '应用开发' },
  { path: '/workflows', icon: Share, title: '流程管理' },
  { path: '/workflow-instances', icon: Grid, title: '流程实例' },
  { path: '/workflow-tasks', icon: Bell, title: '我的待办' },
  { path: '/menus', icon: Menu, title: '菜单管理' },
]

// 系统管理分类菜单
const adminMenuItems = [
  { path: '/users', icon: User, title: '用户管理' },
  { path: '/roles', icon: Setting, title: '角色管理' },
  { path: '/orgs', icon: DataBoard, title: '组织管理' },
  { path: '/datasources', icon: Connection, title: '数据源管理' },
]

// 动态菜单（从数据库获取，无分组标签）
const dynamicMenus = ref<any[]>([])
const expandedMenus = ref<Record<number, boolean>>({})

async function fetchMyMenus() {
  try {
    const resp = await getMyMenus()
    dynamicMenus.value = resp.data || []
  } catch {
    dynamicMenus.value = []
  }
}

function toggleMenuExpand(menuId: number) {
  expandedMenus.value = {
    ...expandedMenus.value,
    [menuId]: !expandedMenus.value[menuId],
  }
}

function handleMenuClick(menu: any) {
  if (menu.children && menu.children.length > 0) {
    toggleMenuExpand(menu.id)
  } else if (menu.path) {
    goPath(menu.path)
  }
}

function goPath(path: string) {
  tabStore.openTab(path)
  router.push(path)
}

function navigate(path: string) {
  goPath(path)
}

const iconMap: Record<string, any> = {
  FolderOpened, Document, Setting, User, DataBoard, Grid, Menu, HomeFilled, Collection,
}

function resolveIcon(iconName: string | undefined): any {
  if (!iconName) return Document
  return iconMap[iconName] || Document
}

onMounted(() => {
  fetchMyMenus()
})

// 路由变化 → 同步标签页
watch(() => route.path, (path) => {
  if (path && path !== '/login') {
    tabStore.openTab(path)
  }
}, { immediate: true })

function handleTabClick(tab: any) {
  if (tab.path !== route.path) router.push(tab.path)
}

function handleTabClose(path: string) {
  tabStore.closeTab(path)
}

const activeMenu = computed(() => route.path)

// 面包屑：根据当前路由显示页面标题
const pageTitleMap: Record<string, string> = {
  '/collections': '数据表管理',
  '/pages': '页面管理',
  '/menus': '菜单管理',
  '/workflows': '流程管理',
  '/workflow-tasks': '我的待办',
  '/workflow-instances': '流程实例',
  '/users': '用户管理',
  '/roles': '角色管理',
  '/orgs': '组织管理',
}

const currentPageTitle = computed(() => {
  // 先检查动态菜单
  for (const menu of dynamicMenus.value) {
    if (menu.path && activeMenu.value === menu.path) return menu.name
    if (menu.children) {
      for (const child of menu.children) {
        if (child.path && activeMenu.value === child.path) return child.name
      }
    }
  }
  return pageTitleMap[activeMenu.value] || ''
})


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
      <div class="sidebar-logo" @click="router.push('/')">
        <div class="logo-icon">
          <svg viewBox="0 0 32 32" width="28" height="28" fill="none">
            <rect width="32" height="32" rx="8" fill="#2563eb"/>
            <path d="M8 12h16M8 20h10M8 16h14" stroke="#fff" stroke-width="2" stroke-linecap="round"/>
          </svg>
        </div>
        <transition name="fade">
          <span v-show="!collapsed" class="logo-text">lite-baas</span>
        </transition>
      </div>

      <!-- Navigation Menu -->
      <nav class="sidebar-nav">
        <!-- 动态菜单（数据库驱动，无分组标签） -->
        <template v-for="menu in dynamicMenus" :key="'dyn-' + menu.id">
          <div
            class="nav-item"
            :class="{ active: menu.path && activeMenu === menu.path }"
            @click="handleMenuClick(menu)"
            :title="menu.name"
          >
            <component :is="resolveIcon(menu.icon)" class="nav-icon" />
            <transition name="fade">
              <span v-show="!collapsed" class="nav-label">{{ menu.name }}</span>
            </transition>
            <span v-if="menu.children && menu.children.length > 0 && !collapsed" class="nav-arrow" :class="{ expanded: expandedMenus[menu.id] }">
              <ArrowRight style="width:12px;height:12px" />
            </span>
          </div>
          <!-- 子菜单 -->
          <template v-if="menu.children && menu.children.length > 0 && expandedMenus[menu.id]">
            <div
              v-for="child in menu.children"
              :key="'dyn-sub-' + child.id"
              class="nav-item nav-item-child"
              :class="{ active: child.path && activeMenu === child.path }"
              @click="handleMenuClick(child)"
              :title="child.name"
            >
              <component :is="resolveIcon(child.icon)" class="nav-icon" />
              <transition name="fade">
                <span v-show="!collapsed" class="nav-label">{{ child.name }}</span>
              </transition>
            </div>
          </template>
        </template>

        <!-- 开发 -->
        <transition name="fade">
          <div v-show="!collapsed" class="nav-group-label">开发</div>
        </transition>
        <template v-for="item in devMenuItems" :key="'dev-' + item.path">
          <div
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

        <!-- 系统管理 -->
        <transition name="fade">
          <div v-show="!collapsed" class="nav-group-label">系统管理</div>
        </transition>
        <template v-for="item in adminMenuItems" :key="'admin-' + item.path">
          <div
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
            <span class="breadcrumb-item">首页</span>
            <span v-if="currentPageTitle" class="breadcrumb-sep">/</span>
            <span v-if="currentPageTitle" class="breadcrumb-item active">{{ currentPageTitle }}</span>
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
      <div v-if="tabStore.tabs.value.length > 0" class="tab-bar">
        <div class="tab-list">
          <div
            v-for="tab in tabStore.tabs.value"
            :key="tab.path"
            class="tab-item"
            :class="{ active: tab.path === route.path }"
            @click="handleTabClick(tab)"
          >
            <span class="tab-title">{{ tab.title }}</span>
            <el-icon class="tab-close" :size="14" @click.stop="handleTabClose(tab.path)"><Close /></el-icon>
          </div>
        </div>
      </div>
      <main class="app-content">
        <router-view v-slot="{ Component }">
          <keep-alive :include="tabStore.tabs.value.map(t => t.path)">
            <component :is="Component" />
          </keep-alive>
        </router-view>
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
  white-space: nowrap;
  transition: all 0.2s ease;
}

.nav-item:hover {
  background: var(--baas-sidebar-item-hover);
  color: var(--baas-sidebar-text-active);
  transition: all 0.2s ease;
}

.nav-item.active {
  background: var(--baas-sidebar-item-active);
  color: var(--baas-sidebar-text-active);
}

.nav-item.active .nav-icon {
  color: var(--baas-primary);
}

.nav-icon {
  width: 18px;
  height: 18px;
  flex-shrink: 0;
  transition: color 0.2s ease;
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
  flex: 1;
}

.nav-arrow {
  display: flex;
  align-items: center;
  transition: transform 0.2s ease;
}

.nav-arrow.expanded {
  transform: rotate(90deg);
}

.nav-item-child {
  padding-left: 44px !important;
  font-size: 13px;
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
  color: #94a3b8;
  transition: color 0.15s;
  font-size: 13px;
}

.breadcrumb-item.active {
  color: #334155;
  font-weight: 500;
  cursor: default;
}

.breadcrumb-sep {
  color: #cbd5e1;
  margin: 0 4px;
  font-size: 12px;
}

.header-right { /* */ }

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

/* ===== Tab Bar ===== */
.tab-bar {
  height: 36px;
  background: #fff;
  border-bottom: 1px solid #e8e8e8;
  flex-shrink: 0;
  display: flex;
  align-items: stretch;
}
.tab-list {
  display: flex;
  align-items: stretch;
  overflow-x: auto;
  flex: 1;
}
.tab-item {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 0 12px;
  font-size: 13px;
  color: #595959;
  background: #fafafa;
  border-right: 1px solid #e8e8e8;
  cursor: pointer;
  white-space: nowrap;
  transition: background 0.15s;
  user-select: none;
  position: relative;
}
.tab-item:hover { background: #f0f0f0; }
.tab-item.active {
  background: #fff;
  color: var(--baas-primary);
  border-bottom: 2px solid var(--baas-primary);
}
.tab-title { max-width: 140px; overflow: hidden; text-overflow: ellipsis; }
.tab-close {
  flex-shrink: 0;
  color: #bfbfbf;
  border-radius: 3px;
  transition: color 0.15s, background 0.15s;
}
.tab-close:hover { color: #ff4d4f; background: rgba(255,77,79,0.1); }

/* ===== Content ===== */
.app-content {
  flex: 1;
  overflow-y: auto;
  background: var(--baas-content-bg);
}
</style>
