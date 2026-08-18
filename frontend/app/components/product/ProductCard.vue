<template>
  <div
    class="group flex flex-col bg-surface-container-lowest border border-outline-variant rounded-lg overflow-hidden transition-all duration-300 card-hover-lift hover:border-outline relative"
  >
    <!-- Image Area with Corner Badge -->
    <NuxtLink :to="`/produk/${product.id || product.slug}`" class="relative aspect-[3/4] overflow-hidden bg-surface-container-low block">
      <NuxtImg
        :src="product.images[0]"
        :alt="product.title"
        class="w-full h-full object-cover object-center group-hover:scale-105 transition-transform duration-500"
        loading="lazy"
      />
      <!-- Corner Badge -->
      <div v-if="badgeText" class="absolute top-3 left-3 z-10">
        <span
          :class="[
            'px-2.5 py-1 text-[10px] font-bold tracking-wider uppercase rounded-full shadow-subtle border',
            badgeStyle
          ]"
        >
          {{ badgeText }}
        </span>
      </div>

      <!-- Quick Add Overlay (Desktop) -->
      <div class="absolute inset-x-3 bottom-3 opacity-0 group-hover:opacity-100 transition-opacity duration-200 z-10">
        <button
          type="button"
          class="w-full py-2.5 bg-primary text-on-primary text-xs font-bold uppercase tracking-wider rounded-md shadow-ambient hover:bg-primary-container transition-all flex items-center justify-center gap-1.5 cursor-pointer"
          @click.prevent="$emit('quick-add', product)"
        >
          <ShoppingBag class="w-3.5 h-3.5" />
          <span>+ Keranjang</span>
        </button>
      </div>
    </NuxtLink>

    <!-- Details Area -->
    <div class="p-4 flex flex-col flex-1">
      <div class="text-[11px] uppercase font-bold tracking-wider text-on-surface-variant mb-1 font-body">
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
            :style="{ backgroundColor: product.colorHex || '#E6DFD3' }"
            :title="product.color"
          />
          <span class="truncate">{{ product.color }}</span>
        </div>
        <span v-if="product.gauge" class="font-mono text-[10px] text-on-surface-variant/80 font-medium flex-shrink-0">
          {{ product.gauge }}G
        </span>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { Product } from '~/types'
import { formatRupiah } from '~/utils/pricing'
import { ShoppingBag } from 'lucide-vue-next'

const props = defineProps<{
  product: Product
}>()

defineEmits(['quick-add'])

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
