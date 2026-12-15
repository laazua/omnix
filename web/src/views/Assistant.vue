<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { api } from '../api/client'
import { auth } from '../store/auth'
import PageHeader from '../components/PageHeader.vue'
import EmptyState from '../components/EmptyState.vue'
import LoadingBlock from '../components/LoadingBlock.vue'
import { confirmDialog, pushToast } from '../store/ui'

const canModel = () => auth.user?.permissions?.includes('assistant.model') || auth.user?.permissions?.includes('assistant')
const canConn = () => auth.user?.permissions?.includes('assistant.connection') || auth.user?.permissions?.includes('assistant')
const canRun = () => auth.user?.permissions?.includes('assistant.run') || auth.user?.permissions?.includes('assistant')

const model = ref<any>({ base_url: '', model: '', has_api_key: false })
const modelKey = ref('')
const connections = ref<any[]>([])
const runs = ref<any[]>([])
const err = ref('')
const msg = ref('')
const loading = ref(false)

const form = ref<any>({ name: '', type: 'ssh', host: '', port: 22, username: '', kube_context: '', secret: '' })
const diag = ref<any>({ connection_id: '', symptom: '' })
const report = ref<any>(null)

async function load() {
  err.value = ''
  try {
    if (canModel()) model.value = await api.diagnosisModel()
    if (canConn()) { const d = await api.diagnosisConnections(); connections.value = d.items || [] }
    if (canRun()) { const d = await api.diagnosisRuns(); runs.value = d.items || [] }
  } catch (e: any) { err.value = e.message }
}

async function saveModel() {
  err.value = ''; msg.value = ''
  try {
    await api.updateDiagnosisModel({ base_url: model.value.base_url, model: model.value.model, api_key: modelKey.value })
    modelKey.value = ''
    msg.value = '模型配置已保存'
    await load()
  } catch (e: any) { err.value = e.message }
}

async function saveConn() {
  err.value = ''; msg.value = ''
  try {
    await api.createDiagnosisConnection({ ...form.value, port: Number(form.value.port || 22) })
    form.value = { name: '', type: 'ssh', host: '', port: 22, username: '', kube_context: '', secret: '' }
    msg.value = '连接已创建'
    await load()
  } catch (e: any) { err.value = e.message }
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
    msg.value = '诊断完成'
    await load()
  } catch (e: any) { err.value = e.message } finally { loading.value = false }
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
      <div class="form-grid">
        <label>Base URL<input v-model="model.base_url" placeholder="https://api.openai.com/v1"></label>
        <label>Model<input v-model="model.model" placeholder="gpt-4o-mini"></label>
        <label>API Key<input v-model="modelKey" type="password" :placeholder="model.has_api_key ? '已配置，留空则不修改' : '输入 API Key'"></label>
      </div>
      <div class="actions"><button @click="saveModel">保存配置</button></div>
    </section>

    <section class="card" v-if="canConn()">
      <h2>诊断连接</h2>
      <div class="form-grid">
        <label>名称<input v-model="form.name"></label>
        <label>类型
          <select v-model="form.type">
            <option value="ssh">SSH 主机</option>
            <option value="k8s">K8s 集群</option>
          </select>
        </label>
        <label v-if="form.type==='ssh'">主机<input v-model="form.host"></label>
        <label v-if="form.type==='ssh'">端口<input v-model="form.port" type="number"></label>
        <label v-if="form.type==='ssh'">用户名<input v-model="form.username"></label>
        <label v-if="form.type==='k8s'">Kube Context<input v-model="form.kube_context" placeholder="可选"></label>
        <label>{{ form.type==='k8s' ? 'Kubeconfig' : '密码/私钥' }}<textarea v-model="form.secret" rows="3"></textarea></label>
      </div>
      <div class="actions"><button @click="saveConn">新增连接</button></div>
      <table v-if="connections.length" style="margin-top:12px">
        <thead><tr><th>名称</th><th>类型</th><th>目标</th><th>凭据</th><th></th></tr></thead>
        <tbody>
          <tr v-for="c in connections" :key="c.id">
            <td>{{ c.name }}</td>
            <td>{{ c.type }}</td>
            <td>{{ c.type==='ssh' ? `${c.host}:${c.port} (${c.username})` : (c.kube_context || 'default') }}</td>
            <td>{{ c.has_secret ? '已配置' : '无' }}</td>
            <td><button class="danger" @click="removeConn(c.id)">删除</button></td>
          </tr>
        </tbody>
      </table>
    </section>

    <section class="card" v-if="canRun()">
      <h2>发起诊断</h2>
      <div class="form-grid">
        <label>连接
          <select v-model="diag.connection_id">
            <option value="">请选择</option>
            <option v-for="c in connections" :key="c.id" :value="c.id">{{ c.name }} ({{ c.type }})</option>
          </select>
        </label>
        <label class="wide">故障现象<textarea v-model="diag.symptom" rows="4" placeholder="例如：Pod 频繁重启 / 节点 CPU 飙高"></textarea></label>
      </div>
      <div class="actions"><button :disabled="loading" @click="runDiag">{{ loading ? '诊断中...' : '开始诊断' }}</button></div>
      <LoadingBlock v-if="loading" text="正在采集证据并生成诊断报告..." />
      <div v-if="report" style="margin-top:12px">
        <h3>诊断结果</h3>
        <p class="muted">状态：{{ report.status }} <span v-if="report.error">（{{ report.error }}）</span></p>
        <pre style="white-space:pre-wrap">{{ report.report || '无报告内容' }}</pre>
      </div>
    </section>

    <section class="card" v-if="canRun()">
      <h2>诊断记录</h2>
      <table v-if="runs.length">
        <thead><tr><th>时间</th><th>连接</th><th>发起人</th><th>状态</th><th>现象</th></tr></thead>
        <tbody>
          <tr v-for="r in runs" :key="r.id">
            <td>{{ r.created_at }}</td>
            <td>{{ r.connection_id }}</td>
            <td>{{ r.requester }}</td>
            <td>{{ r.status }}</td>
            <td style="max-width:360px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis">{{ r.symptom }}</td>
          </tr>
        </tbody>
      </table>
      <EmptyState v-else title="暂无诊断记录" desc="发起一次诊断后，记录会显示在这里。" />
    </section>
  </div>
</template>
