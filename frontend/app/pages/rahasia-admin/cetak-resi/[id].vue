<template>
  <!-- Full-bleed print page — no admin sidebar -->
  <div class="min-h-screen bg-[#F8F7F4] flex flex-col" id="cetak-resi-page">

    <!-- Minimal topbar (visible on screen, hidden on print) -->
    <div class="print:hidden flex items-center justify-between px-6 py-3.5 bg-white border-b border-outline-variant shadow-xs">
      <div class="flex items-center gap-4">
        <button
          @click="goBack"
          class="flex items-center gap-1.5 px-3 py-1.5 border border-outline-variant rounded-[4px] text-xs font-bold hover:bg-surface-container text-on-surface transition-colors cursor-pointer"
        >
          &larr; Kembali
        </button>
        <div class="flex items-center gap-2">
          <Printer class="w-4 h-4 text-primary" />
          <span class="font-display font-bold text-sm text-primary">Cetak Label Resi &amp; Faktur Pesanan</span>
        </div>
      </div>

      <div class="flex items-center gap-3">
        <!-- View mode toggles on screen -->
        <div class="bg-surface-container p-0.5 rounded border border-outline-variant flex text-xs">
          <button
            type="button"
            :class="['px-3 py-1 font-bold rounded', activeTab === 'all' ? 'bg-primary text-white' : 'text-on-surface hover:text-primary']"
            @click="activeTab = 'all'"
          >
            Label &amp; Invoice
          </button>
          <button
            type="button"
            :class="['px-3 py-1 font-bold rounded', activeTab === 'label' ? 'bg-primary text-white' : 'text-on-surface hover:text-primary']"
            @click="activeTab = 'label'"
          >
            Hanya Label Resi
          </button>
          <button
            type="button"
            :class="['px-3 py-1 font-bold rounded', activeTab === 'invoice' ? 'bg-primary text-white' : 'text-on-surface hover:text-primary']"
            @click="activeTab = 'invoice'"
          >
            Hanya Invoice
          </button>
        </div>

        <button
          @click="doPrint"
          class="flex items-center gap-2 px-5 py-2 bg-primary text-white font-bold text-xs rounded-[4px] hover:bg-primary-container shadow-sm transition-all"
          id="cetak-resi-print-btn"
        >
          <svg width="14" height="14" viewBox="0 0 16 16" fill="none"><path d="M4 6V2h8v4M4 12H2V7a1 1 0 011-1h10a1 1 0 011 1v5h-2M4 10h8v4H4v-4z" stroke="currentColor" stroke-width="1.4" stroke-linejoin="round"/></svg>
          Cetak Dokumen
        </button>
      </div>
    </div>

    <!-- Print preview hint bar -->
    <div v-if="order" class="print:hidden px-6 py-2.5 bg-surface-container-low border-b border-outline-variant/60 flex items-center justify-between text-xs font-mono text-on-surface-variant">
      <span>Pesanan: <b class="text-primary">#{{ orderNumberDisplay }}</b> | Pembeli: <b>{{ buyerName }}</b></span>
      <div class="flex items-center gap-4">
        <span>Kurir: <b class="uppercase">{{ courierNameDisplay }}</b> ({{ courierServiceDisplay }})</span>
        <span>Resi: <b class="font-mono text-primary font-bold">{{ resiNumberDisplay }}</b></span>
      </div>
    </div>

    <!-- Label & Invoice preview area -->
    <div class="flex-1 flex flex-col items-center justify-start px-4 py-8 bg-[#F5F3EE] print:bg-white print:px-0 print:py-0">
      <div v-if="isLoading" class="mt-24 w-10 h-10 border-2 border-outline-variant border-t-primary rounded-full animate-spin" />

      <div v-else-if="!order" class="mt-24 text-center space-y-3">
        <h2 class="font-display font-bold text-xl text-primary">Pesanan tidak ditemukan</h2>
        <NuxtLink to="/rahasia-admin/orders" class="text-primary font-bold text-sm hover:underline">&larr; Kembali ke Daftar Pesanan</NuxtLink>
      </div>

      <div v-else id="label-print-area" class="w-full max-w-2xl space-y-6 print:space-y-8">
        
        <!-- 1. LABEL PENGIRIMAN THERMAL (10x15cm) -->
        <div v-if="activeTab === 'all' || activeTab === 'label'" class="bg-white rounded-lg shadow-sm print:shadow-none">
          <ShippingLabel :order="order" />
        </div>

        <!-- 2. DETAIL PESANAN & INVOICE CETAK -->
        <div v-if="activeTab === 'all' || activeTab === 'invoice'" class="bg-white rounded-lg border border-outline-variant p-6 space-y-5 shadow-sm print:shadow-none print:border-black text-xs font-body">
          
          <!-- Header -->
          <div class="flex items-start justify-between border-b border-outline-variant pb-4">
            <div>
              <h2 class="text-lg font-display font-black text-primary uppercase">SAPUTRA RAJUT</h2>
              <p class="text-[11px] text-on-surface-variant font-medium">Produsen &amp; Grosir Pakaian Rajut Berkualitas</p>
              <p class="text-[11px] text-on-surface-variant">Sentra Rajut Binong Jati No. 42, Bandung | WA: 081234567890</p>
            </div>
            <div class="text-right space-y-0.5">
              <span class="text-[10px] font-mono font-bold uppercase text-on-surface-variant">FAKTUR PESANAN</span>
              <p class="font-mono text-base font-bold text-primary">#{{ orderNumberDisplay }}</p>
              <p class="text-[10px] text-on-surface-variant">Dicetak: {{ printDate }}</p>
            </div>
          </div>

          <!-- Customer & Order Metadata -->
          <div class="grid grid-cols-2 gap-4 bg-surface-container-low p-3.5 rounded border border-outline-variant/60">
            <div class="space-y-1">
              <span class="text-[10px] font-mono font-bold uppercase text-on-surface-variant">Tujuan Pengiriman:</span>
              <p class="font-bold text-sm text-on-surface">{{ buyerName }}</p>
              <p class="text-on-surface-variant font-mono">{{ buyerPhone }}</p>
              <p class="text-on-surface leading-snug">{{ buyerAddress }}</p>
            </div>
            <div class="space-y-1 text-right">
              <span class="text-[10px] font-mono font-bold uppercase text-on-surface-variant">Detail Pengiriman &amp; Pembayaran:</span>
              <p class="font-bold text-on-surface">Kurir: {{ courierNameDisplay }} ({{ courierServiceDisplay }})</p>
              <p class="font-mono font-bold text-primary">Resi: {{ resiNumberDisplay }}</p>
              <p class="text-on-surface-variant">Pembayaran: {{ paymentMethodDisplay }}</p>
              <p class="font-bold text-green-800 uppercase text-[11px]">STATUS: {{ statusDisplay }}</p>
            </div>
          </div>

          <!-- Items Table -->
          <table class="w-full text-left border-collapse text-xs">
            <thead>
              <tr class="border-b-2 border-outline-variant text-on-surface font-bold uppercase text-[11px]">
                <th class="py-2">Produk</th>
                <th class="py-2">Varian / Ukuran</th>
                <th class="py-2 text-center">Qty</th>
                <th class="py-2 text-right">Harga</th>
                <th class="py-2 text-right">Subtotal</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="(item, idx) in formattedItems" :key="idx" class="border-b border-outline-variant/60">
                <td class="py-2.5 font-semibold text-on-surface">{{ item.title }}</td>
                <td class="py-2.5 text-on-surface-variant">Warna: {{ item.colorName }} | Ukuran: {{ item.size }}</td>
                <td class="py-2.5 text-center font-bold">{{ item.qty }}</td>
                <td class="py-2.5 text-right font-mono">{{ formatRupiah(item.price) }}</td>
                <td class="py-2.5 text-right font-mono font-bold text-primary">{{ formatRupiah(item.subtotal) }}</td>
              </tr>
              <tr v-if="formattedItems.length === 0">
                <td colspan="5" class="py-3 text-center text-on-surface-variant italic">Item paket pesanan</td>
              </tr>
            </tbody>
          </table>

          <!-- Financial Summary -->
          <div class="flex justify-end pt-2">
            <div class="w-64 space-y-1.5 text-xs">
              <div class="flex justify-between text-on-surface-variant">
                <span>Subtotal Produk:</span>
                <span class="font-mono font-bold text-on-surface">{{ formatRupiah(calculatedSubtotal) }}</span>
              </div>
              <div class="flex justify-between text-on-surface-variant">
                <span>Ongkos Kirim ({{ courierNameDisplay }}):</span>
                <span class="font-mono font-bold text-on-surface">{{ formatRupiah(calculatedShippingCost) }}</span>
              </div>
              <div v-if="calculatedDiscount > 0" class="flex justify-between text-green-700 font-bold">
                <span>Diskon Voucher:</span>
                <span class="font-mono">-{{ formatRupiah(calculatedDiscount) }}</span>
              </div>
              <div class="flex justify-between border-t-2 border-outline-variant pt-2 text-sm font-bold text-primary">
                <span>Total Tagihan:</span>
                <span class="font-mono text-base">{{ formatRupiah(calculatedTotal) }}</span>
              </div>
            </div>
          </div>

          <div class="border-t border-outline-variant pt-4 text-center text-[10px] text-on-surface-variant">
            Faktur &amp; Resi Resmi Dicetak dari Sistem Administrasi <strong>Saputra Rajut</strong> — {{ printDate }}
          </div>
        </div>

      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAdminOrders } from '~/composables/useAdminOrders'
import { useAdminWholesaleOrders } from '~/composables/useAdminWholesaleOrders'
import { formatRupiah } from '~/utils/pricing'
import ShippingLabel from '~/components/ui/ShippingLabel.vue'
import { Printer } from 'lucide-vue-next'
import type { AdminOrder, WholesaleOrder } from '~/types'

definePageMeta({ layout: false, middleware: 'admin' })
useSeoMeta({ title: 'Cetak Resi & Faktur — Admin Saputra Rajut', robots: 'noindex,nofollow' })

const route = useRoute()
const router = useRouter()
const { getOrderById } = useAdminOrders()
const { getWholesaleOrderById } = useAdminWholesaleOrders()

const order = ref<AdminOrder | WholesaleOrder | null>(null)
const isLoading = ref(true)
const activeTab = ref<'all' | 'label' | 'invoice'>('all')

onMounted(async () => {
  const id = route.params.id as string
  const type = route.query.type as string

  if (type === 'wholesale') {
    order.value = (await getWholesaleOrderById(id)) ?? null
  } else {
    order.value = (await getOrderById(id)) ?? null
  }
  isLoading.value = false
})

const orderNumberDisplay = computed(() => {
  return order.value?.orderNumber || '—'
})

const buyerName = computed(() => {
  if (!order.value) return 'Pelanggan'
  const o = order.value as any
  return o.customerName || o.resellerName || o.contactPerson || 'Pelanggan'
})

const buyerPhone = computed(() => {
  if (!order.value) return '-'
  const o = order.value as any
  return o.customerPhone || o.whatsapp || o.contactWhatsapp || '-'
})

const buyerAddress = computed(() => {
  if (!order.value) return '-'
  const o = order.value as any
  return o.customerAddress || o.shippingAddress || o.resellerCity || '-'
})

const courierNameDisplay = computed(() => {
  if (!order.value) return 'J&T Express'
  const o = order.value as any
  if (typeof o.courier === 'string') return o.courier
  if (typeof o.courier === 'object' && o.courier?.name) return o.courier.name
  return o.courierObj?.name || 'J&T Express'
})

const courierServiceDisplay = computed(() => {
  if (!order.value) return 'Reguler'
  const o = order.value as any
  if (o.courierService) return o.courierService
  if (typeof o.courier === 'object' && o.courier?.service) return o.courier.service
  return 'Reguler'
})

const resiNumberDisplay = computed(() => {
  if (!order.value) return '—'
  const o = order.value as any
  return o.resiNumber || o.trackingNumber || o.biteshipWaybillId || o.courier?.trackingNumber || o.courierObj?.trackingNumber || '—'
})

const paymentMethodDisplay = computed(() => {
  if (!order.value) return 'Lunas'
  const o = order.value as any
  return o.paymentMethod || 'Lunas Midtrans'
})

const statusDisplay = computed(() => {
  if (!order.value) return 'Baru'
  const o = order.value as any
  return `${o.status || 'Baru'} (${o.paymentStatus || 'Paid'})`
})

const formattedItems = computed(() => {
  if (!order.value || !order.value.items) return []
  return (order.value.items as any[]).map((item) => {
    const qty = item.qty || item.qtyDozen || 1
    const price = item.price || item.pricePerDozen || item.pricePerPcs || 0
    const subtotal = item.subtotal || (qty * price)
    return {
      title: item.title || 'Pakaian Rajut',
      colorName: item.colorName || item.color || '-',
      size: item.size || 'All Size',
      qty,
      price,
      subtotal
    }
  })
})

const calculatedSubtotal = computed(() => {
  if (!order.value) return 0
  const o = order.value as any
  if (o.subtotal) return o.subtotal
  return formattedItems.value.reduce((acc, item) => acc + item.subtotal, 0)
})

const calculatedShippingCost = computed(() => {
  if (!order.value) return 0
  const o = order.value as any
  return o.shippingCost || o.courier?.shippingCost || o.courierObj?.shippingCost || 0
})

const calculatedDiscount = computed(() => {
  if (!order.value) return 0
  const o = order.value as any
  return o.discountAmount || 0
})

const calculatedTotal = computed(() => {
  if (!order.value) return 0
  const o = order.value as any
  return o.totalAmount || o.total || (calculatedSubtotal.value + calculatedShippingCost.value - calculatedDiscount.value)
})

const printDate = computed(() => {
  return new Date().toLocaleDateString('id-ID', {
    day: 'numeric',
    month: 'short',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit'
  })
})

function goBack() {
  const type = route.query.type as string
  if (type === 'wholesale') {
    router.push('/rahasia-admin/resellers/orders')
  } else {
    router.push(`/rahasia-admin/orders/${route.params.id}`)
  }
}

function doPrint() {
  if (typeof window !== 'undefined') {
    window.print()
  }
}
</script>

<style>
@media print {
  body {
    background: white !important;
    color: black !important;
  }
  .print\:hidden {
    display: none !important;
  }
  #label-print-area {
    display: block !important;
    width: 100% !important;
    max-width: 100% !important;
    margin: 0 !important;
    padding: 0 !important;
  }
}
</style>
