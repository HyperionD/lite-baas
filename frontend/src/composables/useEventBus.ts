import { ref, type Ref } from 'vue'
import { ElMessage } from 'element-plus'
import { startWorkflowInstance, approveTask, rejectTask } from '../api'

export interface EventDefinition {
  name: string
  label?: string
  actions: EventAction[]
}

export interface EventAction {
  type: string
  target?: string
  params?: Record<string, any>
}

/** 组件需要暴露给事件总线的方法 */
export interface ComponentRef {
  reload(): Promise<void> | void
  setProp(key: string, value: any): void
  getProp(key: string): any
  /** Dialog 专用 */
  open?(): void
  close?(): void
  toggle?(): void
}

export function useEventBus() {
  const events: Ref<EventDefinition[]> = ref([])
  const componentRefs = ref<Record<string, ComponentRef>>({})

  /** 注册 DSL 中定义的事件 */
  function registerEvents(evts: EventDefinition[]) {
    events.value = evts || []
  }

  /** 注册组件引用（供动作处理器访问） */
  function registerComponent(id: string, ref: ComponentRef) {
    componentRefs.value = { ...componentRefs.value, [id]: ref }
  }

  /** 取消注册组件 */
  function unregisterComponent(id: string) {
    const next = { ...componentRefs.value }
    delete next[id]
    componentRefs.value = next
  }

  /** 触发指定的事件名 */
  function emit(eventName: string, payload?: any) {
    if (!eventName) return
    const evt = events.value.find(e => e.name === eventName)
    if (!evt) {
      console.warn(`[EventBus] 未找到事件: ${eventName}`)
      ElMessage.warning(`事件 "${eventName}" 未定义，请检查页面事件配置`)
      return
    }
    for (const action of evt.actions) {
      executeAction(action, payload)
    }
  }

  /** 执行单个动作 */
  function executeAction(action: EventAction, payload?: any) {
    const targetId = action.target || ''
    switch (action.type) {
      case 'reload':
      case 'refresh': {
        if (targetId) {
          const ref = componentRefs.value[targetId]
          if (ref?.reload) ref.reload()
        }
        break
      }
      case 'toggle': {
        if (targetId) {
          const ref = componentRefs.value[targetId]
          if (ref?.toggle) ref.toggle()
        }
        break
      }
      case 'setProp': {
        if (targetId && action.params?.prop) {
          const ref = componentRefs.value[targetId]
          if (ref?.setProp) ref.setProp(action.params.prop, action.params.value)
        }
        break
      }
      case 'openDialog': {
        if (targetId) {
          const ref = componentRefs.value[targetId]
          if (ref?.open) ref.open()
        }
        break
      }
      case 'closeDialog': {
        if (targetId) {
          const ref = componentRefs.value[targetId]
          if (ref?.close) ref.close()
        }
        break
      }
      case 'emit': {
        if (action.params?.event) {
          emit(action.params.event as string, payload)
        }
        break
      }
      case 'startWorkflow': {
        const workflowId = action.params?.workflowId
        if (!workflowId) {
          ElMessage.warning('启动流程动作未配置流程定义（workflowId 缺失），请在页面编辑器中检查事件配置')
          break
        }
        const businessKeyField = action.params?.businessKeyField as string | undefined
        const businessDataFields = action.params?.businessDataFields as string[] | undefined
        const businessKey = String(businessKeyField ? (payload?.[businessKeyField] ?? '') : '')
        const businessData: Record<string, any> = {}
        if (businessDataFields && Array.isArray(businessDataFields)) {
          for (const f of businessDataFields) { businessData[f] = payload?.[f] ?? null }
        } else if (payload && typeof payload === 'object') {
          Object.assign(businessData, payload)
        }
        startWorkflowInstance(Number(workflowId), { business_key: businessKey, business_data: businessData })
          .then(() => {
            ElMessage.success('流程已启动')
          })
          .catch(e => {
            const err = e?.response?.data?.error
            const details = err?.details ? '（' + err.details + '）' : ''
            const msg = err?.message || e?.message || '未知错误'
            ElMessage.error('启动流程失败：' + msg + details)
          })
        break
      }
      case 'approveTask': {
        const taskIdField = (action.params?.taskIdField as string) || 'taskId'
        const commentField = (action.params?.commentField as string) || 'comment'
        const taskId = payload?.[taskIdField]
        if (!taskId) {
          ElMessage.warning('审批通过动作缺少任务 ID（字段 "' + taskIdField + '" 未在数据中找到）')
          break
        }
        approveTask(Number(taskId), { comment: payload?.[commentField] ?? '' })
          .then(() => {
            ElMessage.success('审批通过已提交')
          })
          .catch(e => {
            const err = e?.response?.data?.error
            const details = err?.details ? '（' + err.details + '）' : ''
            const msg = err?.message || e?.message || '未知错误'
            ElMessage.error('审批通过失败：' + msg + details)
          })
        break
      }
      case 'rejectTask': {
        const taskIdField = (action.params?.taskIdField as string) || 'taskId'
        const commentField = (action.params?.commentField as string) || 'comment'
        const taskId = payload?.[taskIdField]
        if (!taskId) {
          ElMessage.warning('审批驳回动作缺少任务 ID（字段 "' + taskIdField + '" 未在数据中找到）')
          break
        }
        rejectTask(Number(taskId), { comment: payload?.[commentField] ?? '' })
          .then(() => {
            ElMessage.success('审批驳回已提交')
          })
          .catch(e => {
            const err = e?.response?.data?.error
            const details = err?.details ? '（' + err.details + '）' : ''
            const msg = err?.message || e?.message || '未知错误'
            ElMessage.error('审批驳回失败：' + msg + details)
          })
        break
      }
      default:
        console.warn(`[EventBus] 未知动作类型: ${action.type}`)
    }
  }

  /** 获取可用事件列表（供编辑器使用） */
  function getAvailableEvents() {
    return events.value.map(e => ({ name: e.name, label: e.label || e.name }))
  }

  return {
    events,
    componentRefs,
    registerEvents,
    registerComponent,
    unregisterComponent,
    emit,
    executeAction,
    getAvailableEvents,
  }
}
