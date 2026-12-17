<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { api } from '../api/client'
import { auth } from '../store/auth'
import PageHeader from '../components/PageHeader.vue'
import EmptyState from '../components/EmptyState.vue'
import Pager from '../components/Pager.vue'
import LoadingBlock from '../components/LoadingBlock.vue'
import { confirmDialog, pushToast } from '../store/ui'

const canModel = () => auth.user?.permissions?.includes('assistant.model') || auth.user?.permissions?.includes('assistant')
const canConn = () => auth.user?.permissions?.includes('assistant.connection') || auth.user?.permissions?.includes('assistant')
const canRun = () => auth.user?.permissions?.includes('assistant.run') || auth.user?.permissions?.includes('assistant')

const model = ref<any>({ base_url: '', model: '', has_api_key: false })
const modelKey = ref('')
const connections = ref<any[]>([])
const page = ref(1)
const pageSize = ref(10)
const pagedConnections = computed(() => connections.value.slice((page.value-1)*pageSize.value, page.value*pageSize.value))
const err = ref('')
const msg = ref('')
const loading = ref(false)

const form = ref<any>({ name: '', type: 'ssh', host: '', port: 22, username: '', kube_context: '', secret: '', credential_id: '' })
const credentialOptions = ref<any[]>([])
const credFilter = computed(() => form.value.type === 'k8s' ? 'kubernetes' : 'ssh')

async function loadCredentialOptions() {
  if (!canConn()) return
  try {
    const d = await api.diagnosisCredentialOptions(credFilter.value)
    credentialOptions.value = d.items || []
  } catch (e: any) { err.value = e.message }
}
const diag = ref<any>({ connection_id: '', symptom: '' })
const report = ref<any>(null)

function evidenceItems(r: any) {
  if (!r?.evidence) return []
  try {
    const v = JSON.parse(r.evidence)
    return Array.isArray(v) ? v : []
  } catch {
    return [{ name: 'evidence', cmd: '', output: String(r.evidence), error: '' }]
  }
}

async function load() {
  err.value = ''
  try {
    if (canModel()) model.value = await api.diagnosisModel()
    if (canConn()) { const d = await api.diagnosisConnections(); connections.value = d.items || []; await loadCredentialOptions() }
  } catch (e: any) { err.value = e.message }
}

async function saveModel() {
  err.value = ''; msg.value = ''
  try {
    await api.updateDiagnosisModel({ base_url: model.value.base_url, model: model.value.model, api_key: modelKey.value })
    modelKey.value = ''
    msg.value = '模型配置已保存'
    pushToast('模型配置已保存', 'success')
    await load()
  } catch (e: any) { err.value = e.message; pushToast(e.message, 'error') }
}

async function saveConn() {
  err.value = ''; msg.value = ''
  try {
    const payload: any = { ...form.value, port: Number(form.value.port || 22), credential_id: Number(form.value.credential_id || 0) }
    if (!payload.credential_id) delete payload.credential_id
    await api.createDiagnosisConnection(payload)
    form.value = { name: '', type: 'ssh', host: '', port: 22, username: '', kube_context: '', secret: '', credential_id: '' }
    msg.value = '连接已创建'
    pushToast('连接已创建', 'success')
    await load()
  } catch (e: any) { err.value = e.message; pushToast(e.message, 'error') }
}

async function removeConn(id: number) {
  const ok = await confirmDialog({ title: '删除诊断连接', message: '确认删除该连接？删除后不可恢复。', okText: '删除', tone: 'danger' })
  if (!ok) return
  try { await api.deleteDiagnosisConnection(id); pushToast('连接已删除', 'success'); await load() } catch (e: any) { err.value = e.message; pushToast(e.message, 'error') }
}

async function runDiag() {
  err.value = ''; msg.value = ''; loading.value = true; report.value = null
  try {
    report.value = await api.createDiagnosisRun({ connection_id: Number(diag.value.connection_id), symptom: diag.value.symptom })
    msg.value = report.value?.status === 'success' ? '诊断完成' : '诊断已结束'
    if (report.value?.status !== 'success') pushToast(report.value?.error || '诊断失败', 'error')
    await load()
  } catch (e: any) { err.value = e.message; pushToast(e.message, 'error') } finally { loading.value = false }
}

onMounted(load)
</script>

<template>
  <div>
    <PageHeader title="AI 运维诊断" desc="管理诊断连接，对主机/K8s 故障进行只读采集并生成 AI 诊断建议。" />
    <p v-if="err" class="flash error">{{ err }}</p>
    <p v-if="msg" class="flash ok">{{ msg }}</p>

    <section class="card" v-if="canModel()">
      <h2>模型配置（OpenAI-compatible）</h2>
      <p class="muted" style="margin-top:-6px">API Key 加密存储，界面不回显明文。</p>
      <div class="form-grid">
        <label>Base URL<input v-model="model.base_url" placeholder="https://api.openai.com/v1"></label>
        <label>Model<input v-model="model.model" placeholder="gpt-4o-mini"></label>
        <label>API Key<input v-model="modelKey" type="password" :placeholder="model.has_api_key ? '已配置，留空则不修改' : '输入 API Key'"></label>
      </div>
      <div class="actions"><button @click="saveModel">保存配置</button></div>
    </section>

    <section class="card" v-if="canConn()">
      <h2>诊断连接</h2>
      <p class="muted" style="margin-top:-6px">凭据加密存储，仅用于只读诊断采集。</p>
      <div class="form-grid">
        <label>名称<input v-model="form.name" placeholder="如：prod-k8s / node-1"></label>
        <label>类型
          <select v-model="form.type" @change="form.credential_id=''; loadCredentialOptions()">
            <option value="ssh">SSH 主机</option>
            <option value="k8s">K8s 集群</option>
          </select>
        </label>
        <label v-if="form.type==='ssh'">主机<input v-model="form.host" placeholder="10.0.0.1"></label>
        <label v-if="form.type==='ssh'">端口<input v-model="form.port" type="number" min="1" max="65535"></label>
        <label v-if="form.type==='ssh'">用户名<input v-model="form.username" placeholder="root"></label>
        <label v-if="form.type==='k8s'">Kube Context<input v-model="form.kube_context" placeholder="可选，留空使用默认 context"></label>
        <label class="wide">认证凭证
          <select v-model="form.credential_id">
            <option value="">不绑定（使用下方手工密钥）</option>
            <option v-for="o in credentialOptions" :key="o.id" :value="o.id">{{ o.name }}（{{ o.auth_type || o.type }}{{ o.username ? ' / ' + o.username : '' }}）</option>
          </select>
        </label>
        <label v-if="!form.credential_id" class="wide">{{ form.type==='k8s' ? 'Kubeconfig（粘贴内容，仅旧连接兼容）' : 'SSH 密码/私钥（仅旧连接兼容）' }}<textarea v-model="form.secret" rows="4" :placeholder="form.type==='k8s' ? '粘贴 kubeconfig 内容' : '输入密码或私钥（PEM）'"></textarea></label>
      </div>
      <div class="actions"><button @click="saveConn">新增连接</button></div>
      <table v-if="connections.length" style="margin-top:12px">
        <thead><tr><th>名称</th><th>类型</th><th>目标</th><th>凭据</th><th></th></tr></thead>
        <tbody>
          <tr v-for="c in pagedConnections" :key="c.id">
            <td>{{ c.name }}</td>
            <td>{{ c.type }}</td>
            <td>{{ c.type==='ssh' ? `${c.host}:${c.port} (${c.username})` : (c.kube_context || 'default') }}</td>
            <td><span :class="['badge', c.has_secret ? 'status-在用' : 'status-已回收']">{{ c.credential_id ? ('凭证 #' + c.credential_id) : (c.has_secret ? '旧凭据（兼容）' : '未配置') }}</span></td>
            <td><button class="danger" @click="removeConn(c.id)">删除</button></td>
          </tr>
        </tbody>
      </table>
      <Pager v-if="connections.length" :total="connections.length" v-model:page="page" v-model:pageSize="pageSize" />
      <EmptyState v-else title="暂无诊断连接" desc="先创建 SSH 或 K8s 连接，再发起诊断。" />
    </section>

    <section class="card" v-if="canRun()">
      <h2>发起诊断</h2>
      <div class="form-grid">
        <label>连接
          <select v-model="diag.connection_id">
            <option value="">请选择连接</option>
            <option v-for="c in connections" :key="c.id" :value="c.id">{{ c.name }} ({{ c.type }})</option>
          </select>
        </label>
        <label class="wide">故障现象<textarea v-model="diag.symptom" rows="4" placeholder="例如：Pod 频繁重启 / 节点 CPU 飙高 / 接口超时"></textarea></label>
      </div>
      <div class="actions"><button :disabled="loading || !diag.connection_id || !diag.symptom" @click="runDiag">{{ loading ? '诊断中...' : '开始诊断' }}</button></div>
      <LoadingBlock v-if="loading" text="正在执行只读采集并生成诊断报告，请稍候..." />

      <div v-if="report" class="diag-result">
        <div class="diag-result-head">
          <h3 style="margin:0">诊断结果</h3>
          <span :class="['badge', report.status==='success' ? 'status-已完成' : 'status-已驳回']">{{ report.status === 'success' ? '成功' : '失败' }}</span>
        </div>
        <p v-if="report.error" class="flash error" style="margin-top:12px">{{ report.error }}</p>
        <div class="diag-block">
          <div class="diag-block-title">诊断报告</div>
          <pre class="diag-pre">{{ report.report || '无报告内容' }}</pre>
        </div>
        <div class="diag-block">
          <div class="diag-block-title">采集证据（{{ evidenceItems(report).length }} 项）</div>
          <div v-if="!evidenceItems(report).length" class="muted">无证据数据</div>
          <details v-for="(it, idx) in evidenceItems(report)" :key="idx" class="diag-evidence">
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
      </div>
    </section>


  </div>
</template>

<style scoped>
.diag-result { margin-top: 16px; border-top: 1px solid var(--line); padding-top: 16px; }
.diag-result-head { display:flex; align-items:center; gap:10px; }
.diag-block { margin-top: 14px; }
.diag-block-title { font-size: 14px; font-weight: 600; color: #334155; margin-bottom: 8px; }
.diag-pre { margin:0; white-space: pre-wrap; word-break: break-word; background:#f8fafc; border:1px solid var(--line); border-radius:8px; padding:12px; font-size:12px; line-height:1.6; max-height: 420px; overflow:auto; }
.diag-evidence { border:1px solid var(--line); border-radius:8px; margin-top:8px; background:#fff; }
.diag-evidence summary { padding:10px 12px; cursor:pointer; font-size:14px; color:var(--fg); }
.diag-evidence-body { padding: 0 12px 12px; }
</style>
