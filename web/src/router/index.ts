import { createRouter, createWebHistory } from 'vue-router'
import { auth } from '../store/auth'
import Login from '../views/Login.vue'
import Resources from '../views/Resources.vue'
import ResourceDetail from '../views/ResourceDetail.vue'
import ResourceForm from '../views/ResourceForm.vue'
import Tickets from '../views/Tickets.vue'
import TicketDetail from '../views/TicketDetail.vue'
import TicketForm from '../views/TicketForm.vue'
import Users from '../views/Users.vue'
import CloudAccounts from '../views/CloudAccounts.vue'
import Placeholder from '../views/Placeholder.vue'
import Home from '../views/Home.vue'
import NoAccess from '../views/NoAccess.vue'
import Roles from '../views/Roles.vue'
import Permissions from '../views/Permissions.vue'

const routes = [
  { path: '/login', component: Login, meta: { public: true, title: '登录' } },
  { path: '/no-access', component: NoAccess, meta: { title: '无权限' } },
  { path: '/', redirect: '/home' },
  { path: '/home', component: Home, meta: { title: '首页', permission: 'home' } },
  { path: '/resources', component: Resources, meta: { title: '资源列表', permission: 'resource.list' } },
  { path: '/resources/new', component: ResourceForm, meta: { title: '新增资源', permission: 'resource.manage' } },
  { path: '/resources/:id', component: ResourceDetail, meta: { title: '资源详情', permission: 'resource.list' } },
  { path: '/resources/:id/edit', component: ResourceForm, meta: { title: '编辑资源', permission: 'resource.manage' } },
  { path: '/tickets', component: Tickets, meta: { title: '工单', permission: 'resource.tickets' } },
  { path: '/tickets/new', component: TicketForm, meta: { title: '新建工单', permission: 'resource.tickets' } },
  { path: '/tickets/:id', component: TicketDetail, meta: { title: '工单详情', permission: 'resource.tickets' } },
  { path: '/users', component: Users, meta: { title: '用户管理', permission: 'system.users' } },
  { path: '/cloud-accounts', component: CloudAccounts, meta: { title: '云账号', permission: 'resource.cloud_accounts' } },
  { path: '/roles', component: Roles, meta: { title: '角色管理', permission: 'system.roles' } },
  { path: '/permissions', component: Permissions, meta: { title: '权限管理', permission: 'system.permissions' } },
  { path: '/pipelines', component: () => import('../views/ReleaseTasks.vue'), meta: { title: '发布任务', permission: 'release.tasks' } },
  { path: '/pipeline-logs', component: () => import('../views/ReleaseLogs.vue'), meta: { title: '日志管理', permission: 'release.logs' } },
  { path: '/system/credentials', component: () => import('../views/ReleaseAuth.vue'), meta: { title: '认证管理', permission: 'system.credentials' } },
  { path: '/pipeline-auth', redirect: '/system/credentials' },
  { path: '/assistant', component: () => import('../views/Assistant.vue'), meta: { title: 'AI诊断', permission: 'assistant' } },
  { path: '/assistant/logs', component: () => import('../views/DiagnosisLogs.vue'), meta: { title: '日志管理', permission: 'assistant.run' } },
]

const router = createRouter({ history: createWebHistory(), routes })

export function firstAllowedPath(): string {
  for (const r of routes) {
    const perm = r.meta?.permission as string | undefined
    if (perm && auth.can(perm)) return r.path
  }
  return '/no-access'
}

router.beforeEach(async (to) => {
  if (!auth.loaded) await auth.fetch()
  if (!to.meta.public && !auth.user) return '/login'
  if (to.path === '/login' && auth.user) return firstAllowedPath()
  const perm = to.meta.permission as string | undefined
  if (perm && !auth.can(perm) && to.path !== '/no-access') return firstAllowedPath()
})
export default router
