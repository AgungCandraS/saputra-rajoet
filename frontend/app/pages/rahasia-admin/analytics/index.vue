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
            <div
              class="w-full bg-primary group-hover:bg-primary-container rounded-t transition-all duration-300 relative"
              :style="{ height: `${Math.max(12, point.percent)}%` }"
            >
              <span class="opacity-0 group-hover:opacity-100 absolute -top-7 left-1/2 -translate-x-1/2 bg-primary text-on-primary text-[10px] font-mono font-bold py-0.5 px-2 rounded shadow-ambient whitespace-nowrap z-10 transition-opacity">
                {{ formatRupiah(point.value) }}
              </span>
            </div>
            <span class="text-[10px] font-mono text-on-surface-variant uppercase group-hover:text-primary font-bold">{{ point.day }}</span>
          </div>
        </div>

        <div v-else class="h-32 flex items-center justify-center text-xs text-on-surface-variant bg-surface-container-low rounded-lg">
          Belum ada riwayat poin tren penjualan.
        </div>
      </div>

      <!-- Produk Terlaris Ranked Table with Pagination -->
      <div class="bg-surface-container-lowest border border-outline rounded-lg p-6 shadow-subtle space-y-4">
        <div class="flex items-center justify-between border-b border-outline pb-3">
          <h2 class="font-display font-bold text-lg sm:text-xl text-primary">
            Peringkat Produk Terlaris
          </h2>
          <span class="text-xs text-on-surface-variant font-mono">Total {{ rankedProducts.length }} Produk</span>
        </div>

        <div v-if="rankedProducts.length > 0" class="overflow-x-auto">
          <table class="w-full text-left text-xs">
            <thead>
              <tr class="bg-surface-container-low text-on-surface-variant font-bold uppercase border-b border-outline">
                <th class="p-3 w-12 text-center font-mono">#</th>
                <th class="p-3">Nama Produk</th>
                <th class="p-3 text-right font-mono">Kuantitas Terjual</th>
                <th class="p-3 text-right font-mono">Total Omzet</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-outline-variant/40">
              <tr v-for="(prod, rIdx) in paginatedRankedProducts" :key="rIdx" class="hover:bg-surface-container-low/60 transition-colors">
                <td class="p-3 text-center font-mono font-bold text-on-surface-variant">
                  #{{ (currentPage - 1) * itemsPerPage + rIdx + 1 }}
                </td>
                <td class="p-3 font-semibold text-on-surface">
                  <div class="flex items-center gap-3">
                    <NuxtImg
                      v-if="prod.image"
                      :src="prod.image"
                      class="w-9 h-11 object-cover rounded bg-surface-container flex-shrink-0"
                    />
                    <div v-else class="w-9 h-11 rounded bg-surface-container flex items-center justify-center flex-shrink-0 font-bold text-[10px] text-primary">
                      SR
                    </div>
                    <span>{{ prod.name }}</span>
                  </div>
                </td>
                <td class="p-3 text-right font-mono font-bold text-secondary text-sm">
                  {{ prod.sold }} pcs
                </td>
                <td class="p-3 text-right font-mono-price font-bold text-primary text-sm">
                  {{ formatRupiah(prod.revenue) }}
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <div v-else class="p-8 text-center text-xs text-on-surface-variant">
          Belum ada produk yang terjual.
        </div>

        <!-- Pagination -->
        <div v-if="totalPages > 1" class="p-4 border-t border-outline flex justify-center">
          <AppPagination
            :current-page="currentPage"
            :total-items="rankedProducts.length"
            :items-per-page="itemsPerPage"
            @change="page => currentPage = page"
          />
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
import AppButton from '~/components/ui/AppButton.vue'
import AppSkeleton from '~/components/ui/AppSkeleton.vue'
import AppPagination from '~/components/ui/AppPagination.vue'
import type { AnalyticsOverview } from '~/types'
import { TrendingUp, ShoppingBag, BarChart3, Download, RefreshCw } from 'lucide-vue-next'

definePageMeta({ layout: 'admin' })

const toast = useToast()
const isLoading = ref(true)
const hasLoadedOnce = ref(false)
const currentPage = ref(1)
const itemsPerPage = 6

const analytics = ref<AnalyticsOverview>({
  totalPenjualan: 0,
  growthPct: 18.5,
  jumlahOrderSelesai: 0,
  retailOrdersCount: 0,
  wholesaleOrdersCount: 0,
  rataRataNilaiOrder: 0,
  salesPoints: [],
  rankedProducts: [],
})

async function loadAnalytics() {
  isLoading.value = true
  try {
    const data = await fetchAnalyticsOverview()
    if (data) {
      analytics.value = data
    }
  } catch (e) {
    console.error('Failed to load analytics overview:', e)
  } finally {
    isLoading.value = false
    hasLoadedOnce.value = true
  }
}

onMounted(() => {
  loadAnalytics()
})

const salesPoints = computed(() => analytics.value.salesPoints || [])
const rankedProducts = computed(() => analytics.value.rankedProducts || [])

const totalPages = computed(() => Math.ceil(rankedProducts.value.length / itemsPerPage) || 1)

const paginatedRankedProducts = computed(() => {
  const start = (currentPage.value - 1) * itemsPerPage
  return rankedProducts.value.slice(start, start + itemsPerPage)
})

function exportCSV() {
  const url = getExportOrdersCsvUrl()
  window.open(url, '_blank')
  toast.success('Mengunduh rekap omzet & data pesanan real.', 'Export Selesai')
}

useHead({ title: 'Admin Laporan Analisis — Saputra Rajut' })
</script>
