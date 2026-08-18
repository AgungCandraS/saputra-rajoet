<template>
  <div class="space-y-6">
    <div v-if="isLoading" class="py-20 text-center">
      <div class="w-10 h-10 border-2 border-outline-variant border-t-primary rounded-full animate-spin mx-auto" />
    </div>

    <div v-else-if="!order" class="py-16 text-center">
      <h2 class="font-display font-bold text-2xl text-primary mb-2">Pesanan tidak ditemukan</h2>
      <NuxtLink to="/admin/resellers/orders" class="text-primary font-bold text-sm hover:underline">&larr; Kembali ke Daftar Order Grosir</NuxtLink>
    </div>

    <div v-else class="space-y-6">
      <!-- Header -->
      <div class="flex flex-col sm:flex-row sm:items-start justify-between gap-3 border-b border-outline pb-4">
        <div class="flex items-start gap-3">
          <NuxtLink to="/admin/resellers/orders" class="mt-1 p-1.5 rounded-md hover:bg-surface-container transition-colors text-on-surface-variant">
            <ArrowLeft class="w-4 h-4" />
          </NuxtLink>
          <div>
            <div class="flex items-center gap-2 mb-0.5 flex-wrap">
              <h1 class="font-display font-bold text-2xl sm:text-3xl text-primary">#{{ order.orderNumber }}</h1>
              <span class="px-2 py-0.5 rounded-full text-[10px] font-mono font-bold bg-primary-subtle text-primary border border-primary/20">Wholesale</span>
              <span class="px-3 py-0.5 rounded-full text-[11px] font-bold border" :class="wholesaleStatusPill(order.status)">
                {{ wholesaleStatusLabel(order.status) }}
              </span>
            </div>
            <p class="font-body text-xs sm:text-sm text-on-surface-variant">{{ order.resellerName }} <span class="ml-1 px-1.5 py-0.5 rounded text-[10px] font-bold bg-surface-container border border-outline-variant">{{ order.resellerTier }}</span></p>
          </div>
        </div>
        <div class="flex items-center gap-2 self-start mt-1 flex-wrap">
          <button
            v-if="order.status === 'menunggu-dp'"
            type="button"
            class="h-9 px-3.5 bg-secondary text-on-secondary font-body text-xs font-bold rounded-md hover:bg-secondary/90 transition-colors flex items-center gap-1.5 cursor-pointer"
            @click="handleStatusChange('diproduksi')"
          >
            <Check class="w-3.5 h-3.5" />
            <span>Konfirmasi DP &amp; Mulai Produksi</span>
          </button>

          <button
            v-else-if="order.status === 'diproduksi'"
            type="button"
            class="h-9 px-3.5 bg-primary text-on-primary font-body text-xs font-bold rounded-md hover:bg-primary-container transition-colors flex items-center gap-1.5 cursor-pointer"
            @click="handleStatusChange('siap-kirim')"
          >
            <Check class="w-3.5 h-3.5" />
            <span>Tandai Siap Kirim</span>
          </button>

          <button
            v-else-if="order.status === 'siap-kirim'"
            type="button"
            class="h-9 px-3.5 bg-success text-white font-body text-xs font-bold rounded-md hover:bg-success/90 transition-colors flex items-center gap-1.5 cursor-pointer"
            @click="handleStatusChange('selesai')"
          >
            <Check class="w-3.5 h-3.5" />
            <span>Selesaikan Order Grosir</span>
          </button>

          <NuxtLink
            v-if="order.courier"
            :to="`/admin/cetak-resi/${order.id}?type=wholesale`"
            class="h-9 px-3.5 bg-surface-container border border-outline font-body text-xs font-bold rounded-md hover:bg-surface-container-high transition-colors flex items-center gap-2 cursor-pointer"
          >
            <Printer class="w-3.5 h-3.5" />
            <span>Cetak Resi</span>
          </NuxtLink>
        </div>
      </div>

      <div class="grid grid-cols-1 lg:grid-cols-12 gap-6">
        <!-- LEFT COLUMN -->
        <div class="lg:col-span-7 space-y-6">
          <!-- Item Pesanan -->
          <div class="bg-surface-container-lowest border border-outline rounded-lg p-6 shadow-subtle space-y-4">
            <div class="flex items-center justify-between border-b border-outline-variant pb-3">
              <h2 class="font-display font-bold text-base text-primary">Item Pesanan Grosir</h2>
              <span class="px-2.5 py-0.5 rounded-full text-[11px] font-mono font-bold bg-surface-container text-on-surface-variant border border-outline-variant">
                Total {{ totalDozen }} Lusin
              </span>
            </div>

            <div class="overflow-x-auto">
              <table class="w-full text-left font-body text-xs">
                <thead>
                  <tr class="border-b border-outline-variant">
                    <th class="pb-3 text-[10px] font-bold uppercase tracking-wider text-on-surface-variant">PRODUK</th>
                    <th class="pb-3 px-4 text-[10px] font-bold uppercase tracking-wider text-on-surface-variant">WARNA</th>
                    <th class="pb-3 px-4 text-[10px] font-bold uppercase tracking-wider text-on-surface-variant text-center">QTY LUSIN</th>
                    <th class="pb-3 text-[10px] font-bold uppercase tracking-wider text-on-surface-variant text-right">SUBTOTAL</th>
                  </tr>
                </thead>
                <tbody class="divide-y divide-outline-variant/30">
                  <tr v-for="item in order.items" :key="item.productId">
                    <td class="py-3">
                      <div class="flex items-center gap-3">
                        <div class="w-10 h-12 rounded overflow-hidden bg-surface-container-low flex-shrink-0">
                          <img v-if="item.image" :src="item.image" :alt="item.title" class="w-full h-full object-cover" />
                        </div>
                        <div>
                          <p class="font-semibold text-xs text-on-surface">{{ item.title }}</p>
                          <p class="text-[11px] text-on-surface-variant font-mono">{{ formatRupiah(item.pricePerDozen) }}/lsn</p>
                        </div>
                      </div>
                    </td>
                    <td class="py-3 px-4 text-on-surface font-mono">{{ item.colorName || item.color || '-' }}</td>
                    <td class="py-3 px-4 text-center font-mono font-bold text-on-surface">{{ item.qtyDozen || item.quantityDozen || 1 }} lsn</td>
                    <td class="py-3 text-right font-mono font-bold text-primary">{{ formatRupiah(item.subtotal) }}</td>
                  </tr>
                </tbody>
              </table>
            </div>

            <!-- Ringkasan Finansial -->
            <div class="pt-4 border-t border-outline-variant space-y-2 font-body text-xs">
              <div class="flex justify-between text-on-surface-variant">
                <span>Subtotal Barang:</span>
                <span class="font-mono">{{ formatRupiah(subtotalItems) }}</span>
              </div>
              <div class="flex justify-between text-on-surface-variant">
                <span>Ongkos Kirim Kargo:</span>
                <span class="font-mono">{{ formatRupiah(order.shippingCost || 0) }}</span>
              </div>
              <div class="flex justify-between font-bold text-base text-primary border-t border-outline-variant pt-2">
                <span>Total Nilai Order:</span>
                <span class="font-mono">{{ formatRupiah(order.totalAmount) }}</span>
              </div>
            </div>
          </div>

          <!-- Log Aktivitas Produksi -->
          <div class="bg-surface-container-lowest border border-outline rounded-lg p-6 shadow-subtle space-y-4">
            <h2 class="font-display font-bold text-base text-primary border-b border-outline-variant pb-3">Status Milestone Produksi</h2>
            <div class="space-y-4 font-body text-xs">
              <div class="flex gap-4 items-start">
                <div class="w-7 h-7 rounded-full bg-success text-white font-bold flex items-center justify-center flex-shrink-0 text-xs">✓</div>
                <div>
                  <p class="font-semibold text-on-surface">Order Dibuat &amp; Diterbitkan</p>
                  <p class="text-[11px] text-on-surface-variant font-mono">{{ formatDate(order.createdAt) }}</p>
                </div>
              </div>
              <div class="flex gap-4 items-start">
                <div class="w-7 h-7 rounded-full flex items-center justify-center flex-shrink-0 text-xs font-bold" :class="order.status !== 'menunggu-dp' ? 'bg-success text-white' : 'bg-surface-container text-on-surface-variant border border-outline'">
                  {{ order.status !== 'menunggu-dp' ? '✓' : '2' }}
                </div>
                <div>
                  <p class="font-semibold text-on-surface">DP Dikonfirmasi &amp; Masuk Antrean Mesin Rajut</p>
                  <p class="text-[11px] text-on-surface-variant font-mono">{{ order.dpPaidAt ? formatDate(order.dpPaidAt) : 'Menunggu verifikasi transfer DP' }}</p>
                </div>
              </div>
              <div class="flex gap-4 items-start">
                <div class="w-7 h-7 rounded-full flex items-center justify-center flex-shrink-0 text-xs font-bold" :class="(order.status === 'siap-kirim' || order.status === 'selesai') ? 'bg-success text-white' : 'bg-surface-container text-on-surface-variant border border-outline'">
                  {{ (order.status === 'siap-kirim' || order.status === 'selesai') ? '✓' : '3' }}
                </div>
                <div>
                  <p class="font-semibold text-on-surface">Finishing, QC &amp; Siap Kirim</p>
                  <p class="text-[11px] text-on-surface-variant font-mono">{{ order.readyAt ? formatDate(order.readyAt) : 'Dalam proses QC' }}</p>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- RIGHT COLUMN -->
        <div class="lg:col-span-5 space-y-6">
          <!-- Info Reseller -->
          <div class="bg-surface-container-lowest border border-outline rounded-lg p-6 shadow-subtle space-y-3">
            <h2 class="font-display font-bold text-base text-primary border-b border-outline-variant pb-3">Profil Mitra Reseller</h2>
            <div class="space-y-2 font-body text-xs">
              <div>
                <p class="text-on-surface-variant text-[11px]">Nama Lengkap</p>
                <p class="font-semibold text-on-surface">{{ order.resellerName }}</p>
              </div>
              <div>
                <p class="text-on-surface-variant text-[11px]">Nomor WhatsApp</p>
                <p class="font-mono text-on-surface">{{ order.whatsapp || order.contactWhatsapp || '-' }}</p>
              </div>
              <div>
                <p class="text-on-surface-variant text-[11px]">Alamat Pengiriman</p>
                <p class="text-on-surface leading-relaxed">{{ order.shippingAddress || order.resellerCity || '-' }}</p>
              </div>
            </div>
          </div>

          <!-- Informasi Pengiriman Kargo -->
          <div class="bg-surface-container-lowest border border-outline rounded-lg p-6 shadow-subtle space-y-4">
            <h2 class="font-display font-bold text-base text-primary border-b border-outline-variant pb-3">Logistik Kargo</h2>
            <div class="space-y-3 font-body text-xs">
              <div>
                <label class="block text-on-surface-variant text-[11px] font-bold mb-1">Pilih Ekspedisi / Kargo</label>
                <select v-model="selectedCourier" class="input-field bg-surface-container-low text-xs">
                  <option value="J&T Cargo">J&amp;T Cargo (Trucking)</option>
                  <option value="Indah Logistik">Indah Logistik Cargo</option>
                  <option value="Dakota Cargo">Dakota Cargo</option>
                  <option value="Sicepat Gokil">SiCepat GOKIL</option>
                  <option value="Baraka Express">Baraka Sarana Tama</option>
                </select>
              </div>

              <div>
                <label class="block text-on-surface-variant text-[11px] font-bold mb-1">Nomor Resi / Surat Jalan</label>
                <div class="flex gap-2">
                  <input v-model="resiNumber" type="text" placeholder="JTC9928102381" class="input-field font-mono bg-surface-container-low text-xs flex-1 uppercase" />
                  <button type="button" class="px-3 py-1.5 bg-surface-container rounded border border-outline font-mono text-xs font-bold hover:bg-surface-container-high" @click="generateAutoResi">
                    Auto
                  </button>
                </div>
              </div>

              <AppButton type="button" variant="primary" size="sm" block @click="handleSaveResi">
                Simpan Resi Kargo
              </AppButton>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { useAdminWholesaleOrders } from '~/composables/useAdminWholesaleOrders'
import { formatRupiah } from '~/utils/pricing'
import { useToast } from '~/composables/useToast'
import type { WholesaleOrder } from '~/types'
import { ArrowLeft, Check, Printer } from 'lucide-vue-next'

definePageMeta({ layout: 'admin' })

const route = useRoute()
const toast = useToast()
const orderId = String(route.params.id)
const { getOrderById, updateStatus, attachResi } = useAdminWholesaleOrders()

const order = ref<WholesaleOrder | null>(null)
const isLoading = ref(true)
const selectedCourier = ref('J&T Cargo')
const resiNumber = ref('')

onMounted(async () => {
  isLoading.value = true
  const found = await getOrderById(orderId)
  if (found) {
    order.value = found
    selectedCourier.value = (typeof found.courier === 'string' ? found.courier : found.courier?.name) || 'J&T Cargo'
    resiNumber.value = found.resiNumber || (typeof found.courier === 'object' ? found.courier?.trackingNumber : '') || ''
  }
  isLoading.value = false
})

const totalDozen = computed(() => {
  if (!order.value?.items) return 0
  return order.value.items.reduce((acc, it) => acc + (it.qtyDozen || it.quantityDozen || 0), 0)
})

const subtotalItems = computed(() => {
  if (!order.value?.items) return 0
  return order.value.items.reduce((acc, it) => acc + (it.subtotal || 0), 0)
})

function wholesaleStatusLabel(st: string) {
  switch (st) {
    case 'menunggu-dp': return 'Menunggu DP'
    case 'diproduksi': return 'Diproduksi'
    case 'siap-kirim': return 'Siap Kirim'
    case 'selesai': return 'Selesai'
    default: return st
  }
}

function wholesaleStatusPill(st: string) {
  switch (st) {
    case 'menunggu-dp': return 'bg-amber-100 text-amber-800 border-amber-300'
    case 'diproduksi': return 'bg-primary-subtle text-primary border-primary/30'
    case 'siap-kirim': return 'bg-secondary-subtle text-secondary border-secondary/30'
    case 'selesai': return 'bg-success-subtle text-success border-success/30'
    default: return 'bg-surface-container text-on-surface border-outline-variant'
  }
}

function formatDate(dateStr?: string) {
  if (!dateStr) return '-'
  try {
    return new Date(dateStr).toLocaleDateString('id-ID', {
      day: 'numeric',
      month: 'short',
      year: 'numeric',
      hour: '2-digit',
      minute: '2-digit',
    })
  } catch {
    return dateStr
  }
}

function generateAutoResi() {
  const rand = Math.floor(100000000 + Math.random() * 900000000)
  resiNumber.value = `CRG${rand}`
  toast.info(`Nomor resi kargo disiapkan: ${resiNumber.value}`, 'Auto Resi')
}

async function handleStatusChange(newStatus: string) {
  if (!order.value) return
  await updateStatus(order.value.id, newStatus)
  order.value.status = newStatus as any
  toast.success(`Status pesanan grosir diubah ke: ${wholesaleStatusLabel(newStatus)}`, 'Status Diperbarui')
}

async function handleSaveResi() {
  if (!order.value) return
  if (!resiNumber.value.trim()) {
    toast.error('Masukkan nomor resi kargo terlebih dahulu.', 'Validasi')
    return
  }
  await attachResi(order.value.id, selectedCourier.value, resiNumber.value.trim())
  order.value.courier = selectedCourier.value
  order.value.resiNumber = resiNumber.value.trim()
  toast.success(`Resi ${resiNumber.value} berhasil disimpan.`, 'Resi Kargo')
}

useHead({ title: computed(() => `Detail Grosir #${order.value?.orderNumber || ''} — Admin`) })
</script>
