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
const gophers = [
  { cls: 'g1', delay: '0s' },
  { cls: 'g2', delay: '.25s' },
  { cls: 'g3', delay: '.5s' },
]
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
      <div class="gopher-wrap" :class="{ looking: lookAtForm }" aria-hidden="true">
        <div class="gopher-row">
          <svg v-for="g in gophers" :key="g.cls" class="gopher" :class="g.cls" :style="{ animationDelay: g.delay }" viewBox="0 0 160 180" role="img">
            <g class="g-body">
              <ellipse cx="80" cy="160" rx="48" ry="10" fill="#cfd9e6"/>
              <path d="M45 150 C45 118 52 98 80 98 C108 98 115 118 115 150 Z" fill="#79d0e0"/>
              <path d="M58 150 C58 128 62 114 80 114 C98 114 102 128 102 150 Z" fill="#bfeaf1"/>
              <ellipse class="g-foot g-foot-l" cx="62" cy="152" rx="14" ry="8" fill="#f2c9a0"/>
              <ellipse class="g-foot g-foot-r" cx="98" cy="152" rx="14" ry="8" fill="#f2c9a0"/>
              <g class="g-head">
                <ellipse cx="38" cy="66" rx="8" ry="10" fill="#79d0e0"/>
                <ellipse cx="38" cy="66" rx="4" ry="6" fill="#bfeaf1"/>
                <ellipse cx="122" cy="66" rx="8" ry="10" fill="#79d0e0"/>
                <ellipse cx="122" cy="66" rx="4" ry="6" fill="#bfeaf1"/>
                <ellipse cx="80" cy="74" rx="46" ry="40" fill="#79d0e0"/>
                <ellipse cx="80" cy="92" rx="30" ry="20" fill="#f6d7bd"/>
                <ellipse cx="80" cy="82" rx="8" ry="6" fill="#3b3b3b"/>
                <g class="g-eyes">
                  <circle cx="62" cy="60" r="11" fill="#fff"/>
                  <circle cx="98" cy="60" r="11" fill="#fff"/>
                  <circle class="g-pupil g-pupil-l" cx="64" cy="62" r="4.5" fill="#2f2f2f"/>
                  <circle class="g-pupil g-pupil-r" cx="100" cy="62" r="4.5" fill="#2f2f2f"/>
                  <circle cx="66" cy="60" r="1.6" fill="#fff"/>
                  <circle cx="102" cy="60" r="1.6" fill="#fff"/>
                </g>
                <rect x="73" y="96" width="6" height="10" rx="1.5" fill="#fff"/>
                <rect x="81" y="96" width="6" height="10" rx="1.5" fill="#fff"/>
                <path d="M68 102 Q80 110 92 102" fill="none" stroke="#8a5a4a" stroke-width="2" stroke-linecap="round"/>
              </g>
              <ellipse class="g-hand g-hand-l" cx="48" cy="124" rx="10" ry="7" fill="#f2c9a0"/>
              <ellipse class="g-hand g-hand-r" cx="112" cy="124" rx="10" ry="7" fill="#f2c9a0"/>
            </g>
          </svg>
        </div>
        <p class="hamster-tip">{{ lookAtForm ? '三只 Gopher 都在看你输入！' : 'Gopher 值班中' }}</p>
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
