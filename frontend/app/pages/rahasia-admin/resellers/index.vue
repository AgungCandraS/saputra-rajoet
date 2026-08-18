<template>
  <div class="space-y-6">
    <!-- Header -->
    <div class="flex flex-col sm:flex-row sm:items-start justify-between gap-4 border-b border-outline pb-4">
      <div>
        <h1 class="font-display font-bold text-2xl sm:text-3xl text-primary">Reseller Hub</h1>
        <p class="font-body text-xs sm:text-sm text-on-surface-variant mt-1">Kelola jaringan mitra reseller rajut dan approval pendaftaran baru.</p>
      </div>
      <NuxtLink
        to="/rahasia-admin/resellers/orders"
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
          <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
            <h2 class="font-display font-bold text-base text-primary">Daftar Mitra Terverifikasi</h2>
            <div class="relative w-64">
              <Search class="w-3.5 h-3.5 text-on-surface-variant/70 absolute left-3 top-2.5" />
              <input
                v-model="search"
                @input="triggerSearch"
                type="text"
                placeholder="Cari reseller..."
                class="input-field text-xs pl-8 py-1.5 bg-surface-container-low"
              />
            </div>
          </div>

          <div v-if="isLoading" class="space-y-2 py-4">
            <AppSkeleton v-for="i in 5" :key="i" height="44px" className="w-full rounded" />
          </div>

          <div v-else-if="resellers.length === 0" class="py-8 text-center text-xs text-on-surface-variant">
            Belum ada reseller terdaftar yang cocok dengan pencarian.
          </div>

          <div v-else class="overflow-x-auto">
            <table class="w-full text-left text-xs">
              <thead>
                <tr class="bg-surface-container-low text-on-surface-variant font-bold uppercase border-b border-outline">
                  <th class="p-3">Nama Mitra</th>
                  <th class="p-3">Kota</th>
                  <th class="p-3">Tier</th>
                  <th class="p-3 text-center">Status</th>
                  <th class="p-3 text-right">Total Order</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-outline-variant/40">
                <tr v-for="r in resellers" :key="r.id" class="hover:bg-surface-container-low/60 transition-colors">
                  <td class="p-3 font-semibold text-on-surface">{{ r.name }}</td>
                  <td class="p-3 text-on-surface-variant font-mono">{{ r.city }}</td>
                  <td class="p-3">
                    <span class="px-2 py-0.5 rounded text-[10px] font-bold bg-surface-container text-on-surface border border-outline-variant">
                      {{ r.tier || 'Standard' }}
                    </span>
                  </td>
                  <td class="p-3 text-center">
                    <StatusPill :status="r.status || 'aktif'" />
                  </td>
                  <td class="p-3 text-right font-mono font-bold text-primary">{{ formatCurrency(r.totalPurchases || 0) }}</td>
                </tr>
              </tbody>
            </table>
          </div>

          <div v-if="total > limit" class="pt-3 border-t border-outline flex justify-center">
            <AppPagination
              :currentPage="page"
              :totalItems="total"
              :itemsPerPage="limit"
              @change="handlePageChange"
            />
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useAdminResellers } from '~/composables/useAdminResellers'
import StatusPill from '~/components/ui/StatusPill.vue'
import AppPagination from '~/components/ui/AppPagination.vue'
import AppSkeleton from '~/components/ui/AppSkeleton.vue'
import { useToast } from '~/composables/useToast'
import { Package, Search, Check, X } from 'lucide-vue-next'

definePageMeta({ layout: 'admin' })

const toast = useToast()
const { resellers, pendingResellers, total, isLoading, loadResellers, updateResellerStatus } = useAdminResellers()

const search = ref('')
const page = ref(1)
const limit = ref(10)

onMounted(() => loadResellers({ page: page.value, limit: limit.value }))

async function handleApprove(id: string) {
  if (confirm('Apakah Anda yakin ingin menyetujui pendaftaran mitra reseller ini?')) {
    const success = await updateResellerStatus(id, 'aktif')
    if (success) {
      toast.success('Pendaftaran mitra reseller berhasil disetujui & diaktifkan.', 'Reseller Disetujui')
    } else {
      toast.error('Gagal memperbarui status reseller di database.', 'Error')
    }
  }
}

async function handleReject(id: string) {
  if (confirm('Apakah Anda yakin ingin menolak / menangguhkan pengajuan reseller ini?')) {
    const success = await updateResellerStatus(id, 'suspended')
    if (success) {
      toast.info('Pengajuan mitra reseller telah ditolak / ditangguhkan.', 'Status Diperbarui')
    } else {
      toast.error('Gagal memperbarui status reseller di database.', 'Error')
    }
  }
}

function triggerSearch() {
  page.value = 1
  loadResellers({ search: search.value, page: 1, limit: limit.value })
}

function handlePageChange(newPage: number) {
  page.value = newPage
  loadResellers({ search: search.value, page: newPage, limit: limit.value })
}

function formatCurrency(v: number) {
  if (v >= 1000000) return `Rp ${(v / 1000000).toFixed(1)}M`
  return `Rp ${(v / 1000).toFixed(0)}k`
}

useHead({ title: 'Reseller Hub — Admin Saputra Rajut' })
</script>
