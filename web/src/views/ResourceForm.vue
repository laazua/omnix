<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../api/client'
const route = useRoute(); const router = useRouter()
const id = computed(()=>route.params.id as string|undefined)
const editing = computed(()=>!!id.value)
const types = ref<string[]>([]); const statuses = ref<string[]>([])
const errors = ref<string[]>([])
const f = ref<any>({name:'',type:'物理服务器',provider:'',external_id:'',spec:'',ip:'',private_ip:'',region:'',status:'空闲',owner:'',department:'',business_system:'',cost_center:'',tags:'',notes:''})
async function load(){
  const d = await api.resources()
  types.value=d.types; statuses.value=d.statuses
  if(id.value){ const r = await api.resource(id.value); f.value = { ...r.resource, tags: JSON.parse(r.resource.tags||'[]').join(';') } }
}
async function submit(){
  errors.value=[]
  try {
    if(editing.value){ await api.updateResource(id.value, f.value); router.push(`/resources/${id.value}?flash=已保存`) }
    else { const d = await api.createResource(f.value); router.push(`/resources/${d.id}?flash=已创建`) }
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
    <label>业务系统<input name="business_system" v-model="f.business_system"></label>
    <label>成本中心<input name="cost_center" v-model="f.cost_center"></label>
    <label>标签(分号分隔)<input name="tags" v-model="f.tags"></label>
    <label class="full">备注<textarea name="notes" v-model="f.notes"></textarea></label>
    <div class="full"><button type="submit">保存</button> <a href="/resources" @click.prevent="router.push('/resources')">取消</a></div>
  </form>
</template>
