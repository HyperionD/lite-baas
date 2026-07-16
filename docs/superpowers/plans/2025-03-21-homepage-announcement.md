# System Homepage + Announcement Module Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add a system homepage with pending workflow tasks and announcements, plus a full CRUD announcement management module.

**Architecture:** Backend announcement module in `internal/baas/` following existing Repository+Handler pattern. Frontend HomePage uses existing `listMyTasks` API plus new announcement APIs. Announcement management is a standard CRUD table page.

**Tech Stack:** Go 1.25 / Gin / SQLite, Vue 3 / Element Plus / TypeScript

## Global Constraints

- Follow existing Go patterns: Repository takes `*sql.DB`, Handler takes repo via constructor injection
- Use `pkg/errors` factory functions for HTTP-facing errors
- Follow existing Vue patterns: Composition API with `<script setup lang="ts">`, scoped CSS
- Use `.page-container` unified layout for CRUD pages
- `/home` route does NOT produce a tab (excluded in layout watch)

---

### Task 1: Backend — Announcement Model + Migration + Repository

**Files:**
- Create: `internal/baas/announcement_repo.go`
- Modify: `internal/baas/migration.go` (append migration)

**Interfaces:**
- Consumes: `*sql.DB`
- Produces: `Announcement` struct, `AnnouncementRepo` with methods: `List(page, pageSize)`, `Create(req)`, `Update(id, req)`, `Delete(id)`, `GetLatest(limit)`

- [ ] **Step 1: Create `internal/baas/announcement_repo.go`**

```go
package baas

import (
	"database/sql"
	"time"

	"lite-baas/pkg/dbutil"
	"github.com/Masterminds/squirrel"
)

type Announcement struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreateAnnouncementReq struct {
	Title   string `json:"title" binding:"required"`
	Content string `json:"content"`
	Status  string `json:"status"`
}

type UpdateAnnouncementReq struct {
	Title   string `json:"title"`
	Content string `json:"content"`
	Status  string `json:"status"`
}

type AnnouncementRepo struct {
	db *sql.DB
}

func NewAnnouncementRepo(db *sql.DB) *AnnouncementRepo {
	return &AnnouncementRepo{db: db}
}

func (r *AnnouncementRepo) List(page, pageSize int) ([]Announcement, int, error) {
	// count
	countSql, args, _ := squirrel.Select("COUNT(*)").From("announcements").ToSql()
	var total int
	if err := r.db.QueryRow(countSql, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	sqlStr, args, _ := squirrel.Select("id, title, content, status, created_at, updated_at").
		From("announcements").
		OrderBy("created_at DESC").
		Limit(uint64(pageSize)).
		Offset(uint64(offset)).
		ToSql()

	rows, err := r.db.Query(sqlStr, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var items []Announcement
	for rows.Next() {
		var a Announcement
		if err := rows.Scan(&a.ID, &a.Title, &a.Content, &a.Status, &a.CreatedAt, &a.UpdatedAt); err != nil {
			return nil, 0, err
		}
		items = append(items, a)
	}
	return items, total, nil
}

func (r *AnnouncementRepo) Create(req CreateAnnouncementReq) (*Announcement, error) {
	status := req.Status
	if status == "" {
		status = "draft"
	}
	sqlStr, args, _ := squirrel.Insert("announcements").
		Columns("title", "content", "status").
		Values(req.Title, req.Content, status).
		ToSql()

	res, err := r.db.Exec(sqlStr, args...)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()

	return r.GetByID(id)
}

func (r *AnnouncementRepo) Update(id int64, req UpdateAnnouncementReq) error {
	b := squirrel.Update("announcements").Where(squirrel.Eq{"id": id})
	if req.Title != "" {
		b = b.Set("title", req.Title)
	}
	if req.Status != "" {
		b = b.Set("status", req.Status)
	}
	b = b.Set("content", req.Content).Set("updated_at", time.Now())

	sqlStr, args, err := b.ToSql()
	if err != nil {
		return err
	}
	_, err = r.db.Exec(sqlStr, args...)
	return err
}

func (r *AnnouncementRepo) Delete(id int64) error {
	sqlStr, args, _ := squirrel.Delete("announcements").Where(squirrel.Eq{"id": id}).ToSql()
	_, err := r.db.Exec(sqlStr, args...)
	return err
}

func (r *AnnouncementRepo) GetByID(id int64) (*Announcement, error) {
	sqlStr, args, _ := squirrel.Select("id, title, content, status, created_at, updated_at").
		From("announcements").
		Where(squirrel.Eq{"id": id}).
		ToSql()

	var a Announcement
	err := r.db.QueryRow(sqlStr, args...).Scan(&a.ID, &a.Title, &a.Content, &a.Status, &a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *AnnouncementRepo) GetLatest(limit int) ([]Announcement, error) {
	sqlStr, args, _ := squirrel.Select("id, title, content, status, created_at, updated_at").
		From("announcements").
		Where(squirrel.Eq{"status": "published"}).
		OrderBy("created_at DESC").
		Limit(uint64(limit)).
		ToSql()

	rows, err := r.db.Query(sqlStr, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []Announcement
	for rows.Next() {
		var a Announcement
		if err := rows.Scan(&a.ID, &a.Title, &a.Content, &a.Status, &a.CreatedAt, &a.UpdatedAt); err != nil {
			return nil, err
		}
		items = append(items, a)
	}
	return items, nil
}
```

- [ ] **Step 2: Add migration to `internal/baas/migration.go`**

Append to the `migrations` slice (before the `return`):

```go
{
    "create announcements",
    `CREATE TABLE IF NOT EXISTS announcements (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        title TEXT NOT NULL,
        content TEXT NOT NULL DEFAULT '',
        status TEXT NOT NULL DEFAULT 'draft',
        created_at DATETIME DEFAULT (datetime('now')),
        updated_at DATETIME DEFAULT (datetime('now'))
    )`,
},
```

- [ ] **Step 3: Build test**

```bash
cd /home/hyperion/projects/lite-baas && go build ./...
```
Expected: no errors

- [ ] **Step 4: Commit**

```bash
cd /home/hyperion/projects/lite-baas && git add internal/baas/announcement_repo.go internal/baas/migration.go && git commit -m "feat(baas): add announcement repository and migration"
```

---

### Task 2: Backend — Announcement HTTP Handler

**Files:**
- Create: `internal/baas/announcement_handler.go`

**Interfaces:**
- Consumes: `*AnnouncementRepo`, `*sql.DB`
- Produces: `AnnouncementHandler` with methods: `List`, `Create`, `Update`, `Delete`, `GetLatest`

- [ ] **Step 1: Create `internal/baas/announcement_handler.go`**

```go
package baas

import (
	"database/sql"
	"strconv"

	appErr "lite-baas/pkg/errors"
	"lite-baas/pkg/httpresp"

	"github.com/gin-gonic/gin"
)

type AnnouncementHandler struct {
	repo *AnnouncementRepo
}

func NewAnnouncementHandler(db *sql.DB) *AnnouncementHandler {
	return &AnnouncementHandler{repo: NewAnnouncementRepo(db)}
}

func (h *AnnouncementHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	items, total, err := h.repo.List(page, pageSize)
	if err != nil {
		httpresp.RespondError(c, appErr.InternalError("获取公告列表失败"))
		return
	}
	httpresp.RespondList(c, items, total)
}

func (h *AnnouncementHandler) Create(c *gin.Context) {
	var req CreateAnnouncementReq
	if err := c.ShouldBindJSON(&req); err != nil {
		httpresp.RespondError(c, appErr.BadRequest("请填写公告标题"))
		return
	}

	a, err := h.repo.Create(req)
	if err != nil {
		httpresp.RespondError(c, appErr.InternalError("创建公告失败"))
		return
	}
	httpresp.RespondData(c, a)
}

func (h *AnnouncementHandler) Update(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		httpresp.RespondError(c, appErr.BadRequest("无效 ID"))
		return
	}

	var req UpdateAnnouncementReq
	if err := c.ShouldBindJSON(&req); err != nil {
		httpresp.RespondError(c, appErr.BadRequest("无效请求"))
		return
	}

	if err := h.repo.Update(id, req); err != nil {
		httpresp.RespondError(c, appErr.InternalError("更新公告失败"))
		return
	}

	a, _ := h.repo.GetByID(id)
	httpresp.RespondData(c, a)
}

func (h *AnnouncementHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		httpresp.RespondError(c, appErr.BadRequest("无效 ID"))
		return
	}

	if err := h.repo.Delete(id); err != nil {
		httpresp.RespondError(c, appErr.InternalError("删除公告失败"))
		return
	}
	httpresp.RespondData(c, gin.H{"ok": true})
}

func (h *AnnouncementHandler) GetLatest(c *gin.Context) {
	limitStr := c.DefaultQuery("limit", "5")
	limit, _ := strconv.Atoi(limitStr)
	if limit < 1 || limit > 20 {
		limit = 5
	}

	items, err := h.repo.GetLatest(limit)
	if err != nil {
		httpresp.RespondError(c, appErr.InternalError("获取公告失败"))
		return
	}
	httpresp.RespondData(c, items)
}
```

- [ ] **Step 2: Wire handler into router**

Modify `internal/router/router.go`:
```go
// In Handlers struct, add:
Announcement *baas.AnnouncementHandler
```

- [ ] **Step 3: Register routes in `internal/router/management_router.go`**

Add before the closing `}` of `registerManagementRoutes`:

```go
// 公告管理
announcements := v1.Group("/announcements")
{
    announcements.GET("", h.Announcement.List)
    announcements.POST("", h.Announcement.Create)
    announcements.PUT("/:id", h.Announcement.Update)
    announcements.DELETE("/:id", h.Announcement.Delete)
    announcements.GET("/latest", h.Announcement.GetLatest)
}
```

- [ ] **Step 4: Wire in `cmd/server/main.go`**

```go
// Add with other handler init:
announcementH := baas.NewAnnouncementHandler(db)

// In router.Setup call, add:
Announcement: announcementH,
```

- [ ] **Step 5: Build test**

```bash
cd /home/hyperion/projects/lite-baas && go build ./...
```
Expected: no errors

- [ ] **Step 6: Commit**

```bash
cd /home/hyperion/projects/lite-baas && git add internal/baas/announcement_handler.go internal/router/router.go internal/router/management_router.go cmd/server/main.go && git commit -m "feat(baas): add announcement HTTP handler and routes"
```

---

### Task 3: Frontend — Announcement API + Announcement Management Page

**Files:**
- Create: `frontend/src/pages/AnnouncementList.vue`
- Modify: `frontend/src/api/index.ts`
- Modify: `frontend/src/router/index.ts`

- [ ] **Step 1: Add API functions to `frontend/src/api/index.ts`**

Append before the closing:

```typescript
// ==================== 公告管理 ====================

export function listAnnouncements(params?: Record<string, any>) {
  return api.get('/announcements', { params })
}

export function createAnnouncement(data: Record<string, any>) {
  return api.post('/announcements', data)
}

export function updateAnnouncement(id: number, data: Record<string, any>) {
  return api.put(`/announcements/${id}`, data)
}

export function deleteAnnouncement(id: number) {
  return api.delete(`/announcements/${id}`)
}

export function getLatestAnnouncements(limit = 5) {
  return api.get('/announcements/latest', { params: { limit } })
}
```

- [ ] **Step 2: Add routes to `frontend/src/router/index.ts`**

```typescript
{ path: '/', redirect: '/home' },
{ path: '/home', name: 'home', component: () => import('../pages/HomePage.vue'), meta: { requiresAuth: true } },
{ path: '/announcements', name: 'announcements', component: () => import('../pages/AnnouncementList.vue'), meta: { requiresAuth: true } },
```

- [ ] **Step 3: Create `frontend/src/pages/AnnouncementList.vue`**

```vue
<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus } from '@element-plus/icons-vue'
import { listAnnouncements, createAnnouncement, updateAnnouncement, deleteAnnouncement } from '../api'

const loading = ref(false)
const list = ref<any[]>([])
const dialogVisible = ref(false)
const isEdit = ref(false)
const form = ref({ title: '', content: '', status: 'draft' })

async function fetchList() {
  loading.value = true
  try {
    const res = await listAnnouncements()
    list.value = res.data || []
  } catch { /* ignore */ }
  finally { loading.value = false }
}

function openCreate() {
  isEdit.value = false
  form.value = { title: '', content: '', status: 'draft' }
  dialogVisible.value = true
}

function openEdit(row: any) {
  isEdit.value = true
  form.value = { title: row.title, content: row.content, status: row.status }
  dialogVisible.value = true
}

async function handleSave() {
  try {
    if (isEdit.value) {
      await updateAnnouncement(list.value.find((i: any) => i.title === form.value.title)?.id || 0, form.value)
      ElMessage.success('已更新')
    } else {
      await createAnnouncement(form.value as any)
      ElMessage.success('已创建')
    }
    dialogVisible.value = false
    fetchList()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error?.message || '操作失败')
  }
}

async function handleDelete(row: any) {
  try {
    await ElMessageBox.confirm(`确定删除公告「${row.title}」？`, '提示', { type: 'warning' })
    await deleteAnnouncement(row.id)
    ElMessage.success('已删除')
    fetchList()
  } catch { /* ignore */ }
}

onMounted(fetchList)
</script>

<template>
  <div class="page-container">
    <div class="page-header">
      <el-button type="primary" :icon="Plus" @click="openCreate">创建公告</el-button>
    </div>
    <div class="page-body">
      <el-table v-loading="loading" :data="list" stripe border style="width:100%">
        <el-table-column prop="title" label="标题" min-width="160" />
        <el-table-column label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="row.status === 'published' ? 'success' : 'info'" size="small">
              {{ row.status === 'published' ? '已发布' : '草稿' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="发布时间" width="180" />
        <el-table-column label="操作" width="140" fixed="right">
          <template #default="{ row }">
            <el-button size="small" link @click="openEdit(row)">编辑</el-button>
            <el-button size="small" type="danger" link @click="handleDelete(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </div>

    <el-dialog v-model="dialogVisible" :title="isEdit ? '编辑公告' : '创建公告'" width="600px">
      <el-form label-width="80px">
        <el-form-item label="标题" required>
          <el-input v-model="form.title" maxlength="128" placeholder="公告标题" />
        </el-form-item>
        <el-form-item label="内容">
          <el-input v-model="form.content" type="textarea" :rows="6" maxlength="5000" placeholder="公告内容" />
        </el-form-item>
        <el-form-item label="状态">
          <el-switch v-model="form.status" active-value="published" inactive-value="draft" active-text="发布" inactive-text="草稿" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleSave">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>
```

- [ ] **Step 4: Build test**

```bash
cd /home/hyperion/projects/lite-baas/frontend && npx vite build 2>&1 | tail -5
```
Expected: ✓ built in <time>

- [ ] **Step 5: Commit**

```bash
cd /home/hyperion/projects/lite-baas && git add frontend/src/api/index.ts frontend/src/router/index.ts frontend/src/pages/AnnouncementList.vue && git commit -m "feat(frontend): add announcement management page and API"
```

---

### Task 4: Frontend — HomePage with Tasks + Announcements

**Files:**
- Create: `frontend/src/pages/HomePage.vue`
- Modify: `frontend/src/layouts/MainLayout.vue` (sidebar items, watch exclusion)
- Modify: `frontend/src/stores/tabs.ts` (closeTab navigation)

- [ ] **Step 1: Create `frontend/src/pages/HomePage.vue`**

```vue
<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { listMyTasks, getWorkflowInstance, approveTask, rejectTask, listCollections, listPages, getLatestAnnouncements } from '../api'
import { useAuthStore } from '../stores/auth'

const router = useRouter()
const authStore = useAuthStore()

const tasks = ref<any[]>([])
const announcements = ref<any[]>([])
const collectionCount = ref(0)
const pageCount = ref(0)
const loading = ref(true)

// 审批对话框
const approveVisible = ref(false)
const currentTask = ref<any>(null)
const approveComment = ref('')
const businessData = ref<Record<string, any>>({})

async function loadData() {
  loading.value = true
  try {
    const [taskRes, annRes, colRes, pageRes] = await Promise.all([
      listMyTasks(),
      getLatestAnnouncements(5),
      listCollections(),
      listPages(),
    ])
    tasks.value = taskRes.data || []
    announcements.value = annRes.data || []
    collectionCount.value = (colRes.data || []).length
    pageCount.value = (pageRes.data || []).length
  } catch { /* ignore */ }
  finally { loading.value = false }
}

async function openApprove(task: any) {
  currentTask.value = task
  approveComment.value = ''
  try {
    const resp = await getWorkflowInstance(task.instance_id)
    const inst = resp.data
    businessData.value = inst?.business_data ? JSON.parse(inst.business_data) : {}
  } catch {
    businessData.value = {}
  }
  approveVisible.value = true
}

async function handleApprove() {
  if (!currentTask.value) return
  try {
    await approveTask(currentTask.value.id, { comment: approveComment.value })
    ElMessage.success('已审批通过')
    approveVisible.value = false
    loadData()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error?.message || '审批失败')
  }
}

async function handleReject() {
  if (!currentTask.value) return
  try {
    await rejectTask(currentTask.value.id, { comment: approveComment.value })
    ElMessage.success('已驳回')
    approveVisible.value = false
    loadData()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error?.message || '驳回失败')
  }
}

onMounted(loadData)
</script>

<template>
  <div class="page-container" style="gap:16px">
    <!-- 待办流程 -->
    <div class="section-card">
      <div class="section-header">
        <span class="section-title">待办流程</span>
        <el-button link type="primary" size="small" @click="router.push('/workflow-tasks')">去我的待办 →</el-button>
      </div>
      <el-table :data="tasks" v-loading="loading" stripe style="width:100%" v-if="tasks.length > 0">
        <el-table-column prop="node_name" label="节点名称" min-width="140" />
        <el-table-column prop="instance_name" label="所属流程" min-width="140" />
        <el-table-column prop="created_at" label="创建时间" width="170" />
        <el-table-column label="操作" width="100" fixed="right">
          <template #default="{ row }">
            <el-button size="small" type="primary" @click="openApprove(row)">审批</el-button>
          </template>
        </el-table-column>
      </el-table>
      <div v-else-if="!loading" class="empty-hint">暂无待办流程</div>
    </div>

    <!-- 系统公告 -->
    <div class="section-card">
      <div class="section-header">
        <span class="section-title">系统公告</span>
      </div>
      <div v-if="announcements.length === 0 && !loading" class="empty-hint">暂无公告</div>
      <div v-for="ann in announcements" :key="ann.id" class="announcement-item">
        <div class="ann-title">
          <el-tag size="small" type="info" style="margin-right:8px;flex-shrink:0">公告</el-tag>
          {{ ann.title }}
        </div>
        <div class="ann-meta">{{ ann.created_at }}</div>
        <div class="ann-content" v-if="ann.content">{{ ann.content }}</div>
      </div>
    </div>

    <!-- 统计概览 -->
    <div class="stats-row">
      <div class="stat-card">
        <div class="stat-number">{{ tasks.length }}</div>
        <div class="stat-label">待办事项</div>
      </div>
      <div class="stat-card">
        <div class="stat-number">{{ collectionCount }}</div>
        <div class="stat-label">数据表</div>
      </div>
      <div class="stat-card">
        <div class="stat-number">{{ pageCount }}</div>
        <div class="stat-label">应用页面</div>
      </div>
    </div>

    <!-- 审批对话框 -->
    <el-dialog v-model="approveVisible" title="审批任务" width="600px">
      <template v-if="currentTask">
        <div class="task-info">
          <div class="info-row"><span class="info-label">节点：</span>{{ currentTask.node_name }}</div>
          <div class="info-row"><span class="info-label">流程：</span>{{ currentTask.instance_name }}</div>
        </div>
        <div v-if="Object.keys(businessData).length > 0" class="section-card" style="margin-bottom:16px">
          <div class="section-title" style="font-size:14px;margin-bottom:8px">业务数据</div>
          <div class="data-list">
            <div v-for="(v, k) in businessData" :key="k" class="data-row">
              <span class="data-key">{{ k }}：</span>
              <span class="data-val">{{ v }}</span>
            </div>
          </div>
        </div>
        <div>
          <div class="section-title" style="font-size:14px;margin-bottom:8px">审批意见</div>
          <el-input v-model="approveComment" type="textarea" :rows="3" placeholder="请输入审批意见（可选）" />
        </div>
      </template>
      <template #footer>
        <el-button @click="approveVisible = false">取消</el-button>
        <el-button type="danger" @click="handleReject">驳回</el-button>
        <el-button type="primary" @click="handleApprove">通过</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.page-container {
  padding: 16px;
  display: flex;
  flex-direction: column;
  gap: 16px;
  max-width: 1200px;
}

.section-card {
  background: #FFFFFF;
  border-radius: 10px;
  border: 1px solid #E2E8F0;
  box-shadow: 0 1px 3px rgba(0,0,0,0.04);
  padding: 20px;
}

.section-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 16px;
}

.section-title {
  font-size: 16px;
  font-weight: 600;
  color: #0F172A;
}

.empty-hint {
  text-align: center;
  color: #94A3B8;
  padding: 32px 0;
  font-size: 14px;
}

.announcement-item {
  padding: 12px 0;
  border-bottom: 1px solid #F1F5F9;
}

.announcement-item:last-child {
  border-bottom: none;
}

.ann-title {
  display: flex;
  align-items: center;
  font-size: 15px;
  font-weight: 500;
  color: #0F172A;
}

.ann-meta {
  font-size: 12px;
  color: #94A3B8;
  margin-top: 4px;
}

.ann-content {
  font-size: 13px;
  color: #64748B;
  margin-top: 8px;
  line-height: 1.6;
  white-space: pre-wrap;
}

.stats-row {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 16px;
}

.stat-card {
  background: #FFFFFF;
  border-radius: 10px;
  border: 1px solid #E2E8F0;
  box-shadow: 0 1px 3px rgba(0,0,0,0.04);
  padding: 20px;
  text-align: center;
}

.stat-number {
  font-size: 32px;
  font-weight: 700;
  color: #6366F1;
  line-height: 1.2;
}

.stat-label {
  font-size: 13px;
  color: #64748B;
  margin-top: 4px;
}

/* reuse dialog styles from WorkflowTasks */
.task-info { margin-bottom: 16px; }
.info-row { font-size: 14px; margin-bottom: 8px; color: #334155; }
.info-label { color: #94A3B8; margin-right: 8px; }
.data-list { background: #F8FAFC; padding: 12px 16px; border-radius: 8px; border: 1px solid #F1F5F9; }
.data-row { font-size: 13px; margin-bottom: 4px; }
.data-key { color: #64748B; }
.data-val { color: #0F172A; }
</style>
```

- [ ] **Step 2: Update `frontend/src/layouts/MainLayout.vue` sidebar items**

Replace `/` redirect in logo click and add home as first menu item.

Add before `devMenuItems`:
```typescript
// 首页（置顶，无分组）
const topMenuItems = [
  { path: '/home', icon: HomeFilled, title: '首页' },
]
```

Add in devMenuItems (before data table management):
```typescript
{ path: '/announcements', icon: DataBoard, title: '公告管理' },
```

Add to navigation template, after sidebar-nav opening tag and before dynamic menus:
```html
<!-- 首页 -->
<template v-for="item in topMenuItems" :key="'top-' + item.path">
  <div class="nav-item" :class="{ active: activeMenu === item.path }" @click="navigate(item.path)" :title="item.title">
    <component :is="item.icon" class="nav-icon" />
    <transition name="fade"><span v-show="!collapsed" class="nav-label">{{ item.title }}</span></transition>
  </div>
</template>
<div v-show="!collapsed" class="nav-group-label" style="margin-top:4px"><span class="nav-group-dot" />功能</div>
```

Update watch to exclude `/home` from tab creation:
```typescript
watch(() => route.path, (path) => {
  if (path && path !== '/login' && path !== '/home') {
    tabStore.openTab(path)
  }
}, { immediate: true })
```

Update `pageTitleMap`:
```typescript
const pageTitleMap: Record<string, string> = {
  '/home': '首页',
  '/collections': '数据表管理',
  '/pages': '页面管理',
  '/menus': '菜单管理',
  '/workflows': '流程管理',
  '/workflow-tasks': '我的待办',
  '/workflow-instances': '流程实例',
  '/users': '用户管理',
  '/roles': '角色管理',
  '/orgs': '组织管理',
  '/announcements': '公告管理',
}
```

- [ ] **Step 3: Update tab store for close-to-home behavior**

In `frontend/src/stores/tabs.ts`, modify `closeTab`:

```typescript
closeTab(path: string) {
  const idx = tabs.value.findIndex(t => t.path === path)
  if (idx === -1) return
  tabs.value.splice(idx, 1)
  if (activePath.value === path) {
    const next = tabs.value[idx] || tabs.value[idx - 1]
    if (next) {
      activePath.value = next.path
      if (_router) _router.push(next.path)
    } else if (_router) {
      // 没有标签页时跳转首页
      _router.push('/home')
    }
  }
},
```

- [ ] **Step 4: Build test**

```bash
cd /home/hyperion/projects/lite-baas/frontend && npx vite build 2>&1 | tail -5
```
Expected: ✓ built in <time>

- [ ] **Step 5: Commit**

```bash
cd /home/hyperion/projects/lite-baas && git add frontend/src/pages/HomePage.vue frontend/src/layouts/MainLayout.vue frontend/src/stores/tabs.ts && git commit -m "feat(frontend): add homepage with tasks and announcements"
```

---

### Task 5: Final build and integration test

- [ ] **Step 1: Full backend build**

```bash
cd /home/hyperion/projects/lite-baas && go build ./...
```

- [ ] **Step 2: Full frontend build**

```bash
cd /home/hyperion/projects/lite-baas/frontend && npx vite build
```

Expected: both succeed with no errors

- [ ] **Step 3: Commit all remaining changes**

```bash
cd /home/hyperion/projects/lite-baas && git add -A && git commit -m "feat: add system homepage and announcement module"
```
