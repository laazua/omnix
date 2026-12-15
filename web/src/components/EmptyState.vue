<script setup lang="ts">
defineProps<{ title?: string; desc?: string }>()
</script>
<template>
  <div class="empty-state">
    <div class="empty-title">{{ title || '暂无数据' }}</div>
    <div v-if="desc">{{ desc }}</div>
    <div v-if="$slots.default" style="margin-top:12px"><slot /></div>
  </div>
</template>
