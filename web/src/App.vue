<script setup lang="ts">
import { computed, ref, onMounted, onUnmounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { auth } from './store/auth'
import Icon from './components/Icon.vue'
import ToastHost from './components/ToastHost.vue'
import ConfirmDialog from './components/ConfirmDialog.vue'

const route = useRoute()
const router = useRouter()
const collapsed = ref(localStorage.getItem('omnix_sidebar') === '1')
function toggle() { collapsed.value = !collapsed.value; localStorage.setItem('omnix_sidebar', collapsed.value ? '1' : '0') }
const isFullscreen = ref(false)
const userMenuOpen = ref(false)
function syncFullscreen() { isFullscreen.value = !!document.fullscreenElement }
async function toggleFullscreen() {
  try {
    if (document.fullscreenElement) await document.exitFullscreen()
    else await document.documentElement.requestFullscreen()
  } catch { /* 浏览器拒绝时保持当前状态 */ }
}
function toggleUserMenu() { userMenuOpen.value = !userMenuOpen.value }
function closeUserMenu(e: MouseEvent) {
  const t = e.target as HTMLElement
  if (!t.closest('.user-menu')) userMenuOpen.value = false
}
const openGroups = ref<Record<string, boolean>>({ '首页': true, '系统管理': false, '资源管理': false, '发版管理': false, 'AI助手': false })
function toggleGroup(name: string) {
  const next = !openGroups.value[name]
  for (const k of Object.keys(openGroups.value)) openGroups.value[k] = false
  openGroups.value[name] = next
}
function isOpen(name: string) { return openGroups.value[name] === true }
async function doLogout(){ await auth.logout(); router.push('/login') }

type Item = { label: string; to: string; icon: string; permission: string }
type Group = { name: string; icon: string; permission: string; items: Item[] }
const groups = computed<Group[]>(() => {
  const defs: Group[] = [
    { name: '首页', icon: 'home', permission: 'home', items: [
      { label: '首页', to: '/home', icon: 'home', permission: 'home' },
    ] },
    { name: '系统管理', icon: 'setting', permission: 'system', items: [
      { label: '用户管理', to: '/users', icon: 'users', permission: 'system.users' },
      { label: '角色管理', to: '/roles', icon: 'role', permission: 'system.roles' },
      { label: '权限管理', to: '/permissions', icon: 'lock', permission: 'system.permissions' },
      { label: '认证管理', to: '/system/credentials', icon: 'key', permission: 'system.credentials' },
    ] },
    { name: '资源管理', icon: 'resource', permission: 'resource', items: [
      { label: '资源列表', to: '/resources', icon: 'resource', permission: 'resource.list' },
      { label: '工单', to: '/tickets', icon: 'ticket', permission: 'resource.tickets' },
      { label: '云账号', to: '/cloud-accounts', icon: 'cloud', permission: 'resource.cloud_accounts' },
    ] },
    { name: '发版管理', icon: 'pipeline', permission: 'release', items: [
      { label: '发布任务', to: '/pipelines', icon: 'pipeline', permission: 'release.tasks' },
      { label: '日志管理', to: '/pipeline-logs', icon: 'log', permission: 'release.logs' },
    ] },
    { name: 'AI助手', icon: 'ai', permission: 'assistant', items: [
      { label: 'AI诊断', to: '/assistant', icon: 'ai', permission: 'assistant' },
      { label: '日志管理', to: '/assistant/logs', icon: 'log', permission: 'assistant.run' },
    ] },
  ]
  return defs
    .map((g) => ({ ...g, items: g.items.filter((it) => auth.can(it.permission)) }))
    .filter((g) => auth.can(g.permission) || g.items.length > 0)
})

function active(to: string) {
  if (to === '/resources') return route.path === '/resources' || route.path.startsWith('/resources/')
  if (to === '/assistant') return route.path === '/assistant'
  return route.path === to || route.path.startsWith(to + '/')
}
const title = computed(() => (route.meta.title as string) || 'Omnix 运维管理平台')
const breadcrumbs = computed(() => {
  const t = (route.meta.title as string) || ''
  const p = route.path
  if (!t || p === '/home' || p === '/login') return [] as {label:string; to?:string}[]
  const group =
    p.startsWith('/users') || p.startsWith('/roles') || p.startsWith('/permissions') || p.startsWith('/system/') || p === '/pipeline-auth' ? '系统管理' :
    p.startsWith('/resources') || p.startsWith('/tickets') || p.startsWith('/cloud-accounts') ? '资源管理' :
    p.startsWith('/pipelines') || p.startsWith('/pipeline-logs') ? '发版管理' :
    p.startsWith('/assistant') ? 'AI助手' : ''
  const items: {label:string; to?:string}[] = []
  if (group) items.push({label: group})
  if (p.startsWith('/resources/') && p !== '/resources/new') items.push({label:'资源列表', to:'/resources'})
  if (p === '/resources/new') items.push({label:'资源列表', to:'/resources'})
  if (p.startsWith('/tickets/') && p !== '/tickets/new') items.push({label:'工单', to:'/tickets'})
  if (p === '/tickets/new') items.push({label:'工单', to:'/tickets'})
  items.push({label:t})
  return items
})
const roleLabels: Record<string, string> = { admin: '管理员', ops: '运维', requester: '申请人' }
const roleText = computed(() => (auth.user?.roles || [auth.user?.role || '']).filter(Boolean).map((r) => roleLabels[r] || r).join(' / '))
onMounted(() => { syncFullscreen(); document.addEventListener('fullscreenchange', syncFullscreen); document.addEventListener('click', closeUserMenu) })
onUnmounted(() => { document.removeEventListener('fullscreenchange', syncFullscreen); document.removeEventListener('click', closeUserMenu) })
</script>
<template>
  <div v-if="route.path !== '/login'" class="app-shell" :class="{ collapsed }">
    <aside class="sidebar">
      <div class="sidebar-brand">
        <a class="brand" href="/resources" @click.prevent="router.push('/resources')">
          <span class="brand-mark">O</span>
          <span v-if="!collapsed" class="brand-text">Omnix 运维管理平台</span>
        </a>
      </div>
      <nav class="sidebar-nav">
        <div v-for="g in groups" :key="g.name" class="nav-group" :class="{ 'is-open': isOpen(g.name), single: g.items.length===1 && g.items[0].to==='/home' }">
          <a v-if="g.items.length===1 && g.items[0].to==='/home'" class="nav-group-title nav-single" :class="{ active: active(g.items[0].to) }" :href="g.items[0].to" :title="g.name" @click.prevent="router.push(g.items[0].to)">
            <span class="nav-group-left"><Icon :name="g.icon" /><span class="nav-group-name">{{ g.name }}</span></span>
          </a>
          <template v-else>
            <div class="nav-group-title" :title="g.name" @click="!collapsed && toggleGroup(g.name)">
              <span class="nav-group-left"><Icon :name="g.icon" /><span class="nav-group-name">{{ g.name }}</span></span>
              <span class="nav-arrow">{{ isOpen(g.name) ? '▾' : '▸' }}</span>
            </div>
            <div class="nav-items">
              <div v-if="collapsed" class="flyout-title">{{ g.name }}</div>
              <a v-for="it in g.items" :key="it.to" class="nav-item" :class="{ active: active(it.to) }" :href="it.to" :title="it.label" @click.prevent="router.push(it.to)">
                <Icon :name="it.icon" />
                <span class="nav-label">{{ it.label }}</span>
              </a>
            </div>
          </template>
        </div>
      </nav>
    </aside>
    <div class="app-body">
      <header class="app-header">
        <div class="header-left">
          <button class="collapse-btn" type="button" @click="toggle" :title="collapsed ? '展开菜单' : '收起菜单'">
            <span class="hamburger"><i></i><i></i><i></i></span>
          </button>
          <span class="page-title">{{ title }}</span>
        </div>
        <div class="header-right" v-if="auth.user">
          <button class="btn ghost header-btn" type="button" @click="toggleFullscreen" :title="isFullscreen ? '退出全屏' : '全屏'">{{ isFullscreen ? '退出全屏' : '全屏' }}</button>
          <div class="user-menu">
            <button class="user-menu-btn" type="button" @click.stop="toggleUserMenu" :title="auth.user.username">
              <span class="user-avatar">{{ (auth.user.username || 'U').slice(0,1).toUpperCase() }}</span>
              <span class="user-name">{{ auth.user.username }}</span>
              <span class="user-caret">▾</span>
            </button>
            <div v-if="userMenuOpen" class="user-dropdown">
              <div class="user-dropdown-meta">
                <div class="user-dropdown-name">{{ auth.user.username }}</div>
                <div class="user-dropdown-role">{{ roleText }}</div>
              </div>
              <a class="user-dropdown-item danger-link" href="/logout" @click.prevent="doLogout">退出登录</a>
            </div>
          </div>
        </div>
      </header>
      <main class="app-main">
        <div v-if="breadcrumbs.length" class="breadcrumb" aria-label="breadcrumb">
          <template v-for="(b,i) in breadcrumbs" :key="i">
            <a v-if="b.to && i < breadcrumbs.length-1" :href="b.to" @click.prevent="router.push(b.to)">{{ b.label }}</a>
            <span v-else>{{ b.label }}</span>
            <span v-if="i < breadcrumbs.length-1">/</span>
          </template>
        </div>
        <router-view />
      </main>
    </div>
  </div>
  <main v-else class="main-login"><router-view /></main>
  <ToastHost />
  <ConfirmDialog />
</template>
