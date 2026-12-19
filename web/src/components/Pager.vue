<script setup lang="ts">
import { computed, watch } from 'vue'
const props = withDefaults(defineProps<{ total: number; page: number; pageSize: number; sizes?: number[] }>(), { sizes: () => [10, 20, 50] })
const emit = defineEmits<{ (e: 'update:page', v: number): void; (e: 'update:pageSize', v: number): void }>()
const pages = computed(() => Math.max(1, Math.ceil(props.total / (props.pageSize || 10))))
const from = computed(() => props.total === 0 ? 0 : (props.page - 1) * props.pageSize + 1)
const to = computed(() => Math.min(props.page * props.pageSize, props.total))
function setPage(p: number) { emit('update:page', Math.min(Math.max(1, p), pages.value)) }
function setSize(e: Event) { emit('update:pageSize', Number((e.target as HTMLSelectElement).value)); emit('update:page', 1) }
watch(pages, (n) => { if (props.page > n) emit('update:page', n) })
</script>

<template>
  <div v-if="total > 0" class="pager">
    <span class="pager-info">共 {{ total }} 条<span class="pager-info-range"> · 第 {{ from }}-{{ to }} 条</span></span>
    <div class="pager-actions">
      <label class="pager-size" aria-label="每页条数">
        <select :value="pageSize" @change="setSize">
          <option v-for="s in sizes" :key="s" :value="s">{{ s }} 条/页</option>
        </select>
      </label>
      <button class="btn ghost btn-xs pager-btn" type="button" :disabled="page <= 1" @click="setPage(page - 1)">上一页</button>
      <span class="pager-page">{{ page }} / {{ pages }}</span>
      <button class="btn ghost btn-xs pager-btn" type="button" :disabled="page >= pages" @click="setPage(page + 1)">下一页</button>
    </div>
  </div>
</template>

<style scoped>
.pager { display:flex; align-items:center; justify-content:space-between; gap:12px 16px; padding:12px 2px 4px; flex-wrap:wrap; color: var(--muted); }
.pager-info { font-size:13px; line-height: 32px; color: var(--muted); }
.pager-info-range { color: #94a3b8; }
.pager-actions { display:flex; align-items:center; gap:8px; flex-wrap:wrap; }
.pager-size { display:inline-flex; align-items:center; margin: 0; white-space: nowrap; }
.pager-size select {
  margin: 0;
  width: 112px;
  min-width: 112px;
  height: 32px;
  min-height: 32px;
  padding: 0 24px 0 10px;
  font-size: 13px;
  line-height: 30px;
  border: 1px solid var(--line-strong);
  border-radius: 8px;
  background-color: #fff;
  color: var(--fg);
  box-sizing: border-box;
  vertical-align: middle;
}
.pager-btn {
  height: 32px;
  min-height: 32px;
  padding: 0 12px;
  font-size: 13px;
  line-height: 30px;
  box-sizing: border-box;
  display: inline-flex;
  align-items: center;
  justify-content: center;
}
.pager-page {
  min-width: 56px;
  height: 32px;
  padding: 0 4px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  font-size: 13px;
  line-height: 1;
  color: var(--fg-soft);
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}
</style>
