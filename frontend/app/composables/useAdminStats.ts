import type { AdminStatCard, SalesChartPoint } from '~/types'
import { fetchAdminStats } from '~/services/api'
import { formatRupiah } from '~/utils/pricing'

export function useAdminStats() {
  const stats = ref<AdminStatCard[]>([])
  const salesChartData = ref<SalesChartPoint[]>([])
  const recentOrders = ref<any[]>([])
  const isLoading = ref(false)

  async function loadStats() {
    isLoading.value = true
    try {
      const data = await fetchAdminStats()
      if (!data) return

      const formatSales = (v: number) => {
        if (v >= 1000000000) return `Rp ${(v / 1000000000).toFixed(1)}M`
        if (v >= 1000000) return `Rp ${(v / 1000000).toFixed(1)}jt`
        return formatRupiah(v)
      }

      stats.value = [
        { label: 'TOTAL PENJUALAN', value: formatSales(data.totalSales || 0), trend: `+${data.growthPct || 18.5}%`, trendUp: true, type: 'sales' },
        { label: 'PESANAN AKTIF', value: (data.activeOrdersCount || 0).toString(), trend: '+5.2%', trendUp: true, type: 'orders' },
        { label: 'RESELLER AKTIF', value: (data.resellersCount || 0).toString(), trend: '0%', trendUp: true, type: 'resellers' },
        { label: 'PRODUK TERLARIS', value: 'Koleksi Rajut', trend: 'Produk unggulan aktif', trendUp: true, type: 'product' },
      ]

      if (data.chartData) {
        salesChartData.value = data.chartData.map((pt: any) => ({
          label: pt.label,
          value: pt.sales,
        }))
      }

      recentOrders.value = data.recentOrders || []
    } catch (e) {
      console.error('Failed to load admin stats:', e)
    } finally {
      isLoading.value = false
    }
  }

  return { stats, salesChartData, recentOrders, isLoading, loadStats }
}
