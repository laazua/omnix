<script setup lang="ts">
import { nextTick, onBeforeUnmount, watch } from 'vue'
import { ui, resolveConfirm } from '../store/ui'

function onKey(e: KeyboardEvent) {
  if (!ui.confirm) return
  if (e.key === 'Escape') { e.preventDefault(); resolveConfirm(false) }
}
watch(() => !!ui.confirm, async (open) => {
  if (open) {
    window.addEventListener('keydown', onKey)
    await nextTick()
    const el = document.querySelector<HTMLElement>('.modal .modal-actions button:last-child')
    el?.focus()
  } else {
    window.removeEventListener('keydown', onKey)
  }
})
onBeforeUnmount(() => window.removeEventListener('keydown', onKey))
</script>
<template>
  <div v-if="ui.confirm" class="modal-backdrop" @click.self="resolveConfirm(false)">
    <div class="modal" role="dialog" aria-modal="true" :aria-label="ui.confirm.title" aria-describedby="confirm-dialog-message">
      <h3>{{ ui.confirm.title }}</h3>
      <p id="confirm-dialog-message">{{ ui.confirm.message }}</p>
      <div class="modal-actions">
        <button class="btn ghost" type="button" @click="resolveConfirm(false)">{{ ui.confirm.cancelText || '取消' }}</button>
        <button type="button" :class="ui.confirm.tone === 'danger' ? 'danger' : ''" @click="resolveConfirm(true)">{{ ui.confirm.okText || '确认' }}</button>
      </div>
    </div>
  </div>
</template>
