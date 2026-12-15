<script setup lang="ts">
defineProps<{ text?: string }>()
</script>
<template>
  <div class="loading-block" role="status" aria-live="polite">{{ text || '加载中...' }}</div>
</template>
