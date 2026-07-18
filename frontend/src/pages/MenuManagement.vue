<script setup lang="ts">
import { ref, onMounted, watch } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus, HomeFilled, FolderOpened, Document, Menu, Files, List, Collection, DataBoard, Grid, PieChart, TrendCharts, Monitor, Setting, Tools, EditPen, Search, Connection, Key, User, Bell, Lock, Star, Link, Clock } from '@element-plus/icons-vue'
import { listMenus, createMenu, updateMenu, deleteMenu, listPages } from '../api'
import { useAuthStore } from '../stores/auth'

const loading = ref(false)
const menus = ref<any[]>([])
const pages = ref<any[]>([])
const pathMode = ref<'app'|'external'>('app')

// 创建/编辑对话框
const dialogVisible = ref(false)
const dialogTitle = ref('创建菜单')
const editingMenu = ref<any>(null)
const form = ref({
  name: '', path: '', icon: '', parent_id: null as number | null,
  sort_order: 0, permission_code: '',
  _appSlug: '',
})

async function fetchPages() {
  try {
    const res = await listPages()
    pages.value = Array.isArray(res.data) ? res.data : (Array.isArray(res) ? res : [])
  } catch { pages.value = [] }
}

async function fetchMenus() {
  loading.value = true
  try {
    const resp = await listMenus()
    menus.value = buildTree(resp.data || [])
  } catch {
    ElMessage.error('获取菜单列表失败')
  } finally {
    loading.value = false
  }
}

// 将扁平列表转换为树
function buildTree(flatList: any[]): any[] {
  const map = new Map<number, any>()
  flatList.forEach(m => map.set(m.id, { ...m, children: [] }))
  const roots: any[] = []
  flatList.forEach(m => {
    const node = map.get(m.id)!
    if (m.parent_id && map.has(m.parent_id)) {
      map.get(m.parent_id)!.children.push(node)
    } else {
      roots.push(node)
    }
  })
  return roots
}

function openCreate(parentId?: number | null) {
  if (!useAuthStore().hasPermission('menu:write')) {
    ElMessage.warning('无权限：暂无菜单创建权限')
    return
  }
  dialogTitle.value = '创建菜单'
  editingMenu.value = null
  pathMode.value = 'app'
  form.value = { name: '', path: '', icon: '', parent_id: parentId ?? null, sort_order: 0, permission_code: '', _appSlug: '' }
  dialogVisible.value = true
  fetchPages()
}

// 监听菜单名称变化，自动生成权限标识
let autoGenCode = true
watch(() => form.value.name, (name) => {
  if (!autoGenCode || editingMenu.value) return
  // 提取英文字母、数字、连字符作为 code 基础
  const slug = name.toLowerCase().replace(/[^a-z0-9]+/g, ' ').trim().replace(/\s+/g, '-')
  form.value.permission_code = slug ? `menu.${slug}` : `menu.${Date.now()}`
})

function openEdit(menu: any) {
  if (!useAuthStore().hasPermission('menu:write')) {
    ElMessage.warning('无权限：暂无菜单编辑权限')
    return
  }
  dialogTitle.value = '编辑菜单'
  editingMenu.value = menu
  fetchPages()
  const hasPath = !!menu.path
  pathMode.value = hasPath ? 'external' : 'app'
  form.value = {
    name: menu.name,
    path: menu.path || '',
    icon: menu.icon || '',
    parent_id: menu.parent_id ?? null,
    sort_order: menu.sort_order ?? 0,
    permission_code: menu.permission_code || '',
    _appSlug: menu.path?.startsWith('/app/') ? menu.path.replace('/app/', '') : '',
  }
  dialogVisible.value = true
}

async function handleSave() {
  try {
    if (editingMenu.value) {
      await updateMenu(editingMenu.value.id, {
        name: form.value.name,
        path: form.value.path || null,
        icon: form.value.icon || null,
        parent_id: form.value.parent_id,
        sort_order: form.value.sort_order,
        permission_code: form.value.permission_code || null,
      })
      ElMessage.success('菜单更新成功')
    } else {
      await createMenu({
        name: form.value.name,
        path: form.value.path || undefined,
        icon: form.value.icon || undefined,
        parent_id: form.value.parent_id,
        sort_order: form.value.sort_order,
        permission_code: form.value.permission_code || undefined,
      })
      ElMessage.success('菜单创建成功')
    }
    dialogVisible.value = false
    fetchMenus()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error?.message || '操作失败')
  }
}

async function handleDelete(menu: any) {
  if (!useAuthStore().hasPermission('menu:write')) {
    ElMessage.warning('无权限：暂无菜单删除权限')
    return
  }
  try {
    await ElMessageBox.confirm(`确定要删除菜单 "${menu.name}" 吗？`, '删除确认', {
      type: 'warning', confirmButtonText: '删除', cancelButtonText: '取消',
    })
    await deleteMenu(menu.id)
    ElMessage.success('菜单已删除')
    fetchMenus()
  } catch { /* cancelled */ }
}

// 扁平化树用于 el-select 选项
function flattenTree(tree: any[], depth = 0): any[] {
  const result: any[] = []
  for (const node of tree) {
    result.push({ ...node, _label: '　'.repeat(depth) + (depth > 0 ? '└ ' : '') + node.name })
    if (node.children && node.children.length > 0) {
      result.push(...flattenTree(node.children, depth + 1))
    }
  }
  return result
}

function onAppPageSelect(slug: string) {
  form.value.path = slug ? '/app/' + slug : ''
}

interface IconOption {
  component: any
  name: string
  label: string
}

// 精选 24 个常用菜单图标
const iconOptions: IconOption[] = [
  // 导航/内容
  { component: HomeFilled, name: 'HomeFilled', label: '首页' },
  { component: FolderOpened, name: 'FolderOpened', label: '文件夹' },
  { component: Document, name: 'Document', label: '文档' },
  { component: Menu, name: 'Menu', label: '菜单' },
  { component: Files, name: 'Files', label: '文件' },
  { component: List, name: 'List', label: '列表' },
  // 数据/表格
  { component: Collection, name: 'Collection', label: '数据表' },
  { component: DataBoard, name: 'DataBoard', label: '数据面板' },
  { component: Grid, name: 'Grid', label: '网格' },
  { component: PieChart, name: 'PieChart', label: '饼图' },
  { component: TrendCharts, name: 'TrendCharts', label: '趋势' },
  { component: Monitor, name: 'Monitor', label: '监控' },
  // 系统/工具
  { component: Setting, name: 'Setting', label: '设置' },
  { component: Tools, name: 'Tools', label: '工具' },
  { component: EditPen, name: 'EditPen', label: '编辑' },
  { component: Search, name: 'Search', label: '搜索' },
  { component: Connection, name: 'Connection', label: '连接' },
  { component: Key, name: 'Key', label: '密钥' },
  // 用户/状态
  { component: User, name: 'User', label: '用户' },
  { component: Bell, name: 'Bell', label: '通知' },
  { component: Lock, name: 'Lock', label: '锁定' },
  { component: Star, name: 'Star', label: '星标' },
  { component: Link, name: 'Link', label: '链接' },
  { component: Clock, name: 'Clock', label: '时钟' },
]

onMounted(() => {
  fetchMenus()
  fetchPages()
})
</script>

<template>
  <div class="page-container">
    <div class="page-header">
      <el-button type="primary" :icon="Plus" @click="openCreate(null)">创建顶级菜单</el-button>
    </div>
    <div class="page-body">
      <el-table v-loading="loading" :data="menus" row-key="id" stripe border style="width:100%"
      :tree-props="{ children: 'children', hasChildren: (row: any) => row.children && row.children.length > 0 }">
      <el-table-column prop="name" label="菜单名称" min-width="160" />
      <el-table-column prop="path" label="路径" min-width="140">
        <template #default="{ row }">
          <span v-if="row.path" style="font-family:monospace;font-size:12px">{{ row.path }}</span>
          <span v-else class="text-muted">—</span>
        </template>
      </el-table-column>
      <el-table-column prop="icon" label="图标" width="100">
        <template #default="{ row }">
          <span v-if="row.icon" style="font-size:12px">{{ row.icon }}</span>
          <span v-else class="text-muted">—</span>
        </template>
      </el-table-column>
      <el-table-column prop="sort_order" label="排序" width="70" />
      <el-table-column label="操作" width="240" fixed="right">
        <template #default="{ row }">
          <el-button size="small" link @click="openCreate(row.id)">添加子菜单</el-button>
          <el-button size="small" link @click="openEdit(row)">编辑</el-button>
          <el-button size="small" type="danger" link @click="handleDelete(row)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>

    <!-- 创建/编辑对话框 -->
    <el-dialog v-model="dialogVisible" :title="dialogTitle" width="520px" destroy-on-close>
      <el-form label-width="100px">
        <el-form-item label="菜单名称" required>
          <el-input v-model="form.name" maxlength="128" placeholder="如：系统设置" />
        </el-form-item>
        <el-form-item label="路径类型">
          <el-radio-group v-model="pathMode">
            <el-radio :label="'app'">应用页面</el-radio>
            <el-radio :label="'external'">外部链接</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item v-if="pathMode === 'app'" label="选择页面">
          <el-select v-model="form._appSlug" style="width:100%" clearable placeholder="选择已创建的应用页面" @change="onAppPageSelect">
            <el-option v-for="p in pages" :key="p.id" :label="p.name + ' (' + p.slug + ')'" :value="p.slug" />
          </el-select>
        </el-form-item>
        <el-form-item v-else label="链接地址">
          <el-input v-model="form.path" maxlength="512" placeholder="https://example.com 或 /custom-path" />
        </el-form-item>
        <el-form-item label="图标">
          <el-select v-model="form.icon" placeholder="选择图标" clearable style="width:100%">
            <el-option
              v-for="ico in iconOptions"
              :key="ico.name"
              :label="ico.label"
              :value="ico.name"
            >
              <span style="display:flex;align-items:center;gap:8px">
                <el-icon :size="16"><component :is="ico.component" /></el-icon>
                <span>{{ ico.label }}</span>
                <span style="color:var(--baas-text-muted);font-size:11px;font-family:var(--baas-code-font)">{{ ico.name }}</span>
              </span>
            </el-option>
          </el-select>
        </el-form-item>
        <el-form-item label="父级菜单">
          <el-select v-model="form.parent_id" placeholder="留空为顶级菜单" style="width:100%" clearable>
            <el-option
              v-for="m in flattenTree(menus)"
              :key="m.id"
              :label="m._label"
              :value="m.id"
              :disabled="editingMenu && m.id === editingMenu.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="排序">
          <el-input-number v-model="form.sort_order" :min="0" style="width:100%" />
        </el-form-item>
        <el-form-item label="权限标识">
          <el-input v-model="form.permission_code" maxlength="64" placeholder="根据名称自动生成，可自定义" />
          <div style="font-size:11px;color:#94A3B8;margin-top:4px">只有拥有此权限的角色才能看到该菜单</div>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleSave" :disabled="!form.name">
          {{ editingMenu ? '保存' : '创建' }}
        </el-button>
      </template>
    </el-dialog>
    </div>
  </div>
</template>

<style scoped>
.text-muted {
  color: #94A3B8;
  font-size: 12px;
}

/* icon-picker styles removed — using el-select with custom rendering */
</style>
