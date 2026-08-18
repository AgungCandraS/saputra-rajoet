<template>
  <div v-if="order" class="space-y-8">
    <!-- Top Breadcrumb & Header -->
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4 border-b border-outline pb-4">
      <div>
        <NuxtLink to="/rahasia-admin/orders" class="text-xs font-semibold text-primary hover:underline inline-flex items-center gap-1 mb-1.5">
          <ArrowLeft class="w-3.5 h-3.5" />
          <span>Kembali ke daftar pesanan</span>
        </NuxtLink>
        <div class="flex flex-wrap items-center gap-3">
          <h1 class="font-display font-bold text-2xl sm:text-3xl text-primary">Pesanan #{{ order.orderNumber }}</h1>
          <StatusPill :status="order.status" />
          <span
            :class="[
              'text-[10px] font-mono font-bold px-2.5 py-0.5 rounded-full uppercase border flex items-center gap-1',
              order.source === 'web' ? 'bg-primary-subtle text-primary border-primary/30' : 'bg-success-subtle text-success border-success/30'
            ]"
          >
            <Globe v-if="order.source === 'web'" class="w-3 h-3" />
            <MessageSquare v-else class="w-3 h-3" />
            <span>{{ order.source === 'web' ? 'Web Auto-Pilot' : 'Pesanan Manual WA' }}</span>
          </span>
        </div>
      </div>

      <div class="flex items-center gap-3">
        <AppButton variant="outline" size="sm" @click="printInvoice">
          <template #icon-left>
            <Printer class="w-3.5 h-3.5 mr-1" />
          </template>
          Cetak Resi / Faktur
        </AppButton>
      </div>
    </div>

    <!-- Automated Status Machine Pipeline (Web Orders) or Editable Stepper (Manual WA Orders) -->
    <div class="bg-surface-container-lowest border border-outline-variant rounded-[4px] p-6 shadow-sm space-y-4">
      <div class="flex items-center justify-between">
        <h3 class="font-bold text-xs uppercase tracking-wider text-on-surface-variant">
          {{ order.source === 'web' ? 'Alur Otomatisasi Status (Event-Driven State Machine)' : 'Ubah Status Pesanan Manual' }}
        </h3>
        <span v-if="order.source === 'web'" class="text-[11px] text-primary font-mono font-bold">
          Diproses Otomatis oleh Gateway Midtrans &amp; Biteship
        </span>
      </div>

      <!-- Web Orders: Visual Timeline (State Machine) -->
      <div v-if="order.source === 'web'" class="grid grid-cols-2 sm:grid-cols-5 gap-2">
        <div
          v-for="(st, idx) in statusSteps"
          :key="st.key"
          :class="[
            'py-2.5 px-3 text-xs font-bold rounded-[4px] border text-center transition-all flex flex-col items-center justify-center gap-0.5',
            order.status === st.key
              ? 'bg-primary text-white border-primary shadow-sm ring-2 ring-primary/20'
              : (isStepCompleted(st.key) ? 'bg-primary/10 text-primary border-primary/30 font-medium' : 'bg-surface-container-low text-on-surface-variant/60 border-outline-variant/60')
          ]"
        >
          <div class="flex items-center gap-1">
            <span v-if="isStepCompleted(st.key) && order.status !== st.key">✓</span>
            <span>{{ idx + 1 }}. {{ st.label }}</span>
          </div>
          <span class="text-[9px] font-normal opacity-80">{{ st.desc }}</span>
        </div>
      </div>

      <!-- Manual WA Orders: Editable Buttons -->
      <div v-else class="grid grid-cols-2 sm:grid-cols-5 gap-2">
        <button
          v-for="(st, idx) in statusSteps"
          :key="st.key"
          type="button"
          :class="[
            'py-2 px-3 text-xs font-bold rounded-[4px] border transition-all text-center',
            order.status === st.key ? 'bg-primary text-white border-primary shadow-sm' : 'bg-surface-container-low text-on-surface-variant border-outline-variant hover:bg-surface-container'
          ]"
          @click="updateStatus(st.key)"
        >
          {{ idx + 1 }}. {{ st.label }}
        </button>
      </div>
    </div>

    <!-- Error & Retry Banner for Biteship Shipment Booking -->
    <div
      v-if="order.shipmentError"
      class="bg-rose-50 border border-rose-200 rounded-[4px] p-5 flex flex-col sm:flex-row items-start sm:items-center justify-between gap-4"
    >
      <div class="space-y-1">
        <div class="flex items-center gap-2 text-rose-800 font-bold text-sm">
          <AlertTriangle class="w-4 h-4 text-rose-700 shrink-0" />
          <span>Gagal Menerbitkan Resi Otomatis Biteship</span>
        </div>
        <p class="text-xs text-rose-700 font-mono">{{ order.shipmentError }}</p>
      </div>
      <AppButton
        variant="primary"
        size="sm"
        :loading="isRetryingShipment"
        class="bg-rose-700 hover:bg-rose-800 shrink-0"
        @click="retryShipmentBooking"
      >
        <template #icon-left>
          <RotateCcw class="w-3.5 h-3.5 mr-1" />
        </template>
        Coba Ulang Booking Biteship
      </AppButton>
    </div>

    <!-- Main Detail Content (Left: Items & Logistics Card, Right: Customer & Payment Cards) -->
    <div class="grid grid-cols-1 lg:grid-cols-3 gap-8">

      <!-- Left Column: Itemized Products & Logistics Card -->
      <div class="lg:col-span-2 space-y-6">

        <!-- Itemized Products Card -->
        <div class="bg-surface-container-lowest border border-outline-variant rounded-[4px] p-6 shadow-sm space-y-4">
          <h2 class="font-display font-bold text-xl text-primary border-b border-outline-variant pb-3">
            Rincian Produk
          </h2>

          <div class="space-y-3">
            <div
              v-for="item in order.items"
              :key="item.productId"
              class="flex items-center justify-between p-3 bg-surface-container-low rounded-[4px]"
            >
              <div class="flex items-center gap-3">
                <NuxtImg :src="item.image || 'https://images.unsplash.com/photo-1620799140188-3b2a02fd9a77?w=100'" class="w-12 h-14 object-cover rounded bg-white" />
                <div>
                  <p class="text-sm font-bold text-on-surface">{{ item.title }}</p>
                  <p class="text-xs text-on-surface-variant font-mono">Warna: {{ item.colorName }} | Ukuran: {{ item.size }}</p>
                </div>
              </div>
              <div class="text-right">
                <p class="font-mono text-xs font-bold text-on-surface">{{ formatRupiah(item.price) }} × {{ item.qty }} pcs</p>
                <span class="font-mono-price text-sm text-primary font-bold">{{ formatRupiah(item.price * item.qty) }}</span>
              </div>
            </div>
          </div>

          <div class="pt-4 border-t border-outline-variant flex justify-between items-baseline font-mono">
            <span class="font-bold text-sm text-on-surface">Total Tagihan:</span>
            <span class="font-mono-price text-2xl text-primary font-bold">{{ formatRupiah(order.totalAmount || order.total || 0) }}</span>
          </div>
        </div>

        <!-- Logistics & Shipping Card -->
        <div class="bg-surface-container-lowest border border-outline-variant rounded-[4px] p-6 shadow-sm space-y-4">
          <div class="flex items-center justify-between border-b border-outline-variant pb-3">
            <h2 class="font-display font-bold text-xl text-primary">
              Informasi Ekspedisi &amp; Resi
            </h2>
            <!-- Pickup Status Badge -->
            <span
              v-if="order.pickupStatus"
              :class="[
                'text-xs font-mono font-bold px-2.5 py-1 rounded-full flex items-center gap-1.5',
                order.pickupStatus === 'requested' ? 'bg-amber-100 text-amber-900' :
                (order.pickupStatus === 'picked_up' ? 'bg-emerald-100 text-emerald-900' :
                (order.pickupStatus === 'drop_off' ? 'bg-purple-100 text-purple-900' : 'bg-gray-100 text-gray-800'))
              ]"
            >
              <Truck class="w-3.5 h-3.5" />
              <span>{{ getPickupStatusLabel(order.pickupStatus) }}</span>
            </span>
          </div>

          <!-- Web Orders: Read-Only Biteship Details with Live Status -->
          <div v-if="order.source === 'web'" class="space-y-4 text-xs font-mono">
            <div class="grid grid-cols-1 sm:grid-cols-2 gap-4 bg-surface-container-low p-4 rounded-[4px]">
              <div>
                <span class="text-on-surface-variant text-[10px] uppercase">Kurir &amp; Layanan</span>
                <p class="font-bold text-sm text-primary">{{ order.courier }} {{ order.courierService ? `(${order.courierService})` : '' }}</p>
              </div>

              <div>
                <span class="text-on-surface-variant text-[10px] uppercase">Nomor Resi / Waybill</span>
                <p class="font-bold text-sm text-on-surface select-all">
                  {{ order.biteshipWaybillId || order.trackingNumber || order.resiNumber || 'Menunggu diterbitkan' }}
                </p>
              </div>

              <div v-if="order.biteshipOrderId">
                <span class="text-on-surface-variant text-[10px] uppercase">Biteship Order ID</span>
                <p class="text-on-surface">{{ order.biteshipOrderId }}</p>
              </div>

              <div v-if="order.biteshipTrackingId">
                <span class="text-on-surface-variant text-[10px] uppercase">Biteship Tracking ID</span>
                <p class="text-on-surface">{{ order.biteshipTrackingId }}</p>
              </div>
            </div>

            <div class="flex flex-wrap items-center justify-between gap-2 pt-2 border-t border-outline-variant/60">
              <p class="text-on-surface-variant text-[11px] flex items-center gap-1.5">
                <Truck class="w-3.5 h-3.5 text-primary shrink-0" />
                <span>Resi dan status pengiriman disinkronkan otomatis secara real-time via webhook Biteship.</span>
              </p>
              <div class="flex items-center gap-2">
                <button
                  type="button"
                  class="px-2.5 py-1 rounded bg-surface-container-high border border-outline-variant text-primary font-bold text-xs hover:bg-surface-container flex items-center gap-1.5 cursor-pointer"
                  :disabled="isLoadingBiteshipLive"
                  @click="openBiteshipLiveModal"
                >
                  <Compass class="w-3.5 h-3.5 text-primary" :class="{ 'animate-spin': isLoadingBiteshipLive }" />
                  <span>Live Tracking Biteship</span>
                </button>
                <button
                  v-if="canCancelBiteship"
                  type="button"
                  class="px-2.5 py-1 rounded bg-rose-50 border border-rose-200 text-rose-700 font-bold text-xs hover:bg-rose-100"
                  :disabled="isCancellingBiteship"
                  @click="showCancelModal = true"
                >
                  Batalkan Pengiriman
                </button>
                <button
                  v-if="!order.biteshipWaybillId && order.paymentStatus === 'paid'"
                  type="button"
                  class="text-primary hover:underline font-bold text-xs"
                  :disabled="isRetryingShipment"
                  @click="retryShipmentBooking"
                >
                  Booking Ulang Ekspedisi
                </button>
              </div>
            </div>
          </div>

          <!-- Manual WA Orders: Editable Resi Generator -->
          <div v-else class="space-y-4">
            <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <div>
                <label class="input-label">Pilih Kurir *</label>
                <select v-model="selectedCourier" class="input-field">
                  <option value="J&T Express">J&T Express</option>
                  <option value="Sicepat Halu">Sicepat Halu/Reguler</option>
                  <option value="JNE Express">JNE Reguler/YES</option>
                  <option value="Pos Indonesia">Pos Indonesia</option>
                </select>
              </div>

              <div>
                <label class="input-label">Nomor Resi / Waybill *</label>
                <div class="flex gap-2">
                  <input v-model="trackingNumber" type="text" placeholder="JT9921203912" class="input-field font-mono uppercase flex-1" />
                  <button type="button" class="px-3 py-2 bg-surface-container-high border border-outline-variant text-xs font-mono font-bold rounded hover:bg-surface-container" @click="generateAutoResi">
                    Auto
                  </button>
                </div>
              </div>
            </div>

            <AppButton variant="primary" size="md" @click="saveResi">
              Simpan & Update Resi Pengiriman
            </AppButton>
          </div>
        </div>

      </div>

      <!-- Right Column: Customer Info Card & Payment Badge -->
      <div class="space-y-6">

        <!-- Payment Status Card -->
        <div class="bg-surface-container-lowest border border-outline-variant rounded-[4px] p-6 shadow-sm space-y-4">
          <div class="flex items-center justify-between border-b border-outline-variant pb-3">
            <h3 class="font-display font-bold text-lg text-primary">Status Pembayaran</h3>
            <span
              :class="[
                'px-2.5 py-1 text-xs font-bold font-mono rounded-full',
                (order.payment?.status === 'lunas' || order.paymentStatus === 'paid') ? 'bg-green-100 text-green-800' : 'bg-orange-100 text-orange-800'
              ]"
            >
              {{ (order.payment?.status === 'lunas' || order.paymentStatus === 'paid') ? 'LUNAS (Auto-Verified)' : 'MENUNGGU VERIFIKASI' }}
            </span>
          </div>

          <div class="space-y-2 text-xs font-mono">
            <div class="flex justify-between">
              <span class="text-on-surface-variant">Metode:</span>
              <span class="font-bold text-on-surface">{{ order.payment?.method || order.paymentMethod || 'Midtrans' }}</span>
            </div>
            <div class="flex justify-between">
              <span class="text-on-surface-variant">ID Transaksi:</span>
              <span class="text-on-surface">{{ order.payment?.transactionId || order.midtransTransactionId || '-' }}</span>
            </div>
            <div v-if="order.payment?.paidAt" class="flex justify-between">
              <span class="text-on-surface-variant">Waktu Bayar:</span>
              <span class="text-on-surface">{{ formatDate(order.payment.paidAt) }}</span>
            </div>
          </div>

          <div class="pt-2 text-[11px] text-on-surface-variant bg-surface p-2.5 rounded border border-outline-variant/60">
            <p v-if="order.payment?.status === 'lunas' || order.paymentStatus === 'paid'" class="text-green-800 font-bold flex items-center gap-1">
              <span>✓</span>
              <span>Pembayaran terverifikasi otomatis oleh gateway Midtrans.</span>
            </p>
            <p v-else class="text-amber-800 flex items-center gap-1">
              <span>⏳</span>
              <span>Menunggu notifikasi pembayaran otomatis dari Midtrans.</span>
            </p>
          </div>
        </div>

        <!-- Customer Info Card -->
        <div class="bg-surface-container-lowest border border-outline-variant rounded-[4px] p-6 shadow-sm space-y-4">
          <h3 class="font-display font-bold text-lg text-primary border-b border-outline-variant pb-3">
            Informasi Pembeli
          </h3>

          <div class="space-y-3 text-xs">
            <div>
              <span class="text-on-surface-variant font-mono uppercase text-[10px]">Nama Lengkap</span>
              <p class="font-bold text-sm text-on-surface">{{ order.customerName }}</p>
            </div>

            <div>
              <span class="text-on-surface-variant font-mono uppercase text-[10px]">Kontak WhatsApp & Email</span>
              <p class="font-mono text-on-surface">{{ order.whatsapp }}</p>
              <p class="text-on-surface-variant font-mono">{{ order.email }}</p>
            </div>

            <div>
              <span class="text-on-surface-variant font-mono uppercase text-[10px]">Alamat Pengiriman</span>
              <p class="text-on-surface leading-relaxed mt-0.5">{{ order.customerAddress }}</p>
            </div>
          </div>
        </div>

      </div>

    </div>

    <!-- Modal: Live Biteship Logistics Inspector -->
    <div
      v-if="showBiteshipModal"
      class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/60 backdrop-blur-sm"
      @click.self="showBiteshipModal = false"
    >
      <div class="bg-surface-container-lowest border border-outline-variant rounded-[6px] max-w-xl w-full p-6 space-y-6 shadow-2xl overflow-y-auto max-h-[90vh]">
        <div class="flex items-center justify-between border-b border-outline-variant pb-3">
          <div>
            <h3 class="font-display font-bold text-lg text-primary flex items-center gap-2">
              <Compass class="w-5 h-5 text-primary" />
              <span>Biteship Live Tracking &amp; Status Driver</span>
            </h3>
            <p class="text-xs text-on-surface-variant">Data langsung disinkronkan dari server Biteship API</p>
          </div>
          <button
            type="button"
            class="text-on-surface-variant hover:text-on-surface text-lg font-bold p-1 cursor-pointer"
            @click="showBiteshipModal = false"
          >
            <X class="w-5 h-5" />
          </button>
        </div>

        <div v-if="isLoadingBiteshipLive" class="py-8 text-center space-y-2">
          <div class="w-6 h-6 border-2 border-primary border-t-transparent rounded-full animate-spin mx-auto" />
          <p class="text-xs text-on-surface-variant font-mono">Menghubungi API Biteship...</p>
        </div>

        <div v-else-if="biteshipLiveData" class="space-y-5">
          <!-- Overview Status Pill Strip -->
          <div class="grid grid-cols-2 sm:grid-cols-3 gap-3 bg-surface-container-low p-3.5 rounded border border-outline-variant/60 text-xs font-mono">
            <div>
              <span class="text-[10px] text-on-surface-variant uppercase">Status Ekspedisi</span>
              <p class="font-bold text-primary uppercase text-sm">{{ biteshipLiveData.status || biteshipLiveData.courier?.type || 'Aktif' }}</p>
            </div>
            <div>
              <span class="text-[10px] text-on-surface-variant uppercase">Nomor Waybill / Resi</span>
              <p class="font-bold text-on-surface select-all">{{ biteshipLiveData.courier?.waybill_id || biteshipLiveData.courier?.tracking_id || order.resiNumber }}</p>
            </div>
            <div>
              <span class="text-[10px] text-on-surface-variant uppercase">Ekspedisi</span>
              <p class="font-bold text-on-surface uppercase">{{ biteshipLiveData.courier?.company || order.courier }}</p>
            </div>
          </div>

          <!-- Driver Info Card (if assigned) -->
          <div
            v-if="biteshipLiveData.courier?.driver_name"
            class="bg-blue-50/50 border border-blue-200 rounded p-4 flex items-center gap-4"
          >
            <div class="w-12 h-12 rounded-full bg-blue-100 flex items-center justify-center text-xl shrink-0 overflow-hidden border border-blue-300">
              <img
                v-if="biteshipLiveData.courier.driver_photo_url"
                :src="biteshipLiveData.courier.driver_photo_url"
                alt="Driver"
                class="w-full h-full object-cover"
              />
              <User v-else class="w-6 h-6 text-blue-700" />
            </div>
            <div class="space-y-0.5 text-xs">
              <span class="text-[10px] font-mono font-bold uppercase text-blue-900">Kurir Pengantar (Driver Assigned)</span>
              <p class="font-bold text-sm text-blue-950">{{ biteshipLiveData.courier.driver_name }}</p>
              <p class="font-mono text-blue-800">
                HP: {{ biteshipLiveData.courier.driver_phone || '-' }} | Plat: {{ biteshipLiveData.courier.driver_plate_number || '-' }}
              </p>
            </div>
          </div>

          <!-- Checkpoint History Timeline -->
          <div class="space-y-3">
            <h4 class="font-bold text-xs uppercase tracking-wider text-on-surface-variant">
              Milestone Perjalanan Paket
            </h4>
            <div
              v-if="biteshipLiveData.courier?.history && biteshipLiveData.courier.history.length > 0"
              class="space-y-2.5 max-h-60 overflow-y-auto pr-1"
            >
              <div
                v-for="(h, idx) in biteshipLiveData.courier.history"
                :key="idx"
                class="p-2.5 bg-surface-container-low rounded border border-outline-variant/60 text-xs space-y-1"
              >
                <div class="flex items-center justify-between font-mono">
                  <span class="font-bold text-primary uppercase text-[11px]">{{ h.status }}</span>
                  <span class="text-[10px] text-on-surface-variant">{{ formatDate(h.updated_at) }}</span>
                </div>
                <p class="text-on-surface leading-relaxed text-[11px]">{{ h.note }}</p>
              </div>
            </div>
            <div v-else class="p-4 bg-surface-container-low rounded text-center text-xs text-on-surface-variant">
              Belum ada pergerakan checkpoint kurir dari ekspedisi.
            </div>
          </div>

          <!-- Public Tracking Link Button -->
          <div v-if="biteshipLiveData.courier?.link" class="pt-2 flex justify-end">
            <a
              :href="biteshipLiveData.courier.link"
              target="_blank"
              rel="noopener"
              class="px-3 py-1.5 bg-primary text-white text-xs font-bold rounded hover:bg-primary-container inline-flex items-center gap-1.5"
            >
              <span>Buka Tracking Portal Biteship</span>
              <span>&rarr;</span>
            </a>
          </div>
        </div>

        <div v-else class="py-6 text-center text-xs text-on-surface-variant">
          Tidak dapat memuat informasi Biteship secara langsung. Pastikan pesanan memiliki resi Biteship aktif.
        </div>
      </div>
    </div>

    <!-- Modal: Batalkan Pengiriman Biteship -->
    <div
      v-if="showCancelModal"
      class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/60 backdrop-blur-sm"
      @click.self="showCancelModal = false"
    >
      <div class="bg-surface-container-lowest border border-outline-variant rounded-[6px] max-w-md w-full p-6 space-y-4 shadow-2xl">
        <h3 class="font-display font-bold text-lg text-rose-800 flex items-center gap-2">
          <AlertTriangle class="w-5 h-5 text-rose-700" />
          <span>Batalkan Pengiriman Biteship?</span>
        </h3>
        <p class="text-xs text-on-surface-variant leading-relaxed">
          Pembatalan pengiriman hanya dapat dilakukan sebelum paket diambil oleh kurir (status belum <em>Picked</em>). Biteship akan membatalkan pickup dan nomor resi ini.
        </p>

        <div>
          <label class="input-label text-xs">Alasan Pembatalan</label>
          <input
            v-model="cancelReason"
            type="text"
            placeholder="Contoh: Pembeli minta ubah alamat / produk diganti"
            class="input-field text-xs"
          />
        </div>

        <div class="flex items-center justify-end gap-2 pt-2">
          <AppButton variant="outline" size="sm" @click="showCancelModal = false">
            Batal
          </AppButton>
          <AppButton
            variant="primary"
            size="sm"
            :loading="isCancellingBiteship"
            class="bg-rose-700 hover:bg-rose-800"
            @click="handleCancelBiteship"
          >
            Ya, Batalkan di Biteship
          </AppButton>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { useAdminOrders } from '~/composables/useAdminOrders'
import { useToast } from '~/composables/useToast'
import { formatRupiah } from '~/utils/pricing'
import { fetchBiteshipOrderLive, cancelBiteshipOrder } from '~/services/api'
import type { AdminOrder, BiteshipLiveOrderData } from '~/types'
import { ArrowLeft, Printer, Truck, Package, Check, RefreshCw, AlertTriangle, ExternalLink, Globe, MessageSquare, Compass, User, RotateCcw, X } from 'lucide-vue-next'

definePageMeta({ layout: 'admin' })

const route = useRoute()
const toast = useToast()
const config = useRuntimeConfig()
const orderId = String(route.params.id)
const { getOrderById, updateStatus: apiUpdateStatus, attachResi: apiAttachResi } = useAdminOrders()

const order = ref<AdminOrder | null>(null)
const isLoading = ref(true)
const isRetryingShipment = ref(false)
const selectedCourier = ref('J&T Express')
const trackingNumber = ref('')

// Biteship Live Inspector & Cancel state
const showBiteshipModal = ref(false)
const isLoadingBiteshipLive = ref(false)
const biteshipLiveData = ref<BiteshipLiveOrderData | null>(null)

const showCancelModal = ref(false)
const cancelReason = ref('')
const isCancellingBiteship = ref(false)

const canCancelBiteship = computed(() => {
  if (!order.value || !order.value.biteshipOrderId) return false
  const st = String(order.value.status).toLowerCase()
  return st !== 'dikirim' && st !== 'selesai' && st !== 'dibatalkan'
})

async function openBiteshipLiveModal() {
  if (!order.value) return
  showBiteshipModal.value = true
  isLoadingBiteshipLive.value = true
  try {
    const res = await fetchBiteshipOrderLive(order.value.id)
    biteshipLiveData.value = res
  } catch (err) {
    biteshipLiveData.value = null
  } finally {
    isLoadingBiteshipLive.value = false
  }
}

async function handleCancelBiteship() {
  if (!order.value) return
  isCancellingBiteship.value = true
  try {
    const res = await cancelBiteshipOrder(order.value.id, cancelReason.value.trim() || 'Dibatalkan oleh Admin')
    if (res.success) {
      toast.success('Pengiriman Biteship berhasil dibatalkan.', 'Batal Berhasil')
      showCancelModal.value = false
      cancelReason.value = ''
      await loadData()
    } else {
      toast.error(res.message || 'Gagal membatalkan pengiriman.', 'Error')
    }
  } catch (err: any) {
    toast.error(err?.message || 'Gagal membatalkan pengiriman.', 'Error')
  } finally {
    isCancellingBiteship.value = false
  }
}

async function loadData() {
  isLoading.value = true
  const data = await getOrderById(orderId)
  if (data) {
    order.value = data
    selectedCourier.value = data.courier || (data.courierObj?.name as string) || 'J&T Express'
    trackingNumber.value = data.biteshipWaybillId || data.trackingNumber || data.resiNumber || (data.courierObj?.trackingNumber as string) || ''
  }
  isLoading.value = false
}

onMounted(() => {
  loadData()
})

const statusSteps = [
  { key: 'Baru', label: 'Baru', desc: 'Menunggu Bayar' },
  { key: 'Dibayar', label: 'Dibayar', desc: 'Lunas Midtrans' },
  { key: 'Diproses', label: 'Diproses', desc: 'Resi Biteship' },
  { key: 'Dikirim', label: 'Dikirim', desc: 'Dalam Kurir' },
  { key: 'Selesai', label: 'Selesai', desc: 'Diterima' },
]

const statusOrderMap: Record<string, number> = {
  Baru: 1,
  Dibayar: 2,
  Diproses: 3,
  Dikirim: 4,
  Selesai: 5,
}

function isStepCompleted(stepKey: string): boolean {
  if (!order.value) return false
  const currentIdx = statusOrderMap[order.value.status] || 1
  const stepIdx = statusOrderMap[stepKey] || 1
  return currentIdx >= stepIdx
}

function getPickupStatusLabel(status: string): string {
  switch (status) {
    case 'requested':
      return 'Menunggu Pickup Kurir'
    case 'picked_up':
      return 'Telah Diambil Kurir'
    case 'drop_off':
      return 'Drop-off di Gerai'
    case 'pending':
      return 'Menunggu Pembuatan Resi'
    default:
      return status
  }
}

async function retryShipmentBooking() {
  if (!order.value) return
  isRetryingShipment.value = true
  try {
    const baseUrl = config.public.baseUrl || 'http://localhost:8080'
    const res = await $fetch<AdminOrder>(`${baseUrl}/api/admin/orders/${order.value.id}/retry-shipment`, {
      method: 'POST',
    })
    if (res) {
      order.value = res
      toast.success(`Resi Biteship berhasil dibuat: ${res.trackingNumber || res.biteshipWaybillId}`, 'Ekspedisi Dipesan')
    }
  } catch (err: any) {
    const msg = err?.data?.error || err?.message || 'Gagal memesan ulang ekspedisi Biteship.'
    toast.error(msg, 'Gagal Booking')
  } finally {
    isRetryingShipment.value = false
  }
}

async function updateStatus(newStatus: string) {
  if (!order.value) return
  const success = await apiUpdateStatus(order.value.id, newStatus)
  if (success) {
    order.value.status = newStatus as any
    toast.success(`Status order #${order.value.orderNumber} diubah ke ${newStatus.toUpperCase()}`, 'Status Diperbarui')
  } else {
    toast.error('Gagal memperbarui status order.', 'Error')
  }
}

function generateAutoResi() {
  const courier = selectedCourier.value.toLowerCase()
  let prefix = 'SR'
  if (courier.includes('j&t') || courier.includes('jt')) prefix = 'JT'
  else if (courier.includes('sicepat')) prefix = 'SI'
  else if (courier.includes('jne')) prefix = 'JNE'
  else if (courier.includes('pos')) prefix = 'POS'
  else if (courier.includes('gosend')) prefix = 'GS'
  const randNum = Math.floor(100000000 + Math.random() * 900000000)
  trackingNumber.value = `${prefix}${randNum}`
  toast.info(`Nomor resi otomatis disiapkan: ${trackingNumber.value}`, 'Auto Resi')
}

async function saveResi() {
  if (!order.value) return
  const updated = await apiAttachResi(order.value.id, selectedCourier.value, trackingNumber.value)
  if (updated) {
    order.value = updated
    toast.success(`Nomor resi ${trackingNumber.value} berhasil disimpan. Status berubah ke DIKIRIM!`, 'Resi Disimpan')
  } else {
    toast.error('Gagal menyimpan nomor resi.', 'Error')
  }
}

function formatDate(dateStr?: string | Date) {
  if (!dateStr) return '-'
  const d = new Date(dateStr)
  return d.toLocaleDateString('id-ID', {
    day: 'numeric',
    month: 'short',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}

function printInvoice() {
  if (order.value?.id) {
    navigateTo(`/rahasia-admin/cetak-resi/${order.value.id}`)
  } else if (typeof window !== 'undefined') {
    window.print()
  }
}

useHead({ title: computed(() => `Detail Order #${order.value?.orderNumber || ''} — Admin`) })
</script>

