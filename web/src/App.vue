<script setup lang="ts">
import { auth } from './store/auth'
import { useRoute, useRouter } from 'vue-router'
const route = useRoute()
const router = useRouter()
async function doLogout(){ await auth.logout(); router.push('/login') }
</script>
<template>
  <header v-if="route.path !== '/login'" class="topbar">
    <a class="brand" href="/resources" @click.prevent="router.push('/resources')">Omnix 运维管理平台</a>
    <nav v-if="auth.user">
      <a href="/resources" @click.prevent="router.push('/resources')">资源</a>
      <a href="/tickets" @click.prevent="router.push('/tickets')">工单</a>
      <a v-if="auth.user.role==='admin'" href="/users" @click.prevent="router.push('/users')">用户</a>
      <a v-if="auth.user.role==='admin'" href="/cloud-accounts" @click.prevent="router.push('/cloud-accounts')">云账号</a>
      <span class="who">{{auth.user.username}} · {{auth.user.role==='admin'?'管理员':auth.user.role==='ops'?'运维':'申请人'}}</span>
      <a href="/logout" @click.prevent="doLogout">退出</a>
    </nav>
  </header>
  <main :class="{ 'main-login': route.path === '/login' }"><router-view /></main>
</template>
