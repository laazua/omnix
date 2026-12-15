import { reactive } from 'vue'

export type Toast = { id: number; type: 'success' | 'error' | 'info'; message: string }
let seed = 1
export const ui = reactive({
  toasts: [] as Toast[],
  confirm: null as null | { title: string; message: string; okText?: string; cancelText?: string; tone?: 'danger' | 'primary'; resolve: (v: boolean) => void },
})

export function pushToast(message: string, type: Toast['type'] = 'info', ms = 2800) {
  const id = seed++
  ui.toasts.push({ id, type, message })
  setTimeout(() => { ui.toasts = ui.toasts.filter(t => t.id !== id) }, ms)
}

export function confirmDialog(opts: { title: string; message: string; okText?: string; cancelText?: string; tone?: 'danger' | 'primary' }) {
  return new Promise<boolean>((resolve) => { ui.confirm = { ...opts, resolve } })
}

export function resolveConfirm(v: boolean) {
  const c = ui.confirm
  ui.confirm = null
  c?.resolve(v)
}
