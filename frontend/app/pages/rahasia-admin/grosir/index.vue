<template>
  <div class="space-y-8">
    <!-- Header -->
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4 border-b border-outline pb-4">
      <div>
        <h1 class="font-display font-bold text-2xl sm:text-3xl text-primary">Kelola Paket Grosir &amp; Tiering</h1>
        <p class="text-xs sm:text-sm text-on-surface-variant mt-1">Konfigurasi batas minimal order, diskon per unit pcs, dan kelayakan produk mix &amp; match.</p>
      </div>

      <AppButton variant="primary" size="md" :loading="isSaving" @click="saveChanges">
        <template #icon-left>
          <Save class="w-4 h-4 mr-1.5" />
        </template>
        Simpan Perubahan
      </AppButton>
    </div>

    <!-- Section 1: Definisi Tier Harga -->
    <div class="space-y-4">
      <div class="flex items-center justify-between">
        <h2 class="font-display font-bold text-lg sm:text-xl text-primary">1. Definisi Tier Harga Paket</h2>
        <span class="text-xs font-mono text-on-surface-variant">{{ tiers.length }} Tier Terdaftar</span>
      </div>

      <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-5">
        <!-- Tier Cards -->
        <div
          v-for="tier in tiers"
          :key="tier.id"
          class="bg-surface-container-lowest border border-outline rounded-lg p-5 shadow-subtle space-y-4 relative card-hover-lift"
        >
          <div class="flex items-center justify-between">
            <h3 class="font-display font-bold text-base text-primary">{{ tier.name }}</h3>
            <!-- Active Toggle -->
            <label class="relative inline-flex items-center cursor-pointer">
              <input type="checkbox" v-model="tier.isActive" class="sr-only peer" />
              <div class="w-9 h-5 bg-surface-container-highest peer-focus:outline-none rounded-full peer peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-outline after:border after:rounded-full after:h-4 after:w-4 after:transition-all peer-checked:bg-primary"></div>
            </label>
          </div>

          <div class="space-y-3 text-xs">
            <div>
              <label class="input-label">Minimal Order (pcs) *</label>
              <input v-model.number="tier.minQty" type="number" class="input-field font-mono bg-surface-container-low" />
            </div>

            <div>
              <label class="input-label">Harga Grosir Per Pcs (Rp) *</label>
              <input v-model.number="tier.pricePerPcs" type="number" class="input-field font-mono bg-surface-container-low" />
            </div>

            <div class="pt-1">
              <span class="text-[11px] font-mono text-secondary font-bold inline-block px-2 py-0.5 bg-secondary-subtle rounded border border-secondary/20">
                Diskon: ~{{ tier.discountVsRetailPercent || tier.discountPct || 25 }}% vs Eceran
              </span>
            </div>
          </div>
        </div>

        <!-- Ghost Card: Tambah Tier Baru -->
        <button
          type="button"
          class="border-2 border-dashed border-outline hover:border-primary rounded-lg p-6 flex flex-col items-center justify-center text-center space-y-2 bg-surface-container-low/40 hover:bg-surface-container-low transition-colors cursor-pointer"
          @click="addTier"
        >
          <span class="w-10 h-10 rounded-full bg-primary-subtle text-primary flex items-center justify-center font-bold text-xl">
            <Plus class="w-5 h-5" />
          </span>
          <span class="font-bold text-xs text-primary">Tambah Tier Baru</span>
        </button>
      </div>
    </div>

    <!-- Section 2: Kelayakan Mix & Match Panel -->
    <div class="bg-surface-container-lowest border border-outline rounded-lg p-6 shadow-subtle space-y-6">
      <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4 border-b border-outline pb-4">
        <div>
          <h2 class="font-display font-bold text-lg sm:text-xl text-primary">2. Kelayakan Produk Mix &amp; Match</h2>
          <p class="text-xs text-on-surface-variant">Pilih produk yang diizinkan untuk dikombinasikan pembeli dalam Custom Package Builder.</p>
        </div>

        <div class="relative w-64">
          <Search class="w-4 h-4 text-on-surface-variant/70 absolute left-3 top-3" />
          <input
            v-model="searchQuery"
            type="text"
            placeholder="Cari produk mix & match..."
            class="input-field text-xs pl-9 bg-surface-container-low"
          />
        </div>
      </div>

      <!-- Product List with Checkboxes -->
      <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
        <label
          v-for="p in filteredProducts"
          :key="p.id"
          :class="[
            'p-3.5 rounded-lg border flex items-center justify-between cursor-pointer transition-all',
            selectedProductIds.includes(p.id) ? 'bg-primary-subtle/50 border-primary shadow-subtle' : 'bg-surface-container-low border-outline-variant hover:border-outline'
          ]"
        >
          <div class="flex items-center gap-3">
            <input
              type="checkbox"
              :value="p.id"
              v-model="selectedProductIds"
              class="rounded text-primary focus:ring-primary cursor-pointer"
            />
            <NuxtImg :src="p.images[0]" class="w-10 h-12 object-cover rounded bg-white flex-shrink-0" />
            <div class="min-w-0">
              <p class="font-bold text-xs text-on-surface truncate">{{ p.title }}</p>
              <span class="text-[10px] text-on-surface-variant font-mono">SKU: {{ p.sku || 'SR-KNIT-001' }}</span>
            </div>
          </div>
          <span class="font-mono-price text-xs font-bold text-primary">{{ formatRupiah(p.price) }}</span>
        </label>
      </div>

      <!-- Counter Footer -->
      <div class="pt-4 border-t border-outline flex items-center justify-between text-xs font-mono text-on-surface-variant">
        <span>Counter: <strong class="text-primary font-bold">{{ selectedProductIds.length }} dari {{ products.length }} produk dipilih</strong></span>
        <button type="button" class="text-xs text-primary font-bold hover:underline cursor-pointer" @click="selectAll">
          Pilih Semua Produk
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { fetchProducts, fetchWholesaleTiers, updateWholesaleTier, updateWholesaleEligibleProducts } from '~/services/api'
import { useToast } from '~/composables/useToast'
import { formatRupiah, DEFAULT_WHOLESALE_TIERS } from '~/utils/pricing'
import type { Product, WholesaleTier } from '~/types'
import { Save, Plus, Search } from 'lucide-vue-next'

definePageMeta({ layout: 'admin' })

const toast = useToast()
const searchQuery = ref('')
const isSaving = ref(false)
const products = ref<Product[]>([])

const tiers = ref<WholesaleTier[]>(DEFAULT_WHOLESALE_TIERS.map(t => ({
  ...t,
  pricePerUnit: t.pricePerUnit || t.pricePerPcs || 0,
  pricePerPcs: t.pricePerPcs || t.pricePerUnit || 0,
  discountPct: t.discountPct || t.discountVsRetailPercent || 0,
  discountVsRetailPercent: t.discountVsRetailPercent || t.discountPct || 0,
  isActive: t.isActive ?? t.active ?? true,
})))
const selectedProductIds = ref<string[]>([])

onMounted(async () => {
  const [tierRes, prodRes] = await Promise.all([
    fetchWholesaleTiers(),
    fetchProducts({ limit: 100 }),
  ])
  if (tierRes && tierRes.length > 0) {
    tiers.value = tierRes
  }
  if (prodRes && prodRes.data.length > 0) {
    products.value = prodRes.data
    selectedProductIds.value = prodRes.data.map(p => p.id)
  }
})

const filteredProducts = computed(() => {
  return products.value.filter(p => p.title.toLowerCase().includes(searchQuery.value.toLowerCase()))
})

function addTier() {
  tiers.value.push({
    id: `tier-${Date.now()}`,
    name: '4 Lusin (48 pcs)',
    minQty: 48,
    minQtyDozen: 4,
    pricePerPiece: 'Rp 60.000',
    pricePerUnit: 60000,
    pricePerPcs: 60000,
    discountPct: 35,
    discountVsRetailPercent: 35,
    isActive: true,
    active: true,
  })
}

function selectAll() {
  selectedProductIds.value = products.value.map(p => p.id)
}

async function saveChanges() {
  isSaving.value = true
  try {
    for (const t of tiers.value) {
      await updateWholesaleTier(t.id, t)
      await updateWholesaleEligibleProducts(t.id, selectedProductIds.value)
    }
    toast.success('Pengaturan Tier Paket Grosir & Kelayakan Mix & Match berhasil disimpan!', 'Tersimpan')
  } catch (e) {
    toast.error('Gagal memperbarui konfigurasi grosir.', 'Error')
  } finally {
    isSaving.value = false
  }
}

useHead({ title: 'Admin Kelola Paket Grosir — Saputra Rajut' })
</script>

