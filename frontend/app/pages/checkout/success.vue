<template>
  <div class="bg-surface min-h-screen flex items-center justify-center py-12 px-4">
    <div class="w-full max-w-xl bg-surface-container-lowest border border-outline-variant rounded-[4px] p-6 sm:p-8 text-center shadow-ambient relative overflow-hidden space-y-6">

      <!-- Success Icon Header -->
      <div
        :class="[
          'w-16 h-16 mx-auto rounded-full flex items-center justify-center border transition-all duration-300',
          isPaidState ? 'bg-green-100 border-green-300 text-green-700' : 'bg-primary/10 border-primary/20 text-primary'
        ]"
      >
        <CheckCircle2 v-if="isPaidState" class="w-8 h-8" />
        <Package v-else class="w-8 h-8" />
      </div>

      <!-- Headline & Details -->
      <div class="space-y-1">
        <h1 class="font-display font-extrabold text-2xl sm:text-3xl text-primary">
          {{ isPaidState ? 'Pembayaran Berhasil Diverifikasi!' : 'Pesanan Berhasil Dibuat!' }}
        </h1>
        <p class="text-xs sm:text-sm text-on-surface-variant max-w-md mx-auto">
          Terima kasih <strong class="text-on-surface font-bold">{{ customerName }}</strong>,
          {{ isPaidState ? 'pembayaran Anda telah lunas dan pesanan sedang dipersiapkan untuk dikirim.' : 'pesanan Anda telah tercatat di sistem kami.' }}
        </p>
      </div>

      <!-- Live Paid Notification Banner -->
      <div v-if="isPaidState" class="p-3 bg-green-50 border border-green-200 rounded-[4px] text-green-900 text-xs font-bold flex items-center justify-center gap-2">
        <CheckCircle2 class="w-4 h-4 text-green-700 shrink-0" />
        <span>Status Pembayaran: <strong>LUNAS (Auto-Verified)</strong></span>
      </div>

      <!-- Order Number & Total Tagihan -->
      <div class="grid grid-cols-2 gap-3 p-3.5 bg-surface-container-low border border-outline-variant/60 rounded-[4px] text-left">
        <div>
          <span class="text-[10px] font-mono font-bold uppercase tracking-wider text-on-surface-variant block">Nomor Pesanan</span>
          <span class="font-mono-price text-base sm:text-lg text-primary font-bold">{{ orderNo }}</span>
        </div>
        <div class="text-right">
          <span class="text-[10px] font-mono font-bold uppercase tracking-wider text-on-surface-variant block">Total Pembayaran</span>
          <span class="font-mono-price text-base sm:text-lg text-secondary font-bold">{{ formatRupiah(totalAmount) }}</span>
        </div>
      </div>

      <!-- CHANNEL-SPECIFIC PAYMENT INSTRUCTIONS (Shown when pending payment) -->

      <!-- 1. MANDIRI E-CHANNEL (Biller Code + Bill Key) -->
      <div v-if="isMandiriEchannel && !isPaidState" class="bg-surface-container-low/70 border border-outline-variant rounded-[4px] p-5 text-left space-y-4">
        <div class="flex items-center justify-between border-b border-outline-variant/60 pb-3">
          <div class="flex items-center gap-3">
            <PaymentBrandLogo name="mandiri" size="sm" class="shadow-2xs rounded" />
            <div>
              <h3 class="font-display font-bold text-sm text-primary">Mandiri Livin' Bill Payment</h3>
              <p class="text-[10px] text-on-surface-variant">Pembayaran via E-Channel Multi Payment</p>
            </div>
          </div>
          <span class="text-[10px] font-mono font-bold px-2 py-0.5 rounded bg-amber-100 text-amber-900 shrink-0">Menunggu Bayar</span>
        </div>

        <div class="space-y-3">
          <div class="bg-white p-3.5 rounded border border-outline-variant flex items-center justify-between gap-2">
            <div>
              <span class="text-[10px] font-mono text-on-surface-variant block font-bold">Kode Perusahaan (Biller Code)</span>
              <span class="font-mono text-base sm:text-lg font-extrabold text-primary tracking-wide">{{ billerCode || '70012' }}</span>
            </div>
            <button
              type="button"
              class="h-8 px-3 rounded bg-surface-container border border-outline text-primary font-bold text-xs hover:bg-surface-container-high transition-all flex items-center gap-1 shrink-0"
              @click="copyToClipboard(billerCode || '70012', 'Biller Code')"
            >
              {{ copiedField === 'Biller Code' ? '✓ Tersalin' : 'Salin' }}
            </button>
          </div>

          <div class="bg-white p-3.5 rounded border border-outline-variant flex items-center justify-between gap-2">
            <div>
              <span class="text-[10px] font-mono text-on-surface-variant block font-bold">Nomor Tagihan (Bill Key)</span>
              <span class="font-mono text-base sm:text-lg font-extrabold text-primary tracking-wider">{{ billKey || vaNumber || '990128912093' }}</span>
            </div>
            <button
              type="button"
              class="h-8 px-3 rounded bg-primary text-white font-bold text-xs hover:bg-primary/90 transition-all flex items-center gap-1 shrink-0"
              @click="copyToClipboard(billKey || vaNumber || '990128912093', 'Bill Key')"
            >
              {{ copiedField === 'Bill Key' ? '✓ Tersalin' : 'Salin Bill Key' }}
            </button>
          </div>
        </div>

        <div class="text-[11px] text-on-surface-variant bg-surface p-3 rounded border border-outline-variant/60 space-y-1">
          <p class="font-bold text-on-surface">Cara Pembayaran di Aplikasi Livin' by Mandiri:</p>
          <ol class="list-decimal list-inside space-y-0.5">
            <li>Buka Livin' by Mandiri, pilih menu <strong>Bayar</strong> &rarr; <strong>Buat Pembayaran Baru</strong>.</li>
            <li>Pilih <strong>Multi Payment</strong> atau cari <strong>Saputra Rajut / Midtrans (70012)</strong>.</li>
            <li>Masukkan <strong>Nomor Tagihan (Bill Key)</strong> di atas lalu konfirmasi pembayaran.</li>
          </ol>
        </div>
      </div>

      <!-- 2. STANDARD BANK VA (BCA / BNI / BRI / PERMATA / CIMB) -->
      <div v-else-if="isStandardBankVA && !isPaidState" class="bg-surface-container-low/70 border border-outline-variant rounded-[4px] p-5 text-left space-y-4">
        <div class="flex items-center justify-between border-b border-outline-variant/60 pb-3">
          <div class="flex items-center gap-3">
            <PaymentBrandLogo :name="bankName || 'bca'" size="sm" class="shadow-2xs rounded" />
            <div>
              <h3 class="font-display font-bold text-sm text-primary">Virtual Account {{ (bankName || 'BCA').toUpperCase() }}</h3>
              <p class="text-[10px] text-on-surface-variant font-mono">Batas Waktu: 24 Jam</p>
            </div>
          </div>
          <span class="text-[10px] font-mono font-bold px-2 py-0.5 rounded bg-amber-100 text-amber-900 shrink-0">Menunggu Bayar</span>
        </div>

        <div class="bg-white p-4 rounded border border-outline-variant flex items-center justify-between gap-3">
          <div>
            <span class="text-[10px] font-mono text-on-surface-variant block font-bold">Nomor Virtual Account {{ (bankName || 'BCA').toUpperCase() }}</span>
            <span class="font-mono text-lg sm:text-xl font-extrabold text-primary tracking-wider">{{ vaNumber || '880128912093120' }}</span>
          </div>
          <button
            type="button"
            class="h-9 px-4 rounded bg-primary text-white font-bold text-xs hover:bg-primary/90 transition-all flex items-center gap-1 shrink-0"
            @click="copyToClipboard(vaNumber || '880128912093120', 'Nomor VA')"
          >
            <span>{{ copiedField === 'Nomor VA' ? '✓ Tersalin' : 'Salin VA' }}</span>
          </button>
        </div>

        <div class="text-[11px] text-on-surface-variant bg-surface p-3 rounded border border-outline-variant/60 space-y-1">
          <p class="font-bold text-on-surface">Petunjuk Transfer {{ (bankName || 'BCA').toUpperCase() }}:</p>
          <p class="leading-relaxed">
            Transfer tepat sesuai total tagihan melalui Mobile Banking (m-BCA, BRImo, BNI Mobile, OCTO Mobile), Internet Banking, atau ATM ke nomor Virtual Account di atas.
          </p>
        </div>
      </div>

      <!-- 3. GOPAY / SHOPEEPAY E-WALLET -->
      <div v-else-if="isEWallet && !isPaidState" class="bg-surface-container-low/70 border border-outline-variant rounded-[4px] p-5 text-center space-y-4">
        <div class="flex items-center justify-between border-b border-outline-variant/60 pb-3 text-left">
          <div class="flex items-center gap-3">
            <PaymentBrandLogo :name="isGoPay ? 'gopay' : 'shopeepay'" size="sm" class="shadow-2xs rounded" />
            <div>
              <h3 class="font-display font-bold text-sm text-primary">Pembayaran {{ isGoPay ? 'GoPay' : 'ShopeePay' }}</h3>
              <p class="text-[10px] text-on-surface-variant">Scan QR Code atau Buka Aplikasi E-Wallet</p>
            </div>
          </div>
          <span class="text-[10px] font-mono font-bold px-2 py-0.5 rounded bg-amber-100 text-amber-900 shrink-0">Scan &amp; Pay</span>
        </div>

        <!-- Interactive / Rendered QR Code Container -->
        <div class="py-2">
          <div class="w-52 h-52 mx-auto bg-white p-3 rounded-lg border-2 border-primary/30 flex items-center justify-center shadow-sm relative group">
            <img
              v-if="displayQrImage"
              :src="displayQrImage"
              alt="QR Code Pembayaran"
              class="w-full h-full object-contain"
            />
            <div v-else class="w-full h-full flex flex-col items-center justify-center bg-gray-50 text-gray-700 text-center p-2 rounded">
              <PaymentBrandLogo :name="isGoPay ? 'gopay' : 'shopeepay'" size="sm" class="mb-1" />
              <span class="font-mono text-[10px] font-bold text-primary">QR CODE {{ isGoPay ? 'GOPAY' : 'SHOPEEPAY' }}</span>
              <span class="text-[9px] text-gray-500 mt-1">Scan menggunakan aplikasi {{ isGoPay ? 'GoPay / Gojek' : 'Shopee' }}</span>
            </div>
          </div>
          <p class="text-[11px] text-on-surface-variant font-mono mt-2">Kode QR Berlaku Selama 15 Menit</p>
        </div>

        <!-- Deeplink button for Mobile users -->
        <div v-if="deeplinkUrl" class="pt-1">
          <a
            :href="deeplinkUrl"
            target="_blank"
            rel="noopener"
            :class="[
              'inline-flex items-center justify-center gap-2 w-full py-2.5 px-4 font-bold text-xs rounded transition-colors text-white shadow-sm',
              isGoPay ? 'bg-[#00AED6] hover:bg-[#0096B8]' : 'bg-[#EE4D2D] hover:bg-[#D73E1F]'
            ]"
          >
            <span>Buka Aplikasi {{ isGoPay ? 'GoPay' : 'ShopeePay' }}</span>
            <span>&rarr;</span>
          </a>
        </div>
      </div>

      <!-- 4. QRIS NATIONAL -->
      <div v-else-if="isQRIS && !isPaidState" class="bg-surface-container-low/70 border border-outline-variant rounded-[4px] p-5 text-center space-y-4">
        <div class="flex items-center justify-between border-b border-outline-variant/60 pb-3 text-left">
          <div class="flex items-center gap-3">
            <PaymentBrandLogo name="qris" size="sm" class="shadow-2xs rounded" />
            <div>
              <h3 class="font-display font-bold text-sm text-primary">Scan QRIS Standar Nasional</h3>
              <p class="text-[10px] text-on-surface-variant">Dukungan Semua Bank &amp; E-Wallet Indonesia</p>
            </div>
          </div>
          <span class="text-[10px] font-mono font-bold px-2 py-0.5 rounded bg-amber-100 text-amber-900 shrink-0">Scan &amp; Pay</span>
        </div>

        <!-- QR Code Container -->
        <div class="py-2">
          <div class="w-52 h-52 mx-auto bg-white p-3 rounded-lg border-2 border-primary/30 flex items-center justify-center shadow-sm relative group">
            <img
              v-if="displayQrImage"
              :src="displayQrImage"
              alt="QR Code QRIS"
              class="w-full h-full object-contain"
            />
            <div v-else class="w-full h-full flex flex-col items-center justify-center bg-gray-50 text-gray-700 text-center p-2 rounded">
              <PaymentBrandLogo name="qris" size="sm" class="mb-1" />
              <span class="font-mono text-[10px] font-bold text-primary">QRIS ALL PAYMENT</span>
              <span class="text-[9px] text-gray-500 mt-1">Scan via GoPay, OVO, Dana, ShopeePay, BCA Mobile, BRImo, Livin'</span>
            </div>
          </div>
          <p class="text-[11px] text-on-surface-variant font-mono mt-2">Kode QR Berlaku Selama 15 Menit</p>
        </div>
      </div>

      <!-- 5. KARTU KREDIT / DEBIT -->
      <div v-else-if="isCreditCard" class="bg-surface-container-low/70 border border-outline-variant rounded-[4px] p-5 text-left space-y-3">
        <div class="flex items-center justify-between border-b border-outline-variant/60 pb-3">
          <div class="flex items-center gap-3">
            <div class="flex items-center gap-1">
              <PaymentBrandLogo name="visa" size="xs" />
              <PaymentBrandLogo name="mastercard" size="xs" />
            </div>
            <div>
              <h3 class="font-display font-bold text-sm text-primary">Kartu Kredit / Debit Online</h3>
              <p class="text-[10px] text-on-surface-variant">Transaksi Aman dengan 3D Secure</p>
            </div>
          </div>
          <span class="text-[10px] font-mono font-bold px-2 py-0.5 rounded bg-green-100 text-green-900 shrink-0">Otomatis Lunas</span>
        </div>
        <p class="text-xs text-on-surface-variant">
          Pembayaran kartu kredit Anda telah diverifikasi oleh bank penerbit.
        </p>
      </div>

      <!-- 6. CONVENIENCE STORE (INDOMARET / ALFAMART) -->
      <div v-else-if="isCstore && !isPaidState" class="bg-surface-container-low/70 border border-outline-variant rounded-[4px] p-5 text-left space-y-4">
        <div class="flex items-center justify-between border-b border-outline-variant/60 pb-3">
          <div class="flex items-center gap-3">
            <PaymentBrandLogo :name="bankName ? bankName.toLowerCase() : 'indomaret'" size="sm" class="shadow-2xs rounded" />
            <div>
              <h3 class="font-display font-bold text-sm text-primary">Pembayaran di Kasir {{ bankName || 'Minimarket' }}</h3>
              <p class="text-[10px] text-on-surface-variant">Tunjukkan kode bayar ke kasir</p>
            </div>
          </div>
          <span class="text-[10px] font-mono font-bold px-2 py-0.5 rounded bg-amber-100 text-amber-900 shrink-0">Menunggu di Kasir</span>
        </div>

        <div class="bg-white p-4 rounded border border-outline-variant flex items-center justify-between gap-3">
          <div>
            <span class="text-[10px] font-mono text-on-surface-variant block font-bold">Kode Pembayaran Kasir</span>
            <span class="font-mono text-lg sm:text-xl font-extrabold text-primary tracking-wider">{{ vaNumber || '891028312093' }}</span>
          </div>
          <button
            type="button"
            class="h-9 px-4 rounded bg-primary text-white font-bold text-xs hover:bg-primary/90 transition-all flex items-center gap-1 shrink-0"
            @click="copyToClipboard(vaNumber || '891028312093', 'Kode Pembayaran')"
          >
            <span>{{ copiedField === 'Kode Pembayaran' ? '✓ Tersalin' : 'Salin Kode' }}</span>
          </button>
        </div>

        <p class="text-[11px] text-on-surface-variant leading-relaxed">
          Tunjukkan kode pembayaran di atas kepada kasir Indomaret / Alfamart dan lakukan pembayaran sesuai total tagihan.
        </p>
      </div>

      <!-- AUTO-SYNCING / REAL-TIME POLLING STATUS INDICATOR (Shown when waiting for payment) -->
      <div v-if="!isPaidState" class="p-3 bg-surface-container-low border border-outline-variant rounded-[4px] flex items-center justify-between gap-3 text-left">
        <div class="flex items-center gap-2.5">
          <span class="w-2.5 h-2.5 rounded-full bg-amber-500 animate-ping shrink-0"></span>
          <div>
            <p class="font-bold text-xs text-on-surface">Menunggu Verifikasi Pembayaran</p>
            <p class="text-[10px] text-on-surface-variant">Halaman akan otomatis diperbarui setelah Anda menyelesaikan pembayaran</p>
          </div>
        </div>
        <button
          type="button"
          :disabled="isCheckingStatus"
          class="px-3 py-1.5 bg-surface-container-high border border-outline-variant text-primary rounded text-xs font-bold hover:bg-surface-container transition-all flex items-center gap-1 shrink-0"
          id="btn-check-payment-status"
          @click="checkOrderStatus(true)"
        >
          <span :class="{ 'animate-spin': isCheckingStatus }">🔄</span>
          <span>{{ isCheckingStatus ? 'Cek...' : 'Periksa' }}</span>
        </button>
      </div>

      <!-- Delivery & Biteship Resi Tracking Info Card -->
      <div class="bg-primary-container/10 border-l-4 border-primary text-left p-4 rounded-[4px] space-y-1 text-xs">
        <h4 class="font-bold text-primary flex items-center gap-1.5">
          <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
          </svg>
          <span>Penerbitan Resi Otomatis ({{ courierName }} - {{ courierService }})</span>
        </h4>
        <p class="text-on-surface-variant leading-relaxed">
          {{ currentResi ? 'Resi pengiriman otomatis Anda telah aktif dan tercatat di sistem:' : (isPaidState ? 'Resi pengiriman otomatis sedang diterbitkan via ekspedisi Biteship...' : 'Setelah dana terverifikasi, nomor resi otomatis akan segera aktif dan dapat dilacak di menu Lacak Pesanan.') }}
          <strong class="font-mono text-primary font-bold block mt-1 text-sm select-all">
            Resi: {{ currentResi || (isPaidState ? 'Sedang Diproses Ekspedisi...' : 'Otomatis aktif setelah verifikasi pembayaran') }}
          </strong>
        </p>
      </div>

      <!-- Actions -->
      <div class="flex flex-col sm:flex-row gap-3 pt-2">
        <button
          type="button"
          class="flex-1 py-3 px-6 rounded-[4px] bg-primary text-on-primary font-bold text-sm hover:bg-primary-container shadow-sm transition-all"
          id="btn-track-order"
          @click="goToTracking"
        >
          Lacak Pesanan Saya &rarr;
        </button>
        <button
          type="button"
          class="flex-1 py-3 px-6 rounded-[4px] border border-outline text-on-surface font-bold text-sm hover:bg-surface-container transition-all"
          id="btn-back-to-catalog"
          @click="goToCatalog"
        >
          Kembali ke Katalog
        </button>
      </div>

    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { formatRupiah } from '~/utils/pricing'
import { useToast } from '~/composables/useToast'
import { trackOrder } from '~/services/api'
import PaymentBrandLogo from '~/components/ui/PaymentBrandLogo.vue'
import { CheckCircle2, Package } from 'lucide-vue-next'
import type { Order } from '~/types'

const route = useRoute()
const router = useRouter()
const toast = useToast()

const loadedOrder = ref<Order | null>(null)
const isCheckingStatus = ref(false)
const copiedField = ref('')
let pollingInterval: any = null

// Hydrated order properties
const orderNo = computed(() => loadedOrder.value?.orderNumber || (route.query.orderNo as string) || (route.query.orderNumber as string) || 'SR-8821')
const customerName = computed(() => loadedOrder.value?.customerName || (route.query.name as string) || 'Pelanggan')
const customerPhone = computed(() => loadedOrder.value?.customerPhone || loadedOrder.value?.whatsapp || (loadedOrder.value as any)?.phone || (route.query.phone as string) || '')
const customerEmail = computed(() => loadedOrder.value?.email || '')
const shippingAddress = computed(() => loadedOrder.value?.shippingAddress || loadedOrder.value?.customerAddress || '')

const totalAmount = computed(() => {
  if (loadedOrder.value?.totalAmount) return loadedOrder.value.totalAmount
  if (loadedOrder.value?.total) return loadedOrder.value.total
  return parseInt(route.query.total as string) || 285000
})

const courierName = computed(() => {
  if (loadedOrder.value?.courier) {
    return typeof loadedOrder.value.courier === 'object' ? (loadedOrder.value.courier as any)?.name : loadedOrder.value.courier
  }
  return (route.query.courier as string) || 'J&T Express'
})

const courierService = computed(() => {
  if (loadedOrder.value?.courierService) return loadedOrder.value.courierService
  if (typeof loadedOrder.value?.courier === 'object' && (loadedOrder.value.courier as any)?.service) {
    return (loadedOrder.value.courier as any).service
  }
  return 'Reguler'
})

const currentResi = computed(() => {
  return loadedOrder.value?.resiNumber || loadedOrder.value?.trackingNumber || loadedOrder.value?.biteshipWaybillId || (route.query.resi as string) || ''
})

const paymentMethod = computed(() => loadedOrder.value?.paymentMethod || (route.query.payment as string) || 'BCA Virtual Account')
const paymentType = computed(() => loadedOrder.value?.paymentDetails?.paymentType || (route.query.paymentType as string) || '')
const bankName = computed(() => loadedOrder.value?.paymentDetails?.bank || (route.query.bank as string) || '')
const vaNumber = computed(() => loadedOrder.value?.paymentDetails?.vaNumber || (route.query.vaNumber as string) || '')
const billKey = computed(() => loadedOrder.value?.paymentDetails?.billKey || (route.query.billKey as string) || '')
const billerCode = computed(() => loadedOrder.value?.paymentDetails?.billerCode || (route.query.billerCode as string) || '')
const qrString = computed(() => loadedOrder.value?.paymentDetails?.qrString || (route.query.qrString as string) || '')
const qrUrl = computed(() => loadedOrder.value?.paymentDetails?.qrUrl || (route.query.qrUrl as string) || '')
const deeplinkUrl = computed(() => loadedOrder.value?.paymentDetails?.deeplinkUrl || (route.query.deeplinkUrl as string) || '')

const isPaidState = computed(() => {
  if (!loadedOrder.value) return false
  const st = loadedOrder.value.status?.toLowerCase() || ''
  const ps = loadedOrder.value.paymentStatus?.toLowerCase() || ''
  return ps === 'paid' || st === 'dibayar' || st === 'diproses' || st === 'dikirim' || st === 'selesai'
})

// QR Code Resolver for ShopeePay, GoPay, and QRIS
const displayQrImage = computed(() => {
  if (qrUrl.value && qrUrl.value.startsWith('http')) return qrUrl.value
  if (qrString.value) {
    return `https://api.qrserver.com/v1/create-qr-code/?size=300x300&data=${encodeURIComponent(qrString.value)}`
  }
  if (deeplinkUrl.value) {
    return `https://api.qrserver.com/v1/create-qr-code/?size=300x300&data=${encodeURIComponent(deeplinkUrl.value)}`
  }
  if (orderNo.value) {
    return `https://api.qrserver.com/v1/create-qr-code/?size=300x300&data=${encodeURIComponent('https://saputrarajut.id/checkout/success?orderNumber=' + orderNo.value)}`
  }
  return ''
})

const isMandiriEchannel = computed(() => {
  const pt = paymentType.value.toLowerCase()
  const bn = bankName.value.toLowerCase()
  const pm = paymentMethod.value.toLowerCase()
  return pt === 'echannel' || (pt === 'bank_transfer' && bn === 'mandiri') || pm.includes('mandiri')
})

const isGoPay = computed(() => {
  const pt = paymentType.value.toLowerCase()
  const bn = bankName.value.toLowerCase()
  const pm = paymentMethod.value.toLowerCase()
  return pt === 'gopay' || bn === 'gopay' || pm.includes('gopay')
})

const isShopeePay = computed(() => {
  const pt = paymentType.value.toLowerCase()
  const bn = bankName.value.toLowerCase()
  const pm = paymentMethod.value.toLowerCase()
  return pt === 'shopeepay' || bn === 'shopeepay' || pm.includes('shopeepay') || pm.includes('shopee')
})

const isEWallet = computed(() => isGoPay.value || isShopeePay.value)

const isQRIS = computed(() => {
  if (isEWallet.value) return false
  const pt = paymentType.value.toLowerCase()
  const bn = bankName.value.toLowerCase()
  const pm = paymentMethod.value.toLowerCase()
  return pt === 'qris' || bn === 'qris' || pm.includes('qris')
})

const isCreditCard = computed(() => {
  const pt = paymentType.value.toLowerCase()
  const pm = paymentMethod.value.toLowerCase()
  return pt === 'credit_card' || pt === 'card' || pm.includes('kartu') || pm.includes('credit') || pm.includes('kredit')
})

const isCstore = computed(() => {
  const pt = paymentType.value.toLowerCase()
  const bn = bankName.value.toLowerCase()
  const pm = paymentMethod.value.toLowerCase()
  return pt === 'cstore' || pt === 'indomaret' || pt === 'alfamart' || bn.includes('indomaret') || bn.includes('alfamart') || pm.includes('gerai') || pm.includes('indomaret') || pm.includes('alfamart')
})

const isStandardBankVA = computed(() => {
  if (isMandiriEchannel.value || isEWallet.value || isQRIS.value || isCreditCard.value || isCstore.value) return false
  const pt = paymentType.value.toLowerCase()
  const pm = paymentMethod.value.toLowerCase()
  return pt === 'bank_transfer' || pt === 'va' || pm.includes('virtual account') || pm.includes('va') || (!pt && !pm)
})

async function checkOrderStatus(notifyUser = true) {
  if (!orderNo.value) return
  isCheckingStatus.value = true

  try {
    const res = await trackOrder({ orderNumber: orderNo.value })
    if (res) {
      const wasNotPaid = !isPaidState.value
      loadedOrder.value = res

      if (isPaidState.value) {
        // Stop polling once paid
        if (pollingInterval) {
          clearInterval(pollingInterval)
          pollingInterval = null
        }
        if (notifyUser || wasNotPaid) {
          toast.success(`Pembayaran untuk #${orderNo.value} berhasil diverifikasi Lunas!`, 'Status Pembayaran')
        }
      } else if (notifyUser) {
        toast.info('Status pembayaran: Menunggu Pembayaran. Silakan selesaikan pembayaran sesuai petunjuk.', 'Menunggu Pembayaran')
      }
    }
  } catch (err) {
    if (notifyUser) {
      toast.error('Gagal memeriksa status pembayaran. Silakan coba sesaat lagi.', 'Koneksi Error')
    }
  } finally {
    isCheckingStatus.value = false
  }
}

function copyToClipboard(text: string, label: string) {
  if (!text) return
  if (typeof navigator !== 'undefined' && navigator.clipboard) {
    navigator.clipboard.writeText(text)
    copiedField.value = label
    toast.success(`${label} '${text}' berhasil disalin ke clipboard!`, 'Tersalin')
    setTimeout(() => {
      if (copiedField.value === label) copiedField.value = ''
    }, 3000)
  }
}

function goToTracking() {
  router.push({
    path: '/lacak-pesanan',
    query: {
      orderNumber: orderNo.value,
      resi: currentResi.value,
      courier: courierName.value,
    }
  })
}

function goToCatalog() {
  router.push('/katalog')
}

onMounted(() => {
  checkOrderStatus(false)
  // Auto-polling every 3 seconds if not yet paid
  pollingInterval = setInterval(() => {
    if (!isPaidState.value) {
      checkOrderStatus(false)
    }
  }, 3500)
})

onUnmounted(() => {
  if (pollingInterval) {
    clearInterval(pollingInterval)
  }
})

useHead({
  title: 'Pemesanan Berhasil — Saputra Rajut'
})
</script>

<style scoped>
/* Checkout success page */
</style>

