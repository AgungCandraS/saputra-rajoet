<template>
  <div class="space-y-8">
    <!-- Header Title & Action Buttons -->
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
      <div>
        <h1 class="font-display font-bold text-2xl sm:text-3xl text-primary">Manajemen Pesanan</h1>
        <p class="text-xs sm:text-sm text-on-surface-variant mt-1">Kelola transaksi online, order WhatsApp, dan pesanan grosir.</p>
      </div>

      <div class="flex flex-wrap items-center gap-2 sm:gap-3">
        <span class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full text-[11px] font-mono font-bold bg-success-subtle text-success border border-success/30">
          <span class="w-2 h-2 rounded-full bg-success animate-pulse"></span>
          <span>Live Sync</span>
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

    <!-- Main Grid (Left: Filter & Orders Table, Right: B2B Permintaan Custom Panel) -->
    <div class="grid grid-cols-1 lg:grid-cols-3 gap-8">
      <!-- Left Column: Search/Filter Bar & Table -->
      <div class="lg:col-span-2 space-y-6">
        <!-- Filter Bar -->
        <div class="bg-surface-container-lowest border border-outline rounded-lg p-4 flex flex-wrap items-center gap-3 shadow-subtle">
          <div class="relative flex-1 min-w-[200px]">
            <Search class="w-4 h-4 text-on-surface-variant/70 absolute left-3 top-3" />
            <input
              v-model="searchQuery"
              type="text"
              placeholder="Cari ID pesanan, nama pelanggan..."
              class="input-field text-xs pl-9 bg-surface-container-low"
            />
          </div>

          <select v-model="statusFilter" class="input-field text-xs w-36 bg-surface-container-low cursor-pointer">
            <option value="">Semua Status</option>
            <option value="diterima">Baru / Diterima</option>
            <option value="diproses">Diproses</option>
            <option value="dikirim">Dikirim</option>
            <option value="selesai">Selesai</option>
          </select>

          <select v-model="sourceFilter" class="input-field text-xs w-36 bg-surface-container-low cursor-pointer">
            <option value="">Semua Sumber</option>
            <option value="WEB">Website</option>
            <option value="WA">WhatsApp</option>
            <option value="MKTP">Marketplace</option>
          </select>
        </div>

        <!-- Orders Table & Skeleton Loader -->
        <div class="bg-surface-container-lowest border border-outline rounded-lg shadow-subtle overflow-hidden space-y-4">
          <div v-if="isLoading" class="p-6 space-y-3">
            <AppSkeleton v-for="i in 6" :key="i" height="48px" className="w-full rounded" />
          </div>

          <div v-else-if="paginatedOrders.length > 0" class="overflow-x-auto">
            <table class="w-full text-left text-xs">
              <thead>
                <tr class="bg-surface-container-low text-on-surface-variant font-bold uppercase border-b border-outline">
                  <th class="p-3.5">Order ID</th>
                  <th class="p-3.5">Pelanggan & Kota</th>
                  <th class="p-3.5">Tanggal</th>
                  <th class="p-3.5 text-right">Total Belanja</th>
                  <th class="p-3.5 text-center">Sumber</th>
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
                  <td class="p-3.5 font-mono font-bold text-primary">{{ ord.orderNumber }}</td>
                  <td class="p-3.5">
                    <p class="font-bold text-on-surface">{{ ord.customerName }}</p>
                    <span class="text-[10px] text-on-surface-variant font-mono">{{ ord.customerCity || 'Bandung' }}</span>
                  </td>
                  <td class="p-3.5 font-mono text-on-surface-variant">{{ ord.createdAt }}</td>
                  <td class="p-3.5 text-right">
                    <span class="font-mono-price text-sm text-on-surface font-bold block">{{ formatRupiah(ord.totalAmount || ord.total || 0) }}</span>
                    <span class="text-[10px] text-on-surface-variant font-mono">{{ ord.items?.length || 0 }} item</span>
                  </td>
                  <td class="p-3.5 text-center">
                    <span
                      :class="[
                        'px-2 py-0.5 text-[10px] font-mono font-bold rounded border',
                        ord.source === 'WA' ? 'bg-success-subtle text-success border-success/30' : (ord.source === 'MKTP' ? 'bg-secondary-subtle text-secondary border-secondary/30' : 'bg-primary-subtle text-primary border-primary/30')
                      ]"
                    >
                      {{ ord.source || 'WEB' }}
                    </span>
                  </td>
                  <td class="p-3.5 text-center">
                    <StatusPill :status="ord.status" />
                  </td>
                  <td class="p-3.5 text-right" @click.stop>
                    <NuxtLink :to="`/rahasia-admin/orders/${ord.id}`" class="text-xs font-bold text-primary hover:underline">
                      Detail &rarr;
                    </NuxtLink>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>

          <!-- Empty State -->
          <div v-else class="p-12 text-center text-on-surface-variant space-y-2">
            <p class="font-display font-bold text-lg text-on-surface">Tidak Ada Pesanan Ditemukan</p>
            <p class="text-xs">Coba sesuaikan kata kunci pencarian atau filter status Anda.</p>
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

      <!-- Right Column: "Permintaan Custom" B2B Panel -->
      <div class="bg-surface-container-lowest border border-outline rounded-lg p-6 shadow-subtle space-y-6">
        <div>
          <div class="flex items-center justify-between">
            <h2 class="font-display font-bold text-lg sm:text-xl text-primary">Permintaan Custom B2B</h2>
            <span class="px-2 py-0.5 bg-secondary-subtle text-secondary text-[10px] font-mono font-bold rounded-full border border-secondary/20">
              QUOTES
            </span>
          </div>
          <p class="text-xs text-on-surface-variant mt-1">Pengajuan penawaran harga grosir reseller & pesanan seragam.</p>
        </div>

        <div class="space-y-4">
          <div
            v-for="quote in customQuotes"
            :key="quote.id"
            class="p-4 bg-surface-container-low border border-outline-variant rounded-md space-y-3"
          >
            <div class="flex items-center justify-between">
              <span class="font-bold text-xs text-on-surface flex items-center gap-1.5">
                <Building2 class="w-3.5 h-3.5 text-primary" />
                <span>{{ quote.company }}</span>
              </span>
              <span class="text-[10px] font-mono text-on-surface-variant">{{ quote.date }}</span>
            </div>

            <p class="text-xs text-on-surface-variant italic bg-surface-container-lowest p-2.5 rounded border border-outline-variant/60">
              "{{ quote.message }}"
            </p>

            <div class="flex items-center justify-between text-xs font-mono">
              <span class="text-on-surface-variant">Target: {{ quote.targetPcs }} pcs</span>
              <span class="font-bold text-primary font-mono-price">{{ formatRupiah(quote.estimatedValue) }}</span>
            </div>

            <div class="pt-1 flex gap-2">
              <button
                type="button"
                class="py-1.5 px-3 bg-primary text-on-primary text-xs font-bold rounded flex-1 hover:bg-primary-container transition-colors cursor-pointer"
                @click="toast.success(`Penawaran untuk ${quote.company} berhasil dikirim via WA.`, 'Penawaran Dibuat')"
              >
                Buat Penawaran
              </button>
              <button
                type="button"
                class="py-1.5 px-3 border border-outline text-xs font-bold rounded hover:bg-surface-container transition-colors cursor-pointer"
                @click="toast.info(`Detail spesifikasi ${quote.company} ditinjau.`, 'Tinjau Quote')"
              >
                Tinjau
              </button>
            </div>
          </div>
        </div>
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
import { RefreshCw, Download, Plus, Search, Building2 } from 'lucide-vue-next'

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
let pollTimer: ReturnType<typeof setInterval> | null = null

async function fetchOrderList() {
  await loadOrders({
    search: searchQuery.value,
    status: statusFilter.value,
    page: currentPage.value,
    limit: itemsPerPage,
  })
}

onMounted(() => {
  if (route.query.status) {
    statusFilter.value = String(route.query.status)
  }
  fetchOrderList()

  // Live Auto-Refresh every 8 seconds
  pollTimer = setInterval(() => {
    fetchOrderList()
  }, 8000)
})

onUnmounted(() => {
  if (pollTimer) clearInterval(pollTimer)
})

watch([searchQuery, statusFilter, sourceFilter, currentPage], () => {
  fetchOrderList()
})

const paginatedOrders = computed(() => orders.value)
const totalPages = computed(() => Math.ceil(total.value / itemsPerPage))

const customQuotes = [
  { id: 'q-1', company: 'CV Busana Hijab Jogja', date: 'Hari ini', targetPcs: 120, estimatedValue: 8400000, message: 'Halo admin, butuh penawaran 10 lusin sweater rajut krem gading khusus branding label sendiri.' },
  { id: 'q-2', company: 'Toko Rajut Nusantara Surabaya', date: 'Kemarin', targetPcs: 60, estimatedValue: 4320000, message: 'Mohon info harga diskon reseller untuk mix 5 lusin cardigan & rok rajut.' },
]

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

