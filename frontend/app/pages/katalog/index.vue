<template>
  <div class="py-8 md:py-12 max-w-[1280px] mx-auto px-4 md:px-8">
    <!-- Page Header Title -->
    <div class="mb-8 border-b border-outline pb-6">
      <h1 class="font-display font-bold text-3xl md:text-4xl text-primary">
        Katalog Produk Rajut
      </h1>
      <p class="text-xs sm:text-sm text-on-surface-variant mt-1">
        Koleksi lengkap pakaian dan busana rajutan benang alami grade A produksi lokal Bandung.
      </p>
    </div>

    <!-- Main Layout: Sidebar Filters + Products -->
    <div class="grid grid-cols-1 lg:grid-cols-4 gap-8">
      <!-- Desktop Sidebar Filter (Hidden on Mobile) -->
      <aside class="hidden lg:block lg:col-span-1 space-y-6 bg-surface-container-lowest p-6 rounded-lg border border-outline lg:sticky lg:top-24 h-fit shadow-subtle">
        <div class="flex items-center justify-between border-b border-outline-variant pb-3">
          <div class="flex items-center gap-2">
            <SlidersHorizontal class="w-4 h-4 text-primary" />
            <h2 class="font-bold text-xs uppercase tracking-wider text-on-surface">Filter Produk</h2>
          </div>
        </div>

        <!-- Filter 1: Kategori -->
        <div>
          <h3 class="font-semibold text-xs uppercase tracking-wider text-on-surface mb-3">Kategori</h3>
          <div class="space-y-2">
            <label
              v-for="cat in categories"
              :key="cat.slug"
              class="flex items-center gap-2 text-xs sm:text-sm text-on-surface-variant cursor-pointer hover:text-on-surface"
            >
              <input
                v-model="selectedCategories"
                type="checkbox"
                :value="cat.slug"
                class="rounded text-primary focus:ring-primary cursor-pointer"
              />
              <span>{{ cat.label }}</span>
            </label>
          </div>
        </div>

        <!-- Filter 2: Warna Swatches -->
        <div>
          <h3 class="font-semibold text-xs uppercase tracking-wider text-on-surface mb-3">Pilihan Warna</h3>
          <div class="flex flex-wrap gap-2">
            <button
              v-for="color in colorOptions"
              :key="color.name"
              type="button"
              :title="color.name"
              :class="[
                'w-7 h-7 rounded-full border-2 transition-all flex items-center justify-center cursor-pointer',
                selectedColor === color.name ? 'border-primary scale-110 shadow-subtle ring-2 ring-primary/40' : 'border-outline hover:scale-105'
              ]"
              :style="{ backgroundColor: color.hex }"
              @click="selectedColor = selectedColor === color.name ? '' : color.name"
            >
              <span v-if="selectedColor === color.name" class="w-2 h-2 rounded-full bg-primary" />
            </button>
          </div>
          <span v-if="selectedColor" class="text-xs text-primary font-bold mt-2 inline-block">
            Terpilih: {{ selectedColor }}
          </span>
        </div>

        <!-- Filter 3: Ukuran Buttons -->
        <div>
          <h3 class="font-semibold text-xs uppercase tracking-wider text-on-surface mb-3">Ukuran</h3>
          <div class="grid grid-cols-4 gap-2">
            <button
              v-for="size in sizeOptions"
              :key="size"
              type="button"
              :class="[
                'py-1.5 text-xs font-semibold rounded-md border transition-colors cursor-pointer',
                selectedSize === size ? 'bg-primary text-on-primary border-primary font-bold shadow-subtle' : 'bg-surface-container-low text-on-surface-variant border-outline hover:bg-surface-container'
              ]"
              @click="selectedSize = selectedSize === size ? '' : size"
            >
              {{ size }}
            </button>
          </div>
        </div>

        <!-- Reset Button -->
        <AppButton variant="outline" size="sm" block @click="resetFilters">
          <template #icon-left>
            <RotateCcw class="w-3.5 h-3.5 mr-1" />
          </template>
          Reset Filter
        </AppButton>
      </aside>

      <!-- Mobile Filter Slide-Over Drawer -->
      <Teleport to="body">
        <div
          v-if="isMobileFilterOpen"
          class="lg:hidden fixed inset-0 z-[9999] bg-black/70 backdrop-blur-sm flex justify-end animate-fade-in"
          @click.self="isMobileFilterOpen = false"
        >
          <div class="w-4/5 max-w-xs bg-[#FBF9F4] h-full p-6 space-y-6 overflow-y-auto shadow-2xl border-l border-outline z-[10000]">
            <div class="flex items-center justify-between border-b border-outline pb-3">
              <div class="flex items-center gap-2">
                <SlidersHorizontal class="w-4 h-4 text-primary" />
                <h2 class="font-bold text-xs uppercase tracking-wider text-on-surface">Filter Katalog</h2>
              </div>
              <button
                type="button"
                class="w-7 h-7 rounded-full bg-surface-container text-on-surface font-bold flex items-center justify-center cursor-pointer"
                @click="isMobileFilterOpen = false"
              >
                &times;
              </button>
            </div>

            <!-- Filter 1: Kategori -->
            <div>
              <h3 class="font-semibold text-xs uppercase tracking-wider text-on-surface mb-3">Kategori</h3>
              <div class="space-y-2">
                <label
                  v-for="cat in categories"
                  :key="cat.slug"
                  class="flex items-center gap-2 text-xs sm:text-sm text-on-surface-variant cursor-pointer hover:text-on-surface"
                >
                  <input
                    v-model="selectedCategories"
                    type="checkbox"
                    :value="cat.slug"
                    class="rounded text-primary focus:ring-primary cursor-pointer"
                  />
                  <span>{{ cat.label }}</span>
                </label>
              </div>
            </div>

            <!-- Filter 2: Warna Swatches -->
            <div>
              <h3 class="font-semibold text-xs uppercase tracking-wider text-on-surface mb-3">Pilihan Warna</h3>
              <div class="flex flex-wrap gap-2">
                <button
                  v-for="color in colorOptions"
                  :key="color.name"
                  type="button"
                  :title="color.name"
                  :class="[
                    'w-7 h-7 rounded-full border-2 transition-all flex items-center justify-center cursor-pointer',
                    selectedColor === color.name ? 'border-primary scale-110 shadow-subtle ring-2 ring-primary/40' : 'border-outline hover:scale-105'
                  ]"
                  :style="{ backgroundColor: color.hex }"
                  @click="selectedColor = selectedColor === color.name ? '' : color.name"
                >
                  <span v-if="selectedColor === color.name" class="w-2 h-2 rounded-full bg-primary" />
                </button>
              </div>
            </div>

            <!-- Filter 3: Ukuran Buttons -->
            <div>
              <h3 class="font-semibold text-xs uppercase tracking-wider text-on-surface mb-3">Ukuran</h3>
              <div class="grid grid-cols-4 gap-2">
                <button
                  v-for="size in sizeOptions"
                  :key="size"
                  type="button"
                  :class="[
                    'py-1.5 text-xs font-semibold rounded-md border transition-colors cursor-pointer',
                    selectedSize === size ? 'bg-primary text-on-primary border-primary font-bold shadow-subtle' : 'bg-surface-container-low text-on-surface-variant border-outline hover:bg-surface-container'
                  ]"
                  @click="selectedSize = selectedSize === size ? '' : size"
                >
                  {{ size }}
                </button>
              </div>
            </div>

            <div class="pt-4 space-y-2 border-t border-outline">
              <AppButton variant="primary" size="sm" block @click="isMobileFilterOpen = false">
                Terapkan Filter
              </AppButton>
              <AppButton variant="outline" size="sm" block @click="resetFilters">
                Reset Filter
              </AppButton>
            </div>
          </div>
        </div>
      </Teleport>

      <!-- Right Column: Results & Grid -->
      <main class="lg:col-span-3 space-y-6">
        <!-- Top Control Bar -->
        <div class="flex flex-wrap items-center justify-between gap-4 bg-surface-container-low p-4 rounded-lg border border-outline">
          <div class="flex items-center gap-3">
            <button
              type="button"
              class="lg:hidden px-3 py-1.5 bg-surface text-xs font-bold border border-outline rounded-md flex items-center gap-1.5 cursor-pointer"
              @click="isMobileFilterOpen = true"
            >
              <Filter class="w-3.5 h-3.5" />
              <span>Filter ({{ activeFilterCount }})</span>
            </button>
            <span class="text-xs text-on-surface-variant font-mono">
              Menampilkan <strong>{{ displayRangeStart }}–{{ displayRangeEnd }}</strong> dari <strong>{{ totalFiltered }}</strong> produk
            </span>
          </div>

          <!-- Sort Dropdown -->
          <div class="flex items-center gap-2">
            <label class="text-xs font-bold uppercase tracking-wider text-on-surface-variant">Urutkan:</label>
            <select v-model="sortOption" class="input-field text-xs h-9 py-0 w-44 bg-surface-container-lowest cursor-pointer">
              <option value="newest">Terbaru</option>
              <option value="price-asc">Harga Terendah</option>
              <option value="price-desc">Harga Tertinggi</option>
              <option value="popular">Terlaris</option>
            </select>
          </div>
        </div>

        <!-- Product Grid -->
        <div v-if="paginatedProducts.length > 0">
          <div class="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 gap-6 animate-fade-in">
            <ProductCard
              v-for="prod in paginatedProducts"
              :key="prod.id"
              :product="prod"
              class="card-hover-lift"
              @quick-add="handleQuickAdd"
            />
          </div>
        </div>

        <!-- Custom Empty State -->
        <div v-else class="py-16 text-center bg-surface-container-low rounded-lg border border-outline p-8 space-y-4 shadow-subtle">
          <div class="w-14 h-14 rounded-full bg-surface-container-high text-on-surface-variant/50 mx-auto flex items-center justify-center">
            <Search class="w-7 h-7" />
          </div>
          <h3 class="font-display font-bold text-xl text-primary">Tidak Ada Produk Sesuai Filter</h3>
          <p class="text-xs text-on-surface-variant max-w-md mx-auto leading-relaxed">
            Maaf, kami tidak menemukan produk yang cocok dengan kombinasi filter kategori, warna, atau ukuran yang Anda pilih.
          </p>
          <div class="pt-2">
            <AppButton variant="outline" size="sm" @click="resetFilters">
              Reset Filter &amp; Lihat Semua Produk
            </AppButton>
          </div>
        </div>

        <!-- Pagination -->
        <div v-if="totalPages > 1" class="pt-8 flex justify-center">
          <AppPagination
            :current-page="currentPage"
            :total-items="totalFiltered"
            :items-per-page="itemsPerPage"
            @change="page => currentPage = page"
          />
        </div>
      </main>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { useProducts } from '~/composables/useProducts'
import { useCartStore } from '~/stores/cart'
import { useToast } from '~/composables/useToast'
import type { Product } from '~/types'
import ProductCard from '~/components/product/ProductCard.vue'
import AppPagination from '~/components/ui/AppPagination.vue'
import AppButton from '~/components/ui/AppButton.vue'
import { SlidersHorizontal, RotateCcw, Filter, Search } from 'lucide-vue-next'

const route = useRoute()
const cartStore = useCartStore()
const toast = useToast()
const { products, loadProducts, categories, loadCategories } = useProducts()

const isMobileFilterOpen = ref(false)
const selectedCategories = ref<string[]>([])
const selectedColor = ref('')
const selectedSize = ref('')
const sortOption = ref('newest')
const currentPage = ref(1)
const itemsPerPage = 6

const colorOptions = [
  { name: 'Krem Alami', hex: '#EBE5D8' },
  { name: 'Sage Green', hex: '#7D8471' },
  { name: 'Terracotta', hex: '#8E3B2E' },
  { name: 'Charcoal', hex: '#2B2B2B' },
  { name: 'Navy', hex: '#1B2A41' },
  { name: 'Oatmeal', hex: '#D6C7A1' }
]

const sizeOptions = ['S', 'M', 'L', 'XL', 'All Size']

onMounted(async () => {
  await Promise.all([
    loadProducts({ limit: 100 }),
    loadCategories()
  ])

  if (route.query.kategori) {
    const cat = String(route.query.kategori)
    if (cat && !selectedCategories.value.includes(cat)) {
      selectedCategories.value.push(cat)
    }
  }
})

watch(() => route.query.kategori, (newCat) => {
  if (newCat) {
    const cat = String(newCat)
    if (!selectedCategories.value.includes(cat)) {
      selectedCategories.value = [cat]
    }
  }
})

const activeFilterCount = computed(() => {
  let count = selectedCategories.value.length
  if (selectedColor.value) count++
  if (selectedSize.value) count++
  return count
})

const filteredProducts = computed(() => {
  let result = [...products.value]

  if (selectedCategories.value.length > 0) {
    result = result.filter(p => selectedCategories.value.includes(p.category))
  }

  if (selectedColor.value) {
    result = result.filter(p => p.color && p.color.toLowerCase().includes(selectedColor.value.toLowerCase()))
  }

  if (selectedSize.value) {
    result = result.filter(p => p.sizes && (p.sizes.includes(selectedSize.value) || p.sizes.includes('All Size')))
  }

  if (sortOption.value === 'price-asc') {
    result.sort((a, b) => a.price - b.price)
  } else if (sortOption.value === 'price-desc') {
    result.sort((a, b) => b.price - a.price)
  } else if (sortOption.value === 'popular') {
    result.sort((a, b) => (b.isBestSeller ? 1 : 0) - (a.isBestSeller ? 1 : 0))
  } else {
    result.sort((a, b) => (b.isNew ? 1 : 0) - (a.isNew ? 1 : 0))
  }

  return result
})

const totalFiltered = computed(() => filteredProducts.value.length)
const totalPages = computed(() => Math.ceil(totalFiltered.value / itemsPerPage) || 1)

const paginatedProducts = computed(() => {
  const start = (currentPage.value - 1) * itemsPerPage
  return filteredProducts.value.slice(start, start + itemsPerPage)
})

const displayRangeStart = computed(() => {
  if (totalFiltered.value === 0) return 0
  return (currentPage.value - 1) * itemsPerPage + 1
})

const displayRangeEnd = computed(() => {
  return Math.min(currentPage.value * itemsPerPage, totalFiltered.value)
})

function resetFilters() {
  selectedCategories.value = []
  selectedColor.value = ''
  selectedSize.value = ''
  sortOption.value = 'newest'
  currentPage.value = 1
}

function handleQuickAdd(product: Product) {
  cartStore.addItem(product, product.sizes?.[0] || 'All Size', 1, product.color || 'Standar')
  toast.success(`"${product.title}" berhasil ditambahkan ke keranjang!`)
}

useHead({
  title: 'Katalog Busana Rajut | Saputra Rajut',
  meta: [
    {
      name: 'description',
      content: 'Jelajahi koleksi busana rajut premium buatan lokal Bandung. Cardigan, sweater, vest rajut dengan benang berkualitas.'
    }
  ]
})
</script>