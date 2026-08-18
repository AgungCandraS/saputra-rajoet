import { ref } from 'vue'

export interface ToastMessage {
  id: string
  title?: string
  message: string
  type: 'success' | 'error' | 'info' | 'warning'
}

const toasts = ref<ToastMessage[]>([])

export function useToast() {
  function showToast(message: string, type: ToastMessage['type'] = 'success', title?: string) {
    const id = `toast-${Date.now()}-${Math.random().toString(36).substr(2, 4)}`
    const toast: ToastMessage = { id, message, type, title }
    toasts.value.push(toast)

    setTimeout(() => {
      removeToast(id)
    }, 4000)
  }

  function removeToast(id: string) {
    toasts.value = toasts.value.filter(t => t.id !== id)
  }

  return {
    toasts,
    showToast,
    removeToast,
    success: (msg: string, title?: string) => showToast(msg, 'success', title),
    error: (msg: string, title?: string) => showToast(msg, 'error', title),
    info: (msg: string, title?: string) => showToast(msg, 'info', title),
    warning: (msg: string, title?: string) => showToast(msg, 'warning', title),
  }
}
