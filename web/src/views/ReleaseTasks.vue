<script setup lang="ts">
import { ref, onMounted, onUnmounted, computed, watch } from 'vue'
import YAML from 'yaml'
import { api } from '../api/client'
import YamlEditor from '../components/YamlEditor.vue'
import ResourcePicker from '../components/ResourcePicker.vue'
import PageHeader from '../components/PageHeader.vue'
import Drawer from '../components/Drawer.vue'
import Pager from '../components/Pager.vue'
import { confirmDialog, pushToast } from '../store/ui'
import { auth } from '../store/auth'

const tasks = ref<any[]>([])
const credentials = ref<any[]>([])
const resources = ref<any[]>([])
const error = ref('')
const flash = ref('')
const yamlMsg = ref('')
const yamlErr = ref(false)
const detail = ref<any>(null)
const selectedRunId = ref<number>(0)
const editing = ref<any>(null)
const showLog = ref(false)
const keepRuns = ref<number>(10)
const showTaskDrawer = ref(false)
const showWebhookDrawer = ref(false)
const webhookTask = ref<any>(null)
const taskQuery = ref('')
const page = ref(1)
const pageSize = ref(10)
const form = ref<any>({ name:'', type:'ansible_host', credential_id:0, resource_ids:[] as number[], playbook:'', playbook_content:'', playbook_mode:'', ansible_bin:'ansible-playbook', pythonpath:'', extra_vars:'{}', namespace:'default', deployment:'', container:'', image:'', tag:'', kubectl_bin:'kubectl', release_name:'', chart:'', chart_version:'', values_yaml:'', helm_bin:'helm', repo_url:'', ref:'main', role_name:'', repo_credential_id:0 })
const playbooks = ref<any[]>([])
const showPlaybookEditor = ref(false)
const pbName = ref('')
const pbContent = ref('')
const pbMsg = ref('')
const pbErr = ref(false)
const pbSaving = ref(false)
const pbQuery = ref('')
const pbOpen = ref(false)
const legacyInline = computed(() => form.value.type==='ansible_host' && !!(form.value.playbook_content && String(form.value.playbook_content).trim()))
const filteredPlaybooks = computed(() => {
  const q = pbQuery.value.trim().toLowerCase()
  const items = playbooks.value || []
  const selected = String(form.value.playbook || '').trim().toLowerCase()
  if (!q || q === selected) return items
  return items.filter((p:any) => String(p.name||'').toLowerCase().includes(q))
})
function selectPlaybook(name:string){ form.value.playbook = name; pbQuery.value = name; pbOpen.value = false }
function onPbFocus(e:FocusEvent){ pbOpen.value = true; (e.target as HTMLInputElement | null)?.select() }
function onPbBlur(){ window.setTimeout(()=>{ pbOpen.value=false; pbQuery.value=form.value.playbook||'' }, 150) }
let timer: any = null

const hasRunning = computed(() => tasks.value.some((t:any)=>t.status==='running') || detail.value?.status==='running')
const filteredTasks = computed(() => {
  const q = taskQuery.value.trim().toLowerCase()
  if (!q) return tasks.value
  return tasks.value.filter((t:any) => [t.name, t.type, typeText(t.type), t.status, t.created_by, t.id].filter(v=>v!==undefined&&v!==null).join(' ').toLowerCase().includes(q))
})
const pagedTasks = computed(() => filteredTasks.value.slice((page.value-1)*pageSize.value, page.value*pageSize.value))
watch(taskQuery, () => { page.value = 1 })
const selectedRun = computed(() => {
  const runs = detail.value?.runs || []
  if (!runs.length) return null
  return runs.find((r:any)=>r.id===selectedRunId.value) || runs[0]
})
const shownLog = computed(() => selectedRun.value?.log_text || detail.value?.log_text || '暂无日志')
const shownStatus = computed(() => selectedRun.value?.status || detail.value?.status || '')

async function loadPlaybooks(){
  try{ const d = await api.releasePlaybooks(); playbooks.value=d.items||[] }catch(e:any){ /* keep form usable */ }
}
async function load(silent=false){
  if(!silent) error.value=''
  try{
    const [t,c,r,s] = await Promise.all([api.releaseTasks(), api.releaseCredentials(), api.resources(''), api.releaseSettings().catch(()=>({keep_runs:keepRuns.value}))])
    tasks.value=t.items||[]; credentials.value=c.items||[]; resources.value=r.items||[]; keepRuns.value = Number(s.keep_runs||10)
    if(!form.value.credential_id && credentials.value.length) form.value.credential_id = credentials.value[0].id
    await loadPlaybooks()
  }catch(e:any){ if(!silent) error.value=e.message }
}
async function saveSettings(){
  error.value=''; flash.value=''
  try{ const d = await api.updateReleaseSettings({keep_runs: Number(keepRuns.value)}); keepRuns.value=d.keep_runs; flash.value=`已保存：保留最近 ${d.keep_runs} 次日志` }catch(e:any){ error.value=e.message }
}

function formatPlaybookYaml(){
  yamlErr.value=false; yamlMsg.value=''
  try{
    const obj = YAML.parse(form.value.playbook_content || '')
    form.value.playbook_content = YAML.stringify(obj ?? '')
    yamlMsg.value = '已格式化'
  }catch(e:any){ yamlErr.value=true; yamlMsg.value = 'YAML 格式错误：' + (e?.message || String(e)) }
}
function validatePlaybookYaml(){
  yamlErr.value=false; yamlMsg.value=''
  try{
    YAML.parse(form.value.playbook_content || '')
    yamlMsg.value = 'YAML 校验通过'
  }catch(e:any){ yamlErr.value=true; yamlMsg.value = 'YAML 格式错误：' + (e?.message || String(e)) }
}
function formatPbYaml(){
  pbErr.value=false; pbMsg.value=''
  try{ const obj = YAML.parse(pbContent.value || ''); pbContent.value = YAML.stringify(obj ?? ''); pbMsg.value='已格式化' }
  catch(e:any){ pbErr.value=true; pbMsg.value='YAML 格式错误：' + (e?.message || String(e)) }
}
function validatePbYaml(){
  pbErr.value=false; pbMsg.value=''
  try{ YAML.parse(pbContent.value || ''); pbMsg.value='YAML 校验通过' }
  catch(e:any){ pbErr.value=true; pbMsg.value='YAML 格式错误：' + (e?.message || String(e)) }
}
async function openPlaybookEditor(){
  pbMsg.value=''; pbErr.value=false
  const selected = form.value.playbook || ''
  pbName.value = selected && !String(selected).includes('/') ? selected : ''
  pbContent.value = ''
  showPlaybookEditor.value = true
  if (pbName.value) {
    try{ const d = await api.releasePlaybook(pbName.value); pbContent.value = d.content || '' }catch(e:any){ pbErr.value=true; pbMsg.value=e.message }
  }
}
async function importPlaybookTemplate(name:string){
  pbMsg.value=''; pbErr.value=false
  if(!name) return
  try{
    const d = await api.releasePlaybook(name)
    pbContent.value = d.content || ''
    pbName.value = ''
    pbMsg.value = `已导入 ${name} 的内容，请填写新文件名后保存`
  }catch(e:any){ pbErr.value=true; pbMsg.value='导入失败：' + (e?.message || String(e)) }
}
async function savePlaybookFile(){
  pbMsg.value=''; pbErr.value=false
  const name = (pbName.value || '').trim()
  if(!name){ pbErr.value=true; pbMsg.value='请输入文件名（.yml/.yaml）'; return }
  pbSaving.value=true
  try{
    YAML.parse(pbContent.value || '')
    await api.saveReleasePlaybook(name, pbContent.value || '')
    await loadPlaybooks()
    form.value.playbook = name
    pbQuery.value = name
    form.value.playbook_mode = ''
    form.value.playbook_content = ''
    pbMsg.value='已保存到 playbook 目录'
    showPlaybookEditor.value=false
  }catch(e:any){ pbErr.value=true; pbMsg.value='保存失败：' + (e?.message || String(e)) }
  finally{ pbSaving.value=false }
}
function buildConfig(){
  if(form.value.type==='ansible_host') {
    const cfg:any = { ansible_bin: form.value.ansible_bin || 'ansible-playbook', pythonpath: form.value.pythonpath || '', extra_vars: form.value.extra_vars }
    if (form.value.playbook_content && String(form.value.playbook_content).trim() && form.value.playbook_mode === 'inline') {
      cfg.playbook_mode = 'inline'
      cfg.playbook_content = form.value.playbook_content || ''
      cfg.playbook = form.value.playbook || ''
    } else {
      cfg.playbook = form.value.playbook || ''
    }
    return cfg
  }
  if(form.value.type==='helm') {
    return { release_name: form.value.release_name || '', chart: form.value.chart || '', namespace: form.value.namespace || 'default', chart_version: form.value.chart_version || '', values_yaml: form.value.values_yaml || '', helm_bin: form.value.helm_bin || 'helm' }
  }
  if(form.value.type==='ansible_role') {
    return { repo_url: form.value.repo_url || '', ref: form.value.ref || '', role_name: form.value.role_name || '', repo_credential_id: Number(form.value.repo_credential_id||0), extra_vars: form.value.extra_vars || '{}', ansible_bin: form.value.ansible_bin || 'ansible-playbook', pythonpath: form.value.pythonpath || '' }
  }
  return { namespace: form.value.namespace, deployment: form.value.deployment, container: form.value.container, image: form.value.image, tag: form.value.tag, kubectl_bin: form.value.kubectl_bin || 'kubectl' }
}
function resetForm(){
  editing.value=null
  yamlMsg.value=''; yamlErr.value=false; pbMsg.value=''; pbErr.value=false; pbQuery.value=''
  showTaskDrawer.value=false
  form.value = { name:'', type:'ansible_host', credential_id:(credentials.value[0]?.id||0), resource_ids:[], playbook:'', playbook_content:'', playbook_mode:'', ansible_bin:'ansible-playbook', pythonpath:'', extra_vars:'{}', namespace:'default', deployment:'', container:'', image:'', tag:'', kubectl_bin:'kubectl', release_name:'', chart:'', chart_version:'', values_yaml:'', helm_bin:'helm', repo_url:'', ref:'main', role_name:'', repo_credential_id:0 }
}
function startCreate(){ resetForm(); error.value=''; showTaskDrawer.value=true }
async function saveTask(){
  error.value=''; flash.value=''
  try{
    const payload:any = { name: form.value.name, type: form.value.type, credential_id: Number(form.value.credential_id), config: buildConfig() }
    if(form.value.type==='ansible_host') payload.resource_ids = (form.value.resource_ids||[]).map((n:any)=>Number(n)).filter((n:number)=>n>0)
    if(editing.value){
      await api.updateReleaseTask(editing.value.id, payload)
      flash.value = `任务已更新 #${editing.value.id}`
    } else {
      const d = await api.createReleaseTask(payload)
      flash.value = `任务已创建 #${d.id}`
    }
    resetForm()
    await load()
  }catch(e:any){ error.value=e.message }
}
async function startEdit(id:number){
  error.value=''; flash.value=''; yamlMsg.value=''; yamlErr.value=false; pbMsg.value=''; pbErr.value=false
  try{
    const t = await api.releaseTask(id)
    editing.value = t
    let cfg:any = {}
    try{ cfg = t.config ? JSON.parse(t.config) : {} }catch{}
    const ids = Array.isArray(t.resource_ids) && t.resource_ids.length ? t.resource_ids : (t.resource_id ? [t.resource_id] : [])
    const mode = cfg.playbook_mode === 'inline' ? 'inline' : (cfg.playbook_content ? 'inline' : (cfg.playbook_mode || ''))
    form.value = {
      name: t.name || '', type: t.type || 'ansible_host', credential_id: t.credential_id || 0, resource_ids: ids,
      playbook_mode: mode, playbook: cfg.playbook || '', playbook_content: cfg.playbook_content || '',
      ansible_bin: cfg.ansible_bin || 'ansible-playbook', pythonpath: cfg.pythonpath || '', extra_vars: cfg.extra_vars || '{}',
      namespace: cfg.namespace || 'default', deployment: cfg.deployment || '', container: cfg.container || '', image: cfg.image || '', tag: cfg.tag || '', kubectl_bin: cfg.kubectl_bin || 'kubectl',
      release_name: cfg.release_name || '', chart: cfg.chart || '', chart_version: cfg.chart_version || '', values_yaml: cfg.values_yaml || '', helm_bin: cfg.helm_bin || 'helm',
      repo_url: cfg.repo_url || '', ref: cfg.ref || 'main', role_name: cfg.role_name || '', repo_credential_id: Number(cfg.repo_credential_id||0)
    }
    await loadPlaybooks()
    pbQuery.value = form.value.playbook || ''
    showTaskDrawer.value = true
  }catch(e:any){ error.value=e.message }
}

async function openDetail(id:number, silent=false){
  if (!auth.can('release.logs')) return
  try{
    const d = await api.releaseTask(id)
    if (d && typeof d.config === 'string') { try { d.config = JSON.parse(d.config) } catch { d.config = {} } }
    detail.value = d
    const runs = d.runs || []
    if(!selectedRunId.value || !runs.find((r:any)=>r.id===selectedRunId.value)){
      selectedRunId.value = runs[0]?.id || 0
    }
    // when running, follow latest run
    if(d.status==='running' && runs[0]) selectedRunId.value = runs[0].id
    if(!silent) showLog.value = true
  }catch(e:any){ if(!silent) error.value=e.message }
}
async function runTask(t:any){
  error.value=''; flash.value=''
  try{
    const d = await api.runReleaseTask(t.id); flash.value=d.message||'已触发'
    await load(true)
    await openDetail(t.id, true)
  }catch(e:any){ error.value=e.message }
}
function webhookUrl(t:any){
  if(!t?.webhook_token) return ''
  return `${window.location.origin}/api/release/webhooks/${encodeURIComponent(t.webhook_token)}`
}
async function openWebhook(id:number){
  error.value=''
  try{
    webhookTask.value = await api.releaseTask(id)
    showWebhookDrawer.value = true
  }catch(e:any){ error.value=e.message }
}
async function copyWebhook(t:any){
  const url = webhookUrl(t)
  if(!url) return
  try { await navigator.clipboard.writeText(url); flash.value='Webhook URL 已复制' } catch { error.value='复制失败，请手动复制' }
}
async function regenerateWebhook(t:any){
  error.value=''; flash.value=''
  if(!confirm('重新生成后旧 Webhook URL 将立即失效，确认继续？')) return
  try{
    const d = await api.regenerateReleaseTaskWebhook(t.id)
    flash.value='Webhook 已重新生成'
    if(detail.value?.id===t.id){ detail.value.webhook_token = d.webhook_token; detail.value.webhook_enabled = d.webhook_enabled }
    if(webhookTask.value?.id===t.id){ webhookTask.value.webhook_token = d.webhook_token; webhookTask.value.webhook_enabled = d.webhook_enabled }
    if(editing.value?.id===t.id){ editing.value.webhook_token = d.webhook_token; editing.value.webhook_enabled = d.webhook_enabled }
    await load(true)
  }catch(e:any){ error.value=e.message }
}
async function toggleWebhook(t:any){
  error.value=''; flash.value=''
  try{
    const d = t.webhook_enabled ? await api.disableReleaseTaskWebhook(t.id) : await api.enableReleaseTaskWebhook(t.id)
    flash.value = t.webhook_enabled ? 'Webhook 已禁用' : 'Webhook 已启用'
    if(detail.value?.id===t.id){ detail.value.webhook_token = d.webhook_token; detail.value.webhook_enabled = d.webhook_enabled }
    if(webhookTask.value?.id===t.id){ webhookTask.value.webhook_token = d.webhook_token; webhookTask.value.webhook_enabled = d.webhook_enabled }
    if(editing.value?.id===t.id){ editing.value.webhook_token = d.webhook_token; editing.value.webhook_enabled = d.webhook_enabled }
    await load(true)
  }catch(e:any){ error.value=e.message }
}
async function poll(){
  if(!hasRunning.value) return
  await load(true)
  if(detail.value?.id) await openDetail(detail.value.id, true)
}
function statusText(s:string){
  if(s==='running') return '执行中'
  if(s==='success') return '成功'
  if(s==='failed') return '失败'
  if(s==='pending') return '待执行'
  return s || '—'
}
function typeText(t:string){
  if(t==='ansible_host') return 'ansible-playbook'
  if(t==='ansible_role') return 'ansible-role-template'
  if(t==='kubernetes') return 'kubernetes-native'
  if(t==='helm') return 'kubernetes-helmpkg'
  return t || '—'
}
function hostLabel(id:number){
  const r = resources.value.find((x:any)=>Number(x.id)===Number(id))
  return r ? `${r.name}(${r.ip||r.private_ip||r.public_ip||'-'})` : `#${id}`
}
function detailHostLabels(d:any){
  const ids = Array.isArray(d?.resource_ids) && d.resource_ids.length ? d.resource_ids : (d?.resource_id ? [d.resource_id] : [])
  return ids.map((id:any)=>hostLabel(Number(id)))
}
onMounted(async ()=>{ await load(); timer = setInterval(poll, 2000) })
onUnmounted(()=>{ if(timer) clearInterval(timer) })
</script>
<template>
  <PageHeader title="发布任务">
    <template #actions>
      <button class="btn" @click="startCreate">新建任务</button>
    </template>
  </PageHeader>
  <div v-if="flash" class="flash">{{flash}}</div>
  <div v-if="error && !showTaskDrawer" class="flash error">{{error}}</div>

  <Drawer :open="showTaskDrawer" :title="editing ? `编辑发布任务 #${editing.id}` : '新建发布任务'" @close="resetForm">
    <div v-if="error" class="flash error" style="margin-bottom:12px">{{error}}</div>
    <form class="form-grid drawer-form" @submit.prevent="saveTask">
      <label>任务名称<input v-model="form.name" required placeholder="发布-xxx"></label>
      <label>类型
        <select v-model="form.type">
          <option value="ansible_host">ansible-playbook</option>
          <option value="ansible_role">ansible-role-template</option>
          <option value="kubernetes">kubernetes-native</option>
          <option value="helm">kubernetes-helmpkg</option>
        </select>
      </label>
      <label>凭证
        <select v-model.number="form.credential_id" required>
          <option :value="0">请选择</option>
          <option v-for="c in credentials" :key="c.id" :value="c.id">{{c.name}} ({{c.type}})</option>
        </select>
      </label>
      <ResourcePicker v-if="form.type==='ansible_host' || form.type==='ansible_role'" v-model="form.resource_ids" :resources="resources" class="wide" />
      <div v-if="form.type==='ansible_host'" class="wide">
        <div class="playbook-head">
          <span class="field-label">Playbook</span>
          <div class="host-picker-actions">
            <button type="button" class="btn ghost btn-xs" @click="openPlaybookEditor()">新建/编辑playbook</button>
            <button type="button" class="btn ghost btn-xs" @click="loadPlaybooks">刷新</button>
          </div>
        </div>
        <div class="pb-select-wrap">
          <input v-model="pbQuery" class="pb-select-input" type="text" :placeholder="form.playbook ? `当前: ${form.playbook}` : '搜索并选择 playbook...'" @focus="onPbFocus" @blur="onPbBlur" @input="pbOpen=true; if(!pbQuery.trim()) form.playbook=''" :required="!legacyInline && !form.playbook">
          <div v-if="pbOpen" class="host-suggest pb-suggest">
            <button v-for="p in filteredPlaybooks" :key="p.name" type="button" class="host-suggest-item pb-suggest-item" @mousedown.prevent="selectPlaybook(p.name)">
              <span class="host-name">{{p.name}}</span>
              <span class="muted">{{p.mod_time || ''}}</span>
            </button>
            <button v-if="form.playbook && !playbooks.find((p:any)=>p.name===form.playbook)" type="button" class="host-suggest-item pb-suggest-item" @mousedown.prevent="selectPlaybook(form.playbook)">
              <span class="host-name">{{form.playbook}}</span>
              <span class="muted">历史/外部路径</span>
            </button>
            <div v-if="!filteredPlaybooks.length && !(form.playbook && !playbooks.find((p:any)=>p.name===form.playbook))" class="muted" style="padding:8px 10px;font-size:12px">无匹配 playbook</div>
          </div>
        </div>
        <div v-if="legacyInline" class="muted" style="margin-top:8px;font-size:12px">该任务为历史 inline playbook（仍可执行）。选择目录 playbook 并保存后将改为文件引用。</div>
      </div>
      <label v-if="form.type==='ansible_host'" class="wide">Ansible 执行路径<input v-model="form.ansible_bin" placeholder="ansible-playbook 或 /usr/bin/ansible-playbook"></label>
      <label v-if="form.type==='ansible_host'" class="wide">PYTHONPATH（可选）<input v-model="form.pythonpath" placeholder="/home/zhangsan/ansible/lib/python3.x/site-packages"></label>
      <label v-if="form.type==='ansible_host'" class="wide">extra_vars (JSON)<textarea v-model="form.extra_vars" rows="3" placeholder='{"version":"v1.0.0"}'></textarea></label>

      <template v-if="form.type==='ansible_role'">
        <label class="wide">仓库地址<input v-model="form.repo_url" placeholder="https://github.com/org/repo.git 或 git@github.com:org/repo.git" required></label>
        <label>分支/Tag/Ref<input v-model="form.ref" placeholder="main" required></label>
        <label>Role 名称<input v-model="form.role_name" placeholder="nginx" required></label>
        <label class="wide">仓库凭证（可选）
          <select v-model.number="form.repo_credential_id">
            <option :value="0">无（公开仓库）</option>
            <option v-for="c in credentials.filter((x:any)=>x.type==='external')" :key="c.id" :value="c.id">{{c.name}} ({{c.auth_type}})</option>
          </select>
        </label>
        <label class="wide">Ansible 执行路径<input v-model="form.ansible_bin" placeholder="ansible-playbook 或 /usr/bin/ansible-playbook"></label>
        <label class="wide">PYTHONPATH（可选）<input v-model="form.pythonpath" placeholder="留空则不注入"></label>
        <label class="wide">额外变量 (JSON)<textarea v-model="form.extra_vars" rows="3" placeholder='{"version":"1.2.3"}'></textarea></label>
      </template>

      <label v-if="form.type==='kubernetes'">Namespace<input v-model="form.namespace" placeholder="default"></label>
      <label v-if="form.type==='kubernetes'">Deployment<input v-model="form.deployment" required></label>
      <label v-if="form.type==='kubernetes'">Container<input v-model="form.container" required></label>
      <label v-if="form.type==='kubernetes'">Image<input v-model="form.image" placeholder="registry.example.com/app" required></label>
      <label v-if="form.type==='kubernetes'">Tag<input v-model="form.tag" placeholder="v1.0.0" required></label>
      <label v-if="form.type==='kubernetes'" class="wide">kubectl 执行路径<input v-model="form.kubectl_bin" placeholder="kubectl 或 /usr/local/bin/kubectl"></label>

      <label v-if="form.type==='helm'">Release 名称<input v-model="form.release_name" placeholder="my-app" required></label>
      <label v-if="form.type==='helm'">Namespace<input v-model="form.namespace" placeholder="default"></label>
      <label v-if="form.type==='helm'" class="wide">Chart<input v-model="form.chart" placeholder="repo/app 或 oci://... 或 /path/chart.tgz" required></label>
      <label v-if="form.type==='helm'">Chart 版本（可选）<input v-model="form.chart_version" placeholder="1.2.3"></label>
      <label v-if="form.type==='helm'">helm 执行路径<input v-model="form.helm_bin" placeholder="helm 或 /usr/local/bin/helm"></label>
      <label v-if="form.type==='helm'" class="wide">values.yaml（可选）<textarea v-model="form.values_yaml" rows="6" placeholder="replicaCount: 2&#10;image:&#10;  tag: v1.0.0"></textarea></label>

      <div v-if="editing && auth.can('release.tasks')" class="wide" style="padding:10px;border:1px solid #e5e7eb;border-radius:8px">
        <div class="muted" style="margin-bottom:6px">代码仓库 Webhook（POST 触发执行）</div>
        <div style="display:flex;gap:8px;align-items:center;flex-wrap:wrap">
          <input :value="webhookUrl(editing)" readonly style="flex:1;min-width:220px" />
          <button type="button" class="btn ghost" @click="copyWebhook(editing)">复制</button>
          <button type="button" class="btn ghost" @click="regenerateWebhook(editing)">重新生成</button>
          <button type="button" class="btn ghost" @click="toggleWebhook(editing)">{{ editing.webhook_enabled ? '禁用' : '启用' }}</button>
        </div>
        <div class="muted" style="margin-top:6px;font-size:12px">状态：{{ editing.webhook_enabled ? '已启用' : '已禁用' }}。重新生成后旧 URL 立即失效。</div>
      </div>

      <div class="form-actions">
        <button type="submit">{{editing ? '保存修改' : '创建任务'}}</button>
        <button type="button" class="btn ghost" @click="resetForm">取消</button>
      </div>
    </form>
  </Drawer>

  <section class="card">
    <h2>任务列表 <span v-if="hasRunning" class="muted" style="font-size:13px">（运行中，自动刷新）</span></h2>
    <div style="display:flex;gap:8px;align-items:center;margin:8px 0 12px;flex-wrap:wrap">
      <input v-model="taskQuery" class="search" style="min-width:220px" placeholder="搜索名称/类型/状态/创建人" />
      <label class="muted">保留最近 <input v-model.number="keepRuns" type="number" min="1" max="100" style="width:80px"> 次运行日志</label>
      <button class="btn ghost" type="button" @click="saveSettings">保存设置</button>
    </div>
    <table>
      <thead><tr><th>ID</th><th>名称</th><th>类型</th><th>状态</th><th>创建人</th><th>时间</th><th>操作</th></tr></thead>
      <tbody>
        <tr v-for="t in pagedTasks" :key="t.id">
          <td>{{t.id}}</td>
          <td><a href="#" @click.prevent="startEdit(t.id)">{{t.name}}</a></td>
          <td>{{typeText(t.type)}}</td>
          <td>
            <span>{{statusText(t.status)}}</span>
            <span v-if="t.status==='running'" class="muted"> ⏳</span>
          </td>
          <td>{{t.created_by}}</td>
          <td>{{t.updated_at}}</td>
          <td>
            <button class="btn ghost" @click="runTask(t)" :disabled="t.status==='running'">执行</button>
            <button v-if="auth.can('release.tasks')" class="btn ghost" @click="openWebhook(t.id)">Webhook</button>
            <button v-if="auth.can('release.logs')" class="btn ghost" @click="openDetail(t.id)">日志</button>
          </td>
        </tr>
        <tr v-if="!filteredTasks.length"><td colspan="7" class="muted">{{ taskQuery.trim() ? '无匹配任务' : '暂无任务' }}</td></tr>
      </tbody>
    </table>
    <Pager :total="filteredTasks.length" v-model:page="page" v-model:pageSize="pageSize" />
  </section>

  <section v-if="detail" class="card">
    <h2 style="display:flex;align-items:center;gap:8px;flex-wrap:wrap">
      <span>任务详情 #{{detail.id}} - {{detail.name}}</span>
      <button class="btn ghost" type="button" @click="showLog=!showLog">{{showLog ? '折叠日志' : '展开日志'}}</button>
    </h2>
    <p class="muted">状态：{{statusText(detail.status)}}<span v-if="detail.status==='running'">（自动刷新中）</span> · 开始：{{detail.started_at||'—'}} · 结束：{{detail.finished_at||'—'}}</p>
    <p v-if="detail.type==='ansible_host' || detail.type==='ansible_role'" class="muted">目标主机：{{ detailHostLabels(detail).join('、') || '—' }}</p>
    <p v-if="detail.type==='ansible_role'" class="muted">仓库：{{ detail.config?.repo_url || '—' }} · Ref：{{ detail.config?.ref || '—' }} · Role：{{ detail.config?.role_name || '—' }}</p>
    <div v-if="(detail.runs||[]).length" style="margin:10px 0">
      <div class="muted" style="margin-bottom:6px">最近运行记录（保留最近 {{keepRuns}} 次）</div>
      <div style="display:flex;gap:8px;flex-wrap:wrap">
        <button v-for="r in detail.runs" :key="r.id" class="btn ghost" :style="r.id===selectedRunId ? 'border-color:#2563eb;color:#2563eb' : ''" @click="selectedRunId=r.id; showLog=true">
          #{{r.id}} {{statusText(r.status)}} {{r.started_at || r.created_at}}
        </button>
      </div>
    </div>
    <pre v-if="showLog" style="white-space:pre-wrap;background:#111;color:#eee;padding:12px;border-radius:8px;max-height:500px;overflow:auto">{{shownLog}}</pre>
  </section>

  <Drawer :open="showWebhookDrawer" :title="webhookTask ? `Webhook 配置 #${webhookTask.id} - ${webhookTask.name}` : 'Webhook 配置'" @close="showWebhookDrawer=false; webhookTask=null">
    <div v-if="webhookTask" class="form-grid" style="grid-template-columns:1fr">
      <div class="muted">将下方 URL 配置到代码仓库 Webhook（POST）。仓库发生代码相关操作后会触发该任务自动执行。</div>
      <label class="wide">Webhook URL
        <input :value="webhookUrl(webhookTask)" readonly />
      </label>
      <div class="muted" style="font-size:12px">状态：{{ webhookTask.webhook_enabled ? '已启用' : '已禁用' }}。重新生成后旧 URL 立即失效。</div>
      <div class="form-actions">
        <button type="button" class="btn" @click="copyWebhook(webhookTask)">复制 URL</button>
        <button type="button" class="btn ghost" @click="regenerateWebhook(webhookTask)">重新生成</button>
        <button type="button" class="btn ghost" @click="toggleWebhook(webhookTask)">{{ webhookTask.webhook_enabled ? '禁用' : '启用' }}</button>
      </div>
    </div>
  </Drawer>

  <div v-if="showPlaybookEditor" class="host-picker-overlay" @click.self="showPlaybookEditor=false">
    <div class="host-picker-modal playbook-modal" role="dialog" aria-label="编辑 Playbook">
      <div class="host-picker-modal-head">
        <div>
          <h3>在线编辑 Playbook YAML</h3>
          <div class="muted">保存到受限目录（.yml/.yaml），可自定义文件名</div>
        </div>
        <div class="host-picker-actions">
          <button type="button" class="btn ghost" @click="showPlaybookEditor=false">取消</button>
          <button type="button" class="btn" :disabled="pbSaving" @click="savePlaybookFile">{{pbSaving ? '保存中...' : '保存'}}</button>
        </div>
      </div>
      <div class="playbook-modal-body">
        <label class="field-block">文件名
          <input v-model="pbName" placeholder="deploy.yml" />
        </label>
        <label class="field-block">从已有 playbook 导入（可选）
          <select @change="importPlaybookTemplate(($event.target as HTMLSelectElement).value); ($event.target as HTMLSelectElement).value=''">
            <option value="">选择一个已有 playbook...</option>
            <option v-for="p in playbooks" :key="p.name" :value="p.name">{{p.name}}</option>
          </select>
        </label>
        <div class="yaml-toolbar">
          <span class="muted">YAML 内容</span>
          <div class="host-picker-actions">
            <button type="button" class="btn ghost btn-xs" @click="formatPbYaml">格式化</button>
            <button type="button" class="btn ghost btn-xs" @click="validatePbYaml">校验</button>
          </div>
        </div>
        <YamlEditor v-model="pbContent" />
        <div v-if="pbMsg" class="yaml-msg" :class="{error:pbErr}">{{pbMsg}}</div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.form-grid .wide{grid-column:1 / -1}
.form-grid > label,.form-grid > .wide{margin:0}
.form-grid label{min-width:0}
.form-grid input:not([type="checkbox"]):not([type="radio"]),.form-grid select,.form-grid textarea{width:100%;box-sizing:border-box}
.form-grid textarea{min-height:96px;resize:vertical;line-height:1.5}
.form-actions{grid-column:1 / -1;display:flex;align-items:center;gap:10px;padding-top:4px}
.playbook-head{display:flex;align-items:center;justify-content:space-between;gap:12px;margin-bottom:8px;flex-wrap:wrap}
.playbook-modes{display:flex;align-items:center;gap:14px;flex-wrap:wrap}
.mode-opt{display:inline-flex;align-items:center;gap:6px;font-size:13px;color:var(--fg-soft);margin:0;cursor:pointer}
.mode-opt input{width:auto;margin:0}
.field-block{display:flex;flex-direction:column;gap:6px;font-size:14px;color:var(--fg-soft);font-weight:500}
.yaml-toolbar{display:flex;align-items:center;justify-content:space-between;gap:10px;margin-bottom:8px;flex-wrap:wrap}
.yaml-msg{margin-top:8px;font-size:12px;color:#059669}
.yaml-msg.error{color:#dc2626}
.playbook-modal-body{padding:16px;overflow:auto}
.playbook-modal-body .field-block{margin-bottom:12px}
.playbook-modal{width:min(980px,100%)}
.pb-select-wrap{position:relative}
.pb-select-input{width:100%;box-sizing:border-box}
.pb-suggest{z-index:30}
.host-suggest-item.pb-suggest-item{grid-template-columns:minmax(120px,1fr) auto;gap:12px}
.pb-suggest-item .muted{white-space:nowrap;text-align:right}
.field-label{font-size:14px;color:var(--fg-soft);font-weight:500}
.host-picker-actions{display:flex;gap:8px;align-items:center;flex-wrap:wrap}
.btn-xs{padding:2px 10px;font-size:12px;line-height:1.6}
.host-suggest{position:absolute;left:0;right:0;top:calc(100% + 4px);z-index:20;background:#fff;border:1px solid #e5e7eb;border-radius:8px;box-shadow:0 10px 24px rgba(15,23,42,.12);max-height:260px;overflow:auto}
.host-suggest-item{width:100%;display:grid;grid-template-columns:24px minmax(100px,1fr) minmax(100px,1fr) auto;gap:10px;align-items:center;padding:8px 10px;border:0;background:#fff;text-align:left;cursor:pointer;font-size:13px}
.host-suggest-item:hover{background:#f8fafc}
.suggest-check{width:20px;height:20px;border-radius:999px;border:1px solid #cbd5e1;display:inline-flex;align-items:center;justify-content:center;color:#64748b;font-size:12px}
.suggest-check.on{background:#eff6ff;border-color:#93c5fd;color:#2563eb}
.host-picker-overlay{position:fixed;inset:0;background:rgba(15,23,42,.35);display:flex;align-items:center;justify-content:center;padding:24px;z-index:1000}
.host-picker-modal{width:min(920px,100%);max-height:min(80vh,760px);display:flex;flex-direction:column;background:#fff;border:1px solid #e5e7eb;border-radius:12px;box-shadow:0 20px 50px rgba(15,23,42,.2);overflow:hidden}
.host-picker-modal-head{padding:14px 16px;border-bottom:1px solid #eef0f3;display:flex;align-items:flex-start;justify-content:space-between;gap:12px}
.host-picker-modal-head h3{margin:0 0 4px 0;font-size:18px}
.host-name{color:#111827;word-break:break-word}
.host-ip,.host-meta{font-size:12px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.host-meta{display:flex;gap:6px;justify-content:flex-end}
.host-tag{background:#f1f5f9;color:#475569;border-radius:4px;padding:1px 6px;font-size:11px}
@media (max-width: 900px){
  .host-picker-overlay{padding:12px}
}
</style>
