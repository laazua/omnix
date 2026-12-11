<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { api, setCsrf } from '../api/client'
import { auth } from '../store/auth'
const router = useRouter()
const username = ref('')
const password = ref('')
const error = ref('')
const loading = ref(false)
async function submit(){
  error.value=''
  loading.value = true
  try {
    await api.login(username.value, password.value)
    const d = await api.me(); auth.user = d.user; setCsrf(d.csrf); auth.loaded = true
    router.push('/resources')
  } catch(e:any){ error.value = e.message || '登录失败' }
  finally { loading.value = false }
}
</script>
<template>
  <div class="login-page">
    <section class="login-intro">
      <p class="login-kicker">Omnix</p>
      <h1>运维管理平台</h1>
      <p class="login-desc">统一管理物理服务器、云主机与数据库资源，让资产状态、归属与成本一目了然。</p>
      <ul class="login-points">
        <li><strong>资源台账</strong><span>统一登记与查询资源信息、状态与归属</span></li>
        <li><strong>云同步</strong><span>对接多云账号，自动同步云资源数据</span></li>
        <li><strong>到期提醒</strong><span>按到期时间汇总提醒，降低遗漏风险</span></li>
        <li><strong>工单流转</strong><span>申请、审批与回收流程留痕可追踪</span></li>
      </ul>
    </section>
    <section class="login-panel card">
      <h2>登录</h2>
      <p class="muted login-sub">使用管理员分配的账号登录系统</p>
      <p v-if="error" class="flash error">{{error}}</p>
      <form class="login-form" @submit.prevent="submit">
        <label>用户名<input name="username" v-model="username" autocomplete="username" required></label>
        <label>密码<input name="password" type="password" v-model="password" autocomplete="current-password" required></label>
        <button type="submit" :disabled="loading">{{ loading ? '登录中...' : '登录' }}</button>
      </form>
    </section>
  </div>
</template>
