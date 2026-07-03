import { createRouter, createWebHashHistory } from 'vue-router'
import ProjectList from '../pages/ProjectList.vue'
import ProjectDetail from '../pages/ProjectDetail.vue'

const router = createRouter({
  history: createWebHashHistory(),
  routes: [
    { path: '/', redirect: '/projects' },
    { path: '/login', name: 'login', component: () => import('../pages/LoginPage.vue'), meta: { guest: true } },
    { path: '/projects', name: 'projects', component: ProjectList, meta: { requiresAuth: true } },
    { path: '/projects/:pid', name: 'project-detail', component: ProjectDetail, meta: { requiresAuth: true } },
    { path: '/users', name: 'users', component: () => import('../pages/UserList.vue'), meta: { requiresAuth: true } },
    { path: '/roles', name: 'roles', component: () => import('../pages/RoleList.vue'), meta: { requiresAuth: true } },
    { path: '/orgs', name: 'orgs', component: () => import('../pages/OrgList.vue'), meta: { requiresAuth: true } },
  ],
})

// 导航守卫：检查登录状态
router.beforeEach(async (to, _from, next) => {
  const token = localStorage.getItem('token')

  if (to.meta.requiresAuth) {
    if (!token) {
      // 未登录，跳转登录页
      next({ path: '/login', query: { redirect: to.fullPath } })
      return
    }

    // 如果 auth store 中没有用户信息，尝试获取
    const { useAuthStore } = await import('../stores/auth')
    const authStore = useAuthStore()
    if (!authStore.user) {
      try {
        const { getMe } = await import('../api')
        const resp = await getMe()
        authStore.setAuth(token, resp.data.user)
        authStore.setPermissions(resp.data.permissions || [], resp.data.bindings || [])
      } catch {
        localStorage.removeItem('token')
        next({ path: '/login', query: { redirect: to.fullPath } })
        return
      }
    }
  }

  if (to.meta.guest && token) {
    // 已登录用户访问登录页，重定向到首页
    next('/projects')
    return
  }

  next()
})

export default router
