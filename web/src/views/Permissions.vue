<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { api } from '../api/client'
import PageHeader from '../components/PageHeader.vue'
import Drawer from '../components/Drawer.vue'
import Pager from '../components/Pager.vue'
import { confirmDialog, pushToast } from '../store/ui'

type Permission = { id: number; code: string; name: string; type: string; parent_id?: number | null; sort: number }

const items = ref<Permission[]>([])
const error = ref('')
const flash = ref('')

const code = ref('')
const name = ref('')
const type = ref('page')
const parentID = ref<number | null>(null)
const sort = ref(0)

const editing = ref<Permission | null>(null)
const showDrawer = ref(false)
const q = ref('')
const page = ref(1)
const pageSize = ref(10)
const filteredItems = computed(() => {
  const kw = q.value.trim().toLowerCase()
  if (!kw) return items.value
  return items.value.filter((p:any) => [p.name, p.code, p.type, nameOf(p.parent_id)].filter(Boolean).join(' ').toLowerCase().includes(kw))
})
const pagedItems = computed(() => filteredItems.value.slice((page.value-1)*pageSize.value, page.value*pageSize.value))
watch(q, () => { page.value = 1 })

const parentOptions = computed(() => items.value.filter((p) => !p.parent_id && p.id !== editing.value?.id))
const nameOf = (id?: number | null) => items.value.find((p) => p.id === id)?.name || '-'

async function load() {
  const d = await api.permissions()
  items.value = d.items || []
}

function startCreate() {
  reset()
  showDrawer.value = true
}

function startEdit(p: Permission) {
  editing.value = p
  code.value = p.code
  name.value = p.name
  type.value = p.type
  parentID.value = p.parent_id ?? null
  sort.value = p.sort
  error.value = ''
  showDrawer.value = true
}

function reset() {
  editing.value = null
  code.value = ''
  name.value = ''
  type.value = 'page'
  parentID.value = null
  sort.value = 0
  showDrawer.value = false
}

async function save() {
  error.value = ''
  flash.value = ''
  try {
    if (editing.value) {
      await api.updatePermission(editing.value.id, { code: code.value.trim(), name: name.value, type: type.value, parent_id: parentID.value, sort: sort.value })
      flash.value = '已保存'
    } else {
      await api.createPermission({ code: code.value.trim(), name: name.value, type: type.value, parent_id: parentID.value, sort: sort.value })
      flash.value = '已创建'
    }
    reset()
    await load()
  } catch (e: any) {
    error.value = e.message
  }
}

async function remove(p: Permission) {
  const ok = await confirmDialog({title:'删除权限', message:`确认删除权限「${p.name}」(${p.code})？`, okText:'删除', tone:'danger'}); if (!ok) return
  error.value = ''
  flash.value = ''
  try {
    await api.deletePermission(p.id)
    flash.value = '已删除'
    if (editing.value?.id === p.id) reset()
    await load()
  } catch (e: any) {
    error.value = e.message
  }
}

onMounted(load)
</script>
<template>
  <PageHeader title="权限管理">
    <template #actions>
      <button class="btn" @click="startCreate">新增权限</button>
    </template>
  </PageHeader>
  <div v-if="flash" class="flash">{{ flash }}</div>
  <div v-if="error && !showDrawer" class="flash error">{{ error }}</div>

  <section class="card">
    <div style="display:flex;gap:8px;align-items:center;margin-bottom:12px;flex-wrap:wrap">
      <input v-model="q" class="search" style="min-width:220px" placeholder="搜索名称/编码/类型" />
    </div>
    <table>
      <thead>
        <tr><th>名称</th><th>编码</th><th>类型</th><th>父级</th><th>排序</th><th>操作</th></tr>
      </thead>
      <tbody>
        <tr v-for="p in pagedItems" :key="p.id">
          <td>{{ p.name }}</td>
          <td><code>{{ p.code }}</code></td>
          <td>{{ p.type === 'group' ? '分组' : '页面' }}</td>
          <td>{{ nameOf(p.parent_id) }}</td>
          <td>{{ p.sort }}</td>
          <td>
            <button class="btn ghost" @click="startEdit(p)">编辑</button>
            <button class="btn ghost" :disabled="p.code === 'system.permissions'" @click="remove(p)">删除</button>
          </td>
        </tr>
        <tr v-if="!filteredItems.length"><td colspan="6" class="muted" style="padding:16px;text-align:center">{{ q.trim() ? '无匹配权限' : '暂无权限' }}</td></tr>
      </tbody>
    </table>
    <Pager :total="filteredItems.length" v-model:page="page" v-model:pageSize="pageSize" />
  </section>

  <Drawer :open="showDrawer" :title="editing ? '编辑权限' : '新建权限'" @close="reset">
    <div v-if="error" class="flash error" style="margin-bottom:12px">{{ error }}</div>
    <div class="form-grid drawer-form">
      <label>权限编码<input v-model="code" placeholder="如 resource.report" /></label>
      <p v-if="editing" class="muted" style="margin:-4px 0 0;color:#b45309;font-size:12px">修改权限编码会影响按 code 鉴权的功能/接口，请确认已同步代码与配置。</p>
      <label>名称<input v-model="name" required /></label>
      <label>类型
        <select v-model="type">
          <option value="group">分组</option>
          <option value="page">页面</option>
        </select>
      </label>
      <label>父级
        <select v-model="parentID">
          <option :value="null">无</option>
          <option v-for="p in parentOptions" :key="p.id" :value="p.id">{{ p.name }}</option>
        </select>
      </label>
      <label>排序<input v-model.number="sort" type="number" /></label>
    </div>
    <div style="margin-top: 16px; display: flex; gap: 8px">
      <button class="btn" @click="save">{{ editing ? '保存' : '创建' }}</button>
      <button class="btn ghost" @click="reset">取消</button>
    </div>
  </Drawer>
</template>
