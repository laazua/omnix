<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { api } from '../api/client'
import PageHeader from '../components/PageHeader.vue'
import EmptyState from '../components/EmptyState.vue'
import Drawer from '../components/Drawer.vue'
import Pager from '../components/Pager.vue'
import { confirmDialog, pushToast } from '../store/ui'

const items = ref<any[]>([])
const error = ref('')
const flash = ref('')
const editing = ref<any>(null)
const showDrawer = ref(false)
const q = ref('')
const page = ref(1)
const pageSize = ref(10)
const emptyMeta = () => ({ ca_mode:'user', principals_text:'', ttl_seconds:600, ca_profile:'' })
const form = ref<any>({ name:'', type:'ssh', auth_type:'password', username:'', port:22, secret:'', meta: emptyMeta() })

const showTrust = ref(false)
const trustPub = ref<any>(null)
const trustErr = ref('')
const trustMsg = ref('')
const trustLoading = ref(false)
const trustResources = ref<any[]>([])
const trustForm = ref<any>({ username: 'root', password: '', port: 22, resource_ids: [] as number[] })
const trustResults = ref<any[]>([])
const trustQ = ref('')
const trustPickOpen = ref(false)
const trustLast = ref<Record<number, any>>({})
const filteredTrustResources = computed(() => {
  const q = trustQ.value.trim().toLowerCase()
  const list = [...(trustResources.value || [])].sort((a:any,b:any)=>{
    const sa = trustLast.value[Number(a.id)]?.status === 'success' ? 1 : 0
    const sb = trustLast.value[Number(b.id)]?.status === 'success' ? 1 : 0
    return sa - sb || String(a.name||'').localeCompare(String(b.name||''))
  })
  if (!q) return list
  return list.filter((r:any) => [r.name, r.ip, r.private_ip, r.id].some(v => String(v||'').toLowerCase().includes(q)))
})
const selectedTrustResources = computed(() => {
  const set = new Set((trustForm.value.resource_ids||[]).map((x:any)=>Number(x)))
  return (trustResources.value||[]).filter((r:any)=>set.has(Number(r.id)))
})
async function loadTrustPub(){
  trustErr.value=''
  try { trustPub.value = await api.releaseSSHCAPubKey() } catch(e:any){ trustErr.value = e.message || '读取 CA 公钥失败' }
}
async function openTrust(){
  trustMsg.value=''; trustErr.value=''; trustResults.value=[]; trustQ.value=''; trustPickOpen.value=false
  trustForm.value = { username: 'root', password: '', port: 22, resource_ids: [] }
  showTrust.value = true
  await Promise.all([loadTrustPub(), loadTrustResources()])
}
async function loadTrustResources(){
  try {
    const d = await api.resources()
    const all = d.items || d || []
    trustResources.value = all.filter((r:any)=> (r.ip || r.private_ip))
  } catch { trustResources.value = [] }
}
function toggleTrustRes(id:number, checked:boolean){
  const s = new Set<number>(trustForm.value.resource_ids || [])
  if (checked) s.add(id); else s.delete(id)
  trustForm.value.resource_ids = Array.from(s)
}
async function runTrust(){
  trustErr.value=''; trustMsg.value=''; trustResults.value=[]
  if(!String(trustForm.value.username||'').trim()){ trustErr.value='请输入用户名'; return }
  if(!String(trustForm.value.password||'')){ trustErr.value='请输入密码'; return }
  if(!trustForm.value.resource_ids?.length){ trustErr.value='请选择至少一个主机资源'; return }
  trustLoading.value = true
  try {
    const d = await api.releaseSSHCATrust({ username: String(trustForm.value.username).trim(), password: String(trustForm.value.password), port: Number(trustForm.value.port||22), resource_ids: trustForm.value.resource_ids.map((x:any)=>Number(x)) })
    trustResults.value = d.results || []
    const map = { ...trustLast.value }
    for (const r of trustResults.value) map[Number(r.resource_id)] = r
    trustLast.value = map
    const ok = trustResults.value.filter((r:any)=>r.status==='success').length
    trustMsg.value = `完成：成功 ${ok}/${trustResults.value.length}`
  } catch(e:any){ trustErr.value = e.message || '配置失败' }
  finally { trustLoading.value = false }
}
async function copyPubKey(){
  const t = trustPub.value?.public_key || ''
  if(!t) return
  try { await navigator.clipboard.writeText(t); pushToast('已复制公钥') } catch { pushToast('复制失败，请手动复制') }
}

const signItems = ref<any[]>([])
const signStatus = ref('')
const signError = ref('')
const signLoading = ref(false)
async function loadSignRequests(){
  signError.value=''; signLoading.value=true
  try {
    const q: string[] = []
    if (signStatus.value) q.push('status='+encodeURIComponent(signStatus.value))
    const d = await api.releaseSignRequests(q.length?('?'+q.join('&')):'')
    signItems.value = d.items || []
  } catch(e:any) { signError.value = e.message }
  finally { signLoading.value=false }
}
function signStatusText(s:string){
  return ({pending:'待签发', signed:'已签发', denied:'已拒绝', error:'错误', expired:'已过期'} as any)[s] || s || '-'
}

const filteredItems = computed(() => {
  const kw = q.value.trim().toLowerCase()
  if (!kw) return items.value
  return items.value.filter((c:any) => [c.name, c.type, c.auth_type, c.username].filter(Boolean).join(' ').toLowerCase().includes(kw))
})
const pagedItems = computed(() => filteredItems.value.slice((page.value-1)*pageSize.value, page.value*pageSize.value))
watch(q, () => { page.value = 1 })

function parseMeta(metaJSON: string) {
  const m = emptyMeta()
  try {
    const obj = JSON.parse(metaJSON || '{}')
    if (obj?.ca_mode) m.ca_mode = obj.ca_mode
    if (Array.isArray(obj?.principals)) m.principals_text = obj.principals.join(',')
    if (obj?.ttl_seconds) m.ttl_seconds = Number(obj.ttl_seconds)
    if (obj?.ca_profile) m.ca_profile = obj.ca_profile
  } catch {}
  return m
}

async function load(){
  error.value=''
  try{ const d = await api.releaseCredentials(); items.value=d.items||[] }catch(e:any){ error.value=e.message }
}
function reset(){ editing.value=null; showDrawer.value=false; form.value={name:'',type:'ssh',auth_type:'password',username:'',port:22,secret:'',meta:emptyMeta()} }
function startCreate(){ reset(); showDrawer.value=true }
function startEdit(c:any){ editing.value=c; form.value={name:c.name,type:c.type,auth_type:c.auth_type||(c.type==='ssh'?'password':''),username:c.username||'',port:c.port||22,secret:'',meta:parseMeta(c.meta_json||'{}')}; error.value=''; showDrawer.value=true }
function secretLabel(){
  if(form.value.type==='kubernetes') return 'kubeconfig（敏感）'
  if(form.value.auth_type==='password') return '密码（敏感）'
  if(form.value.auth_type==='ssh_cert') return '私钥+CA证书（敏感）'
  return '私钥（敏感）'
}
function secretPlaceholder(){
  if(editing.value) return '留空则不修改'
  if(form.value.type==='kubernetes') return '粘贴 kubeconfig 内容'
  if(form.value.auth_type==='password') return '输入 SSH 密码'
  if(form.value.auth_type==='ssh_cert') return '粘贴私钥，并附上CA签名证书内容（id_xxx-cert.pub）'
  return '粘贴私钥内容（含 BEGIN ... PRIVATE KEY）'
}
function authTypeText(c:any){
  if(c.type!=='ssh') return '—'
  if(c.auth_type==='ssh_cert') return 'SSH CA证书'
  if(c.auth_type==='ssh_ca_agent') return 'SSH CA签发代理'
  if(c.auth_type==='private_key') return '私钥'
  return '密码'
}
function buildPayload() {
  const p:any = { ...form.value }
  if (p.type==='ssh' && p.auth_type==='ssh_ca_agent') {
    const principals = String(p.meta?.principals_text||'').split(/[,\s]+/).map((s:string)=>s.trim()).filter(Boolean)
    p.meta_json = JSON.stringify({ ca_mode: p.meta?.ca_mode || 'user', principals, ttl_seconds: Number(p.meta?.ttl_seconds||600), ca_profile: String(p.meta?.ca_profile||'').trim() })
    delete p.secret
  } else {
    p.meta_json = '{}'
  }
  delete p.meta
  return p
}
async function save(){
  error.value=''; flash.value=''
  try{
    const payload = buildPayload()
    if(editing.value) await api.updateReleaseCredential(editing.value.id, payload)
    else await api.createReleaseCredential(payload)
    flash.value = editing.value ? '凭证已更新' : '凭证已创建'
    reset(); await load()
  }catch(e:any){ error.value=e.message }
}
async function remove(c:any){ const ok = await confirmDialog({title:'删除凭证', message:`确认删除凭证 ${c.name}？`, okText:'删除', tone:'danger'}); if(!ok) return; try{ await api.deleteReleaseCredential(c.id); flash.value='凭证已删除'; pushToast('凭证已删除','success'); await load() }catch(e:any){ error.value=e.message; pushToast(e.message,'error') } }
onMounted(() => { load(); loadSignRequests() })
</script>
<template>
  <PageHeader title="认证管理">
    <template #actions>
      <button class="btn ghost" @click="openTrust">配置节点信任 CA 公钥</button>
      <button class="btn" @click="startCreate">新增凭证</button>
    </template>
  </PageHeader>
  <div v-if="flash" class="flash">{{flash}}</div>
  <div v-if="error && !showDrawer" class="flash error">{{error}}</div>

  <section class="card">
    <h2>凭证列表</h2>
    <div style="display:flex;gap:8px;align-items:center;margin:8px 0 12px;flex-wrap:wrap">
      <input v-model="q" class="search" style="min-width:220px" placeholder="搜索名称/类型/认证方式/用户名" />
    </div>
    <table>
      <thead><tr><th>名称</th><th>类型</th><th>认证方式</th><th>用户/端口</th><th>密钥</th><th>时间</th><th>操作</th></tr></thead>
      <tbody>
        <tr v-for="c in pagedItems" :key="c.id">
          <td>{{c.name}}</td>
          <td>{{c.type}}</td>
          <td>{{authTypeText(c)}}</td>
          <td>{{c.type==='ssh' ? (c.username + ':' + c.port) : '—'}}</td>
          <td>{{c.secret_masked || '—'}}</td>
          <td>{{c.updated_at}}</td>
          <td>
            <button class="btn ghost" @click="startEdit(c)">编辑</button>
            <button class="btn ghost" @click="remove(c)">删除</button>
          </td>
        </tr>
        <tr v-if="!filteredItems.length"><td colspan="7"><EmptyState :title="q.trim() ? '无匹配凭证' : '暂无凭证'" :desc="q.trim() ? '换个关键词试试。' : '创建一个凭证供发布任务引用。'" /></td></tr>
      </tbody>
    </table>
    <Pager :total="filteredItems.length" v-model:page="page" v-model:pageSize="pageSize" />
  </section>

  <section class="card" style="margin-top:16px">
    <div style="display:flex;justify-content:space-between;align-items:center;gap:8px;flex-wrap:wrap">
      <div>
        <h2 style="margin:0">SSH CA 签发记录</h2>
        <p class="muted" style="margin:4px 0 0">只读排障视图，不展示证书与公钥内容。</p>
      </div>
      <div style="display:flex;gap:8px;align-items:center;flex-wrap:wrap">
        <select v-model="signStatus" @change="loadSignRequests">
          <option value="">全部状态</option>
          <option value="pending">待签发</option>
          <option value="signed">已签发</option>
          <option value="denied">已拒绝</option>
          <option value="error">错误</option>
          <option value="expired">已过期</option>
        </select>
        <button class="btn ghost" @click="loadSignRequests" :disabled="signLoading">{{ signLoading ? '加载中...' : '刷新' }}</button>
      </div>
    </div>
    <div v-if="signError" class="flash error" style="margin-top:10px">{{signError}}</div>
    <div class="table-wrap" style="margin-top:10px">
      <table>
        <thead><tr><th>请求ID</th><th>状态</th><th>任务/执行</th><th>凭证</th><th>模式</th><th>Principals</th><th>TTL(s)</th><th>请求人</th><th>错误</th><th>更新时间</th></tr></thead>
        <tbody>
          <tr v-for="r in signItems" :key="r.id">
            <td><code>{{r.request_id}}</code></td>
            <td>{{signStatusText(r.status)}}</td>
            <td>{{r.task_id}} / {{r.task_run_id || '-'}}</td>
            <td>{{r.credential_id}}</td>
            <td>{{r.mode || '-'}}</td>
            <td>{{(r.principals||[]).join(', ') || '-'}}</td>
            <td>{{r.ttl_seconds || '-'}}</td>
            <td>{{r.requested_by || '-'}}</td>
            <td style="max-width:260px;white-space:normal">{{r.error || '-'}}</td>
            <td>{{r.updated_at || r.created_at}}</td>
          </tr>
          <tr v-if="!signItems.length"><td colspan="10"><EmptyState title="暂无签发记录" desc="当使用 SSH CA 签发代理执行任务后，这里会显示签发状态。" /></td></tr>
        </tbody>
      </table>
    </div>
  </section>

  <Drawer :open="showDrawer" :title="editing ? '编辑凭证' : '新增凭证'" @close="reset">
    <div v-if="error" class="flash error" style="margin-bottom:12px">{{error}}</div>
    <form class="form-grid drawer-form" @submit.prevent="save">
      <label>名称<input v-model="form.name" required></label>
      <label>类型
        <select v-model="form.type">
          <option value="ssh">SSH（ssh ca）</option>
          <option value="kubernetes">Kubernetes（kubeconfig）</option>
        </select>
      </label>
      <label v-if="form.type==='ssh'">认证方式
        <select v-model="form.auth_type">
          <option value="password">密码认证</option>
          <option value="private_key">私钥认证</option>
          <option value="ssh_cert">SSH CA证书认证（手工粘贴）</option>
          <option value="ssh_ca_agent">SSH CA签发代理（内网agent）</option>
        </select>
      </label>
      <label v-if="form.type==='ssh'">用户名<input v-model="form.username" :required="form.type==='ssh'"></label>
      <label v-if="form.type==='ssh'">端口<input v-model.number="form.port" type="number" min="1" max="65535"></label>
      <template v-if="form.type==='ssh' && form.auth_type==='ssh_ca_agent'">
        <label>签发模式
          <select v-model="form.meta.ca_mode">
            <option value="user">user（用户证书）</option>
            <option value="host">host（主机证书）</option>
          </select>
        </label>
        <label>TTL(秒)<input v-model.number="form.meta.ttl_seconds" type="number" min="60" max="86400"></label>
        <label class="wide">Principals（逗号分隔）<input v-model="form.meta.principals_text" placeholder="deploy,ops"></label>
        <label class="wide">CA Profile（可选）<input v-model="form.meta.ca_profile" placeholder="default"></label>
        <p class="muted wide" style="margin:0">不保存 CA 私钥；执行时由内网 CA agent 出站签发短期证书。</p>
      </template>
      <label v-if="!(form.type==='ssh' && form.auth_type==='ssh_ca_agent')" class="wide">{{secretLabel()}}
        <textarea v-model="form.secret" rows="5" :placeholder="secretPlaceholder()" :required="!editing && !(form.type==='ssh' && form.auth_type==='ssh_ca_agent')"></textarea>
      </label>
      <p class="muted wide" style="margin:0">敏感信息使用 OMNIX_ENCRYPTION_KEY 加密存储，列表不回显明文。</p>
      <div class="form-actions">
        <button type="submit">{{editing?'保存修改':'创建'}}</button>
        <button type="button" class="btn ghost" @click="reset">取消</button>
      </div>
    </form>
  </Drawer>

  <Drawer :open="showTrust" title="配置节点信任 CA 公钥" @close="showTrust=false">
    <div v-if="trustErr" class="flash error" style="margin-bottom:12px">{{trustErr}}</div>
    <div v-if="trustMsg" class="flash" style="margin-bottom:12px">{{trustMsg}}</div>
    <div class="form-grid drawer-form">
      <div class="wide">
        <div style="display:flex;justify-content:space-between;align-items:center;gap:8px">
          <strong>本地 SSH CA 公钥</strong>
          <button type="button" class="btn ghost" @click="copyPubKey" :disabled="!trustPub?.public_key">复制公钥</button>
        </div>
        <p class="muted" style="margin:6px 0">路径：{{trustPub?.path || '-'}}；指纹：<code>{{trustPub?.fingerprint || '-'}}</code></p>
        <textarea rows="4" readonly :value="trustPub?.public_key || ''" placeholder="未读取到公钥"></textarea>
      </div>
      <label>用户名<input v-model="trustForm.username" placeholder="root"></label>
      <label>端口<input v-model.number="trustForm.port" type="number" min="1" max="65535"></label>
      <label class="wide">密码<input v-model="trustForm.password" type="password" placeholder="用于本次登录配置的密码"></label>
      <p class="muted wide" style="margin:0">该操作用于首次信任配置，使用临时输入的用户名/密码登录目标主机，不读取凭证列表。</p>
      <div class="wide">
        <div style="display:flex;justify-content:space-between;align-items:center;gap:8px">
          <strong>目标主机资源（可多选）</strong>
          <span class="muted">已选 {{(trustForm.resource_ids||[]).length}} / {{trustResources.length}}</span>
        </div>
        <input v-model="trustQ" class="search" style="margin-top:6px" placeholder="搜索主机名/IP，勾选目标" @focus="trustPickOpen=true" @input="trustPickOpen=true" />
        <div v-if="trustPickOpen" style="max-height:220px;overflow:auto;border:1px solid #e5e7eb;border-radius:8px;padding:6px;margin-top:6px;background:#fff">
          <label v-for="r in filteredTrustResources" :key="r.id" style="display:flex;gap:8px;align-items:flex-start;padding:6px 4px;border-bottom:1px solid #f3f4f6">
            <input type="checkbox" :checked="trustForm.resource_ids.includes(r.id)" @change="toggleTrustRes(r.id, ($event.target as HTMLInputElement).checked)" />
            <span style="flex:1;min-width:0">
              <span>{{r.name}}</span>
              <span class="muted"> ({{r.ip || r.private_ip}})</span>
            </span>
            <span v-if="trustLast[Number(r.id)]?.status==='success'" style="color:#16a34a;font-size:12px;white-space:nowrap">已配置</span>
            <span v-else-if="trustLast[Number(r.id)]?.status==='failed'" style="color:#dc2626;font-size:12px;white-space:nowrap">上次失败</span>
          </label>
          <div v-if="!filteredTrustResources.length" class="muted" style="padding:8px 4px">无匹配主机</div>
        </div>
        <div v-if="!trustPickOpen && !filteredTrustResources.length && !trustResources.length" class="muted" style="margin-top:6px">暂无可用的主机资源（需有 IP）。</div>
        <div style="display:flex;gap:6px;flex-wrap:wrap;margin-top:8px" v-if="selectedTrustResources.length">
          <span v-for="r in selectedTrustResources" :key="'sel-'+r.id" style="display:inline-flex;align-items:center;gap:6px;padding:2px 8px;border-radius:999px;background:#f3f4f6;font-size:12px">
            {{r.name}}
            <button type="button" class="btn ghost" style="padding:0 4px;line-height:1" @click="toggleTrustRes(r.id,false)">×</button>
          </span>
          <button type="button" class="btn ghost" style="padding:2px 8px" @click="trustForm.resource_ids=[]">清空</button>
        </div>
        <div style="margin-top:6px" v-if="trustPickOpen">
          <button type="button" class="btn ghost" style="padding:2px 8px" @click="trustPickOpen=false">收起列表</button>
        </div>
      </div>
      <div class="wide" v-if="trustResults.length">
        <strong>执行结果</strong>
        <table style="margin-top:8px">
          <thead><tr><th>资源</th><th>主机</th><th>状态</th><th>信息</th></tr></thead>
          <tbody>
            <tr v-for="r in trustResults" :key="String(r.resource_id)+r.host">
              <td>{{r.name || r.resource_id}}</td>
              <td>{{r.host || '-'}}</td>
              <td>{{r.status}}</td>
              <td style="white-space:normal">{{r.message}}</td>
            </tr>
          </tbody>
        </table>
      </div>
      <p class="muted wide" style="margin:0">将公钥写入 <code>/etc/ssh/omnix_ssh_ca.pub</code> 并配置 <code>TrustedUserCAKeys</code>，执行 <code>sshd -t</code> 后 reload。按输入账号权限执行，不自动 sudo。</p>
      <div class="form-actions">
        <button type="button" @click="runTrust" :disabled="trustLoading">{{trustLoading ? '执行中...' : '开始配置'}}</button>
        <button type="button" class="btn ghost" @click="showTrust=false">关闭</button>
      </div>
    </div>
  </Drawer>
</template>
