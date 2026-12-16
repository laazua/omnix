<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../api/client'
import { auth } from '../store/auth'
import PageHeader from '../components/PageHeader.vue'
import EmptyState from '../components/EmptyState.vue'
import LoadingBlock from '../components/LoadingBlock.vue'
import { confirmDialog, pushToast } from '../store/ui'
import Pager from '../components/Pager.vue'
const route=useRoute(); const router=useRouter()
const r = ref<any>(null); const logs = ref<any[]>([]); const actionLogs = ref<any[]>([]); const actions = ref<any[]>([])
const page=ref(1); const pageSize=ref(10)
const actionPage=ref(1); const actionPageSize=ref(10)
const pagedLogs=computed(()=>logs.value.slice((page.value-1)*pageSize.value, page.value*pageSize.value))
const pagedActionLogs=computed(()=>actionLogs.value.slice((actionPage.value-1)*actionPageSize.value, actionPage.value*actionPageSize.value))
const flash = ref(''); const error = ref(''); const notFound = ref(false)
async function load(){
  try {
    const d = await api.resource(route.params.id)
    r.value=d.resource; logs.value=d.logs||[]; actionLogs.value=d.actionLogs||[]; actions.value=d.actions||[]
  } catch(e:any){ if(e.status===404) notFound.value=true; else error.value=e.message }
}
function tags(){ try { return JSON.parse(r.value?.tags||'[]') } catch { return [] } }
async function doDelete(){ const ok = await confirmDialog({title:'删除资源', message:'确认删除该资源？删除后不可恢复。', okText:'删除', tone:'danger'}); if(!ok) return; try { await api.deleteResource(r.value.id); pushToast('资源已删除','success'); router.push('/resources?flash=已删除') } catch(e:any){ error.value=e.message; pushToast(e.message,'error') } }
async function doRelease(){
  // create release ticket via tickets API? original did POST /tickets form. easier: create ticket
  try { const d = await api.createTicket({type:'回收', resource_id:r.value.id}); router.push(`/tickets/${d.id}`) }
  catch(e:any){ error.value=e.message }
}
async function runAction(a:any){
  flash.value=''; error.value=''
  try {
    const d = await api.runAction(r.value.id, a.id)
    if (d.redirect) { window.location.href = d.redirect; return }
    flash.value = d.message || '已触发'
    await load()
  } catch(e:any){ error.value=e.message; await load() }
}
onMounted(async()=>{ await load(); if(route.query.flash) flash.value=String(route.query.flash) })
</script>
<template>
<div v-if="notFound">资源不存在</div>
<div v-else-if="error && !r" class="flash error">{{error}}</div>
<div v-else-if="r">
  <div class="page-head">
    <h1>{{r.name}}</h1>
    <div class="actions">
      <template v-if="auth.can('resource.manage')">
        <a class="btn" :href="`/resources/${r.id}/edit`" @click.prevent="router.push(`/resources/${r.id}/edit`)">编辑</a>
        <form style="display:inline" @submit.prevent="doDelete"><button class="btn danger" type="submit">删除</button></form>
      </template>
      <form v-if="r.status==='在用'" style="display:inline" @submit.prevent="doRelease"><button class="btn ghost" type="submit">申请回收</button></form>
      <form v-for="a in actions" :key="a.ID||a.id" style="display:inline" @submit.prevent="runAction(a)"><button class="btn ghost" type="submit">{{a.Name||a.name}}</button></form>
    </div>
  </div>
  <div v-if="flash" class="flash">{{flash}}</div>
  <div v-if="error" class="flash error">{{error}}</div>
  <table class="detail">
    <tbody>
      <tr><th>类型</th><td>{{r.type}}</td><th>状态</th><td><span :class="['badge','status-'+r.status]">{{r.status}}</span></td></tr>
      <tr><th>负责人</th><td>{{r.owner}}</td><th>部门</th><td>{{r.department}}</td></tr>
      <tr><th>IP</th><td>{{r.ip||'—'}}</td><th>内网IP</th><td>{{r.private_ip||'—'}}</td></tr>
      <tr><th>规格</th><td>{{r.spec||'—'}}</td><th>地域</th><td>{{r.region||'—'}}</td></tr>
      <tr><th>云厂商</th><td>{{r.provider||'—'}}</td><th>实例ID</th><td>{{r.external_id||'—'}}</td></tr>
      <tr><th>云账号ID</th><td>{{r.cloud_account_id ?? '—'}}</td><th>退出持有</th><td>{{r.released_at||'—'}}</td></tr>
      <tr><th>购买日期</th><td>{{r.purchased_on||'—'}}</td><th>到期日期</th><td>{{r.expires_on||'—'}}</td></tr>
      <tr><th>计费周期</th><td>{{r.billing_cycle||'—'}}</td><th>成本</th><td>{{r.cost_amount ? (r.cost_amount+' '+(r.currency||'CNY')) : '—'}}</td></tr>
      <tr><th>标签</th><td colspan="3"><span v-for="t in tags()" :key="t" class="tag">{{t}}</span></td></tr>
      <tr><th>备注</th><td colspan="3">{{r.notes||'—'}}</td></tr>
    </tbody>
  </table>

  <h2>变更日志</h2>
  <table class="logs" v-if="logs.length">
    <thead><tr><th>时间</th><th>操作人</th><th>动作</th><th>变更</th></tr></thead>
    <tbody>
      <tr v-for="l in pagedLogs" :key="l.id">
        <td>{{l.created_at}}</td><td>{{l.actor}}</td><td>{{({create:'创建',update:'修改',delete:'删除'} as any)[l.action]||l.action}}</td>
        <td><div v-for="row in (l.rows||[])" :key="row.field"><code>{{row.field}}</code>: {{row.text}}</div></td>
      </tr>
    </tbody>
  </table>
  <EmptyState v-else title="暂无日志" />

  <h2>操作审计</h2>
  <table class="logs" v-if="actionLogs.length">
    <thead><tr><th>时间</th><th>更新时间</th><th>操作人</th><th>操作</th><th>状态</th><th>目标 / 原因</th></tr></thead>
    <tbody>
      <tr v-for="l in pagedActionLogs" :key="l.ID||l.id">
        <td>{{l.CreatedAt||l.created_at}}</td><td>{{l.UpdatedAt||l.updated_at}}</td><td>{{l.Actor||l.actor}}</td><td>{{l.ActionName||l.action_name}}</td><td>{{l.Status||l.status}}</td>
        <td><div v-if="l.TargetURL||l.target_url">{{l.TargetURL||l.target_url}}</div><div v-if="l.Reason||l.reason">{{l.Reason||l.reason}}</div><div v-if="(l.CallbackToken||l.callback_token) && auth.can('resource.manage')"><code>POST /action-callbacks/{{l.ID||l.id}} token={{l.CallbackToken||l.callback_token}}</code></div></td>
      </tr>
    </tbody>
  </table>
  <EmptyState v-else title="暂无操作审计" />
</div>
</template>
