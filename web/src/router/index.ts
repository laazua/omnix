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

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/login', component: Login, meta: { public: true } },
    { path: '/', redirect: '/resources' },
    { path: '/resources', component: Resources },
    { path: '/resources/new', component: ResourceForm },
    { path: '/resources/:id', component: ResourceDetail },
    { path: '/resources/:id/edit', component: ResourceForm },
    { path: '/tickets', component: Tickets },
    { path: '/tickets/new', component: TicketForm },
    { path: '/tickets/:id', component: TicketDetail },
    { path: '/users', component: Users },
    { path: '/cloud-accounts', component: CloudAccounts },
  ]
})

router.beforeEach(async (to) => {
  if (!auth.loaded) await auth.fetch()
  if (!to.meta.public && !auth.user) return '/login'
  if (to.path === '/login' && auth.user) return '/resources'
})
export default router
