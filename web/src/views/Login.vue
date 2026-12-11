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
      <div class="hamster-wrap" :class="{ looking: lookAtForm }" aria-hidden="true">
        <svg class="hamster" viewBox="0 0 220 180" role="img">
          <defs>
            <linearGradient id="fur" x1="0" x2="0" y1="0" y2="1">
              <stop offset="0%" stop-color="#f6c98a"/>
              <stop offset="100%" stop-color="#e8a85a"/>
            </linearGradient>
          </defs>
          <ellipse cx="110" cy="154" rx="76" ry="16" fill="#dbe4f0"/>
          <g class="hamster-body">
            <ellipse class="paw paw-l" cx="82" cy="146" rx="15" ry="10" fill="#f2bd7d"/>
            <ellipse class="paw paw-r" cx="138" cy="146" rx="15" ry="10" fill="#f2bd7d"/>
            <ellipse cx="110" cy="118" rx="58" ry="34" fill="url(#fur)"/>
            <ellipse cx="110" cy="126" rx="36" ry="24" fill="#fff2dc"/>
            <g class="hamster-head">
              <circle cx="58" cy="72" r="18" fill="#f3b7a6"/>
              <circle cx="162" cy="72" r="18" fill="#f3b7a6"/>
              <ellipse cx="110" cy="94" rx="60" ry="50" fill="url(#fur)"/>
              <ellipse cx="110" cy="108" rx="38" ry="32" fill="#fff2dc"/>
              <g class="hamster-face">
                <circle cx="86" cy="88" r="9" fill="#fff"/>
                <circle cx="134" cy="88" r="9" fill="#fff"/>
                <g class="hamster-eyes">
                  <circle class="pupil pupil-l" cx="88" cy="90" r="4.2" fill="#2f2a28"/>
                  <circle class="pupil pupil-r" cx="136" cy="90" r="4.2" fill="#2f2a28"/>
                  <circle cx="90" cy="88" r="1.4" fill="#fff"/>
                  <circle cx="138" cy="88" r="1.4" fill="#fff"/>
                </g>
                <ellipse cx="110" cy="104" rx="5.5" ry="4.2" fill="#f09a8f"/>
                <path d="M104 112 Q110 118 116 112" fill="none" stroke="#8a5a44" stroke-width="2.2" stroke-linecap="round"/>
                <circle cx="74" cy="104" r="6" fill="#f5b9b1" opacity=".85"/>
                <circle cx="146" cy="104" r="6" fill="#f5b9b1" opacity=".85"/>
                <path class="whisker w1" d="M52 96 L72 100" stroke="#8a6a5a" stroke-width="1.4" stroke-linecap="round"/>
                <path class="whisker w2" d="M52 106 L72 104" stroke="#8a6a5a" stroke-width="1.4" stroke-linecap="round"/>
                <path class="whisker w3" d="M168 96 L148 100" stroke="#8a6a5a" stroke-width="1.4" stroke-linecap="round"/>
                <path class="whisker w4" d="M168 106 L148 104" stroke="#8a6a5a" stroke-width="1.4" stroke-linecap="round"/>
              </g>
            </g>
            <path class="spark s1" d="M24 34 l4 8 8 4-8 4-4 8-4-8-8-4 8-4z" fill="#ffd98a"/>
            <path class="spark s2" d="M192 28 l3 6 6 3-6 3-3 6-3-6-6-3 6-3z" fill="#ffd98a"/>
          </g>
        </svg>
        <p class="hamster-tip">{{ lookAtForm ? '小仓鼠伸长脖子看你输入呢！' : '小仓鼠在值班中' }}</p>
      </div>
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
