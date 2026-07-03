import { defineStore } from 'pinia'
import { ref, computed } from 'vue'

export interface UserInfo {
  id: number
  username: string
  email: string
  display_name: string
  organization_id: number | null
  status: string
  created_at: string
  updated_at: string
}

export interface RoleBinding {
  id: number
  user_id: number
  role_id: number
  project_id: number
  role?: { id: number; name: string; slug: string }
  project?: { id: number; name: string; slug: string }
}

export const useAuthStore = defineStore('auth', () => {
  const token = ref<string>(localStorage.getItem('token') || '')
  const user = ref<UserInfo | null>(null)
  const permissions = ref<string[]>([])
  const bindings = ref<RoleBinding[]>([])

  const isLoggedIn = computed(() => !!token.value && !!user.value)

  function hasPermission(code: string): boolean {
    return permissions.value.includes(code)
  }

  function hasAnyPermission(...codes: string[]): boolean {
    return codes.some(c => permissions.value.includes(c))
  }

  function setAuth(t: string, u: UserInfo) {
    token.value = t
    user.value = u
    localStorage.setItem('token', t)
  }

  function setPermissions(perms: string[], b: RoleBinding[]) {
    permissions.value = perms
    bindings.value = b
  }

  function clearAuth() {
    token.value = ''
    user.value = null
    permissions.value = []
    bindings.value = []
    localStorage.removeItem('token')
  }

  return {
    token, user, permissions, bindings,
    isLoggedIn,
    hasPermission, hasAnyPermission,
    setAuth, setPermissions, clearAuth,
  }
})
