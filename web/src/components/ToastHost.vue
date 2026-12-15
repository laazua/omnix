<script setup lang="ts">
import { ui } from '../store/ui'
</script>
<template>
  <div class="toast-host" aria-live="polite" aria-atomic="true">
    <div v-for="t in ui.toasts" :key="t.id" class="toast" :class="t.type">{{ t.message }}</div>
  </div>
</template>
