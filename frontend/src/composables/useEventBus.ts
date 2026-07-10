import { ref, type Ref } from 'vue'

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
