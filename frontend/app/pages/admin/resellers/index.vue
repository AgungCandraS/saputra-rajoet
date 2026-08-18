<template>
  <div class="space-y-6">
    <!-- Header -->
    <div class="flex flex-col sm:flex-row sm:items-start justify-between gap-4 border-b border-outline pb-4">
      <div>
        <h1 class="font-display font-bold text-2xl sm:text-3xl text-primary">Reseller Hub</h1>
        <p class="font-body text-xs sm:text-sm text-on-surface-variant mt-1">Kelola jaringan mitra reseller rajut dan approval pendaftaran baru.</p>
      </div>
      <NuxtLink
        to="/admin/resellers/orders"
        class="h-9 px-4 border border-outline rounded-md font-body text-xs font-bold text-primary hover:bg-surface-container transition-colors flex items-center gap-2 flex-shrink-0 self-start"
      >
        <Package class="w-3.5 h-3.5" />
        <span>Lihat Pesanan Grosir</span>
      </NuxtLink>
    </div>

    <div class="grid grid-cols-1 lg:grid-cols-12 gap-6">
      <!-- LEFT: Aplikasi Baru + Pertumbuhan -->
      <div class="lg:col-span-4 space-y-6">
        <!-- Aplikasi Baru -->
        <div class="bg-surface-container-lowest border border-outline rounded-lg p-5 shadow-subtle space-y-4">
          <div class="flex items-center justify-between">
            <h2 class="font-display font-bold text-base text-primary">Aplikasi Pendaftaran Baru</h2>
            <span class="px-2.5 py-0.5 rounded-full text-[10px] font-mono font-bold bg-secondary-subtle text-secondary border border-secondary/20">
              {{ pendingResellers.length }} Pending
            </span>
          </div>

          <div v-if="pendingResellers.length === 0" class="py-6 text-center text-xs text-on-surface-variant">
            Tidak ada pengajuan mitra baru yang pending.
          </div>

          <div v-else class="space-y-3">
            <div
              v-for="r in pendingResellers"
              :key="r.id"
              class="flex items-center gap-3 p-3 rounded-md bg-surface-container-low border border-outline-variant"
            >
              <div class="w-9 h-9 rounded-full bg-primary text-on-primary font-bold text-xs flex items-center justify-center flex-shrink-0">
                {{ r.name[0] }}
              </div>
              <div class="flex-1 min-w-0">
                <p class="font-body font-semibold text-xs text-on-surface truncate">{{ r.name }}</p>
                <p class="font-body text-[11px] text-on-surface-variant font-mono">{{ r.city }}</p>
              </div>
              <div class="flex gap-1">
                <button
                  @click="handleApprove(r.id)"
                  class="w-7 h-7 rounded-md bg-success-subtle text-success hover:bg-success/20 transition-colors flex items-center justify-center cursor-pointer"
                  aria-label="Setujui"
                >
                  <Check class="w-3.5 h-3.5" />
                </button>
                <button
                  @click="handleReject(r.id)"
                  class="w-7 h-7 rounded-md bg-error-subtle text-error hover:bg-error/20 transition-colors flex items-center justify-center cursor-pointer"
                  aria-label="Tolak"
                >
                  <X class="w-3.5 h-3.5" />
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- RIGHT: Daftar Reseller Aktif -->
      <div class="lg:col-span-8 space-y-4">
        <div class="bg-surface-container-lowest border border-outline rounded-lg p-5 shadow-subtle space-y-4">
          <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 border-b border-outline pb-3">
            <h2 class="font-display font-bold text-base text-primary">Daftar Mitra Aktif</h2>
            <div class="relative w-full sm:w-64">
              <Search class="w-3.5 h-3.5 text-on-surface-variant absolute left-3 top-1/2 -translate-y-1/2" />
              <input
                v-model="searchQuery"
                type="text"
                placeholder="Cari reseller..."
                class="w-full pl-8 pr-3 py-1.5 rounded-md border border-outline bg-surface-container-low font-body text-xs focus:outline-none focus:border-primary"
              />
            </div>
          </div>

          <div v-if="filteredResellers.length === 0" class="py-8 text-center text-xs text-on-surface-variant">
            Tidak ada reseller yang cocok dengan pencarian.
          </div>

          <div v-else class="overflow-x-auto">
            <table class="w-full text-left font-body text-xs">
              <thead>
                <tr class="border-b border-outline-variant text-[10px] font-bold uppercase tracking-wider text-on-surface-variant">
                  <th class="pb-2.5">NAMA RESELLER</th>
                  <th class="pb-2.5 px-3">TIER &amp; KOTA</th>
                  <th class="pb-2.5 px-3 text-right">TOTAL BELANJA</th>
                  <th class="pb-2.5 text-center">STATUS</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-outline-variant/40">
                <tr v-for="reseller in filteredResellers" :key="reseller.id" class="hover:bg-surface-container-low/50">
                  <td class="py-3">
                    <p class="font-semibold text-on-surface">{{ reseller.name }}</p>
                    <p class="text-[11px] text-on-surface-variant font-mono">{{ reseller.phone }}</p>
                  </td>
                  <td class="py-3 px-3">
                    <span class="px-2 py-0.5 rounded-full text-[10px] font-bold font-mono border" :class="tierClass(reseller.tier)">
                      {{ reseller.tier }}
                    </span>
                    <p class="text-[11px] text-on-surface-variant font-mono mt-0.5">{{ reseller.city }}</p>
                  </td>
                  <td class="py-3 px-3 text-right font-mono font-bold text-primary">
                    {{ formatRupiah(reseller.totalSpend || 0) }}
                  </td>
                  <td class="py-3 text-center">
                    <span class="px-2 py-0.5 rounded-full text-[10px] font-bold bg-success-subtle text-success border border-success/20">
                      Aktif
                    </span>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { fetchResellers, fetchPendingResellers, approveReseller, rejectReseller } from '~/services/api'
import { formatRupiah } from '~/utils/pricing'
import { useToast } from '~/composables/useToast'
import type { Reseller } from '~/types'
import { Package, Check, X, Search } from 'lucide-vue-next'

definePageMeta({ layout: 'admin' })

const toast = useToast()
const resellers = ref<Reseller[]>([])
const pendingResellers = ref<Reseller[]>([])
const searchQuery = ref('')

async function loadData() {
  const [res, pending] = await Promise.all([
    fetchResellers(),
    fetchPendingResellers(),
  ])
  resellers.value = res.data || []
  pendingResellers.value = pending || []
}

onMounted(() => {
  loadData()
})

const filteredResellers = computed(() => {
  if (!searchQuery.value) return resellers.value
  const q = searchQuery.value.toLowerCase()
  return resellers.value.filter((r: Reseller) =>
    (r.name || '').toLowerCase().includes(q) ||
    (r.city || '').toLowerCase().includes(q) ||
    (r.phone || r.whatsapp || '').includes(q)
  )
})

function tierClass(tier: string) {
  switch (tier?.toLowerCase()) {
    case 'platinum':
    case 'distributor':
      return 'bg-secondary-subtle text-secondary border-secondary/30'
    case 'gold':
    case 'agen':
      return 'bg-amber-100 text-amber-800 border-amber-300'
    default:
      return 'bg-surface-container text-on-surface-variant border-outline-variant'
  }
}

async function handleApprove(id: string) {
  await approveReseller(id)
  toast.success('Pendaftaran reseller berhasil disetujui.', 'Approval Berhasil')
  await loadData()
}

async function handleReject(id: string) {
  await rejectReseller(id)
  toast.info('Pendaftaran reseller ditolak.', 'Aplikasi Ditolak')
  await loadData()
}

useHead({ title: 'Reseller Hub — Admin Saputra Rajut' })
</script>
