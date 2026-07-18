<script setup lang="ts">
import { ref, onMounted, watch } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus } from '@element-plus/icons-vue'

// ── Tabler Icons（菜单图标选择器） ──
import {
  IconHome, IconDatabase, IconCode, IconRoute, IconListDetails, IconBell, IconMenuDeep,
  IconPlugConnected, IconUsers, IconShieldLock, IconBuildingCommunity, IconNews,
  IconSettings, IconTool, IconEdit, IconSearch, IconKey, IconLink, IconClock,
  IconStar, IconFile, IconFolder, IconGridDots, IconGauge, IconChartBar, IconChartPie,
  IconDeviceDesktop, IconScreenShare, IconUser, IconLock, IconMail, IconCalendar, IconFlag, IconTag,
  IconCategory, IconPalette, IconPhoto, IconCamera, IconVideo, IconMusic,
  IconChartLine, IconChartArea, IconChartDonut, IconChartRadar, IconPackage,
  IconServer, IconNetwork, IconApi, IconCloud, IconRobot, IconEngine, IconCrane,
  IconBuildingFactory, IconWindmill,
} from '@tabler/icons-vue'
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

// ── Tabler Icons 精选菜单图标（按领域分组） ──
const iconOptions: IconOption[] = [
  // 首页/导航
  { component: IconHome, name: 'IconHome', label: '首页' },
  { component: IconMenuDeep, name: 'IconMenuDeep', label: '菜单' },
  { component: IconGridDots, name: 'IconGridDots', label: '网格' },
  { component: IconCategory, name: 'IconCategory', label: '分类' },
  { component: IconFolder, name: 'IconFolder', label: '文件夹' },
  { component: IconFile, name: 'IconFile', label: '文件' },
  { component: IconTag, name: 'IconTag', label: '标签' },
  { component: IconFlag, name: 'IconFlag', label: '旗帜' },
  // 数据/业务
  { component: IconDatabase, name: 'IconDatabase', label: '数据表' },
  { component: IconGauge, name: 'IconGauge', label: '仪表盘' },
  { component: IconChartBar, name: 'IconChartBar', label: '柱状图' },
  { component: IconChartPie, name: 'IconChartPie', label: '饼图' },
  { component: IconChartLine, name: 'IconChartLine', label: '折线图' },
  { component: IconChartArea, name: 'IconChartArea', label: '面积图' },
  { component: IconChartDonut, name: 'IconChartDonut', label: '环形图' },
  { component: IconChartRadar, name: 'IconChartRadar', label: '雷达图' },
  // 开发/流程
  { component: IconCode, name: 'IconCode', label: '代码' },
  { component: IconRoute, name: 'IconRoute', label: '流程' },
  { component: IconApi, name: 'IconApi', label: 'API' },
  { component: IconListDetails, name: 'IconListDetails', label: '列表详情' },
  { component: IconPackage, name: 'IconPackage', label: '包' },
  { component: IconServer, name: 'IconServer', label: '服务器' },
  { component: IconCloud, name: 'IconCloud', label: '云' },
  { component: IconNetwork, name: 'IconNetwork', label: '网络' },
  // 系统/工具
  { component: IconSettings, name: 'IconSettings', label: '设置' },
  { component: IconTool, name: 'IconTool', label: '工具' },
  { component: IconEdit, name: 'IconEdit', label: '编辑' },
  { component: IconSearch, name: 'IconSearch', label: '搜索' },
  { component: IconKey, name: 'IconKey', label: '密钥' },
  { component: IconLink, name: 'IconLink', label: '链接' },
  { component: IconShieldLock, name: 'IconShieldLock', label: '安全锁' },
  { component: IconClock, name: 'IconClock', label: '时钟' },
  { component: IconCalendar, name: 'IconCalendar', label: '日历' },
  // 用户/通知
  { component: IconUsers, name: 'IconUsers', label: '用户' },
  { component: IconUser, name: 'IconUser', label: '单个用户' },
  { component: IconBell, name: 'IconBell', label: '通知' },
  { component: IconLock, name: 'IconLock', label: '锁定' },
  { component: IconMail, name: 'IconMail', label: '邮件' },
  { component: IconStar, name: 'IconStar', label: '星标' },
  // 组织/业务
  { component: IconBuildingCommunity, name: 'IconBuildingCommunity', label: '组织/团队' },
  { component: IconBuildingFactory, name: 'IconBuildingFactory', label: '工厂' },
  { component: IconNews, name: 'IconNews', label: '公告' },
  // 工业/机械（扩展行业场景）
  { component: IconRobot, name: 'IconRobot', label: '机器人' },
  { component: IconEngine, name: 'IconEngine', label: '引擎' },
  { component: IconCrane, name: 'IconCrane', label: '起重机' },
  { component: IconBuildingFactory, name: 'IconBuildingFactory', label: '工厂' },
  { component: IconWindmill, name: 'IconWindmill', label: '风车' },
  // 多媒体
  { component: IconPhoto, name: 'IconPhoto', label: '图片' },
  { component: IconCamera, name: 'IconCamera', label: '相机' },
  { component: IconVideo, name: 'IconVideo', label: '视频' },
  { component: IconMusic, name: 'IconMusic', label: '音乐' },
  { component: IconPalette, name: 'IconPalette', label: '调色板' },
  { component: IconDeviceDesktop, name: 'IconDeviceDesktop', label: '桌面' },
  // 连接/集成
  { component: IconPlugConnected, name: 'IconPlugConnected', label: '连接' },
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
