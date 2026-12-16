<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { api } from '../api/client'
import { auth } from '../store/auth'
import PageHeader from '../components/PageHeader.vue'
import EmptyState from '../components/EmptyState.vue'
import Pager from '../components/Pager.vue'
import { confirmDialog, pushToast } from '../store/ui'
const items = ref<any[]>([])
const providers = ref<string[]>(['aliyun','tencent','aws'])
const error = ref(''); const flash = ref('')
const form = ref<any>({name:'', provider:'aliyun', access_key_id:'', secret:'', endpoint:'', regions_text:'cn-hangzhou', enabled:true})
const editing = ref<any>(null)
const page = ref(1)
const pageSize = ref(10)
const pagedItems = computed(() => items.value.slice((page.value-1)*pageSize.value, page.value*pageSize.value))

async function load(){
  const d = await api.cloudAccounts(); items.value=d.items||[]; providers.value=d.providers||providers.value
}
async function save(){
  error.value=''; flash.value=''
  try {
    const payload = { ...form.value, regions: String(form.value.regions_text||'').split(/[\n,]+/).map((s:string)=>s.trim()).filter(Boolean) }
    if (editing.value) { await api.updateCloudAccount(editing.value.id, payload); flash.value='已保存' }
    else { await api.createCloudAccount(payload); flash.value='已创建' }
    editing.value=null; form.value={name:'', provider:'aliyun', access_key_id:'', secret:'', endpoint:'', regions_text:'', enabled:true}
    await load()
  } catch(e:any){ error.value = e.data?.errors?.join('；') || e.message }
}
function edit(a:any){ editing.value=a; form.value={name:a.name, provider:a.provider, access_key_id:a.access_key_id||'', secret:'', endpoint:a.endpoint||'', regions_text:(a.regions||[]).join(','), enabled:a.enabled}; }
function cancel(){ editing.value=null; form.value={name:'', provider:'aliyun', access_key_id:'', secret:'', endpoint:'', regions_text:'', enabled:true}; error.value=''; }
async function remove(a:any){ const ok = await confirmDialog({title:'删除云账号', message:'确认删除该云账号？', okText:'删除', tone:'danger'}); if(!ok) return; try { await api.deleteCloudAccount(a.id); pushToast('云账号已删除','success'); await load() } catch(e:any){ error.value=e.message; pushToast(e.message,'error') } }
onMounted(load)
</script>
<template>
  <PageHeader title="云账号" desc="管理云资源同步使用的账号凭据。" />
  <div v-if="!auth.can('resource.cloud_accounts')" class="flash error">无权限</div>
  <template v-else>
    <div v-if="flash" class="flash">{{flash}}</div>
    <div v-if="error" class="flash error">{{error}}</div>
    <form @submit.prevent="save" class="form-grid" style="margin-bottom:16px">
      <label>名称<input v-model="form.name" required></label>
      <label>Provider<select v-model="form.provider"><option v-for="p in providers" :key="p" :value="p">{{p}}</option></select></label>
      <label>Access Key ID<input v-model="form.access_key_id" required></label>
      <label>Secret<input v-model="form.secret" :placeholder="editing?'留空则不修改':'必填'" :required="!editing"></label>
      <label>区域(逗号/换行分隔)<input v-model="form.regions_text" placeholder="cn-hangzhou,cn-shanghai" required></label>
      <label>Endpoint（可选）<input v-model="form.endpoint" placeholder="http://127.0.0.1:8793（模拟云平台）"></label>
      <label>启用<select v-model="form.enabled"><option :value="true">启用</option><option :value="false">停用</option></select></label>
      <div class="full">
        <button type="submit">{{editing?'保存':'创建'}}</button>
        <button v-if="editing" type="button" class="btn ghost" @click="cancel">取消</button>
      </div>
      <p class="muted full">secret 使用服务端 OMNIX_ENCRYPTION_KEY 加密存储；列表不回显明文。支持阿里云/腾讯云/AWS（长期 AK/SK）。endpoint 填模拟云平台地址时同步走沙盒 API。</p>
    </form>
    <table v-if="items.length">
      <thead><tr><th>名称</th><th>Provider</th><th>AK</th><th>区域</th><th>Endpoint</th><th>状态</th><th></th></tr></thead>
      <tbody>
        <tr v-for="a in pagedItems" :key="a.id">
          <td>{{a.name}}</td><td>{{a.provider}}</td><td>{{a.secret_masked || a.access_key_id}}</td>
          <td>{{(a.regions||[]).join(', ')}}</td>
          <td>{{a.endpoint || '—'}}</td>
          <td>{{a.enabled?'启用':'停用'}}</td>
          <td>
            <button class="btn ghost" @click="edit(a)">编辑</button>
            <button class="btn danger" @click="remove(a)">删除</button>
          </td>
        </tr>
      </tbody>
    </table>
    <Pager v-if="items.length" :total="items.length" v-model:page="page" v-model:pageSize="pageSize" />
    <EmptyState v-else title="暂无云账号" desc="新增一个云账号后即可同步资源。" />
  </template>
</template>
