import { markRaw, type Component } from 'vue'
import TableWidget from './widgets/TableWidget.vue'
import TableWidgetEditor from './widgets/TableWidgetEditor.vue'
import FormWidget from './widgets/FormWidget.vue'
import FormWidgetEditor from './widgets/FormWidgetEditor.vue'
import ChartWidget from './widgets/ChartWidget.vue'
import ChartWidgetEditor from './widgets/ChartWidgetEditor.vue'
import StatisticWidget from './widgets/StatisticWidget.vue'
import StatisticWidgetEditor from './widgets/StatisticWidgetEditor.vue'
import DialogWidget from './widgets/DialogWidget.vue'
import DialogWidgetEditor from './widgets/DialogWidgetEditor.vue'
import ButtonWidget from './widgets/ButtonWidget.vue'
import ButtonWidgetEditor from './widgets/ButtonWidgetEditor.vue'
import WorkflowApproveWidget from './widgets/WorkflowApproveWidget.vue'
import WorkflowApproveWidgetEditor from './widgets/WorkflowApproveWidgetEditor.vue'
export interface ComponentDefinition {
  type: string
  name: string
  icon: string
  description: string
  defaultProps: Record<string, any>   // DSL props 默认值
  defaultGrid: { w: number; h: number } // 默认网格尺寸
  widget: Component
  editor: Component
  /** 容器组件：是否可容纳子组件 */
  isContainer?: boolean
  /** 容器支持的插槽名列表 */
  slots?: string[]
  /** 默认插槽名（子组件未指定 slot 时使用） */
  defaultSlot?: string
}

export const componentRegistry: Record<string, ComponentDefinition> = {
  table: {
    type: 'table',
    name: '数据表格',
    icon: 'Grid',
    description: '绑定数据集合，展示数据列表，支持分页和CRUD',
    defaultProps: {
      title: '数据表格',
      dataSource: '',
      columns: [],
      pageSize: 20,
      bordered: true,
      stripe: false,
      showActions: false,
    },
    defaultGrid: { w: 12, h: 10 },
    widget: markRaw(TableWidget),
    editor: markRaw(TableWidgetEditor),
  },
  form: {
    type: 'form',
    name: '表单',
    icon: 'Document',
    description: '绑定数据集合，支持新建和编辑记录',
    defaultProps: {
      title: '表单',
      dataSource: '',
      labelWidth: 100,
      submitLabel: '提交',
      submitEvent: 'form_submit_success',
      fields: [],
    },
    defaultGrid: { w: 8, h: 10 },
    widget: markRaw(FormWidget),
    editor: markRaw(FormWidgetEditor),
  },
  chart: {
    type: 'chart',
    name: '图表',
    icon: 'DataLine',
    description: '绑定数据集合，支持柱状图、折线图等',
    defaultProps: {
      title: '图表',
      dataSource: '',
      chartType: 'bar',
      xField: '',
      yField: '',
      height: 400,
    },
    defaultGrid: { w: 6, h: 8 },
    widget: markRaw(ChartWidget),
    editor: markRaw(ChartWidgetEditor),
  },
  statistic: {
    type: 'statistic',
    name: '统计卡片',
    icon: 'DataAnalysis',
    description: '展示数据集合的聚合统计值',
    defaultProps: {
      title: '统计项',
      dataSource: '',
      aggregation: 'count',
      prefix: '',
      suffix: '',
    },
    defaultGrid: { w: 3, h: 3 },
    widget: markRaw(StatisticWidget),
    editor: markRaw(StatisticWidgetEditor),
  },
  button: {
    type: 'button',
    name: '按钮',
    icon: 'SwitchButton',
    description: '触发刷新或其他操作',
    defaultProps: {
      label: '按钮',
      type: 'primary',
      action: { type: 'reload', target: '' },
    },
    defaultGrid: { w: 1, h: 1 },
    widget: markRaw(ButtonWidget),
    editor: markRaw(ButtonWidgetEditor),
  },
  dialog: {
    type: 'dialog',
    name: '对话框',
    icon: 'ChatLineSquare',
    description: '模态弹窗，通过事件触发显示，支持确认/取消操作',
    defaultProps: {
      title: '提示',
      content: '这是对话框内容',
      confirmText: '确定',
      cancelText: '取消',
      showCancel: true,
      width: '480px',
      fullscreen: false,
      closeOnClickModal: true,
      triggers: {
        onConfirm: '',
        onCancel: '',
        onOpen: '',
        onClose: '',
      },
    },
    defaultGrid: { w: 4, h: 6 },
    widget: markRaw(DialogWidget),
    editor: markRaw(DialogWidgetEditor),
    isContainer: true,
    slots: ['body', 'footer'],
    defaultSlot: 'body',
  },
  'workflow-approve': {
    type: 'workflow-approve',
    name: '流程审批',
    icon: 'Checked',
    description: '展示当前用户待办任务，支持审批和驳回操作',
    defaultProps: { title: '待办任务' },
    defaultGrid: { w: 12, h: 10 },
    widget: markRaw(WorkflowApproveWidget),
    editor: markRaw(WorkflowApproveWidgetEditor),
  },
}

export function getPaletteItems(): { type: string; name: string; icon: string; description: string; defaultProps: Record<string, any>; defaultGrid: { w: number; h: number } }[] {
  return Object.values(componentRegistry).map(def => ({
    type: def.type,
    name: def.name,
    icon: def.icon,
    description: def.description,
    defaultProps: { ...def.defaultProps },
    defaultGrid: { ...def.defaultGrid },
  }))
}
