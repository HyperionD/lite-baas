import axios from 'axios'

const api = axios.create({ baseURL: '/api/v1' })

// 请求拦截器：注入 token（依次检查 localStorage 和 sessionStorage）
api.interceptors.request.use(config => {
  const token = localStorage.getItem('token') || sessionStorage.getItem('token')
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

// 响应拦截器：处理 401 跳转登录（同时清理两个存储）
api.interceptors.response.use(
  response => response,
  error => {
    if (error.response?.status === 401) {
      localStorage.removeItem('token')
      sessionStorage.removeItem('token')
      if (window.location.hash !== '#/login') {
        window.location.hash = '#/login'
      }
    }
    return Promise.reject(error)
  },
)

// ==================== 数据表管理 ====================

export function listCollections() {
  return api.get('/collections').then(r => r.data)
}

export function createCollection(data: {
  table_name: string; api_slug?: string; description?: string; fields: any[]
  datasource_id?: number | null; mode?: 'create'|'import'; source_table?: string
}) {
  return api.post('/collections', data).then(r => r.data)
}

export function getCollection(collectionId: number) {
  return api.get(`/collections/${collectionId}`).then(r => r.data)
}

export function updateCollection(collectionId: number, data: Record<string, any>) {
  return api.put(`/collections/${collectionId}`, data).then(r => r.data)
}

export function deleteCollection(collectionId: number) {
  return api.delete(`/collections/${collectionId}`)
}

export function addField(collectionId: number, data: any) {
  return api.post(`/collections/${collectionId}/fields`, data).then(r => r.data)
}

export function updateField(collectionId: number, fieldId: number, data: Record<string, any>) {
  return api.put(`/collections/${collectionId}/fields/${fieldId}`, data).then(r => r.data)
}

export function deleteField(collectionId: number, fieldId: number) {
  return api.delete(`/collections/${collectionId}/fields/${fieldId}`)
}

// ==================== 数据 CRUD ====================

export function listData(collectionSlug: string, params?: Record<string, any>) {
  return api.get(`/data/${collectionSlug}`, { params }).then(r => r.data)
}

export function createData(collectionSlug: string, data: Record<string, any>) {
  return api.post(`/data/${collectionSlug}`, data).then(r => r.data)
}

export function getData(collectionSlug: string, id: number) {
  return api.get(`/data/${collectionSlug}/${id}`).then(r => r.data)
}

export function updateData(collectionSlug: string, id: number, data: Record<string, any>) {
  return api.put(`/data/${collectionSlug}/${id}`, data).then(r => r.data)
}

export function deleteData(collectionSlug: string, id: number) {
  return api.delete(`/data/${collectionSlug}/${id}`)
}

// ==================== 认证 ====================

export function login(username: string, password: string, rememberMe = false) {
  return api.post('/auth/login', { username, password, remember_me: rememberMe }).then(r => r.data)
}

export function register(data: { username: string; password: string; email?: string; display_name?: string }) {
  return api.post('/auth/register', data).then(r => r.data)
}

export function getMe() {
  return api.get('/auth/me').then(r => r.data)
}

export function refreshToken() {
  return api.post('/auth/refresh').then(r => r.data)
}

// ==================== 用户管理 ====================

export function listUsers(params?: Record<string, any>) {
  return api.get('/users', { params }).then(r => r.data)
}

export function createUser(data: { username: string; password: string; email?: string; display_name?: string; organization_id?: number }) {
  return api.post('/users', data).then(r => r.data)
}

export function getUser(id: number) {
  return api.get(`/users/${id}`).then(r => r.data)
}

export function updateUser(id: number, data: Record<string, any>) {
  return api.put(`/users/${id}`, data).then(r => r.data)
}

export function deleteUser(id: number) {
  return api.delete(`/users/${id}`)
}

// ==================== 角色管理 ====================

export function listRoles() {
  return api.get('/roles').then(r => r.data)
}

export function createRole(data: { name: string; slug: string; description?: string }) {
  return api.post('/roles', data).then(r => r.data)
}

export function getRole(id: number) {
  return api.get(`/roles/${id}`).then(r => r.data)
}

export function updateRole(id: number, data: Record<string, any>) {
  return api.put(`/roles/${id}`, data).then(r => r.data)
}

export function deleteRole(id: number) {
  return api.delete(`/roles/${id}`)
}

// ==================== 组织管理 ====================

export function listOrganizations() {
  return api.get('/organizations').then(r => r.data)
}

export function createOrganization(data: { name: string; slug: string; description?: string }) {
  return api.post('/organizations', data).then(r => r.data)
}

export function getOrganization(id: number) {
  return api.get(`/organizations/${id}`).then(r => r.data)
}

export function updateOrganization(id: number, data: Record<string, any>) {
  return api.put(`/organizations/${id}`, data).then(r => r.data)
}

export function deleteOrganization(id: number) {
  return api.delete(`/organizations/${id}`)
}

// ==================== 菜单管理 ====================

export function listMenus() {
  return api.get('/menus').then(r => r.data)
}

export function createMenu(data: {
  name: string; path?: string; icon?: string; parent_id?: number | null;
  sort_order?: number;
  permission_code?: string;
}) {
  return api.post('/menus', data).then(r => r.data)
}

export function getMenu(id: number) {
  return api.get(`/menus/${id}`).then(r => r.data)
}

export function updateMenu(id: number, data: Record<string, any>) {
  return api.put(`/menus/${id}`, data).then(r => r.data)
}

export function deleteMenu(id: number) {
  return api.delete(`/menus/${id}`)
}

// 当前用户可见的菜单树
export function getMyMenus() {
  return api.get('/me/menus').then(r => r.data)
}

// ==================== 页面管理 ====================

export function listPages() {
  return api.get('/pages').then(r => r.data)
}

export function createPage(data: { name: string; slug: string; description?: string }) {
  return api.post('/pages', data).then(r => r.data)
}

export function getPage(pageId: number) {
  return api.get(`/pages/${pageId}`).then(r => r.data)
}

export function updatePage(pageId: number, data: Record<string, any>) {
  return api.put(`/pages/${pageId}`, data).then(r => r.data)
}

export function deletePage(pageId: number) {
  return api.delete(`/pages/${pageId}`)
}

// ==================== DSL 编辑 API ====================

export function getPageDraft(pageId: number) {
  return api.get(`/pages/${pageId}/draft`).then(r => r.data)
}

export function savePageDraft(pageId: number, draftDSL: string) {
  return api.put(`/pages/${pageId}/draft`, { draft_dsl: draftDSL }).then(r => r.data)
}

export function publishPage(pageId: number) {
  return api.post(`/pages/${pageId}/publish`).then(r => r.data)
}

// ==================== 应用页面渲染 ====================

export function getAppPage(pageSlug: string) {
  return api.get(`/app/pages/${pageSlug}`).then(r => r.data)
}

export function getAppPagePreview(pageSlug: string) {
  return api.get(`/app/pages/${pageSlug}/preview`).then(r => r.data)
}

// ==================== 流程定义 ====================
export function listWorkflows(params?: Record<string, any>) {
  return api.get('/workflows', { params }).then(r => r.data)
}
export function createWorkflow(data: { name: string; slug: string; description?: string }) {
  return api.post('/workflows', data).then(r => r.data)
}
export function getWorkflow(id: number) {
  return api.get(`/workflows/${id}`).then(r => r.data)
}
export function updateWorkflow(id: number, data: Record<string, any>) {
  return api.put(`/workflows/${id}`, data).then(r => r.data)
}
export function deleteWorkflow(id: number) {
  return api.delete(`/workflows/${id}`)
}
export function getWorkflowDefinition(id: number) {
  return api.get(`/workflows/${id}/definition`).then(r => r.data)
}
export function saveWorkflowDefinition(id: number, definition: string) {
  return api.put(`/workflows/${id}/definition`, { definition }).then(r => r.data)
}
export function publishWorkflow(id: number) {
  return api.post(`/workflows/${id}/publish`).then(r => r.data)
}


// ==================== 流程实例 ====================
export function startWorkflowInstance(workflowId: number, data: { business_key?: string; business_data?: Record<string, any> }) {
  return api.post(`/workflows/${workflowId}/instances`, data).then(r => r.data)
}
export function listWorkflowInstances(params?: Record<string, any>) {
  return api.get('/workflow-instances', { params }).then(r => r.data)
}
export function getWorkflowInstance(id: number) {
  return api.get(`/workflow-instances/${id}`).then(r => r.data)
}
export function cancelWorkflowInstance(id: number) {
  return api.post(`/workflow-instances/${id}/cancel`).then(r => r.data)
}

// ==================== 流程任务 ====================
export function listMyTasks(params?: Record<string, any>) {
  return api.get('/workflow-tasks', { params }).then(r => r.data)
}
export function getTask(id: number) {
  return api.get(`/workflow-tasks/${id}`).then(r => r.data)
}
export function approveTask(id: number, data: { comment?: string; form_data?: Record<string, any> }) {
  return api.post(`/workflow-tasks/${id}/approve`, data).then(r => r.data)
}
export function rejectTask(id: number, data: { comment?: string; form_data?: Record<string, any> }) {
  return api.post(`/workflow-tasks/${id}/reject`, data).then(r => r.data)
}

// ==================== 授权管理 ====================
export function getLicenseStatus() {
  return api.get('/license/status').then(r => r.data)
}
export function activateLicense(key: string) {
  return api.post('/license/activate', { key }).then(r => r.data)
}

// ==================== 数据源管理 ====================
export function listDataSources() {
  return api.get('/datasources').then(r => r.data)
}
export function createDataSource(data: {
  name: string; driver: 'sqlite'|'mysql'|'postgres'|'dm';
  host?: string; port?: number; db_name?: string; username?: string;
  password?: string; ssl_mode?: string; conn_params?: string
}) {
  return api.post('/datasources', data).then(r => r.data)
}
export function getDataSource(id: number) {
  return api.get(`/datasources/${id}`).then(r => r.data)
}
export function updateDataSource(id: number, data: Record<string, any>) {
  return api.put(`/datasources/${id}`, data).then(r => r.data)
}
export function deleteDataSource(id: number) {
  return api.delete(`/datasources/${id}`)
}
export function testDataSource(id: number) {
  return api.post(`/datasources/${id}/test`).then(r => r.data)
}
// ==================== 公告管理 ====================
export function listAnnouncements(params?: Record<string, any>) {
  return api.get('/announcements', { params }).then(r => r.data)
}
export function createAnnouncement(data: Record<string, any>) {
  return api.post('/announcements', data).then(r => r.data)
}
export function updateAnnouncement(id: number, data: Record<string, any>) {
  return api.put(`/announcements/${id}`, data).then(r => r.data)
}
export function deleteAnnouncement(id: number) {
  return api.delete(`/announcements/${id}`)
}
export function getLatestAnnouncements(limit = 5) {
  return api.get('/announcements/latest', { params: { limit } }).then(r => r.data)
}

// ==================== 数据源管理 ====================
export function listDataSourceTables(id: number) {
  return api.get(`/datasources/${id}/tables`).then(r => r.data)
}
export function inspectTableColumns(id: number, tableName: string) {
  return api.get(`/datasources/${id}/tables/${encodeURIComponent(tableName)}/columns`).then(r => r.data)
}

// ==================== 权限管理 ====================

export function listPermissions() {
  return api.get('/permissions').then(r => r.data)
}

export function getRolePermissions(roleId: number) {
  return api.get(`/roles/${roleId}/permissions`).then(r => r.data)
}

export function setRolePermissions(roleId: number, codes: string[]) {
  return api.put(`/roles/${roleId}/permissions`, { codes }).then(r => r.data)
}

export function getRoleObjectPermissions(roleId: number, objectType: string) {
  return api.get(`/roles/${roleId}/object-permissions/${objectType}`).then(r => r.data)
}

export function setRoleObjectPermissions(roleId: number, objectType: string, permissions: { object_identifier: string; action: string }[]) {
  return api.put(`/roles/${roleId}/object-permissions/${objectType}`, { permissions }).then(r => r.data)
}

export function getUserPermissions() {
  return api.get('/me/permissions').then(r => r.data)
}

// ==================== 用户角色 ====================

export function setUserRoles(userId: number, roleIds: number[]) {
  return api.put(`/users/${userId}/roles`, { role_ids: roleIds }).then(r => r.data)
}

export function getUserRoles(userId: number) {
  return api.get(`/users/${userId}/roles`).then(r => r.data)
}
