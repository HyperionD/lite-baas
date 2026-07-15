<script setup lang="ts">
import { ref, onMounted, nextTick } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { getWorkflow, getWorkflowDefinition, saveWorkflowDefinition, publishWorkflow, listUsers } from '../api'
import LogicFlow, { CircleNode, CircleNodeModel, RectNode, RectNodeModel, DiamondNode, DiamondNodeModel } from '@logicflow/core'
import '@logicflow/core/dist/index.css'
import { MiniMap, Control } from '@logicflow/extension'
import '@logicflow/extension/lib/style/index.css'

const route = useRoute()
const router = useRouter()
const workflowId = Number(route.params.id)

const workflowName = ref('')
const saving = ref(false)
const canvasRef = ref<HTMLDivElement | null>(null)
let lf: LogicFlow | null = null

const nodeTypes = [
  { type: 'wf-start', label: '开始', icon: '◉', color: '#67c23a' },
  { type: 'wf-approval', label: '审批', icon: '▭', color: '#409eff' },
  { type: 'wf-condition', label: '条件', icon: '◇', color: '#e6a23c' },
  { type: 'wf-notify', label: '通知', icon: '▭', color: '#a855f7' },
  { type: 'wf-end', label: '结束', icon: '◉', color: '#f56c6c' },
]

// 属性面板
const selectedNode = ref<any>(null)
const selectedEdge = ref<any>(null)
const users = ref<any[]>([])

// 条件编辑
const condField = ref('')
const condOperator = ref('eq')
const condValue = ref('')

async function init() {
  try {
    const wfResp = await getWorkflow(workflowId)
    workflowName.value = wfResp.data?.name || ''

    const defResp = await getWorkflowDefinition(workflowId)
    const definition = defResp.data || '{}'

    await nextTick()
    if (!canvasRef.value) return

    lf = new LogicFlow({
      container: canvasRef.value,
      grid: { size: 10, type: 'dot', visible: true },
      plugins: [MiniMap, Control],
    })

    // 注册自定义节点
    // wf-start
    lf.register({
      type: 'wf-start',
      view: CircleNode,
      model: class extends CircleNodeModel {
        initNodeData(data: any) { super.initNodeData(data); this.r = 30 }
        getNodeStyle() { const s = super.getNodeStyle(); s.fill = '#67c23a'; s.stroke = '#67c23a'; return s }
      },
    })
    // wf-approval
    lf.register({
      type: 'wf-approval',
      view: RectNode,
      model: class extends RectNodeModel {
        initNodeData(data: any) { super.initNodeData(data); (this as any).width = 140; (this as any).height = 60; (this as any).radius = 8 }
        getNodeStyle() { const s = super.getNodeStyle(); s.fill = '#409eff'; s.stroke = '#409eff'; return s }
      },
    })
    // wf-condition
    lf.register({
      type: 'wf-condition',
      view: DiamondNode,
      model: class extends DiamondNodeModel {
        initNodeData(data: any) { super.initNodeData(data); (this as any).width = 140; (this as any).height = 80 }
        getNodeStyle() { const s = super.getNodeStyle(); s.fill = '#e6a23c'; s.stroke = '#e6a23c'; return s }
      },
    })
    // wf-notify
    lf.register({
      type: 'wf-notify',
      view: RectNode,
      model: class extends RectNodeModel {
        initNodeData(data: any) { super.initNodeData(data); (this as any).width = 140; (this as any).height = 60; (this as any).radius = 8 }
        getNodeStyle() { const s = super.getNodeStyle(); s.fill = '#a855f7'; s.stroke = '#a855f7'; return s }
      },
    })
    // wf-end
    lf.register({
      type: 'wf-end',
      view: CircleNode,
      model: class extends CircleNodeModel {
        initNodeData(data: any) { super.initNodeData(data); this.r = 30 }
        getNodeStyle() { const s = super.getNodeStyle(); s.fill = '#f56c6c'; s.stroke = '#f56c6c'; return s }
      },
    })

    // 加载已有定义
    const graphData: any = JSON.parse(definition)
    lf.render(graphData.nodes?.length ? graphData : { nodes: [], edges: [] })

    // 节点点击事件
    lf.on('node:click', ({ data }: any) => {
      selectedNode.value = data
      selectedEdge.value = null
    })
    // 边点击事件
    lf.on('edge:click', ({ data }: any) => {
      selectedEdge.value = data
      selectedNode.value = null
      // 加载条件
      if (data.properties?.condition) {
        condField.value = data.properties.condition.field || ''
        condOperator.value = data.properties.condition.operator || 'eq'
        condValue.value = data.properties.condition.value ?? ''
      } else {
        condField.value = ''
        condOperator.value = 'eq'
        condValue.value = ''
      }
    })
    // 点击空白取消选中
    lf.on('blank:click', () => {
      selectedNode.value = null
      selectedEdge.value = null
    })
  } catch (e: any) {
    ElMessage.error('加载流程设计器失败: ' + (e?.response?.data?.error?.message || e.message))
  }
}

function onDragStart(type: string, ev: DragEvent) {
  ev.dataTransfer?.setData('nodeType', type)
}

function onCanvasDrop(ev: DragEvent) {
  ev.preventDefault()
  const type = ev.dataTransfer?.getData('nodeType')
  if (!type || !lf) return
  const { canvasOverlayPosition } = lf.getPointByClient(ev.clientX, ev.clientY)
  lf.addNode({
    type,
    x: canvasOverlayPosition.x,
    y: canvasOverlayPosition.y,
    text: nodeTypes.find(n => n.type === type)?.label || type,
  })
}

function onCanvasDragOver(ev: DragEvent) {
  ev.preventDefault()
}

async function handleSave() {
  if (!lf) return
  saving.value = true
  try {
    const graphData = lf.getGraphData()
    await saveWorkflowDefinition(workflowId, JSON.stringify(graphData))
    ElMessage.success('保存成功')
  } catch { ElMessage.error('保存失败') }
  finally { saving.value = false }
}

async function handlePublish() {
  if (!lf) return
  // 前端校验
    const graphData = lf.getGraphData() as { nodes?: any[]; edges?: any[] }
  const nodes = graphData.nodes || []
  const edges = graphData.edges || []
  const startNodes = nodes.filter((n: any) => n.type === 'wf-start')
  const endNodes = nodes.filter((n: any) => n.type === 'wf-end')
  if (startNodes.length !== 1) { ElMessage.warning('必须有且仅有一个开始节点'); return }
  if (endNodes.length < 1) { ElMessage.warning('至少需要一个结束节点'); return }
  for (const n of nodes) {
    if (n.type !== 'wf-end') {
      const hasOut = edges.some((e: any) => e.sourceNodeId === n.id)
      if (!hasOut) { ElMessage.warning(`节点 "${n.text?.value || n.id}" 缺少出边`); return }
    }
  }

  saving.value = true
  try {
    await saveWorkflowDefinition(workflowId, JSON.stringify(graphData))
    await publishWorkflow(workflowId)
    ElMessage.success('发布成功')
  } catch (e: any) { ElMessage.error(e?.response?.data?.error?.message || '发布失败') }
  finally { saving.value = false }
}

function handleNodeNameChange() {
  if (!lf || !selectedNode.value) return
  lf.updateText(selectedNode.value.id, selectedNode.value.text?.value || '')
}
function handleNodePropertyChange() {
  if (!lf || !selectedNode.value) return
  lf.setProperties(selectedNode.value.id, { ...selectedNode.value.properties })
}

// 条件保存
function saveEdgeCondition() {
  if (!lf || !selectedEdge.value) return
  const props = { ...selectedEdge.value.properties }
  if (condField.value) {
    props.condition = { field: condField.value, operator: condOperator.value, value: condValue.value }
  } else {
    delete props.condition
  }
  lf.setProperties(selectedEdge.value.id, props)
  ElMessage.success('条件已保存')
}

onMounted(async () => {
  try {
    const userResp = await listUsers()
    users.value = (userResp.data || []).map((u: any) => ({ value: u.id, label: u.display_name || u.username }))
  } catch { users.value = [] }
  init()
})
</script>

<template>
  <div class="designer-shell">
    <!-- 顶栏 -->
    <header class="designer-header">
      <div class="header-left">
        <el-button size="small" @click="router.push('/workflows')">← 返回</el-button>
        <span class="header-title">{{ workflowName }}</span>
      </div>
      <div class="header-right">
        <el-button size="small" :loading="saving" @click="handleSave">保存草稿</el-button>
        <el-button size="small" type="success" :loading="saving" @click="handlePublish">发布</el-button>
      </div>
    </header>

    <div class="designer-body">
      <!-- 左栏：节点面板 -->
      <aside class="panel-left">
        <div class="panel-title">节点</div>
        <div
          v-for="nt in nodeTypes"
          :key="nt.type"
          class="node-palette-item"
          draggable="true"
          @dragstart="onDragStart(nt.type, $event)"
        >
          <span class="node-icon" :style="{ color: nt.color }">{{ nt.icon }}</span>
          <span>{{ nt.label }}</span>
        </div>
      </aside>

      <!-- 中栏：画布 -->
      <main class="panel-center" @dragover="onCanvasDragOver" @drop="onCanvasDrop">
        <div ref="canvasRef" class="lf-canvas" />
      </main>

      <!-- 右栏：属性面板 -->
      <aside class="panel-right">
        <div class="panel-title">属性</div>

        <!-- 节点属性 -->
        <template v-if="selectedNode">
          <div class="editor-section">
            <div class="editor-label">节点名称</div>
            <el-input v-model="selectedNode.text.value" size="small" @input="handleNodeNameChange" />
          </div>

          <template v-if="selectedNode.type === 'wf-approval'">
            <div class="editor-section">
              <div class="editor-label">审批人</div>
              <el-select
                v-model="selectedNode.properties.assignee_ids"
                multiple
                size="small"
                style="width:100%"
                @change="handleNodePropertyChange"
                placeholder="选择审批人"
              >
                <el-option v-for="u in users" :key="u.value" :label="u.label" :value="u.value" />
              </el-select>
            </div>
            <div class="editor-section">
              <div class="editor-label">审批策略</div>
              <el-radio-group v-model="selectedNode.properties.approval_policy" size="small" @change="handleNodePropertyChange">
                <el-radio-button value="any">任一审批</el-radio-button>
                <el-radio-button value="all">会签</el-radio-button>
              </el-radio-group>
            </div>
          </template>

          <template v-if="selectedNode.type === 'wf-notify'">
            <div class="editor-section">
              <div class="editor-label">通知消息</div>
              <el-input v-model="selectedNode.properties.message" type="textarea" :rows="3" size="small" @change="handleNodePropertyChange" />
            </div>
          </template>
        </template>

        <!-- 边属性（条件编辑） -->
        <template v-if="selectedEdge">
          <div class="editor-section">
            <div class="editor-label">条件字段</div>
            <el-input v-model="condField" size="small" placeholder="business_data 中的字段名" />
          </div>
          <div class="editor-section">
            <div class="editor-label">运算符</div>
            <el-select v-model="condOperator" size="small" style="width:100%">
              <el-option label="等于 (eq)" value="eq" />
              <el-option label="不等于 (neq)" value="neq" />
              <el-option label="大于 (gt)" value="gt" />
              <el-option label="大于等于 (gte)" value="gte" />
              <el-option label="小于 (lt)" value="lt" />
              <el-option label="小于等于 (lte)" value="lte" />
              <el-option label="包含 (contains)" value="contains" />
            </el-select>
          </div>
          <div class="editor-section">
            <div class="editor-label">值</div>
            <el-input v-model="condValue" size="small" placeholder="比较值" />
          </div>
          <el-button size="small" type="primary" style="width:100%;margin-top:8px" @click="saveEdgeCondition">保存条件</el-button>
        </template>

        <div v-if="!selectedNode && !selectedEdge" class="no-selection">
          <p>点击节点或边编辑属性</p>
        </div>
      </aside>
    </div>
  </div>
</template>

<style scoped>
.designer-shell { display: flex; flex-direction: column; height: calc(100vh - 48px); }
.designer-header { display: flex; justify-content: space-between; align-items: center; padding: 8px 16px; background: #fff; border-bottom: 1px solid #e8e8e8; }
.header-left, .header-right { display: flex; align-items: center; gap: 12px; }
.header-title { font-size: 16px; font-weight: 600; }
.designer-body { display: flex; flex: 1; overflow: hidden; }
.panel-left { width: 160px; background: #fafafa; border-right: 1px solid #e8e8e8; padding: 12px; overflow-y: auto; }
.panel-center { flex: 1; position: relative; background: #f5f7fa; }
.panel-right { width: 280px; background: #fafafa; border-left: 1px solid #e8e8e8; padding: 12px; overflow-y: auto; }
.panel-title { font-size: 14px; font-weight: 600; margin-bottom: 12px; color: #333; }
.node-palette-item { display: flex; align-items: center; gap: 8px; padding: 8px 12px; margin-bottom: 4px; background: #fff; border: 1px solid #e8e8e8; border-radius: 6px; cursor: grab; font-size: 13px; }
.node-palette-item:hover { border-color: var(--baas-primary, #409eff); }
.node-icon { font-size: 18px; }
.lf-canvas { width: 100%; height: 100%; }
.editor-section { margin-bottom: 12px; }
.editor-label { font-size: 12px; color: #666; margin-bottom: 4px; }
.no-selection { text-align: center; padding: 40px 0; color: #999; font-size: 13px; }
</style>
