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

export const useAuthStore = defineStore('auth', () => {
  // 初始化时优先从 localStorage 读取（记住我），回退到 sessionStorage
  const initToken = localStorage.getItem('token') || sessionStorage.getItem('token') || ''
  const token = ref<string>(initToken)
  const user = ref<UserInfo | null>(null)
  const remembered = ref(!!localStorage.getItem('token'))

  const isLoggedIn = computed(() => !!token.value && !!user.value)

  function setAuth(t: string, u: UserInfo, rem?: boolean) {
    token.value = t
    user.value = u
    // rem 未传入时，通过 token 当前所在存储自动判断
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

  function clearAuth() {
    token.value = ''
    user.value = null
    remembered.value = false
    localStorage.removeItem('token')
    sessionStorage.removeItem('token')
  }

  return {
    token, user, remembered,
    isLoggedIn,
    setAuth, clearAuth,
  }
})
