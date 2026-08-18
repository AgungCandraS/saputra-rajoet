<template>
  <div class="border border-outline-variant bg-surface-container-low rounded-[4px] p-4 my-4">
    <div class="flex items-center justify-between mb-3">
      <span class="text-xs font-bold uppercase tracking-wider text-on-surface-variant">Struktur Harga</span>
      <span class="text-xs text-primary font-medium bg-primary-container/20 px-2 py-0.5 rounded-full">Hemat hingga 24%</span>
    </div>

    <div class="grid grid-cols-2 gap-3">
      <!-- Tier 1: Retail -->
      <div
        :class="[
          'p-3 rounded-[4px] border transition-all duration-200 cursor-pointer',
          activeTier === 1
            ? 'bg-surface-container-lowest border-primary shadow-sm ring-1 ring-primary'
            : 'bg-surface-container-low border-outline-variant opacity-75'
        ]"
        @click="$emit('select-tier', 1)"
      >
        <div class="flex items-center justify-between mb-1">
          <span class="text-xs font-semibold text-on-surface">1–5 pcs</span>
          <span
            :class="[
              'w-5 h-5 rounded-full flex items-center justify-center text-[10px] font-bold',
              activeTier === 1 ? 'bg-primary text-white' : 'bg-surface-dim text-on-surface-variant'
            ]"
          >
            1
          </span>
        </div>
        <div class="font-mono-price text-base text-on-surface">
          {{ formatRupiah(basePrice) }}
        </div>
        <div class="text-[11px] text-on-surface-variant mt-0.5">Harga Eceran</div>
      </div>

      <!-- Tier 2: Grosir -->
      <div
        :class="[
          'p-3 rounded-[4px] border transition-all duration-200 cursor-pointer relative overflow-hidden',
          activeTier === 2
            ? 'bg-surface-container-lowest border-secondary shadow-sm ring-1 ring-secondary'
            : 'bg-surface-container-low border-outline-variant'
        ]"
        @click="$emit('select-tier', 6)"
      >
        <div class="flex items-center justify-between mb-1">
          <span class="text-xs font-semibold text-secondary">6+ pcs (Grosir)</span>
          <span
            :class="[
              'w-5 h-5 rounded-full flex items-center justify-center text-[10px] font-bold',
              activeTier === 2 ? 'bg-secondary text-white' : 'bg-surface-dim text-on-surface-variant'
            ]"
          >
            2
          </span>
        </div>
        <div class="font-mono-price text-base text-secondary">
          {{ formatRupiah(wholesalePrice) }}
        </div>
        <div class="text-[11px] text-on-surface-variant mt-0.5">Hemat ~{{ Math.round((1 - wholesalePrice/basePrice)*100) }}% /pcs</div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { formatRupiah } from '~/utils/pricing'

const props = defineProps<{
  basePrice: number
  currentQty: number
  wholesalePriceOverride?: number
}>()

defineEmits(['select-tier'])

const wholesalePrice = computed(() => props.wholesalePriceOverride || Math.round(props.basePrice * 0.82))

const activeTier = computed(() => {
  return props.currentQty >= 6 ? 2 : 1
})
</script>
