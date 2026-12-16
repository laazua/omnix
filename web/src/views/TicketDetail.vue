<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../api/client'
import { auth } from '../store/auth'
import Pager from '../components/Pager.vue'
const route=useRoute(); const router=useRouter()
const t=ref<any>(null); const logs=ref<any[]>([]); const candidates=ref<any[]>([]); const resource=ref<any>(null)
const reason=ref(''); const resourceId=ref<number|undefined>(undefined); const flash=ref(''); const error=ref('')
const page=ref(1); const pageSize=ref(10)
const pagedLogs=computed(()=>logs.value.slice((page.value-1)*pageSize.value, page.value*pageSize.value))
async function load(){
  error.value=''
  try {
    const d=await api.ticket(route.params.id)
    t.value=d.ticket; logs.value=d.logs||[]; candidates.value=d.candidates||[]; resource.value=d.resource
  } catch(e:any) { error.value = e.message || '请求失败' }
}
async function act(fn:()=>Promise<any>, msg?:string){
  error.value=''; flash.value=''
  try{ await fn(); flash.value=msg||''; await load() } catch(e:any){ error.value=e.message }
}
onMounted(load)
</script>
<template>
<div v-if="error && !t" class="flash error">{{error}}</div>
<div v-if="t">
  <h1>工单 #{{t.id}}</h1>
  <div v-if="flash" class="flash">{{flash}}</div>
  <div v-if="error" class="flash error">{{error}}</div>
  <p>类型：{{t.type}}　状态：<span :class="['badge','status-'+t.status]">{{t.status}}</span></p>
  <p>申请人：{{t.requester}}　部门：{{t.department}}</p>
  <p v-if="t.spec">规格：{{t.spec}}　数量：{{t.quantity}}</p>
  <p v-if="t.purpose">用途：<span>{{t.purpose}}</span></p>
  <p v-if="resource"><a :href="`/resources/${resource.id}`" @click.prevent="router.push(`/resources/${resource.id}`)">资源 #{{resource.id}} {{resource.name}}</a></p>

  <div class="actions" style="margin:12px 0">
    <form v-if="auth.can('resource.tickets.approve') && t.status==='待审批'" style="display:inline" @submit.prevent="act(()=>api.ticketApprove(t.id),'已通过审批')"><button type="submit">通过审批</button></form>
    <form v-if="auth.can('resource.tickets.approve') && t.status==='待审批'" style="display:inline" @submit.prevent="act(()=>api.ticketReject(t.id, reason),'已驳回')"><input name="reason" v-model="reason" placeholder="驳回原因"><button type="submit">驳回</button></form>
    <form v-if="auth.can('resource.tickets.manage') && t.status==='待处理'" style="display:inline" @submit.prevent="act(()=>api.ticketStart(t.id),'已开始处理')"><button type="submit">开始处理</button></form>
    <form v-if="auth.can('resource.tickets.manage') && t.status==='处理中' && t.type==='申请'" style="display:inline" @submit.prevent="act(()=>api.ticketFulfill(t.id, resourceId),'已完成')">
      <select name="resource_id" v-model="resourceId"><option :value="undefined">选择资源</option><option v-for="c in candidates" :key="c.id" :value="c.id">{{c.name}} ({{c.id}})</option></select>
      <button type="submit">完成分配</button>
    </form>
    <form v-if="auth.can('resource.tickets.manage') && t.status==='处理中' && t.type==='回收'" style="display:inline" @submit.prevent="act(()=>api.ticketFulfill(t.id, undefined),'已完成')"><button type="submit">完成回收</button></form>
    <form v-if="t.status!=='已完成' && t.status!=='已取消' && t.status!=='已驳回' && (auth.canAny('resource.tickets.manage','resource.tickets.approve') || t.requester===auth.user?.username)" style="display:inline" @submit.prevent="act(()=>api.ticketCancel(t.id),'已取消')"><button type="submit">取消工单</button></form>
  </div>

  <h2>日志</h2>
  <table class="logs" v-if="logs.length">
    <thead><tr><th>时间</th><th>操作人</th><th>动作</th><th>变更</th></tr></thead>
    <tbody>
      <tr v-for="l in pagedLogs" :key="l.id">
        <td>{{l.created_at}}</td><td>{{l.actor}}</td>
        <td>{{({approve:'审批通过',reject:'驳回',start:'开始处理',fulfill:'完成',cancel:'取消'} as any)[l.action]||l.action}}</td>
        <td><div v-for="row in (l.rows||[])" :key="row.field"><code>{{row.field}}</code>: {{row.text}}</div></td>
      </tr>
    </tbody>
  </table>
  <p v-else class="empty">暂无日志。</p>
</div>
</template>
