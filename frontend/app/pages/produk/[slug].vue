<template>
  <div class="bg-surface min-h-screen">
    <div class="max-w-[1280px] mx-auto px-4 md:px-8 py-8 md:py-12">
      <!-- Loading state -->
      <div v-if="isLoading" class="grid grid-cols-1 md:grid-cols-12 gap-8">
        <div class="md:col-span-7 space-y-4">
          <AppSkeleton height="480px" className="w-full rounded-lg" />
          <div class="grid grid-cols-3 gap-3">
            <AppSkeleton height="100px" className="w-full rounded-md" />
            <AppSkeleton height="100px" className="w-full rounded-md" />
            <AppSkeleton height="100px" className="w-full rounded-md" />
          </div>
        </div>
        <div class="md:col-span-5 space-y-4">
          <AppSkeleton height="40px" className="w-3/4 rounded" />
          <AppSkeleton height="32px" className="w-1/2 rounded" />
          <AppSkeleton height="100px" className="w-full rounded" />
        </div>
      </div>

      <!-- Not found -->
      <div v-else-if="!product" class="text-center py-20 bg-surface-container-lowest rounded-lg border border-outline p-8 shadow-subtle max-w-md mx-auto">
        <div class="w-12 h-12 rounded-full bg-surface-container flex items-center justify-center mx-auto mb-3 text-on-surface-variant">
          <PackageOpen class="w-6 h-6" />
        </div>
        <h1 class="font-display font-bold text-2xl text-primary mb-2">Produk Tidak Ditemukan</h1>
        <p class="font-body text-xs sm:text-sm text-on-surface-variant mb-6">Produk ini mungkin sudah tidak tersedia atau telah dihapus.</p>
        <AppButton variant="primary" to="/katalog">Kembali ke Katalog</AppButton>
      </div>

      <!-- Product detail -->
      <div v-else class="space-y-8 animate-fade-in">
        <!-- Breadcrumb -->
        <nav class="flex items-center gap-2 font-body text-xs text-on-surface-variant" aria-label="Breadcrumb">
          <NuxtLink to="/" class="hover:text-primary transition-colors">Beranda</NuxtLink>
          <span aria-hidden="true">&rarr;</span>
          <NuxtLink to="/katalog" class="hover:text-primary transition-colors">Katalog</NuxtLink>
          <span aria-hidden="true">&rarr;</span>
          <span class="text-on-surface font-semibold truncate max-w-[200px]">{{ product.title }}</span>
        </nav>

        <div class="grid grid-cols-1 md:grid-cols-12 gap-8 lg:gap-12">
          <!-- === LEFT: GALLERY (7 Cols) === -->
          <div class="md:col-span-7 flex flex-col gap-4">
            <!-- Main image -->
            <div class="relative w-full aspect-[4/5] bg-surface-container-low rounded-lg overflow-hidden border border-outline shadow-ambient group">
              <NuxtImg
                :src="product.images[activeImageIndex] || product.images[0]"
                :alt="`${product.title} - gambar ${activeImageIndex + 1}`"
                class="w-full h-full object-cover transition-transform duration-500 group-hover:scale-105"
                loading="eager"
                fetchpriority="high"
              />
              <!-- Gauge badge -->
              <div class="absolute top-4 left-4 flex items-center gap-1.5 px-3 py-1 bg-surface/90 backdrop-blur-xs rounded-full border border-outline shadow-subtle">
                <span class="w-2 h-2 rounded-full bg-secondary flex-shrink-0" aria-hidden="true" />
                <span class="font-mono text-xs text-primary font-bold">{{ product.gauge || '7' }} Gauge Knit</span>
              </div>
            </div>

            <!-- Thumbnails -->
            <div v-if="product.images && product.images.length > 1" class="grid grid-cols-4 gap-3" role="tablist" aria-label="Gambar produk">
              <button
                v-for="(img, idx) in product.images"
                :key="idx"
                class="aspect-square bg-surface-container-low rounded-md overflow-hidden cursor-pointer hover:opacity-90 transition-all border-2"
                :class="activeImageIndex === idx ? 'border-primary shadow-subtle ring-2 ring-primary/40' : 'border-outline opacity-70'"
                role="tab"
                :aria-selected="activeImageIndex === idx"
                :aria-label="`Gambar ${idx + 1}`"
                @click="activeImageIndex = idx"
              >
                <NuxtImg
                  :src="img"
                  :alt="`${product.title} thumbnail ${idx + 1}`"
                  class="w-full h-full object-cover"
                  loading="lazy"
                />
              </button>
            </div>
          </div>

          <!-- === RIGHT: PRODUCT INFO (5 Cols) === -->
          <div class="md:col-span-5 flex flex-col space-y-6">
            <!-- Title & price -->
            <div class="space-y-2 border-b border-outline pb-6">
              <div class="flex items-center gap-2 flex-wrap mb-2">
                <span class="px-2.5 py-0.5 rounded text-[11px] font-bold bg-surface-container text-on-surface border border-outline-variant">
                  {{ product.categoryLabel || product.category }}
                </span>
                <span v-if="product.isNew" class="px-2.5 py-0.5 rounded text-[11px] font-bold bg-primary-subtle text-primary border border-primary/30">
                  Koleksi Baru
                </span>
                <span v-if="product.isBestSeller" class="px-2.5 py-0.5 rounded text-[11px] font-bold bg-secondary-subtle text-secondary border border-secondary/30">
                  Terlaris
                </span>
              </div>
              <h1 class="font-display font-extrabold text-2xl sm:text-3xl text-primary leading-tight">{{ product.title }}</h1>
              <div class="flex items-center gap-3 pt-2">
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
            </div>

            <!-- Material tags -->
            <div v-if="product.materialTags && product.materialTags.length > 0">
              <p class="font-body text-xs font-bold text-on-surface uppercase tracking-wider mb-2">Material &amp; Rajutan</p>
              <div class="flex flex-wrap gap-2">
                <span v-for="tag in product.materialTags" :key="tag" class="px-2.5 py-1 rounded-md text-xs font-medium bg-surface-container-low border border-outline text-primary">
                  {{ tag }}
                </span>
              </div>
            </div>

            <!-- Color selection -->
            <div v-if="product.color">
              <p class="font-body text-xs font-bold text-on-surface uppercase tracking-wider mb-2">
                Warna: <span class="font-semibold text-primary normal-case tracking-normal">{{ product.color }}</span>
              </p>
              <div class="flex gap-2">
                <div
                  class="w-7 h-7 rounded-full border-2 border-primary ring-2 ring-primary/40 ring-offset-2"
                  :style="{ backgroundColor: product.colorHex || '#1B3B2B' }"
                  :title="product.color"
                />
              </div>
            </div>

            <!-- Size selector -->
            <div>
              <div class="flex items-center justify-between mb-2">
                <p class="font-body text-xs font-bold text-on-surface uppercase tracking-wider">Pilih Ukuran</p>
                <button type="button" class="text-xs text-primary font-bold hover:underline cursor-pointer" @click="toast.info('Model baju rajut memiliki elastisitas tinggi 10-15cm toleransi.', 'Panduan Ukuran')">
                  Panduan Ukuran
                </button>
              </div>
              <div class="flex flex-wrap gap-2" role="group" aria-label="Pilih ukuran">
                <button
                  v-for="size in (product.sizes || ['S', 'M', 'L', 'XL'])"
                  :key="size"
                  type="button"
                  class="px-4 py-2 rounded-md border font-body text-xs font-bold transition-all cursor-pointer"
                  :class="selectedSize === size
                    ? 'bg-primary text-on-primary border-primary shadow-subtle'
                    : 'bg-surface-container-low border-outline text-on-surface-variant hover:border-primary hover:text-on-surface'"
                  @click="selectedSize = size"
                >
                  {{ size }}
                </button>
              </div>
              <p v-if="!selectedSize && showSizeError" class="font-body text-xs text-error mt-1.5 font-bold">
                Silakan pilih ukuran terlebih dahulu sebelum menambahkan ke keranjang.
              </p>
            </div>

            <!-- Primary CTAs -->
            <div class="space-y-3 pt-2">
              <AppButton variant="primary" full-width class="w-full" size="lg" @click="handleAddToCart">
                <template #icon-left>
                  <ShoppingBag class="w-4 h-4 mr-1.5" />
                </template>
                + Tambah ke Keranjang Belanja
              </AppButton>

              <a
                :href="buildWhatsAppUrl(product, selectedSize || 'M')"
                target="_blank"
                rel="noopener noreferrer"
                class="flex items-center justify-center gap-2 w-full py-3 px-4 bg-surface-container-low border border-outline rounded-md text-xs sm:text-sm font-bold text-success hover:bg-surface-container transition-colors shadow-subtle"
              >
                <BrandIcons name="whatsapp" size="sm" />
                <span>Pesan via WhatsApp Customer Service</span>
              </a>
            </div>

            <!-- Description & details -->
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
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useProduct } from '~/composables/useProducts'
import { useCart } from '~/composables/useCart'
import { useToast } from '~/composables/useToast'
import AppSkeleton from '~/components/ui/AppSkeleton.vue'
import BrandIcons from '~/components/ui/BrandIcons.vue'
import { ShoppingBag, PackageOpen } from 'lucide-vue-next'

const route = useRoute()
const slug = route.params.slug as string
const { product, isLoading, load } = useProduct(slug)
const { addToCart, buildWhatsAppUrl } = useCart()
const toast = useToast()

const selectedSize = ref('')
const showSizeError = ref(false)
const activeImageIndex = ref(0)

await load()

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
  addToCart(product.value!, selectedSize.value)
  toast.success(`"${product.value!.title}" (${selectedSize.value}) berhasil masuk keranjang!`, 'Keranjang Diperbarui')
}

watch(selectedSize, () => {
  showSizeError.value = false
})
</script>

