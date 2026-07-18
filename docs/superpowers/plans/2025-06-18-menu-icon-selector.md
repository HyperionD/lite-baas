# 菜单图标选择器 — 实现计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 将菜单编辑对话框的图标输入从文本输入框改为图标网格选择器

**Architecture:** 单文件修改，在 `MenuManagement.vue` 中内联实现图标选择器组件，精选 24 个常用 Element Plus 图标以 4 列网格展示

**Tech Stack:** Vue 3 (Composition API, `<script setup>`), Element Plus Icons

## 全局约束

- 仅修改 `frontend/src/pages/MenuManagement.vue` 一个文件
- 图标从 `@element-plus/icons-vue` 按需 import
- 遵循项目现有的编码规范（Composition API、`<script setup>`）
- 图标选择器在对话框中内联实现，不提取为独立组件

---

### Task 1: 实现图标选择器

**Files:**
- Modify: `frontend/src/pages/MenuManagement.vue`

**Interfaces:**
- 新增：`selectedIcon` 响应式变量（字符串，绑定到 `form.icon`）
- 新增：`icons` 常量数组，包含 24 个常用图标定义

- [ ] **Step 1: 创建分支**

```bash
cd /home/hyperion/projects/lite-baas
git checkout -b feat/menu-icon-selector
```

- [ ] **Step 2: 在 `MenuManagement.vue` 中按需 import 24 个图标**

在 `<script setup>` 顶部，现有的 import 块后面，添加图标 import：

```typescript
import {
  HomeFilled, FolderOpened, Document, Menu, Files, List,
  Collection, DataBoard, Grid, PieChart, TrendCharts, Monitor,
  Setting, Tools, EditPen, Search, Connection, Key,
  User, Bell, Lock, Star, Link, Clock,
} from '@element-plus/icons-vue'
```

- [ ] **Step 3: 定义图标列表常量**

在 `onMounted` 之前添加：

```typescript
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
```

- [ ] **Step 4: 替换模板中的图标输入**

将原来的图标 `<el-form-item>`：

```html
<el-form-item label="图标">
  <el-input v-model="form.icon" maxlength="64" :placeholder="'如 ' + iconHints" />
</el-form-item>
```

替换为：

```html
<el-form-item label="图标">
  <div class="icon-picker">
    <div
      v-for="ico in iconOptions"
      :key="ico.name"
      class="icon-option"
      :class="{ selected: form.icon === ico.name }"
      @click="form.icon = form.icon === ico.name ? '' : ico.name"
    >
      <el-icon :size="22"><component :is="ico.component" /></el-icon>
      <span class="icon-label">{{ ico.label }}</span>
    </div>
  </div>
  <div v-if="form.icon" class="icon-selected">
    已选: <el-icon :size="16" style="vertical-align:middle;margin:0 4px">
      <component :is="iconOptions.find(i => i.name === form.icon)?.component" />
    </el-icon>
    <code>{{ form.icon }}</code>
    <el-button size="small" text @click="form.icon = ''">清除</el-button>
  </div>
</el-form-item>
```

注意：同时删除不再需要的 `iconHints` 常量。

- [ ] **Step 5: 添加选择器样式**

在 `<style scoped>` 中添加：

```css
.icon-picker {
  display: grid;
  grid-template-columns: repeat(6, 1fr);
  gap: 4px;
  width: 100%;
}

.icon-option {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 4px;
  padding: 8px 4px;
  border: 1.5px solid var(--baas-border);
  border-radius: 8px;
  cursor: pointer;
  transition: all 0.12s ease;
  background: var(--baas-bg-card);
  color: var(--baas-text-secondary);
}

.icon-option:hover {
  border-color: var(--baas-accent);
  background: var(--baas-accent-subtle);
  color: var(--baas-accent);
}

.icon-option.selected {
  border-color: var(--baas-accent);
  background: var(--baas-accent-subtle);
  color: var(--baas-accent);
  box-shadow: 0 0 0 2px rgba(99, 102, 241, 0.15);
}

.icon-label {
  font-size: 10px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  max-width: 100%;
  text-align: center;
  line-height: 1.2;
}

.icon-selected {
  margin-top: 8px;
  font-size: 12px;
  color: var(--baas-text-secondary);
  display: flex;
  align-items: center;
  gap: 4px;
}

.icon-selected code {
  font-family: var(--baas-code-font);
  font-size: 11px;
  padding: 1px 6px;
  background: rgba(255, 255, 255, 0.06);
  border-radius: 4px;
  color: #A5B4FC;
}
```

- [ ] **Step 6: 删除不再使用的 `iconHints` 常量和静态变量**

删除这一行：
```typescript
const iconHints = 'FolderOpened, Document, Setting, User, DataBoard, Grid'
```

`iconHints` 不再被任何代码引用。

- [ ] **Step 7: 验证构建**

```bash
cd /home/hyperion/projects/lite-baas/frontend
npm run build 2>&1
```

期望输出：构建成功，无报错。

- [ ] **Step 8: 提交**

```bash
cd /home/hyperion/projects/lite-baas
git add frontend/src/pages/MenuManagement.vue
git commit -m "feat: replace icon text input with visual grid selector

Replace the manual icon name input in menu create/edit dialog with a
visual 4-column grid of 24 commonly-used Element Plus icons. Users can
now click to select/deselect icons visually instead of typing names.

- Add 24 preset icons organized by category
- Grid layout with hover/selected states
- Clear button to remove icon selection
- Show selected icon name with preview"
```
