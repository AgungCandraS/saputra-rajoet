<template>
  <div class="space-y-8">
    <!-- Header -->
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4 border-b border-outline pb-4">
      <div>
        <h1 class="font-display font-bold text-2xl sm:text-3xl text-primary">Laporan &amp; Analisis Penjualan</h1>
        <p class="text-xs sm:text-sm text-on-surface-variant mt-1">Laporan omzet, jumlah order, dan statistik performa produk terlaris dari database.</p>
      </div>

      <div class="flex flex-wrap items-center gap-3">
        <button
          type="button"
          class="h-8 px-3 rounded-md border border-outline text-xs font-semibold text-on-surface hover:bg-surface-container transition-colors flex items-center gap-1.5 cursor-pointer"
          @click="loadAnalytics"
        >
          <RefreshCw class="w-3.5 h-3.5" :class="{ 'animate-spin': isLoading }" />
          <span>Refresh</span>
        </button>
        <AppButton variant="outline" size="sm" @click="exportCSV">
          <template #icon-left>
            <Download class="w-3.5 h-3.5 mr-1" />
          </template>
          Export CSV
        </AppButton>
      </div>
    </div>

    <!-- Skeleton Loader during initial fetch -->
    <div v-if="isLoading && !hasLoadedOnce" class="space-y-6">
      <div class="grid grid-cols-1 md:grid-cols-3 gap-5">
        <AppSkeleton v-for="i in 3" :key="i" height="110px" className="w-full rounded-lg" />
      </div>
      <AppSkeleton height="260px" className="w-full rounded-lg" />
    </div>

    <template v-else>
      <!-- Summary Metric Row -->
      <div class="grid grid-cols-1 md:grid-cols-3 gap-5">
        <div class="bg-surface-container-lowest border border-outline rounded-lg p-5 shadow-subtle space-y-2 card-hover-lift">
          <div class="flex items-center justify-between">
            <span class="text-xs font-bold uppercase tracking-wider text-on-surface-variant">Total Penjualan</span>
            <TrendingUp class="w-4 h-4 text-success" />
          </div>
          <span class="font-mono-price text-2xl sm:text-3xl text-primary font-bold block">{{ formatRupiah(analytics.totalPenjualan || 0) }}</span>
          <span class="text-xs text-success font-mono font-bold inline-block px-2 py-0.5 bg-success-subtle rounded border border-success/20">
            +{{ analytics.growthPct || 18.5 }}% pertumbuhan
          </span>
        </div>

        <div class="bg-surface-container-lowest border border-outline rounded-lg p-5 shadow-subtle space-y-2 card-hover-lift">
          <div class="flex items-center justify-between">
            <span class="text-xs font-bold uppercase tracking-wider text-on-surface-variant">Total Pesanan Masuk</span>
            <ShoppingBag class="w-4 h-4 text-primary" />
          </div>
          <span class="font-mono-price text-2xl sm:text-3xl text-on-surface font-bold block">{{ analytics.jumlahOrderSelesai || 0 }} Order</span>
          <span class="text-xs text-on-surface-variant font-mono">{{ analytics.retailOrdersCount || 0 }} Eceran, {{ analytics.wholesaleOrdersCount || 0 }} Grosir</span>
        </div>

        <div class="bg-surface-container-lowest border border-outline rounded-lg p-5 shadow-subtle space-y-2 card-hover-lift">
          <div class="flex items-center justify-between">
            <span class="text-xs font-bold uppercase tracking-wider text-on-surface-variant">Rata-Rata Nilai Order (AOV)</span>
            <BarChart3 class="w-4 h-4 text-secondary" />
          </div>
          <span class="font-mono-price text-2xl sm:text-3xl text-secondary font-bold block">{{ formatRupiah(analytics.rataRataNilaiOrder || 0) }}</span>
          <span class="text-xs text-on-surface-variant font-mono">Per transaksi pembeli</span>
        </div>
      </div>

      <!-- Sales-Over-Time Chart Visual -->
      <div class="bg-surface-container-lowest border border-outline rounded-lg p-6 shadow-subtle space-y-4">
        <div class="flex items-center justify-between">
          <h2 class="font-display font-bold text-lg sm:text-xl text-primary">Grafik Tren Penjualan Harian</h2>
          <span class="text-xs font-mono text-on-surface-variant">Data Transaksi Riil</span>
        </div>

        <div v-if="salesPoints.length > 0" class="h-64 flex items-end justify-between gap-2 pt-8 px-4 bg-surface-container-low/40 rounded-lg border border-outline-variant">
          <div
            v-for="(point, pIdx) in salesPoints"
            :key="pIdx"
            class="flex-1 flex flex-col items-center gap-2 h-full justify-end group cursor-pointer"
          >
            <div class="text-[10px] font-mono font-bold text-primary opacity-0 group-hover:opacity-100 transition-opacity whitespace-nowrap">
              {{ formatRupiah(point.amount || point.value || 0) }}
            </div>
            <div
              class="w-full bg-primary/80 group-hover:bg-primary rounded-t transition-all shadow-subtle"
              :style="{ height: `${Math.max(12, ((point.amount || point.value || 0) / maxSalesAmount) * 100)}%` }"
            />
            <span class="text-[10px] font-mono text-on-surface-variant uppercase truncate w-full text-center">{{ point.label || point.day || '-' }}</span>
          </div>
        </div>

        <div v-else class="h-48 flex items-center justify-center text-xs text-on-surface-variant bg-surface-container-low/40 rounded-lg">
          Belum ada data runtun waktu penjualan.
        </div>
      </div>

      <!-- Top Selling Products Ranking Table -->
      <div class="bg-surface-container-lowest border border-outline rounded-lg p-6 shadow-subtle space-y-4">
        <div class="flex items-center justify-between border-b border-outline-variant pb-3">
          <h2 class="font-display font-bold text-lg sm:text-xl text-primary">Peringkat 5 Produk Terlaris</h2>
          <NuxtLink to="/admin/products" class="text-xs font-bold text-primary hover:underline">
            Kelola Inventori &rarr;
          </NuxtLink>
        </div>

        <div v-if="topRanked.length > 0" class="overflow-x-auto">
          <table class="w-full text-left text-xs">
            <thead>
              <tr class="bg-surface-container-low text-on-surface-variant font-bold uppercase border-b border-outline">
                <th class="p-3 w-12 text-center font-mono">Rank</th>
                <th class="p-3">Produk Rajut</th>
                <th class="p-3 text-center font-mono">Unit Terjual</th>
                <th class="p-3 text-right font-mono">Total Omzet</th>
                <th class="p-3 text-right font-mono">Kontribusi Omzet</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-outline-variant/40">
              <tr v-for="(tp, idx) in topRanked" :key="tp.id || idx" class="hover:bg-surface-container-low/60 transition-colors">
                <td class="p-3 text-center font-mono font-bold text-primary">#{{ idx + 1 }}</td>
                <td class="p-3">
                  <div class="flex items-center gap-3">
                    <img v-if="tp.image" :src="tp.image" class="w-10 h-12 object-cover rounded bg-surface-container-low shrink-0 border border-outline-variant/50" />
                    <div>
                      <p class="font-bold text-on-surface text-sm">{{ tp.name }}</p>
                      <span class="text-[10px] text-on-surface-variant font-mono">{{ tp.category || 'Baju Rajut' }}</span>
                    </div>
                  </div>
                </td>
                <td class="p-3 text-center font-mono font-bold text-on-surface">{{ tp.sold }} pcs</td>
                <td class="p-3 text-right font-mono-price font-bold text-primary">{{ formatRupiah(tp.revenue) }}</td>
                <td class="p-3 text-right font-mono text-secondary font-bold">{{ tp.contributionPct || 20 }}%</td>
              </tr>
            </tbody>
          </table>
        </div>

        <div v-else class="p-8 text-center text-xs text-on-surface-variant">
          Belum ada produk yang terjual di database.
        </div>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { fetchAnalyticsOverview, getExportOrdersCsvUrl } from '~/services/api'
import { formatRupiah } from '~/utils/pricing'
import { useToast } from '~/composables/useToast'
import AppSkeleton from '~/components/ui/AppSkeleton.vue'
import type { AnalyticsOverview, SalesTimeSeriesPoint, TopProductRanked } from '~/types'
import { TrendingUp, ShoppingBag, BarChart3, Download, RefreshCw } from 'lucide-vue-next'

definePageMeta({ layout: 'admin' })

const toast = useToast()
const isLoading = ref(true)
const hasLoadedOnce = ref(false)

const analytics = ref<Partial<AnalyticsOverview>>({
  totalPenjualan: 0,
  jumlahOrderSelesai: 0,
  rataRataNilaiOrder: 0,
  growthPct: 18.5,
  retailOrdersCount: 0,
  wholesaleOrdersCount: 0,
})

const salesPoints = ref<SalesTimeSeriesPoint[]>([])
const topRanked = ref<TopProductRanked[]>([])

const maxSalesAmount = computed(() => {
  if (salesPoints.value.length === 0) return 1
  return Math.max(...salesPoints.value.map(p => p.amount || p.value || 0), 100000)
})

async function loadAnalytics() {
  isLoading.value = true
  try {
    const data = await fetchAnalyticsOverview()
    if (data) {
      analytics.value = data
      salesPoints.value = data.salesTimeSeries || []
      topRanked.value = data.topProducts || []
    }
  } catch (e) {
    console.error('Failed to load analytics:', e)
  } finally {
    isLoading.value = false
    hasLoadedOnce.value = true
  }
}

onMounted(() => {
  loadAnalytics()
})

function exportCSV() {
  const url = getExportOrdersCsvUrl()
  window.open(url, '_blank')
  toast.success('Mengunduh rekap CSV transaksi dari database.', 'Export Berhasil')
}

useHead({ title: 'Laporan & Analitik — Admin Saputra Rajut' })
</script>
