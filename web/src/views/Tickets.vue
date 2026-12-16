<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { api } from '../api/client'
import { auth } from '../store/auth'
import PageHeader from '../components/PageHeader.vue'
import EmptyState from '../components/EmptyState.vue'
import LoadingBlock from '../components/LoadingBlock.vue'
import Pager from '../components/Pager.vue'
const router=useRouter()
const items=ref<any[]>([])
const page=ref(1); const pageSize=ref(10)
const pagedItems=computed(()=>items.value.slice((page.value-1)*pageSize.value, page.value*pageSize.value))
async function load(){ const d=await api.tickets(); items.value=d.items||[] }
onMounted(load)
</script>
<template>
  <div class="page-head">
    <h1>工单</h1>
    <div class="actions"><a class="btn" href="/tickets/new" @click.prevent="router.push('/tickets/new')">新建申请</a></div>
  </div>
  <table v-if="items.length">
    <thead><tr><th>ID</th><th>类型</th><th>标题</th><th>状态</th><th>申请人</th><th>时间</th></tr></thead>
    <tbody>
      <tr v-for="t in pagedItems" :key="t.id">
        <td><a :href="`/tickets/${t.id}`" @click.prevent="router.push(`/tickets/${t.id}`)">#{{t.id}}</a></td>
        <td>{{t.type}}</td><td>{{t.title}}</td>
        <td><span :class="['badge','status-'+t.status]">{{t.status}}</span></td>
        <td>{{t.requester}}</td><td>{{t.created_at}}</td>
      </tr>
    </tbody>
  </table>
  <Pager v-if="items.length" :total="items.length" v-model:page="page" v-model:pageSize="pageSize" />
  <EmptyState v-else title="暂无工单" desc="创建工单后会显示在这里。" />
</template>
