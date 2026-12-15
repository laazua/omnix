<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { api } from '../api/client'
import { auth } from '../store/auth'
import PageHeader from '../components/PageHeader.vue'
import EmptyState from '../components/EmptyState.vue'
import LoadingBlock from '../components/LoadingBlock.vue'
const router = useRouter()
const loading = ref(true)
const stats = ref({ resources: 0, tickets: 0, users: 0 })
const recentTickets = ref<any[]>([])
const error = ref('')

onMounted(async () => {
  try {
    if (auth.can('resource.list')) {
      const res = await api.resources('')
      const r = Array.isArray(res) ? res : (res?.items || [])
      stats.value.resources = r.length
    }
    if (auth.can('resource.tickets')) {
      const tickets = await api.tickets('')
      const t = Array.isArray(tickets) ? tickets : (tickets?.items || [])
      stats.value.tickets = t.length
      recentTickets.value = t.slice(0, 5)
    }
    if (auth.can('system.users')) {
      try { const u = await api.users(); stats.value.users = Array.isArray(u) ? u.length : (u?.items?.length || 0) } catch {}
    }
  } catch (e:any) { error.value = e.message || '加载失败' }
  finally { loading.value = false }
})
</script>
<template>
  <div>
    <PageHeader title="首页" desc="平台概览与最近活动" />
    <p v-if="error" class="flash error">{{ error }}</p>
    <div class="home-stats">
      <div class="stat-card" @click="router.push('/resources')">
        <div class="stat-num">{{ stats.resources }}</div>
        <div class="stat-label">资源总数</div>
        <div class="stat-hint">查看资源列表 →</div>
      </div>
      <div class="stat-card" @click="router.push('/tickets')">
        <div class="stat-num">{{ stats.tickets }}</div>
        <div class="stat-label">工单总数</div>
        <div class="stat-hint">查看工单 →</div>
      </div>
      <div class="stat-card" v-if="auth.can('system.users')" @click="router.push('/users')">
        <div class="stat-num">{{ stats.users }}</div>
        <div class="stat-label">用户总数</div>
        <div class="stat-hint">查看用户管理 →</div>
      </div>
    </div>

    <h2>最近活动</h2>
    <LoadingBlock v-if="loading" />
    <table v-else-if="recentTickets.length">
      <thead><tr><th>标题</th><th>类型</th><th>状态</th><th>申请人</th><th>创建时间</th></tr></thead>
      <tbody>
        <tr v-for="t in recentTickets" :key="t.id" style="cursor:pointer" @click="router.push('/tickets/'+t.id)">
          <td>{{ t.title || ('#'+t.id) }}</td>
          <td>{{ t.type }}</td>
          <td><span class="badge" :class="'status-'+t.status">{{ t.status }}</span></td>
          <td>{{ t.requester }}</td>
          <td class="small">{{ t.created_at || '' }}</td>
        </tr>
      </tbody>
    </table>
    <EmptyState v-else title="暂无活动记录" desc="最近工单活动会显示在这里。" />
  </div>
</template>
