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

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/login', component: Login, meta: { public: true, title: '登录' } },
    { path: '/', redirect: '/home' },
    { path: '/home', component: Home, meta: { title: '首页' } },
    { path: '/resources', component: Resources, meta: { title: '资源列表' } },
    { path: '/resources/new', component: ResourceForm, meta: { title: '新增资源' } },
    { path: '/resources/:id', component: ResourceDetail, meta: { title: '资源详情' } },
    { path: '/resources/:id/edit', component: ResourceForm, meta: { title: '编辑资源' } },
    { path: '/tickets', component: Tickets, meta: { title: '工单' } },
    { path: '/tickets/new', component: TicketForm, meta: { title: '新建工单' } },
    { path: '/tickets/:id', component: TicketDetail, meta: { title: '工单详情' } },
    { path: '/users', component: Users, meta: { title: '用户管理' } },
    { path: '/cloud-accounts', component: CloudAccounts, meta: { title: '云账号' } },
    { path: '/roles', component: Placeholder, props: { title: '角色管理', desc: '角色管理功能规划中，即将上线。' }, meta: { title: '角色管理' } },
    { path: '/permissions', component: Placeholder, props: { title: '权限管理', desc: '权限管理功能规划中，即将上线。' }, meta: { title: '权限管理' } },
    { path: '/pipelines', component: Placeholder, props: { title: '发布任务', desc: '流水线/发布任务功能规划中，即将上线。' }, meta: { title: '发布任务' } },
    { path: '/pipeline-logs', component: Placeholder, props: { title: '日志管理', desc: '流水线日志管理功能规划中，即将上线。' }, meta: { title: '日志管理' } },
    { path: '/pipeline-auth', component: Placeholder, props: { title: '认证管理', desc: '流水线认证管理功能规划中，即将上线。' }, meta: { title: '认证管理' } },
    { path: '/assistant', component: Placeholder, props: { title: 'AI助手', desc: 'AI助手功能规划中，即将上线。' }, meta: { title: 'AI助手' } },
  ]
})

router.beforeEach(async (to) => {
  if (!auth.loaded) await auth.fetch()
  if (!to.meta.public && !auth.user) return '/login'
  if (to.path === '/login' && auth.user) return '/resources'
})
export default router
