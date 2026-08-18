<template>
  <div class="shipping-label-root font-body">
    <!-- ─── J&T EXPRESS ──────────────────────────────────────────────────── -->
    <div v-if="normalizedCourier === 'jt'" class="label-card border border-outline-variant rounded-xl bg-white max-w-sm mx-auto overflow-hidden">
      <!-- Header -->
      <div class="px-5 pt-5 pb-4 border-b border-gray-200 flex justify-between items-start">
        <div>
          <span class="text-xl font-black italic tracking-tight" style="color:#E0341B;">J&amp;T</span>
          <span class="text-xl font-black tracking-tight text-black"> EXPRESS</span>
        </div>
        <div class="border-2 border-black px-3 py-1 rounded font-black text-lg tracking-wider">
          {{ courierService }}
        </div>
      </div>

      <!-- Divider -->
      <div class="border-b border-gray-300 mx-5" />

      <!-- Barcode -->
      <div class="px-5 py-4 flex flex-col items-center border-b border-gray-200">
        <svg viewBox="0 0 200 45" class="w-full h-14" xmlns="http://www.w3.org/2000/svg">
          <rect v-for="(line, idx) in barcodeLines" :key="idx" :x="line.x" y="0" :width="line.width" height="40" fill="black" />
        </svg>
        <span class="font-mono text-sm font-bold tracking-widest mt-1">{{ courierTracking }}</span>
      </div>

      <!-- Sender / Receiver -->
      <div class="grid grid-cols-2 border-b border-gray-200 mx-5">
        <div class="py-4 pr-4 border-r border-gray-200">
          <p class="text-[9px] font-bold uppercase tracking-wider text-gray-500 mb-1">PENGIRIM</p>
          <p class="font-bold text-sm">Saputra Rajut</p>
          <p class="text-xs text-gray-600 mt-0.5">081234567890</p>
          <p class="text-xs text-gray-600">Bandung, Jawa Barat</p>
        </div>
        <div class="py-4 pl-4">
          <p class="text-[9px] font-bold uppercase tracking-wider text-gray-500 mb-1">PENERIMA</p>
          <p class="font-bold text-sm">{{ recipientName }}</p>
          <p class="text-xs text-gray-600 mt-0.5">{{ recipientPhone }}</p>
          <p class="text-xs text-gray-600 leading-tight">{{ recipientAddress }}</p>
        </div>
      </div>

      <!-- Meta row -->
      <div class="px-5 py-3 flex items-center gap-6 border-b border-dashed border-gray-300 text-xs">
        <span><b>Berat:</b> {{ weight }}</span>
        <span><b>Qty:</b> {{ qty }}</span>
        <span><b>Ongkir:</b> {{ ongkir }}</span>
      </div>

      <!-- Isi Paket -->
      <div class="px-5 py-3 text-xs">
        <span class="font-bold">Isi Paket:</span> <span class="text-gray-600">Pakaian Rajut ({{ packageContents }})</span>
      </div>

      <!-- Footer -->
      <div class="px-5 py-3 border-t border-dashed border-gray-300 text-center text-[10px] text-gray-400">
        Dicetak oleh Sistem — {{ printDate }}
      </div>

      <!-- Cut line -->
      <div class="flex items-center gap-2 px-3 py-1.5 border-t border-dashed border-gray-300 text-gray-300">
        <svg width="14" height="14" viewBox="0 0 14 14" fill="none"><circle cx="3" cy="3" r="2" stroke="currentColor" stroke-width="1"/><circle cx="3" cy="11" r="2" stroke="currentColor" stroke-width="1"/><path d="M5 3.5l8 7M5 10.5l8-7" stroke="currentColor" stroke-width="1"/></svg>
        <div class="flex-1 border-t border-dashed border-gray-300" />
      </div>
    </div>

    <!-- ─── SICEPAT ───────────────────────────────────────────────────────── -->
    <div v-else-if="normalizedCourier === 'sicepat'" class="label-card border border-outline-variant rounded-xl bg-white max-w-sm mx-auto overflow-hidden">
      <!-- Header -->
      <div class="px-5 pt-5 pb-4 border-b border-gray-200 flex justify-between items-start">
        <div>
          <span class="text-2xl font-black italic" style="color:#E31E24;">Sicepat</span>
          <p class="text-[10px] font-bold tracking-widest text-gray-500 uppercase">EKSPRES</p>
        </div>
        <div class="px-4 py-1.5 rounded font-black text-sm tracking-wider text-white" style="background:#E31E24;">
          {{ courierService }}
        </div>
      </div>

      <!-- Route + Barcode -->
      <div class="px-5 py-4 border-b border-gray-200 flex flex-col items-center">
        <p class="font-bold text-sm tracking-wider mb-2">{{ originCity }}-{{ destinationCity }}</p>
        <svg viewBox="0 0 200 45" class="w-full h-12" xmlns="http://www.w3.org/2000/svg">
          <rect v-for="(line, idx) in barcodeLines" :key="idx" :x="line.x" y="0" :width="line.width" height="40" fill="black" />
        </svg>
        <span class="font-mono text-xs font-bold tracking-wider mt-1">AWB: {{ courierTracking }}</span>
      </div>

      <!-- Receiver card -->
      <div class="mx-5 my-4 border border-gray-200 rounded-lg p-4">
        <p class="text-[9px] font-bold uppercase tracking-wider text-gray-400 mb-2">Penerima</p>
        <p class="font-bold text-base">{{ recipientName }}</p>
        <p class="text-xs text-gray-600 leading-snug mt-1">{{ recipientAddress }}</p>
        <div class="flex items-center gap-1 mt-2 text-xs text-gray-600">
          <svg width="12" height="12" viewBox="0 0 12 12" fill="none"><path d="M6 1a3.5 3.5 0 013.5 3.5c0 2.625-3.5 6.5-3.5 6.5S2.5 7.125 2.5 4.5A3.5 3.5 0 016 1z" stroke="currentColor" stroke-width="1"/></svg>
          {{ recipientPhone }}
        </div>
      </div>

      <!-- Sender -->
      <div class="px-5 pb-4 border-t border-dashed border-gray-200 pt-4">
        <p class="text-[9px] font-bold uppercase tracking-wider text-gray-500 mb-1">Pengirim</p>
        <p class="font-bold text-sm">Saputra Rajut</p>
        <p class="text-xs text-gray-500">Artisanal Knitwear Studio</p>
        <p class="text-xs text-gray-500">Garut, Jawa Barat</p>
        <p class="text-xs text-gray-500">0857-9999-8888</p>
      </div>
    </div>

    <!-- ─── JNE EXPRESS ──────────────────────────────────────────────────── -->
    <div v-else-if="normalizedCourier === 'jne'" class="label-card border-2 border-black bg-white max-w-sm mx-auto overflow-hidden">
      <!-- Header -->
      <div class="grid grid-cols-2 border-b-2 border-black">
        <div class="p-4 flex items-center justify-center border-r-2 border-black">
          <span class="font-black text-2xl tracking-wider">JNE</span>
        </div>
        <div class="p-4 flex flex-col items-center justify-center">
          <span class="font-black text-3xl tracking-wide">{{ courierService }}</span>
          <span class="text-[10px] text-gray-500 font-medium">Reguler</span>
        </div>
      </div>

      <!-- Route + Barcode -->
      <div class="p-4 border-b-2 border-black">
        <div class="flex items-center justify-between mb-3 font-black text-base">
          <span>{{ originCity }}</span>
          <span>→</span>
          <span>{{ destinationCity }}</span>
        </div>
        <svg viewBox="0 0 200 45" class="w-full h-12" xmlns="http://www.w3.org/2000/svg">
          <rect v-for="(line, idx) in barcodeLines" :key="idx" :x="line.x" y="0" :width="line.width" height="40" fill="black" />
        </svg>
        <p class="text-center font-mono text-xs font-bold tracking-widest mt-1">{{ courierTracking }}</p>
      </div>

      <!-- Receiver / Sender side-by-side -->
      <div class="grid grid-cols-2 border-b-2 border-black min-h-[120px]">
        <div class="p-3 border-r-2 border-black">
          <p class="text-[8px] font-bold uppercase tracking-wider text-gray-500 mb-1">PENERIMA</p>
          <p class="font-bold text-sm leading-tight">{{ recipientName }}</p>
          <p class="text-xs text-gray-600 leading-snug mt-1">{{ recipientAddress }}</p>
          <p class="text-xs text-gray-500 mt-2">Tel: {{ recipientPhone }}</p>
        </div>
        <div class="p-3">
          <p class="text-[8px] font-bold uppercase tracking-wider text-gray-500 mb-1">PENGIRIM</p>
          <p class="font-bold text-sm leading-tight">Saputra Rajut</p>
          <p class="text-xs text-gray-600 leading-snug mt-1">Jl. Cihampelas No. 45<br/>Bandung, Jawa Barat 40116</p>
          <p class="text-xs text-gray-500 mt-2">Tel: 0857-1122-3344</p>
        </div>
      </div>

      <!-- Meta row -->
      <div class="grid grid-cols-3 border-b-2 border-black">
        <div class="p-3 border-r border-black text-center">
          <p class="text-[8px] text-gray-500 uppercase font-bold mb-1">BERAT</p>
          <p class="font-bold text-sm">{{ weight }}</p>
        </div>
        <div class="p-3 border-r border-black text-center">
          <p class="text-[8px] text-gray-500 uppercase font-bold mb-1">QTY</p>
          <p class="font-bold text-sm">{{ qty }}</p>
        </div>
        <div class="p-3 text-center">
          <p class="text-[8px] text-gray-500 uppercase font-bold mb-1">ISI PAKET</p>
          <p class="font-bold text-xs">Pakaian Rajut</p>
        </div>
      </div>

      <!-- Fragile warning -->
      <div class="py-2.5 text-center font-black text-xs tracking-widest border-b border-black">
        JANGAN DIBANTING - FRAGILE
      </div>
    </div>

    <!-- ─── POS INDONESIA / GOSEND ────────────────────────────────────────── -->
    <div v-else class="label-card border border-outline-variant rounded-xl bg-white max-w-sm mx-auto overflow-hidden">
      <!-- Header -->
      <div class="grid grid-cols-2 border-b border-dashed border-gray-300 p-4">
        <div class="border-r border-dashed border-gray-300 pr-4">
          <p class="font-black text-sm tracking-wider uppercase">{{ courierNameDisplay }}</p>
          <p class="text-[10px] font-bold text-gray-500 uppercase tracking-wider mt-0.5">{{ courierService }}</p>
        </div>
        <div class="pl-4 text-right">
          <p class="font-black text-sm">Saputra Rajut</p>
          <p class="text-[10px] text-gray-500">{{ printDate }}</p>
        </div>
      </div>

      <!-- Big tracking number -->
      <div class="py-8 px-5 flex flex-col items-center border-b border-gray-200">
        <p class="font-mono font-black text-xl tracking-widest text-center">{{ courierTracking }}</p>
      </div>

      <!-- Receiver -->
      <div class="p-4 border-b border-gray-200">
        <div class="flex justify-between items-start mb-2">
          <p class="font-bold text-base">{{ recipientName }}</p>
          <span class="text-[9px] font-bold border border-gray-300 px-1.5 py-0.5 rounded text-gray-400">PENERIMA</span>
        </div>
        <p class="text-xs text-gray-600 leading-relaxed">{{ recipientAddress }}</p>
        <div class="flex justify-between items-end mt-3">
          <p class="font-black text-xl">{{ recipientCity }}</p>
          <div class="border border-gray-300 px-2 py-1 rounded text-sm font-bold text-gray-600">{{ recipientPostcode }}</div>
        </div>
      </div>

      <!-- Sender footer -->
      <div class="px-4 py-4">
        <div class="flex items-center gap-1 text-[9px] font-bold uppercase tracking-wider text-gray-400 mb-2">
          <svg width="10" height="10" viewBox="0 0 10 10" fill="none"><circle cx="5" cy="5" r="4" stroke="currentColor" stroke-width="1"/><path d="M5 3v2.5l1.5 1" stroke="currentColor" stroke-width="1" stroke-linecap="round"/></svg>
          PENGIRIM
        </div>
        <p class="font-bold text-sm">Saputra Rajut</p>
        <p class="text-xs text-gray-500">Bandung, Jawa Barat</p>
        <p class="text-xs text-gray-500">0812-3456-7890</p>
        <div class="flex items-center justify-between mt-3">
          <p class="text-[9px] text-gray-400">Simpan resi ini sebagai bukti pengiriman valid.</p>
          <svg width="14" height="14" viewBox="0 0 14 14" fill="none"><path d="M7 1l1.5 4h4l-3 2.5 1 4L7 9l-3.5 2.5 1-4L1.5 5h4L7 1z" stroke="currentColor" stroke-width="1" fill="none"/></svg>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { AdminOrder, WholesaleOrder } from '~/types'

interface Props {
  order?: AdminOrder | WholesaleOrder | null
  // Allow overrides for standalone print page
  courierName?: string
  trackingNumber?: string
  service?: string
  recipientNameOverride?: string
  recipientPhoneOverride?: string
  recipientAddressOverride?: string
}

const props = withDefaults(defineProps<Props>(), {
  order: null,
  courierName: '',
  trackingNumber: '',
  service: '',
})

// ─── Derived courier info ────────────────────────────────────────────────────
const courierNameRaw = computed(() => {
  if (props.courierName) return props.courierName
  if (props.order && 'courier' in props.order && props.order.courier) {
    if (typeof props.order.courier === 'string') return props.order.courier
    if (typeof props.order.courier === 'object' && (props.order.courier as any)?.name) return (props.order.courier as any).name
  }
  if (props.order && (props.order as any)?.courierObj?.name) return (props.order as any).courierObj.name
  return 'J&T Express'
})

const normalizedCourier = computed(() => {
  const name = courierNameRaw.value.toLowerCase()
  if (name.includes('j&t') || name.includes('jt express') || name.includes('j&t express') || name.includes('jt')) return 'jt'
  if (name.includes('sicepat') || name.includes('si')) return 'sicepat'
  if (name.includes('jne')) return 'jne'
  if (name.includes('pos') || name.includes('gosend')) return 'pos'
  return 'jt'
})

const courierService = computed(() => {
  if (props.service) return props.service
  if (props.order && (props.order as any)?.courierService) return (props.order as any).courierService
  if (props.order && typeof (props.order as any)?.courier === 'object' && (props.order as any)?.courier?.service) {
    return (props.order as any).courier.service
  }
  return 'REG'
})

const courierTracking = computed(() => {
  if (props.trackingNumber) return props.trackingNumber
  if (props.order) {
    const o = props.order as any
    return o.resiNumber || o.trackingNumber || o.biteshipWaybillId || o.biteshipTrackingId || o.courier?.trackingNumber || o.courierObj?.trackingNumber || '—'
  }
  return '—'
})

const courierNameDisplay = computed(() => {
  const name = courierNameRaw.value
  if (name.toLowerCase().includes('gosend')) return 'GoSend'
  if (name.toLowerCase().includes('pos')) return 'POS INDONESIA'
  return name
})

const originCity = computed(() => 'BDO')
const destinationCity = computed(() => {
  const addr = recipientAddress.value || ''
  const parts = addr.split(',')
  if (parts.length >= 2) {
    const last = parts[parts.length - 1]
    return last ? last.trim().toUpperCase() : 'JKT'
  }
  return 'JKT'
})

// ─── Recipient info ──────────────────────────────────────────────────────────
const recipientName = computed(() => {
  if (props.recipientNameOverride) return props.recipientNameOverride
  if (props.order && 'customerName' in props.order && props.order.customerName) return props.order.customerName
  if (props.order && 'resellerName' in props.order && props.order.resellerName) return props.order.resellerName
  return 'Penerima'
})

const recipientPhone = computed(() => {
  if (props.recipientPhoneOverride) return props.recipientPhoneOverride
  if (props.order && 'customerPhone' in props.order && props.order.customerPhone) return props.order.customerPhone
  if (props.order && 'contactWhatsapp' in props.order && props.order.contactWhatsapp) return props.order.contactWhatsapp
  return '—'
})

const recipientAddress = computed(() => {
  if (props.recipientAddressOverride) return props.recipientAddressOverride
  if (props.order && 'customerAddress' in props.order && props.order.customerAddress) return props.order.customerAddress
  if (props.order && 'shippingAddress' in (props.order as any) && (props.order as any).shippingAddress) return (props.order as any).shippingAddress
  if (props.order && 'resellerCity' in props.order && props.order.resellerCity) return props.order.resellerCity
  return '—'
})

const recipientCity = computed(() => {
  const addr = recipientAddress.value || ''
  const parts = addr.split(',')
  if (parts.length >= 2) {
    const cityPart = parts[parts.length - 2]
    return cityPart ? cityPart.trim() : addr
  }
  return addr
})

const recipientPostcode = computed(() => {
  const match = (recipientAddress.value || '').match(/\d{5}/)
  return match ? match[0] : '40116'
})

// ─── Package metadata ────────────────────────────────────────────────────────
const weight = computed(() => '1.5 kg')
const qty = computed(() => {
  if (props.order && 'items' in props.order && props.order.items) {
    const total = props.order.items.reduce((s: number, i: any) => s + (i.qty ?? i.qtyDozen ?? 1), 0)
    return `${total} pcs`
  }
  return '1 pcs'
})
const ongkir = computed(() => {
  const cost = (props.order as any)?.shippingCost || (props.order as any)?.courier?.shippingCost || (props.order as any)?.courierObj?.shippingCost || 0
  return new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 }).format(cost)
})
const packageContents = computed(() => {
  if (props.order && 'items' in props.order && props.order.items && props.order.items.length > 0) {
    const firstItem = props.order.items[0]
    return firstItem ? firstItem.title : 'Sweater'
  }
  return 'Sweater'
})

// ─── Barcode generation ──────────────────────────────────────────────────────
const barcodeLines = computed(() => {
  const cleanSeed = courierTracking.value.replace(/\D/g, '')
  const seed = cleanSeed ? cleanSeed.split('').map(Number) : [1, 2, 3, 4, 5]
  const len = seed.length || 5
  const lines = []
  let x = 2
  for (let i = 0; i < 40; i++) {
    const val = seed[i % len] ?? 0
    const w = val % 3 === 0 ? 4 : 2
    if (val % 2 === 0) {
      lines.push({ x, width: w })
    }
    const nextVal = seed[(i + 1) % len] ?? 0
    x += w + (nextVal % 2 === 0 ? 1 : 2)
    if (x > 195) break
  }
  return lines
})

const printDate = computed(() => {
  return new Date().toLocaleDateString('id-ID', { day: 'numeric', month: 'short', year: 'numeric' })
})
</script>

<style scoped>
.label-card {
  font-family: 'Plus Jakarta Sans', sans-serif;
}

@media print {
  .shipping-label-root {
    width: 100%;
  }
  .label-card {
    border: none !important;
    border-radius: 0 !important;
    max-width: 100% !important;
    box-shadow: none !important;
  }
}
</style>
