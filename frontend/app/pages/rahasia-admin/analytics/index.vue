<template>
  <div class="space-y-8">
    <!-- Header -->
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4 border-b border-outline pb-4">
      <div>
        <h1 class="font-display font-bold text-2xl sm:text-3xl text-primary">Laporan &amp; Analisis Penjualan</h1>
        <p class="text-xs sm:text-sm text-on-surface-variant mt-1">Laporan omzet, jumlah order, dan statistik performa produk terlaris.</p>
      </div>

      <div class="flex flex-wrap items-center gap-3">
        <input type="date" value="2026-08-01" class="input-field text-xs w-36 font-mono bg-surface-container-low" />
        <span class="text-xs font-mono text-on-surface-variant">s/d</span>
        <input type="date" value="2026-08-15" class="input-field text-xs w-36 font-mono bg-surface-container-low" />
        <AppButton variant="outline" size="sm" @click="exportCSV">
          <template #icon-left>
            <Download class="w-3.5 h-3.5 mr-1" />
          </template>
          Export CSV
        </AppButton>
      </div>
    </div>

    <!-- Skeleton Loader during initial fetch -->
    <div v-if="isLoading" class="space-y-6">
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
          <span class="font-mono-price text-2xl sm:text-3xl text-primary font-bold block">{{ formatRupiah(analytics.totalPenjualan || 48500000) }}</span>
          <span class="text-xs text-success font-mono font-bold inline-block px-2 py-0.5 bg-success-subtle rounded border border-success/20">
            +{{ analytics.growthPct || 18.5 }}% dari periode lalu
          </span>
        </div>

        <div class="bg-surface-container-lowest border border-outline rounded-lg p-5 shadow-subtle space-y-2 card-hover-lift">
          <div class="flex items-center justify-between">
            <span class="text-xs font-bold uppercase tracking-wider text-on-surface-variant">Jumlah Order Selesai</span>
            <ShoppingBag class="w-4 h-4 text-primary" />
          </div>
          <span class="font-mono-price text-2xl sm:text-3xl text-on-surface font-bold block">{{ analytics.jumlahOrderSelesai || 240 }} Order</span>
          <span class="text-xs text-on-surface-variant font-mono">{{ analytics.retailOrdersCount || 190 }} Retail, {{ analytics.wholesaleOrdersCount || 50 }} Grosir</span>
        </div>

        <div class="bg-surface-container-lowest border border-outline rounded-lg p-5 shadow-subtle space-y-2 card-hover-lift">
          <div class="flex items-center justify-between">
            <span class="text-xs font-bold uppercase tracking-wider text-on-surface-variant">Rata-Rata Nilai Order (AOV)</span>
            <BarChart3 class="w-4 h-4 text-secondary" />
          </div>
          <span class="font-mono-price text-2xl sm:text-3xl text-secondary font-bold block">{{ formatRupiah(analytics.rataRataNilaiOrder || 202083) }}</span>
          <span class="text-xs text-on-surface-variant font-mono">Per transaksi pembeli</span>
        </div>
      </div>

      <!-- Sales-Over-Time Chart Visual -->
      <div class="bg-surface-container-lowest border border-outline rounded-lg p-6 shadow-subtle space-y-4">
        <div class="flex items-center justify-between">
          <h2 class="font-display font-bold text-lg sm:text-xl text-primary">Grafik Tren Penjualan Harian</h2>
          <span class="text-xs font-mono text-on-surface-variant">Agustus 2026</span>
        </div>

        <div class="h-64 flex items-end justify-between gap-2 pt-8 px-4 bg-surface-container-low/40 rounded-lg border border-outline-variant">
          <div
            v-for="(point, pIdx) in salesPoints"
            :key="pIdx"
            class="flex-1 flex flex-col items-center gap-2 h-full justify-end group cursor-pointer"
          >
            <div
              class="w-full bg-primary group-hover:bg-primary-container rounded-t transition-all duration-300 relative"
              :style="{ height: `${point.percent}%` }"
            >
              <span class="opacity-0 group-hover:opacity-100 absolute -top-7 left-1/2 -translate-x-1/2 bg-primary text-on-primary text-[10px] font-mono font-bold py-0.5 px-2 rounded shadow-ambient whitespace-nowrap z-10 transition-opacity">
                {{ formatRupiah(point.value) }}
              </span>
            </div>
            <span class="text-[10px] font-mono text-on-surface-variant uppercase group-hover:text-primary font-bold">{{ point.day }}</span>
          </div>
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

        <div class="overflow-x-auto">
          <table class="w-full text-left text-xs">
            <thead>
              <tr class="bg-surface-container-low text-on-surface-variant font-bold uppercase border-b border-outline">
                <th class="p-3.5 w-14 text-center">Rank</th>
                <th class="p-3.5">Nama Produk</th>
                <th class="p-3.5 text-center font-mono">Jumlah Terjual</th>
                <th class="p-3.5 text-right font-mono">Total Omzet</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-outline-variant/40">
              <tr v-for="(ranked, rIdx) in paginatedRankedProducts" :key="rIdx" class="hover:bg-surface-container-low/60 transition-colors">
                <td class="p-3.5 text-center font-mono font-bold text-secondary">#{{ (currentPage - 1) * itemsPerPage + rIdx + 1 }}</td>
                <td class="p-3.5 font-bold text-on-surface">{{ ranked.name }}</td>
                <td class="p-3.5 font-mono text-on-surface font-bold text-center">{{ ranked.sold }} pcs</td>
                <td class="p-3.5 text-right font-mono-price text-sm text-primary font-bold">{{ formatRupiah(ranked.revenue) }}</td>
              </tr>
            </tbody>
          </table>
        </div>

        <!-- Pagination -->
        <div v-if="totalPages > 1" class="pt-4 border-t border-outline flex justify-center">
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
import { useToast } from '~/composables/useToast'
import { formatRupiah } from '~/utils/pricing'
import AppSkeleton from '~/components/ui/AppSkeleton.vue'
import AppPagination from '~/components/ui/AppPagination.vue'
import type { AnalyticsOverview } from '~/types'
import { Download, TrendingUp, BarChart3, ShoppingBag } from 'lucide-vue-next'

definePageMeta({ layout: 'admin' })

const toast = useToast()
const isLoading = ref(true)
const currentPage = ref(1)
const itemsPerPage = 10

const analytics = ref<AnalyticsOverview>({
  totalPenjualan: 48500000,
  growthPct: 18.5,
  jumlahOrderSelesai: 240,
  retailOrdersCount: 190,
  wholesaleOrdersCount: 50,
  rataRataNilaiOrder: 202083,
  salesPoints: [
    { day: '01 Agt', value: 4200000, percent: 45 },
    { day: '03 Agt', value: 5800000, percent: 65 },
    { day: '05 Agt', value: 7200000, percent: 80 },
    { day: '07 Agt', value: 3900000, percent: 40 },
    { day: '09 Agt', value: 8500000, percent: 95 },
    { day: '11 Agt', value: 6400000, percent: 70 },
    { day: '13 Agt', value: 9100000, percent: 100 },
    { day: '15 Agt', value: 4850000, percent: 50 },
  ],
  rankedProducts: [
    { name: 'Sweater Rajut Oversized "Archipelago"', sold: 184, revenue: 89240000 },
    { name: 'Cardigan Rajut Cable Knit "Bandung"', sold: 142, revenue: 68870000 },
    { name: 'Celana Rajut Wide Leg "Java"', sold: 98, revenue: 37240000 },
    { name: 'Rok Rajut Pleated "Pasundan"', sold: 76, revenue: 26600000 },
    { name: 'Outer Rajut Kimono "Nusantara"', sold: 54, revenue: 20520000 },
    { name: 'Syal Rajut Wool "Parahyangan"', sold: 48, revenue: 9600000 },
    { name: 'Beanie Rajut Casual "Priangan"', sold: 42, revenue: 3780000 },
    { name: 'Sweater Turtleneck "Lembang"', sold: 38, revenue: 16720000 },
    { name: 'Cardigan Crop "Ciwidey"', sold: 35, revenue: 14000000 },
    { name: 'Rompi Rajut Vest "Cimahi"', sold: 29, revenue: 9860000 },
    { name: 'Sweather Oversized "Tangkuban"', sold: 22, revenue: 10560000 },
    { name: 'Muffler Rajut "Garut"', sold: 18, revenue: 4500000 },
  ],
})

onMounted(async () => {
  isLoading.value = true
  try {
    const data = await fetchAnalyticsOverview()
    if (data) {
      analytics.value = data
    }
  } finally {
    isLoading.value = false
  }
})

const salesPoints = computed(() => analytics.value.salesPoints || [])
const rankedProducts = computed(() => analytics.value.rankedProducts || [])

const totalPages = computed(() => Math.ceil(rankedProducts.value.length / itemsPerPage))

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

