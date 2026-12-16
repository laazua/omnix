<script setup lang="ts">
import { ref, onMounted, onUnmounted, computed } from 'vue'
import YAML from 'yaml'
import { api } from '../api/client'
import YamlEditor from '../components/YamlEditor.vue'
import PageHeader from '../components/PageHeader.vue'
import Drawer from '../components/Drawer.vue'
import { confirmDialog, pushToast } from '../store/ui'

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
const taskQuery = ref('')
const form = ref<any>({ name:'', type:'ansible_host', credential_id:0, resource_ids:[] as number[], playbook:'', playbook_content:'', playbook_mode:'', ansible_bin:'ansible-playbook', pythonpath:'', extra_vars:'{}', namespace:'default', deployment:'', container:'', image:'', tag:'', kubectl_bin:'kubectl' })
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
  if (!q) return items
  return items.filter((p:any) => String(p.name||'').toLowerCase().includes(q))
})
function selectPlaybook(name:string){ form.value.playbook = name; pbQuery.value = name; pbOpen.value = false }
function onPbFocus(){ pbOpen.value = true; if (pbQuery.value === form.value.playbook) pbQuery.value = '' }
function onPbBlur(){ window.setTimeout(()=>{ pbOpen.value=false; if(!pbQuery.value) pbQuery.value=form.value.playbook||'' }, 150) }
let timer: any = null

const hasRunning = computed(() => tasks.value.some((t:any)=>t.status==='running') || detail.value?.status==='running')
const filteredTasks = computed(() => {
  const q = taskQuery.value.trim().toLowerCase()
  if (!q) return tasks.value
  return tasks.value.filter((t:any) => [t.name, t.type, t.status, t.created_by, t.id].filter(v=>v!==undefined&&v!==null).join(' ').toLowerCase().includes(q))
})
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
  return { namespace: form.value.namespace, deployment: form.value.deployment, container: form.value.container, image: form.value.image, tag: form.value.tag, kubectl_bin: form.value.kubectl_bin || 'kubectl' }
}
function resetForm(){
  editing.value=null
  yamlMsg.value=''; yamlErr.value=false; pbMsg.value=''; pbErr.value=false; pbQuery.value=''
  showTaskDrawer.value=false
  form.value = { name:'', type:'ansible_host', credential_id:(credentials.value[0]?.id||0), resource_ids:[], playbook:'', playbook_content:'', playbook_mode:'', ansible_bin:'ansible-playbook', pythonpath:'', extra_vars:'{}', namespace:'default', deployment:'', container:'', image:'', tag:'', kubectl_bin:'kubectl' }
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
      namespace: cfg.namespace || 'default', deployment: cfg.deployment || '', container: cfg.container || '', image: cfg.image || '', tag: cfg.tag || '', kubectl_bin: cfg.kubectl_bin || 'kubectl'
    }
    await loadPlaybooks()
    pbQuery.value = form.value.playbook || ''
    showTaskDrawer.value = true
  }catch(e:any){ error.value=e.message }
}

async function removeTask(t:any){
  const ok = await confirmDialog({title:'删除发布任务', message:`确认删除任务「${t.name}」？相关运行日志也会一并删除。`, okText:'删除', tone:'danger'});
  if(!ok) return
  error.value=''; flash.value=''
  try{
    await api.deleteReleaseTask(t.id)
    flash.value='任务已删除'
    pushToast('任务已删除','success')
    if(editing.value?.id===t.id) resetForm()
    if(detail.value?.id===t.id){ detail.value=null; showLog.value=false }
    await load()
  }catch(e:any){ error.value=e.message; pushToast(e.message,'error') }
}

async function openDetail(id:number, silent=false){
  try{
    const d = await api.releaseTask(id)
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
function hostLabel(id:number){
  const r = resources.value.find((x:any)=>Number(x.id)===Number(id))
  return r ? `${r.name}(${r.ip||r.private_ip||r.public_ip||'-'})` : `#${id}`
}
function detailHostLabels(d:any){
  const ids = Array.isArray(d?.resource_ids) && d.resource_ids.length ? d.resource_ids : (d?.resource_id ? [d.resource_id] : [])
  return ids.map((id:any)=>hostLabel(Number(id)))
}
function resourceTags(r:any): string[] {
  try { const v = JSON.parse(r.tags || '[]'); return Array.isArray(v) ? v.filter(Boolean).map(String) : [] } catch { return [] }
}
const activeTag = ref<string>('全部')
const showHostPicker = ref(false)
const hostQuery = ref('')
const selectableResources = computed(() => resources.value.filter((r:any) => r.status !== '已回收'))
const hostSuggestions = computed(() => {
  const q = hostQuery.value.trim().toLowerCase()
  if (!q) return []
  const selected = new Set((form.value.resource_ids||[]).map((n:any)=>Number(n)))
  return selectableResources.value.filter((r:any) => {
    const hay = [r.name, r.ip, r.private_ip, r.public_ip, r.env, ...(resourceTags(r))].filter(Boolean).join(' ').toLowerCase()
    return hay.includes(q)
  }).slice(0, 8).map((r:any) => ({...r, _selected: selected.has(Number(r.id))}))
})
function addHost(id:number){
  const ids = new Set<number>((form.value.resource_ids||[]).map((n:any)=>Number(n)))
  ids.add(Number(id))
  form.value.resource_ids = Array.from(ids)
}
function toggleHostById(id:number){
  const ids = new Set<number>((form.value.resource_ids||[]).map((n:any)=>Number(n)))
  const n = Number(id)
  if(ids.has(n)) ids.delete(n); else ids.add(n)
  form.value.resource_ids = Array.from(ids)
}
function pickFirstSuggestion(){
  const first = hostSuggestions.value[0]
  if(!first) return
  toggleHostById(Number(first.id))
  hostQuery.value = ''
}
const groupedResources = computed(() => {
  const groups = new Map<string, any[]>()
  for (const r of selectableResources.value) {
    const tags = resourceTags(r)
    const key = tags[0] || '未分组'
    if (!groups.has(key)) groups.set(key, [])
    groups.get(key)!.push(r)
  }
  return Array.from(groups.entries()).map(([tag, items]) => ({ tag, items }))
})
const visibleItems = computed(() => {
  if (activeTag.value === '全部') return selectableResources.value
  const g = groupedResources.value.find((x:any)=>x.tag===activeTag.value)
  return g ? g.items : []
})
const activeGroupLabel = computed(() => activeTag.value === '全部' ? '全部主机' : activeTag.value)
function groupAllSelected(items:any[]){ return items.length>0 && items.every((r:any) => (form.value.resource_ids||[]).map(Number).includes(Number(r.id))) }
function toggleGroup(items:any[], checked:boolean){
  const ids = new Set<number>((form.value.resource_ids||[]).map((n:any)=>Number(n)))
  for(const r of items){ const id=Number(r.id); if(checked) ids.add(id); else ids.delete(id) }
  form.value.resource_ids = Array.from(ids)
}
function selectedInGroup(items:any[]){ return items.filter((r:any)=>(form.value.resource_ids||[]).map(Number).includes(Number(r.id))).length }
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
          <option value="ansible_host">Ansible 主机发布</option>
          <option value="kubernetes">Kubernetes 发布</option>
        </select>
      </label>
      <label>凭证
        <select v-model.number="form.credential_id" required>
          <option :value="0">请选择</option>
          <option v-for="c in credentials" :key="c.id" :value="c.id">{{c.name}} ({{c.type}})</option>
        </select>
      </label>
      <div v-if="form.type==='ansible_host'" class="wide">
        <div class="host-picker-head">
          <span class="field-label">目标主机（已选 {{(form.resource_ids||[]).length}} / {{selectableResources.length}}）</span>
          <div class="host-picker-actions">
            <button type="button" class="btn ghost btn-xs" @click="showHostPicker=true">选择主机</button>
            <button type="button" class="btn ghost btn-xs" @click="form.resource_ids=[]">清空</button>
          </div>
        </div>
        <div class="selected-hosts-wrap">
          <div class="selected-hosts" :class="{empty:!(form.resource_ids||[]).length}">
            <template v-if="(form.resource_ids||[]).length">
              <span v-for="id in (form.resource_ids||[])" :key="id" class="selected-host-chip">
                <span class="selected-host-name">{{hostLabel(Number(id))}}</span>
                <button type="button" class="chip-remove" @click="form.resource_ids=(form.resource_ids||[]).filter((x:any)=>Number(x)!==Number(id))" :aria-label="`移除 ${hostLabel(Number(id))}`">×</button>
              </span>
            </template>
            <input v-model="hostQuery" class="host-search-input" type="text" :placeholder="(form.resource_ids||[]).length ? '搜索并添加主机...' : '搜索主机名/IP/标签进行选择...'" @keydown.enter.prevent="pickFirstSuggestion()" @keydown.esc="hostQuery=''">
          </div>
          <div v-if="hostQuery.trim()" class="host-suggest">
            <button v-for="r in hostSuggestions" :key="r.id" type="button" class="host-suggest-item" @click="toggleHostById(Number(r.id)); hostQuery=''">
              <span class="suggest-check" :class="{on:r._selected}">{{r._selected ? '✓' : '+'}}</span>
              <span class="host-name">{{r.name}}</span>
              <span class="host-ip muted">{{r.ip || r.private_ip || r.public_ip || '-'}}</span>
              <span class="host-tag">{{(resourceTags(r)[0] || '未分组')}}</span>
            </button>
            <div v-if="!hostSuggestions.length" class="muted" style="padding:8px 10px;font-size:12px">无匹配主机</div>
          </div>
        </div>
      </div>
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

      <label v-if="form.type==='kubernetes'">Namespace<input v-model="form.namespace" placeholder="default"></label>
      <label v-if="form.type==='kubernetes'">Deployment<input v-model="form.deployment" required></label>
      <label v-if="form.type==='kubernetes'">Container<input v-model="form.container" required></label>
      <label v-if="form.type==='kubernetes'">Image<input v-model="form.image" placeholder="registry.example.com/app" required></label>
      <label v-if="form.type==='kubernetes'">Tag<input v-model="form.tag" placeholder="v1.0.0" required></label>
      <label v-if="form.type==='kubernetes'" class="wide">kubectl 执行路径<input v-model="form.kubectl_bin" placeholder="kubectl 或 /usr/local/bin/kubectl"></label>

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
        <tr v-for="t in filteredTasks" :key="t.id">
          <td>{{t.id}}</td>
          <td><a href="#" @click.prevent="startEdit(t.id)">{{t.name}}</a></td>
          <td>{{t.type}}</td>
          <td>
            <span>{{statusText(t.status)}}</span>
            <span v-if="t.status==='running'" class="muted"> ⏳</span>
          </td>
          <td>{{t.created_by}}</td>
          <td>{{t.updated_at}}</td>
          <td>
            <button class="btn ghost" @click="runTask(t)" :disabled="t.status==='running'">执行</button>
            <button class="btn ghost" @click="openDetail(t.id)">日志</button>
            <button class="btn ghost" @click="removeTask(t)" :disabled="t.status==='running'">删除</button>
          </td>
        </tr>
        <tr v-if="!filteredTasks.length"><td colspan="7" class="muted">{{ taskQuery.trim() ? '无匹配任务' : '暂无任务' }}</td></tr>
      </tbody>
    </table>
  </section>

  <section v-if="detail" class="card">
    <h2 style="display:flex;align-items:center;gap:8px;flex-wrap:wrap">
      <span>任务详情 #{{detail.id}} - {{detail.name}}</span>
      <button class="btn ghost" type="button" @click="showLog=!showLog">{{showLog ? '折叠日志' : '展开日志'}}</button>
    </h2>
    <p class="muted">状态：{{statusText(detail.status)}}<span v-if="detail.status==='running'">（自动刷新中）</span> · 开始：{{detail.started_at||'—'}} · 结束：{{detail.finished_at||'—'}}</p>
    <p v-if="detail.type==='ansible_host'" class="muted">目标主机：{{ detailHostLabels(detail).join('、') || '—' }}</p>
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

  <div v-if="showHostPicker" class="host-picker-overlay" @click.self="showHostPicker=false">
    <div class="host-picker-modal" role="dialog" aria-label="选择目标主机">
      <div class="host-picker-modal-head">
        <div>
          <h3>选择目标主机</h3>
          <div class="muted">已选 {{(form.resource_ids||[]).length}} / {{selectableResources.length}} 台</div>
        </div>
        <button type="button" class="btn ghost" @click="showHostPicker=false">完成</button>
      </div>
      <div class="tag-tabs">
        <button type="button" class="tag-tab" :class="{active:activeTag==='全部'}" @click="activeTag='全部'">全部 <span class="tag-tab-count">{{selectableResources.length}}</span></button>
        <button v-for="g in groupedResources" :key="g.tag" type="button" class="tag-tab" :class="{active:activeTag===g.tag}" @click="activeTag=g.tag">
          {{g.tag}} <span class="tag-tab-count">{{selectedInGroup(g.items)}}/{{g.items.length}}</span>
        </button>
      </div>
      <div class="host-list-head">
        <label class="host-group-check" title="全选/取消当前列表">
          <input type="checkbox" :checked="groupAllSelected(visibleItems)" @change="toggleGroup(visibleItems, ($event.target as HTMLInputElement).checked)">
          <span class="host-list-title">{{activeGroupLabel}}</span>
        </label>
        <div class="host-picker-actions">
          <span class="muted">{{visibleItems.length}} 台</span>
          <button type="button" class="btn ghost btn-xs" @click="toggleGroup(visibleItems,true)">选中当前</button>
          <button type="button" class="btn ghost btn-xs" @click="toggleGroup(visibleItems,false)">取消当前</button>
        </div>
      </div>
      <div class="host-group-items picker-list">
        <label v-for="r in visibleItems" :key="r.id" class="host-opt">
          <input type="checkbox" :value="Number(r.id)" v-model="form.resource_ids">
          <span class="host-name">{{r.name}}</span>
          <span class="host-ip muted">{{r.ip || r.private_ip || r.public_ip || '-'}}</span>
          <span class="host-meta muted">
            <span v-if="activeTag==='全部'" class="host-tag">{{(resourceTags(r)[0] || '未分组')}}</span>
            <span v-if="r.env">{{r.env}}</span>
          </span>
        </label>
        <div v-if="!visibleItems.length" class="muted" style="padding:10px 6px">暂无可选主机</div>
      </div>
    </div>
  </div>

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
.host-picker-head{display:flex;align-items:center;justify-content:space-between;gap:12px;margin-bottom:8px;min-height:32px}
.host-picker-actions{display:flex;gap:8px;align-items:center;flex-wrap:wrap}
.btn-xs{padding:2px 10px;font-size:12px;line-height:1.6}
.selected-hosts-wrap{position:relative}
.selected-hosts{min-height:42px;max-height:96px;overflow:auto;border:1px solid #e5e7eb;border-radius:8px;background:#fff;padding:8px;display:flex;flex-wrap:wrap;gap:8px;align-content:flex-start}
.selected-hosts.empty{align-items:center}
.host-search-input{border:0;outline:none;min-width:180px;flex:1 1 180px;padding:4px 2px;font-size:13px;background:transparent;color:#111827}
.host-suggest{position:absolute;left:0;right:0;top:calc(100% + 4px);z-index:20;background:#fff;border:1px solid #e5e7eb;border-radius:8px;box-shadow:0 10px 24px rgba(15,23,42,.12);max-height:260px;overflow:auto}
.host-suggest-item{width:100%;display:grid;grid-template-columns:24px minmax(100px,1fr) minmax(100px,1fr) auto;gap:10px;align-items:center;padding:8px 10px;border:0;background:#fff;text-align:left;cursor:pointer;font-size:13px}
.host-suggest-item:hover{background:#f8fafc}
.suggest-check{width:20px;height:20px;border-radius:999px;border:1px solid #cbd5e1;display:inline-flex;align-items:center;justify-content:center;color:#64748b;font-size:12px}
.suggest-check.on{background:#eff6ff;border-color:#93c5fd;color:#2563eb}
.selected-host-chip{display:inline-flex;align-items:center;gap:6px;max-width:100%;padding:4px 8px;border-radius:999px;background:#f1f5f9;color:#334155;font-size:12px;line-height:1.4}
.selected-host-name{overflow:hidden;text-overflow:ellipsis;white-space:nowrap;max-width:260px}
.chip-remove{border:0;background:transparent;color:#64748b;cursor:pointer;padding:0 2px;font-size:14px;line-height:1}
.chip-remove:hover{color:#dc2626}
.host-picker-overlay{position:fixed;inset:0;background:rgba(15,23,42,.35);display:flex;align-items:center;justify-content:center;padding:24px;z-index:1000}
.host-picker-modal{width:min(920px,100%);max-height:min(80vh,760px);display:flex;flex-direction:column;background:#fff;border:1px solid #e5e7eb;border-radius:12px;box-shadow:0 20px 50px rgba(15,23,42,.2);overflow:hidden}
.host-picker-modal-head{padding:14px 16px;border-bottom:1px solid #eef0f3;display:flex;align-items:flex-start;justify-content:space-between;gap:12px}
.host-picker-modal-head h3{margin:0 0 4px 0;font-size:18px}
.tag-tabs{display:flex;gap:6px;padding:10px 12px;border-bottom:1px solid #eef0f3;overflow-x:auto;white-space:nowrap;background:#fafafa}
.tag-tab{border:1px solid #e5e7eb;background:#fff;color:#475569;border-radius:999px;padding:4px 10px;font-size:12px;cursor:pointer;display:inline-flex;align-items:center;gap:6px;flex:0 0 auto}
.tag-tab:hover{border-color:#cbd5e1;color:#111827}
.tag-tab.active{background:#eff6ff;border-color:#93c5fd;color:#1d4ed8}
.tag-tab-count{font-size:11px;color:inherit;opacity:.85}
.host-list-head{padding:8px 12px;border-bottom:1px solid #eef0f3;display:flex;align-items:center;justify-content:space-between;gap:12px;background:#fff}
.host-group-check{display:inline-flex;align-items:center;gap:8px;cursor:pointer;font-size:13px;color:#334155}
.host-group-check input,.host-opt input{width:16px;height:16px;margin:0;flex:0 0 auto}
.host-list-title{font-weight:600}
.host-group-items{padding:4px 8px}
.picker-list{overflow:auto;max-height:52vh;min-height:180px}
.host-opt{display:grid;grid-template-columns:18px minmax(120px,1.2fr) minmax(120px,1fr) minmax(90px,.7fr);align-items:center;gap:10px;padding:7px 6px;font-size:13px;border-radius:6px;cursor:pointer}
.host-opt:hover{background:#f8fafc}
.host-name{color:#111827;word-break:break-word}
.host-ip,.host-meta{font-size:12px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.host-meta{display:flex;gap:6px;justify-content:flex-end}
.host-tag{background:#f1f5f9;color:#475569;border-radius:4px;padding:1px 6px;font-size:11px}
@media (max-width: 900px){
  .host-picker-overlay{padding:12px}
  .host-opt{grid-template-columns:18px 1fr;}
  .host-ip,.host-meta{grid-column:2;justify-content:flex-start}
  .selected-host-name{max-width:180px}
}
</style>
