import { defineStore } from 'pinia'
import { ref, computed } from 'vue'

export interface Toast {
  id: string
  type: 'success' | 'error' | 'warning' | 'info'
  message: string
  duration?: number
}

export interface Modal {
  id: string
  component: string
  props?: Record<string, any>
}

export const useUiStore = defineStore('ui', () => {
  const sidebarCollapsed = ref(false)
  const toasts = ref<Toast[]>([])
  const activeModals = ref<Modal[]>([])
  const isLoading = ref(false)
  const loadingMessage = ref('')

  const hasActiveModal = computed(() => activeModals.value.length > 0)

  function toggleSidebar() {
    sidebarCollapsed.value = !sidebarCollapsed.value
  }

  function setSidebarCollapsed(collapsed: boolean) {
    sidebarCollapsed.value = collapsed
  }

  function showToast(type: Toast['type'], message: string, duration = 4000) {
    const id = `toast-${Date.now()}-${Math.random().toString(36).slice(2)}`
    const toast: Toast = { id, type, message, duration }
    toasts.value.push(toast)

    if (duration > 0) {
      setTimeout(() => {
        removeToast(id)
      }, duration)
    }

    return id
  }

  function removeToast(id: string) {
    toasts.value = toasts.value.filter(t => t.id !== id)
  }

  function showSuccess(message: string, duration?: number) {
    return showToast('success', message, duration)
  }

  function showError(message: string, duration?: number) {
    return showToast('error', message, duration)
  }

  function showWarning(message: string, duration?: number) {
    return showToast('warning', message, duration)
  }

  function showInfo(message: string, duration?: number) {
    return showToast('info', message, duration)
  }

  function openModal(component: string, props?: Record<string, any>) {
    const id = `modal-${Date.now()}`
    activeModals.value.push({ id, component, props })
    return id
  }

  function closeModal(id?: string) {
    if (id) {
      activeModals.value = activeModals.value.filter(m => m.id !== id)
    } else {
      activeModals.value.pop()
    }
  }

  function closeAllModals() {
    activeModals.value = []
  }

  function setLoading(loading: boolean, message = '') {
    isLoading.value = loading
    loadingMessage.value = message
  }

  return {
    sidebarCollapsed,
    toasts,
    activeModals,
    isLoading,
    loadingMessage,
    hasActiveModal,
    toggleSidebar,
    setSidebarCollapsed,
    showToast,
    removeToast,
    showSuccess,
    showError,
    showWarning,
    showInfo,
    openModal,
    closeModal,
    closeAllModals,
    setLoading,
  }
})