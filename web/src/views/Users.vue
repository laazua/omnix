<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { api } from '../api/client'
import PageHeader from '../components/PageHeader.vue'
import Drawer from '../components/Drawer.vue'
import Pager from '../components/Pager.vue'
import { confirmDialog, pushToast } from '../store/ui'

type Role = { id: number; name: string; code: string }
type UserRow = { id: number; username: string; role: string; roles: string[]; role_ids: number[] }

const users = ref<UserRow[]>([])
const roles = ref<Role[]>([])
const error = ref('')
const flash = ref('')

const username = ref('')
const password = ref('')
const selected = ref<number[]>([])
const rolesOpen = ref(false)
const editing = ref<UserRow | null>(null)
const showDrawer = ref(false)
const q = ref('')
const page = ref(1)
const pageSize = ref(10)
const PASSWORD_RULE = '至少 8 位，且包含大写字母/小写字母/数字/符号中的 3 类，不能与用户名相同或包含用户名'
function passwordStrengthError(name: string, pw: string): string {
  if (pw.length < 8) return PASSWORD_RULE
  let classes = 0
  if (/[A-Z]/.test(pw)) classes++
  if (/[a-z]/.test(pw)) classes++
  if (/[0-9]/.test(pw)) classes++
  if (/[^A-Za-z0-9]/.test(pw)) classes++
  if (classes < 3) return PASSWORD_RULE
  const n = name.trim().toLowerCase()
  if (n) {
    const p = pw.toLowerCase()
    if (p === n || p.includes(n)) return PASSWORD_RULE
  }
  return ''
}
const filteredUsers = computed(() => {
  const kw = q.value.trim().toLowerCase()
  if (!kw) return users.value
  return users.value.filter((u:any) => [u.username, ...(u.roles||[]), u.role].filter(Boolean).join(' ').toLowerCase().includes(kw))
})
const pagedUsers = computed(() => filteredUsers.value.slice((page.value-1)*pageSize.value, page.value*pageSize.value))
watch(q, () => { page.value = 1 })

function toggle(id: number) {
  const i = selected.value.indexOf(id)
  if (i >= 0) selected.value.splice(i, 1)
  else selected.value.push(id)
}

function startCreate() {
  reset()
  showDrawer.value = true
}

function startEdit(u: UserRow) {
  editing.value = u
  username.value = u.username
  password.value = ''
  selected.value = [...(u.role_ids || [])]
  rolesOpen.value = false
  error.value = ''
  showDrawer.value = true
}

function reset() {
  editing.value = null
  username.value = ''
  password.value = ''
  selected.value = []
  rolesOpen.value = false
  showDrawer.value = false
}

async function load() {
  const d = await api.users()
  users.value = d.items || []
  roles.value = d.roles || []
}

async function save() {
  error.value = ''
  flash.value = ''
  const name = editing.value ? editing.value.username : username.value
  const pw = password.value
  if (!editing.value || pw) {
    const msg = passwordStrengthError(name, pw)
    if (msg) { error.value = msg; return }
  }
  try {
    if (editing.value) {
      await api.updateUser(editing.value.id, { password: password.value, role_ids: selected.value })
      flash.value = '已保存'
    } else {
      await api.createUser({ username: username.value, password: password.value, role_ids: selected.value })
      flash.value = '已创建'
    }
    reset()
    await load()
  } catch (e: any) {
    error.value = e.message
  }
}

async function remove(u: UserRow) {
  const ok = await confirmDialog({title:'删除用户', message:`确认删除用户「${u.username}」？`, okText:'删除', tone:'danger'}); if (!ok) return
  error.value = ''
  flash.value = ''
  try {
    await api.deleteUser(u.id)
    flash.value = '已删除'
    if (editing.value?.id === u.id) reset()
    await load()
  } catch (e: any) {
    error.value = e.message
  }
}

const roleLabels: Record<string, string> = { admin: '管理员', ops: '运维', requester: '申请人' }
function roleNames(u: UserRow) {
  const codes = u.roles?.length ? u.roles : [u.role]
  return codes.map((c) => roleLabels[c] || c).join(' / ')
}
function selectedRoleSummary() {
  const names = roles.value.filter((r) => selected.value.includes(r.id)).map((r) => r.name)
  if (!names.length) return '未选择角色'
  return `已选 ${names.length} 个：${names.join('、')}`
}

onMounted(load)
</script>
<template>
  <PageHeader title="用户管理">
    <template #actions>
      <button class="btn" @click="startCreate">新增用户</button>
    </template>
  </PageHeader>
  <div v-if="flash" class="flash">{{ flash }}</div>
  <div v-if="error && !showDrawer" class="flash error">{{ error }}</div>

  <section class="card">
    <div style="display:flex;gap:8px;align-items:center;margin-bottom:12px;flex-wrap:wrap">
      <input v-model="q" class="search" style="min-width:220px" placeholder="搜索用户名/角色" />
    </div>
    <table>
      <thead>
        <tr><th>用户名</th><th>角色</th><th>操作</th></tr>
      </thead>
      <tbody>
        <tr v-for="u in pagedUsers" :key="u.id">
          <td>{{ u.username }}</td>
          <td>{{ roleNames(u) }}</td>
          <td>
            <button class="btn ghost" @click="startEdit(u)">编辑</button>
            <button class="btn ghost" @click="remove(u)">删除</button>
          </td>
        </tr>
        <tr v-if="!filteredUsers.length"><td colspan="3" class="muted" style="padding:16px;text-align:center">{{ q.trim() ? '无匹配用户' : '暂无用户' }}</td></tr>
      </tbody>
    </table>
    <Pager :total="filteredUsers.length" v-model:page="page" v-model:pageSize="pageSize" />
  </section>

  <Drawer :open="showDrawer" :title="editing ? `编辑用户 ${editing.username}` : '新建用户'" @close="reset">
    <div v-if="error" class="flash error" style="margin-bottom:12px">{{ error }}</div>
    <div class="form-grid drawer-form">
      <label>用户名<input name="username" v-model="username" :disabled="!!editing" required /></label>
      <label>{{ editing ? '新密码（留空不变）' : '密码' }}<input name="password" v-model="password" type="password" :required="!editing" /><span class="muted" style="font-size:12px">{{ PASSWORD_RULE }}</span></label>
      <div class="wide">
        <span class="field-label">角色</span>
        <div class="collapse-picker">
          <button type="button" class="collapse-picker-head" @click="rolesOpen = !rolesOpen">
            <span>{{ selectedRoleSummary() }}</span>
            <span class="perm-arrow" :class="{ open: rolesOpen }">▸</span>
          </button>
          <div v-if="rolesOpen" class="collapse-picker-body">
            <label v-for="r in roles" :key="r.id" class="perm-item">
              <input type="checkbox" name="roles" :value="r.code" :checked="selected.includes(r.id)" @change="toggle(r.id)" />
              {{ r.name }} <span class="muted">{{ r.code }}</span>
            </label>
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
