<template>
  <div
    class="group flex flex-col bg-surface-container-lowest border border-outline-variant rounded-lg overflow-hidden transition-all duration-300 card-hover-lift hover:border-outline relative font-body"
  >
    <!-- Image Carousel Area with Corner Badge -->
    <div class="relative aspect-[3/4] overflow-hidden bg-surface-container-low block">
      <NuxtLink :to="`/produk/${product.id || product.slug}`" class="block w-full h-full">
        <img
          :src="currentImage"
          :alt="product.title"
          class="w-full h-full object-cover object-center group-hover:scale-105 transition-transform duration-500"
          loading="lazy"
        />
      </NuxtLink>

      <!-- Carousel Prev/Next Overlay Controls (shown when > 1 image) -->
      <div v-if="imagesList.length > 1" class="absolute inset-y-0 inset-x-1 flex items-center justify-between pointer-events-none opacity-0 group-hover:opacity-100 transition-opacity z-20">
        <button
          type="button"
          class="w-7 h-7 rounded-full bg-white/80 hover:bg-white text-primary flex items-center justify-center pointer-events-auto transition-colors shadow-subtle cursor-pointer"
          title="Foto Sebelumnya"
          @click.prevent="prevImage"
        >
          <ChevronLeft class="w-4 h-4" />
        </button>
        <button
          type="button"
          class="w-7 h-7 rounded-full bg-white/80 hover:bg-white text-primary flex items-center justify-center pointer-events-auto transition-colors shadow-subtle cursor-pointer"
          title="Foto Berikutnya"
          @click.prevent="nextImage"
        >
          <ChevronRight class="w-4 h-4" />
        </button>
      </div>

      <!-- Carousel Pagination Dots -->
      <div v-if="imagesList.length > 1" class="absolute bottom-2 inset-x-0 flex items-center justify-center gap-1 z-10 pointer-events-none">
        <span
          v-for="(_, dIdx) in imagesList"
          :key="dIdx"
          :class="[
            'w-1.5 h-1.5 rounded-full transition-all',
            activeImgIndex === dIdx ? 'bg-primary w-3.5' : 'bg-white/60'
          ]"
        />
      </div>

      <!-- Corner Badges -->
      <div v-if="badgeText" class="absolute top-3 left-3 z-10">
        <span
          :class="[
            'px-2.5 py-1 text-[10px] font-bold tracking-wider uppercase rounded-full shadow-subtle border font-mono',
            badgeStyle
          ]"
        >
          {{ badgeText }}
        </span>
      </div>

      <!-- Quick Add Overlay (Desktop) -->
      <div class="absolute inset-x-3 bottom-3 opacity-0 group-hover:opacity-100 transition-opacity duration-200 z-20">
        <button
          type="button"
          class="w-full py-2.5 bg-primary text-on-primary text-xs font-bold uppercase tracking-wider rounded-md shadow-ambient hover:bg-primary/90 transition-all flex items-center justify-center gap-1.5 cursor-pointer"
          @click.prevent="$emit('quick-add', product)"
        >
          <ShoppingBag class="w-3.5 h-3.5" />
          <span>+ Keranjang</span>
        </button>
      </div>
    </div>

    <!-- Details Area -->
    <div class="p-4 flex flex-col flex-1">
      <div class="text-[11px] uppercase font-bold tracking-wider text-secondary mb-1 font-mono">
        {{ product.categoryLabel || product.category }}
      </div>

      <NuxtLink :to="`/produk/${product.id || product.slug}`" class="hover:text-primary transition-colors">
        <h3 class="font-display font-bold text-base line-clamp-1 text-on-surface mb-2 leading-snug">
          {{ product.title }}
        </h3>
      </NuxtLink>

      <!-- Price Section -->
      <div class="mt-auto pt-2 flex items-center justify-between">
        <div class="flex items-baseline gap-2">
          <!-- Main Price -->
          <span class="font-mono-price text-base text-primary font-bold">
            {{ formatRupiah(product.price) }}
          </span>

          <!-- Struck-through original price -->
          <span v-if="product.originalPrice && product.originalPrice > product.price" class="font-mono text-xs text-on-surface-variant line-through opacity-70">
            {{ formatRupiah(product.originalPrice) }}
          </span>
        </div>

        <!-- Sale % discount badge -->
        <span
          v-if="product.originalPrice && product.originalPrice > product.price"
          class="text-[10px] font-mono text-secondary font-bold bg-secondary-subtle px-1.5 py-0.5 rounded border border-secondary/20"
        >
          -{{ Math.round((1 - product.price / product.originalPrice) * 100) }}%
        </span>
      </div>

      <!-- Color Swatch Dots & Gauge -->
      <div class="flex items-center justify-between gap-2 mt-3 pt-2.5 border-t border-outline-variant/50 text-[11px] text-on-surface-variant">
        <div class="flex items-center gap-1.5 truncate">
          <span
            class="w-3 h-3 rounded-full border border-black/15 flex-shrink-0 shadow-2xs"
            :style="{ backgroundColor: product.colorHex || '#121316' }"
            :title="product.color"
          />
          <span class="truncate">{{ product.color || 'Varian Rajut' }}</span>
        </div>
        <span v-if="product.gauge" class="font-mono text-[10px] text-on-surface-variant/80 font-medium flex-shrink-0">
          {{ product.gauge }}
        </span>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import type { Product } from '~/types'
import { formatRupiah } from '~/utils/pricing'
import { ShoppingBag, ChevronLeft, ChevronRight } from 'lucide-vue-next'

const props = defineProps<{
  product: Product
}>()

defineEmits(['quick-add'])

const activeImgIndex = ref(0)

const imagesList = computed(() => {
  if (Array.isArray(props.product.images) && props.product.images.length > 0) {
    return props.product.images.filter(Boolean)
  }
  return ['/logo.png']
})

const currentImage = computed(() => {
  return imagesList.value[activeImgIndex.value] || imagesList.value[0] || '/logo.png'
})

function nextImage() {
  activeImgIndex.value = (activeImgIndex.value + 1) % imagesList.value.length
}

function prevImage() {
  activeImgIndex.value = (activeImgIndex.value - 1 + imagesList.value.length) % imagesList.value.length
}

const badgeText = computed(() => {
  if (props.product.isNew) return 'BARU'
  if (props.product.originalPrice && props.product.originalPrice > props.product.price) return 'PROMO'
  if (props.product.stock <= 5 && props.product.stock > 0) return 'SISA SEDIKIT'
  return ''
})

const badgeStyle = computed(() => {
  if (badgeText.value === 'PROMO') return 'bg-secondary-subtle text-secondary border-secondary/30'
  if (badgeText.value === 'BARU') return 'bg-primary text-on-primary border-transparent'
  return 'bg-warning-subtle text-warning border-warning/30'
})
</script>
