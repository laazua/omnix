<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { api } from '../api/client'
import EmptyState from '../components/EmptyState.vue'
import Pager from '../components/Pager.vue'

const runs = ref<any[]>([])
const error = ref('')
const detail = ref<any>(null)
const page = ref(1)
const pageSize = ref(10)
const pagedRuns = computed(() => runs.value.slice((page.value-1)*pageSize.value, page.value*pageSize.value))

function evidenceItems(r:any){
  try { const v = JSON.parse(r?.evidence_json || '[]'); return Array.isArray(v) ? v : [] } catch { return [] }
}

async function load(){
  error.value=''
  try{ const d = await api.diagnosisRuns(); runs.value = d.items || [] }
  catch(e:any){ error.value = e.message }
}

async function openDetail(id:number){
  error.value=''
  try{ detail.value = await api.diagnosisRun(id) }
  catch(e:any){ error.value = e.message }
}

onMounted(load)
</script>

<template>
  <h1>AI诊断日志</h1>
  <div v-if="error" class="flash error">{{error}}</div>

  <section class="card">
    <h2>诊断记录</h2>
    <table v-if="runs.length">
      <thead><tr><th>时间</th><th>连接</th><th>发起人</th><th>状态</th><th>现象</th><th>操作</th></tr></thead>
      <tbody>
        <tr v-for="r in pagedRuns" :key="r.id">
          <td>{{ r.created_at }}</td>
          <td>{{ r.connection_id }}</td>
          <td>{{ r.requester }}</td>
          <td><span :class="['badge', r.status==='success' ? 'status-已完成' : (r.status==='running' ? 'status-处理中' : 'status-已驳回')]">{{ r.status }}</span></td>
          <td style="max-width:360px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis" :title="r.symptom">{{ r.symptom }}</td>
          <td><button class="btn ghost" @click="openDetail(r.id)">查看</button></td>
        </tr>
      </tbody>
    </table>
    <Pager v-if="runs.length" :total="runs.length" v-model:page="page" v-model:pageSize="pageSize" />
    <EmptyState v-else title="暂无诊断记录" desc="发起一次诊断后，记录会显示在这里。" />
  </section>

  <section v-if="detail" class="card">
    <div class="diag-result-head">
      <h2 style="margin:0">诊断详情 #{{detail.id}}</h2>
      <span :class="['badge', detail.status==='success' ? 'status-已完成' : 'status-已驳回']">{{ detail.status === 'success' ? '成功' : (detail.status === 'running' ? '运行中' : '失败') }}</span>
    </div>
    <p class="muted">连接：{{detail.connection_id}} · 发起人：{{detail.requester}} · 时间：{{detail.created_at}}</p>
    <div class="diag-block">
      <div class="diag-block-title">故障现象</div>
      <pre class="diag-pre">{{ detail.symptom || '—' }}</pre>
    </div>
    <p v-if="detail.error" class="flash error">{{ detail.error }}</p>
    <div class="diag-block">
      <div class="diag-block-title">诊断报告</div>
      <pre class="diag-pre">{{ detail.report || '无报告内容' }}</pre>
    </div>
    <div class="diag-block">
      <div class="diag-block-title">采集证据（{{ evidenceItems(detail).length }} 项）</div>
      <div v-if="!evidenceItems(detail).length" class="muted">无证据数据</div>
      <details v-for="(it, idx) in evidenceItems(detail)" :key="idx" class="diag-evidence">
        <summary>
          <span>{{ it.name || `证据 ${idx+1}` }}</span>
          <span class="muted" style="margin-left:8px">{{ it.error ? '采集异常' : '已采集' }}</span>
        </summary>
        <div class="diag-evidence-body">
          <div v-if="it.cmd" class="muted small">命令：<code>{{ it.cmd }}</code></div>
          <div v-if="it.error" class="flash error" style="margin:8px 0">错误：{{ it.error }}</div>
          <pre class="diag-pre">{{ it.output || '（无输出）' }}</pre>
        </div>
      </details>
    </div>
  </section>
</template>

<style scoped>
.diag-result-head { display:flex; align-items:center; gap:10px; }
.diag-block { margin-top: 14px; }
.diag-block-title { font-size: 14px; font-weight: 600; color: #334155; margin-bottom: 8px; }
.diag-pre { margin:0; white-space: pre-wrap; word-break: break-word; background:#f8fafc; border:1px solid var(--line); border-radius:8px; padding:12px; font-size:12px; line-height:1.6; max-height: 420px; overflow:auto; }
.diag-evidence { border:1px solid var(--line); border-radius:8px; margin-top:8px; background:#fff; }
.diag-evidence summary { padding:10px 12px; cursor:pointer; font-size:14px; color:var(--fg); }
.diag-evidence-body { padding: 0 12px 12px; }
</style>
