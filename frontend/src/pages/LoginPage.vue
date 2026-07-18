<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import { User, Lock } from '@element-plus/icons-vue'
import { login, getMe } from '../api'
import { useAuthStore } from '../stores/auth'

const router = useRouter()
const route = useRoute()
const authStore = useAuthStore()

const loading = ref(false)
const rememberMe = ref(false)
const form = reactive({
  username: '',
  password: '',
})

const shapes = ref<{ x: number; y: number; size: number; delay: number; rotate: number }[]>([])

onMounted(() => {
  shapes.value = Array.from({ length: 8 }, () => ({
    x: Math.random() * 100,
    y: Math.random() * 100,
    size: Math.random() * 120 + 60,
    delay: Math.random() * 6,
    rotate: Math.random() * 360,
  }))
})

async function handleLogin() {
  if (!form.username || !form.password) {
    ElMessage.warning('请输入用户名和密码')
    return
  }

  loading.value = true
  try {
    const loginResp = await login(form.username, form.password, rememberMe.value)
    const { token, user } = loginResp.data

    authStore.setAuth(token, user, undefined, rememberMe.value)

    // 登录后加载用户权限
    try {
      const meResp = await getMe()
      authStore.setPermissions(meResp.data?.permissions || [])
    } catch { /* 权限加载失败不影响登录 */ }

    ElMessage.success(`欢迎回来，${user.display_name || user.username}`)

    const redirect = (route.query.redirect as string) || '/collections'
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
    <!-- 装饰几何形状 -->
    <div
      v-for="(s, i) in shapes"
      :key="i"
      class="deco-shape"
      :style="{
        left: s.x + '%',
        top: s.y + '%',
        width: s.size + 'px',
        height: s.size + 'px',
        animationDelay: s.delay + 's',
        transform: 'rotate(' + s.rotate + 'deg)',
      }"
    />

    <div class="login-container">
      <!-- 左侧品牌区 -->
      <div class="login-brand">
        <div class="brand-content">
          <svg viewBox="0 0 48 48" width="52" height="52" fill="none">
            <rect width="48" height="48" rx="12" fill="#6366F1"/>
            <path d="M16 18h16M16 24h14M16 30h18" stroke="white" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"/>
            <circle cx="34" cy="18" r="2" fill="#A5B4FC"/>
            <circle cx="32" cy="24" r="2" fill="#A5B4FC"/>
            <circle cx="36" cy="30" r="2" fill="#A5B4FC"/>
          </svg>
          <h1 class="brand-title">lite-baas</h1>
          <p class="brand-subtitle">低代码后端即服务平台</p>
          <div class="brand-features">
            <div class="brand-feature">
              <div class="feature-icon">
                <svg viewBox="0 0 20 20" width="14" height="14" fill="none">
                  <path d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" fill="currentColor"/>
                </svg>
              </div>
              <span>可视化数据模型设计</span>
            </div>
            <div class="brand-feature">
              <div class="feature-icon">
                <svg viewBox="0 0 20 20" width="14" height="14" fill="none">
                  <path d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" fill="currentColor"/>
                </svg>
              </div>
              <span>自动生成 CRUD API</span>
            </div>
            <div class="brand-feature">
              <div class="feature-icon">
                <svg viewBox="0 0 20 20" width="14" height="14" fill="none">
                  <path d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" fill="currentColor"/>
                </svg>
              </div>
              <span>拖拽式页面构建</span>
            </div>
          </div>
        </div>
      </div>

      <!-- 右侧玻璃登录卡片 -->
      <div class="login-card">
        <div class="login-card-header">
          <h2>登录</h2>
          <p>请输入您的账号信息</p>
        </div>

        <el-form class="login-form" action="#" @submit.prevent="handleLogin">
          <el-form-item>
            <el-input
              v-model="form.username"
              name="username"
              autocomplete="username"
              placeholder="用户名"
              size="large"
              :prefix-icon="User"
            />
          </el-form-item>
          <el-form-item>
            <el-input
              v-model="form.password"
              name="password"
              type="password"
              autocomplete="current-password"
              placeholder="密码"
              size="large"
              :prefix-icon="Lock"
              show-password
            />
          </el-form-item>
          <el-form-item class="remember-row">
            <el-checkbox v-model="rememberMe" size="large">记住我</el-checkbox>
          </el-form-item>
          <el-form-item>
            <el-button
              type="primary"
              size="large"
              :loading="loading"
              native-type="submit"
              class="login-btn"
            >
              {{ loading ? '登录中...' : '登 录' }}
            </el-button>
          </el-form-item>
        </el-form>

        <div class="login-card-footer">
          <div class="divider">
            <span>默认管理员</span>
          </div>
          <div class="default-account">
            <div class="account-item">
              <span class="account-label">用户名</span>
              <code>admin</code>
            </div>
            <div class="account-item">
              <span class="account-label">密码</span>
              <code>admin123</code>
            </div>
          </div>
        </div>
      </div>
    </div>

    <div class="login-version">lite-baas v2 · 低代码后端即服务平台</div>
  </div>
</template>

<style scoped>
.login-page {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  position: relative;
  overflow: hidden;
  background: #F8FAFC;
}

/* ===== 装饰几何形状 ===== */
.deco-shape {
  position: absolute;
  border-radius: 50%;
  pointer-events: none;
  z-index: 0;
  opacity: 0.5;
  animation: decoFloat 10s ease-in-out infinite alternate;
}

.deco-shape:nth-child(odd) {
  background: radial-gradient(circle, rgba(99, 102, 241, 0.06) 0%, transparent 70%);
}

.deco-shape:nth-child(even) {
  background: radial-gradient(circle, rgba(6, 182, 212, 0.05) 0%, transparent 70%);
}

@keyframes decoFloat {
  0% { transform: translate(0, 0) scale(1); }
  100% { transform: translate(20px, -30px) scale(1.1); }
}

/* ===== 登录容器 ===== */
.login-container {
  display: flex;
  position: relative;
  z-index: 1;
  gap: 0;
  width: 840px;
  max-width: 95vw;
  min-height: 500px;
  border-radius: 20px;
  overflow: hidden;
  background: #FFFFFF;
  box-shadow:
    0 1px 3px rgba(0, 0, 0, 0.04),
    0 4px 16px rgba(0, 0, 0, 0.03),
    0 0 0 1px rgba(0, 0, 0, 0.02);
}

/* ===== 左侧品牌区 ===== */
.login-brand {
  flex: 1;
  background: linear-gradient(160deg, #EEF2FF 0%, #F5F3FF 50%, #ECFDF5 100%);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 48px;
  position: relative;
}

.login-brand::before {
  content: '';
  position: absolute;
  inset: 0;
  background-image: radial-gradient(circle at 30% 70%, rgba(99, 102, 241, 0.04) 0%, transparent 50%);
  pointer-events: none;
}

.brand-content {
  position: relative;
  z-index: 1;
  text-align: center;
}

.brand-title {
  font-size: 34px;
  font-weight: 800;
  color: #0F172A;
  margin: 16px 0 8px;
  letter-spacing: -0.03em;
}

.brand-subtitle {
  font-size: 15px;
  color: #64748B;
  font-weight: 400;
  margin-bottom: 36px;
}

.brand-features {
  display: flex;
  flex-direction: column;
  gap: 14px;
  text-align: left;
}

.brand-feature {
  display: flex;
  align-items: center;
  gap: 10px;
  color: #475569;
  font-size: 14px;
  font-weight: 500;
}

.feature-icon {
  width: 24px;
  height: 24px;
  border-radius: 6px;
  background: #EEF2FF;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  color: #6366F1;
}

/* ===== 右侧登录卡片 ===== */
.login-card {
  width: 420px;
  background: rgba(255, 255, 255, 0.85);
  backdrop-filter: blur(20px);
  -webkit-backdrop-filter: blur(20px);
  border-left: 1px solid rgba(0, 0, 0, 0.03);
  display: flex;
  flex-direction: column;
  justify-content: center;
  padding: 48px 40px;
  position: relative;
}

.login-card-header {
  margin-bottom: 32px;
}

.login-card-header h2 {
  font-size: 24px;
  font-weight: 700;
  color: #0F172A;
  letter-spacing: -0.02em;
  margin: 0;
}

.login-card-header p {
  font-size: 14px;
  color: #64748B;
  margin-top: 6px;
}

/* ---- 表单 ---- */
.login-form {
  width: 100%;
}

.remember-row {
  margin-bottom: 8px;
}

.remember-row :deep(.el-checkbox__label) {
  color: #64748B;
  font-size: 14px;
}

.login-btn {
  width: 100%;
  height: 44px;
  font-size: 15px;
  font-weight: 600;
  border-radius: 10px;
  background: linear-gradient(135deg, #6366F1, #4F46E5);
  border: none;
  transition: all 0.2s ease;
}

.login-btn:hover {
  background: linear-gradient(135deg, #4F46E5, #4338CA);
  transform: translateY(-1px);
  box-shadow: 0 8px 25px rgba(99, 102, 241, 0.30);
}

/* ---- Input ---- */
:deep(.el-input__wrapper) {
  border-radius: 10px;
  background: #F8FAFC;
  border: 1.5px solid #E2E8F0;
  box-shadow: none !important;
  transition: all 0.2s ease;
  padding: 4px 12px;
}

:deep(.el-input__wrapper:hover) {
  border-color: #A5B4FC;
}

:deep(.el-input__wrapper.is-focus) {
  border-color: #6366F1;
  background: #FFFFFF;
  box-shadow: 0 0 0 3px rgba(99, 102, 241, 0.10) !important;
}

:deep(.el-input__inner) {
  height: 38px;
}

:deep(.el-input__prefix-inner) .el-icon {
  color: #94A3B8;
  font-size: 16px;
}

/* ---- Footer ---- */
.login-card-footer {
  margin-top: 28px;
}

.divider {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 12px;
  font-size: 10px;
  font-weight: 600;
  color: #CBD5E1;
  text-transform: uppercase;
  letter-spacing: 0.06em;
}

.divider::before,
.divider::after {
  content: '';
  flex: 1;
  height: 1px;
  background: #F1F5F9;
}

.default-account {
  display: flex;
  justify-content: center;
  gap: 24px;
}

.account-item {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 13px;
}

.account-label {
  color: #94A3B8;
}

.account-item code {
  font-family: var(--baas-code-font);
  font-size: 12px;
  font-weight: 500;
  padding: 2px 8px;
  background: #F1F5F9;
  border-radius: 6px;
  color: #6366F1;
}

/* ===== 底部版本号 ===== */
.login-version {
  position: absolute;
  bottom: 20px;
  left: 50%;
  transform: translateX(-50%);
  font-size: 12px;
  color: #CBD5E1;
  z-index: 1;
  white-space: nowrap;
}

/* ===== 响应式 ===== */
@media (max-width: 768px) {
  .login-container {
    flex-direction: column;
    width: 95vw;
    min-height: auto;
  }

  .login-brand {
    display: none;
  }

  .login-card {
    width: 100%;
    padding: 36px 28px;
    border-left: none;
  }

  .login-version {
    position: static;
    transform: none;
    margin-top: 20px;
  }
}
</style>
