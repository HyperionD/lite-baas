<script setup lang="ts">
import { ref, computed, onMounted, nextTick } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import LogicFlow, { CircleNode, CircleNodeModel, RectNode, RectNodeModel, DiamondNode, DiamondNodeModel } from '@logicflow/core'
import '@logicflow/core/dist/index.css'
import { getWorkflowInstance, getWorkflow } from '../api'

const route = useRoute()
const router = useRouter()
const instance = ref<any>(null)
const loading = ref(true)
const canvasRef = ref<HTMLDivElement | null>(null)
const parsedBusinessData = computed<Record<string, any> | null>(() => {
  if (!instance.value?.business_data) return null
  try {
    return JSON.parse(instance.value.business_data)
  } catch {
    return null
  }
})

const statusLabels: Record<string, string> = {
  running: '运行中',
  completed: '已完成',
  cancelled: '已取消',
  rejected: '已驳回',
}
const statusTypes: Record<string, string> = {
  running: 'primary',
  completed: 'success',
  cancelled: 'info',
  rejected: 'danger',
}

async function init() {
  const id = Number(route.params.id)
  try {
    const resp = await getWorkflowInstance(id)
    instance.value = resp.data

    const defResp = await getWorkflow(instance.value.definition_id)
    const definition = defResp.data?.published_definition || '{}'
    const graphData = JSON.parse(definition)

    await nextTick()
    if (!canvasRef.value) return

    const lf = new LogicFlow({
      container: canvasRef.value,
      grid: true,
      editable: false,
      width: 700,
      height: 400,
    })

    // 注册节点
    lf.register({
      type: 'wf-start',
      view: CircleNode,
      model: class extends CircleNodeModel {
        initNodeData(data: any) { super.initNodeData(data); this.r = 30 }
        getNodeStyle() { const s = super.getNodeStyle(); s.fill = '#67c23a'; s.stroke = '#67c23a'; return s }
      },
    })
    lf.register({
      type: 'wf-approval',
      view: RectNode,
      model: class extends RectNodeModel {
        initNodeData(data: any) { super.initNodeData(data); (this as any).width = 140; (this as any).height = 60; (this as any).radius = 8 }
        getNodeStyle() { const s = super.getNodeStyle(); s.fill = '#409eff'; s.stroke = '#409eff'; return s }
      },
    })
    lf.register({
      type: 'wf-condition',
      view: DiamondNode,
      model: class extends DiamondNodeModel {
        initNodeData(data: any) { super.initNodeData(data); (this as any).width = 140; (this as any).height = 80 }
        getNodeStyle() { const s = super.getNodeStyle(); s.fill = '#e6a23c'; s.stroke = '#e6a23c'; return s }
      },
    })
    lf.register({
      type: 'wf-notify',
      view: RectNode,
      model: class extends RectNodeModel {
        initNodeData(data: any) { super.initNodeData(data); (this as any).width = 140; (this as any).height = 60; (this as any).radius = 8 }
        getNodeStyle() { const s = super.getNodeStyle(); s.fill = '#a855f7'; s.stroke = '#a855f7'; return s }
      },
    })
    lf.register({
      type: 'wf-end',
      view: CircleNode,
      model: class extends CircleNodeModel {
        initNodeData(data: any) { super.initNodeData(data); this.r = 30 }
        getNodeStyle() { const s = super.getNodeStyle(); s.fill = '#f56c6c'; s.stroke = '#f56c6c'; return s }
      },
    })

    if (graphData.nodes?.length) {
      lf.render(graphData)
      if (instance.value.tasks) {
        const completedNodeIds = new Set(
          instance.value.tasks
            .filter((t: any) => t.status === 'approved' || t.status === 'rejected' || t.status === 'cancelled')
            .map((t: any) => t.node_id)
        )
        for (const nodeId of completedNodeIds) {
          try { (lf as any).setProperties(nodeId, { _status: 'completed' }) } catch { /* ignore */ }
        }
      }
    }
  } catch { instance.value = null }
  finally { loading.value = false }
}

onMounted(init)
</script>

<template>
  <div class="page-shell">
    <div class="page-header">
      <el-button size="small" @click="router.push('/workflow-instances')">← 返回</el-button>
      <span class="page-title">流程实例详情</span>
    </div>

    <div v-if="loading" class="loading">加载中...</div>
    <template v-else-if="instance">
      <el-card class="info-card">
        <div class="info-grid">
          <div class="info-item">
            <span class="label">流程定义</span>
            <span class="value">{{ instance.definition_name || `#${instance.definition_id}` }}</span>
          </div>
          <div class="info-item">
            <span class="label">发起人</span>
            <span class="value">{{ instance.initiator_name || `#${instance.initiated_by}` }}</span>
          </div>
          <div class="info-item">
            <span class="label">状态</span>
            <el-tag :type="statusTypes[instance.status] || 'info'" size="small">{{ statusLabels[instance.status] || instance.status }}</el-tag>
          </div>
          <div class="info-item">
            <span class="label">创建时间</span>
            <span class="value">{{ instance.created_at }}</span>
          </div>
        </div>
      </el-card>

      <el-card class="graph-card" title="流程图">
        <div ref="canvasRef" class="lf-readonly" />
      </el-card>

      <el-card v-if="parsedBusinessData" class="business-data-card">
        <template #header>业务数据</template>
        <div class="data-list">
          <div v-for="(v, k) in parsedBusinessData" :key="k" class="data-row">
            <span class="data-key">{{ k }}：</span>
            <span class="data-val">{{ v }}</span>
          </div>
        </div>
      </el-card>

      <el-card class="tasks-card" title="任务历史">
        <el-timeline v-if="instance.tasks?.length">
          <el-timeline-item
            v-for="task in instance.tasks" :key="task.id"
            :timestamp="task.completed_at || task.created_at"
            :type="task.status === 'approved' ? 'primary' : task.status === 'rejected' ? 'danger' : 'info'"
          >
            <div class="task-timeline-content">
              <strong>{{ task.node_name }}</strong>
              <span v-if="task.assignee_name"> — {{ task.assignee_name }}</span>
              <br />
              <el-tag :type="task.status === 'approved' ? 'success' : task.status === 'rejected' ? 'danger' : task.status === 'cancelled' ? 'info' : 'warning'" size="small">
                {{ task.status === 'approved' ? '已通过' : task.status === 'rejected' ? '已驳回' : task.status === 'cancelled' ? '已取消' : '待审批' }}
              </el-tag>
              <span v-if="task.comment" class="task-comment">备注：{{ task.comment }}</span>
            </div>
          </el-timeline-item>
        </el-timeline>
        <div v-else class="no-tasks">暂无任务记录</div>
      </el-card>
    </template>
    <div v-else class="not-found">实例不存在</div>
  </div>
</template>

<style scoped>
.page-shell { padding: 24px; }
.page-header { display: flex; align-items: center; gap: 12px; margin-bottom: 24px; }
.page-title { font-size: 18px; font-weight: 600; }
.loading, .not-found { text-align: center; padding: 60px; color: #999; }
.info-card { margin-bottom: 20px; }
.info-grid { display: grid; grid-template-columns: repeat(4, 1fr); gap: 16px; }
.info-item { display: flex; flex-direction: column; gap: 4px; }
.info-item .label { font-size: 12px; color: #999; }
.info-item .value { font-size: 14px; color: #333; }
.graph-card { margin-bottom: 20px; }
.business-data-card { margin-bottom: 20px; }
.business-data-card .data-list { background: #f5f7fa; padding: 12px; border-radius: 6px; }
.business-data-card .data-row { font-size: 13px; margin-bottom: 4px; }
.business-data-card .data-key { color: #666; }
.business-data-card .data-val { color: #333; }
.lf-readonly { width: 100%; min-height: 400px; }
.tasks-card { margin-bottom: 20px; }
.task-timeline-content { font-size: 14px; }
.task-comment { margin-left: 12px; color: #666; font-size: 12px; }
.no-tasks { text-align: center; padding: 40px; color: #999; }
</style>
