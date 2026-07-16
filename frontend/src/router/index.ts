import { createRouter, createWebHashHistory } from 'vue-router'

const router = createRouter({
  history: createWebHashHistory(),
  routes: [
    { path: '/', redirect: '/home' },
    { path: '/home', name: 'home', component: () => import('../pages/HomePage.vue'), meta: { requiresAuth: true } },
    { path: '/login', name: 'login', component: () => import('../pages/LoginPage.vue'), meta: { guest: true } },
    { path: '/collections', name: 'collections', component: () => import('../pages/CollectionManagement.vue'), meta: { requiresAuth: true } },
    { path: '/users', name: 'users', component: () => import('../pages/UserList.vue'), meta: { requiresAuth: true } },
    { path: '/roles', name: 'roles', component: () => import('../pages/RoleList.vue'), meta: { requiresAuth: true } },
    { path: '/orgs', name: 'orgs', component: () => import('../pages/OrgList.vue'), meta: { requiresAuth: true } },
    { path: '/menus', name: 'menus', component: () => import('../pages/MenuManagement.vue'), meta: { requiresAuth: true } },
    { path: '/pages', name: 'page-list', component: () => import('../pages/PageList.vue'), meta: { requiresAuth: true } },
    { path: '/datasources', name: 'datasources', component: () => import('../pages/DataSourceManagement.vue'), meta: { requiresAuth: true } },
    { path: '/announcements', name: 'announcements', component: () => import('../pages/AnnouncementList.vue'), meta: { requiresAuth: true } },
    { path: '/pages/:pageId/builder', name: 'page-builder', component: () => import('../pages/PageBuilder.vue'), meta: { requiresAuth: true } },
    { path: '/app/:page_slug', name: 'app-page', component: () => import('../pages/AppPage.vue'), meta: { requiresAuth: true } },
    { path: '/workflows', name: 'workflow-list', component: () => import('../pages/WorkflowList.vue'), meta: { requiresAuth: true } },
    { path: '/workflows/:id/designer', name: 'workflow-designer', component: () => import('../pages/WorkflowDesigner.vue'), meta: { requiresAuth: true } },
    { path: '/workflow-tasks', name: 'workflow-tasks', component: () => import('../pages/WorkflowTasks.vue'), meta: { requiresAuth: true } },
    { path: '/workflow-instances', name: 'workflow-instances', component: () => import('../pages/WorkflowInstances.vue'), meta: { requiresAuth: true } },
    { path: '/workflow-instances/:id', name: 'workflow-instance-detail', component: () => import('../pages/WorkflowInstanceDetail.vue'), meta: { requiresAuth: true } },
    { path: '/app/:page_slug/preview', name: 'app-page-preview', component: () => import('../pages/AppPagePreview.vue'), meta: { requiresAuth: true } },
    // 兜底路由：自定义菜单路径未匹配时仍在布局内显示
    { path: '/:pathMatch(.*)*', name: 'not-found', component: () => import('../pages/NotFoundPage.vue'), meta: { requiresAuth: true } },
  ],
})

// 导航守卫：检查登录状态
router.beforeEach(async (to, _from, next) => {
  const token = localStorage.getItem('token') || sessionStorage.getItem('token')

  if (to.meta.requiresAuth) {
    if (!token) {
      next({ path: '/login', query: { redirect: to.fullPath } })
      return
    }

    const { useAuthStore } = await import('../stores/auth')
    const authStore = useAuthStore()
    if (!authStore.user) {
      try {
        const { getMe } = await import('../api')
        const resp = await getMe()
        authStore.setAuth(token, resp.data.user)
      } catch {
        localStorage.removeItem('token')
        next({ path: '/login', query: { redirect: to.fullPath } })
        return
      }
    }
  }

  if (to.meta.guest && token) {
    next('/collections')
    return
  }

  next()
})

export default router
