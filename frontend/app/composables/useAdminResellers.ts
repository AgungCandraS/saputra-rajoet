import type { AdminReseller } from '~/types'

interface ResellerFilters {
  search?: string
  tier?: string
  page?: number
  limit?: number
}

export function useAdminResellers() {
  const resellers = ref<any[]>([])
  const pendingResellers = ref<any[]>([])
  const total = ref(0)
  const isLoading = ref(false)

  const getBaseUrl = () => {
    const runtimeConfig = useRuntimeConfig()
    return runtimeConfig.public.baseUrl || 'http://localhost:8080'
  }

  async function loadResellers(filters: ResellerFilters = {}) {
    isLoading.value = true
    try {
      const params = new URLSearchParams()
      if (filters.search) params.append('search', filters.search)
      if (filters.page) params.append('page', filters.page.toString())
      if (filters.limit) params.append('limit', filters.limit.toString())

      const res = await $fetch<any>(`${getBaseUrl()}/api/admin/resellers?${params.toString()}`)
      resellers.value = res.data || []
      total.value = res.meta?.total ?? 0
      pendingResellers.value = res.pending || []
    } catch (e) {
      console.error('Failed to load resellers:', e)
    } finally {
      isLoading.value = false
    }
  }

  async function getResellerById(id: string): Promise<any | undefined> {
    try {
      // In real backend, lookup reseller detail. Fallback to list search
      return resellers.value.find(r => r.id === id)
    } catch (e) {
      console.error(`Failed to get reseller ${id}:`, e)
      return undefined
    }
  }

  async function updateResellerStatus(id: string, status: string): Promise<boolean> {
    try {
      await $fetch(`${getBaseUrl()}/api/admin/resellers/${id}/status`, {
        method: 'PUT',
        body: { status },
      })
      await loadResellers()
      return true
    } catch (e) {
      console.error(`Failed to update reseller ${id} status to ${status}:`, e)
      return false
    }
  }

  return { resellers, pendingResellers, total, isLoading, loadResellers, getResellerById, updateResellerStatus }
}
