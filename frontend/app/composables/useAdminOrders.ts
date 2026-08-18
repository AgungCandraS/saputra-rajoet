import type { AdminOrder, OrderStatus } from '~/types'
import { fetchAdminOrders, fetchAdminOrderById, updateAdminOrderStatus, markOrderPaid, attachOrderResi, getExportOrdersCsvUrl } from '~/services/api'

interface OrderFilters {
  search?: string
  status?: string
  page?: number
  limit?: number
}

export function useAdminOrders() {
  const orders = ref<AdminOrder[]>([])
  const total = ref(0)
  const isLoading = ref(false)

  const summary = computed(() => {
    const pendingProcessing = orders.value.filter(o => o.status === 'Baru' || o.status === 'Dibayar' || o.status === 'Diproses' || o.status === 'diterima' || o.status === 'diproses').length
    const revenue = orders.value.reduce((acc, o) => acc + (o.totalAmount || o.total || 0), 0)
    const formattedRev = new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 }).format(revenue)
    return {
      pendingProcessing,
      ordersToday: orders.value.length,
      revenueThisWeek: formattedRev,
    }
  })

  async function loadOrders(filters: OrderFilters = {}) {
    isLoading.value = true
    try {
      const res = await fetchAdminOrders(
        filters.status || '',
        filters.search || '',
        filters.page || 1,
        filters.limit || 10
      )
      orders.value = res.data || []
      total.value = res.meta?.total ?? res.data.length
    } catch (e) {
      console.error('Failed to load admin orders:', e)
    } finally {
      isLoading.value = false
    }
  }

  async function getOrderById(id: string): Promise<AdminOrder | undefined> {
    try {
      const o = await fetchAdminOrderById(id)
      return o || undefined
    } catch (e) {
      console.error(`Failed to get order ${id}:`, e)
      return undefined
    }
  }

  async function updateStatus(id: string, status: OrderStatus | string) {
    const success = await updateAdminOrderStatus(id, status)
    if (success) {
      const o = orders.value.find(item => item.id === id)
      if (o) o.status = status as any
    }
    return success
  }

  async function markAsPaid(id: string) {
    const updated = await markOrderPaid(id)
    if (updated) {
      const idx = orders.value.findIndex(item => item.id === id)
      if (idx !== -1) {
        orders.value[idx] = updated
      }
    }
    return updated
  }

  async function attachResi(id: string, courier: string, resiNumber: string) {
    const updated = await attachOrderResi(id, courier, resiNumber)
    if (updated) {
      const idx = orders.value.findIndex(item => item.id === id)
      if (idx !== -1) {
        orders.value[idx] = updated
      }
    }
    return updated
  }

  function getCsvUrl(): string {
    return getExportOrdersCsvUrl()
  }

  return {
    orders,
    total,
    isLoading,
    summary,
    loadOrders,
    getOrderById,
    updateStatus,
    markAsPaid,
    attachResi,
    getCsvUrl,
  }
}
