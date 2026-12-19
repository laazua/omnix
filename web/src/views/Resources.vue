<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../api/client'
import { auth } from '../store/auth'
import PageHeader from '../components/PageHeader.vue'
import EmptyState from '../components/EmptyState.vue'
import LoadingBlock from '../components/LoadingBlock.vue'
import Pager from '../components/Pager.vue'
const route = useRoute(); const router = useRouter()
const items = ref<any[]>([])
const types = ref<string[]>([])
const statuses = ref<string[]>([])
const departments = ref<string[]>([])
const q = ref(''); const type = ref(''); const status = ref(''); const department = ref('')
const holding = ref('current'); const expiring = ref('')
let qTimer:any = null
function onQInput(){ clearTimeout(qTimer); qTimer = setTimeout(applyFilters, 300) }
const flash = ref(''); const pageError = ref('')
const importErrors = ref<any[]>([]); const importError = ref('')
const syncStatus = ref<any>(null); const hasSyncStatus = ref(false)
const file = ref<File|null>(null)
const moreMenu = ref<HTMLDetailsElement|null>(null)
const importDialog = ref<HTMLDialogElement|null>(null)
const importForm = ref<HTMLFormElement|null>(null)
const syncDialog = ref<HTMLDialogElement|null>(null)
const cloudAccounts = ref<any[]>([])
const syncAccountID = ref<number>(0)
const syncLoading = ref(false)
const loading = ref(false)
const page = ref(1)
const pageSize = ref(10)
const pagedItems = computed(() => items.value.slice((page.value-1)*pageSize.value, page.value*pageSize.value))

async function load(){
  loading.value = true
  try {
    q.value = String(route.query.q||''); type.value = String(route.query.type||'')
    status.value = String(route.query.status||''); department.value = String(route.query.department||'')
    holding.value = String(route.query.holding||'current'); expiring.value = String(route.query.expiring||'')
    const qs = new URLSearchParams()
    if(q.value) qs.set('q',q.value); if(type.value) qs.set('type',type.value)
    if(status.value) qs.set('status',status.value); if(department.value) qs.set('department',department.value)
    if(holding.value) qs.set('holding',holding.value); if(expiring.value) qs.set('expiring',expiring.value)
    const d = await api.resources(qs.toString()?`?${qs.toString()}`:'')
    items.value=d.items; types.value=d.types; statuses.value=d.statuses; departments.value=d.departments
    syncStatus.value=d.syncStatus; hasSyncStatus.value=d.hasSyncStatus
  } finally { loading.value = false }
}
function applyFilters(){
  const query:any = {}
  if(q.value) query.q=q.value; if(type.value) query.type=type.value
  if(status.value) query.status=status.value; if(department.value) query.department=department.value
  if(holding.value && holding.value!=='current') query.holding=holding.value
  if(expiring.value) query.expiring=expiring.value
  router.push({ path:'/resources', query })
}
function closeMoreMenu(){ if(moreMenu.value) moreMenu.value.open = false }
async function openSync(){
  closeMoreMenu()
  pageError.value=''; flash.value=''
  syncAccountID.value = 0
  if (auth.can('resource.cloud_accounts')) {
    try { const d = await api.cloudAccounts(); cloudAccounts.value = (d.items || []).filter((a:any)=>a.enabled) }
    catch { cloudAccounts.value = [] }
  } else {
    cloudAccounts.value = []
  }
  syncDialog.value?.showModal()
}
function closeSync(){ syncDialog.value?.close() }
async function doSync(){
  pageError.value=''; flash.value=''; syncLoading.value=true
  try {
    const d = await api.syncAliyun(syncAccountID.value || undefined)
    if (d.ok) { flash.value=d.message } else { pageError.value=d.message }
    closeSync(); await load()
  }
  catch(e:any){ pageError.value=e.message }
  finally { syncLoading.value=false }
}
const importWarnings = ref<string[]>([])
function openImport(){
  closeMoreMenu()
  importError.value=''; importErrors.value=[]; file.value=null
  importForm.value?.reset()
  importDialog.value?.showModal()
}
function closeImport(){ importDialog.value?.close() }
async function doImport(){
  if(!file.value) return
  flash.value=''; importError.value=''; importErrors.value=[]; importWarnings.value=[]
  try {
    const d = await api.importCSV(file.value)
    flash.value=`成功导入 ${d.count} 条资源`
    importWarnings.value=d.warnings||[]
    file.value=null; closeImport(); await load()
  }
  catch(e:any){
    if (e.data?.errors) { importError.value='导入失败，未写入任何数据。'; importErrors.value=e.data.errors }
    else { importError.value = e.message }
  }
}
function exportHref(){
  const qs = new URLSearchParams()
  if(q.value) qs.set('q',q.value); if(type.value) qs.set('type',type.value)
  if(status.value) qs.set('status',status.value); if(department.value) qs.set('department',department.value)
  if(holding.value) qs.set('holding',holding.value); if(expiring.value) qs.set('expiring',expiring.value)
  return api.exportUrl(qs.toString()?`?${qs.toString()}`:'')
}
function expiryState(r:any){
  if(r.released_at) return ''
  if(!r.expires_on) return ''
  const today = new Date().toISOString().slice(0,10)
  if(r.expires_on < today) return 'expired'
  const d = (new Date(r.expires_on+'T00:00:00Z').getTime() - new Date(today+'T00:00:00Z').getTime())/86400000
  if(d <= 30) return 'soon'
  return ''
}
function costText(r:any){
  if(!r.cost_amount) return '—'
  return `${r.cost_amount} ${r.currency||'CNY'}${r.billing_cycle?'/'+r.billing_cycle:''}`
}
onMounted(load)
watch(() => route.fullPath, () => { page.value = 1; load() })
</script>
<template>
  <PageHeader title="资源台账" desc="统一管理云资源与自建资源，支持筛选、导入与同步。">
    <template #actions>
      <template v-if="auth.can('resource.manage')">
        <a class="btn" href="/resources/new" @click.prevent="router.push('/resources/new')">新增资源</a>
        <details ref="moreMenu" class="more-menu">
          <summary class="btn ghost">更多</summary>
          <div class="more-items">
            <button type="button" @click="openImport">导入 CSV</button>
            <button type="button" @click="openSync">同步云资源</button>
          </div>
        </details>
      </template>
      <a class="btn ghost" :href="exportHref()">导出当前结果</a>
    </template>
  </PageHeader>
  <div v-if="flash" class="flash">{{flash}}</div>
  <div v-if="importWarnings.length" class="flash">提示：{{importWarnings.join('；')}}</div>
  <div v-if="pageError" class="flash error">{{pageError}}</div>

  <p v-if="auth.can('resource.manage')" class="sync-line" :title="hasSyncStatus && syncStatus ? (syncStatus.message||syncStatus.Message) : ''">
    <span>最近同步：</span>
    <template v-if="hasSyncStatus && syncStatus">
      <span :class="syncStatus.ok?'ok':'error'">{{syncStatus.ok?'成功':'失败'}}</span>
      <span>· {{new Date(syncStatus.at||syncStatus.At).toLocaleString('sv-SE').replace('T',' ')}}</span>
      <span class="sync-msg">· {{syncStatus.message||syncStatus.Message}}</span>
    </template>
    <span v-else>暂无同步记录</span>
  </p>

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
    <select name="holding" v-model="holding" @change="applyFilters">
      <option value="current">当前持有</option>
      <option value="all">含历史</option>
      <option value="released">仅历史</option>
    </select>
    <select name="expiring" v-model="expiring" @change="applyFilters">
      <option value="">全部到期</option>
      <option value="30">30天内到期</option>
    </select>
    <button type="submit">筛选</button>
    <a v-if="q||type||status||department||holding!=='current'||expiring" class="btn ghost" href="/resources" @click.prevent="router.push('/resources')">清除</a>
  </form>

  <LoadingBlock v-if="loading" text="加载资源列表..." />
  <EmptyState v-else-if="!items.length" title="没有符合条件的资源" desc="可调整筛选条件，或新增/导入资源。" />
  <div v-else class="table-wrap">
    <table>
      <thead><tr><th>名称</th><th>类型</th><th>状态</th><th>IP</th><th>负责人</th><th>部门</th><th>到期</th><th>成本</th><th>标签</th></tr></thead>
      <tbody>
        <tr v-for="r in pagedItems" :key="r.id" :class="['row-'+(expiryState(r)||'normal')]">
          <td>
            <a :href="`/resources/${r.id}`" @click.prevent="router.push(`/resources/${r.id}`)">{{r.name}}</a>
            <div v-if="r.released_at" class="muted small">已退出持有</div>
          </td>
          <td>{{r.type}}</td>
          <td><span :class="['badge','status-'+r.status]">{{r.status}}</span></td>
          <td>{{r.ip||'—'}}</td>
          <td>{{r.owner}}</td>
          <td>{{r.department}}</td>
          <td>
            <span v-if="r.expires_on" :class="['badge', expiryState(r)==='expired'?'expiry-expired':expiryState(r)==='soon'?'expiry-soon':'expiry-ok']">
              {{r.expires_on}}{{expiryState(r)==='expired'?' 已过期':expiryState(r)==='soon'?' 即将到期':''}}
            </span>
            <span v-else>—</span>
          </td>
          <td>{{costText(r)}}</td>
          <td><span v-for="t in (JSON.parse(r.tags||'[]')||[])" :key="t" class="tag">{{t}}</span></td>
        </tr>
      </tbody>
    </table>
  </div>
  <Pager v-if="items.length > 0" :total="items.length" v-model:page="page" v-model:pageSize="pageSize" />

  <dialog ref="importDialog" class="import-dialog">
    <h2>导入 CSV</h2>
    <p class="muted">选择合法列头的 CSV 文件导入；文件有误时不会写入任何数据。</p>
    <form ref="importForm" class="import-form" @submit.prevent="doImport">
      <input type="file" name="file" accept=".csv" @change="(e:any)=>file=e.target.files[0]">
      <div class="dialog-actions">
        <button type="submit" :disabled="!file">确认导入</button>
        <button type="button" class="btn ghost" @click="closeImport">取消</button>
      </div>
    </form>
    <div v-if="importError" class="flash error">{{importError}}</div>
    <table v-if="importErrors.length" class="logs">
      <thead><tr><th>行</th><th>名称</th><th>错误</th></tr></thead>
      <tbody><tr v-for="e in importErrors" :key="e.row"><td>{{e.row}}</td><td>{{e.name}}</td><td>{{(e.errors||[]).join('；')}}</td></tr></tbody>
    </table>
  </dialog>

  <dialog ref="syncDialog" class="import-dialog">
    <h2>同步云资源</h2>
    <p class="muted">选择要同步的云账号；不选择时同步全部启用账号。</p>
    <form class="import-form" @submit.prevent="doSync">
      <label>云账号
        <select v-model.number="syncAccountID">
          <option :value="0">全部启用账号</option>
          <option v-for="a in cloudAccounts" :key="a.id" :value="a.id">{{ a.name }} ({{ a.provider }})</option>
        </select>
      </label>
      <div class="dialog-actions">
        <button type="submit" :disabled="syncLoading">{{ syncLoading ? '同步中...' : '开始同步' }}</button>
        <button type="button" class="btn ghost" @click="closeSync">取消</button>
      </div>
    </form>
  </dialog>
</template>
