<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { api } from '../api/client'
const users=ref<any[]>([]); const roles=ref<string[]>([])
const username=ref(''); const password=ref(''); const role=ref('requester')
const error=ref(''); const flash=ref('')
async function load(){ const d=await api.users(); users.value=d.items||[]; roles.value=d.roles||['admin','ops','requester'] }
async function create(){
  error.value=''; flash.value=''
  try { await api.createUser({username:username.value,password:password.value,role:role.value}); flash.value='已创建'; username.value=''; password.value=''; await load() }
  catch(e:any){ error.value=e.message }
}
onMounted(load)
</script>
<template>
  <h1>用户管理</h1>
  <div v-if="flash" class="flash">{{flash}}</div>
  <div v-if="error" class="flash error">{{error}}</div>
  <form action="/users" method="post" @submit.prevent="create">
    <label>用户名<input name="username" v-model="username" required></label>
    <label>密码<input name="password" type="password" v-model="password" required></label>
    <label>角色<select name="role" v-model="role"><option value="admin">管理员</option><option value="ops">运维</option><option value="requester">申请人</option></select></label>
    <button type="submit">创建</button>
  </form>
  <table>
    <thead><tr><th>用户名</th><th>角色</th></tr></thead>
    <tbody>
      <tr v-for="u in users" :key="u.username"><td>{{u.username}}</td><td>{{u.role==='admin'?'管理员':u.role==='ops'?'运维':'申请人'}}</td></tr>
    </tbody>
  </table>
</template>
