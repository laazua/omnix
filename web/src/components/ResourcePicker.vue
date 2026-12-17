<script setup lang="ts">
import { computed, ref } from 'vue'

const props = withDefaults(defineProps<{
  modelValue?: number[]
  resources: any[]
  label?: string
  modalTitle?: string
  buttonText?: string
  statusMap?: Record<number, { text: string; tone?: string }>
}>(), {
  modelValue: () => [],
  label: '目标主机',
  modalTitle: '选择目标主机',
  buttonText: '选择主机',
  statusMap: () => ({}),
})
const emit = defineEmits<{ (e: 'update:modelValue', v: number[]): void }>()

const selected = computed<number[]>({
  get: () => (props.modelValue || []).map(Number),
  set: (v) => emit('update:modelValue', v),
})

function resourceTags(r: any): string[] {
  try { const v = JSON.parse(r.tags || '[]'); return Array.isArray(v) ? v.filter(Boolean).map(String) : [] } catch { return [] }
}
function hostLabel(id: number) {
  const r = props.resources.find((x: any) => Number(x.id) === Number(id))
  return r ? `${r.name}(${r.ip || r.private_ip || r.public_ip || '-'})` : `#${id}`
}

const activeTag = ref<string>('全部')
const showHostPicker = ref(false)
const hostQuery = ref('')
const selectableResources = computed(() => props.resources.filter((r: any) => r.status !== '已回收'))
const hostSuggestions = computed(() => {
  const q = hostQuery.value.trim().toLowerCase()
  if (!q) return []
  const picked = new Set(selected.value)
  return selectableResources.value.filter((r: any) => {
    const hay = [r.name, r.ip, r.private_ip, r.public_ip, r.env, ...(resourceTags(r))].filter(Boolean).join(' ').toLowerCase()
    return hay.includes(q)
  }).slice(0, 8).map((r: any) => ({ ...r, _selected: picked.has(Number(r.id)) }))
})
function toggleHostById(id: number) {
  const ids = new Set<number>(selected.value)
  const n = Number(id)
  if (ids.has(n)) ids.delete(n); else ids.add(n)
  selected.value = Array.from(ids)
}
function pickFirstSuggestion() {
  const first = hostSuggestions.value[0]
  if (!first) return
  toggleHostById(Number(first.id))
  hostQuery.value = ''
}
const groupedResources = computed(() => {
  const groups = new Map<string, any[]>()
  for (const r of selectableResources.value) {
    const tags = resourceTags(r)
    const key = tags[0] || '未分组'
    if (!groups.has(key)) groups.set(key, [])
    groups.get(key)!.push(r)
  }
  return Array.from(groups.entries()).map(([tag, items]) => ({ tag, items }))
})
const visibleItems = computed(() => {
  if (activeTag.value === '全部') return selectableResources.value
  const g = groupedResources.value.find((x: any) => x.tag === activeTag.value)
  return g ? g.items : []
})
const activeGroupLabel = computed(() => activeTag.value === '全部' ? '全部主机' : activeTag.value)
function groupAllSelected(items: any[]) { return items.length > 0 && items.every((r: any) => selected.value.includes(Number(r.id))) }
function toggleGroup(items: any[], checked: boolean) {
  const ids = new Set<number>(selected.value)
  for (const r of items) {
    const id = Number(r.id)
    if (checked) ids.add(id); else ids.delete(id)
  }
  selected.value = Array.from(ids)
}
function selectedInGroup(items: any[]) { return items.filter((r: any) => selected.value.includes(Number(r.id))).length }
function remove(id: number) { selected.value = selected.value.filter((n) => Number(n) !== Number(id)) }
</script>

<template>
  <div class="host-picker-wrap">
    <div class="host-picker-head">
      <span class="field-label">{{ label }}（已选 {{ selected.length }} / {{ selectableResources.length }}）</span>
      <div class="host-picker-actions">
        <button type="button" class="btn ghost btn-xs" @click="showHostPicker = true">{{ buttonText }}</button>
        <button type="button" class="btn ghost btn-xs" @click="selected = []">清空</button>
      </div>
    </div>
    <div class="selected-hosts-wrap">
      <div class="selected-hosts" :class="{ empty: !selected.length }">
        <template v-if="selected.length">
          <span v-for="id in selected" :key="id" class="selected-host-chip">
            <span class="selected-host-name">{{ hostLabel(id) }}</span>
            <button type="button" class="chip-remove" @click="remove(id)" :aria-label="`移除 ${hostLabel(id)}`">×</button>
          </span>
        </template>
        <input v-model="hostQuery" class="host-search-input" type="text" :placeholder="selected.length ? '搜索并添加主机...' : '搜索主机名/IP/标签进行选择...'" @keydown.enter.prevent="pickFirstSuggestion()" @keydown.esc="hostQuery = ''">
      </div>
      <div v-if="hostQuery.trim()" class="host-suggest">
        <button v-for="r in hostSuggestions" :key="r.id" type="button" class="host-suggest-item" @click="toggleHostById(Number(r.id)); hostQuery = ''">
          <span class="suggest-check" :class="{ on: r._selected }">{{ r._selected ? '✓' : '+' }}</span>
          <span class="host-name">{{ r.name }} <span v-if="statusMap[Number(r.id)]" :style="{color: statusMap[Number(r.id)].tone==='ok' ? '#16a34a' : '#dc2626', fontSize:'12px', marginLeft:'6px'}">{{ statusMap[Number(r.id)].text }}</span></span>
          <span class="host-ip muted">{{ r.ip || r.private_ip || r.public_ip || '-' }}</span>
          <span class="host-tag">{{ resourceTags(r)[0] || '未分组' }}</span>
        </button>
        <div v-if="!hostSuggestions.length" class="muted" style="padding:8px 10px;font-size:12px">无匹配主机</div>
      </div>
    </div>

    <div v-if="showHostPicker" class="host-picker-overlay" @click.self="showHostPicker = false">
      <div class="host-picker-modal" role="dialog" :aria-label="modalTitle">
        <div class="host-picker-modal-head">
          <div>
            <h3>{{ modalTitle }}</h3>
            <div class="muted">已选 {{ selected.length }} / {{ selectableResources.length }} 台</div>
          </div>
          <button type="button" class="btn ghost" @click="showHostPicker = false">完成</button>
        </div>
        <div class="tag-tabs">
          <button type="button" class="tag-tab" :class="{ active: activeTag === '全部' }" @click="activeTag = '全部'">全部 <span class="tag-tab-count">{{ selectableResources.length }}</span></button>
          <button v-for="g in groupedResources" :key="g.tag" type="button" class="tag-tab" :class="{ active: activeTag === g.tag }" @click="activeTag = g.tag">
            {{ g.tag }} <span class="tag-tab-count">{{ selectedInGroup(g.items) }}/{{ g.items.length }}</span>
          </button>
        </div>
        <div class="host-list-head">
          <label class="host-group-check" title="全选/取消当前列表">
            <input type="checkbox" :checked="groupAllSelected(visibleItems)" @change="toggleGroup(visibleItems, ($event.target as HTMLInputElement).checked)">
            <span class="host-list-title">{{ activeGroupLabel }}</span>
          </label>
          <div class="host-picker-actions">
            <span class="muted">{{ visibleItems.length }} 台</span>
            <button type="button" class="btn ghost btn-xs" @click="toggleGroup(visibleItems, true)">选中当前</button>
            <button type="button" class="btn ghost btn-xs" @click="toggleGroup(visibleItems, false)">取消当前</button>
          </div>
        </div>
        <div class="host-group-items picker-list">
          <label v-for="r in visibleItems" :key="r.id" class="host-opt">
            <input type="checkbox" :value="Number(r.id)" v-model="selected">
            <span class="host-name">{{ r.name }} <span v-if="statusMap[Number(r.id)]" :style="{color: statusMap[Number(r.id)].tone==='ok' ? '#16a34a' : '#dc2626', fontSize:'12px', marginLeft:'6px'}">{{ statusMap[Number(r.id)].text }}</span></span>
            <span class="host-ip muted">{{ r.ip || r.private_ip || r.public_ip || '-' }}</span>
            <span class="host-meta muted">
              <span v-if="activeTag === '全部'" class="host-tag">{{ resourceTags(r)[0] || '未分组' }}</span>
              <span v-if="r.env">{{ r.env }}</span>
            </span>
          </label>
          <div v-if="!visibleItems.length" class="muted" style="padding:10px 6px">暂无可选主机</div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.field-label{font-size:14px;color:var(--fg-soft);font-weight:500}
.host-picker-head{display:flex;align-items:center;justify-content:space-between;gap:12px;margin-bottom:8px;min-height:32px}
.host-picker-actions{display:flex;gap:8px;align-items:center;flex-wrap:wrap}
.btn-xs{padding:2px 10px;font-size:12px;line-height:1.6}
.selected-hosts-wrap{position:relative}
.selected-hosts{min-height:42px;max-height:96px;overflow:auto;border:1px solid #e5e7eb;border-radius:8px;background:#fff;padding:8px;display:flex;flex-wrap:wrap;gap:8px;align-content:flex-start}
.selected-hosts.empty{align-items:center}
.host-search-input{border:0;outline:none;min-width:180px;flex:1 1 180px;padding:4px 2px;font-size:13px;background:transparent;color:#111827}
.host-suggest{position:absolute;left:0;right:0;top:calc(100% + 4px);z-index:20;background:#fff;border:1px solid #e5e7eb;border-radius:8px;box-shadow:0 10px 24px rgba(15,23,42,.12);max-height:260px;overflow:auto}
.host-suggest-item{width:100%;display:grid;grid-template-columns:24px minmax(100px,1fr) minmax(100px,1fr) auto;gap:10px;align-items:center;padding:8px 10px;border:0;background:#fff;text-align:left;cursor:pointer;font-size:13px}
.host-suggest-item:hover{background:#f8fafc}
.suggest-check{width:20px;height:20px;border-radius:999px;border:1px solid #cbd5e1;display:inline-flex;align-items:center;justify-content:center;color:#64748b;font-size:12px}
.suggest-check.on{background:#eff6ff;border-color:#93c5fd;color:#2563eb}
.selected-host-chip{display:inline-flex;align-items:center;gap:6px;max-width:100%;padding:4px 8px;border-radius:999px;background:#f1f5f9;color:#334155;font-size:12px;line-height:1.4}
.selected-host-name{overflow:hidden;text-overflow:ellipsis;white-space:nowrap;max-width:260px}
.chip-remove{border:0;background:transparent;color:#64748b;cursor:pointer;padding:0 2px;font-size:14px;line-height:1}
.chip-remove:hover{color:#dc2626}
.host-picker-overlay{position:fixed;inset:0;background:rgba(15,23,42,.35);display:flex;align-items:center;justify-content:center;padding:24px;z-index:1000}
.host-picker-modal{width:min(920px,100%);max-height:min(80vh,760px);display:flex;flex-direction:column;background:#fff;border:1px solid #e5e7eb;border-radius:12px;box-shadow:0 20px 50px rgba(15,23,42,.2);overflow:hidden}
.host-picker-modal-head{padding:14px 16px;border-bottom:1px solid #eef0f3;display:flex;align-items:flex-start;justify-content:space-between;gap:12px}
.host-picker-modal-head h3{margin:0 0 4px 0;font-size:18px}
.tag-tabs{display:flex;gap:6px;padding:10px 12px;border-bottom:1px solid #eef0f3;overflow-x:auto;white-space:nowrap;background:#fafafa}
.tag-tab{border:1px solid #e5e7eb;background:#fff;color:#475569;border-radius:999px;padding:4px 10px;font-size:12px;cursor:pointer;display:inline-flex;align-items:center;gap:6px;flex:0 0 auto}
.tag-tab:hover{border-color:#cbd5e1;color:#111827}
.tag-tab.active{background:#eff6ff;border-color:#93c5fd;color:#1d4ed8}
.tag-tab-count{font-size:11px;color:inherit;opacity:.85}
.host-list-head{padding:8px 12px;border-bottom:1px solid #eef0f3;display:flex;align-items:center;justify-content:space-between;gap:12px;background:#fff}
.host-group-check{display:inline-flex;align-items:center;gap:8px;cursor:pointer;font-size:13px;color:#334155}
.host-group-check input,.host-opt input{width:16px;height:16px;margin:0;flex:0 0 auto}
.host-list-title{font-weight:600}
.host-group-items{padding:4px 8px}
.picker-list{overflow:auto;max-height:52vh;min-height:180px}
.host-opt{display:grid;grid-template-columns:18px minmax(120px,1.2fr) minmax(120px,1fr) minmax(90px,.7fr);align-items:center;gap:10px;padding:7px 6px;font-size:13px;border-radius:6px;cursor:pointer}
.host-opt:hover{background:#f8fafc}
.host-name{color:#111827;word-break:break-word}
.host-ip,.host-meta{font-size:12px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.host-meta{display:flex;gap:6px;justify-content:flex-end}
.host-tag{background:#f1f5f9;color:#475569;border-radius:4px;padding:1px 6px;font-size:11px}
@media (max-width: 900px){
  .host-picker-overlay{padding:12px}
  .host-opt{grid-template-columns:18px 1fr;}
  .host-ip,.host-meta{grid-column:2;justify-content:flex-start}
  .selected-host-name{max-width:180px}
}
</style>
