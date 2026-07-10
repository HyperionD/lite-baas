<script setup lang="ts">
import { useRoute, useRouter } from 'vue-router'
import { ArrowLeft } from '@element-plus/icons-vue'

const route = useRoute()
const router = useRouter()
</script>

<template>
  <div class="not-found">
    <div class="not-found-content">
      <div class="not-found-code">404</div>
      <h2>页面未找到</h2>
      <p class="not-found-path">路径 <code>{{ route.path }}</code> 没有匹配的页面</p>
      <p class="not-found-hint">请在菜单管理中检查该菜单项的路径配置</p>
      <el-button :icon="ArrowLeft" @click="router.push('/')">返回首页</el-button>
    </div>
  </div>
</template>

<style scoped>
.not-found {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 60vh;
  padding: 40px;
}

.not-found-content {
  text-align: center;
  max-width: 420px;
}

.not-found-code {
  font-size: 72px;
  font-weight: 800;
  color: #e2e8f0;
  line-height: 1;
  letter-spacing: -2px;
  margin-bottom: 12px;
  font-variant-numeric: tabular-nums;
}

.not-found-content h2 {
  font-size: 22px;
  font-weight: 600;
  color: #334155;
  margin: 0 0 8px;
}

.not-found-path {
  font-size: 13px;
  color: #94a3b8;
  margin-bottom: 4px;
}

.not-found-path code {
  font-size: 12px;
}

.not-found-hint {
  font-size: 12px;
  color: #cbd5e1;
  margin-bottom: 24px;
}
</style>
