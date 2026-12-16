<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { api } from '../api/client'
import PageHeader from '../components/PageHeader.vue'
import Drawer from '../components/Drawer.vue'
import Pager from '../components/Pager.vue'
import { confirmDialog, pushToast } from '../store/ui'

type Permission = { id: number; code: string; name: string; type: string; parent_id?: number | null }
type Role = { id: number; name: string; code: string; description: string; permission_ids: number[] }

const roles = ref<Role[]>([])
const permissions = ref<Permission[]>([])
const error = ref('')
const flash = ref('')

const name = ref('')
const code = ref('')
const description = ref('')
const selected = ref<number[]>([])
const openGroups = ref<number[]>([])
const permsOpen = ref(false)

const editing = ref<Role | null>(null)
const showDrawer = ref(false)
const q = ref('')
const page = ref(1)
const pageSize = ref(10)
const filteredRoles = computed(() => {
  const kw = q.value.trim().toLowerCase()
  if (!kw) return roles.value
  return roles.value.filter((r:any) => [r.name, r.code, r.description].filter(Boolean).join(' ').toLowerCase().includes(kw))
})
const pagedRoles = computed(() => filteredRoles.value.slice((page.value-1)*pageSize.value, page.value*pageSize.value))
watch(q, () => { page.value = 1 })

const rootPermissions = computed(() => permissions.value.filter((p) => !p.parent_id))
const childrenOf = (id: number) => permissions.value.filter((p) => p.parent_id === id)

function isOpen(id: number) {
  return openGroups.value.includes(id)
}
function toggleGroup(id: number) {
  const i = openGroups.value.indexOf(id)
  if (i >= 0) openGroups.value.splice(i, 1)
  else openGroups.value.push(id)
}
function groupCount(id: number) {
  const ids = [id, ...childrenOf(id).map((c) => c.id)]
  const picked = ids.filter((x) => selected.value.includes(x)).length
  return { picked, total: ids.length }
}
function selectedPermSummary() {
  if (!selected.value.length) return '未选择权限'
  return `已选 ${selected.value.length} 个权限`
}

async function load() {
  const [r, p] = await Promise.all([api.roles(), api.permissions()])
  roles.value = r.items || []
  permissions.value = p.items || []
}

function toggle(id: number) {
  const i = selected.value.indexOf(id)
  if (i >= 0) selected.value.splice(i, 1)
  else selected.value.push(id)
}

function startCreate() {
  reset()
  showDrawer.value = true
}

function startEdit(role: Role) {
  editing.value = role
  name.value = role.name
  code.value = role.code
  description.value = role.description || ''
  selected.value = [...(role.permission_ids || [])]
  openGroups.value = []
  permsOpen.value = false
  error.value = ''
  showDrawer.value = true
}

function reset() {
  editing.value = null
  name.value = ''
  code.value = ''
  description.value = ''
  selected.value = []
  openGroups.value = []
  permsOpen.value = false
  showDrawer.value = false
}

async function save() {
  error.value = ''
  flash.value = ''
  try {
    if (editing.value) {
      await api.updateRole(editing.value.id, {
        name: name.value,
        description: description.value,
        permission_ids: selected.value,
      })
      flash.value = '已保存'
    } else {
      await api.createRole({
        name: name.value,
        code: code.value,
        description: description.value,
        permission_ids: selected.value,
      })
      flash.value = '已创建'
    }
    reset()
    await load()
  } catch (e: any) {
    error.value = e.message
  }
}

async function remove(role: Role) {
  const ok = await confirmDialog({title:'删除角色', message:`确认删除角色「${role.name}」？该角色下用户的绑定会被移除。`, okText:'删除', tone:'danger'}); if (!ok) return
  error.value = ''
  flash.value = ''
  try {
    await api.deleteRole(role.id)
    flash.value = '已删除'
    if (editing.value?.id === role.id) reset()
    await load()
  } catch (e: any) {
    error.value = e.message
  }
}

onMounted(load)
</script>
<template>
  <PageHeader title="角色管理">
    <template #actions>
      <button class="btn" @click="startCreate">新增角色</button>
    </template>
  </PageHeader>
  <div v-if="flash" class="flash">{{ flash }}</div>
  <div v-if="error && !showDrawer" class="flash error">{{ error }}</div>

  <section class="card">
    <div style="display:flex;gap:8px;align-items:center;margin-bottom:12px;flex-wrap:wrap">
      <input v-model="q" class="search" style="min-width:220px" placeholder="搜索名称/编码/描述" />
    </div>
    <table>
      <thead>
        <tr><th>名称</th><th>编码</th><th>描述</th><th>权限数</th><th>操作</th></tr>
      </thead>
      <tbody>
        <tr v-for="r in pagedRoles" :key="r.id">
          <td>{{ r.name }}</td>
          <td><code>{{ r.code }}</code></td>
          <td>{{ r.description }}</td>
          <td>{{ r.permission_ids.length }}</td>
          <td>
            <button class="btn ghost" @click="startEdit(r)">编辑</button>
            <button class="btn ghost" @click="remove(r)">删除</button>
          </td>
        </tr>
        <tr v-if="!filteredRoles.length"><td colspan="5" class="muted" style="padding:16px;text-align:center">{{ q.trim() ? '无匹配角色' : '暂无角色' }}</td></tr>
      </tbody>
    </table>
    <Pager :total="filteredRoles.length" v-model:page="page" v-model:pageSize="pageSize" />
  </section>

  <Drawer :open="showDrawer" :title="editing ? '编辑角色' : '新建角色'" @close="reset">
    <div v-if="error" class="flash error" style="margin-bottom:12px">{{ error }}</div>
    <div class="form-grid drawer-form">
      <label>角色名称<input v-model="name" required /></label>
      <label>角色编码<input v-model="code" :disabled="!!editing" placeholder="如 devops" /></label>
      <label class="wide">描述<input v-model="description" /></label>
    </div>
    <h3 style="margin: 16px 0 8px">权限</h3>
    <div class="collapse-picker">
      <button type="button" class="collapse-picker-head" @click="permsOpen = !permsOpen">
        <span>{{ selectedPermSummary() }}</span>
        <span class="perm-arrow" :class="{ open: permsOpen }">▸</span>
      </button>
      <div v-if="permsOpen" class="collapse-picker-body" style="display: block; padding-top: 12px">
        <div class="perm-groups">
          <div v-for="p in rootPermissions" :key="p.id" class="perm-group">
            <button type="button" class="perm-group-head" @click="toggleGroup(p.id)">
              <span class="perm-group-title">
                <span class="perm-arrow" :class="{ open: isOpen(p.id) }">▸</span>
                {{ p.name }}
                <span class="muted">{{ p.code }}</span>
              </span>
              <span class="muted">已选 {{ groupCount(p.id).picked }}/{{ groupCount(p.id).total }}</span>
            </button>
            <div v-if="isOpen(p.id)" class="perm-group-body">
              <label class="perm-item">
                <input type="checkbox" name="permissions" :value="p.code" :checked="selected.includes(p.id)" @change="toggle(p.id)" />
                {{ p.name }} <span class="muted">(本组)</span>
              </label>
              <label v-for="c in childrenOf(p.id)" :key="c.id" class="perm-item">
                <input type="checkbox" name="permissions" :value="c.code" :checked="selected.includes(c.id)" @change="toggle(c.id)" />
                {{ c.name }} <span class="muted">{{ c.code }}</span>
              </label>
            </div>
          </div>
        </div>
      </div>
    </div>
    <div style="margin-top: 16px; display: flex; gap: 8px">
      <button class="btn" @click="save">{{ editing ? '保存' : '创建' }}</button>
      <button class="btn ghost" @click="reset">取消</button>
    </div>
  </Drawer>
</template>
