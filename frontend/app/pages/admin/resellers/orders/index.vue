<template>
  <div class="space-y-6">
    <!-- Header -->
    <div class="flex flex-col sm:flex-row sm:items-start justify-between gap-4 border-b border-outline pb-4">
      <div>
        <div class="flex items-center gap-2 mb-1">
          <NuxtLink to="/admin/resellers" class="font-body text-xs font-semibold text-primary hover:underline">&larr; Reseller Hub</NuxtLink>
        </div>
        <h1 class="font-display font-bold text-2xl sm:text-3xl text-primary">Pesanan Grosir Reseller</h1>
        <p class="font-body text-xs sm:text-sm text-on-surface-variant mt-1">Kelola pesanan produksi lusinan dari mitra reseller terdaftar.</p>
      </div>
    </div>

    <!-- Status filter chips -->
    <div class="flex gap-2 overflow-x-auto pb-1">
      <button
        v-for="st in statusTabs"
        :key="st.value"
        type="button"
        :class="[
          'px-3.5 py-1.5 rounded-full font-body text-xs font-semibold whitespace-nowrap transition-all border cursor-pointer',
          statusFilter === st.value
            ? 'bg-primary text-on-primary border-primary shadow-subtle font-bold'
            : 'bg-surface-container-low text-on-surface-variant border-outline hover:bg-surface-container'
        ]"
        @click="statusFilter = st.value"
      >
        {{ st.label }}
      </button>
    </div>

    <!-- Table -->
    <div class="bg-surface-container-lowest border border-outline rounded-lg shadow-subtle overflow-hidden space-y-4">
      <div v-if="isLoading" class="p-8 text-center">
        <div class="w-8 h-8 border-2 border-outline-variant border-t-primary rounded-full animate-spin mx-auto" />
      </div>

      <div v-else-if="orders.length === 0" class="p-12 text-center text-on-surface-variant space-y-2">
        <Package class="w-10 h-10 mx-auto text-on-surface-variant/40 mb-2" />
        <p class="font-display font-bold text-base text-on-surface">Tidak Ada Pesanan Grosir</p>
        <p class="font-body text-xs">Belum ada transaksi grosir dengan filter yang dipilih.</p>
      </div>

      <div v-else class="overflow-x-auto">
        <table class="w-full text-left font-body text-xs">
          <thead>
            <tr class="bg-surface-container-low text-on-surface-variant font-bold uppercase border-b border-outline">
              <th class="p-3.5">NO. PESANAN</th>
              <th class="p-3.5">RESELLER</th>
              <th class="p-3.5 text-center">QTY LUSIN</th>
              <th class="p-3.5 text-right">TOTAL NILAI</th>
              <th class="p-3.5 text-center">STATUS</th>
              <th class="p-3.5 text-right">AKSI</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-outline-variant/40">
            <tr
              v-for="ord in orders"
              :key="ord.id"
              class="hover:bg-surface-container-low/60 transition-colors"
            >
              <td class="p-3.5 font-mono font-bold text-primary">#{{ ord.orderNumber }}</td>
              <td class="p-3.5">
                <p class="font-semibold text-on-surface">{{ ord.resellerName }}</p>
                <span class="text-[10px] font-mono text-on-surface-variant bg-surface-container px-1.5 py-0.5 rounded border border-outline-variant">
                  {{ ord.resellerTier }}
                </span>
              </td>
              <td class="p-3.5 text-center font-mono font-bold text-on-surface">
                {{ ord.totalQuantityDozen || ord.items?.reduce((acc, it) => acc + (it.qtyDozen || it.quantityDozen || 0), 0) || 0 }} Lusin
              </td>
              <td class="p-3.5 text-right font-mono font-bold text-primary">
                {{ formatRupiah(ord.totalAmount) }}
              </td>
              <td class="p-3.5 text-center">
                <span class="px-2.5 py-0.5 rounded-full text-[11px] font-bold border" :class="wholesaleStatusPill(ord.status)">
                  {{ wholesaleStatusLabel(ord.status) }}
                </span>
              </td>
              <td class="p-3.5 text-right">
                <NuxtLink :to="`/admin/resellers/orders/${ord.id}`" class="text-xs font-bold text-primary hover:underline">
                  Kelola &rarr;
                </NuxtLink>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, watch, onMounted } from 'vue'
import { useAdminWholesaleOrders } from '~/composables/useAdminWholesaleOrders'
import { formatRupiah } from '~/utils/pricing'
import { Package } from 'lucide-vue-next'

definePageMeta({ layout: 'admin' })

const { orders, isLoading, loadOrders } = useAdminWholesaleOrders()
const statusFilter = ref('')

const statusTabs = [
  { label: 'Semua Status', value: '' },
  { label: 'Menunggu DP', value: 'menunggu-dp' },
  { label: 'Diproduksi', value: 'diproduksi' },
  { label: 'Siap Kirim', value: 'siap-kirim' },
  { label: 'Selesai', value: 'selesai' },
]

function wholesaleStatusLabel(st: string) {
  switch (st) {
    case 'menunggu-dp': return 'Menunggu DP'
    case 'diproduksi': return 'Diproduksi'
    case 'siap-kirim': return 'Siap Kirim'
    case 'selesai': return 'Selesai'
    default: return st
  }
}

function wholesaleStatusPill(st: string) {
  switch (st) {
    case 'menunggu-dp': return 'bg-amber-100 text-amber-800 border-amber-300'
    case 'diproduksi': return 'bg-primary-subtle text-primary border-primary/30'
    case 'siap-kirim': return 'bg-secondary-subtle text-secondary border-secondary/30'
    case 'selesai': return 'bg-success-subtle text-success border-success/30'
    default: return 'bg-surface-container text-on-surface border-outline-variant'
  }
}

onMounted(() => {
  loadOrders()
})

watch(statusFilter, (val) => {
  loadOrders(val || undefined)
})

useHead({ title: 'Pesanan Grosir — Admin Saputra Rajut' })
</script>
