<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { api, setCsrf, getCsrf } from '../api/client'
import { auth } from '../store/auth'
import { firstAllowedPath } from '../router'
const router = useRouter()
const username = ref('')
const password = ref('')
const error = ref('')
const loading = ref(false)
const lookAtForm = ref(false)
async function ensureCsrf(){
  if (getCsrf()) return
  try {
    await api.me()
  } catch (e: any) {
    if (e?.data?.csrf) setCsrf(e.data.csrf)
  }
}
async function submit(){
  error.value=''
  loading.value = true
  try {
    await ensureCsrf()
    await api.login(username.value, password.value)
    const d = await api.me(); auth.user = d.user; setCsrf(d.csrf); auth.loaded = true
    router.push(firstAllowedPath())
  } catch(e:any){ error.value = e.message || '登录失败' }
  finally { loading.value = false }
}
</script>
<template>
  <div class="login-page">
    <div class="login-brand">
      <p class="login-kicker">Omnix</p>
      <h1>运维管理平台</h1>
    </div>
    <section class="login-intro">
      <div class="gopher-wrap" :class="{ looking: lookAtForm }" aria-hidden="true">
        <svg class="gopher-scene" viewBox="0 0 320 180" role="img">
          <ellipse cx="160" cy="160" rx="135" ry="12" fill="#dbe4f0"/>

          <g class="gopher g1" transform="translate(18,16) scale(0.88)">
            <g class="g-body">
              <path d="M36 146 C34 122 40 102 70 100 C100 102 106 122 104 146 Z" fill="#6ad7e5"/>
              <path d="M48 146 C47 128 52 116 70 114 C88 116 93 128 92 146 Z" fill="#c9f2f7"/>
              <ellipse class="g-foot g-foot-l" cx="54" cy="148" rx="13" ry="7" fill="#f2d2b6"/>
              <ellipse class="g-foot g-foot-r" cx="86" cy="148" rx="13" ry="7" fill="#f2d2b6"/>
              <g class="g-head">
                <ellipse cx="31" cy="58" rx="7" ry="9" fill="#6ad7e5"/><ellipse cx="31" cy="58" rx="3.5" ry="5" fill="#c9f2f7"/>
                <ellipse cx="109" cy="58" rx="7" ry="9" fill="#6ad7e5"/><ellipse cx="109" cy="58" rx="3.5" ry="5" fill="#c9f2f7"/>
                <path d="M28 76 C28 42 44 28 70 26 C96 28 112 42 112 76 C112 104 96 118 70 120 C44 118 28 104 28 76 Z" fill="#6ad7e5"/>
                <ellipse cx="70" cy="90" rx="27" ry="18" fill="#f6dcc7"/>
                <ellipse cx="70" cy="84" rx="7" ry="5.5" fill="#2f2f2f"/>
                <circle cx="72.5" cy="82.5" r="1.2" fill="#6b6b6b"/>
                <g class="g-eyes">
                  <circle cx="54" cy="60" r="12" fill="#fff" stroke="#e6eef5" stroke-width="1"/>
                  <circle cx="86" cy="60" r="12" fill="#fff" stroke="#e6eef5" stroke-width="1"/>
                  <circle class="g-pupil g-pupil-l" cx="56" cy="62" r="5" fill="#1f1f1f"/>
                  <circle class="g-pupil g-pupil-r" cx="88" cy="62" r="5" fill="#1f1f1f"/>
                  <circle cx="58.5" cy="59.5" r="1.8" fill="#fff"/><circle cx="90.5" cy="59.5" r="1.8" fill="#fff"/>
                </g>
                <path d="M63 94 L63 104 L70 106 L77 104 L77 94 Z" fill="#fff"/>
                <line x1="70" y1="94" x2="70" y2="106" stroke="#d8d8d8" stroke-width="1"/>
                <path d="M60 101 Q70 112 80 101" fill="none" stroke="#7a4f43" stroke-width="2" stroke-linecap="round"/>
              </g>
              <ellipse class="g-hand g-hand-l" cx="42" cy="132" rx="9" ry="7" fill="#f2d2b6"/>
              <ellipse class="g-hand g-hand-r" cx="98" cy="132" rx="9" ry="7" fill="#f2d2b6"/>
            </g>
          </g>

          <g class="gopher g2" transform="translate(95,-4) scale(1.05)">
            <g class="g-body">
              <path d="M36 146 C34 122 40 102 70 100 C100 102 106 122 104 146 Z" fill="#6ad7e5"/>
              <path d="M48 146 C47 128 52 116 70 114 C88 116 93 128 92 146 Z" fill="#c9f2f7"/>
              <ellipse class="g-foot g-foot-l" cx="54" cy="148" rx="13" ry="7" fill="#f2d2b6"/>
              <ellipse class="g-foot g-foot-r" cx="86" cy="148" rx="13" ry="7" fill="#f2d2b6"/>
              <g class="g-head">
                <ellipse cx="31" cy="58" rx="7" ry="9" fill="#6ad7e5"/><ellipse cx="31" cy="58" rx="3.5" ry="5" fill="#c9f2f7"/>
                <ellipse cx="109" cy="58" rx="7" ry="9" fill="#6ad7e5"/><ellipse cx="109" cy="58" rx="3.5" ry="5" fill="#c9f2f7"/>
                <path d="M28 76 C28 42 44 28 70 26 C96 28 112 42 112 76 C112 104 96 118 70 120 C44 118 28 104 28 76 Z" fill="#6ad7e5"/>
                <ellipse cx="70" cy="90" rx="27" ry="18" fill="#f6dcc7"/>
                <ellipse cx="70" cy="84" rx="7" ry="5.5" fill="#2f2f2f"/>
                <circle cx="72.5" cy="82.5" r="1.2" fill="#6b6b6b"/>
                <g class="g-eyes">
                  <circle cx="54" cy="60" r="12" fill="#fff" stroke="#e6eef5" stroke-width="1"/>
                  <circle cx="86" cy="60" r="12" fill="#fff" stroke="#e6eef5" stroke-width="1"/>
                  <circle class="g-pupil g-pupil-l" cx="56" cy="62" r="5" fill="#1f1f1f"/>
                  <circle class="g-pupil g-pupil-r" cx="88" cy="62" r="5" fill="#1f1f1f"/>
                  <circle cx="58.5" cy="59.5" r="1.8" fill="#fff"/><circle cx="90.5" cy="59.5" r="1.8" fill="#fff"/>
                </g>
                <path d="M63 94 L63 104 L70 106 L77 104 L77 94 Z" fill="#fff"/>
                <line x1="70" y1="94" x2="70" y2="106" stroke="#d8d8d8" stroke-width="1"/>
                <path d="M60 101 Q70 112 80 101" fill="none" stroke="#7a4f43" stroke-width="2" stroke-linecap="round"/>
              </g>
              <ellipse class="g-hand g-hand-l" cx="42" cy="132" rx="9" ry="7" fill="#f2d2b6"/>
              <ellipse class="g-hand g-hand-r" cx="98" cy="132" rx="9" ry="7" fill="#f2d2b6"/>
            </g>
          </g>

          <g class="gopher g3" transform="translate(188,16) scale(0.88)">
            <g class="g-body">
              <path d="M36 146 C34 122 40 102 70 100 C100 102 106 122 104 146 Z" fill="#6ad7e5"/>
              <path d="M48 146 C47 128 52 116 70 114 C88 116 93 128 92 146 Z" fill="#c9f2f7"/>
              <ellipse class="g-foot g-foot-l" cx="54" cy="148" rx="13" ry="7" fill="#f2d2b6"/>
              <ellipse class="g-foot g-foot-r" cx="86" cy="148" rx="13" ry="7" fill="#f2d2b6"/>
              <g class="g-head">
                <ellipse cx="31" cy="58" rx="7" ry="9" fill="#6ad7e5"/><ellipse cx="31" cy="58" rx="3.5" ry="5" fill="#c9f2f7"/>
                <ellipse cx="109" cy="58" rx="7" ry="9" fill="#6ad7e5"/><ellipse cx="109" cy="58" rx="3.5" ry="5" fill="#c9f2f7"/>
                <path d="M28 76 C28 42 44 28 70 26 C96 28 112 42 112 76 C112 104 96 118 70 120 C44 118 28 104 28 76 Z" fill="#6ad7e5"/>
                <ellipse cx="70" cy="90" rx="27" ry="18" fill="#f6dcc7"/>
                <ellipse cx="70" cy="84" rx="7" ry="5.5" fill="#2f2f2f"/>
                <circle cx="72.5" cy="82.5" r="1.2" fill="#6b6b6b"/>
                <g class="g-eyes">
                  <circle cx="54" cy="60" r="12" fill="#fff" stroke="#e6eef5" stroke-width="1"/>
                  <circle cx="86" cy="60" r="12" fill="#fff" stroke="#e6eef5" stroke-width="1"/>
                  <circle class="g-pupil g-pupil-l" cx="56" cy="62" r="5" fill="#1f1f1f"/>
                  <circle class="g-pupil g-pupil-r" cx="88" cy="62" r="5" fill="#1f1f1f"/>
                  <circle cx="58.5" cy="59.5" r="1.8" fill="#fff"/><circle cx="90.5" cy="59.5" r="1.8" fill="#fff"/>
                </g>
                <path d="M63 94 L63 104 L70 106 L77 104 L77 94 Z" fill="#fff"/>
                <line x1="70" y1="94" x2="70" y2="106" stroke="#d8d8d8" stroke-width="1"/>
                <path d="M60 101 Q70 112 80 101" fill="none" stroke="#7a4f43" stroke-width="2" stroke-linecap="round"/>
              </g>
              <ellipse class="g-hand g-hand-l" cx="42" cy="132" rx="9" ry="7" fill="#f2d2b6"/>
              <ellipse class="g-hand g-hand-r" cx="98" cy="132" rx="9" ry="7" fill="#f2d2b6"/>
            </g>
          </g>
        </svg>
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
