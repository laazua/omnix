<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { api } from '../api/client'
import { auth } from '../store/auth'
import PageHeader from '../components/PageHeader.vue'
import EmptyState from '../components/EmptyState.vue'
import Pager from '../components/Pager.vue'
import LoadingBlock from '../components/LoadingBlock.vue'
import ResourcePicker from '../components/ResourcePicker.vue'
import { confirmDialog, pushToast } from '../store/ui'

const canModel = () => auth.user?.permissions?.includes('assistant.model') || auth.user?.permissions?.includes('assistant')
const canConn = () => auth.user?.permissions?.includes('assistant.connection') || auth.user?.permissions?.includes('assistant')
const canRun = () => auth.user?.permissions?.includes('assistant.run') || auth.user?.permissions?.includes('assistant')

const model = ref<any>({ base_url: '', model: '', has_api_key: false })
const modelKey = ref('')
const modelTesting = ref(false)
const modelTestMsg = ref('')
const modelTestErr = ref('')
const connections = ref<any[]>([])
const page = ref(1)
const pageSize = ref(10)
const pagedConnections = computed(() => connections.value.slice((page.value-1)*pageSize.value, page.value*pageSize.value))
const err = ref('')
const msg = ref('')
const loading = ref(false)

const emptyForm = () => ({ name: '', type: 'ssh', host: '', port: 22, username: '', kube_context: '', credential_id: '', resource_ids: [] as number[] })
const form = ref<any>(emptyForm())
const allCredentials = ref<any[]>([])
const credOptions = computed(() => allCredentials.value.filter((o: any) => form.value.type === 'k8s' ? o.type === 'kubernetes' : o.type === 'ssh'))
function credName(id: number) {
  const c = allCredentials.value.find((o: any) => Number(o.id) === Number(id))
  return c ? c.name : `凭证 #${id}`
}
async function loadCredentialOptions() {
  if (!canConn()) return
  try {
    const [ssh, k8s] = await Promise.all([api.diagnosisCredentialOptions('ssh'), api.diagnosisCredentialOptions('kubernetes')])
    allCredentials.value = [...(ssh.items || []), ...(k8s.items || [])]
  } catch (e: any) { err.value = e.message }
}

const resources = ref<any[]>([])
const resourceAccess = ref(true)
function resourceLabel(id: number) {
  const r = resources.value.find((x: any) => Number(x.id) === Number(id))
  if (!r) return `资源 #${id}`
  const ip = r.ip || r.private_ip || ''
  return ip ? `${r.name}(${ip})` : r.name
}
function connTarget(c: any) {
  const ids = c.resource_ids || []
  if (ids.length) {
    const names = ids.slice(0, 2).map((id: number) => resourceLabel(Number(id)))
    return names.join('、') + (ids.length > 2 ? ` 等 ${ids.length} 台` : '')
  }
  return c.type === 'ssh' ? `${c.host}:${c.port} (${c.username})` : (c.kube_context || 'default')
}
async function loadResources() {
  if (!canConn()) return
  try {
    const d = await api.resources('')
    resources.value = d.items || []
    resourceAccess.value = true
  } catch { resourceAccess.value = false; resources.value = [] }
}

const diag = ref<any>({ connection_id: '', resource_id: '', symptom: '' })
const report = ref<any>(null)
const connTesting = ref<Record<number, boolean>>({})
const connTestMsg = ref<Record<number, string>>({})
const connTestErr = ref<Record<number, string>>({})
const diagConn = computed(() => connections.value.find((c: any) => Number(c.id) === Number(diag.value.connection_id)))
const diagTargets = computed(() => (diagConn.value?.resource_ids || []).map((id: number) => ({ id: Number(id), label: resourceLabel(Number(id)) })))
function onConnChange() {
  const t = diagTargets.value
  diag.value.resource_id = t.length === 1 ? t[0].id : ''
}
const canSubmitRun = computed(() => !!diag.value.connection_id && !!String(diag.value.symptom || '').trim() && !(diagTargets.value.length > 1 && !diag.value.resource_id) && !loading.value)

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
    if (canConn()) {
      const d = await api.diagnosisConnections()
      connections.value = d.items || []
      await Promise.all([loadCredentialOptions(), loadResources()])
    }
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

async function testModel() {
  modelTestMsg.value = ''; modelTestErr.value = ''; modelTesting.value = true
  try {
    const d = await api.testDiagnosisModel({ base_url: model.value.base_url, model: model.value.model, api_key: modelKey.value })
    modelTestMsg.value = d?.message || '模型配置测试成功'
    pushToast(modelTestMsg.value, 'success')
  } catch (e: any) {
    modelTestErr.value = e.message || '模型配置测试失败'
    pushToast(modelTestErr.value, 'error')
  } finally { modelTesting.value = false }
}

async function saveConn() {
  err.value = ''; msg.value = ''
  if (!form.value.credential_id) {
    err.value = '请选择认证凭证'
    pushToast(err.value, 'error')
    return
  }
  if (form.value.type === 'ssh') {
    if (!resourceAccess.value) {
      err.value = '当前账号无资源列表权限，无法创建/编辑 SSH 诊断连接'
      pushToast(err.value, 'error')
      return
    }
    if (!(form.value.resource_ids || []).length) {
      err.value = '请选择至少一个目标主机资源'
      pushToast(err.value, 'error')
      return
    }
  }
  try {
    const payload: any = {
      ...form.value,
      port: Number(form.value.port || 22),
      credential_id: Number(form.value.credential_id),
      resource_ids: (form.value.resource_ids || []).map(Number),
    }
    if (form.value.type === 'ssh') {
      delete payload.host
      delete payload.port
      delete payload.username
    }
    if (!payload.resource_ids.length) delete payload.resource_ids
    await api.createDiagnosisConnection(payload)
    form.value = emptyForm()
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

async function testConn(id: number) {
  connTestMsg.value = { ...connTestMsg.value, [id]: '' }
  connTestErr.value = { ...connTestErr.value, [id]: '' }
  connTesting.value = { ...connTesting.value, [id]: true }
  try {
    const d = await api.testDiagnosisConnection(id)
    connTestMsg.value = { ...connTestMsg.value, [id]: d?.message || '连接测试成功' }
    pushToast(connTestMsg.value[id], 'success')
  } catch (e: any) {
    connTestErr.value = { ...connTestErr.value, [id]: e.message || '连接测试失败' }
    pushToast(connTestErr.value[id], 'error')
  } finally {
    connTesting.value = { ...connTesting.value, [id]: false }
  }
}

async function runDiag() {
  err.value = ''; msg.value = ''; loading.value = true; report.value = null
  try {
    const payload: any = { connection_id: Number(diag.value.connection_id), symptom: diag.value.symptom }
    if (diag.value.resource_id) payload.resource_id = Number(diag.value.resource_id)
    report.value = await api.createDiagnosisRun(payload)
    msg.value = report.value?.status === 'success' ? '诊断完成' : (report.value?.error ? '诊断失败' : '诊断已结束')
    if (report.value?.status !== 'success') pushToast(report.value?.error || '诊断失败', 'error')
    await load()
  } catch (e: any) {
    err.value = e.message || '诊断执行失败'
    pushToast(err.value, 'error')
  } finally { loading.value = false }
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
      <div class="actions">
        <button @click="saveModel" :disabled="modelTesting">保存配置</button>
        <button class="secondary" @click="testModel" :disabled="modelTesting">{{ modelTesting ? '测试中...' : '测试模型配置' }}</button>
      </div>
      <p v-if="modelTestMsg" class="flash ok" style="margin-top:10px">{{ modelTestMsg }}</p>
      <p v-if="modelTestErr" class="flash error" style="margin-top:10px">{{ modelTestErr }}</p>
    </section>

    <section class="card" v-if="canConn()">
      <h2>诊断连接</h2>
      <p class="muted" style="margin-top:-6px">凭据加密存储，仅用于只读诊断采集。</p>
      <div class="form-grid">
        <label>名称<input v-model="form.name" placeholder="如：prod-k8s / node-1"></label>
        <label>类型
          <select v-model="form.type" @change="form.credential_id=''; form.resource_ids=[]">
            <option value="ssh">SSH 主机</option>
            <option value="k8s">K8s 集群</option>
          </select>
        </label>
        <label v-if="form.type==='k8s'">Kube Context<input v-model="form.kube_context" placeholder="可选，留空使用默认 context"></label>
        <label class="wide">认证凭证
          <select v-model="form.credential_id" required>
            <option value="" disabled>请选择认证管理中的凭证</option>
            <option v-for="o in credOptions" :key="o.id" :value="o.id">{{ o.name }}（{{ o.auth_type || o.type }}{{ o.username ? ' / ' + o.username : '' }}）</option>
          </select>
        </label>
        <p v-if="!credOptions.length" class="muted wide" style="margin:0">暂无可用凭证，请先到“认证管理”创建。</p>
        <ResourcePicker
          v-if="resourceAccess"
          v-model="form.resource_ids"
          :resources="resources"
          :label="form.type === 'ssh' ? '目标主机资源' : '关联资源（仅上下文）'"
          :button-text="form.type === 'ssh' ? '选择主机资源' : '选择资源'"
          :modal-title="form.type === 'ssh' ? '选择目标主机资源' : '选择关联资源'"
          class="wide"
        />
        <p v-if="form.type==='ssh' && (form.resource_ids||[]).length" class="muted wide" style="margin:0">已选择目标主机资源：诊断时将使用资源 IP 与凭证中的用户名/端口。</p>
        <p v-else-if="form.type==='ssh' && !resourceAccess" class="flash error wide" style="margin:0">当前账号无资源列表权限，无法选择目标主机资源；SSH 诊断连接需使用“凭证 + 资源”方式创建/编辑（不支持手填主机/端口/用户名）。</p>
        <p v-else-if="form.type==='ssh'" class="muted wide" style="margin:0">SSH 诊断连接仅支持资源驱动：请选择至少一个目标主机资源（地址使用资源 IP）。</p>
      </div>
      <div class="actions"><button @click="saveConn">新增连接</button></div>
      <table v-if="connections.length" style="margin-top:12px">
        <thead><tr><th>名称</th><th>类型</th><th>目标</th><th>凭据</th><th>测试</th><th></th></tr></thead>
        <tbody>
          <tr v-for="c in pagedConnections" :key="c.id">
            <td>{{ c.name }}</td>
            <td>{{ c.type }}</td>
            <td>{{ connTarget(c) }}</td>
            <td><span :class="['badge', c.has_secret ? 'status-在用' : 'status-已回收']">{{ c.credential_id ? credName(c.credential_id) : (c.has_secret ? '旧凭据（兼容）' : '未配置') }}</span></td>
            <td style="min-width:220px">
              <div style="display:flex;gap:8px;align-items:center;flex-wrap:wrap">
                <button class="secondary" :disabled="!!connTesting[c.id]" @click="testConn(c.id)">{{ connTesting[c.id] ? '测试中...' : '测试连接' }}</button>
                <span v-if="connTestMsg[c.id]" class="small" style="color:#166534">{{ connTestMsg[c.id] }}</span>
                <span v-if="connTestErr[c.id]" class="small" style="color:#b91c1c">{{ connTestErr[c.id] }}</span>
              </div>
            </td>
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
          <select v-model="diag.connection_id" @change="onConnChange">
            <option value="">请选择连接</option>
            <option v-for="c in connections" :key="c.id" :value="c.id">{{ c.name }} ({{ c.type }})</option>
          </select>
        </label>
        <label v-if="diagTargets.length">目标主机
          <select v-model="diag.resource_id">
            <option value="">请选择目标主机</option>
            <option v-for="t in diagTargets" :key="t.id" :value="t.id">{{ t.label }}</option>
          </select>
        </label>
        <label class="wide">故障现象<textarea v-model="diag.symptom" rows="4" placeholder="例如：Pod 频繁重启 / 节点 CPU 飙高 / 接口超时"></textarea></label>
      </div>
      <div class="actions"><button :disabled="!canSubmitRun" @click="runDiag">{{ loading ? '诊断执行中...' : '开始诊断' }}</button></div>
      <LoadingBlock v-if="loading" text="正在执行只读采集并生成诊断报告，请稍候（同步执行，最长可能等待约 90 秒）..." />
      <p v-if="loading" class="muted small" style="margin-top:-4px">执行期间请勿重复提交；若失败会保留已返回的证据与错误信息。</p>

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
