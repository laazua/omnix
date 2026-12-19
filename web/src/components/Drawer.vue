<script setup lang="ts">
defineProps<{ open: boolean; title: string }>()
const emit = defineEmits<{ (e: 'close'): void }>()
</script>

<template>
  <Teleport to="body">
    <div v-if="open" class="drawer-mask" @click.self="emit('close')">
      <aside class="drawer-panel" role="dialog" aria-modal="true" :aria-label="title">
        <div class="drawer-head">
          <h2 class="drawer-title">{{ title }}</h2>
          <button class="btn ghost btn-xs" type="button" @click="emit('close')">关闭</button>
        </div>
        <div class="drawer-body">
          <slot />
        </div>
      </aside>
    </div>
  </Teleport>
</template>

<style scoped>
.drawer-mask {
  position: fixed;
  inset: 0;
  background: rgba(15, 23, 42, 0.38);
  display: flex;
  justify-content: flex-end;
  z-index: 60;
}
.drawer-panel {
  width: min(560px, calc(100vw - 24px));
  height: 100%;
  background: var(--surface);
  border-left: 1px solid var(--line);
  box-shadow: -20px 0 50px rgba(15, 23, 42, 0.18);
  display: flex;
  flex-direction: column;
}
.drawer-head {
  padding: 16px 20px;
  border-bottom: 1px solid var(--line-light);
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  background: var(--surface);
}
.drawer-title { margin: 0; font-size: 18px; color: var(--fg-strong); }
.drawer-body {
  padding: 20px;
  overflow: auto;
  flex: 1;
}
.drawer-body :deep(.form-grid),
.drawer-body :deep(.grid-form) {
  grid-template-columns: 1fr;
}
.drawer-body :deep(.wide) {
  grid-column: auto;
}
@media (max-width: 640px) {
  .drawer-head { padding: 14px 16px; }
  .drawer-body { padding: 16px; }
}
</style>
