<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { api } from '../api/client'
const router=useRouter()
const f = ref<any>({type:'申请',resource_type:'云主机',spec:'',quantity:1,department:'',purpose:'',due_date:''})
const errors = ref<string[]>([])
async function submit(){
  errors.value=[]
  try { const d = await api.createTicket(f.value); router.push(`/tickets/${d.id}`) }
  catch(e:any){ errors.value=e.data?.errors||[e.message] }
}
</script>
<template>
  <h1>新建申请</h1>
  <div v-if="errors.length" class="error-list"><ul><li v-for="e in errors" :key="e">{{e}}</li></ul></div>
  <form @submit.prevent="submit" class="form-grid">
    <label>资源类型<select name="resource_type" v-model="f.resource_type"><option>物理服务器</option><option>云主机</option><option>数据库</option><option>其他</option></select></label>
    <label>规格<input name="spec" v-model="f.spec"></label>
    <label>数量<input name="quantity" v-model.number="f.quantity" type="number" min="1"></label>
    <label>部门<input name="department" v-model="f.department"></label>
    <label class="full">用途<textarea name="purpose" v-model="f.purpose"></textarea></label>
    <label>期望日期<input name="due_date" v-model="f.due_date" placeholder="YYYY-MM-DD"></label>
    <div class="full"><button type="submit">提交申请</button></div>
  </form>
</template>
