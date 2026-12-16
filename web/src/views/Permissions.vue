<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { api } from '../api/client'
import PageHeader from '../components/PageHeader.vue'
import EmptyState from '../components/EmptyState.vue'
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

const parentOptions = computed(() => items.value.filter((p) => !p.parent_id && p.id !== editing.value?.id))
const nameOf = (id?: number | null) => items.value.find((p) => p.id === id)?.name || '-'

async function load() {
  const d = await api.permissions()
  items.value = d.items || []
}

function startEdit(p: Permission) {
  editing.value = p
  code.value = p.code
  name.value = p.name
  type.value = p.type
  parentID.value = p.parent_id ?? null
  sort.value = p.sort
  error.value = ''
  flash.value = ''
}

function reset() {
  editing.value = null
  code.value = ''
  name.value = ''
  type.value = 'page'
  parentID.value = null
  sort.value = 0
}

async function save() {
  error.value = ''
  flash.value = ''
  try {
    const payload: any = {
      name: name.value,
      type: type.value,
      parent_id: parentID.value,
      sort: Number(sort.value) || 0,
    }
    if (editing.value) {
      await api.updatePermission(editing.value.id, payload)
      flash.value = '已保存'
    } else {
      await api.createPermission({ ...payload, code: code.value })
      flash.value = '已创建'
    }
    reset()
    await load()
  } catch (e: any) {
    error.value = e.message
  }
}

async function remove(p: Permission) {
  const ok = await confirmDialog({title:'删除权限', message:`确认删除权限「${p.name}」？已绑定该权限的角色会失去它。`, okText:'删除', tone:'danger'}); if (!ok) return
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
  <h1>权限管理</h1>
  <div v-if="flash" class="flash">{{ flash }}</div>
  <div v-if="error" class="flash error">{{ error }}</div>

  <div class="card" style="margin-bottom: 20px">
    <h2>{{ editing ? '编辑权限' : '新建权限' }}</h2>
    <div class="grid-form">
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
      <button v-if="editing" class="btn ghost" @click="reset">取消</button>
    </div>
  </div>

  <table>
    <thead>
      <tr><th>名称</th><th>编码</th><th>类型</th><th>父级</th><th>排序</th><th>操作</th></tr>
    </thead>
    <tbody>
      <tr v-for="p in items" :key="p.id">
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
    </tbody>
  </table>
</template>
