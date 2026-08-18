<template>
  <div class="space-y-6">
    <div v-if="isLoading" class="py-20 text-center">
      <div class="w-10 h-10 border-2 border-outline-variant border-t-primary rounded-full animate-spin mx-auto" />
    </div>

    <div v-else-if="!order" class="py-16 text-center">
      <h2 class="font-display font-bold text-2xl text-primary mb-2">Pesanan tidak ditemukan</h2>
      <NuxtLink to="/rahasia-admin/resellers/orders" class="text-primary font-bold text-sm hover:underline">&larr; Kembali ke Daftar Order Grosir</NuxtLink>
    </div>

    <div v-else class="space-y-6">
      <!-- Header -->
      <div class="flex flex-col sm:flex-row sm:items-start justify-between gap-3 border-b border-outline pb-4">
        <div class="flex items-start gap-3">
          <NuxtLink to="/rahasia-admin/resellers/orders" class="mt-1 p-1.5 rounded-md hover:bg-surface-container transition-colors text-on-surface-variant">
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
            :to="`/rahasia-admin/cetak-resi/${order.id}?type=wholesale`"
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
                          <p class="font-semibold text-on-surface text-xs">{{ item.title }}</p>
                          <p class="text-on-surface-variant text-[10px] font-mono">{{ formatCurrency(item.pricePerDozen) }}/lusin</p>
                        </div>
                      </div>
                    </td>
                    <td class="py-3 px-4">
                      <div class="flex items-center gap-2">
                        <div class="w-3.5 h-3.5 rounded-full border border-outline-variant flex-shrink-0" :style="{ background: item.colorHex }" />
                        <span class="text-on-surface-variant text-xs">{{ item.colorName }}</span>
                      </div>
                    </td>
                    <td class="py-3 px-4 text-center font-bold text-on-surface font-mono">{{ item.qtyDozen }}</td>
                    <td class="py-3 text-right font-mono-price font-bold text-primary">{{ formatCurrency(item.subtotal) }}</td>
                  </tr>
                </tbody>
              </table>
            </div>

            <div class="mt-4 pt-3 border-t border-outline flex justify-between items-center">
              <div class="text-xs font-body text-on-surface-variant">
                <span v-if="order.moqCompliant" class="flex items-center gap-1 text-success font-bold">
                  <Check class="w-3.5 h-3.5" />
                  <span>MOQ Memenuhi Syarat</span>
                </span>
              </div>
              <div class="text-right">
                <p class="font-body font-bold text-base text-primary font-mono-price">{{ formatCurrency(order.totalAmount) }}</p>
                <p class="text-[11px] text-on-surface-variant">Total Tagihan</p>
              </div>
            </div>
          </div>

          <!-- Produksi & Timeline -->
          <div class="bg-surface-container-lowest border border-outline rounded-lg p-6 shadow-subtle space-y-4">
            <h2 class="font-display font-bold text-base text-primary border-b border-outline-variant pb-3">Produksi &amp; Pengiriman</h2>
            <div class="grid grid-cols-3 gap-4 text-xs font-body mb-4">
              <div>
                <p class="text-on-surface-variant text-[10px] uppercase tracking-wider font-semibold mb-1">Mulai Produksi</p>
                <p class="font-semibold text-on-surface">{{ order.productionStartDate ? formatDate(order.productionStartDate) : '—' }}</p>
              </div>
              <div>
                <p class="text-on-surface-variant text-[10px] uppercase tracking-wider font-semibold mb-1">Durasi Kerja</p>
                <p class="font-semibold text-on-surface">{{ order.productionDays }} hari</p>
              </div>
              <div>
                <p class="text-on-surface-variant text-[10px] uppercase tracking-wider font-semibold mb-1">Est. Selesai</p>
                <p class="font-semibold text-on-surface">{{ estimatedFinish }}</p>
              </div>
            </div>

            <!-- Progress steps -->
            <div class="flex items-center gap-0 pt-2">
              <div v-for="(step, idx) in productionSteps" :key="step.label" class="flex-1 flex items-center gap-0">
                <div class="flex flex-col items-center">
                  <div
                    class="w-7 h-7 rounded-full flex items-center justify-center text-xs font-bold border-2 transition-all"
                    :class="step.done
                      ? 'bg-primary border-primary text-on-primary'
                      : step.active
                      ? 'bg-surface border-secondary text-secondary'
                      : 'bg-surface-container-low border-outline text-on-surface-variant'"
                  >
                    <Check v-if="step.done" class="w-3.5 h-3.5" />
                    <span v-else>{{ idx + 1 }}</span>
                  </div>
                  <p class="font-body text-[10px] text-center mt-1.5 text-on-surface-variant leading-tight max-w-[60px]">{{ step.label }}</p>
                </div>
                <div v-if="idx < productionSteps.length - 1" class="flex-1 h-0.5 mx-1 mb-5" :class="step.done ? 'bg-primary' : 'bg-outline'" />
              </div>
            </div>
          </div>
        </div>

        <!-- RIGHT COLUMN -->
        <div class="lg:col-span-5 space-y-6">
          <!-- Informasi Reseller -->
          <div class="bg-surface-container-lowest border border-outline rounded-lg p-6 shadow-subtle space-y-4">
            <h2 class="font-body text-xs font-bold uppercase tracking-wider text-on-surface-variant border-b border-outline-variant pb-2">INFORMASI RESELLER</h2>
            <div class="flex items-start gap-4">
              <div class="w-10 h-10 rounded-full bg-primary text-on-primary flex-shrink-0 flex items-center justify-center font-bold text-sm">
                {{ order.resellerName[0] }}
              </div>
              <div>
                <p class="font-display font-bold text-sm text-on-surface">{{ order.resellerName }}</p>
                <p class="font-body text-xs text-on-surface-variant font-mono">{{ order.resellerCity }}</p>
                <span class="inline-block mt-1 px-2 py-0.5 rounded text-[10px] font-bold bg-surface-container border border-outline-variant">{{ order.resellerTier }}</span>
              </div>
            </div>
            <div class="space-y-2 font-body text-xs border-t border-outline-variant/60 pt-3">
              <div class="flex gap-3">
                <span class="text-on-surface-variant w-20 flex-shrink-0">Kontak</span>
                <span class="font-semibold text-on-surface">{{ order.contactPerson ?? '—' }}</span>
              </div>
              <div class="flex gap-3">
                <span class="text-on-surface-variant w-20 flex-shrink-0">WhatsApp</span>
                <a v-if="order.contactWhatsapp" :href="`https://wa.me/${order.contactWhatsapp?.replace(/\D/g, '')}`" target="_blank" class="font-semibold text-primary hover:underline">{{ order.contactWhatsapp }}</a>
                <span v-else>—</span>
              </div>
            </div>
          </div>

          <!-- Termin Pembayaran -->
          <div class="bg-surface-container-lowest border border-outline rounded-lg p-6 shadow-subtle space-y-4">
            <h2 class="font-body text-xs font-bold uppercase tracking-wider text-on-surface-variant border-b border-outline-variant pb-2">TERMIN PEMBAYARAN</h2>

            <div class="flex justify-between items-start">
              <div>
                <p class="font-body text-xs text-on-surface-variant mb-0.5">Total Tagihan</p>
                <p class="font-mono-price font-bold text-lg text-on-surface">{{ formatCurrency(order.totalAmount) }}</p>
              </div>
              <div class="text-right">
                <p class="font-body text-xs text-on-surface-variant mb-0.5">Sisa Tagihan</p>
                <p class="font-mono-price font-bold text-lg text-secondary">{{ formatCurrency(remainingBalance) }}</p>
              </div>
            </div>

            <div class="space-y-3 pt-2">
              <!-- DP -->
              <div class="flex items-center gap-3 p-3 rounded-md bg-surface-container-low border border-outline-variant">
                <div class="w-7 h-7 rounded-full flex items-center justify-center flex-shrink-0" :class="order.dpPaid ? 'bg-success text-white' : 'bg-surface-container-highest text-on-surface-variant'">
                  <Check v-if="order.dpPaid" class="w-3.5 h-3.5" />
                  <span v-else class="text-xs font-bold">1</span>
                </div>
                <div class="flex-1">
                  <p class="font-body font-semibold text-xs text-on-surface">DP 50%</p>
                  <p class="font-body text-[11px] text-on-surface-variant font-mono">{{ formatCurrency(order.dpAmount) }} {{ order.dpPaidAt ? '· ' + formatDate(order.dpPaidAt) : '· Belum dibayar' }}</p>
                </div>
                <span class="text-[10px] font-bold px-2 py-0.5 rounded-full border" :class="order.dpPaid ? 'bg-success-subtle text-success border-success/30' : 'bg-surface-container text-on-surface-variant border-outline-variant'">
                  {{ order.dpPaid ? 'Lunas' : 'Menunggu' }}
                </span>
              </div>

              <!-- Pelunasan -->
              <div class="flex items-center gap-3 p-3 rounded-md bg-surface-container-low border border-outline-variant">
                <div class="w-7 h-7 rounded-full flex items-center justify-center flex-shrink-0" :class="order.pelunasanPaid ? 'bg-success text-white' : 'bg-surface-container-highest text-on-surface-variant'">
                  <Check v-if="order.pelunasanPaid" class="w-3.5 h-3.5" />
                  <span v-else class="text-xs font-bold">2</span>
                </div>
                <div class="flex-1">
                  <p class="font-body font-semibold text-xs text-on-surface">Pelunasan &amp; Pengiriman</p>
                  <p class="font-body text-[11px] text-on-surface-variant font-mono">{{ formatCurrency(order.totalAmount - order.dpAmount) }} {{ order.pelunasanPaidAt ? '· ' + formatDate(order.pelunasanPaidAt) : '· Belum dibayar' }}</p>
                </div>
                <span class="text-[10px] font-bold px-2 py-0.5 rounded-full border" :class="order.pelunasanPaid ? 'bg-success-subtle text-success border-success/30' : 'bg-surface-container text-on-surface-variant border-outline-variant'">
                  {{ order.pelunasanPaid ? 'Lunas' : 'Menunggu' }}
                </span>
              </div>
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
import { useToast } from '~/composables/useToast'
import type { WholesaleOrder, WholesaleOrderStatus } from '~/types'
import { ArrowLeft, Printer, Check } from 'lucide-vue-next'

definePageMeta({ layout: 'admin' })

const route = useRoute()
const toast = useToast()
const { getWholesaleOrderById, updateWholesaleStatus } = useAdminWholesaleOrders()

const order = ref<WholesaleOrder | null>(null)
const isLoading = ref(true)

async function loadOrder() {
  isLoading.value = true
  try {
    order.value = (await getWholesaleOrderById(route.params.id as string)) ?? null
  } finally {
    isLoading.value = false
  }
}

onMounted(() => {
  loadOrder()
})

async function handleStatusChange(newStatus: WholesaleOrderStatus) {
  if (!order.value) return
  try {
    await updateWholesaleStatus(order.value.id, newStatus)
    order.value.status = newStatus
    if (newStatus === 'diproduksi') order.value.dpPaid = true
    if (newStatus === 'selesai') order.value.pelunasanPaid = true
    toast.success(`Status pesanan grosir #${order.value.orderNumber} berhasil diubah ke ${wholesaleStatusLabel(newStatus)}.`, 'Status Diperbarui')
  } catch (e) {
    toast.error('Gagal memperbarui status pesanan grosir.', 'Error')
  }
}

const totalDozen = computed(() => order.value?.items?.reduce((s, i) => s + i.qtyDozen, 0) ?? 0)
const remainingBalance = computed(() => {
  if (!order.value) return 0
  const paid = (order.value.dpPaid ? order.value.dpAmount : 0) + (order.value.pelunasanPaid ? order.value.totalAmount - order.value.dpAmount : 0)
  return order.value.totalAmount - paid
})

const estimatedFinish = computed(() => {
  if (!order.value?.productionStartDate) return '—'
  const d = new Date(order.value.productionStartDate)
  d.setDate(d.getDate() + (order.value.productionDays || 14))
  return d.toLocaleDateString('id-ID', { day: 'numeric', month: 'short', year: 'numeric' })
})

const productionSteps = computed(() => {
  const s = order.value?.status
  return [
    { label: 'Konfirmasi DP', done: s !== 'menunggu-dp', active: s === 'menunggu-dp' },
    { label: 'Produksi', done: s === 'siap-kirim' || s === 'selesai', active: s === 'diproduksi' },
    { label: 'Siap Kirim', done: s === 'selesai', active: s === 'siap-kirim' },
    { label: 'Selesai', done: s === 'selesai', active: false },
  ]
})

function formatDate(d: string) {
  return new Date(d).toLocaleDateString('id-ID', { day: 'numeric', month: 'short', year: 'numeric' })
}
function formatCurrency(v: number) {
  return new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 }).format(v)
}

function wholesaleStatusLabel(s: WholesaleOrderStatus) {
  const m: Record<WholesaleOrderStatus, string> = { 'menunggu-dp': 'Menunggu DP', diproduksi: 'Diproduksi', 'siap-kirim': 'Siap Kirim', selesai: 'Selesai' }
  return m[s] ?? s
}
function wholesaleStatusPill(s: WholesaleOrderStatus) {
  const m: Record<WholesaleOrderStatus, string> = {
    'menunggu-dp': 'bg-secondary-subtle border-secondary/30 text-secondary',
    diproduksi: 'bg-primary-subtle border-primary/30 text-primary',
    'siap-kirim': 'bg-info-subtle border-info/30 text-info',
    selesai: 'bg-success-subtle border-success/30 text-success'
  }
  return m[s] ?? 'bg-surface-container border-outline text-on-surface-variant'
}

useHead({ title: computed(() => `Pesanan Grosir #${order.value?.orderNumber || ''} — Admin`) })
</script>
