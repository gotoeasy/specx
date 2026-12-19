import axios from 'axios'

const api = axios.create({ baseURL: '/api', timeout: 10000 })

api.interceptors.request.use((config) => {
  const token = localStorage.getItem('ticket_token')
  if (token) config.headers.Authorization = `Bearer ${token}`
  return config
})

export interface Ticket {
  id: number
  no: string
  title: string
  description: string
  state: string
  priority: string
  type: string
  creatorId: number
  handlerId: number | null
  orgId: number
  dueAt: string | null
  createdAt: string
  updatedAt: string
}

export interface Notification {
  id: number
  ticketId: number
  content: string
  isRead: boolean
  createdAt: string
}

export interface Stats {
  byState: Record<string, number>
  byPriority: Record<string, number>
  byHandler: Record<string, number>
  byOrg: Record<string, number>
  byType: Record<string, number>
  byTrend: Record<string, number>
  overdue: number
}

export const stateLabel: Record<string, string> = {
  pending: '待处理', working: '处理中', verifying: '待验证', closed: '已关闭'
}

export const priorityLabel: Record<string, string> = {
  P0: 'P0 紧急', P1: 'P1 高', P2: 'P2 中', P3: 'P3 低'
}

export async function login(username: string, password: string) {
  const { data } = await api.post('/login', { username, password })
  localStorage.setItem('ticket_token', data.token)
  localStorage.setItem('ticket_roles', (data.roles || []).join(','))
  return data
}

export function logout() {
  localStorage.removeItem('ticket_token')
  localStorage.removeItem('ticket_roles')
}

export function isLoggedIn() {
  return !!localStorage.getItem('ticket_token')
}

export function isAdmin() {
  return (localStorage.getItem('ticket_roles') || '').split(',').includes('admin')
}

export const listTickets = () => api.get<Ticket[]>('/tickets').then(r => r.data)
export const getTicket = (id: number) => api.get<{ ticket: Ticket; comments: any[] }>(`/tickets/${id}`).then(r => r.data)
export const createTicket = (data: any) => api.post('/tickets', data)
export const transition = (id: number, data: any) => api.post(`/tickets/${id}/transition`, data)
export const assign = (id: number, handlerId: number) => api.post(`/tickets/${id}/assign`, { handlerId })
export const addComment = (id: number, content: string) => api.post(`/tickets/${id}/comments`, { content })
export const listNotifications = () => api.get<Notification[]>('/notifications').then(r => r.data)
export const readNotification = (id: number) => api.post(`/notifications/${id}/read`)
export const getStats = () => api.get<Stats>('/stats').then(r => r.data)
export const listUsers = () => api.get<any[]>('/users').then(r => r.data)
export const createUser = (data: any) => api.post('/users', data)
export const listOrgs = () => api.get<any[]>('/orgs').then(r => r.data)
export const createOrg = (data: any) => api.post('/orgs', data)
export const listAudit = () => api.get<any[]>('/audit').then(r => r.data)

// USR-05 修改密码 / USR-06 管理员重置密码
export const changePassword = (data: { oldPassword: string; newPassword: string; confirmPassword: string }) =>
  api.post('/me/password', data)
export const resetPassword = (id: number) => api.post(`/users/${id}/reset-password`, {})

export default api
