<template>
  <div
    :class="[
      'inline-flex items-center justify-center select-none shrink-0 overflow-hidden bg-white rounded-[4px] border border-outline shadow-2xs p-1 transition-all',
      containerClass
    ]"
    :title="`Kurir ${displayName}`"
  >
    <!-- JNE Express -->
    <svg
      v-if="normalizedName === 'jne'"
      viewBox="0 0 120 40"
      class="w-full h-full object-contain"
      aria-label="JNE Express"
    >
      <text x="5" y="28" font-family="'Impact', 'Arial Black', sans-serif" font-style="italic" font-weight="900" font-size="28" fill="#002F6C">JNE</text>
      <path d="M75 10 L115 10 L105 28 L65 28 Z" fill="#D9251D" />
      <text x="70" y="24" font-family="'Arial', sans-serif" font-weight="bold" font-size="11" fill="#FFFFFF">EXPRESS</text>
    </svg>

    <!-- J&T Express -->
    <svg
      v-else-if="normalizedName === 'j&t' || normalizedName === 'jnt'"
      viewBox="0 0 120 40"
      class="w-full h-full object-contain"
      aria-label="J&T Express"
    >
      <text x="6" y="27" font-family="'Arial Black', sans-serif" font-weight="900" font-size="26" fill="#ED1C24">J&amp;T</text>
      <text x="60" y="27" font-family="'Arial', sans-serif" font-weight="900" font-style="italic" font-size="14" fill="#ED1C24">EXPRESS</text>
    </svg>

    <!-- SiCepat Ekspres -->
    <svg
      v-else-if="normalizedName === 'sicepat'"
      viewBox="0 0 120 40"
      class="w-full h-full object-contain"
      aria-label="SiCepat Ekspres"
    >
      <polygon points="12,4 4,22 14,22 10,36 24,16 14,16" fill="#E31E24" />
      <text x="28" y="26" font-family="'Arial Black', sans-serif" font-weight="900" font-style="italic" font-size="18" fill="#E31E24">SICEPAT</text>
      <text x="29" y="35" font-family="'Arial', sans-serif" font-weight="bold" font-size="8" fill="#4B4F54" letter-spacing="1">EKSPRES</text>
    </svg>

    <!-- Pos Indonesia -->
    <svg
      v-else-if="normalizedName === 'pos' || normalizedName === 'posindonesia'"
      viewBox="0 0 120 40"
      class="w-full h-full object-contain"
      aria-label="Pos Indonesia"
    >
      <circle cx="18" cy="20" r="14" fill="#FF5E00" />
      <path d="M10 24 L18 10 L26 24 L18 20 Z" fill="#FFFFFF" />
      <text x="36" y="22" font-family="'Arial Black', sans-serif" font-weight="900" font-size="15" fill="#002D62">POS</text>
      <text x="36" y="32" font-family="'Arial', sans-serif" font-weight="bold" font-size="9" fill="#FF5E00" letter-spacing="0.5">INDONESIA</text>
    </svg>

    <!-- GoSend / Gojek -->
    <svg
      v-else-if="normalizedName === 'gosend' || normalizedName === 'gojek'"
      viewBox="0 0 120 40"
      class="w-full h-full object-contain"
      aria-label="GoSend"
    >
      <circle cx="16" cy="20" r="12" fill="#00AA13" />
      <circle cx="16" cy="20" r="4.5" fill="#FFFFFF" />
      <text x="34" y="26" font-family="'Arial Black', sans-serif" font-weight="900" font-size="18" fill="#00AA13">gosend</text>
    </svg>

    <!-- GrabExpress / Grab -->
    <svg
      v-else-if="normalizedName === 'grab' || normalizedName === 'grabexpress'"
      viewBox="0 0 120 40"
      class="w-full h-full object-contain"
      aria-label="GrabExpress"
    >
      <text x="6" y="27" font-family="'Arial Black', sans-serif" font-weight="900" font-size="22" fill="#00B14F">Grab</text>
      <text x="66" y="26" font-family="'Arial', sans-serif" font-weight="bold" font-size="12" fill="#00B14F">Express</text>
    </svg>

    <!-- Anteraja -->
    <svg
      v-else-if="normalizedName === 'anteraja'"
      viewBox="0 0 120 40"
      class="w-full h-full object-contain"
      aria-label="Anteraja"
    >
      <circle cx="16" cy="20" r="11" fill="#DE1363" />
      <text x="11" y="24" font-family="'Arial Black', sans-serif" font-weight="900" font-size="13" fill="#FFFFFF">a</text>
      <text x="32" y="26" font-family="'Arial Black', sans-serif" font-weight="900" font-size="17" fill="#DE1363">anteraja</text>
    </svg>

    <!-- Ninja Xpress -->
    <svg
      v-else-if="normalizedName === 'ninja' || normalizedName === 'ninjaxpress'"
      viewBox="0 0 120 40"
      class="w-full h-full object-contain"
      aria-label="Ninja Xpress"
    >
      <rect x="4" y="8" width="24" height="24" rx="4" fill="#C8102E" />
      <circle cx="16" cy="18" r="4" fill="#FFFFFF" />
      <circle cx="16" cy="18" r="2" fill="#000000" />
      <text x="32" y="24" font-family="'Arial Black', sans-serif" font-weight="900" font-size="14" fill="#C8102E">NINJA</text>
      <text x="33" y="33" font-family="'Arial', sans-serif" font-weight="bold" font-size="8" fill="#1E1E1E">XPRESS</text>
    </svg>

    <!-- Lion Parcel -->
    <svg
      v-else-if="normalizedName === 'lion' || normalizedName === 'lionparcel'"
      viewBox="0 0 120 40"
      class="w-full h-full object-contain"
      aria-label="Lion Parcel"
    >
      <text x="6" y="24" font-family="'Arial Black', sans-serif" font-weight="900" font-size="16" fill="#ED1C24">LION</text>
      <text x="6" y="34" font-family="'Arial', sans-serif" font-weight="bold" font-size="9" fill="#1E1E1E" letter-spacing="1">PARCEL</text>
    </svg>

    <!-- ID Express -->
    <svg
      v-else-if="normalizedName === 'idexpress' || normalizedName === 'ide'"
      viewBox="0 0 120 40"
      class="w-full h-full object-contain"
      aria-label="ID Express"
    >
      <text x="8" y="26" font-family="'Arial Black', sans-serif" font-weight="900" font-size="20" fill="#E30613">iDE</text>
      <text x="50" y="25" font-family="'Arial', sans-serif" font-weight="bold" font-size="11" fill="#333333">EXPRESS</text>
    </svg>

    <!-- Wahana -->
    <svg
      v-else-if="normalizedName === 'wahana'"
      viewBox="0 0 120 40"
      class="w-full h-full object-contain"
      aria-label="Wahana"
    >
      <text x="6" y="26" font-family="'Arial Black', sans-serif" font-weight="900" font-size="18" fill="#005BAA">WAHANA</text>
    </svg>

    <!-- Fallback Text Badge -->
    <span
      v-else
      class="text-[10px] font-mono font-bold text-on-surface uppercase tracking-wider text-center truncate px-1"
    >
      {{ displayName }}
    </span>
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
  const n = (props.name || '').toLowerCase().replace(/[\s\-_]/g, '')
  if (n.includes('jne')) return 'jne'
  if (n.includes('j&t') || n.includes('jnt')) return 'j&t'
  if (n.includes('sicepat') || n.includes('halu')) return 'sicepat'
  if (n.includes('pos')) return 'pos'
  if (n.includes('gosend') || n.includes('gojek')) return 'gosend'
  if (n.includes('grab')) return 'grab'
  if (n.includes('anteraja')) return 'anteraja'
  if (n.includes('ninja')) return 'ninja'
  if (n.includes('lion')) return 'lion'
  if (n.includes('idexpress') || n.includes('ide')) return 'idexpress'
  if (n.includes('wahana')) return 'wahana'
  return n
})

const displayName = computed(() => {
  return props.name || 'Kurir'
})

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
