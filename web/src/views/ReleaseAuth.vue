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
onMounted(load)
</script>
<template>
  <PageHeader title="认证管理">
    <template #actions>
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

  <Drawer :open="showDrawer" :title="editing ? '编辑凭证' : '新增凭证'" @close="reset">
    <div v-if="error" class="flash error" style="margin-bottom:12px">{{error}}</div>
    <form class="form-grid drawer-form" @submit.prevent="save">
      <label>名称<input v-model="form.name" required></label>
      <label>类型
        <select v-model="form.type">
          <option value="ssh">SSH（Ansible 主机）</option>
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
</template>
