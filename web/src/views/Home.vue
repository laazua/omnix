<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { api } from '../api/client'
import { auth } from '../store/auth'
import PageHeader from '../components/PageHeader.vue'
const router = useRouter()
const loading = ref(true)
const stats = ref({ resources: 0, users: 0 })
const error = ref('')

onMounted(async () => {
  try {
    if (auth.can('resource.list')) {
      const res = await api.resources('')
      const r = Array.isArray(res) ? res : (res?.items || [])
      stats.value.resources = r.length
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
    <PageHeader title="首页" desc="平台概览" />
    <p v-if="error" class="flash error">{{ error }}</p>
    <div class="home-stats">
      <div class="stat-card" role="button" tabindex="0" @click="router.push('/resources')" @keydown.enter="router.push('/resources')" @keydown.space.prevent="router.push('/resources')">
        <div class="stat-num">{{ loading ? '-' : stats.resources }}</div>
        <div class="stat-label">资源总数</div>
        <div class="stat-hint">查看资源列表 →</div>
      </div>
      <div class="stat-card" v-if="auth.can('system.users')" role="button" tabindex="0" @click="router.push('/users')" @keydown.enter="router.push('/users')" @keydown.space.prevent="router.push('/users')">
        <div class="stat-num">{{ loading ? '-' : stats.users }}</div>
        <div class="stat-label">用户总数</div>
        <div class="stat-hint">查看用户管理 →</div>
      </div>
    </div>
  </div>
</template>
