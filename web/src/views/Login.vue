<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { api, setCsrf } from '../api/client'
import { auth } from '../store/auth'
const router = useRouter()
const username = ref('')
const password = ref('')
const error = ref('')
async function submit(){
  error.value=''
  try {
    await api.login(username.value, password.value)
    const d = await api.me(); auth.user = d.user; setCsrf(d.csrf); auth.loaded = true
    router.push('/resources')
  } catch(e:any){ error.value = e.message || '登录失败' }
}
</script>
<template>
  <h1>登录</h1>
  <p v-if="error" class="flash error">{{error}}</p>
  <form @submit.prevent="submit">
    <label>用户名<input name="username" v-model="username"></label>
    <label>密码<input name="password" type="password" v-model="password"></label>
    <button type="submit">登录</button>
  </form>
</template>
