<template>
  <div class="space-y-8">
    <!-- Greeting Top Header -->
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
      <div>
        <h1 class="font-display font-bold text-2xl sm:text-3xl text-primary">Selamat Datang, Admin.</h1>
        <p class="text-xs sm:text-sm text-on-surface-variant mt-1">
          Ikhtisar performa penjualan, status pesanan, dan stok barang hari ini.
        </p>
      </div>

      <div class="flex items-center gap-2">
        <span class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full text-[11px] font-mono font-bold bg-success-subtle text-success border border-success/30">
          <span class="w-2 h-2 rounded-full bg-success animate-pulse"></span>
          <span>Live Sync Aktif</span>
        </span>
      </div>
    </div>

    <!-- Skeleton Loaders during simulated fetch -->
    <div v-if="isLoading" class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-5">
      <AppSkeleton v-for="i in 4" :key="i" height="110px" className="w-full rounded-lg" />
    </div>

    <!-- 4 Clickable Stat Cards -->
    <div v-else class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-5">
      <!-- Card 1: Penjualan Hari Ini -->
      <NuxtLink
        to="/rahasia-admin/analytics"
        class="bg-surface-container-lowest border border-outline rounded-lg p-5 shadow-subtle hover:shadow-ambient hover:border-primary transition-all group card-hover-lift"
      >
        <div class="flex items-center justify-between">
          <span class="text-xs font-bold uppercase tracking-wider text-on-surface-variant group-hover:text-primary transition-colors">
            Penjualan Hari Ini
          </span>
          <TrendingUp class="w-4 h-4 text-success" />
        </div>
        <div class="flex items-baseline justify-between mt-2">
          <span class="font-mono-price text-2xl text-primary font-bold">Rp 4.850.000</span>
          <span class="text-xs font-bold text-success bg-success-subtle px-2 py-0.5 rounded font-mono border border-success/20">+12.4%</span>
        </div>
        <p class="text-[11px] text-on-surface-variant mt-1">vs kemarin (Rp 4.310.000)</p>
      </NuxtLink>

      <!-- Card 2: Order Baru -->
      <NuxtLink
        to="/rahasia-admin/orders?status=diterima"
        class="bg-surface-container-lowest border border-outline rounded-lg p-5 shadow-subtle hover:shadow-ambient hover:border-primary transition-all group card-hover-lift"
      >
        <div class="flex items-center justify-between">
          <span class="text-xs font-bold uppercase tracking-wider text-on-surface-variant group-hover:text-primary transition-colors">
            Order Baru
          </span>
          <ShoppingBag class="w-4 h-4 text-primary" />
        </div>
        <div class="flex items-baseline justify-between mt-2">
          <span class="font-mono-price text-2xl text-on-surface font-bold">18 Order</span>
          <span class="text-xs font-mono text-primary font-bold bg-primary-subtle px-2 py-0.5 rounded">Terverifikasi</span>
        </div>
        <p class="text-[11px] text-on-surface-variant mt-1">6 Web, 8 WA, 4 Marketplace</p>
      </NuxtLink>

      <!-- Card 3: Order Diproses -->
      <NuxtLink
        to="/rahasia-admin/orders?status=diproses"
        class="bg-surface-container-lowest border border-outline rounded-lg p-5 shadow-subtle hover:shadow-ambient hover:border-primary transition-all group card-hover-lift"
      >
        <div class="flex items-center justify-between">
          <span class="text-xs font-bold uppercase tracking-wider text-on-surface-variant group-hover:text-primary transition-colors">
            Order Diproses
          </span>
          <Truck class="w-4 h-4 text-secondary" />
        </div>
        <div class="flex items-baseline justify-between mt-2">
          <span class="font-mono-price text-2xl text-on-surface font-bold">12 Paket</span>
          <span class="text-xs font-mono text-on-surface-variant font-medium bg-surface-container px-2 py-0.5 rounded">Siap Kirim</span>
        </div>
        <p class="text-[11px] text-on-surface-variant mt-1">4 siap cetak resi</p>
      </NuxtLink>

      <!-- Card 4: Stok Menipis -->
      <NuxtLink
        to="/rahasia-admin/products?filter=low-stock"
        class="bg-error-subtle/40 border border-error/30 rounded-lg p-5 shadow-subtle hover:shadow-ambient hover:border-error transition-all group card-hover-lift"
      >
        <div class="flex items-center justify-between">
          <span class="text-xs font-bold uppercase tracking-wider text-error">Stok Menipis</span>
          <AlertTriangle class="w-4 h-4 text-error" />
        </div>
        <div class="flex items-baseline justify-between mt-2">
          <span class="font-mono-price text-2xl text-error font-bold">3 Produk</span>
          <span class="text-xs font-bold text-error bg-error-subtle px-2 py-0.5 rounded font-mono border border-error/20">Perlu Restock</span>
        </div>
        <p class="text-[11px] text-error/80 mt-1">&lt; 5 pcs di gudang</p>
      </NuxtLink>
    </div>

    <!-- Main Content Split (Left: Pesanan Terbaru Table, Right: Produk Terlaris Side List) -->
    <div class="grid grid-cols-1 lg:grid-cols-3 gap-8">
      <!-- Left Table: Pesanan Terbaru (Clickable Rows) -->
      <div class="lg:col-span-2 bg-surface-container-lowest border border-outline rounded-lg p-6 shadow-subtle space-y-4">
        <div class="flex items-center justify-between border-b border-outline-variant pb-3">
          <div class="flex items-center gap-2">
            <h2 class="font-display font-bold text-lg sm:text-xl text-primary">Pesanan Terbaru</h2>
          </div>
          <NuxtLink to="/rahasia-admin/orders" class="text-xs font-bold text-primary hover:underline flex items-center gap-1">
            <span>Lihat Semua Pesanan</span>
            <ArrowRight class="w-3.5 h-3.5" />
          </NuxtLink>
        </div>

        <div v-if="isLoading" class="space-y-3">
          <AppSkeleton v-for="i in 5" :key="i" height="48px" className="w-full rounded" />
        </div>

        <div v-else class="overflow-x-auto">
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
                @click="navigateTo(`/rahasia-admin/orders/${ord.id}`)"
              >
                <td class="p-3 font-mono font-bold text-primary">{{ ord.orderNumber }}</td>
                <td class="p-3">
                  <p class="font-semibold text-on-surface">{{ ord.customerName }}</p>
                  <span class="text-[10px] text-on-surface-variant font-mono">{{ (ord as any).customerCity || 'Bandung' }}</span>
                </td>
                <td class="p-3 text-right font-mono-price text-on-surface font-bold">{{ formatRupiah(ord.totalAmount) }}</td>
                <td class="p-3 text-center">
                  <StatusPill :status="ord.status" />
                </td>
                <td class="p-3 text-right" @click.stop>
                  <NuxtLink :to="`/rahasia-admin/orders/${ord.id}`" class="text-xs font-bold text-primary hover:underline">
                    Detail &rarr;
                  </NuxtLink>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>

      <!-- Right Side List: Produk Terlaris -->
      <div class="bg-surface-container-lowest border border-outline rounded-lg p-6 shadow-subtle space-y-4">
        <h2 class="font-display font-bold text-lg sm:text-xl text-primary border-b border-outline-variant pb-3">
          Produk Terlaris Bulan Ini
        </h2>

        <div v-if="isLoading" class="space-y-3">
          <AppSkeleton v-for="i in 4" :key="i" height="60px" className="w-full rounded" />
        </div>

        <div v-else class="space-y-3">
          <div
            v-for="(topProd, idx) in topProducts"
            :key="idx"
            class="flex items-center gap-3 p-2.5 hover:bg-surface-container-low rounded-md transition-colors cursor-pointer border border-transparent hover:border-outline-variant"
            @click="navigateTo('/rahasia-admin/products')"
          >
            <span class="font-mono text-xs font-bold w-5 text-center text-on-surface-variant">#{{ idx + 1 }}</span>
            <NuxtImg :src="topProd.image" class="w-12 h-14 object-cover rounded bg-surface-container-low flex-shrink-0" />
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-on-surface truncate">{{ topProd.name }}</p>
              <p class="text-[10px] text-on-surface-variant font-mono">Warna: {{ topProd.color }}</p>
              <p class="text-xs font-mono font-bold text-secondary mt-0.5">{{ topProd.soldQty }} pcs terjual</p>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { useAdminStats } from '~/composables/useAdminStats'
import { useAdminOrders } from '~/composables/useAdminOrders'
import { formatRupiah } from '~/utils/pricing'
import AppSkeleton from '~/components/ui/AppSkeleton.vue'
import StatusPill from '~/components/ui/StatusPill.vue'
import { TrendingUp, ShoppingBag, Truck, AlertTriangle, ArrowRight } from 'lucide-vue-next'

definePageMeta({
  layout: 'admin'
})

const router = useRouter()
const { stats, salesChartData, recentOrders, isLoading, loadStats } = useAdminStats()
const { orders, loadOrders } = useAdminOrders()
let refreshTimer: ReturnType<typeof setInterval> | null = null

const topProducts = [
  { name: 'Sweater Rajut Oversized "Archipelago"', color: 'Krem Gading', soldQty: 184, image: 'https://images.unsplash.com/photo-1620799140188-3b2a02fd9a77?w=120' },
  { name: 'Cardigan Rajut Cable Knit "Bandung"', color: 'Hijau Lumut', soldQty: 142, image: 'https://images.unsplash.com/photo-1578587018452-892bacefd3f2?w=120' },
  { name: 'Celana Rajut Wide Leg "Java"', color: 'Cokelat Kayu', soldQty: 98, image: 'https://images.unsplash.com/photo-1519689680058-324335c77eba?w=120' },
  { name: 'Rok Rajut Pleated "Pasundan"', color: 'Krem Gading', soldQty: 76, image: 'https://images.unsplash.com/photo-1583496661160-fb5886a773c2?w=120' },
]

async function refreshData() {
  await Promise.all([
    loadStats(),
    loadOrders({ limit: 5 }),
  ])
}

onMounted(async () => {
  await refreshData()

  // Auto-sync dashboard every 10 seconds
  refreshTimer = setInterval(() => {
    refreshData()
  }, 10000)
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
