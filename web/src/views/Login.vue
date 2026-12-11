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
const lookAtForm = ref(false)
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
      <div class="hamster-wrap" :class="{ looking: lookAtForm }" aria-hidden="true">
        <svg class="hamster" viewBox="0 0 220 180" role="img">
          <defs>
            <linearGradient id="fur" x1="0" x2="0" y1="0" y2="1">
              <stop offset="0%" stop-color="#f6c98a"/>
              <stop offset="100%" stop-color="#e8a85a"/>
            </linearGradient>
          </defs>
          <ellipse cx="110" cy="150" rx="72" ry="16" fill="#dbe4f0"/>
          <g class="hamster-body">
            <circle cx="58" cy="72" r="18" fill="#f3b7a6"/>
            <circle cx="162" cy="72" r="18" fill="#f3b7a6"/>
            <ellipse cx="110" cy="98" rx="62" ry="52" fill="url(#fur)"/>
            <ellipse cx="110" cy="112" rx="40" ry="34" fill="#fff2dc"/>
            <circle cx="86" cy="90" r="8" fill="#fff"/>
            <circle cx="134" cy="90" r="8" fill="#fff"/>
            <g class="hamster-eyes">
              <circle class="pupil pupil-l" cx="88" cy="92" r="3.8" fill="#2f2a28"/>
              <circle class="pupil pupil-r" cx="136" cy="92" r="3.8" fill="#2f2a28"/>
              <circle cx="89.5" cy="90.5" r="1.2" fill="#fff"/>
              <circle cx="137.5" cy="90.5" r="1.2" fill="#fff"/>
            </g>
            <ellipse cx="110" cy="106" rx="5.5" ry="4.2" fill="#f09a8f"/>
            <path d="M104 114 Q110 120 116 114" fill="none" stroke="#8a5a44" stroke-width="2.2" stroke-linecap="round"/>
            <circle cx="76" cy="108" r="5" fill="#f5b9b1" opacity=".8"/>
            <circle cx="144" cy="108" r="5" fill="#f5b9b1" opacity=".8"/>
            <ellipse class="paw paw-l" cx="82" cy="142" rx="14" ry="10" fill="#f2bd7d"/>
            <ellipse class="paw paw-r" cx="138" cy="142" rx="14" ry="10" fill="#f2bd7d"/>
            <path class="spark s1" d="M28 38 l4 8 8 4-8 4-4 8-4-8-8-4 8-4z" fill="#ffd98a"/>
            <path class="spark s2" d="M188 30 l3 6 6 3-6 3-3 6-3-6-6-3 6-3z" fill="#ffd98a"/>
          </g>
        </svg>
        <p class="hamster-tip">{{ lookAtForm ? '小仓鼠在看你输入呢~' : '小仓鼠在值班中' }}</p>
      </div>
      <ul class="login-points">
        <li><strong>资源台账</strong><span>统一登记与查询资源信息、状态与归属</span></li>
        <li><strong>云同步</strong><span>对接多云账号，自动同步云资源数据</span></li>
        <li><strong>到期提醒</strong><span>按到期时间汇总提醒，降低遗漏风险</span></li>
        <li><strong>工单流转</strong><span>申请、审批与回收流程留痕可追踪</span></li>
      </ul>
    </section>
    <section class="login-panel card" @mouseenter="lookAtForm = true" @mouseleave="lookAtForm = false">
      <h2>登录</h2>
      <p class="muted login-sub">使用管理员分配的账号登录系统</p>
      <p v-if="error" class="flash error">{{error}}</p>
      <form class="login-form" @submit.prevent="submit" @focusin="lookAtForm = true" @focusout="lookAtForm = false">
        <label>用户名<input name="username" v-model="username" autocomplete="username" required></label>
        <label>密码<input name="password" type="password" v-model="password" autocomplete="current-password" required></label>
        <button type="submit" :disabled="loading">{{ loading ? '登录中...' : '登录' }}</button>
      </form>
    </section>
  </div>
</template>
