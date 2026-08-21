<template>
  <div class="space-y-8">
    <!-- Header -->
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4 border-b border-outline pb-4">
      <div>
        <h1 class="font-display font-bold text-2xl sm:text-3xl text-primary">Diskon &amp; Promo Voucher</h1>
        <p class="text-xs sm:text-sm text-on-surface-variant mt-1">Kelola kode kupon diskon eceran, minimum belanja, dan promo khusus mitra reseller.</p>
      </div>

      <AppButton variant="primary" size="sm" @click="openCreateModal">
        <template #icon-left>
          <Plus class="w-3.5 h-3.5 mr-1" />
        </template>
        Buat Diskon Baru
      </AppButton>
    </div>

    <!-- Search / Filter Bar -->
    <div class="bg-surface-container-lowest border border-outline rounded-lg p-4 flex items-center justify-between gap-4 shadow-subtle">
      <div class="relative w-64">
        <input
          v-model="searchQuery"
          type="text"
          placeholder="Cari kode voucher..."
          class="input-field text-xs bg-surface-container-low font-mono uppercase"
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
              <th class="p-3.5">Min. Belanja</th>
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
                  {{ vch.type === 'persen' || vch.type === 'percentage' || vch.type === 'percent' ? `${vch.value}%` : formatRupiah(vch.value) }}
                </span>
                <span class="text-[10px] text-on-surface-variant font-mono block capitalize">Tipe: {{ vch.type }}</span>
              </td>
              <td class="p-3.5 font-mono text-on-surface">
                {{ vch.minSpend && vch.minSpend > 0 ? formatRupiah(vch.minSpend) : 'Tanpa Min.' }}
              </td>
              <td class="p-3.5 font-mono text-on-surface-variant">
                {{ formatVoucherDate(vch.validUntil) }}
              </td>
              <td class="p-3.5 font-mono">
                <span class="font-bold text-on-surface">{{ vch.usedCount || 0 }}</span> / {{ vch.usageLimit || 0 }} terpakai
              </td>
              <td class="p-3.5">
                <span class="px-2.5 py-0.5 bg-surface-container text-on-surface text-[10px] font-semibold rounded border border-outline-variant">
                  {{ vch.target || vch.targetScope || 'Semua' }}
                </span>
              </td>
              <td class="p-3.5 text-center">
                <label class="relative inline-flex items-center cursor-pointer">
                  <input type="checkbox" :checked="vch.isActive !== false" @change="toggleVoucherActive(vch)" class="sr-only peer" />
                  <div class="w-8 h-4 bg-surface-container-highest peer-focus:outline-none rounded-full peer peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-outline after:border after:rounded-full after:h-3 after:w-3 after:transition-all peer-checked:bg-primary"></div>
                </label>
              </td>
              <td class="p-3.5 text-right space-x-2">
                <button type="button" class="text-xs text-primary font-bold hover:underline cursor-pointer" @click="openEditModal(vch)">
                  Edit
                </button>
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

    <!-- Modal: Buat / Edit Diskon -->
    <div
      v-if="showModal"
      class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/60 backdrop-blur-sm"
      @click.self="showModal = false"
    >
      <div class="bg-surface-container-lowest border border-outline rounded-lg max-w-md w-full p-6 space-y-5 shadow-ambient animate-fade-in">
        <div class="flex items-center justify-between border-b border-outline pb-3">
          <h2 class="font-display font-bold text-lg text-primary">
            {{ isEditing ? 'Edit Voucher Diskon' : 'Buat Kode Voucher Baru' }}
          </h2>
          <button type="button" class="text-on-surface-variant hover:text-on-surface p-1 cursor-pointer" @click="showModal = false">
            <X class="w-4 h-4" />
          </button>
        </div>

        <form @submit.prevent="handleSaveVoucher" class="space-y-4 text-xs font-body">
          <div>
            <label class="input-label">Kode Voucher (Kapital) *</label>
            <input
              v-model="voucherForm.code"
              type="text"
              required
              placeholder="RAJUTMERDEKA20"
              class="input-field font-mono uppercase bg-surface-container-low"
            />
          </div>

          <div class="grid grid-cols-2 gap-3">
            <div>
              <label class="input-label">Tipe Diskon *</label>
              <select v-model="voucherForm.type" class="input-field bg-surface-container-low">
                <option value="persen">Persentase (%)</option>
                <option value="nominal">Nominal Tunai (Rp)</option>
              </select>
            </div>

            <div>
              <label class="input-label">Nilai Diskon *</label>
              <input
                v-model.number="voucherForm.value"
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
                v-model.number="voucherForm.usageLimit"
                type="number"
                required
                min="1"
                placeholder="100"
                class="input-field font-mono bg-surface-container-low"
              />
            </div>

            <div>
              <label class="input-label">Minimum Belanja (Rp)</label>
              <input
                v-model.number="voucherForm.minSpend"
                type="number"
                min="0"
                step="5000"
                placeholder="Contoh: 150000"
                class="input-field font-mono bg-surface-container-low"
              />
            </div>
          </div>

          <div class="grid grid-cols-2 gap-3">
            <div>
              <label class="input-label">Target Pengguna</label>
              <select v-model="voucherForm.target" class="input-field bg-surface-container-low">
                <option value="Semua">Semua Pengguna</option>
                <option value="Retail">Khusus Retail</option>
                <option value="Reseller">Khusus Reseller</option>
              </select>
            </div>

            <div>
              <label class="input-label">Masa Berlaku Hingga</label>
              <input
                v-model="voucherForm.validUntil"
                type="date"
                class="input-field bg-surface-container-low"
              />
            </div>
          </div>

          <div>
            <label class="flex items-center gap-2 cursor-pointer p-2.5 rounded bg-surface-container-low border border-outline">
              <input v-model="voucherForm.isActive" type="checkbox" class="w-4 h-4 rounded text-primary" />
              <span class="font-bold text-on-surface">Voucher Aktif &amp; Dapat Digunakan</span>
            </label>
          </div>

          <div class="flex items-center justify-end gap-3 pt-3 border-t border-outline">
            <AppButton type="button" variant="outline" size="sm" @click="showModal = false">
              Batal
            </AppButton>
            <AppButton type="submit" variant="primary" size="sm" :loading="isSubmitting">
              {{ isEditing ? 'Simpan Perubahan' : 'Terbitkan Voucher' }}
            </AppButton>
          </div>
        </form>
      </div>
    </div>
    <AppConfirmModal ref="confirmModalRef" />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { fetchDiscounts, saveDiscount, updateDiscount, deleteDiscount as apiDeleteDiscount } from '~/services/api'
import { useToast } from '~/composables/useToast'
import { formatRupiah } from '~/utils/pricing'
import AppSkeleton from '~/components/ui/AppSkeleton.vue'
import AppPagination from '~/components/ui/AppPagination.vue'
import AppConfirmModal from '~/components/ui/AppConfirmModal.vue'
import AppButton from '~/components/ui/AppButton.vue'
import type { VoucherData } from '~/types'
import { Plus, Search, X } from 'lucide-vue-next'

definePageMeta({ layout: 'admin' })

const toast = useToast()
const vouchers = ref<VoucherData[]>([])
const isLoading = ref(true)
const isSubmitting = ref(false)
const showModal = ref(false)
const isEditing = ref(false)
const editingVoucherId = ref('')
const searchQuery = ref('')
const currentPage = ref(1)
const itemsPerPage = 10
const confirmModalRef = ref<InstanceType<typeof AppConfirmModal> | null>(null)

const voucherForm = ref({
  code: '',
  type: 'persen' as 'persen' | 'nominal',
  value: 15,
  minSpend: 100000,
  validUntil: '2026-12-31',
  usageLimit: 100,
  target: 'Semua',
  isActive: true,
})

function formatVoucherDate(dateStr: any) {
  if (!dateStr) return '-'
  try {
    const d = new Date(dateStr)
    if (isNaN(d.getTime())) return String(dateStr).slice(0, 10)
    return d.toLocaleDateString('id-ID', { day: 'numeric', month: 'short', year: 'numeric' })
  } catch {
    return String(dateStr).slice(0, 10)
  }
}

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

function openCreateModal() {
  isEditing.value = false
  editingVoucherId.value = ''
  voucherForm.value = {
    code: '',
    type: 'persen',
    value: 15,
    minSpend: 100000,
    validUntil: new Date(Date.now() + 90 * 24 * 60 * 60 * 1000).toISOString().slice(0, 10),
    usageLimit: 100,
    target: 'Semua',
    isActive: true,
  }
  showModal.value = true
}

function openEditModal(vch: VoucherData) {
  isEditing.value = true
  editingVoucherId.value = vch.id
  let formattedDate = '2026-12-31'
  if (vch.validUntil) {
    try {
      const d = new Date(vch.validUntil)
      if (!isNaN(d.getTime())) {
        formattedDate = d.toISOString().slice(0, 10)
      }
    } catch {}
  }

  voucherForm.value = {
    code: vch.code,
    type: (vch.type === 'nominal' || vch.type === 'fixed') ? 'nominal' : 'persen',
    value: vch.value || 0,
    minSpend: vch.minSpend || 0,
    validUntil: formattedDate,
    usageLimit: vch.usageLimit || 100,
    target: vch.target || vch.targetScope || 'Semua',
    isActive: vch.isActive !== false,
  }
  showModal.value = true
}

async function toggleVoucherActive(vch: VoucherData) {
  const nextStatus = vch.isActive === false ? true : false
  try {
    vch.isActive = nextStatus
    await updateDiscount(vch.id, { isActive: nextStatus })
    toast.success(`Voucher ${vch.code} sekarang ${nextStatus ? 'AKTIF' : 'NONAKTIF'}.`, 'Status Voucher')
  } catch (e) {
    vch.isActive = !nextStatus
    toast.error('Gagal memperbarui status voucher.', 'Error')
  }
}

async function deleteVoucher(vch: VoucherData) {
  const ok = await confirmModalRef.value?.show({
    title: 'Hapus Voucher Diskon',
    message: `Apakah Anda yakin ingin menghapus voucher "${vch.code}"? Pelanggan tidak akan bisa menggunakan kode ini lagi.`,
    confirmText: 'Ya, Hapus Voucher',
    variant: 'danger',
  })
  if (ok) {
    const success = await apiDeleteDiscount(vch.id)
    if (success) {
      vouchers.value = vouchers.value.filter(item => item.id !== vch.id)
      toast.success(`Voucher ${vch.code} berhasil dihapus.`, 'Voucher Dihapus')
    } else {
      toast.error('Gagal menghapus voucher.', 'Error')
    }
  }
}

async function handleSaveVoucher() {
  isSubmitting.value = true
  try {
    const payload = {
      code: voucherForm.value.code.toUpperCase().trim(),
      type: voucherForm.value.type,
      value: voucherForm.value.value,
      minSpend: voucherForm.value.minSpend,
      validUntil: voucherForm.value.validUntil,
      usageLimit: voucherForm.value.usageLimit,
      target: voucherForm.value.target,
      isActive: voucherForm.value.isActive,
    }

    if (isEditing.value && editingVoucherId.value) {
      const updated = await updateDiscount(editingVoucherId.value, payload)
      if (updated) {
        const idx = vouchers.value.findIndex(v => v.id === editingVoucherId.value)
        if (idx !== -1) {
          vouchers.value[idx] = { ...vouchers.value[idx], ...updated }
        }
        toast.success(`Voucher ${payload.code} berhasil diperbarui!`, 'Voucher Disimpan')
        showModal.value = false
        await loadVouchers()
      }
    } else {
      const created = await saveDiscount(payload)
      if (created) {
        vouchers.value.unshift(created)
        toast.success(`Voucher ${created.code} berhasil diterbitkan ke database!`, 'Voucher Dibuat')
        showModal.value = false
        await loadVouchers()
      }
    }
  } catch (e) {
    toast.error('Gagal menyimpan voucher diskon.', 'Error')
  } finally {
    isSubmitting.value = false
  }
}

useHead({ title: 'Admin Diskon & Promo — Saputra Rajut' })
</script>
