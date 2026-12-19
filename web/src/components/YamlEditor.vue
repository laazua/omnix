<script setup lang="ts">
import { onMounted, onBeforeUnmount, ref, watch } from 'vue'
import { EditorState } from '@codemirror/state'
import { EditorView, basicSetup } from 'codemirror'
import { yaml as yamlLang } from '@codemirror/lang-yaml'

const props = defineProps<{ modelValue: string }>()
const emit = defineEmits<{ (e:'update:modelValue', v:string): void }>()
const el = ref<HTMLElement | null>(null)
let view: EditorView | null = null

onMounted(() => {
  if (!el.value) return
  const state = EditorState.create({
    doc: props.modelValue || '',
    extensions: [
      basicSetup,
      yamlLang(),
      EditorView.updateListener.of((u) => {
        if (u.docChanged) emit('update:modelValue', u.state.doc.toString())
      }),
      EditorView.lineWrapping,
      EditorView.theme({
        '&': { fontSize: '13px', border: '1px solid #cbd5e1', borderRadius: '8px', background: '#fff' },
        '&.cm-focused': { outline: '2px solid #14b8a6', outlineOffset: '1px' },
        '.cm-scroller': { minHeight: '220px', maxHeight: '420px', fontFamily: 'ui-monospace, SFMono-Regular, Menlo, monospace' },
        '.cm-gutters': { background: '#f8fafc', borderRight: '1px solid #edf2f7', color: '#64748b' },
        '.cm-content': { padding: '8px 0' },
      }),
    ],
  })
  view = new EditorView({ state, parent: el.value })
})

watch(() => props.modelValue, (v) => {
  if (!view) return
  const cur = view.state.doc.toString()
  if ((v || '') !== cur) view.dispatch({ changes: { from: 0, to: cur.length, insert: v || '' } })
})

onBeforeUnmount(() => { view?.destroy(); view = null })
</script>

<template>
  <div ref="el" class="yaml-editor"></div>
</template>
