import { defineStore } from 'pinia'
import { ref, computed } from 'vue'

export interface UserInfo {
  id: number
  username: string
  email: string
  display_name: string
  organization_id: number | null
  status: string
  roles?: any[]
  created_at: string
  updated_at: string
}

export const useAuthStore = defineStore('auth', () => {
  const initToken = localStorage.getItem('token') || sessionStorage.getItem('token') || ''
  const token = ref<string>(initToken)
  const user = ref<UserInfo | null>(null)
  const remembered = ref(!!localStorage.getItem('token'))
  const permissions = ref<string[]>([])
  const roles = ref<any[]>([])

  const isLoggedIn = computed(() => !!token.value && !!user.value)

  function hasPermission(code: string): boolean {
    if (!Array.isArray(permissions.value)) return false
    return permissions.value.includes(code)
  }

  function setAuth(t: string, u: UserInfo, perms?: string[], rem?: boolean) {
    token.value = t
    user.value = u
    permissions.value = Array.isArray(perms) ? perms : []
    const remember = rem !== undefined ? rem : !!localStorage.getItem('token')
    remembered.value = remember
    if (remember) {
      localStorage.setItem('token', t)
      sessionStorage.removeItem('token')
    } else {
      sessionStorage.setItem('token', t)
      localStorage.removeItem('token')
    }
  }

  function setPermissions(perms: string[]) {
    permissions.value = perms
  }

  function setRoles(r: any[]) {
    roles.value = r
  }

  function clearAuth() {
    token.value = ''
    user.value = null
    permissions.value = []
    roles.value = []
    remembered.value = false
    localStorage.removeItem('token')
    sessionStorage.removeItem('token')
  }

  return {
    token, user, remembered, permissions, roles,
    isLoggedIn, hasPermission,
    setAuth, setPermissions, setRoles, clearAuth,
  }
})
