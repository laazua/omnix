<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { api } from '../api/client'
import Pager from '../components/Pager.vue'

const tasks = ref<any[]>([])
const detail = ref<any>(null)
const error = ref('')
const showLog = ref(true)
const page = ref(1)
const pageSize = ref(10)
const pagedTasks = computed(() => tasks.value.slice((page.value-1)*pageSize.value, page.value*pageSize.value))

async function load(){
  error.value=''
  try{ const d = await api.releaseTasks(); tasks.value=d.items||[] }catch(e:any){ error.value=e.message }
}
async function openDetail(id:number){
  try{ detail.value = await api.releaseTask(id); showLog.value = true }catch(e:any){ error.value=e.message }
}
onMounted(load)
</script>
<template>
  <h1>日志管理</h1>
  <div v-if="error" class="flash error">{{error}}</div>
  <section class="card">
    <h2>发布日志</h2>
    <table>
      <thead><tr><th>ID</th><th>任务</th><th>类型</th><th>状态</th><th>结束时间</th><th>操作</th></tr></thead>
      <tbody>
        <tr v-for="t in pagedTasks" :key="t.id">
          <td>{{t.id}}</td>
          <td>{{t.name}}</td>
          <td>{{t.type}}</td>
          <td>{{t.status}}</td>
          <td>{{t.finished_at || t.updated_at}}</td>
          <td><button class="btn ghost" @click="openDetail(t.id)">查看日志</button></td>
        </tr>
        <tr v-if="!tasks.length"><td colspan="6" class="muted">暂无日志</td></tr>
      </tbody>
    </table>
    <Pager :total="tasks.length" v-model:page="page" v-model:pageSize="pageSize" />
  </section>
  <section v-if="detail" class="card">
    <h2 style="display:flex;align-items:center;gap:8px;flex-wrap:wrap"><span>日志 #{{detail.id}} - {{detail.name}}</span><button class="btn ghost" type="button" @click="showLog=!showLog">{{showLog ? '折叠日志' : '展开日志'}}</button></h2>
    <p class="muted">状态：{{detail.status}} · 开始：{{detail.started_at||'—'}} · 结束：{{detail.finished_at||'—'}}</p>
    <div v-if="(detail.runs||[]).length" style="margin:10px 0;display:flex;gap:8px;flex-wrap:wrap">
      <button v-for="r in detail.runs" :key="r.id" class="btn ghost" @click="detail._runId=r.id; detail._log=r.log_text; detail._status=r.status; showLog=true">{{'#'+r.id+' '+r.status+' '+(r.started_at||r.created_at)}}</button>
    </div>
    <pre v-if="showLog" style="white-space:pre-wrap;background:#111;color:#eee;padding:12px;border-radius:8px;max-height:500px;overflow:auto">{{detail._log || detail.log_text || '暂无日志'}}</pre>
  </section>
</template>
