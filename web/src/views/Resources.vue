<script setup lang="ts">
import { ref, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../api/client'
import { auth } from '../store/auth'
const route = useRoute(); const router = useRouter()
const items = ref<any[]>([])
const types = ref<string[]>([])
const statuses = ref<string[]>([])
const departments = ref<string[]>([])
const q = ref(''); const type = ref(''); const status = ref(''); const department = ref('')
let qTimer:any = null
function onQInput(){ clearTimeout(qTimer); qTimer = setTimeout(applyFilters, 300) }
const flash = ref(''); const error = ref('')
const importErrors = ref<any[]>([])
const syncStatus = ref<any>(null); const hasSyncStatus = ref(false)
const file = ref<File|null>(null)

async function load(){
  q.value = String(route.query.q||''); type.value = String(route.query.type||'')
  status.value = String(route.query.status||''); department.value = String(route.query.department||'')
  const qs = new URLSearchParams()
  if(q.value) qs.set('q',q.value); if(type.value) qs.set('type',type.value)
  if(status.value) qs.set('status',status.value); if(department.value) qs.set('department',department.value)
  const d = await api.resources(qs.toString()?`?${qs.toString()}`:'')
  items.value=d.items; types.value=d.types; statuses.value=d.statuses; departments.value=d.departments
  syncStatus.value=d.syncStatus; hasSyncStatus.value=d.hasSyncStatus
}
function applyFilters(){
  const query:any = {}
  if(q.value) query.q=q.value; if(type.value) query.type=type.value
  if(status.value) query.status=status.value; if(department.value) query.department=department.value
  router.push({ path:'/resources', query })
}
async function doSync(){
  error.value=''; flash.value=''
  try { const d = await api.syncAliyun(); flash.value=d.message; await load() }
  catch(e:any){ error.value=e.message }
}
async function doImport(){
  if(!file.value) return
  error.value=''; flash.value=''; importErrors.value=[]
  try { const d = await api.importCSV(file.value); flash.value=`成功导入 ${d.count} 条资源`; file.value=null; await load() }
  catch(e:any){
    if (e.data?.errors) { error.value='导入失败，未写入任何数据。'; importErrors.value=e.data.errors }
    else { error.value = e.message }
  }
}
function exportHref(){
  const qs = new URLSearchParams()
  if(q.value) qs.set('q',q.value); if(type.value) qs.set('type',type.value)
  if(status.value) qs.set('status',status.value); if(department.value) qs.set('department',department.value)
  return api.exportUrl(qs.toString()?`?${qs.toString()}`:'')
}
onMounted(load)
watch(() => route.fullPath, load)
</script>
<template>
  <div class="page-head">
    <h1>资源台账</h1>
    <div class="actions">
      <template v-if="auth.user?.role!=='requester'">
        <a class="btn" href="/resources/new" @click.prevent="router.push('/resources/new')">新增资源</a>
        <a class="btn ghost" :href="api.importTemplateUrl()">下载导入模板</a>
        <form method="post" action="/sync/aliyun-ecs" style="display:inline" @submit.prevent="doSync">
          <button class="btn ghost" type="submit">同步阿里云ECS</button>
        </form>
      </template>
      <a class="btn ghost" :href="exportHref()">导出当前结果</a>
    </div>
  </div>
  <div v-if="flash" class="flash">{{flash}}</div>
  <div v-if="error" class="flash error">{{error}}</div>
  <table v-if="importErrors.length" class="logs">
    <thead><tr><th>行</th><th>名称</th><th>错误</th></tr></thead>
    <tbody><tr v-for="e in importErrors" :key="e.row"><td>{{e.row}}</td><td>{{e.name}}</td><td>{{(e.errors||[]).join('；')}}</td></tr></tbody>
  </table>

  <div v-if="auth.user?.role!=='requester'" class="sync-status">
    <strong>阿里云 ECS 同步：</strong>
    <template v-if="hasSyncStatus && syncStatus">
      <span>{{syncStatus.ok?'成功':'失败'}}</span>
      <span>· {{new Date(syncStatus.at||syncStatus.At).toLocaleString('sv-SE').replace('T',' ')}}</span>
      <span>· {{syncStatus.message||syncStatus.Message}}</span>
    </template>
    <span v-else>暂无同步记录</span>
  </div>

  <form id="filter" class="filters" method="get" action="/resources" @submit.prevent="applyFilters">
    <input name="q" v-model="q" placeholder="搜索 名称 / IP / 负责人 / 标签" @change="applyFilters" @input="onQInput">
    <select name="type" v-model="type" @change="applyFilters">
      <option value="">全部类型</option>
      <option v-for="t in types" :key="t" :value="t">{{t}}</option>
    </select>
    <select name="status" v-model="status" @change="applyFilters">
      <option value="">全部状态</option>
      <option v-for="s in statuses" :key="s" :value="s">{{s}}</option>
    </select>
    <select name="department" v-model="department" @change="applyFilters">
      <option value="">全部部门</option>
      <option v-for="d in departments" :key="d" :value="d">{{d}}</option>
    </select>
    <button type="submit">筛选</button>
    <a v-if="q||type||status||department" class="btn ghost" href="/resources" @click.prevent="router.push('/resources')">清除</a>
  </form>

  <form v-if="auth.user?.role!=='requester'" class="import" method="post" action="/import" enctype="multipart/form-data" @submit.prevent="doImport">
    <input type="file" name="file" accept=".csv" @change="(e:any)=>file=e.target.files[0]">
    <button type="submit">导入 CSV</button>
  </form>

  <table v-if="items.length">
    <thead><tr><th>名称</th><th>类型</th><th>状态</th><th>IP</th><th>负责人</th><th>部门</th><th>标签</th></tr></thead>
    <tbody>
      <tr v-for="r in items" :key="r.id">
        <td><a :href="`/resources/${r.id}`" @click.prevent="router.push(`/resources/${r.id}`)">{{r.name}}</a></td>
        <td>{{r.type}}</td>
        <td><span :class="['badge','status-'+r.status]">{{r.status}}</span></td>
        <td>{{r.ip||'—'}}</td>
        <td>{{r.owner}}</td>
        <td>{{r.department}}</td>
        <td><span v-for="t in (JSON.parse(r.tags||'[]')||[])" :key="t" class="tag">{{t}}</span></td>
      </tr>
    </tbody>
  </table>
  <p v-else class="empty">没有符合条件的资源。</p>
</template>
