import { ref } from 'vue'

export type ToastKind = 'info' | 'success' | 'error'

/** A button in a toast («Anular»): it closes the toast and runs. */
export interface ToastAction {
  label: string
  run: () => unknown
}

export interface ToastMessage {
  id: number
  message: string
  kind: ToastKind
  action?: ToastAction
}

const toasts = ref<ToastMessage[]>([])
let nextToastId = 1

function removeToast(id: number) {
  toasts.value = toasts.value.filter((toast) => toast.id !== id)
}

function showToast(message: string, kind: ToastKind = 'info', timeoutMs = 4_000, action?: ToastAction) {
  const id = nextToastId++
  toasts.value.push(action ? { id, message, kind, action } : { id, message, kind })
  window.setTimeout(() => removeToast(id), timeoutMs)
  return id
}

export function useToast() {
  return {
    toasts,
    showToast,
    removeToast,
  }
}
