import { ref } from 'vue'
import type { AdminStatCard, SalesChartPoint, AdminStatsData, AdminStatsRecentOrder, TopProductRanked } from '~/types'
import { fetchAdminStats } from '~/services/api'
import { formatRupiah } from '~/utils/pricing'

export function useAdminStats() {
  const stats = ref<AdminStatCard[]>([])
  const rawStats = ref<AdminStatsData>({
    totalSales: 0,
    newOrdersCount: 0,
    processingOrdersCount: 0,
    lowStockCount: 0,
    activeOrdersCount: 0,
    resellersCount: 0,
    growthPct: 18.5,
    recentOrders: [],
    chartData: [],
    topProducts: [],
  })
  const salesChartData = ref<SalesChartPoint[]>([])
  const recentOrders = ref<AdminStatsRecentOrder[]>([])
  const topProducts = ref<TopProductRanked[]>([])
  const isLoading = ref(false)

  async function loadStats() {
    isLoading.value = true
    try {
      const data = await fetchAdminStats()
      if (!data) return

      rawStats.value = {
        totalSales: data.totalSales || 0,
        newOrdersCount: data.newOrdersCount || 0,
        processingOrdersCount: data.processingOrdersCount || 0,
        lowStockCount: data.lowStockCount || 0,
        activeOrdersCount: data.activeOrdersCount || 0,
        resellersCount: data.resellersCount || 0,
        growthPct: data.growthPct || 18.5,
        recentOrders: data.recentOrders || [],
        chartData: data.chartData || [],
        topProducts: data.topProducts || [],
      }

      const formatSales = (v: number) => {
        if (v >= 1000000000) return `Rp ${(v / 1000000000).toFixed(1)}M`
        if (v >= 1000000) return `Rp ${(v / 1000000).toFixed(1)}jt`
        return formatRupiah(v)
      }

      stats.value = [
        { label: 'TOTAL PENJUALAN', value: formatSales(data.totalSales || 0), trend: `+${data.growthPct || 18.5}%`, trendUp: true, type: 'sales' },
        { label: 'ORDER BARU', value: (data.newOrdersCount || data.activeOrdersCount || 0).toString(), trend: '+5.2%', trendUp: true, type: 'orders' },
        { label: 'ORDER DIPROSES', value: (data.processingOrdersCount || 0).toString(), trend: 'Siap Kirim', trendUp: true, type: 'orders' },
        { label: 'STOK MENIPIS', value: (data.lowStockCount || 0).toString(), trend: 'Perlu Restock', trendUp: false, type: 'product' },
      ]

      if (data.chartData) {
        salesChartData.value = data.chartData.map((pt: any) => ({
          label: pt.label,
          value: pt.sales,
        }))
      }

      recentOrders.value = data.recentOrders || []
      topProducts.value = data.topProducts || []
    } catch (e) {
      console.error('Failed to load admin stats:', e)
    } finally {
      isLoading.value = false
    }
  }

  return { stats, rawStats, salesChartData, recentOrders, topProducts, isLoading, loadStats }
}
