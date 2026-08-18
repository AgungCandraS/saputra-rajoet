<template>
  <div :class="['inline-flex items-center justify-center select-none shrink-0 overflow-hidden bg-white rounded-[4px] border border-outline-variant/60 shadow-2xs p-1 transition-all', containerClass]">
    <img
      v-if="logoSrc"
      :src="logoSrc"
      :alt="altText"
      class="w-full h-full object-contain"
      loading="lazy"
    />
    <span v-else class="text-[10px] font-mono font-bold text-on-surface uppercase">{{ displayName }}</span>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'

const props = withDefaults(
  defineProps<{
    name: string
    size?: 'xs' | 'sm' | 'md' | 'lg' | 'xl'
  }>(),
  {
    size: 'md',
  }
)

const normalizedName = computed(() => {
  const n = (props.name || '').toLowerCase().trim()
  if (n.includes('bca')) return 'bca'
  if (n.includes('mandiri') || n.includes('echannel')) return 'mandiri'
  if (n.includes('bni')) return 'bni'
  if (n.includes('bri')) return 'bri'
  if (n.includes('permata')) return 'permata'
  if (n.includes('cimb')) return 'cimb'
  if (n.includes('gopay')) return 'gopay'
  if (n.includes('shopee')) return 'shopeepay'
  if (n.includes('qris')) return 'qris'
  if (n.includes('visa')) return 'visa'
  if (n.includes('mastercard') || n.includes('mc')) return 'mastercard'
  if (n.includes('jcb')) return 'jcb'
  if (n.includes('indomaret')) return 'indomaret'
  if (n.includes('alfamart')) return 'alfamart'
  return n
})

const logoSrc = computed(() => {
  switch (normalizedName.value) {
    case 'bca':
      return '/images/payments/bca.png'
    case 'mandiri':
      return '/images/payments/mandiri.png'
    case 'bni':
      return '/images/payments/bni.png'
    case 'bri':
      return '/images/payments/bri.png'
    case 'permata':
      return '/images/payments/permata_bank.png'
    case 'cimb':
      return '/images/payments/cimbniaga.png'
    case 'gopay':
      return '/images/payments/gopay_horizontal.svg'
    case 'shopeepay':
      return '/images/payments/shopeepay_rectangle_orange.svg'
    case 'qris':
      return '/images/payments/qris.png'
    case 'visa':
      return '/images/payments/visa.png'
    case 'mastercard':
      return '/images/payments/mastercard.png'
    case 'jcb':
      return '/images/payments/jcb.png'
    case 'indomaret':
      return '/images/payments/indomaret.png'
    case 'alfamart':
      return '/images/payments/alfamart.png'
    default:
      return null
  }
})

const altText = computed(() => `Logo ${props.name}`)
const displayName = computed(() => props.name || 'Pay')

const containerClass = computed(() => {
  switch (props.size) {
    case 'xs':
      return 'w-12 h-6'
    case 'sm':
      return 'w-16 h-7'
    case 'md':
      return 'w-20 h-8'
    case 'lg':
      return 'w-28 h-10'
    case 'xl':
      return 'w-36 h-12'
    default:
      return 'w-20 h-8'
  }
})
</script>
