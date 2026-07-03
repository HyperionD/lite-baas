<script setup lang="ts">
import { ref, reactive } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import { User, Lock } from '@element-plus/icons-vue'
import { login, getMe } from '../api'
import { useAuthStore } from '../stores/auth'

const router = useRouter()
const route = useRoute()
const authStore = useAuthStore()

const loading = ref(false)
const form = reactive({
  username: '',
  password: '',
})

async function handleLogin() {
  if (!form.username || !form.password) {
    ElMessage.warning('请输入用户名和密码')
    return
  }

  loading.value = true
  try {
    const loginResp = await login(form.username, form.password)
    const { token, user } = loginResp.data

    authStore.setAuth(token, user)

    // 获取权限信息
    try {
      const meResp = await getMe()
      authStore.setPermissions(meResp.data.permissions || [], meResp.data.bindings || [])
    } catch {
      // 权限获取失败不影响登录
    }

    ElMessage.success(`欢迎回来，${user.display_name || user.username}`)

    // 跳转到原始目标页面
    const redirect = (route.query.redirect as string) || '/projects'
    router.push(redirect)
  } catch (e: any) {
    const msg = e.response?.data?.error?.message || '登录失败，请检查用户名和密码'
    ElMessage.error(msg)
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="login-page">
    <div class="login-card">
      <div class="login-header">
        <div class="login-logo">
          <svg viewBox="0 0 32 32" width="40" height="40">
            <rect width="32" height="32" rx="6" fill="#1677ff" />
            <text x="16" y="22" text-anchor="middle" fill="white" font-size="16" font-weight="bold">B</text>
          </svg>
        </div>
        <h1>lite-baas</h1>
        <p>低代码 BaaS 平台</p>
      </div>

      <el-form class="login-form" @submit.prevent="handleLogin">
        <el-form-item>
          <el-input
            v-model="form.username"
            placeholder="用户名"
            size="large"
            :prefix-icon="User"
          />
        </el-form-item>
        <el-form-item>
          <el-input
            v-model="form.password"
            type="password"
            placeholder="密码"
            size="large"
            :prefix-icon="Lock"
            show-password
          />
        </el-form-item>
        <el-form-item>
          <el-button
            type="primary"
            size="large"
            :loading="loading"
            native-type="submit"
            style="width: 100%"
          >
            {{ loading ? '登录中...' : '登 录' }}
          </el-button>
        </el-form-item>
      </el-form>

      <div class="login-footer">
        <span>默认管理员: admin / admin123</span>
      </div>
    </div>
  </div>
</template>

<style scoped>
.login-page {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
}

.login-card {
  width: 400px;
  padding: 48px 40px 36px;
  background: #fff;
  border-radius: 12px;
  box-shadow: 0 20px 60px rgba(0, 0, 0, 0.15);
}

.login-header {
  text-align: center;
  margin-bottom: 36px;
}

.login-logo {
  margin-bottom: 16px;
}

.login-header h1 {
  margin: 0;
  font-size: 24px;
  font-weight: 700;
  color: #1a1a1a;
}

.login-header p {
  margin: 8px 0 0;
  font-size: 14px;
  color: #999;
}

.login-form :deep(.el-input__wrapper) {
  border-radius: 8px;
}

.login-footer {
  text-align: center;
  font-size: 12px;
  color: #bbb;
  margin-top: 8px;
}
</style>
