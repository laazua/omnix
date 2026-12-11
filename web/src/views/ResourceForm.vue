<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../api/client'
const route = useRoute(); const router = useRouter()
const id = computed(()=>route.params.id as string|undefined)
const editing = computed(()=>!!id.value)
const types = ref<string[]>([]); const statuses = ref<string[]>([]); const billingCycles = ref<string[]>(['','月付','年付','按量','一次性'])
const errors = ref<string[]>([])
const f = ref<any>({name:'',type:'物理服务器',provider:'',external_id:'',cloud_account_id:'',spec:'',ip:'',private_ip:'',region:'',status:'空闲',owner:'',department:'',business_system:'',cost_center:'',purchased_on:'',expires_on:'',billing_cycle:'',cost_amount:'',currency:'CNY',released_at:'',tags:'',notes:''})
async function load(){
  const d = await api.resources()
  types.value=d.types; statuses.value=d.statuses
  if(d.billing_cycles) billingCycles.value=d.billing_cycles
  if(id.value){ const r = await api.resource(id.value); f.value = { ...r.resource, cloud_account_id: r.resource.cloud_account_id ?? '', tags: JSON.parse(r.resource.tags||'[]').join(';') } }
}
async function submit(){
  errors.value=[]
  try {
    if(editing.value){
      const d = await api.updateResource(id.value, f.value)
      const w = (d.warnings||[]).join('；')
      router.push(`/resources/${id.value}?flash=${encodeURIComponent(w ? '已保存；'+w : '已保存')}`)
    } else {
      const d = await api.createResource(f.value)
      const w = (d.warnings||[]).join('；')
      router.push(`/resources/${d.id}?flash=${encodeURIComponent(w ? '已创建；'+w : '已创建')}`)
    }
  } catch(e:any){ errors.value = e.data?.errors || [e.message] }
}
onMounted(load)
</script>
<template>
  <h1>{{editing?'编辑资源':'新增资源'}}</h1>
  <div v-if="errors.length" class="error-list"><ul><li v-for="e in errors" :key="e">{{e}}</li></ul></div>
  <form @submit.prevent="submit" class="form-grid">
    <label>名称<input name="name" v-model="f.name" required></label>
    <label>类型<select name="type" v-model="f.type"><option v-for="t in types" :key="t" :value="t">{{t}}</option></select></label>
    <label>状态<select name="status" v-model="f.status"><option v-for="s in statuses" :key="s" :value="s">{{s}}</option></select></label>
    <label>负责人<input name="owner" v-model="f.owner" required></label>
    <label>部门<input name="department" v-model="f.department" required></label>
    <label>规格<input name="spec" v-model="f.spec"></label>
    <label>IP<input name="ip" v-model="f.ip"></label>
    <label>内网IP<input name="private_ip" v-model="f.private_ip"></label>
    <label>地域<input name="region" v-model="f.region"></label>
    <label>云厂商<input name="provider" v-model="f.provider"></label>
    <label>实例ID<input name="external_id" v-model="f.external_id"></label>
    <label>云账号ID<input name="cloud_account_id" v-model="f.cloud_account_id" placeholder="手工留空"></label>
    <label>业务系统<input name="business_system" v-model="f.business_system"></label>
    <label>成本中心<input name="cost_center" v-model="f.cost_center"></label>
    <label>购买日期<input name="purchased_on" v-model="f.purchased_on" placeholder="YYYY-MM-DD"></label>
    <label>到期日期<input name="expires_on" v-model="f.expires_on" placeholder="YYYY-MM-DD"></label>
    <label>计费周期<select name="billing_cycle" v-model="f.billing_cycle"><option v-for="c in billingCycles" :key="c" :value="c">{{c||'未设置'}}</option></select></label>
    <label>金额<input name="cost_amount" v-model="f.cost_amount" placeholder="如 1200.00"></label>
    <label>币种<input name="currency" v-model="f.currency" placeholder="CNY"></label>
    <label>退出持有时间<input name="released_at" v-model="f.released_at" placeholder="YYYY-MM-DD 或 RFC3339"></label>
    <label>标签(分号分隔)<input name="tags" v-model="f.tags"></label>
    <label class="full">备注<textarea name="notes" v-model="f.notes"></textarea></label>
    <div class="full"><button type="submit">保存</button> <a href="/resources" @click.prevent="router.push('/resources')">取消</a></div>
  </form>
</template>
