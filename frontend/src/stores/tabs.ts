import { ref } from 'vue'
import type { Router } from 'vue-router'

export interface Tab {
  path: string
  title: string
}

const tabs = ref<Tab[]>([])
const activePath = ref('')
let _router: Router | null = null

// 精确路径标题映射
const titleMap: Record<string, string> = {
  '/collections': '数据表管理',
  '/pages': '应用开发',
  '/menus': '菜单管理',
  '/users': '用户管理',
  '/roles': '角色管理',
  '/orgs': '组织管理',
  '/workflows': '流程管理',
  '/workflow-tasks': '我的待办',
  '/workflow-instances': '流程实例',
  '/datasources': '数据源管理',
  '/announcements': '公告管理',
}

// 路径模式匹配（正则 → 标题）
const titlePatterns: [RegExp, string][] = [
  [/^\/pages\/\d+\/builder$/, '开发'],
  [/^\/app\/[^/]+\/preview$/, '预览'],
  [/^\/workflows\/\d+\/designer$/, '流程设计'],
]

function resolveTitle(path: string): string {
  if (titleMap[path]) return titleMap[path]
  for (const [pattern, title] of titlePatterns) {
    if (pattern.test(path)) return title
  }
  return path.split('/').filter(Boolean).pop() || path
}

export function useTabStore(router?: Router) {
  // 在组件 setup 中首次调用时捕获 router 实例
  if (router && !_router) _router = router

  return {
    tabs,
    activePath,

    openTab(path: string, title?: string) {
      const existing = tabs.value.find(t => t.path === path)
      if (!existing) {
        tabs.value.push({ path, title: title || resolveTitle(path) })
      } else if (title) {
        existing.title = title
      }
      activePath.value = path
    },

    /** 动态更新标签页标题（如应用页面加载后替换为实际名称） */
    setTabTitle(path: string, title: string) {
      const tab = tabs.value.find(t => t.path === path)
      if (tab) tab.title = title
    },

    closeTab(path: string) {
      const idx = tabs.value.findIndex(t => t.path === path)
      if (idx === -1) return
      tabs.value.splice(idx, 1)
      if (activePath.value === path) {
        // splice 后 idx 位置的元素是原来的下一个，取它或前一个
        const next = tabs.value[idx] || tabs.value[idx - 1]
        if (next) {
          activePath.value = next.path
          if (_router) _router.push(next.path)
        } else if (_router) {
          // 无标签页时跳转首页
          _router.push('/home')
        }
      }
    },

    closeOtherTabs(path: string) {
      tabs.value = tabs.value.filter(t => t.path === path)
    },

    closeAllTabs() {
      tabs.value = []
    },
  }
}
