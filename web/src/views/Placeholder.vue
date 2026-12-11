<script setup lang="ts">
defineProps<{ title: string; desc?: string }>()
</script>
<template>
  <div class="card">
    <h1>{{ title }}</h1>
    <p class="muted" style="margin-top:8px">{{ desc || '该功能正在规划中，即将上线。' }}</p>
  </div>
</template>
