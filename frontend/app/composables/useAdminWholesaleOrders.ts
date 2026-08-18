import type { WholesaleOrder, WholesaleOrderStatus } from '~/types'

interface WholesaleOrderFilters {
  search?: string
  status?: string
  page?: number
  limit?: number
}

export function useAdminWholesaleOrders() {
  const orders = ref<WholesaleOrder[]>([])
  const total = ref(0)
  const isLoading = ref(false)

  const summary = computed(() => {
    const pendingDp = orders.value.filter(o => o.status === 'menunggu-dp').length
    const activeOrders = orders.value.filter(o => o.status !== 'selesai').length
    const revenue = orders.value.reduce((acc, o) => acc + (o.totalAmount || 0), 0)
    const formattedRev = new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 }).format(revenue)
    return {
      pendingDp,
      activeOrders,
      grossRevenue: formattedRev,
    }
  })

  const getBaseUrl = () => {
    const runtimeConfig = useRuntimeConfig()
    return runtimeConfig.public.baseUrl || 'http://localhost:8080'
  }

  async function loadWholesaleOrders(filters: WholesaleOrderFilters = {}) {
    isLoading.value = true
    try {
      const params = new URLSearchParams()
      if (filters.status) params.append('status', filters.status)
      if (filters.search) params.append('search', filters.search)
      if (filters.page) params.append('page', filters.page.toString())
      if (filters.limit) params.append('limit', filters.limit.toString())

      const res = await $fetch<any>(`${getBaseUrl()}/api/admin/resellers/orders?${params.toString()}`)
      orders.value = res.data || []
      total.value = res.meta?.total ?? 0
    } catch (e) {
      console.error('Failed to load wholesale orders:', e)
    } finally {
      isLoading.value = false
    }
  }

  async function getWholesaleOrderById(id: string): Promise<WholesaleOrder | undefined> {
    try {
      return await $fetch<WholesaleOrder>(`${getBaseUrl()}/api/admin/resellers/orders/${id}`)
    } catch (e) {
      console.error(`Failed to get wholesale order ${id}:`, e)
      return undefined
    }
  }

  async function updateWholesaleStatus(id: string, status: WholesaleOrderStatus) {
    try {
      await $fetch(`${getBaseUrl()}/api/admin/resellers/orders/${id}/status`, {
        method: 'PUT',
        body: { status },
      })
    } catch (e) {
      console.error(`Failed to update wholesale status ${id}:`, e)
    }
  }

  return { orders, total, isLoading, summary, loadWholesaleOrders, getWholesaleOrderById, updateWholesaleStatus }
}
