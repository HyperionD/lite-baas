# 菜单图标选择器 — 设计文档

## 概述

将菜单创建/编辑对话框中的图标输入方式从文本输入改为可视化网格选择器。

## 当前问题

- 用户在创建/编辑菜单时，需要手动输入 Element Plus 图标组件名（如 `FolderOpened`、`Setting`）
- 用户必须记住图标名称，体验差、容易拼错
- 输入框占位符只提供几个示例，不够直观

## 方案

### 图标选择器

替换图标字段的 `<el-input>` 为一个 4 列网格的图标选择器，点击图标选中，再次点击取消。

### 图标池

精选 24 个常用于菜单的图标，以 4×6 网格展示，避免 Element Plus 300+ 图标的过载选择。

| 组 | 图标 |
|----|------|
| **导航/内容** | HomeFilled, FolderOpened, Document, Menu, Files, List |
| **数据/表格** | Collection, DataBoard, Grid, PieChart, TrendCharts, Monitor |
| **系统/工具** | Setting, Tools, EditPen, Search, Connection, Key |
| **用户/状态** | User, Bell, Lock, Star, Link, Clock |

### 交互

- 网格 6 列，每格包含图标 + 悬浮时显示名称 tooltip
- 选中状态：青色边框 + 浅色背景高亮
- 单选：点击选中，再次点击取消
- 已选图标有勾选标记
- 底部提供「清除图标」按钮

### 实现

- 单文件修改：仅 `MenuManagement.vue`
- 不提取组件，在模板和 `<style>` 中内联实现
- 图标从 `@element-plus/icons-vue` 按需 import（共 24 个）

### 数据流

```
用户点击图标 → form.icon 设为图标组件名（字符串）
用户点击已选中图标 → form.icon 设为空字符串
保存时 → 与现有逻辑一致，提交 icon 字段
```

## 影响范围

仅修改 `frontend/src/pages/MenuManagement.vue`，无后端变更，无路由变化。
