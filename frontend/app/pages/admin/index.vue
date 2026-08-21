<template>
  <div class="space-y-8 font-body">
    <!-- Greeting Top Header -->
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
      <div>
        <h1 class="font-display font-bold text-2xl sm:text-3xl text-primary">Selamat Datang di Panel Utama</h1>
        <p class="text-xs sm:text-sm text-on-surface-variant mt-1">
          Ikhtisar performa penjualan, status pesanan, dan inventori stok gudang Saputra Rajut.
        </p>
      </div>

      <div class="flex items-center gap-3">
        <span class="inline-flex items-center gap-1.5 px-3 py-1 rounded-full text-xs font-mono font-bold bg-success-subtle text-success border border-success/30 shadow-subtle">
          <span class="w-2 h-2 rounded-full bg-success animate-pulse"></span>
          <span>Database Live Sync</span>
        </span>
        <button
          type="button"
          class="h-8 px-3 rounded-md border border-outline text-xs font-semibold text-on-surface hover:bg-surface-container transition-colors flex items-center gap-1.5 cursor-pointer"
          @click="refreshData"
        >
          <RefreshCw class="w-3.5 h-3.5" :class="{ 'animate-spin': isLoading }" />
          <span>Refresh</span>
        </button>
      </div>
    </div>

    <!-- Skeleton Loaders during initial fetch -->
    <div v-if="isLoading && !hasLoadedOnce" class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-5">
      <AppSkeleton v-for="i in 4" :key="i" height="110px" className="w-full rounded-lg" />
    </div>

    <!-- 4 Clickable Stat Cards -->
    <div v-else class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-5">
      <!-- Card 1: Total Omzet Penjualan -->
      <NuxtLink
        to="/admin/analytics"
        class="bg-surface-container-lowest border border-outline rounded-lg p-5 shadow-subtle hover:shadow-ambient hover:border-primary transition-all group card-hover-lift"
      >
        <div class="flex items-center justify-between">
          <span class="text-xs font-bold uppercase tracking-wider text-on-surface-variant group-hover:text-primary transition-colors">
            Total Penjualan
          </span>
          <TrendingUp class="w-4 h-4 text-success" />
        </div>
        <div class="flex items-baseline justify-between mt-2">
          <span class="font-mono-price text-2xl text-primary font-bold">{{ formatRupiah(rawStats.totalSales) }}</span>
          <span class="text-xs font-bold text-success bg-success-subtle px-2 py-0.5 rounded font-mono border border-success/20">+{{ rawStats.growthPct }}%</span>
        </div>
        <p class="text-[11px] text-on-surface-variant mt-1">Omzet kumulatif pesanan terverifikasi</p>
      </NuxtLink>

      <!-- Card 2: Order Baru -->
      <NuxtLink
        to="/admin/orders?status=Baru"
        class="bg-surface-container-lowest border border-outline rounded-lg p-5 shadow-subtle hover:shadow-ambient hover:border-primary transition-all group card-hover-lift"
      >
        <div class="flex items-center justify-between">
          <span class="text-xs font-bold uppercase tracking-wider text-on-surface-variant group-hover:text-primary transition-colors">
            Order Baru
          </span>
          <ShoppingBag class="w-4 h-4 text-primary" />
        </div>
        <div class="flex items-baseline justify-between mt-2">
          <span class="font-mono-price text-2xl text-on-surface font-bold">{{ rawStats.newOrdersCount }} Order</span>
          <span class="text-xs font-mono text-primary font-bold bg-primary-subtle px-2 py-0.5 rounded">Perlu Verifikasi</span>
        </div>
        <p class="text-[11px] text-on-surface-variant mt-1">Menunggu diproses staf gudang</p>
      </NuxtLink>

      <!-- Card 3: Order Diproses -->
      <NuxtLink
        to="/admin/orders?status=Diproses"
        class="bg-surface-container-lowest border border-outline rounded-lg p-5 shadow-subtle hover:shadow-ambient hover:border-primary transition-all group card-hover-lift"
      >
        <div class="flex items-center justify-between">
          <span class="text-xs font-bold uppercase tracking-wider text-on-surface-variant group-hover:text-primary transition-colors">
            Order Diproses
          </span>
          <Truck class="w-4 h-4 text-secondary" />
        </div>
        <div class="flex items-baseline justify-between mt-2">
          <span class="font-mono-price text-2xl text-on-surface font-bold">{{ rawStats.processingOrdersCount }} Paket</span>
          <span class="text-xs font-mono text-secondary font-bold bg-secondary-subtle px-2 py-0.5 rounded">Siap Kirim</span>
        </div>
        <p class="text-[11px] text-on-surface-variant mt-1">Dalam proses packing &amp; cetak resi</p>
      </NuxtLink>

      <!-- Card 4: Stok Menipis -->
      <NuxtLink
        to="/admin/products"
        class="bg-error-subtle/30 border border-error/30 rounded-lg p-5 shadow-subtle hover:shadow-ambient hover:border-error transition-all group card-hover-lift"
      >
        <div class="flex items-center justify-between">
          <span class="text-xs font-bold uppercase tracking-wider text-error">Stok Menipis</span>
          <AlertTriangle class="w-4 h-4 text-error" />
        </div>
        <div class="flex items-baseline justify-between mt-2">
          <span class="font-mono-price text-2xl text-error font-bold">{{ rawStats.lowStockCount }} Produk</span>
          <span class="text-xs font-bold text-error bg-error-subtle px-2 py-0.5 rounded font-mono border border-error/20">Perlu Restock</span>
        </div>
        <p class="text-[11px] text-error/80 mt-1">&le; 5 pcs tersisa di gudang</p>
      </NuxtLink>
    </div>

    <!-- Revenue Trend Chart -->
    <div class="bg-surface-container-lowest border border-outline rounded-lg p-6 shadow-subtle space-y-4">
      <div class="flex items-center justify-between border-b border-outline-variant pb-3">
        <div>
          <h2 class="font-display font-bold text-lg sm:text-xl text-primary">Grafik Tren Omzet Toko</h2>
          <p class="text-xs text-on-surface-variant">Visualisasi penjualan harian dari transaksi riil</p>
        </div>
        <NuxtLink to="/admin/analytics" class="text-xs font-bold text-secondary hover:underline">
          Laporan Lengkap &rarr;
        </NuxtLink>
      </div>

      <ApexRevenueChart
        type="area"
        :height="260"
        :categories="chartCategories"
        :series-data="chartValues"
        series-name="Omzet"
        :currency="true"
      />
    </div>

    <!-- Main Content Split (Left: Pesanan Terbaru Table, Right: Produk Terlaris Side List) -->
    <div class="grid grid-cols-1 lg:grid-cols-3 gap-8">
      <!-- Left Table: Pesanan Terbaru (Clickable Rows) -->
      <div class="lg:col-span-2 bg-surface-container-lowest border border-outline rounded-lg p-6 shadow-subtle space-y-4">
        <div class="flex items-center justify-between border-b border-outline-variant pb-3">
          <div class="flex items-center gap-2">
            <h2 class="font-display font-bold text-lg sm:text-xl text-primary">Pesanan Terbaru</h2>
            <span class="text-xs text-on-surface-variant font-mono">({{ recentOrders.length }} transaksi)</span>
          </div>
          <NuxtLink to="/admin/orders" class="text-xs font-bold text-primary hover:underline flex items-center gap-1">
            <span>Lihat Semua Pesanan</span>
            <ArrowRight class="w-3.5 h-3.5" />
          </NuxtLink>
        </div>

        <div v-if="isLoading && !hasLoadedOnce" class="space-y-3">
          <AppSkeleton v-for="i in 5" :key="i" height="48px" className="w-full rounded" />
        </div>

        <div v-else-if="recentOrders.length > 0" class="overflow-x-auto">
          <table class="w-full text-left text-xs font-body">
            <thead>
              <tr class="bg-surface-container-low text-on-surface-variant uppercase font-bold border-b border-outline-variant">
                <th class="p-3">ID Pesanan</th>
                <th class="p-3">Pelanggan</th>
                <th class="p-3 text-right">Total</th>
                <th class="p-3 text-center">Status</th>
                <th class="p-3 text-right">Aksi</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-outline-variant/40">
              <tr
                v-for="ord in recentOrders"
                :key="ord.id"
                class="hover:bg-surface-container-low/70 transition-colors cursor-pointer"
                @click="navigateTo(`/admin/orders/${ord.id}`)"
              >
                <td class="p-3 font-mono font-bold text-primary">{{ ord.orderNumber }}</td>
                <td class="p-3">
                  <p class="font-semibold text-on-surface">{{ ord.customerName }}</p>
                  <span class="text-[10px] text-on-surface-variant font-mono">{{ ord.customerCity || 'Bandung' }}</span>
                </td>
                <td class="p-3 text-right font-mono-price text-on-surface font-bold">{{ formatRupiah(ord.total) }}</td>
                <td class="p-3 text-center">
                  <StatusPill :status="ord.status" />
                </td>
                <td class="p-3 text-right" @click.stop>
                  <NuxtLink :to="`/admin/orders/${ord.id}`" class="text-xs font-bold text-primary hover:underline">
                    Detail &rarr;
                  </NuxtLink>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <div v-else class="p-8 text-center text-xs text-on-surface-variant">
          Belum ada transaksi pesanan masuk di database.
        </div>
      </div>

      <!-- Right Side List: Produk Terlaris -->
      <div class="bg-surface-container-lowest border border-outline rounded-lg p-6 shadow-subtle space-y-4">
        <div class="flex items-center justify-between border-b border-outline-variant pb-3">
          <h2 class="font-display font-bold text-lg sm:text-xl text-primary">
            Peringkat Produk Terlaris
          </h2>
          <NuxtLink to="/admin/analytics" class="text-xs font-bold text-secondary hover:underline">
            Analisis &rarr;
          </NuxtLink>
        </div>

        <div v-if="isLoading && !hasLoadedOnce" class="space-y-3">
          <AppSkeleton v-for="i in 4" :key="i" height="60px" className="w-full rounded" />
        </div>

        <div v-else-if="topProducts.length > 0" class="space-y-3">
          <div
            v-for="(topProd, idx) in topProducts"
            :key="idx"
            class="flex items-center gap-3 p-2.5 hover:bg-surface-container-low rounded-md transition-colors cursor-pointer border border-transparent hover:border-outline-variant"
            @click="navigateTo('/admin/products')"
          >
            <span class="font-mono text-xs font-bold w-5 text-center text-secondary">#{{ idx + 1 }}</span>
            <NuxtImg
              v-if="topProd.image"
              :src="topProd.image"
              class="w-12 h-14 object-cover rounded bg-surface-container-low flex-shrink-0"
            />
            <div v-else class="w-12 h-14 rounded bg-surface-container flex items-center justify-center flex-shrink-0 text-primary font-bold text-xs">
              SR
            </div>
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-on-surface truncate">{{ topProd.name }}</p>
              <p class="text-xs font-mono font-bold text-secondary mt-0.5">{{ topProd.sold }} pcs terjual</p>
              <span class="text-[10px] text-on-surface-variant font-mono-price">{{ formatRupiah(topProd.revenue) }}</span>
            </div>
          </div>
        </div>

        <div v-else class="p-8 text-center text-xs text-on-surface-variant">
          Belum ada data penjualan produk.
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { useAdminStats } from '~/composables/useAdminStats'
import { formatRupiah } from '~/utils/pricing'
import AppSkeleton from '~/components/ui/AppSkeleton.vue'
import ApexRevenueChart from '~/components/ui/ApexRevenueChart.vue'
import StatusPill from '~/components/ui/StatusPill.vue'
import { TrendingUp, ShoppingBag, Truck, AlertTriangle, ArrowRight, RefreshCw } from 'lucide-vue-next'

definePageMeta({
  layout: 'admin'
})

const router = useRouter()
const { rawStats, recentOrders, topProducts, isLoading, loadStats } = useAdminStats()
const hasLoadedOnce = ref(false)
let refreshTimer: ReturnType<typeof setInterval> | null = null

const chartCategories = computed(() => {
  if (rawStats.value.chartData && rawStats.value.chartData.length > 0) {
    return rawStats.value.chartData.map((p: { label: string; sales: number }) => p.label || '')
  }
  return ['Sen', 'Sel', 'Rab', 'Kam', 'Jum', 'Sab', 'Min']
})

const chartValues = computed(() => {
  if (rawStats.value.chartData && rawStats.value.chartData.length > 0) {
    return rawStats.value.chartData.map((p: { label: string; sales: number }) => p.sales || 0)
  }
  return [0, 0, 0, 0, 0, 0, 0]
})

async function refreshData() {
  await loadStats()
  hasLoadedOnce.value = true
}

onMounted(async () => {
  await refreshData()

  // Auto-sync dashboard every 15 seconds
  refreshTimer = setInterval(() => {
    refreshData()
  }, 15000)
})

onUnmounted(() => {
  if (refreshTimer) clearInterval(refreshTimer)
})

function navigateTo(path: string) {
  router.push(path)
}

useHead({
  title: 'Admin Dashboard — Saputra Rajut'
})
</script>
