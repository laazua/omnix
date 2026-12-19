<script setup lang="ts">
defineProps<{ title?: string; desc?: string }>()
</script>
<template>
  <div class="empty-state">
    <div class="empty-title">{{ title || '暂无数据' }}</div>
    <div v-if="desc" class="empty-desc">{{ desc }}</div>
    <div v-if="$slots.default" class="empty-actions"><slot /></div>
  </div>
</template>
