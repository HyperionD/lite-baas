<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  DataBoard, FolderOpened, Fold, Expand, Setting, User, UserFilled, SwitchButton, ArrowDown, Document, ArrowRight, Menu, HomeFilled, Grid, Collection, Close, Share, Bell, Connection, Monitor,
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

const sidebarWidth = computed(() => collapsed.value ? '64px' : '240px')

// 首页（置顶）
const topMenuItems = [
  { path: '/home', icon: HomeFilled, title: '首页' },
]

// 开发分类菜单
const devMenuItems = [
  { path: '/collections', icon: Collection, title: '数据表管理' },
  { path: '/pages', icon: Document, title: '应用开发' },
  { path: '/workflows', icon: Share, title: '流程管理' },
  { path: '/workflow-instances', icon: Grid, title: '流程实例' },
  { path: '/workflow-tasks', icon: Bell, title: '我的待办' },
  { path: '/menus', icon: Menu, title: '菜单管理' },
  { path: '/announcements', icon: DataBoard, title: '公告管理' },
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
    goPath(menu.path, menu.name)
  }
}

function goPath(path: string, title?: string) {
  tabStore.openTab(path, title)
  router.push(path)
}

function navigate(path: string) {
  const item = [...devMenuItems, ...adminMenuItems].find(i => i.path === path)
  goPath(path, item?.title)
}

const iconMap: Record<string, any> = {
  FolderOpened, Document, Setting, User, DataBoard, Grid, Menu, HomeFilled, Collection, Monitor,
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
  if (path && path !== '/login' && path !== '/home') {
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
  '/home': '首页',
  '/collections': '数据表管理',
  '/pages': '页面管理',
  '/menus': '菜单管理',
  '/workflows': '流程管理',
  '/workflow-tasks': '我的待办',
  '/workflow-instances': '流程实例',
  '/users': '用户管理',
  '/roles': '角色管理',
  '/orgs': '组织管理',
  '/announcements': '公告管理',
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
    confirmButtonClass: 'el-button--danger',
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
      class="app-sidebar glass-sidebar"
      :class="{ collapsed }"
      :style="{ width: sidebarWidth }"
    >
      <!-- Logo -->
      <div class="sidebar-logo" @click="router.push('/')">
        <div class="logo-icon">
          <svg viewBox="0 0 32 32" width="28" height="28" fill="none">
            <rect width="32" height="32" rx="8" fill="#6366F1"/>
            <path d="M10 10h12M10 16h10M10 22h14" stroke="#fff" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"/>
            <circle cx="24" cy="10" r="1.8" fill="#A5B4FC"/>
            <circle cx="22" cy="16" r="1.8" fill="#A5B4FC"/>
            <circle cx="26" cy="22" r="1.8" fill="#A5B4FC"/>
          </svg>
        </div>
        <transition name="fade">
          <span v-show="!collapsed" class="logo-text">lite-baas</span>
        </transition>
        <transition name="fade">
          <span v-show="!collapsed" class="logo-badge">v2</span>
        </transition>
      </div>

      <!-- Navigation Menu -->
      <nav class="sidebar-nav">
        <!-- 首页 -->
        <template v-for="item in topMenuItems" :key="'top-' + item.path">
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
        <div v-show="!collapsed" class="nav-group-label" style="margin-top:4px">
          <span class="nav-group-dot" />
          功能
        </div>
        <!-- 动态菜单（数据库驱动） -->
        <template v-for="menu in dynamicMenus" :key="'dyn-' + menu.id">
          <div
            class="nav-item"
            :class="{
              active: menu.path && activeMenu === menu.path,
              'has-children': menu.children && menu.children.length > 0,
              expanded: expandedMenus[menu.id],
            }"
            @click="handleMenuClick(menu)"
            :title="menu.name"
          >
            <component :is="resolveIcon(menu.icon)" class="nav-icon" />
            <transition name="fade">
              <span v-show="!collapsed" class="nav-label">{{ menu.name }}</span>
            </transition>
            <span v-if="menu.children && menu.children.length > 0 && !collapsed" class="nav-arrow" :class="{ expanded: expandedMenus[menu.id] }">
              <ArrowRight style="width:14px;height:14px" />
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
              <div class="nav-dot" />
              <transition name="fade">
                <span v-show="!collapsed" class="nav-label">{{ child.name }}</span>
              </transition>
            </div>
          </template>
        </template>

        <!-- 开发 -->
        <div v-show="!collapsed" class="nav-group-label">
          <span class="nav-group-dot" />
          开发
        </div>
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
        <div v-show="!collapsed" class="nav-group-label">
          <span class="nav-group-dot" />
          系统管理
        </div>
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
            <span v-show="!collapsed" class="nav-label">收起侧栏</span>
          </transition>
        </div>
      </div>
    </aside>

    <!-- Main Content Area -->
    <div class="app-main">
      <!-- Header -->
      <header class="app-header glass-header">
        <div class="header-left">
          <div class="breadcrumb">
            <el-icon :size="14" color="#94A3B8"><HomeFilled /></el-icon>
            <span class="breadcrumb-sep">/</span>
            <span v-if="currentPageTitle" class="breadcrumb-item active">{{ currentPageTitle }}</span>
          </div>
        </div>
        <div class="header-right">
          <el-dropdown trigger="click" @command="(cmd: string) => { if (cmd === 'logout') handleLogout() }">
            <span class="user-dropdown-trigger">
              <div class="user-avatar">
                <span>{{ (authStore.user?.display_name || authStore.user?.username || '用')[0].toUpperCase() }}</span>
              </div>
              <span class="user-name">{{ authStore.user?.display_name || '用户' }}</span>
              <el-icon class="arrow"><ArrowDown /></el-icon>
            </span>
            <template #dropdown>
              <el-dropdown-menu>
                <div class="dropdown-user-info">
                  <div class="dropdown-user-name">{{ authStore.user?.display_name || '用户' }}</div>
                  <div class="dropdown-user-email">{{ authStore.user?.username }}</div>
                </div>
                <el-dropdown-item divided command="logout">
                  <el-icon><SwitchButton /></el-icon>
                  <span>退出登录</span>
                </el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </div>
      </header>

      <!-- Tab Bar -->
      <div v-if="tabStore.tabs.value.length > 0" class="tab-bar glass-tabs">
        <div class="tab-list">
          <div
            v-for="tab in tabStore.tabs.value"
            :key="tab.path"
            class="tab-item"
            :class="{ active: tab.path === route.path }"
            @click="handleTabClick(tab)"
          >
            <span class="tab-title">{{ tab.title }}</span>
            <el-icon class="tab-close" :size="13" @click.stop="handleTabClose(tab.path)"><Close /></el-icon>
          </div>
        </div>
      </div>

      <!-- Page Content -->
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
  position: relative;
  z-index: 1;
}

/* ================================================================
   Sidebar — Light Glass Panel
   ================================================================ */
.app-sidebar {
  display: flex;
  flex-direction: column;
  transition: width 0.25s cubic-bezier(0.4, 0, 0.2, 1);
  overflow: hidden;
  flex-shrink: 0;
  user-select: none;
  z-index: 100;
}

.glass-sidebar {
  background: rgba(255, 255, 255, 0.75);
  backdrop-filter: blur(20px);
  -webkit-backdrop-filter: blur(20px);
  border-right: 1px solid rgba(0, 0, 0, 0.06);
}

.sidebar-logo {
  display: flex;
  align-items: center;
  gap: 10px;
  height: 44px;
  padding: 0 16px;
  cursor: pointer;
  border-bottom: 1px solid rgba(0, 0, 0, 0.04);
  flex-shrink: 0;
}

.logo-icon {
  flex-shrink: 0;
  display: flex;
  align-items: center;
}

.logo-text {
  font-size: 17px;
  font-weight: 700;
  color: #0F172A;
  white-space: nowrap;
  letter-spacing: -0.02em;
}

.logo-badge {
  font-size: 10px;
  font-weight: 600;
  color: #6366F1;
  background: rgba(99, 102, 241, 0.10);
  padding: 1px 7px;
  border-radius: 6px;
  white-space: nowrap;
  letter-spacing: 0.02em;
}

/* ===== Navigation ===== */
.sidebar-nav {
  flex: 1;
  padding: 10px 8px;
  overflow-y: auto;
}

.nav-item {
  display: flex;
  align-items: center;
  gap: 10px;
  height: 38px;
  padding: 0 10px;
  margin-bottom: 2px;
  border-radius: 8px;
  color: #64748B;
  cursor: pointer;
  white-space: nowrap;
  transition: all 0.15s ease;
  position: relative;
  font-size: 13.5px;
}

.nav-item:hover {
  background: #F1F5F9;
  color: #0F172A;
}

.nav-item.active {
  background: rgba(99, 102, 241, 0.08);
  color: #6366F1;
}

.nav-item.active::before {
  content: '';
  position: absolute;
  left: -8px;
  top: 50%;
  transform: translateY(-50%);
  width: 3px;
  height: 20px;
  background: #6366F1;
  border-radius: 0 3px 3px 0;
}

.nav-item.active .nav-icon {
  color: #6366F1;
}

.nav-icon {
  width: 18px;
  height: 18px;
  flex-shrink: 0;
  transition: color 0.15s ease;
}

.nav-group-label {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 10px;
  font-weight: 600;
  color: #94A3B8;
  padding: 16px 10px 6px;
  text-transform: uppercase;
  letter-spacing: 0.08em;
  white-space: nowrap;
}

.nav-group-dot {
  width: 3px;
  height: 3px;
  border-radius: 50%;
  background: #CBD5E1;
}

.nav-label {
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
}

.nav-arrow {
  display: flex;
  align-items: center;
  transition: transform 0.2s ease;
  opacity: 0.35;
}

.nav-arrow.expanded {
  transform: rotate(90deg);
  opacity: 0.6;
}

.nav-item-child {
  padding-left: 38px !important;
  font-size: 13px;
  height: 34px;
}

.nav-dot {
  width: 5px;
  height: 5px;
  border-radius: 50%;
  background: #CBD5E1;
  flex-shrink: 0;
}

.nav-item-child.active .nav-dot {
  background: #6366F1;
}

/* ===== Sidebar Footer ===== */
.sidebar-footer {
  padding: 8px;
  border-top: 1px solid rgba(0, 0, 0, 0.04);
  flex-shrink: 0;
}

.collapse-btn {
  display: flex;
  align-items: center;
  gap: 10px;
  height: 38px;
  padding: 0 10px;
  border-radius: 8px;
  color: #94A3B8;
  cursor: pointer;
  transition: all 0.15s ease;
  font-size: 13px;
}

.collapse-btn:hover {
  background: #F1F5F9;
  color: #64748B;
}

/* ================================================================
   Main Area
   ================================================================ */
.app-main {
  flex: 1;
  display: flex;
  flex-direction: column;
  min-width: 0;
  overflow: hidden;
  position: relative;
  z-index: 1;
}

/* ================================================================
   Header — Light Glass Bar
   ================================================================ */
.app-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  height: var(--baas-header-height);
  padding: 0 16px;
  flex-shrink: 0;
  z-index: 50;
}

.glass-header {
  background: rgba(255, 255, 255, 0.70);
  backdrop-filter: blur(20px);
  -webkit-backdrop-filter: blur(20px);
  border-bottom: 1px solid rgba(0, 0, 0, 0.05);
}

.breadcrumb {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 14px;
}

.breadcrumb-item {
  color: #94A3B8;
  transition: color 0.15s;
  font-size: 14px;
  font-weight: 500;
}

.breadcrumb-item.active {
  color: #334155;
  font-weight: 600;
  cursor: default;
}

.breadcrumb-sep {
  color: #CBD5E1;
  font-size: 14px;
  font-weight: 300;
}

.header-right {
  display: flex;
  align-items: center;
  gap: 8px;
}

/* ---- User Dropdown ---- */
.user-dropdown-trigger {
  display: flex;
  align-items: center;
  gap: 8px;
  cursor: pointer;
  padding: 4px 10px 4px 4px;
  border-radius: 10px;
  transition: background 0.15s;
  font-size: 14px;
  color: #475569;
}

.user-dropdown-trigger:hover {
  background: #F1F5F9;
}

.user-avatar {
  width: 30px;
  height: 30px;
  border-radius: 8px;
  background: linear-gradient(135deg, #6366F1, #818CF8);
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 13px;
  font-weight: 700;
  color: #FFFFFF;
  flex-shrink: 0;
}

.user-name {
  max-width: 100px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-weight: 500;
}

.arrow {
  font-size: 12px;
  color: #94A3B8;
  transition: transform 0.2s;
}

.user-dropdown-trigger:hover .arrow {
  transform: rotate(180deg);
}

:deep(.dropdown-user-info) {
  padding: 4px 12px 8px;
  border-bottom: 1px solid #F1F5F9;
  margin-bottom: 4px;
}

:deep(.dropdown-user-name) {
  font-size: 14px;
  font-weight: 600;
  color: #0F172A;
}

:deep(.dropdown-user-email) {
  font-size: 12px;
  color: #94A3B8;
  margin-top: 2px;
}

/* ================================================================
   Tab Bar — Light Glass Tabs
   ================================================================ */
.tab-bar {
  height: 38px;
  flex-shrink: 0;
  display: flex;
  align-items: stretch;
  padding: 0 8px;
}

.glass-tabs {
  background: rgba(255, 255, 255, 0.50);
  backdrop-filter: blur(12px);
  -webkit-backdrop-filter: blur(12px);
  border-bottom: 1px solid rgba(0, 0, 0, 0.04);
}

.tab-list {
  display: flex;
  align-items: stretch;
  overflow-x: auto;
  flex: 1;
  gap: 2px;
}

.tab-item {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 0 12px;
  font-size: 13px;
  color: #94A3B8;
  cursor: pointer;
  white-space: nowrap;
  transition: all 0.15s ease;
  user-select: none;
  position: relative;
  border-radius: 0;
  border-bottom: 2px solid transparent;
}

.tab-item:hover {
  color: #475569;
  background: rgba(0, 0, 0, 0.02);
}

.tab-item.active {
  color: #6366F1;
  background: rgba(99, 102, 241, 0.06);
  border-bottom-color: #6366F1;
  font-weight: 500;
}

.tab-title {
  max-width: 140px;
  overflow: hidden;
  text-overflow: ellipsis;
}

.tab-close {
  flex-shrink: 0;
  color: transparent;
  border-radius: 4px;
  transition: all 0.15s;
  padding: 1px;
}

.tab-item:hover .tab-close {
  color: #CBD5E1;
}

.tab-close:hover {
  color: #EF4444 !important;
  background: rgba(239, 68, 68, 0.08);
}

/* ================================================================
   Content
   ================================================================ */
.app-content {
  flex: 1;
  overflow-y: auto;
  padding: var(--baas-content-padding);
}

/* ================================================================
   Transitions
   ================================================================ */
.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.15s ease;
}

.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}
</style>
