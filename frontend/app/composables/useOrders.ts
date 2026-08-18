import { trackOrder, createOrder as apiCreateOrder } from '~/services/api'
import type { Order } from '~/types'

export function useOrders() {
  const order = ref<Order | null>(null)
  const isLoading = ref(false)
  const error = ref<string | null>(null)
  const searched = ref(false)

  const orderStatuses = [
    { key: 'diterima', label: 'Diterima' },
    { key: 'diproses', label: 'Diproses' },
    { key: 'dikirim', label: 'Dikirim' },
    { key: 'selesai', label: 'Selesai' },
  ] as const

  function getStatusIndex(status: string): number {
    return orderStatuses.findIndex(s => s.key === status)
  }

  async function search(orderNumber: string, emailOrWa: string) {
    if (!orderNumber || !emailOrWa) return
    isLoading.value = true
    error.value = null
    searched.value = true
    try {
      order.value = await trackOrder({ orderNumber, emailOrWa })
      if (!order.value) {
        error.value = 'Pesanan tidak ditemukan. Pastikan nomor pesanan dan email/WhatsApp yang Anda masukkan sudah benar.'
      }
    } catch (e) {
      error.value = 'Terjadi kesalahan. Silakan coba lagi.'
    } finally {
      isLoading.value = false
    }
  }

  function reset() {
    order.value = null
    error.value = null
    searched.value = false
  }

  async function createOrder(newOrder: Order): Promise<Order | null> {
    try {
      return await apiCreateOrder(newOrder)
    } catch (e) {
      console.error('Gagal mengirim pesanan ke API:', e)
      throw e
    }
  }

  return {
    order,
    isLoading,
    error,
    searched,
    orderStatuses,
    getStatusIndex,
    search,
    reset,
    createOrder,
  }
}
