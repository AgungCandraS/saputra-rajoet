<template>
  <div class="space-y-8">
    <!-- Header -->
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4 border-b border-outline pb-4">
      <div>
        <h1 class="font-display font-bold text-2xl sm:text-3xl text-primary">Diskon &amp; Promo Voucher</h1>
        <p class="text-xs sm:text-sm text-on-surface-variant mt-1">Kelola kode kupon diskon eceran dan promo khusus mitra reseller.</p>
      </div>

      <AppButton variant="primary" size="sm" @click="showCreateModal = true">
        <template #icon-left>
          <Plus class="w-3.5 h-3.5 mr-1" />
        </template>
        Buat Diskon Baru
      </AppButton>
    </div>

    <!-- Search / Filter Bar -->
    <div class="bg-surface-container-lowest border border-outline rounded-lg p-4 flex items-center justify-between gap-4 shadow-subtle">
      <div class="relative w-64">
        <Search class="w-4 h-4 text-on-surface-variant/70 absolute left-3 top-3" />
        <input
          v-model="searchQuery"
          type="text"
          placeholder="Cari kode voucher..."
          class="input-field text-xs pl-9 bg-surface-container-low font-mono uppercase"
        />
      </div>
      <span class="text-xs text-on-surface-variant font-mono">Total {{ filteredVouchers.length }} Voucher</span>
    </div>

    <!-- Voucher Table & Skeleton Loader -->
    <div class="bg-surface-container-lowest border border-outline rounded-lg shadow-subtle overflow-hidden space-y-4">
      <div v-if="isLoading" class="p-6 space-y-3">
        <AppSkeleton v-for="i in 5" :key="i" height="48px" className="w-full rounded" />
      </div>

      <div v-else-if="filteredVouchers.length > 0" class="overflow-x-auto">
        <table class="w-full text-left text-xs">
          <thead>
            <tr class="bg-surface-container-low text-on-surface-variant font-bold uppercase border-b border-outline">
              <th class="p-3.5">Kode Voucher</th>
              <th class="p-3.5">Tipe &amp; Nilai</th>
              <th class="p-3.5">Masa Berlaku</th>
              <th class="p-3.5">Penggunaan</th>
              <th class="p-3.5">Target</th>
              <th class="p-3.5 text-center">Status</th>
              <th class="p-3.5 text-right">Aksi</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-outline-variant/40">
            <tr v-for="vch in paginatedVouchers" :key="vch.id" class="hover:bg-surface-container-low/60 transition-colors">
              <td class="p-3.5">
                <span class="font-mono font-bold text-primary text-sm px-2 py-0.5 bg-primary-subtle rounded border border-primary/20">
                  {{ vch.code }}
                </span>
              </td>
              <td class="p-3.5">
                <span class="font-mono-price text-sm font-bold text-on-surface">
                  {{ vch.type === 'persen' ? `${vch.value}%` : formatRupiah(vch.value) }}
                </span>
                <span class="text-[10px] text-on-surface-variant font-mono block capitalize">Tipe: {{ vch.type }}</span>
              </td>
              <td class="p-3.5 font-mono text-on-surface-variant">{{ vch.validUntil }}</td>
              <td class="p-3.5 font-mono">
                <span class="font-bold text-on-surface">{{ vch.usedCount }}</span> / {{ vch.usageLimit }} terpakai
              </td>
              <td class="p-3.5">
                <span class="px-2.5 py-0.5 bg-surface-container text-on-surface text-[10px] font-semibold rounded border border-outline-variant">
                  {{ vch.target }}
                </span>
              </td>
              <td class="p-3.5 text-center">
                <label class="relative inline-flex items-center cursor-pointer">
                  <input type="checkbox" v-model="vch.isActive" @change="toggleVoucherActive(vch)" class="sr-only peer" />
                  <div class="w-8 h-4 bg-surface-container-highest peer-focus:outline-none rounded-full peer peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-outline after:border after:rounded-full after:h-3 after:w-3 after:transition-all peer-checked:bg-primary"></div>
                </label>
              </td>
              <td class="p-3.5 text-right">
                <button type="button" class="text-xs text-error font-bold hover:underline cursor-pointer" @click="deleteVoucher(vch)">
                  Hapus
                </button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- Empty State -->
      <div v-else class="p-12 text-center text-on-surface-variant space-y-2">
        <p class="font-display font-bold text-lg text-on-surface">Tidak Ada Voucher Ditemukan</p>
        <p class="text-xs">Buat voucher diskon baru untuk memikat pelanggan eceran dan grosir.</p>
      </div>

      <!-- Pagination -->
      <div v-if="totalPages > 1" class="p-4 border-t border-outline flex justify-center">
        <AppPagination
          :current-page="currentPage"
          :total-items="filteredVouchers.length"
          :items-per-page="itemsPerPage"
          @change="page => currentPage = page"
        />
      </div>
    </div>

    <!-- Modal: Buat Diskon Baru -->
    <div
      v-if="showCreateModal"
      class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/60 backdrop-blur-sm"
      @click.self="showCreateModal = false"
    >
      <div class="bg-surface-container-lowest border border-outline rounded-lg max-w-md w-full p-6 space-y-5 shadow-ambient animate-fade-in">
        <div class="flex items-center justify-between border-b border-outline pb-3">
          <h2 class="font-display font-bold text-lg text-primary">Buat Kode Voucher Baru</h2>
          <button type="button" class="text-on-surface-variant hover:text-on-surface p-1 cursor-pointer" @click="showCreateModal = false">
            <X class="w-4 h-4" />
          </button>
        </div>

        <form @submit.prevent="handleCreateVoucher" class="space-y-4 text-xs font-body">
          <div>
            <label class="input-label">Kode Voucher (Kapital) *</label>
            <input
              v-model="newVoucher.code"
              type="text"
              required
              placeholder="RAJUTMERDEKA20"
              class="input-field font-mono uppercase bg-surface-container-low"
            />
          </div>

          <div class="grid grid-cols-2 gap-3">
            <div>
              <label class="input-label">Tipe Diskon *</label>
              <select v-model="newVoucher.type" class="input-field bg-surface-container-low">
                <option value="persen">Persentase (%)</option>
                <option value="nominal">Nominal Tunai (Rp)</option>
              </select>
            </div>

            <div>
              <label class="input-label">Nilai Diskon *</label>
              <input
                v-model.number="newVoucher.value"
                type="number"
                required
                min="1"
                placeholder="20"
                class="input-field font-mono bg-surface-container-low"
              />
            </div>
          </div>

          <div class="grid grid-cols-2 gap-3">
            <div>
              <label class="input-label">Batas Kuota Pemakaian *</label>
              <input
                v-model.number="newVoucher.usageLimit"
                type="number"
                required
                min="1"
                placeholder="100"
                class="input-field font-mono bg-surface-container-low"
              />
            </div>

            <div>
              <label class="input-label">Target Pengguna</label>
              <select v-model="newVoucher.target" class="input-field bg-surface-container-low">
                <option value="Semua">Semua Pengguna</option>
                <option value="Retail">Khusus Retail</option>
                <option value="Reseller">Khusus Reseller</option>
              </select>
            </div>
          </div>

          <div>
            <label class="input-label">Masa Berlaku Hingga</label>
            <input
              v-model="newVoucher.validUntil"
              type="date"
              class="input-field bg-surface-container-low"
            />
          </div>

          <div class="flex items-center justify-end gap-3 pt-3 border-t border-outline">
            <AppButton type="button" variant="outline" size="sm" @click="showCreateModal = false">
              Batal
            </AppButton>
            <AppButton type="submit" variant="primary" size="sm" :loading="isSubmitting">
              Terbitkan Voucher
            </AppButton>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { fetchDiscounts, saveDiscount, updateDiscount, deleteDiscount as apiDeleteDiscount } from '~/services/api'
import { useToast } from '~/composables/useToast'
import { formatRupiah } from '~/utils/pricing'
import AppSkeleton from '~/components/ui/AppSkeleton.vue'
import AppPagination from '~/components/ui/AppPagination.vue'
import type { VoucherData } from '~/types'
import { Plus, Search, X } from 'lucide-vue-next'

definePageMeta({ layout: 'admin' })

const toast = useToast()
const vouchers = ref<VoucherData[]>([])
const isLoading = ref(true)
const isSubmitting = ref(false)
const showCreateModal = ref(false)
const searchQuery = ref('')
const currentPage = ref(1)
const itemsPerPage = 10

const newVoucher = ref({
  code: '',
  type: 'persen' as 'persen' | 'nominal',
  value: 15,
  validUntil: '2026-12-31',
  usageLimit: 100,
  target: 'Semua',
  isActive: true,
})

async function loadVouchers() {
  isLoading.value = true
  try {
    const res = await fetchDiscounts(1, 100)
    vouchers.value = res.data || []
  } catch (e) {
    console.error('Failed to load discounts:', e)
  } finally {
    isLoading.value = false
  }
}

onMounted(() => {
  loadVouchers()
})

const filteredVouchers = computed(() => {
  if (!searchQuery.value.trim()) return vouchers.value
  return vouchers.value.filter(v => v.code.toLowerCase().includes(searchQuery.value.toLowerCase()))
})

const totalPages = computed(() => Math.ceil(filteredVouchers.value.length / itemsPerPage))
const paginatedVouchers = computed(() => {
  const start = (currentPage.value - 1) * itemsPerPage
  return filteredVouchers.value.slice(start, start + itemsPerPage)
})

async function toggleVoucherActive(vch: VoucherData) {
  try {
    await updateDiscount(vch.id, { isActive: vch.isActive })
    toast.success(`Status voucher ${vch.code} berhasil diperbarui.`, 'Status Voucher')
  } catch (e) {
    vch.isActive = !vch.isActive
    toast.error('Gagal memperbarui status voucher.', 'Error')
  }
}

async function deleteVoucher(vch: VoucherData) {
  if (confirm(`Yakin ingin menghapus voucher "${vch.code}"?`)) {
    const success = await apiDeleteDiscount(vch.id)
    if (success) {
      vouchers.value = vouchers.value.filter(item => item.id !== vch.id)
      toast.success(`Voucher ${vch.code} berhasil dihapus.`, 'Voucher Dihapus')
    } else {
      toast.error('Gagal menghapus voucher.', 'Error')
    }
  }
}

async function handleCreateVoucher() {
  isSubmitting.value = true
  try {
    const created = await saveDiscount({
      code: newVoucher.value.code.toUpperCase().trim(),
      type: newVoucher.value.type,
      value: newVoucher.value.value,
      validUntil: newVoucher.value.validUntil,
      usageLimit: newVoucher.value.usageLimit,
      target: newVoucher.value.target,
      isActive: true,
      usedCount: 0,
    })
    if (created) {
      vouchers.value.unshift(created)
      toast.success(`Voucher ${created.code} berhasil diterbitkan ke database!`, 'Voucher Dibuat')
      showCreateModal.value = false
      newVoucher.value.code = ''
    }
  } catch (e) {
    toast.error('Gagal menerbitkan voucher baru.', 'Error')
  } finally {
    isSubmitting.value = false
  }
}

useHead({ title: 'Admin Diskon & Promo — Saputra Rajut' })
</script>
