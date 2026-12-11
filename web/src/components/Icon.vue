<script setup lang="ts">
defineProps<{ name: string }>()
</script>
<template>
  <svg class="icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
    <g v-if="name==='users'"><path d="M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/><path d="M22 21v-2a4 4 0 0 0-3-3.87"/><path d="M16 3.13a4 4 0 0 1 0 7.75"/></g>
    <g v-else-if="name==='role'"><circle cx="12" cy="8" r="3"/><path d="M5 20a7 7 0 0 1 14 0"/><path d="M19 8l1.5 1.5L23 7"/></g>
    <g v-else-if="name==='lock'"><rect x="5" y="11" width="14" height="10" rx="2"/><path d="M8 11V7a4 4 0 1 1 8 0v4"/></g>
    <g v-else-if="name==='resource'"><rect x="3" y="4" width="7" height="7" rx="1"/><rect x="14" y="4" width="7" height="7" rx="1"/><rect x="3" y="14" width="7" height="7" rx="1"/><rect x="14" y="14" width="7" height="7" rx="1"/></g>
    <g v-else-if="name==='ticket'"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><path d="M14 2v6h6"/><path d="M16 13H8"/><path d="M16 17H8"/></g>
    <g v-else-if="name==='cloud'"><path d="M18 10a4 4 0 0 0-7.9-1A5 5 0 0 0 6 14h12a3 3 0 0 0 0-6z"/></g>
    <g v-else-if="name==='pipeline'"><circle cx="6" cy="6" r="2"/><circle cx="18" cy="12" r="2"/><circle cx="6" cy="18" r="2"/><path d="M8 6h4l4 6h0"/><path d="M8 18h4l4-6"/></g>
    <g v-else-if="name==='ai'"><path d="M12 2l1.8 4.2L18 8l-4.2 1.8L12 14l-1.8-4.2L6 8l4.2-1.8L12 2z"/><path d="M19 15l.9 2.1 2.1.9-2.1.9-.9 2.1-.9-2.1-2.1-.9 2.1-.9.9-2.1z"/><path d="M5 15l.9 2.1 2.1.9-2.1.9-.9 2.1-.9-2.1-2.1-.9 2.1-.9.9-2.1z"/></g>
    <g v-else-if="name==='home'"><path d="M3 10.5 12 3l9 7.5"/><path d="M5 9.5V21h14V9.5"/><path d="M9 21v-6h6v6"/></g>
    <g v-else-if="name==='log'"><path d="M4 4h10l4 4v12H4z"/><path d="M14 4v4h4"/><path d="M8 13h8"/><path d="M8 17h5"/></g>
    <g v-else-if="name==='key'"><circle cx="8" cy="10" r="3"/><path d="M10.8 11.2 21 21"/><path d="M17 17l2 2"/><path d="M19 15l2 2"/></g>
    <g v-else-if="name==='setting'"><circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.7 1.7 0 0 0 .34 1.87l.06.06a2 2 0 0 1-2.83 2.83l-.06-.06A1.7 1.7 0 0 0 15 19.4a1.7 1.7 0 0 0-1 .3 1.7 1.7 0 0 0-.7 1.43V21a2 2 0 0 1-4 0v-.09A1.7 1.7 0 0 0 8.2 19.4a1.7 1.7 0 0 0-1.87.34l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06A1.7 1.7 0 0 0 3.8 15a1.7 1.7 0 0 0-1.5-1H2.2a2 2 0 0 1 0-4h.09A1.7 1.7 0 0 0 3.8 8.2a1.7 1.7 0 0 0-.34-1.87l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06A1.7 1.7 0 0 0 8.2 3.8 1.7 1.7 0 0 0 9 3.6a1.7 1.7 0 0 0 1-.3V3a2 2 0 0 1 4 0v.09a1.7 1.7 0 0 0 1 1.51 1.7 1.7 0 0 0 1.87-.34l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06A1.7 1.7 0 0 0 20.2 9c.17.37.3.64.3 1s-.13.63-.3 1a1.7 1.7 0 0 0-.8 1z"/></g>
    <g v-else><circle cx="12" cy="12" r="9"/></g>
  </svg>
</template>
