import { createRouter, createWebHashHistory } from 'vue-router'
import { ElMessage } from 'element-plus'
import { useAuthStore } from '../stores/auth'

const router = createRouter({
  history: createWebHashHistory(),
  routes: [
    { path: '/', redirect: '/home' },
    { path: '/home', name: 'home', component: () => import('../pages/HomePage.vue'), meta: { requiresAuth: true } },
    { path: '/login', name: 'login', component: () => import('../pages/LoginPage.vue'), meta: { guest: true } },
    { path: '/collections', name: 'collections', component: () => import('../pages/CollectionManagement.vue'), meta: { requiresAuth: true, permission: 'collection:read' } },
    { path: '/users', name: 'users', component: () => import('../pages/UserList.vue'), meta: { requiresAuth: true, permission: 'user:read' } },
    { path: '/roles', name: 'roles', component: () => import('../pages/RoleList.vue'), meta: { requiresAuth: true, permission: 'role:read' } },
    { path: '/orgs', name: 'orgs', component: () => import('../pages/OrgList.vue'), meta: { requiresAuth: true, permission: 'org:read' } },
    { path: '/menus', name: 'menus', component: () => import('../pages/MenuManagement.vue'), meta: { requiresAuth: true, permission: 'menu:read' } },
    { path: '/pages', name: 'page-list', component: () => import('../pages/PageList.vue'), meta: { requiresAuth: true, permission: 'page:read' } },
    { path: '/datasources', name: 'datasources', component: () => import('../pages/DataSourceManagement.vue'), meta: { requiresAuth: true, permission: 'datasource:read' } },
    { path: '/announcements', name: 'announcements', component: () => import('../pages/AnnouncementList.vue'), meta: { requiresAuth: true, permission: 'announcement:read' } },
    { path: '/pages/:pageId/builder', name: 'page-builder', component: () => import('../pages/PageBuilder.vue'), meta: { requiresAuth: true, permission: 'page:write' } },
    { path: '/app/:page_slug', name: 'app-page', component: () => import('../pages/AppPage.vue'), meta: { requiresAuth: true } },
    { path: '/workflows', name: 'workflow-list', component: () => import('../pages/WorkflowList.vue'), meta: { requiresAuth: true, permission: 'workflow:read' } },
    { path: '/workflows/:id/designer', name: 'workflow-designer', component: () => import('../pages/WorkflowDesigner.vue'), meta: { requiresAuth: true, permission: 'workflow:write' } },
    { path: '/workflow-tasks', name: 'workflow-tasks', component: () => import('../pages/WorkflowTasks.vue'), meta: { requiresAuth: true, permission: 'task:read' } },
    { path: '/workflow-instances', name: 'workflow-instances', component: () => import('../pages/WorkflowInstances.vue'), meta: { requiresAuth: true, permission: 'instance:read' } },
    { path: '/workflow-instances/:id', name: 'workflow-instance-detail', component: () => import('../pages/WorkflowInstanceDetail.vue'), meta: { requiresAuth: true, permission: 'instance:read' } },
    { path: '/app/:page_slug/preview', name: 'app-page-preview', component: () => import('../pages/AppPagePreview.vue'), meta: { requiresAuth: true } },
    // 兜底路由：自定义菜单路径未匹配时仍在布局内显示
    { path: '/:pathMatch(.*)*', name: 'not-found', component: () => import('../pages/NotFoundPage.vue'), meta: { requiresAuth: true } },
  ],
})

// 导航守卫：检查登录状态和权限
router.beforeEach(async (to, _from, next) => {
  const token = localStorage.getItem('token') || sessionStorage.getItem('token')

  if (to.meta.requiresAuth) {
    if (!token) {
      next({ path: '/login', query: { redirect: to.fullPath } })
      return
    }

    const authStore = useAuthStore()
    if (!authStore.user || authStore.permissions.length === 0) {
      try {
        const { getMe } = await import('../api')
        const resp = await getMe()
        // Backend now returns permissions in auth/me response
        const userPerms = resp.data.permissions
        const userRoles = resp.data.roles
        authStore.setAuth(token, resp.data.user, userPerms)
        if (userRoles) authStore.setRoles(userRoles)
      } catch (e: any) {
        if (e?.response?.status === 401) {
          // 401 = token 过期/无效，清除并跳转登录
          localStorage.removeItem('token')
          sessionStorage.removeItem('token')
          next({ path: '/login', query: { redirect: to.fullPath } })
          return
        }
        // 非 401 错误（500/网络异常），不中断导航
        // 清空权限让页面自行处理无权限状态
        authStore.setPermissions([])
        next()
        return
      }
    }

    // 权限检查
    if (to.meta.permission && !authStore.hasPermission(to.meta.permission)) {
      ElMessage.warning('无权限访问该页面')
      next('/home')
      return
    }
  }

  if (to.meta.guest && token) {
    next('/home')
    return
  }

  next()
})

export default router
