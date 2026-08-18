<template>
  <div class="space-y-8">
    <!-- Header -->
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
      <div>
        <h1 class="font-display font-bold text-2xl sm:text-3xl text-primary">Katalog Produk</h1>
        <p class="text-xs sm:text-sm text-on-surface-variant mt-1">Kelola daftar pakaian rajut, varian warna, ukuran, dan stok gudang.</p>
      </div>

      <AppButton to="/rahasia-admin/products/new" variant="primary" size="sm">
        <template #icon-left>
          <Plus class="w-3.5 h-3.5 mr-1" />
        </template>
        Tambah Produk Baru
      </AppButton>
    </div>

    <!-- Search/Filter Controls -->
    <div class="bg-surface-container-lowest border border-outline rounded-lg p-4 flex flex-wrap items-center justify-between gap-4 shadow-subtle">
      <div class="flex flex-wrap items-center gap-3 flex-1">
        <div class="relative w-64">
          <Search class="w-4 h-4 text-on-surface-variant/70 absolute left-3 top-3" />
          <input
            v-model="searchQuery"
            type="text"
            placeholder="Cari nama produk / SKU..."
            class="input-field text-xs pl-9 bg-surface-container-low"
          />
        </div>

        <select v-model="categoryFilter" class="input-field text-xs w-44 bg-surface-container-low cursor-pointer">
          <option value="">Semua Kategori</option>
          <option value="baju">Baju & Sweater</option>
          <option value="celana">Celana Rajut</option>
          <option value="rok">Rok Rajut</option>
          <option value="aksesoris">Cardigan & Aksesoris</option>
        </select>
      </div>

      <div class="flex items-center gap-2">
        <span class="text-xs text-on-surface-variant font-mono">Total {{ filteredProducts.length }} Produk</span>
      </div>
    </div>

    <!-- Bulk Action Floating Bar when items selected -->
    <div
      v-if="selectedIds.length > 0"
      class="bg-primary text-on-primary p-3 rounded-lg flex items-center justify-between shadow-ambient animate-fade-in text-xs"
    >
      <span class="font-bold">{{ selectedIds.length }} produk dipilih</span>
      <div class="flex items-center gap-3">
        <button
          type="button"
          class="px-3 py-1.5 bg-white/10 hover:bg-white/20 rounded font-semibold text-white transition-colors cursor-pointer"
          @click="handleBulkAddStock"
        >
          + Tambah Stok (+10)
        </button>
        <button
          type="button"
          class="px-3 py-1.5 bg-error hover:bg-error/90 rounded font-semibold text-white transition-colors cursor-pointer"
          @click="handleBulkDelete"
        >
          Hapus Massal
        </button>
      </div>
    </div>

    <!-- Products Table & Skeleton Loader -->
    <div class="bg-surface-container-lowest border border-outline rounded-lg shadow-subtle overflow-hidden space-y-4">
      <div v-if="productStore.isLoading" class="p-6 space-y-3">
        <AppSkeleton v-for="i in 6" :key="i" height="48px" className="w-full rounded" />
      </div>

      <div v-else-if="filteredProducts.length > 0" class="overflow-x-auto">
        <table class="w-full text-left text-xs">
          <thead>
            <tr class="bg-surface-container-low text-on-surface-variant font-bold uppercase border-b border-outline">
              <th class="p-3.5 w-10 text-center">
                <input
                  type="checkbox"
                  :checked="isAllSelected"
                  class="rounded text-primary cursor-pointer"
                  @change="toggleSelectAll"
                />
              </th>
              <th class="p-3.5">Produk & SKU</th>
              <th class="p-3.5">Kategori</th>
              <th class="p-3.5 text-center">Stok Gudang</th>
              <th class="p-3.5 text-right">Harga (Rp)</th>
              <th class="p-3.5 text-center">Status</th>
              <th class="p-3.5 text-right">Aksi</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-outline-variant/40">
            <tr v-for="prod in paginatedProducts" :key="prod.id" class="hover:bg-surface-container-low/60 transition-colors">
              <td class="p-3.5 text-center">
                <input
                  v-model="selectedIds"
                  type="checkbox"
                  :value="prod.id"
                  class="rounded text-primary cursor-pointer"
                />
              </td>
              <td class="p-3.5">
                <div class="flex items-center gap-3">
                  <NuxtImg :src="prod.images[0]" class="w-10 h-12 object-cover rounded bg-surface-container-low flex-shrink-0" />
                  <div class="min-w-0">
                    <p class="font-bold text-on-surface text-sm truncate">{{ prod.title }}</p>
                    <span class="text-[10px] text-on-surface-variant font-mono">SKU: {{ prod.sku || 'SR-KNIT-001' }}</span>
                  </div>
                </div>
              </td>
              <td class="p-3.5">
                <span class="px-2.5 py-0.5 bg-surface-container text-on-surface font-semibold text-[10px] uppercase rounded border border-outline-variant">
                  {{ prod.categoryLabel || prod.category }}
                </span>
              </td>
              <td class="p-3.5 text-center font-mono font-bold">
                <span
                  :class="[
                    'px-2 py-0.5 rounded text-[11px] font-mono inline-flex items-center gap-1',
                    prod.stock <= 5 ? 'bg-error-subtle text-error font-bold border border-error/30' : 'text-on-surface'
                  ]"
                >
                  <span>{{ prod.stock }} pcs</span>
                  <span v-if="prod.stock <= 5" class="text-[10px] font-bold uppercase tracking-wider">(Menipis)</span>
                </span>
              </td>
              <td class="p-3.5 text-right font-mono-price text-sm text-primary font-bold">
                {{ formatRupiah(prod.price) }}
              </td>
              <td class="p-3.5 text-center">
                <StatusPill :status="(prod as any).isDraft ? 'draf' : 'aktif'" />
              </td>
              <td class="p-3.5 text-right space-x-2">
                <NuxtLink :to="`/rahasia-admin/products/${prod.id}/edit`" class="text-xs font-bold text-primary hover:underline">
                  Edit
                </NuxtLink>
                <button type="button" class="text-xs text-error hover:underline cursor-pointer" @click="confirmDelete(prod)">
                  Hapus
                </button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- Empty State -->
      <div v-else class="p-12 text-center text-on-surface-variant space-y-2">
        <p class="font-display font-bold text-lg text-on-surface">Tidak Ada Produk Ditemukan</p>
        <p class="text-xs">Coba ubah kata kunci pencarian atau filter kategori Anda.</p>
      </div>

      <!-- Pagination -->
      <div v-if="totalPages > 1" class="p-4 border-t border-outline flex justify-center">
        <AppPagination
          :current-page="currentPage"
          :total-items="filteredProducts.length"
          :items-per-page="itemsPerPage"
          @change="page => currentPage = page"
        />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { useProductStore } from '~/stores/products'
import { useToast } from '~/composables/useToast'
import { formatRupiah } from '~/utils/pricing'
import AppSkeleton from '~/components/ui/AppSkeleton.vue'
import StatusPill from '~/components/ui/StatusPill.vue'
import AppPagination from '~/components/ui/AppPagination.vue'
import { Plus, Search } from 'lucide-vue-next'

definePageMeta({ layout: 'admin' })

const route = useRoute()
const productStore = useProductStore()
const toast = useToast()

const searchQuery = ref('')
const categoryFilter = ref('')
const selectedIds = ref<string[]>([])
const currentPage = ref(1)
const itemsPerPage = 10

onMounted(() => {
  productStore.fetchProducts()
  if (route.query.filter === 'low-stock') {
    searchQuery.value = ''
  }
})

const filteredProducts = computed(() => {
  let list = productStore.products

  if (route.query.filter === 'low-stock') {
    list = list.filter(p => p.stock <= 5)
  }

  if (searchQuery.value.trim()) {
    const q = searchQuery.value.toLowerCase()
    list = list.filter(p =>
      p.title.toLowerCase().includes(q) ||
      (p.sku && p.sku.toLowerCase().includes(q))
    )
  }

  if (categoryFilter.value) {
    list = list.filter(p => p.category === categoryFilter.value)
  }

  return list
})

const totalPages = computed(() => Math.ceil(filteredProducts.value.length / itemsPerPage))
const paginatedProducts = computed(() => {
  const start = (currentPage.value - 1) * itemsPerPage
  return filteredProducts.value.slice(start, start + itemsPerPage)
})

const isAllSelected = computed(() => {
  return paginatedProducts.value.length > 0 &&
    paginatedProducts.value.every(p => selectedIds.value.includes(p.id))
})

function toggleSelectAll(e: Event) {
  const target = e.target as HTMLInputElement
  if (target.checked) {
    const ids = paginatedProducts.value.map(p => p.id)
    selectedIds.value = Array.from(new Set([...selectedIds.value, ...ids]))
  } else {
    const currentIds = paginatedProducts.value.map(p => p.id)
    selectedIds.value = selectedIds.value.filter(id => !currentIds.includes(id))
  }
}

async function confirmDelete(prod: any) {
  if (confirm(`Yakin ingin menghapus produk "${prod.title}" dari katalog gudang?`)) {
    await productStore.deleteProduct(prod.id)
    toast.success(`Produk "${prod.title}" berhasil dihapus.`, 'Produk Dihapus')
  }
}

async function handleBulkDelete() {
  if (confirm(`Yakin ingin menghapus ${selectedIds.value.length} produk terpilih?`)) {
    await productStore.bulkDelete(selectedIds.value)
    toast.success(`${selectedIds.value.length} produk berhasil dihapus massal.`, 'Hapus Massal')
    selectedIds.value = []
  }
}

async function handleBulkAddStock() {
  await productStore.bulkUpdateStock(selectedIds.value, 10)
  toast.success(`Stok +10 pcs ditambahkan ke ${selectedIds.value.length} produk.`, 'Update Stok')
}

watch([searchQuery, categoryFilter], () => {
  currentPage.value = 1
})

useHead({ title: 'Admin Katalog Produk — Saputra Rajut' })
</script>
