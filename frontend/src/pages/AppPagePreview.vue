<script setup lang="ts">
import { ref, onMounted, onUnmounted, computed, nextTick, watch } from 'vue'
import { useRoute } from 'vue-router'
import { getAppPagePreview, listData } from '../api'
import { useTabStore } from '../stores/tabs'
import { useEventBus } from '../composables/useEventBus'
import ComponentRenderer from '../components/ComponentRenderer.vue'
import DialogOverlay from '../components/DialogOverlay.vue'
import { getLayout, canvasPxW, canvasPxH, compStyle, heightToPx } from '../utils/canvas'

const route = useRoute()
const tabStore = useTabStore()
const eventBus = useEventBus()
const pageSlug = route.params.page_slug as string

const loading = ref(true)
const page = ref<any>(null)
const dsl = ref<any>(null)
const error = ref('')
const boundData = ref<Record<string, Record<string, any>>>({})
const wrapperW = ref(1104)
const wrapperRef = ref<HTMLElement | null>(null)
let resizeObserver: ResizeObserver | null = null

const layout = computed(() => getLayout(dsl.value))
const designW = computed(() => canvasPxW(layout.value))
const viewScale = computed(() => designW.value > 0 ? wrapperW.value / designW.value : 1)
const canvasH = computed(() => canvasPxH((dsl.value?.components || []).filter((c: any) => c.type !== 'dialog' && !c.parentId), layout.value, viewScale.value))

const dialogComponents = computed(() =>
  dsl.value?.components?.filter((c: any) => c.type === 'dialog') || []
)
const nonDialogComponents = computed(() =>
  dsl.value?.components?.filter((c: any) => c.type !== 'dialog' && !c.parentId) || []
)

function getChildrenOf(parentId: string): any[] {
  return dsl.value?.components?.filter((c: any) => c.parentId === parentId) || []
}

const compHeights = computed(() => {
  const map: Record<string, number> = {}
  if (dsl.value?.components) {
    for (const comp of dsl.value.components) {
      map[comp.id] = heightToPx(comp.grid?.h ?? 1, layout.value, viewScale.value) - 8
    }
  }
  return map
})

function mergedProps(comp: any): Record<string, any> {
  return { ...comp.props, _limitHeight: compHeights.value[comp.id] ?? 400 }
}

function recalcScale() {
  const w = wrapperRef.value?.clientWidth
  if (w && w > 0) wrapperW.value = w
}

async function executeBindings(resolvedQueries: any[]) {
  const result: Record<string, Record<string, any>> = {}
  for (const rq of resolvedQueries) {
    const compData: Record<string, any> = {}
    for (const [propKey, binding] of Object.entries(rq.bindings) as [string, any][]) {
      try {
        if (binding.operation === 'count') {
          const resp = await listData(binding.collection, { page: 1, page_size: 1 })
          compData[propKey] = resp.meta?.total ?? 0
        } else if (binding.operation === 'first' && binding.fieldName) {
          const resp = await listData(binding.collection, { page: 1, page_size: 1 })
          compData[propKey] = resp.data?.[0]?.[binding.fieldName] ?? '—'
        } else { compData[propKey] = binding.collection }
      } catch { compData[propKey] = '—' }
    }
    result[rq.componentId] = compData
  }
  boundData.value = result
}

async function fetchPage() {
  loading.value = true; error.value = ''
  try {
    const resp = await getAppPagePreview(pageSlug)
    page.value = resp.data; dsl.value = resp.data.dsl || null
    eventBus.registerEvents(dsl.value?.events || [])
    document.title = (resp.data.name || 'lite-baas') + ' · 预览'
    tabStore.setTabTitle(route.path, resp.data.name + ' · 预览')
    if (dsl.value?.resolvedQueries?.length > 0) await executeBindings(dsl.value.resolvedQueries)
  } catch (e: any) {
    error.value = e.response?.status === 404 ? '页面不存在' : e.response?.data?.error?.message || '加载失败'
  } finally { loading.value = false }
}

watch(() => dsl.value?.components?.length, async (len) => {
  if (!len) return
  await nextTick()
  if (wrapperRef.value && !resizeObserver) {
    resizeObserver = new ResizeObserver(() => recalcScale())
    resizeObserver.observe(wrapperRef.value)
  }
  recalcScale()
})

onMounted(() => { fetchPage(); window.addEventListener('resize', recalcScale) })

function registerCompRef(id: string, el: any) {
  if (el) eventBus.registerComponent(id, el)
}
function onCompTrigger(eventName: string, payload?: any) {
  eventBus.emit(eventName, payload)
}

onUnmounted(() => { resizeObserver?.disconnect(); window.removeEventListener('resize', recalcScale); document.title = 'lite-baas · 低代码 BaaS 平台' })
</script>

<template>
  <div class="app-page-shell">
    <div v-if="error" class="app-page-error"><div class="error-icon">!</div><h2>{{ error }}</h2><p>无法加载此页面。</p></div>
    <div v-else-if="loading" class="app-page-loading"><div class="loading-spinner" /><p>加载页面中...</p></div>
    <template v-else>
      <div v-if="page?.name" class="app-page-title">{{ page.name }} <el-tag size="small" type="warning" style="margin-left:12px">预览</el-tag></div>
      <div v-if="dsl?.components?.length > 0" class="canvas-wrapper" ref="wrapperRef">
        <div class="canvas" :style="{ width: wrapperW + 'px', height: canvasH + 'px' }">
          <div v-for="comp in nonDialogComponents" :key="comp.id" :class="['canvas-comp', 'comp-type-' + comp.type]" :style="compStyle(comp, layout, viewScale)">
            <ComponentRenderer :component-type="comp.type" :config="mergedProps(comp)" :ref="(el: any) => registerCompRef(comp.id, el)" @trigger="onCompTrigger" />
          </div>
        </div>
      </div>
      <div v-else class="app-page-empty"><p>此页面暂无内容</p></div>
      <!-- Dialog 覆盖层（脱离画布流，position: fixed） -->
      <DialogOverlay v-for="comp in dialogComponents" :key="comp.id" :config="comp.props" :component-id="comp.id" :children="getChildrenOf(comp.id)" :layout="layout" :ref="(el: any) => registerCompRef(comp.id, el)" @trigger="onCompTrigger" />
    </template>
  </div>

</template>
<style scoped>
.app-page-shell { min-height: 100%; padding: 20px; }
.app-page-body { width: 100%; }
.app-page-title { font-size: 24px; font-weight: 700; color: #0f172a; margin-bottom: 24px; padding: 24px 24px 0; }
.canvas-wrapper { width: 100%; overflow: auto; }
.canvas { position: relative; margin: 0 auto; }
.canvas-comp { position: absolute; background: #fff; border-radius: 8px; box-shadow: 0 1px 4px rgba(0,0,0,0.06); overflow: auto; }
.app-page-error, .app-page-loading, .app-page-empty { display: flex; flex-direction: column; align-items: center; justify-content: center; min-height: 60vh; color: #8c8c8c; text-align: center; }
.error-icon { width: 56px; height: 56px; border-radius: 50%; background: #ff4d4f; color: #fff; font-size: 28px; font-weight: bold; display: flex; align-items: center; justify-content: center; margin-bottom: 16px; }
.app-page-error h2 { margin: 0 0 8px; color: #262626; font-size: 20px; }
.loading-spinner { width: 36px; height: 36px; border: 3px solid #e8e8e8; border-top-color: var(--baas-primary); border-radius: 50%; animation: spin 0.8s linear infinite; margin-bottom: 12px; }
@keyframes spin { to { transform: rotate(360deg); } }
.comp-type-button { background: transparent; box-shadow: none; }</style>
