<script setup lang="ts">
import { ref, onMounted, onBeforeUnmount, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { ArrowLeft, Delete, View } from '@element-plus/icons-vue'
import { getPage, getPageDraft, savePageDraft, publishPage, listWorkflows, listCollections } from '../api'
import { getPaletteItems, componentRegistry } from '../components/registry'
import ComponentRenderer from '../components/ComponentRenderer.vue'
import { DEFAULT_LAYOUT, getLayout, colToPx, rowToPx, widthToPx, heightToPx, canvasPxW } from '../utils/canvas'

const route = useRoute()
const router = useRouter()
const pageId = Number(route.params.pageId)

const loading = ref(false)
const saving = ref(false)
const page = ref<any>(null)
const dsl = ref<any>({ version: 1, layout: { ...DEFAULT_LAYOUT }, components: [], events: [] })
const selectedCompId = ref<string | null>(null)
const hoverCompId = ref<string | null>(null)
const isDragOver = ref(false)
const containerDropTarget = ref<string | null>(null)
const paletteItems = getPaletteItems()

function isContainerType(compType: string): boolean {
  return componentRegistry[compType]?.isContainer === true
}
const allCanvasComponents = computed(() =>
  dsl.value.components
)

function isHovering(compId: string) { return hoverCompId.value === compId }

const layout = computed(() => getLayout(dsl.value))
const COL_STEP = computed(() => 80 + layout.value.gutter)
const ROW_STEP = computed(() => layout.value.rowHeight + layout.value.gutter)

const GRID_SUBDIV = 4 // 子网格细分数：每个网格单元分 4 份

/** 将像素增量吸附到子网格坐标（返回小数网格值） */
function snapToGrid(deltaPx: number, step: number): number {
  return Math.round(deltaPx / step * GRID_SUBDIV) / GRID_SUBDIV
}

let compIdCounter = 0
function nextCompId(): string { compIdCounter++; return `c_${Date.now()}_${compIdCounter}` }

const selectedComp = computed(() => {
  if (!selectedCompId.value || !dsl.value) return null
  return dsl.value.components.find((c: any) => c.id === selectedCompId.value) || null
})


const editorComponent = computed(() => {
  if (!selectedComp.value) return null
  return componentRegistry[selectedComp.value.type]?.editor || null
})


// ====== 嵌套坐标计算 ======
const HEADER_H = 28
const INNER_PAD = 4

/** 查找组件 */
function findComp(id: string): any {
  return dsl.value.components.find((c: any) => c.id === id)
}

/** 获取组件在画布上的绝对 left px（容器相对坐标 → 绝对坐标） */
function absCompLeft(comp: any): number {
  if (!comp.parentId) return colToPx(comp.grid.x, layout.value)
  const parent = findComp(comp.parentId)
  if (!parent) return colToPx(comp.grid.x, layout.value)
  return absCompLeft(parent) + INNER_PAD + comp.grid.x * COL_STEP.value
}

/** 获取组件在画布上的绝对 top px */
function absCompTop(comp: any): number {
  if (!comp.parentId) return rowToPx(comp.grid.y, layout.value)
  const parent = findComp(comp.parentId)
  if (!parent) return rowToPx(comp.grid.y, layout.value)
  return absCompTop(parent) + HEADER_H + INNER_PAD + comp.grid.y * ROW_STEP.value
}

function compWidth(w: number) { return widthToPx(w, layout.value) }
function compHeight(h: number) { return heightToPx(h, layout.value) }

// ====== 数据加载 ======
async function fetchData() {
  loading.value = true
  try {
    const pageResp = await getPage(pageId); page.value = pageResp.data
    const draftResp = await getPageDraft(pageId); dsl.value = draftResp.data
    if (!dsl.value.components) dsl.value.components = []
    if (!dsl.value.events) dsl.value.events = []
    if (!dsl.value.layout) dsl.value.layout = { ...DEFAULT_LAYOUT }
    compIdCounter = dsl.value.components.length
  } catch {
    ElMessage.error('获取页面数据失败'); router.push('/pages')
  } finally { loading.value = false }
}

// ====== 自动保存 ======
let saveTimer: ReturnType<typeof setTimeout> | null = null
function autoSave() {
  if (saveTimer) clearTimeout(saveTimer)
  saving.value = true
	saveTimer = setTimeout(async () => {
	    try { await savePageDraft(pageId, JSON.stringify(dsl.value)) } catch (e: any) {
	      console.warn('[PageBuilder] 自动保存失败:', e?.response?.data?.error?.message || e)
	      ElMessage.error('自动保存失败：' + (e?.response?.data?.error?.message || e?.message || '未知错误'))
	    } finally { saving.value = false }
	  }, 2000)
}

// ====== 拖拽入画布 ======
const draggedType = ref<string | null>(null)
function onDragStart(item: any, ev: DragEvent) {
  if (!ev.dataTransfer) return
  draggedType.value = item.type; ev.dataTransfer.effectAllowed = 'copy'
  ev.dataTransfer.setData('text/plain', item.type)
}
function onDragEnd() { draggedType.value = null; isDragOver.value = false }
function onCanvasDragOver(ev: DragEvent) { ev.preventDefault(); isDragOver.value = true }
function onCanvasDrop(ev: DragEvent) {
  ev.preventDefault(); isDragOver.value = false
  const compType = ev.dataTransfer?.getData('text/plain') || draggedType.value
  if (!compType) return
  const def = componentRegistry[compType]; if (!def) return
  const canvasEl = ev.currentTarget as HTMLElement
  const rect = canvasEl.getBoundingClientRect()
  const col = Math.max(0, snapToGrid(ev.clientX - rect.left, COL_STEP.value))
  const row = Math.max(0, snapToGrid(ev.clientY - rect.top, ROW_STEP.value))
  const props = { ...def.defaultProps }
  if (compType === 'table') {
    const n = dsl.value.components.filter((c: any) => c.type === 'table').length + 1
    props.title = `数据表格 ${n}`
  }
  dsl.value.components.push({ id: nextCompId(), type: compType, grid: { x: col, y: row, w: def.defaultGrid.w, h: def.defaultGrid.h }, props })
  selectedCompId.value = dsl.value.components[dsl.value.components.length - 1].id
  autoSave(); ElMessage.success('组件已添加')
}

// ====== 拖拽入容器 ======
function onContainerDrop(containerId: string, ev: DragEvent) {
  ev.preventDefault(); ev.stopPropagation()
  containerDropTarget.value = null
  const compType = ev.dataTransfer?.getData('text/plain') || draggedType.value
  if (!compType) return
  const def = componentRegistry[compType]; if (!def) return
  const parent = findComp(containerId)
  if (!parent) return
  const parentLeft = absCompLeft(parent)
  const parentTop = absCompTop(parent) + HEADER_H + INNER_PAD
  const canvasEl = document.querySelector('.canvas-scroll') as HTMLElement
  const canvasRect = canvasEl?.getBoundingClientRect()
  const scrollOffX = canvasRect ? canvasRect.left : 0
  const scrollOffY = canvasRect ? canvasRect.top : 0
  const relX = ev.clientX - scrollOffX - parentLeft
  const relY = ev.clientY - scrollOffY - parentTop
  const col = Math.max(0, snapToGrid(relX, COL_STEP.value))
  const row = Math.max(0, snapToGrid(relY, ROW_STEP.value))
  const child = {
    id: nextCompId(),
    type: compType,
    parentId: containerId,
    grid: { x: col, y: row, w: def.defaultGrid.w, h: def.defaultGrid.h },
    props: { ...def.defaultProps },
  }
  dsl.value.components.push(child)
  selectedCompId.value = child.id
  autoSave(); ElMessage.success('子组件已添加')
}

// ====== 画布内拖拽 ======
const draggingCompId = ref<string | null>(null)
const dragStart = ref({ x: 0, y: 0, gridX: 0, gridY: 0 })
// 拖拽期间直接操作 DOM transform（脱离响应式），mouseup 一次性提交吸附坐标
let dragEls: HTMLElement[] = []
let dragRafId: number | null = null
let dragLastEv: MouseEvent | null = null
let dragBounds = { minDX: 0, maxDX: 0, minDY: 0 }

/** 收集组件自身及所有后代 id（容器拖拽时子组件需跟随移动） */
function getDescendantIds(rootId: string): string[] {
  const ids: string[] = []
  const queue = [rootId]
  while (queue.length) {
    const pid = queue.pop()!
    for (const c of dsl.value.components) {
      if (c.parentId === pid) { ids.push(c.id); queue.push(c.id) }
    }
  }
  return ids
}

function applyDragFrame() {
  dragRafId = null
  if (!dragLastEv || !draggingCompId.value) return
  const comp = dsl.value.components.find((c: any) => c.id === draggingCompId.value); if (!comp) return
  const rawDX = dragLastEv.clientX - dragStart.value.x
  const rawDY = dragLastEv.clientY - dragStart.value.y
  const dx = Math.max(dragBounds.minDX, Math.min(dragBounds.maxDX, rawDX))
  const dy = Math.max(dragBounds.minDY, rawDY)
  for (const el of dragEls) el.style.transform = `translate(${dx}px, ${dy}px)`
  // 实时坐标读数（吸附后落点）
  const liveX = Math.max(0, Math.min(layout.value.columns - comp.grid.w, dragStart.value.gridX + snapToGrid(dx, COL_STEP.value)))
  const liveY = Math.max(0, dragStart.value.gridY + snapToGrid(dy, ROW_STEP.value))
  const posEl = dragEls[0]?.querySelector('.comp-pos')
  if (posEl) posEl.textContent = `${liveX},${liveY} ${comp.grid.w}×${comp.grid.h}`
}

function onCompHeaderMouseDown(compId: string, ev: MouseEvent) {
  selectComponent(compId)
  const comp = dsl.value.components.find((c: any) => c.id === compId); if (!comp) return
  draggingCompId.value = compId
  dragStart.value = { x: ev.clientX, y: ev.clientY, gridX: comp.grid.x, gridY: comp.grid.y }
  // 收集需跟随移动的 DOM 元素（自身 + 后代）
  const ids = [compId, ...getDescendantIds(compId)]
  dragEls = ids.map(id => document.querySelector(`[data-comp-id="${id}"]`)).filter(Boolean) as HTMLElement[]
  // 视觉拖拽边界（与提交时 grid 边界一致：x∈[0,columns-w]，y≥0）
  dragBounds = {
    minDX: -dragStart.value.gridX * COL_STEP.value,
    maxDX: (layout.value.columns - comp.grid.w - dragStart.value.gridX) * COL_STEP.value,
    minDY: -dragStart.value.gridY * ROW_STEP.value,
  }
  document.addEventListener('mousemove', onCompMouseMove)
  document.addEventListener('mouseup', onCompMouseUp)
  ev.preventDefault()
}
function onCompMouseMove(ev: MouseEvent) {
  if (!draggingCompId.value) return
  dragLastEv = ev
  if (dragRafId === null) dragRafId = requestAnimationFrame(applyDragFrame)
}
function onCompMouseUp() {
  if (draggingCompId.value) {
    if (dragRafId !== null) { cancelAnimationFrame(dragRafId); dragRafId = null }
    const comp = dsl.value.components.find((c: any) => c.id === draggingCompId.value)
    if (comp && dragLastEv) {
      const rawDX = dragLastEv.clientX - dragStart.value.x
      const rawDY = dragLastEv.clientY - dragStart.value.y
      const dx = Math.max(dragBounds.minDX, Math.min(dragBounds.maxDX, rawDX))
      const dy = Math.max(dragBounds.minDY, rawDY)
      comp.grid.x = Math.max(0, Math.min(layout.value.columns - comp.grid.w, dragStart.value.gridX + snapToGrid(dx, COL_STEP.value)))
      comp.grid.y = Math.max(0, dragStart.value.gridY + snapToGrid(dy, ROW_STEP.value))
    }
    for (const el of dragEls) el.style.transform = ''
    autoSave()
  }
  dragEls = []; dragLastEv = null; dragBounds = { minDX: 0, maxDX: 0, minDY: 0 }
  draggingCompId.value = null
  document.removeEventListener('mousemove', onCompMouseMove); document.removeEventListener('mouseup', onCompMouseUp)
}

// ====== 缩放 ======
const resizingCompId = ref<string | null>(null)
const resizeStart = ref({ x: 0, y: 0, w: 0, h: 0 })
function onResizeMouseDown(compId: string, ev: MouseEvent) {
  ev.stopPropagation(); ev.preventDefault()
  const comp = dsl.value.components.find((c: any) => c.id === compId); if (!comp) return
  resizingCompId.value = compId; resizeStart.value = { x: ev.clientX, y: ev.clientY, w: comp.grid.w, h: comp.grid.h }
  document.addEventListener('mousemove', onResizeMouseMove); document.addEventListener('mouseup', onResizeMouseUp)
}
function onResizeMouseMove(ev: MouseEvent) {
  if (!resizingCompId.value) return
  const comp = dsl.value.components.find((c: any) => c.id === resizingCompId.value); if (!comp) return
  comp.grid.w = Math.max(1, Math.min(layout.value.columns - comp.grid.x, resizeStart.value.w + snapToGrid(ev.clientX - resizeStart.value.x, COL_STEP.value)))
  comp.grid.h = Math.max(1, resizeStart.value.h + snapToGrid(ev.clientY - resizeStart.value.y, ROW_STEP.value))
}
function onResizeMouseUp() {
  if (resizingCompId.value) autoSave()
  resizingCompId.value = null
  document.removeEventListener('mousemove', onResizeMouseMove); document.removeEventListener('mouseup', onResizeMouseUp)
}

// ====== 操作 ======
function selectComponent(compId: string) { selectedCompId.value = compId }
function deselectComponent() { selectedCompId.value = null }
async function handleDeleteComponent(compId: string) {
  // 级联删除：先删所有子孙，再删自身
  function deleteTree(id: string) {
    const children = dsl.value.components.filter((c: any) => c.parentId === id)
    for (const child of children) deleteTree(child.id)
    dsl.value.components = dsl.value.components.filter((c: any) => c.id !== id)
  }
  deleteTree(compId)
  if (selectedCompId.value === compId) selectedCompId.value = null
  ElMessage.success('组件已删除')
  // 立即持久化，不经过 autoSave 防抖（防抖期间刷新页面会导致丢失）
  if (saveTimer) { clearTimeout(saveTimer); saveTimer = null }
	try { await savePageDraft(pageId, JSON.stringify(dsl.value)) } catch (e: any) {
	    console.warn('[PageBuilder] 保存失败:', e?.response?.data?.error?.message || e)
	    ElMessage.error('删除保存失败：' + (e?.response?.data?.error?.message || e?.message || '未知错误'))
	  }
}
function onPropsUpdated(compId: string, newProps: Record<string, any>) {
  const comp = dsl.value.components.find((c: any) => c.id === compId); if (!comp) return
  Object.assign(comp.props, newProps); autoSave()
}

// ====== 发布 ======
async function handlePublish() {
  if (dsl.value.components.length === 0) { ElMessage.warning('画布中没有组件，无法发布'); return }
  try {
    await ElMessageBox.confirm('确定要发布此页面吗？发布后将立即生效。', '发布确认', { type: 'warning', confirmButtonText: '发布', cancelButtonText: '取消' })
    await savePageDraft(pageId, JSON.stringify(dsl.value))
    await publishPage(pageId); page.value.status = 'published'; ElMessage.success('页面已发布')
  } catch {}
}

function goBack() { router.push('/pages') }

// ====== 事件管理 ======
const rightPanelTab = ref<'components' | 'props' | 'events'>('props')
const editingEventIdx = ref<number | null>(null)
const eventForm = ref({ name: '', label: '', actions: [] as { type: string; target: string; params: Record<string, any> }[] })

/** 画布组件树（按 parentId 组织，子组件紧跟父组件并带 depth 用于缩进） */
const componentTree = computed(() => {
  const roots = dsl.value.components.filter((c: any) => !c.parentId)
  const result: { comp: any; depth: number }[] = []
  function walk(comp: any, depth: number) {
    result.push({ comp, depth })
    const children = dsl.value.components.filter((c: any) => c.parentId === comp.id)
    for (const child of children) walk(child, depth + 1)
  }
  for (const root of roots) walk(root, 0)
  return result
})

function getAvailableComponentOptions() {
  return dsl.value.components.map((c: any) => ({ value: c.id, label: `${componentRegistry[c.type]?.name || c.type} (${c.id})` }))
}

function getComponentLabel(compId: string): string {
  const comp = dsl.value.components.find((c: any) => c.id === compId)
  if (!comp) return compId
  return (componentRegistry[comp.type]?.name || comp.type) + ' (' + compId + ')'
}
function getActionOptionsForTarget(_target: string) {
  return [
    { value: 'reload', label: '刷新' },
    { value: 'refresh', label: '刷新数据' },
    { value: 'toggle', label: '显示/隐藏' },
    { value: 'setProp', label: '设置属性' },
    { value: 'emit', label: '触发事件' },
    { value: 'openDialog', label: '打开弹窗' },
    { value: 'closeDialog', label: '关闭弹窗' },
    { value: 'startWorkflow', label: '启动流程' },
    { value: 'approveTask', label: '审批通过' },
    { value: 'rejectTask', label: '审批驳回' },
  ]
}


function startAddEvent() {
  editingEventIdx.value = -1
  eventForm.value = { name: '', label: '', actions: [] }
}

function startEditEvent(idx: number) {
  const evt = dsl.value.events[idx]
  editingEventIdx.value = idx
  eventForm.value = {
    name: evt.name,
    label: evt.label || '',
    actions: evt.actions?.map((a: any) => ({
      type: a.type,
      target: a.target || '',
      params: a.params ? JSON.parse(JSON.stringify(a.params)) : {},
    })) || [],
  }
}

function addAction() {
  eventForm.value.actions.push({ type: 'reload', target: '', params: {} })
}

function cancelEditEvent() {
  editingEventIdx.value = null
}

function deleteEvent(idx: number) {
  dsl.value.events.splice(idx, 1)
  autoSave()
}

function removeAction(idx: number) {
  eventForm.value.actions.splice(idx, 1)
}

function saveEvent() {
  if (!eventForm.value.name.trim()) { ElMessage.warning('事件名不能为空'); return }
  for (const a of eventForm.value.actions) {
    if (a.type === 'startWorkflow' && !a.params?.workflowId) {
      ElMessage.warning('启动流程动作未选择流程定义')
      return
    }
  }
  
  const evt = {
    name: eventForm.value.name.trim(),
    label: eventForm.value.label.trim(),
    actions: eventForm.value.actions.filter(a => a.type).map(a => ({
      type: a.type,
      ...(a.target ? { target: a.target } : {}),
      ...(Object.keys(a.params || {}).length > 0 ? { params: a.params } : {}),
    })),
  }
  if (editingEventIdx.value !== null && editingEventIdx.value >= 0) {
    dsl.value.events[editingEventIdx.value] = evt
  } else {
    dsl.value.events.push(evt)
  }
  editingEventIdx.value = null
  autoSave()
}

// ====== 流程相关 ======
const publishedWorkflows = ref<any[]>([])
async function loadPublishedWorkflows() {
  try {
    const resp = await listWorkflows()
    publishedWorkflows.value = (resp.data || []).filter((wf: any) => wf.status === 'published')
  } catch { publishedWorkflows.value = [] }
}

const collections = ref<any[]>([])
async function loadCollections() {
  try {
    const resp = await listCollections()
    collections.value = resp.data || []
  } catch { collections.value = [] }
}

const availableBusinessFields = computed(() => {
  const fieldNames = new Set<string>(['id'])
  for (const comp of dsl.value.components) {
    if (comp.props?.dataSource) {
      const col = collections.value.find((c: any) => c.api_slug === comp.props.dataSource)
      if (col?.fields) {
        for (const f of col.fields) {
          const name = f.column_name || f.name
          if (name) fieldNames.add(name)
        }
      }
    }
  }
  return Array.from(fieldNames)
})

function onActionTypeChange(action: any) {
  if (['startWorkflow', 'approveTask', 'rejectTask'].includes(action.type)) {
    action.target = ''
    if (action.type === 'startWorkflow' && !action.params.businessKeyField) {
      action.params.businessKeyField = 'id'
    }
  }
}

function isBusinessFieldChecked(action: any, field: string): boolean {
  const fields = action.params?.businessDataFields
  if (!fields || !Array.isArray(fields) || fields.length === 0) return true
  return fields.includes(field)
}

function toggleBusinessField(action: any, field: string, checked: boolean) {
  let fields = action.params.businessDataFields
  if (!Array.isArray(fields)) {
    fields = [...availableBusinessFields.value]
  }
  if (checked) {
    if (!fields.includes(field)) fields.push(field)
    if (fields.length === availableBusinessFields.value.length) {
      action.params.businessDataFields = undefined
      return
    }
    action.params.businessDataFields = fields
  } else {
    action.params.businessDataFields = fields.filter((f: string) => f !== field)
  }
}

async function handlePreview() {
  if (saveTimer) { clearTimeout(saveTimer); saveTimer = null }
  saving.value = true
  try {
    await savePageDraft(pageId, JSON.stringify(dsl.value))
  } catch (e: any) {
    saving.value = false
    ElMessage.error('保存失败，无法预览：' + (e?.response?.data?.error?.message || e?.message || '未知错误'))
    return
  }
  saving.value = false
  router.push(`/app/${page.value?.slug}/preview`)
}

const statusLabels: Record<string, string> = { draft: '草稿', published: '已发布' }

onMounted(async () => {
  await fetchData()
  await loadPublishedWorkflows()
  await loadCollections()
})
onBeforeUnmount(() => {
  // 离开前立即保存，不做防抖
  if (saveTimer) { clearTimeout(saveTimer); saveTimer = null }
  const token = localStorage.getItem('token') || sessionStorage.getItem('token')
  fetch(`/api/v1/pages/${pageId}/draft`, {
    method: 'PUT',
    headers: {
      'Content-Type': 'application/json',
      ...(token ? { Authorization: `Bearer ${token}` } : {}),
    },
    body: JSON.stringify({ draft_dsl: JSON.stringify(dsl.value) }),
    keepalive: true,
  }).catch(() => { /* fire-and-forget */ })
})
</script>

<template>
  <div class="builder-shell">
    <header class="builder-header">
      <div class="header-left">
        <el-button :icon="ArrowLeft" link @click="goBack">返回</el-button>
        <span class="header-title">{{ page?.name || '加载中...' }}</span>
        <el-tag :type="page?.status === 'published' ? 'success' : 'info'" size="small">{{ statusLabels[page?.status] || page?.status }}</el-tag>
        <span v-if="saving" class="saving-hint">保存中...</span>
      </div>
      <div class="header-right">
        <el-button :icon="View" size="small" @click="handlePreview">预览</el-button>
        <el-button size="small" type="primary" @click="handlePublish">发布</el-button>
      </div>
    </header>

    <div class="builder-body" v-loading="loading">
      <aside class="panel-left">
        <div class="panel-title">组件面板</div>
        <div class="palette">
          <div v-for="item in paletteItems" :key="item.type" class="palette-item" draggable="true" @dragstart="(ev: DragEvent) => onDragStart(item, ev)" @dragend="onDragEnd">
            <div class="palette-item-icon"><el-icon :size="22"><component :is="item.icon" /></el-icon></div>
            <div class="palette-item-info"><div class="palette-item-name">{{ item.name }}</div><div class="palette-item-desc">{{ item.description }}</div></div>
          </div>
        </div>
        <div class="panel-hint">拖拽到画布 · 拖动标题移动 · 右下角缩放</div>
      </aside>

      <main class="panel-center" @click="deselectComponent">
        <div class="canvas-header">
          <span class="canvas-title">页面画布</span>
          <span class="canvas-hint">{{ layout.columns }} 列网格 · 拖动标题移动 · 右下角缩放</span>
        </div>
        <div class="canvas-scroll">
          <div class="canvas" :class="{ 'drag-over': isDragOver }" :style="{ width: canvasPxW(layout) + 'px', minHeight: '600px', '--grid-w': (COL_STEP / GRID_SUBDIV) + 'px', '--grid-h': (ROW_STEP / GRID_SUBDIV) + 'px' }" @dragover="onCanvasDragOver" @drop="onCanvasDrop">
            <div v-if="allCanvasComponents.length === 0" class="canvas-empty">
              <el-icon :size="48" style="color:#d9d9d9"><component is="Plus" /></el-icon>
              <p>从左侧面板拖拽组件到这里</p>
            </div>
            <div v-for="comp in allCanvasComponents" :key="comp.id" :data-comp-id="comp.id" class="canvas-item" :class="{ selected: selectedCompId === comp.id, ['comp-type-' + comp.type]: true, 'is-container': isContainerType(comp.type), 'drop-target': containerDropTarget === comp.id, 'is-child': !!comp.parentId }"
              :style="{ left: absCompLeft(comp) + 'px', top: absCompTop(comp) + 'px', width: compWidth((comp.grid.w || 1)) + 'px', height: compHeight((comp.grid.h || 1)) + 'px', zIndex: selectedCompId === comp.id ? 10 : (comp.parentId ? 2 : 1) }"
              @click.stop="selectComponent(comp.id)"
              @dragover.prevent="isContainerType(comp.type) && (containerDropTarget = comp.id)"
              @dragleave="containerDropTarget = null"
              @drop="onContainerDrop(comp.id, $event)">
              <div class="canvas-item-body">
                <ComponentRenderer :component-type="comp.type" :config="comp.props" preview />
              </div>
              <div class="canvas-item-overlay" :class="{ visible: selectedCompId === comp.id || isHovering(comp.id) }"
                @mouseenter="hoverCompId = comp.id" @mouseleave="hoverCompId = null">
                <div class="canvas-item-header" @mousedown="(ev: MouseEvent) => onCompHeaderMouseDown(comp.id, ev)">
                  <span class="drag-handle">⠿</span>
                  <span class="comp-parent" v-if="comp.parentId">{{ getComponentLabel(comp.parentId) }}</span>
                  <span class="comp-pos">{{ comp.grid.x }},{{ comp.grid.y }} {{ comp.grid.w }}×{{ comp.grid.h }}</span>
                </div>
                <el-button class="comp-delete-btn" size="small" type="danger" circle :icon="Delete" @click.stop="handleDeleteComponent(comp.id)" />
              </div>
              <div class="resize-handle" @mousedown="(ev: MouseEvent) => onResizeMouseDown(comp.id, ev)">
                <svg width="12" height="12"><path d="M11 1v10H1" stroke="#bfbfbf" stroke-width="1.5" fill="none"/></svg>
              </div>
            </div>
          </div>
        </div>
        </main>
      <aside class="panel-right">
        <div class="panel-tabs">
          <div class="panel-tab" :class="{ active: rightPanelTab === 'components' }" @click="rightPanelTab = 'components'">组件</div>
          <div class="panel-tab" :class="{ active: rightPanelTab === 'props' }" @click="rightPanelTab = 'props'">属性</div>
          <div class="panel-tab" :class="{ active: rightPanelTab === 'events' }" @click="rightPanelTab = 'events'">事件</div>
        </div>

        <!-- 属性编辑 -->
        <template v-if="rightPanelTab === 'props'">
          <template v-if="selectedComp">
            <div class="panel-title">属性编辑 — {{ componentRegistry[selectedComp.type]?.name || selectedComp.type }}</div>
            <div class="editor-section">
              <div class="editor-label">列偏移 X (0–{{ layout.columns - (selectedComp.grid?.w || 1) }})</div>
              <el-input-number :model-value="selectedComp.grid.x" :min="0" :max="layout.columns - (selectedComp.grid?.w || 1)" size="small" controls-position="right" style="width:100%" @change="(v: number | undefined) => { selectedComp.grid.x = v ?? 0; autoSave() }" />
            </div>
            <div class="editor-section">
              <div class="editor-label">行偏移 Y</div>
              <el-input-number :model-value="selectedComp.grid.y" :min="0" size="small" controls-position="right" style="width:100%" @change="(v: number | undefined) => { selectedComp.grid.y = v ?? 0; autoSave() }" />
            </div>
            <div class="editor-section">
              <div class="editor-label">宽度 W (1–{{ layout.columns - (selectedComp.grid?.x || 0) }})</div>
              <el-input-number :model-value="selectedComp.grid.w" :min="1" :max="layout.columns - (selectedComp.grid?.x || 0)" size="small" controls-position="right" style="width:100%" @change="(v: number | undefined) => { selectedComp.grid.w = v ?? 1; autoSave() }" />
            </div>
            <div class="editor-section">
              <div class="editor-label">高度 H (行)</div>
              <el-input-number :model-value="selectedComp.grid.h" :min="1" size="small" controls-position="right" style="width:100%" @change="(v: number | undefined) => { selectedComp.grid.h = v ?? 1; autoSave() }" />
            </div>
            <div class="editor-divider" />
            <component :is="editorComponent" v-if="editorComponent" :config="selectedComp.props" :events="dsl.events" @update:config="(cfg: any) => onPropsUpdated(selectedComp.id, cfg)" />
            <div v-else class="no-editor">此组件类型无编辑器</div>
          </template>
          <div v-else class="no-selection">
            <el-icon :size="28" style="color:#d9d9d9"><component is="Grid" /></el-icon>
            <p>点击画布中的组件<br/>来编辑其属性</p>
          </div>
        </template>

        <!-- 事件管理 -->
        <template v-if="rightPanelTab === 'events'">
          <div class="panel-title">事件管理</div>
          <el-button size="small" type="primary" style="width:100%;margin-bottom:12px" @click="startAddEvent">+ 新增事件</el-button>

          <!-- 事件列表 -->
          <div v-if="dsl.events?.length > 0 && editingEventIdx === null" class="event-list">
            <div v-for="(evt, idx) in dsl.events" :key="idx" class="event-card">
              <div class="event-card-header">
                <div class="event-card-name">{{ evt.label || evt.name }}</div>
                <div class="event-card-actions">
                  <el-button size="small" link type="primary" @click="startEditEvent(Number(idx))">编辑</el-button>
                  <el-button size="small" link type="danger" @click="deleteEvent(Number(idx))">删除</el-button>
                </div>
              </div>
              <div class="event-card-meta">事件名: <code>{{ evt.name }}</code></div>
              <div class="event-card-actions-list">
                <div v-for="(a, ai) in evt.actions" :key="ai" class="event-action-tag">
                  <el-tag size="small" :type="a.type === 'reload' || a.type === 'refresh' ? 'success' : a.type === 'emit' ? 'warning' : a.type === 'openDialog' || a.type === 'closeDialog' ? 'primary' : ''">{{ a.type }}</el-tag>
                  <span v-if="a.target" class="action-target">→ {{ getComponentLabel(a.target) }}</span>
                </div>
              </div>
            </div>
          </div>

          <!-- 事件编辑表单 -->
          <div v-if="editingEventIdx !== null" class="event-editor">
            <div class="event-editor-title">{{ editingEventIdx >= 0 && dsl.events[editingEventIdx] ? '编辑事件' : '新建事件' }}</div>
            <div class="editor-section">
              <div class="editor-label">事件名 *</div>
              <el-input v-model="eventForm.name" placeholder="英文标识，如 reload_table" maxlength="64" />
            </div>
            <div class="editor-section">
              <div class="editor-label">标签</div>
              <el-input v-model="eventForm.label" placeholder="人类可读名称" maxlength="32" />
            </div>
            <div class="editor-divider">动作列表</div>
            <div v-for="(action, ai) in eventForm.actions" :key="ai" class="action-row">
              <div class="editor-section" style="flex:1">
                <div class="editor-label">动作 {{ ai + 1 }}</div>
                <el-select v-model="action.type" style="width:100%" size="small" @change="onActionTypeChange(action)">
                  <el-option v-for="opt in getActionOptionsForTarget(action.target)" :key="opt.value" :label="opt.label" :value="opt.value" />
                </el-select>
              </div>
              <div class="editor-section" style="flex:1" v-if="!['startWorkflow', 'approveTask', 'rejectTask'].includes(action.type)">
                <div class="editor-label">目标组件</div>
                <el-select v-model="action.target" style="width:100%" size="small" clearable placeholder="选择组件">
                  <el-option v-for="opt in getAvailableComponentOptions()" :key="opt.value" :label="opt.label" :value="opt.value" />
                </el-select>
              <el-button size="small" type="danger" circle :icon="Delete" class="delete-btn" @click="removeAction(ai)" />
            </div>
            <!-- 流程动作参数 -->
            <div v-if="action.type === 'startWorkflow'" class="action-params">
              <div class="editor-section">
                <div class="editor-label">流程定义</div>
                <el-select v-model="action.params.workflowId" size="small" style="width:100%" placeholder="选择已发布的流程">
                  <el-option v-for="wf in publishedWorkflows" :key="wf.id" :label="wf.name" :value="wf.id" />
                </el-select>
              </div>
              <div class="editor-section">
                <div class="editor-label">业务键字段（可选）</div>
                <el-input v-model="action.params.businessKeyField" size="small" placeholder="默认 id" />
                <div class="editor-hint">填入 payload 中的字段名，其值将作为流程实例的「记录 ID」显示。表单提交场景默认填 id。</div>
              </div>
              <div class="editor-section">
                <div class="editor-label">业务数据字段</div>
                <div v-if="availableBusinessFields.length > 0" class="field-checkboxes">
                  <el-checkbox v-for="f in availableBusinessFields" :key="f"
                    :model-value="isBusinessFieldChecked(action, f)"
                    size="small"
                    @change="(val: boolean) => toggleBusinessField(action, f, val)">
                    {{ f }}
                  </el-checkbox>
                </div>
                <div v-else class="editor-hint">请先在页面中添加绑定数据集合的表单组件</div>
              </div>
            </div>
            <div v-if="action.type === 'approveTask' || action.type === 'rejectTask'" class="action-params">
              <div class="editor-section">
                <div class="editor-label">任务 ID 字段</div>
                <el-input v-model="action.params.taskIdField" size="small" placeholder="默认 taskId" />
              </div>
              <div class="editor-section">
                <div class="editor-label">意见字段</div>
                <el-input v-model="action.params.commentField" size="small" placeholder="默认 comment" />
              </div>
            </div>
          </div>
          <el-button size="small" style="width:100%;margin-top:8px" @click="addAction">+ 添加动作</el-button>
          <div class="event-editor-footer">
            <el-button size="small" @click="cancelEditEvent">取消</el-button>
            <el-button size="small" type="primary" @click="saveEvent">保存事件</el-button>
          </div>
        </div>

        <div v-if="dsl.events?.length === 0 && editingEventIdx === null" class="no-selection">
          <p>暂无事件，点击上方按钮新增</p>
        </div>
      </template>

      <!-- 组件管理 -->
        <template v-if="rightPanelTab === 'components'">
          <div class="panel-title">组件管理</div>
          <div v-if="componentTree.length === 0" class="no-selection">
            <p>画布中暂无组件</p>
          </div>
          <div v-else class="comp-list">
            <div v-for="item in componentTree" :key="item.comp.id"
              class="comp-list-item"
              :class="{ selected: selectedCompId === item.comp.id }"
              :style="{ paddingLeft: (12 + item.depth * 18) + 'px' }"
              @click="selectComponent(item.comp.id)">
              <el-icon v-if="componentRegistry[item.comp.type]?.icon" :size="14" class="comp-list-elicon"><component :is="componentRegistry[item.comp.type].icon" /></el-icon>
              <span class="comp-list-name">{{ componentRegistry[item.comp.type]?.name || item.comp.type }}</span>
              <span class="comp-list-pos">{{ item.comp.grid.x }},{{ item.comp.grid.y }} {{ item.comp.grid.w }}×{{ item.comp.grid.h }}</span>
              <el-button class="comp-list-delete" size="small" link type="danger" :icon="Delete" @click.stop="handleDeleteComponent(item.comp.id)" />
            </div>
          </div>
        </template>

      </aside>
    </div>
  </div>
</template>

<style scoped>
.builder-shell { display: flex; flex-direction: column; height: 100%; overflow: hidden; }
.builder-header { display: flex; align-items: center; justify-content: space-between; height: 48px; padding: 0 16px; background: rgba(255, 255, 255, 0.75); backdrop-filter: blur(20px); -webkit-backdrop-filter: blur(20px); border-bottom: 1px solid #E2E8F0; flex-shrink: 0; }
.header-left { display: flex; align-items: center; gap: 12px; }
.header-title { font-size: 15px; font-weight: 600; color: #0F172A; }
.saving-hint { font-size: 11px; color: #94A3B8; }
.header-right { display: flex; gap: 8px; }
.builder-body { flex: 1; display: flex; overflow: hidden; }

.panel-left { width: 240px; flex-shrink: 0; background: rgba(255, 255, 255, 0.70); backdrop-filter: blur(16px); -webkit-backdrop-filter: blur(16px); border-right: 1px solid #E2E8F0; display: flex; flex-direction: column; overflow: hidden; }
.panel-title { padding: 14px 16px 10px; font-size: 14px; font-weight: 600; color: #0F172A; }
.palette { flex: 1; overflow-y: auto; padding: 0 8px; }
.palette-item { display: flex; align-items: flex-start; gap: 10px; padding: 10px; margin-bottom: 6px; background: #FFFFFF; border: 1px solid #E2E8F0; border-radius: var(--glass-radius-sm); cursor: grab; transition: all 0.15s; user-select: none; }
.palette-item:hover { border-color: var(--baas-primary); box-shadow: 0 2px 8px rgba(99,102,241,0.15); }
.palette-item:active { cursor: grabbing; }
.palette-item-icon { width: 36px; height: 36px; display: flex; align-items: center; justify-content: center; background: var(--baas-primary-bg); color: var(--baas-primary); border-radius: var(--baas-border-radius); flex-shrink: 0; }
.palette-item-info { flex: 1; min-width: 0; }
.palette-item-name { font-size: 13px; font-weight: 500; color: #0F172A; }
.palette-item-desc { font-size: 11px; color: #94A3B8; margin-top: 2px; line-height: 1.4; }
.panel-hint { padding: 10px 16px; font-size: 11px; color: #94A3B8; text-align: center; border-top: 1px solid var(--baas-border-light); }

.panel-center { flex: 1; display: flex; flex-direction: column; background: #F1F5F9; overflow: hidden; }
.canvas-header { display: flex; align-items: center; justify-content: space-between; padding: 14px 20px 10px; flex-shrink: 0; }
.canvas-title { font-size: 14px; font-weight: 600; color: #0F172A; }
.canvas-hint { font-size: 12px; color: #94A3B8; }
.canvas-scroll { flex: 1; overflow: auto; padding: 20px; display: flex; justify-content: center; }
.canvas { position: relative; background: #fff; box-shadow: 0 2px 12px rgba(0,0,0,0.08); border-radius: 8px; flex-shrink: 0; background-image: linear-gradient(rgba(0,0,0,0.03) 1px, transparent 1px), linear-gradient(90deg, rgba(0,0,0,0.03) 1px, transparent 1px); background-size: var(--grid-w, 23px) var(--grid-h, 13px); }
.canvas.drag-over { outline: 2px dashed var(--baas-primary); outline-offset: -4px; }
.canvas-empty { position: absolute; inset: 0; display: flex; flex-direction: column; align-items: center; justify-content: center; color: #94A3B8; font-size: 14px; pointer-events: none; }
.canvas-empty p { margin-top: 12px; }

.canvas-item { position: absolute; background: #FFFFFF; border: 2px solid #E2E8F0; border-radius: var(--glass-radius-lg); overflow: hidden; }
.canvas-item:hover { border-color: #A5B4FC; }
.canvas-item.selected { border-color: #6366F1; box-shadow: 0 0 0 3px rgba(99, 102, 241, 0.15); }
.canvas-item-body { width: 100%; height: 100%; pointer-events: none; opacity: 0.65; overflow: hidden; }

/* 悬浮编辑工具栏（绝对定位，不占用内容区高度） */
.canvas-item-overlay { position: absolute; top: -1px; left: -1px; right: -1px; display: flex; align-items: center; justify-content: space-between; height: 28px; padding: 0 4px 0 8px; background: #FFFFFF; border-bottom: 1px solid #F1F5F9; border-radius: 11px 11px 0 0; opacity: 0; transition: opacity 0.15s; pointer-events: none; z-index: 5; }
.canvas-item-overlay.visible { opacity: 1; pointer-events: auto; }
.canvas-item-overlay .canvas-item-header { display: flex; align-items: center; gap: 6px; cursor: grab; user-select: none; flex: 1; min-width: 0; }
.canvas-item-overlay .canvas-item-header:active { cursor: grabbing; }
.comp-delete-btn { flex-shrink: 0; width: 22px; height: 22px; }
.drag-handle { color: #94A3B8; font-size: 13px; line-height: 1; }
.comp-type { font-size: 11px; font-weight: 500; color: #64748B; white-space: nowrap; }
.comp-pos { font-size: 10px; color: #CBD5E1; font-family: var(--baas-code-font); }
.comp-parent { font-size: 9px; color: #6366F1; background: #EEF2FF; padding: 0 6px; border-radius: 4px; white-space: nowrap; }

.resize-handle { position: absolute; bottom: 0; right: 0; width: 16px; height: 16px; cursor: nwse-resize; display: flex; align-items: flex-end; justify-content: flex-end; padding: 2px; opacity: 0; transition: opacity 0.15s; z-index: 6; }
.canvas-item:hover .resize-handle, .canvas-item.selected .resize-handle { opacity: 1; }

.panel-right { width: 320px; flex-shrink: 0; background: rgba(255, 255, 255, 0.70); backdrop-filter: blur(16px); -webkit-backdrop-filter: blur(16px); border-left: 1px solid #E2E8F0; overflow-y: auto; padding: 0 16px 24px; }
.editor-section { margin-bottom: 14px; }
.editor-label { font-size: 12px; font-weight: 500; color: #64748B; margin-bottom: 6px; }
.editor-divider { height: 1px; background: var(--baas-border-color); margin: 16px 0; }
.no-selection, .no-editor { display: flex; flex-direction: column; align-items: center; justify-content: center; height: 200px; color: #94A3B8; text-align: center; font-size: 13px; gap: 10px; }
.canvas-item.comp-type-button { background: transparent; border-color: transparent; }

/* 子组件（属于容器）的视觉区分 */
.canvas-item.is-child { border-color: #A5B4FC; border-style: dotted; background: #FAFBFF; }
.canvas-item.is-child.selected { border-color: #6366F1; }
.canvas-item.comp-type-button:hover { border-color: #A5B4FC; }
.canvas-item.comp-type-button.selected { border-color: var(--baas-primary); }

/* 事件管理面板 */
.panel-tabs { display: flex; border-bottom: 1px solid var(--baas-border-color); margin: 0 -16px 12px; padding: 0 16px; }
.panel-tab { flex: 1; text-align: center; padding: 10px 0; font-size: 13px; font-weight: 500; color: #94A3B8; cursor: pointer; border-bottom: 2px solid transparent; transition: all 0.15s; }
.panel-tab:hover { color: #64748B; }
.panel-tab.active { color: var(--baas-primary); border-bottom-color: var(--baas-primary); }

.event-list { display: flex; flex-direction: column; gap: 8px; }
.event-card { background: #FFFFFF; border: 1px solid #E2E8F0; border-radius: var(--glass-radius-sm); padding: 10px 12px; }
.event-card-header { display: flex; align-items: center; justify-content: space-between; }
.event-card-name { font-size: 13px; font-weight: 600; color: #0F172A; }
.event-card-actions { display: flex; gap: 2px; }
.event-card-meta { font-size: 11px; color: #94A3B8; margin-top: 4px; }
.event-card-meta code { font-size: 11px; background: var(--baas-code-bg); padding: 1px 5px; border-radius: 4px; color: var(--baas-code-color); }
.event-card-actions-list { display: flex; flex-wrap: wrap; gap: 4px; margin-top: 6px; }
.event-action-tag { display: flex; align-items: center; gap: 4px; font-size: 11px; }
.action-target { color: #94A3B8; font-size: 11px; }
.editor-hint { font-size: 11px; color: #94A3B8; margin-top: 4px; }
.field-checkboxes { display: flex; flex-wrap: wrap; gap: 6px; max-height: 180px; overflow-y: auto; padding: 8px; background: var(--baas-card-bg); border: 1px solid var(--baas-border-color); border-radius: var(--baas-border-radius); }

.event-editor { background: #FFFFFF; border: 1px solid #E2E8F0; border-radius: var(--glass-radius-sm); padding: 12px; }
.event-editor-title { font-size: 13px; font-weight: 600; color: #0F172A; margin-bottom: 12px; }
.action-row { display: flex; flex-direction: column; gap: 8px; padding: 10px; background: rgba(0,0,0,0.02); border-radius: 8px; border: 1px solid #F1F5F9; margin-bottom: 8px; position: relative; }
.action-row .editor-section { width: 100%; margin-bottom: 0; }
.action-row .delete-btn { position: absolute; top: 8px; right: 8px; margin-top: 0 !important; }
.action-params { margin-top: 8px; }
.action-params .editor-section { margin-bottom: 10px; }

/* 容器组件样式 */
.canvas-item.is-container { border-style: dashed; }
.canvas-item.is-container.drop-target { border-color: var(--baas-primary); box-shadow: 0 0 0 3px rgba(99,102,241,0.15); background: rgba(99,102,241,0.04); }
.container-children-overlay { position: absolute; bottom: 4px; left: 4px; right: 4px; display: flex; flex-wrap: wrap; gap: 4px; z-index: 7; pointer-events: auto; }
.container-child-chip { display: flex; align-items: center; gap: 4px; padding: 2px 8px; background: rgba(255,255,255,0.92); border: 1px solid var(--baas-border-color); border-radius: 6px; font-size: 11px; cursor: grab; transition: border-color 0.15s, transform 0.15s; }
.container-child-chip:hover { border-color: var(--baas-primary); }
.container-child-chip.selected { border-color: var(--baas-primary); box-shadow: 0 0 0 2px rgba(99,102,241,0.20); }
.container-child-chip.drag-over { border-color: var(--baas-primary); transform: translateX(6px); box-shadow: 0 2px 6px rgba(99,102,241,0.15); }
.child-type { color: #475569; font-weight: 500; white-space: nowrap; }
.child-delete-btn { width: 16px; height: 16px; }
/* 组件管理列表 */
.comp-list { display: flex; flex-direction: column; gap: 4px; }
.comp-list-item { display: flex; align-items: center; gap: 6px; padding: 8px 8px; background: var(--baas-card-bg); border: 1px solid var(--baas-border-color); border-radius: var(--baas-border-radius); cursor: pointer; transition: border-color 0.15s, background 0.15s; }
.comp-list-item:hover { border-color: #A5B4FC; }
.comp-list-item.selected { border-color: var(--baas-primary); background: rgba(99,102,241,0.06); }
.comp-list-elicon { color: #94A3B8; flex-shrink: 0; }
.comp-list-name { font-size: 12px; font-weight: 500; color: #0F172A; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; flex: 1; min-width: 0; }
.comp-list-pos { font-size: 10px; color: #94A3B8; font-family: var(--baas-code-font); flex-shrink: 0; }
.comp-list-delete { flex-shrink: 0; }
</style>
