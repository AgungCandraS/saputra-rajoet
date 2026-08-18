<template>
  <div class="space-y-8">
    <!-- Header Title & Action Buttons -->
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
      <div>
        <h1 class="font-display font-bold text-2xl sm:text-3xl text-primary">Manajemen Pesanan</h1>
        <p class="text-xs sm:text-sm text-on-surface-variant mt-1">Kelola transaksi online, konfirmasi pembayaran, dan pengiriman paket rajut.</p>
      </div>

      <div class="flex flex-wrap items-center gap-2 sm:gap-3">
        <span class="inline-flex items-center gap-1.5 px-3 py-1 rounded-full text-xs font-mono font-bold bg-success-subtle text-success border border-success/30 shadow-subtle">
          <span class="w-2 h-2 rounded-full bg-success animate-pulse"></span>
          <span>Database Live Sync</span>
        </span>
        <button
          type="button"
          class="h-8 px-3 rounded-md border border-outline text-xs font-semibold text-on-surface hover:bg-surface-container transition-colors flex items-center gap-1.5 cursor-pointer"
          @click="fetchOrderList"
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

    <!-- Status Filter Quick Chips -->
    <div class="flex items-center gap-2 overflow-x-auto pb-1">
      <button
        v-for="st in statusTabs"
        :key="st.value"
        type="button"
        :class="[
          'px-3.5 py-1.5 rounded-full text-xs font-semibold whitespace-nowrap transition-all border cursor-pointer',
          statusFilter === st.value
            ? 'bg-primary text-on-primary border-primary shadow-subtle font-bold'
            : 'bg-surface-container-low text-on-surface-variant border-outline hover:bg-surface-container'
        ]"
        @click="statusFilter = st.value"
      >
        {{ st.label }}
      </button>
    </div>

    <!-- Search / Filter Bar -->
    <div class="bg-surface-container-lowest border border-outline rounded-lg p-4 flex flex-wrap items-center justify-between gap-4 shadow-subtle">
      <div class="relative flex-1 max-w-md">
        <Search class="w-4 h-4 text-on-surface-variant/70 absolute left-3 top-3" />
        <input
          v-model="searchQuery"
          type="text"
          placeholder="Cari nomor pesanan, nama pelanggan, kota..."
          class="input-field text-xs pl-9 bg-surface-container-low"
        />
      </div>

      <div class="flex items-center gap-3">
        <select v-model="sourceFilter" class="input-field text-xs w-40 bg-surface-container-low cursor-pointer">
          <option value="">Semua Saluran</option>
          <option value="WEB">Website Toko</option>
          <option value="WA">WhatsApp CS</option>
          <option value="MKTP">Marketplace</option>
        </select>
        <span class="text-xs text-on-surface-variant font-mono">Total <strong>{{ total }}</strong> Pesanan</span>
      </div>
    </div>

    <!-- Orders Table & Skeleton Loader -->
    <div class="bg-surface-container-lowest border border-outline rounded-lg shadow-subtle overflow-hidden space-y-4">
      <div v-if="isLoading && !hasLoadedOnce" class="p-6 space-y-3">
        <AppSkeleton v-for="i in 6" :key="i" height="48px" className="w-full rounded" />
      </div>

      <div v-else-if="paginatedOrders.length > 0" class="overflow-x-auto">
        <table class="w-full text-left text-xs">
          <thead>
            <tr class="bg-surface-container-low text-on-surface-variant font-bold uppercase border-b border-outline">
              <th class="p-3.5">No. Pesanan</th>
              <th class="p-3.5">Pelanggan &amp; Kota</th>
              <th class="p-3.5">Tanggal</th>
              <th class="p-3.5 text-right font-mono">Total Tagihan</th>
              <th class="p-3.5 text-center">Metode Bayar</th>
              <th class="p-3.5 text-center">Status</th>
              <th class="p-3.5 text-right">Aksi</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-outline-variant/40">
            <tr
              v-for="ord in paginatedOrders"
              :key="ord.id"
              class="hover:bg-surface-container-low/60 transition-colors cursor-pointer"
              @click="navigateTo(`/rahasia-admin/orders/${ord.id}`)"
            >
              <td class="p-3.5">
                <span class="font-mono font-bold text-primary block">{{ ord.orderNumber }}</span>
                <span class="text-[10px] text-on-surface-variant uppercase font-mono">{{ ord.source || 'WEB' }}</span>
              </td>
              <td class="p-3.5">
                <p class="font-bold text-on-surface">{{ ord.customerName }}</p>
                <span class="text-[10px] text-on-surface-variant font-mono">{{ ord.customerCity || 'Bandung' }}</span>
              </td>
              <td class="p-3.5 font-mono text-on-surface-variant">
                {{ formatDate(ord.createdAt) }}
              </td>
              <td class="p-3.5 text-right">
                <span class="font-mono-price text-sm text-on-surface font-bold block">{{ formatRupiah(ord.totalAmount || ord.total || 0) }}</span>
                <span class="text-[10px] text-on-surface-variant font-mono">{{ ord.items?.length || 1 }} item</span>
              </td>
              <td class="p-3.5 text-center font-mono uppercase">
                <span class="px-2 py-0.5 bg-surface-container text-on-surface text-[10px] font-bold rounded border border-outline-variant">
                  {{ ord.paymentMethod || 'Midtrans' }}
                </span>
              </td>
              <td class="p-3.5 text-center">
                <StatusPill :status="ord.status" />
              </td>
              <td class="p-3.5 text-right" @click.stop>
                <NuxtLink :to="`/rahasia-admin/orders/${ord.id}`" class="text-xs font-bold text-primary hover:underline">
                  Kelola &rarr;
                </NuxtLink>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- Empty State -->
      <div v-else class="p-12 text-center text-on-surface-variant space-y-2">
        <p class="font-display font-bold text-lg text-on-surface">Tidak Ada Pesanan Ditemukan</p>
        <p class="text-xs">Coba sesuaikan kata kunci pencarian atau filter status pesanan.</p>
      </div>

      <!-- Pagination -->
      <div v-if="totalPages > 1" class="p-4 border-t border-outline flex justify-center">
        <AppPagination
          :current-page="currentPage"
          :total-items="total"
          :items-per-page="itemsPerPage"
          @change="page => currentPage = page"
        />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAdminOrders } from '~/composables/useAdminOrders'
import { useToast } from '~/composables/useToast'
import { formatRupiah } from '~/utils/pricing'
import AppSkeleton from '~/components/ui/AppSkeleton.vue'
import StatusPill from '~/components/ui/StatusPill.vue'
import AppPagination from '~/components/ui/AppPagination.vue'
import AppButton from '~/components/ui/AppButton.vue'
import { RefreshCw, Download, Search } from 'lucide-vue-next'

definePageMeta({ layout: 'admin' })

const route = useRoute()
const router = useRouter()
const toast = useToast()
const { orders, total, isLoading, loadOrders, getCsvUrl } = useAdminOrders()

const searchQuery = ref('')
const statusFilter = ref('')
const sourceFilter = ref('')
const currentPage = ref(1)
const itemsPerPage = 10
const hasLoadedOnce = ref(false)
let pollTimer: ReturnType<typeof setInterval> | null = null

const statusTabs = [
  { label: 'Semua Status', value: '' },
  { label: 'Baru', value: 'Baru' },
  { label: 'Dibayar', value: 'Dibayar' },
  { label: 'Diproses', value: 'Diproses' },
  { label: 'Dikirim', value: 'Dikirim' },
  { label: 'Selesai', value: 'Selesai' },
  { label: 'Dibatalkan', value: 'Dibatalkan' },
]

async function fetchOrderList() {
  await loadOrders({
    search: searchQuery.value,
    status: statusFilter.value,
    page: currentPage.value,
    limit: itemsPerPage,
  })
  hasLoadedOnce.value = true
}

onMounted(() => {
  if (route.query.status) {
    statusFilter.value = String(route.query.status)
  }
  fetchOrderList()

  // Live Auto-Refresh every 10 seconds
  pollTimer = setInterval(() => {
    fetchOrderList()
  }, 10000)
})

onUnmounted(() => {
  if (pollTimer) clearInterval(pollTimer)
})

watch([searchQuery, statusFilter, sourceFilter, currentPage], () => {
  fetchOrderList()
})

const paginatedOrders = computed(() => orders.value)
const totalPages = computed(() => Math.ceil(total.value / itemsPerPage) || 1)

function formatDate(dateStr?: string | Date) {
  if (!dateStr) return '-'
  try {
    const d = new Date(dateStr)
    return d.toLocaleDateString('id-ID', {
      day: 'numeric',
      month: 'short',
      year: 'numeric',
      hour: '2-digit',
      minute: '2-digit',
    })
  } catch {
    return String(dateStr)
  }
}

function exportCSV() {
  const url = getCsvUrl()
  window.open(url, '_blank')
  toast.success('Mengunduh rekap CSV pesanan dari database.', 'Export Berhasil')
}

function navigateTo(path: string) {
  router.push(path)
}

useHead({ title: 'Admin Pesanan — Saputra Rajut' })
</script>
