<template>
  <span
    :class="[
      'inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-semibold tracking-wide border',
      styleMap[statusNormalized] || 'bg-surface-container text-on-surface-variant border-outline-variant'
    ]"
  >
    <span
      class="w-1.5 h-1.5 rounded-full mr-1.5 flex-shrink-0"
      :class="dotMap[statusNormalized] || 'bg-on-surface-variant'"
    />
    <slot>{{ statusText }}</slot>
  </span>
</template>

<script setup lang="ts">
import { computed } from 'vue'

const props = defineProps<{
  status: string
}>()

const statusNormalized = computed(() => (props.status || '').toLowerCase().trim().replace(/\s+/g, '-'))

const statusText = computed(() => {
  const map: Record<string, string> = {
    'diterima': 'Pesanan Diterima',
    'diproses': 'Diproses',
    'dikirim': 'Dikirim',
    'selesai': 'Selesai',
    'menunggu-pembayaran': 'Menunggu Pembayaran',
    'menunggu': 'Menunggu',
    'lunas': 'Lunas',
    'aktif': 'Aktif',
    'draf': 'Draf',
    'stok-menipis': 'Stok Menipis',
    'habis': 'Habis',
    'batal': 'Dibatalkan',
  }
  return map[statusNormalized.value] || props.status
})

// Semantic tokenized classes
const styleMap: Record<string, string> = {
  // Warning / Pending: Warm Amber
  'menunggu-pembayaran': 'bg-warning-subtle text-warning border-warning/30',
  'menunggu': 'bg-warning-subtle text-warning border-warning/30',

  // Info / Processing: Indigo Slate
  'diproses': 'bg-info-subtle text-info border-info/30',
  'diterima': 'bg-info-subtle text-info border-info/30',
  'dikirim': 'bg-primary-subtle text-primary border-primary/30',

  // Success / Completed: Forest Jade
  'selesai': 'bg-success-subtle text-success border-success/30',
  'lunas': 'bg-success-subtle text-success border-success/30',
  'aktif': 'bg-success-subtle text-success border-success/30',

  // Error / Alert: Madder Root Crimson
  'stok-menipis': 'bg-error-subtle text-error border-error/30',
  'habis': 'bg-error-subtle text-error border-error/30',
  'batal': 'bg-error-subtle text-error border-error/30',

  // Neutral / Draft
  'draf': 'bg-surface-container text-on-surface-variant border-outline-variant',
}

const dotMap: Record<string, string> = {
  'menunggu-pembayaran': 'bg-warning animate-pulse',
  'menunggu': 'bg-warning animate-pulse',
  'diproses': 'bg-info',
  'diterima': 'bg-info',
  'dikirim': 'bg-primary',
  'selesai': 'bg-success',
  'lunas': 'bg-success',
  'aktif': 'bg-success',
  'stok-menipis': 'bg-error animate-pulse',
  'habis': 'bg-error',
  'batal': 'bg-error',
  'draf': 'bg-on-surface-variant',
}
</script>

