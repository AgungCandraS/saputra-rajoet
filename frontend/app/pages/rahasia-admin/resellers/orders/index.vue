<template>
  <div class="space-y-6">
    <!-- Header -->
    <div class="flex flex-col sm:flex-row sm:items-start justify-between gap-4 border-b border-outline pb-4">
      <div>
        <div class="flex items-center gap-2 mb-1">
          <NuxtLink to="/rahasia-admin/resellers" class="font-body text-xs font-semibold text-primary hover:underline">Reseller Hub</NuxtLink>
          <span class="text-xs text-on-surface-variant">&rarr;</span>
          <span class="font-body text-xs text-on-surface">Pesanan Grosir</span>
        </div>
        <h1 class="font-display font-bold text-2xl sm:text-3xl text-primary">Pesanan Grosir Reseller</h1>
        <p class="font-body text-xs sm:text-sm text-on-surface-variant mt-1">Kelola transaksi order partai besar dan pelunasan DP reseller.</p>
      </div>
      <AppButton variant="primary" size="sm" @click="toast.info('Form pencatatan pesanan grosir manual dibuka.', 'Order Grosir')">
        <template #icon-left>
          <Plus class="w-3.5 h-3.5 mr-1" />
        </template>
        Buat Pesanan Grosir
      </AppButton>
    </div>

    <!-- Summary Cards -->
    <div class="grid grid-cols-1 sm:grid-cols-3 gap-5">
      <div class="bg-surface-container-lowest border border-outline rounded-lg p-5 shadow-subtle card-hover-lift">
        <p class="font-body text-xs font-bold uppercase tracking-wider text-on-surface-variant mb-1">MENUNGGU KONFIRMASI DP</p>
        <p class="font-display font-bold text-2xl text-secondary">{{ summary.pendingDp }}</p>
      </div>
      <div class="bg-surface-container-lowest border border-outline rounded-lg p-5 shadow-subtle card-hover-lift">
        <p class="font-body text-xs font-bold uppercase tracking-wider text-on-surface-variant mb-1">PESANAN GROSIR AKTIF</p>
        <p class="font-display font-bold text-2xl text-on-surface">{{ summary.activeOrders }}</p>
      </div>
      <div class="bg-primary rounded-lg p-5 shadow-subtle text-on-primary card-hover-lift">
        <p class="font-body text-xs font-bold uppercase tracking-wider text-white/70 mb-1">PENDAPATAN GROSIR</p>
        <p class="font-display font-bold text-2xl text-white">{{ summary.grossRevenue }}</p>
      </div>
    </div>

    <!-- Table Card -->
    <div class="bg-surface-container-lowest border border-outline rounded-lg overflow-hidden shadow-subtle">
      <!-- Tabs -->
      <div class="flex items-center border-b border-outline px-5 pt-3 pb-0 gap-2 overflow-x-auto">
        <button
          v-for="tab in tabs"
          :key="tab.value"
          @click="setTab(tab.value)"
          class="px-3.5 py-2.5 font-body text-xs font-semibold transition-colors relative -mb-px cursor-pointer"
          :class="activeTab === tab.value
            ? 'text-primary font-bold border-b-2 border-primary'
            : 'text-on-surface-variant hover:text-on-surface'"
        >
          {{ tab.label }}
        </button>
      </div>

      <!-- Table -->
      <div class="overflow-x-auto">
        <table class="w-full text-left text-xs">
          <thead>
            <tr class="bg-surface-container-low text-on-surface-variant font-bold uppercase border-b border-outline">
              <th class="p-3.5">ID Order</th>
              <th class="p-3.5">Nama Reseller</th>
              <th class="p-3.5 text-center">Jumlah Pcs</th>
              <th class="p-3.5 text-right font-mono">Total Order</th>
              <th class="p-3.5 text-center">Status Produksi</th>
              <th class="p-3.5 text-center">Status Pembayaran</th>
              <th class="p-3.5 text-right">Aksi</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-outline-variant/40">
            <tr v-for="ord in filteredOrders" :key="ord.id" class="hover:bg-surface-container-low/60 transition-colors">
              <td class="p-3.5 font-mono font-bold text-primary">{{ ord.orderNumber }}</td>
              <td class="p-3.5">
                <p class="font-bold text-on-surface">{{ ord.resellerName }}</p>
                <span class="text-[10px] text-on-surface-variant font-mono">{{ ord.city }}</span>
              </td>
              <td class="p-3.5 text-center font-mono font-bold text-on-surface">{{ ord.totalPcs }} pcs</td>
              <td class="p-3.5 text-right font-mono-price text-sm text-primary font-bold">{{ formatRupiah(ord.totalAmount) }}</td>
              <td class="p-3.5 text-center">
                <StatusPill :status="ord.productionStatus" />
              </td>
              <td class="p-3.5 text-center">
                <span
                  :class="[
                    'px-2 py-0.5 text-[10px] font-bold font-mono rounded-full border',
                    ord.paymentStatus === 'lunas' ? 'bg-success-subtle text-success border-success/30' : 'bg-warning-subtle text-warning border-warning/30'
                  ]"
                >
                  {{ ord.paymentStatus === 'lunas' ? 'LUNAS' : 'DP 50% DITERIMA' }}
                </span>
              </td>
              <td class="p-3.5 text-right">
                <NuxtLink :to="`/rahasia-admin/resellers/orders/${ord.id}`" class="text-xs font-bold text-primary hover:underline">
                  Detail &rarr;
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
import { ref, computed } from 'vue'
import { useToast } from '~/composables/useToast'
import { formatRupiah } from '~/utils/pricing'
import StatusPill from '~/components/ui/StatusPill.vue'
import { Plus } from 'lucide-vue-next'

definePageMeta({ layout: 'admin' })

const toast = useToast()
const activeTab = ref('all')

const summary = {
  pendingDp: '2 Order',
  activeOrders: '8 Order',
  grossRevenue: 'Rp 64.500.000',
}

const tabs = [
  { label: 'Semua Pesanan', value: 'all' },
  { label: 'Menunggu DP', value: 'pending_dp' },
  { label: 'Sedang Dirajut', value: 'in_production' },
  { label: 'Siap Kirim', value: 'ready_to_ship' },
  { label: 'Selesai', value: 'completed' },
]

const wholesaleOrders = ref([
  { id: 'wo-1', orderNumber: 'GROSIR-2026-0801', resellerName: 'CV Busana Hijab Jogja', city: 'Yogyakarta', totalPcs: 120, totalAmount: 8400000, productionStatus: 'diproses', paymentStatus: 'dp_paid' },
  { id: 'wo-2', orderNumber: 'GROSIR-2026-0802', resellerName: 'Toko Rajut Nusantara', city: 'Surabaya', totalPcs: 60, totalAmount: 4320000, productionStatus: 'dikirim', paymentStatus: 'lunas' },
  { id: 'wo-3', orderNumber: 'GROSIR-2026-0803', resellerName: 'Boutique Cantik Bandung', city: 'Bandung', totalPcs: 240, totalAmount: 15600000, productionStatus: 'diterima', paymentStatus: 'pending_dp' },
])

const filteredOrders = computed(() => {
  if (activeTab.value === 'all') return wholesaleOrders.value
  if (activeTab.value === 'pending_dp') return wholesaleOrders.value.filter(o => o.paymentStatus === 'pending_dp')
  if (activeTab.value === 'in_production') return wholesaleOrders.value.filter(o => o.productionStatus === 'diproses')
  if (activeTab.value === 'ready_to_ship') return wholesaleOrders.value.filter(o => o.productionStatus === 'dikirim')
  return wholesaleOrders.value
})

function setTab(tab: string) {
  activeTab.value = tab
}

useHead({ title: 'Pesanan Grosir Reseller — Admin' })
</script>
