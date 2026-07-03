import axios from 'axios'

const api = axios.create({ baseURL: '/api/v1' })

// 请求拦截器：注入 token
api.interceptors.request.use(config => {
  const token = localStorage.getItem('token')
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

// 响应拦截器：处理 401 跳转登录
api.interceptors.response.use(
  response => response,
  error => {
    if (error.response?.status === 401) {
      localStorage.removeItem('token')
      // 不在登录页才跳转
      if (window.location.hash !== '#/login') {
        window.location.hash = '#/login'
      }
    }
    return Promise.reject(error)
  },
)

// ==================== 项目管理 ====================

export function listProjects() {
  return api.get('/projects').then(r => r.data)
}

export function createProject(data: { name: string; slug: string; description: string }) {
  return api.post('/projects', data).then(r => r.data)
}

export function getProject(id: number) {
  return api.get(`/projects/${id}`).then(r => r.data)
}

export function updateProject(id: number, data: Record<string, any>) {
  return api.put(`/projects/${id}`, data).then(r => r.data)
}

export function deleteProject(id: number) {
  return api.delete(`/projects/${id}`)
}

// ==================== 数据表管理 ====================

export function listCollections(projectId: number) {
  return api.get(`/projects/${projectId}/collections`).then(r => r.data)
}

export function createCollection(projectId: number, data: {
  table_name: string; api_slug?: string; description?: string; fields: any[]
}) {
  return api.post(`/projects/${projectId}/collections`, data).then(r => r.data)
}

export function updateField(projectId: number, collectionId: number, fieldId: number, data: Record<string, any>) {
  return api.put(`/projects/${projectId}/collections/${collectionId}/fields/${fieldId}`, data).then(r => r.data)
}

export function updateCollection(projectId: number, collectionId: number, data: Record<string, any>) {
  return api.put(`/projects/${projectId}/collections/${collectionId}`, data).then(r => r.data)
}

export function getCollection(projectId: number, collectionId: number) {
  return api.get(`/projects/${projectId}/collections/${collectionId}`).then(r => r.data)
}

export function deleteCollection(projectId: number, collectionId: number) {
  return api.delete(`/projects/${projectId}/collections/${collectionId}`)
}

export function addField(projectId: number, collectionId: number, data: any) {
  return api.post(`/projects/${projectId}/collections/${collectionId}/fields`, data).then(r => r.data)
}

export function deleteField(projectId: number, collectionId: number, fieldId: number) {
  return api.delete(`/projects/${projectId}/collections/${collectionId}/fields/${fieldId}`)
}

// ==================== 数据 CRUD ====================

export function listData(projectSlug: string, collectionSlug: string, params?: Record<string, any>) {
  return api.get(`/data/${projectSlug}/${collectionSlug}`, { params }).then(r => r.data)
}

export function createData(projectSlug: string, collectionSlug: string, data: Record<string, any>) {
  return api.post(`/data/${projectSlug}/${collectionSlug}`, data).then(r => r.data)
}

export function getData(projectSlug: string, collectionSlug: string, id: number) {
  return api.get(`/data/${projectSlug}/${collectionSlug}/${id}`).then(r => r.data)
}

export function updateData(projectSlug: string, collectionSlug: string, id: number, data: Record<string, any>) {
  return api.put(`/data/${projectSlug}/${collectionSlug}/${id}`, data).then(r => r.data)
}

export function deleteData(projectSlug: string, collectionSlug: string, id: number) {
  return api.delete(`/data/${projectSlug}/${collectionSlug}/${id}`)
}

// ==================== 认证 ====================

export function login(username: string, password: string) {
  return api.post('/auth/login', { username, password }).then(r => r.data)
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

export function setUserRoles(userId: number, roleId: number) {
  return api.put(`/users/${userId}/roles`, { role_id: roleId }).then(r => r.data)
}

export function removeUserRole(userId: number, roleId: number) {
  return api.delete(`/users/${userId}/roles`, { data: { role_id: roleId } })
}

// ==================== 角色管理 ====================

export function listRoles() {
  return api.get('/roles').then(r => r.data)
}

export function createRole(data: { name: string; slug: string; description?: string; permission_ids?: number[]; project_id?: number }) {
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

export function setRolePermissions(roleId: number, permissionIds: number[]) {
  return api.put(`/roles/${roleId}/permissions`, { permission_ids: permissionIds }).then(r => r.data)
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

// ==================== 权限列表 ====================

export function listPermissions() {
  return api.get('/permissions').then(r => r.data)
}
