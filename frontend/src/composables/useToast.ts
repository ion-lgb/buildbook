import { reactive } from 'vue'

export interface ToastItem {
  id: number
  type: 'success' | 'error' | 'info'
  message: string
}

const state = reactive<{ items: ToastItem[] }>({
  items: [],
})

let nextId = 1

export function useToast() {
  function push(type: ToastItem['type'], message: string, durationMs = 3200) {
    const id = nextId++
    state.items.push({ id, type, message })
    if (durationMs > 0) {
      window.setTimeout(() => remove(id), durationMs)
    }
  }

  function remove(id: number) {
    const idx = state.items.findIndex((t) => t.id === id)
    if (idx !== -1) {
      state.items.splice(idx, 1)
    }
  }

  return {
    toasts: state.items,
    success: (msg: string) => push('success', msg, 2800),
    error: (msg: string) => push('error', msg, 4500),
    info: (msg: string) => push('info', msg, 3000),
    remove,
  }
}
