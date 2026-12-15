<script setup lang="ts">
import { ui, resolveConfirm } from '../store/ui'
function onKey(e: KeyboardEvent) { if (e.key === 'Escape') resolveConfirm(false) }
</script>
<template>
  <div v-if="ui.confirm" class="modal-backdrop" @click.self="resolveConfirm(false)" @keydown="onKey">
    <div class="modal" role="dialog" aria-modal="true" :aria-label="ui.confirm.title">
      <h3>{{ ui.confirm.title }}</h3>
      <p>{{ ui.confirm.message }}</p>
      <div class="modal-actions">
        <button class="btn ghost" @click="resolveConfirm(false)">{{ ui.confirm.cancelText || '取消' }}</button>
        <button :class="ui.confirm.tone === 'danger' ? 'danger' : ''" @click="resolveConfirm(true)">{{ ui.confirm.okText || '确认' }}</button>
      </div>
    </div>
  </div>
</template>
