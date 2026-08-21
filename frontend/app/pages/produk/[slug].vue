<template>
  <div class="py-8 md:py-12 max-w-[1280px] mx-auto px-4 md:px-8">
    <div v-if="isLoading" class="grid grid-cols-1 md:grid-cols-2 gap-8 lg:gap-12">
      <AppSkeleton height="500px" className="w-full rounded-lg" />
      <div class="space-y-4">
        <AppSkeleton height="32px" className="w-3/4 rounded" />
        <AppSkeleton height="24px" className="w-1/3 rounded" />
        <AppSkeleton height="120px" className="w-full rounded" />
      </div>
    </div>

    <div v-else-if="!product" class="py-20 text-center space-y-4">
      <div class="w-16 h-16 rounded-full bg-surface-container mx-auto flex items-center justify-center text-primary">
        <PackageOpen class="w-8 h-8" />
      </div>
      <h1 class="font-display font-bold text-2xl text-primary">Produk Tidak Ditemukan</h1>
      <p class="text-on-surface-variant text-sm max-w-md mx-auto">
        Produk rajut yang Anda cari mungkin telah dinonaktifkan atau dihapus dari katalog.
      </p>
      <NuxtLink to="/katalog" class="inline-block mt-4 text-xs font-bold text-primary hover:underline">
        &larr; Kembali ke Katalog Produk
      </NuxtLink>
    </div>

    <div v-else class="space-y-12">
      <!-- Breadcrumbs -->
      <nav class="flex items-center gap-2 text-xs text-on-surface-variant font-medium">
        <NuxtLink to="/" class="hover:text-primary">Beranda</NuxtLink>
        <span>/</span>
        <NuxtLink to="/katalog" class="hover:text-primary">Katalog</NuxtLink>
        <span>/</span>
        <span class="text-primary font-bold truncate max-w-xs">{{ product.title }}</span>
      </nav>

      <!-- Main Product View: 2 Columns -->
      <div class="grid grid-cols-1 md:grid-cols-2 gap-8 lg:gap-12 items-start">
        <!-- Left: Image Gallery & Carousel -->
        <div class="space-y-4 sticky top-24">
          <!-- Main Display Image -->
          <div class="aspect-[3/4] bg-surface-container-lowest border border-outline rounded-lg overflow-hidden relative shadow-subtle group">
            <img
              v-if="currentDisplayImage"
              :src="currentDisplayImage"
              :alt="product.title"
              class="w-full h-full object-cover transition-transform duration-500 group-hover:scale-105"
            />
            <div v-else class="w-full h-full flex items-center justify-center bg-surface-container text-primary font-bold text-3xl font-display">
              SR
            </div>

            <!-- Badges -->
            <div class="absolute top-3 left-3 flex flex-col gap-1.5 z-10">
              <span v-if="product.isNew" class="px-2.5 py-1 text-[10px] font-mono font-bold uppercase tracking-wider bg-primary text-on-primary rounded shadow-subtle">
                BARU
              </span>
              <span v-if="product.isBestSeller" class="px-2.5 py-1 text-[10px] font-mono font-bold uppercase tracking-wider bg-secondary text-on-secondary rounded shadow-subtle">
                BEST SELLER
              </span>
            </div>
          </div>

          <!-- Thumbnails Row -->
          <div v-if="galleryImages.length > 1" class="flex gap-3 overflow-x-auto pb-2">
            <button
              v-for="(img, idx) in galleryImages"
              :key="idx"
              type="button"
              :class="[
                'w-16 h-20 rounded-md overflow-hidden border-2 flex-shrink-0 transition-all cursor-pointer bg-surface-container-lowest',
                currentDisplayImage === img ? 'border-primary ring-2 ring-primary/40' : 'border-outline hover:border-primary/60 opacity-70 hover:opacity-100'
              ]"
              @click="currentDisplayImage = img"
            >
              <img :src="img" :alt="`Thumbnail ${idx + 1}`" class="w-full h-full object-cover" />
            </button>
          </div>
        </div>

        <!-- Right: Specs, Pricing, Options & Order Actions -->
        <div class="space-y-6">
          <div class="space-y-2 border-b border-outline pb-4">
            <span class="text-xs font-mono font-bold uppercase tracking-wider text-secondary">
              {{ product.categoryLabel || product.category }} &bull; {{ product.gauge || '12 Gauge' }}
            </span>
            <h1 class="font-display font-extrabold text-2xl sm:text-3xl text-primary leading-tight">
              {{ product.title }}
            </h1>
            <p v-if="product.sku" class="text-xs font-mono text-on-surface-variant">
              SKU: {{ product.sku }}
            </p>
          </div>

          <!-- Price & Discounts -->
          <div class="space-y-1">
            <div class="flex items-baseline gap-3">
              <span class="font-mono-price font-bold text-2xl sm:text-3xl text-primary">
                Rp {{ product.price.toLocaleString('id-ID') }}
              </span>
              <span v-if="product.originalPrice" class="font-mono-price text-sm text-on-surface-variant line-through">
                Rp {{ product.originalPrice.toLocaleString('id-ID') }}
              </span>
              <span v-if="product.originalPrice" class="px-2 py-0.5 rounded text-[11px] font-mono font-bold bg-secondary-subtle text-secondary border border-secondary/20">
                -{{ Math.round((1 - product.price / product.originalPrice) * 100) }}%
              </span>
            </div>
            <p class="text-[11px] text-on-surface-variant">Harga eceran resmi &bull; Siap kirim dari Bandung</p>
          </div>

          <!-- Color Variant Selector (with Photos) -->
          <div v-if="availableColorVariants.length > 0" class="space-y-2">
            <p class="font-body text-xs font-bold text-on-surface uppercase tracking-wider">
              Pilihan Warna: <span class="font-semibold text-secondary normal-case">{{ selectedColorName }}</span>
            </p>
            <div class="flex flex-wrap gap-2.5">
              <button
                v-for="cv in availableColorVariants"
                :key="cv.name"
                type="button"
                :class="[
                  'flex items-center gap-2 p-1.5 pr-3 rounded-lg border-2 transition-all cursor-pointer bg-surface-container-lowest',
                  selectedColorName === cv.name ? 'border-primary ring-2 ring-primary/40 font-bold text-primary shadow-subtle' : 'border-outline hover:border-primary/60 text-on-surface-variant'
                ]"
                @click="selectColor(cv)"
              >
                <img
                  v-if="cv.imageUrl"
                  :src="cv.imageUrl"
                  :alt="cv.name"
                  class="w-7 h-7 object-cover rounded bg-surface-container shrink-0 border border-outline-variant"
                />
                <span v-else class="w-3 h-3 rounded-full bg-primary/80 shrink-0" />
                <span class="text-xs">{{ cv.name }}</span>
              </button>
            </div>
          </div>

          <!-- Size Selector -->
          <div class="space-y-2">
            <div class="flex items-center justify-between">
              <p class="font-body text-xs font-bold text-on-surface uppercase tracking-wider">Pilih Ukuran</p>
              <button
                type="button"
                class="text-xs text-secondary font-bold hover:underline cursor-pointer flex items-center gap-1"
                @click="isSizeModalOpen = true"
              >
                <span>&telrec; Panduan Ukuran</span>
              </button>
            </div>
            <div class="flex flex-wrap gap-2">
              <button
                v-for="size in (product.sizes || ['S', 'M', 'L', 'XL'])"
                :key="size"
                type="button"
                :class="[
                  'px-4 py-2 rounded-md border font-body text-xs font-bold transition-all cursor-pointer',
                  selectedSize === size
                    ? 'bg-primary text-on-primary border-primary shadow-subtle'
                    : 'bg-surface-container-low border-outline text-on-surface-variant hover:border-primary hover:text-on-surface'
                ]"
                @click="selectedSize = size"
              >
                {{ size }}
              </button>
            </div>
            <p v-if="!selectedSize && showSizeError" class="font-body text-xs text-error mt-1 font-bold">
              Silakan pilih ukuran terlebih dahulu sebelum menambahkan ke keranjang.
            </p>
          </div>

          <!-- Tier Diskon Grosir / Beli Banyak -->
          <div class="p-3.5 rounded-lg bg-surface-container-low border border-outline space-y-2">
            <div class="flex items-center justify-between text-xs font-bold text-primary">
              <span class="flex items-center gap-1.5">
                <PackageOpen class="w-3.5 h-3.5 text-secondary" />
                <span>Diskon Pembelian Jumlah Banyak (Grosir):</span>
              </span>
              <span class="text-[10px] font-mono text-secondary uppercase font-bold">Otomatis Hemat</span>
            </div>
            <div class="grid grid-cols-3 gap-2 text-center text-xs">
              <div :class="['p-2 rounded border transition-all', quantity < 6 ? 'bg-surface-container-lowest border-primary font-bold shadow-2xs' : 'bg-surface-container/50 border-outline opacity-70']">
                <p class="text-[10px] text-on-surface-variant">1 - 5 Pcs</p>
                <p class="font-bold font-mono text-primary text-xs mt-0.5">Rp {{ product.price.toLocaleString('id-ID') }}</p>
                <span class="text-[9px] text-on-surface-variant font-mono">Harga Normal</span>
              </div>
              <div :class="['p-2 rounded border transition-all', quantity >= 6 && quantity < 12 ? 'bg-surface-container-lowest border-secondary font-bold ring-1 ring-secondary shadow-2xs' : 'bg-surface-container/50 border-outline opacity-70']">
                <p class="text-[10px] text-on-surface-variant">6 - 11 Pcs</p>
                <p class="font-bold font-mono text-secondary text-xs mt-0.5">Rp {{ Math.round(product.price * 0.92).toLocaleString('id-ID') }}</p>
                <span class="text-[9px] text-secondary font-mono font-bold">Diskon 8%</span>
              </div>
              <div :class="['p-2 rounded border transition-all', quantity >= 12 ? 'bg-secondary-subtle border-secondary font-bold ring-1 ring-secondary shadow-2xs' : 'bg-surface-container/50 border-outline opacity-70']">
                <p class="text-[10px] text-on-surface-variant">&ge; 12 Pcs (1 Lusin)</p>
                <p class="font-bold font-mono text-secondary text-xs mt-0.5">Rp {{ Math.round(product.price * 0.8).toLocaleString('id-ID') }}</p>
                <span class="text-[9px] text-secondary font-mono font-bold">Diskon 20%</span>
              </div>
            </div>
          </div>

          <!-- Quantity Selector -->
          <div class="space-y-1.5">
            <p class="font-body text-xs font-bold text-on-surface uppercase tracking-wider">Jumlah Pesanan</p>
            <div class="flex items-center gap-3">
              <div class="flex items-center border border-outline rounded-lg bg-surface-container-low overflow-hidden">
                <button
                  type="button"
                  class="px-3 py-1.5 text-sm font-bold text-on-surface hover:bg-surface-container transition-colors cursor-pointer disabled:opacity-40"
                  :disabled="quantity <= 1"
                  @click="quantity > 1 ? quantity-- : null"
                >
                  -
                </button>
                <input
                  v-model.number="quantity"
                  type="number"
                  min="1"
                  class="w-14 text-center font-mono font-bold text-xs bg-transparent focus:outline-none"
                />
                <button
                  type="button"
                  class="px-3 py-1.5 text-sm font-bold text-on-surface hover:bg-surface-container transition-colors cursor-pointer"
                  @click="quantity++"
                >
                  +
                </button>
              </div>
              <span v-if="quantity >= 12" class="text-[11px] font-mono font-bold text-secondary bg-secondary-subtle px-2 py-0.5 rounded border border-secondary/30">
                🎉 Diskon Grosir Lusinan 20% Aktif
              </span>
              <span v-else-if="quantity >= 6" class="text-[11px] font-mono font-bold text-secondary bg-secondary-subtle px-2 py-0.5 rounded border border-secondary/30">
                ✨ Diskon Grosir 8% Aktif
              </span>
            </div>
          </div>

          <!-- CTAs -->
          <div class="space-y-3 pt-2">
            <AppButton variant="primary" block size="lg" @click="handleAddToCart">
              <template #icon-left>
                <ShoppingBag class="w-4 h-4 mr-1.5" />
              </template>
              + Tambah ke Keranjang Belanja ({{ quantity }} Pcs)
            </AppButton>

            <a
              :href="buildWhatsAppUrl(product, selectedSize || 'M')"
              target="_blank"
              rel="noopener noreferrer"
              class="flex items-center justify-center gap-2 w-full py-3 px-4 bg-surface-container-low border border-outline rounded-md text-xs sm:text-sm font-bold text-success hover:bg-surface-container transition-colors shadow-subtle"
            >
              <BrandIcons name="whatsapp" size="sm" />
              <span>Pesan Cepat via WhatsApp</span>
            </a>

            <!-- Marketplace Links (Shopee & TikTok Shop) -->
            <div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5 pt-1">
              <a
                :href="shopeeLink"
                target="_blank"
                rel="noopener noreferrer"
                class="flex items-center justify-center gap-2 py-2.5 px-3 rounded-md text-xs font-bold bg-[#EE4D2D]/10 border border-[#EE4D2D]/30 text-[#EE4D2D] hover:bg-[#EE4D2D] hover:text-white transition-all shadow-subtle cursor-pointer"
              >
                <BrandIcons name="shopee" size="sm" />
                <span>Beli di Shopee</span>
              </a>

              <a
                :href="tiktokLink"
                target="_blank"
                rel="noopener noreferrer"
                class="flex items-center justify-center gap-2 py-2.5 px-3 rounded-md text-xs font-bold bg-black/5 dark:bg-white/10 border border-black/20 dark:border-white/20 text-on-surface hover:bg-black hover:text-white dark:hover:bg-white dark:hover:text-black transition-all shadow-subtle cursor-pointer"
              >
                <BrandIcons name="tiktok" size="sm" />
                <span>Beli di TikTok Shop</span>
              </a>
            </div>
          </div>

          <!-- Description & Details -->
          <div class="border-t border-outline pt-6 space-y-4 text-xs sm:text-sm">
            <div>
              <h2 class="font-display font-bold text-base text-primary mb-2">Deskripsi Produk</h2>
              <p class="font-body text-on-surface-variant leading-relaxed">{{ product.description }}</p>
            </div>

            <div v-if="product.careDetails" class="p-4 bg-surface-container-low rounded-lg border border-outline space-y-1">
              <h3 class="font-bold text-xs uppercase tracking-wider text-primary">Petunjuk Perawatan</h3>
              <p class="text-on-surface-variant text-xs leading-relaxed">{{ product.careDetails }}</p>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Size Chart Modal -->
    <div
      v-if="isSizeModalOpen"
      class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/60 backdrop-blur-sm animate-fade-in"
      @click.self="isSizeModalOpen = false"
    >
      <div class="bg-surface-container-lowest border border-outline rounded-xl p-6 max-w-lg w-full shadow-2xl space-y-4">
        <div class="flex items-center justify-between border-b border-outline pb-3">
          <h3 class="font-display font-bold text-lg text-primary">Panduan Ukuran (Size Chart)</h3>
          <button
            type="button"
            class="text-on-surface-variant hover:text-on-surface p-1 cursor-pointer"
            @click="isSizeModalOpen = false"
          >
            &times;
          </button>
        </div>

        <p class="text-xs text-on-surface-variant">
          Pakaian rajutan Saputra Rajut dirajut menggunakan mesin otomatis presisi dengan elastisitas alami 10–15 cm.
        </p>

        <div class="overflow-x-auto">
          <table class="w-full text-left text-xs font-body border border-outline rounded">
            <thead>
              <tr class="bg-surface-container-low text-on-surface uppercase font-bold border-b border-outline">
                <th class="p-2.5">Ukuran</th>
                <th class="p-2.5">Panjang Baju</th>
                <th class="p-2.5">Lebar Dada</th>
                <th class="p-2.5">Panjang Lengan</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-outline-variant/40">
              <tr v-for="sc in displayedSizeChart" :key="sc.size" class="hover:bg-surface-container-low/50">
                <td class="p-2.5 font-bold text-primary">{{ sc.size }}</td>
                <td class="p-2.5 font-mono">{{ sc.panjangBaju }}</td>
                <td class="p-2.5 font-mono">{{ sc.lebarDada }}</td>
                <td class="p-2.5 font-mono">{{ sc.panjangLengan }}</td>
              </tr>
            </tbody>
          </table>
        </div>

        <div class="pt-2 flex justify-end">
          <AppButton variant="primary" size="sm" @click="isSizeModalOpen = false">
            Tutup Panduan
          </AppButton>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { useProduct } from '~/composables/useProducts'
import { useCart } from '~/composables/useCart'
import { useToast } from '~/composables/useToast'
import { useSettingsStore } from '~/stores/settings'
import AppButton from '~/components/ui/AppButton.vue'
import AppSkeleton from '~/components/ui/AppSkeleton.vue'
import BrandIcons from '~/components/ui/BrandIcons.vue'
import type { ColorVariantItem, SizeChartRow } from '~/types'
import { ShoppingBag, PackageOpen } from 'lucide-vue-next'

const route = useRoute()
const slug = route.params.slug as string
const { product, isLoading, load } = useProduct(slug)
const { addToCart, buildWhatsAppUrl } = useCart()
const settingsStore = useSettingsStore()
const toast = useToast()

const selectedSize = ref('')
const showSizeError = ref(false)
const selectedColorName = ref('')
const currentDisplayImage = ref('')
const isSizeModalOpen = ref(false)
const quantity = ref(1)

await load()

const shopeeLink = computed(() => {
  if (product.value?.shopeeUrl) return product.value.shopeeUrl
  if (settingsStore.shopeeStoreUrl) return settingsStore.shopeeStoreUrl
  return 'https://shopee.co.id'
})

const tiktokLink = computed(() => {
  if (product.value?.tiktokUrl) return product.value.tiktokUrl
  if (settingsStore.tiktokStoreUrl) return settingsStore.tiktokStoreUrl
  return 'https://www.tiktok.com'
})

const galleryImages = computed(() => {
  if (!product.value) return []
  return Array.isArray(product.value.images) ? product.value.images.filter(Boolean) : []
})

const availableColorVariants = computed<ColorVariantItem[]>(() => {
  if (!product.value) return []
  if (Array.isArray(product.value.colorVariants) && product.value.colorVariants.length > 0) {
    return product.value.colorVariants
  }
  if (product.value.color) {
    return [{ name: product.value.color, hex: product.value.colorHex || '#121316', imageUrl: product.value.images?.[0] || '' }]
  }
  return []
})

const displayedSizeChart = computed<SizeChartRow[]>(() => {
  if (product.value && Array.isArray(product.value.sizeChart) && product.value.sizeChart.length > 0) {
    return product.value.sizeChart
  }
  return [
    { size: 'S', panjangBaju: '66 cm', lebarDada: '50 cm', panjangLengan: '56 cm' },
    { size: 'M', panjangBaju: '68 cm', lebarDada: '52 cm', panjangLengan: '58 cm' },
    { size: 'L', panjangBaju: '70 cm', lebarDada: '54 cm', panjangLengan: '60 cm' },
    { size: 'XL', panjangBaju: '72 cm', lebarDada: '56 cm', panjangLengan: '62 cm' },
    { size: 'XXL', panjangBaju: '74 cm', lebarDada: '58 cm', panjangLengan: '64 cm' },
    { size: 'All Size', panjangBaju: '70 cm (elastis)', lebarDada: '54 cm (elastis)', panjangLengan: '60 cm' },
  ]
})

onMounted(() => {
  if (product.value) {
    currentDisplayImage.value = product.value.images?.[0] || ''
    if (availableColorVariants.value.length > 0 && availableColorVariants.value[0]) {
      selectedColorName.value = availableColorVariants.value[0].name
    }
  }
})

function selectColor(cv: ColorVariantItem) {
  selectedColorName.value = cv.name
  if (cv.imageUrl) {
    currentDisplayImage.value = cv.imageUrl
  }
}

useSeoMeta({
  title: computed(() => product.value ? `${product.value.title} — Saputra Rajut` : 'Produk — Saputra Rajut'),
  description: computed(() => product.value?.description?.slice(0, 160) ?? 'Knitwear artisanal premium dari Saputra Rajut.'),
  ogImage: computed(() => product.value?.images?.[0] || ''),
})

function handleAddToCart() {
  if (!selectedSize.value) {
    showSizeError.value = true
    return
  }
  showSizeError.value = false
  addToCart(product.value!, selectedSize.value, quantity.value, selectedColorName.value)
  toast.success(`"${product.value!.title}" (${selectedSize.value} x${quantity.value}) berhasil masuk keranjang!`, 'Keranjang Diperbarui')
}

watch(selectedSize, () => {
  showSizeError.value = false
})
</script>
