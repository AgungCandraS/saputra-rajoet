<template>
  <div class="min-h-screen bg-surface">
    <!-- Navbar -->
    <header class="border-b border-outline bg-surface-container-lowest sticky top-0 z-50 shadow-subtle">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 h-16 flex items-center justify-between">
        <div class="flex items-center gap-3">
          <div class="w-8 h-8 rounded-md bg-primary text-on-primary flex items-center justify-center font-display font-extrabold text-sm shadow-subtle">
            SR
          </div>
          <span class="font-display font-bold text-base sm:text-lg text-primary">Dashboard Kemitraan Reseller</span>
        </div>
        <div class="flex items-center gap-3">
          <AppButton
            variant="outline"
            size="sm"
            @click="handleLogout"
          >
            <template #icon-left>
              <LogOut class="w-3.5 h-3.5 mr-1" />
            </template>
            Keluar
          </AppButton>
        </div>
      </div>
    </header>

    <main class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8 space-y-8 animate-fade-in">
      <!-- Profile Welcome Header -->
      <div
        v-if="authStore.reseller"
        class="relative overflow-hidden rounded-xl bg-surface-container-lowest border border-outline p-6 sm:p-8 flex flex-col sm:flex-row sm:items-center sm:justify-between gap-6 shadow-ambient"
      >
        <div class="relative z-10 flex items-center gap-4">
          <!-- Avatar Placeholder -->
          <div class="w-14 h-14 rounded-full bg-primary text-on-primary flex items-center justify-center font-display font-bold text-2xl shadow-subtle">
            {{ authStore.reseller.name.charAt(0) }}
          </div>
          <div>
            <div class="flex flex-wrap items-center gap-2">
              <h2 class="font-display font-extrabold text-xl sm:text-2xl text-primary">{{ authStore.reseller.name }}</h2>
              <!-- Recognition Badge -->
              <span
                v-if="authStore.reseller.badge && authStore.reseller.badge !== 'none'"
                class="px-2.5 py-0.5 rounded-full text-[10px] font-bold uppercase tracking-wider bg-secondary-subtle text-secondary border border-secondary/30"
              >
                {{ authStore.reseller.badge }}
              </span>
            </div>
            <p class="font-body text-xs text-on-surface-variant mt-1">
              Mitra resmi sejak {{ formatDate(authStore.reseller.joinedAt) }} &bull; {{ authStore.reseller.city }}, {{ authStore.reseller.province }}
            </p>
          </div>
        </div>

        <div class="relative z-10 flex gap-3">
          <AppButton
            to="/grosir"
            variant="primary"
            size="md"
          >
            <template #icon-left>
              <Plus class="w-4 h-4 mr-1" />
            </template>
            Pesan Grosir Baru
          </AppButton>
        </div>
      </div>

      <!-- Stats Grid -->
      <div v-if="authStore.reseller" class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
        <div class="bg-surface-container-lowest border border-outline rounded-lg p-5 space-y-1 shadow-subtle">
          <p class="font-body text-xs text-on-surface-variant font-bold uppercase tracking-wider">Level Kemitraan</p>
          <p class="font-display font-extrabold text-2xl text-primary">{{ authStore.reseller.tier }}</p>
          <p class="font-body text-xs text-success font-semibold mt-1">Status Kemitraan Aktif</p>
        </div>
        <div class="bg-surface-container-lowest border border-outline rounded-lg p-5 space-y-1 shadow-subtle">
          <p class="font-body text-xs text-on-surface-variant font-bold uppercase tracking-wider">Diskon Grosir</p>
          <p class="font-display font-extrabold text-2xl text-secondary">{{ discountPct }}% OFF</p>
          <p class="font-body text-xs text-on-surface-variant mt-1">Potongan otomatis di kasir</p>
        </div>
        <div class="bg-surface-container-lowest border border-outline rounded-lg p-5 space-y-1 shadow-subtle">
          <p class="font-body text-xs text-on-surface-variant font-bold uppercase tracking-wider">Total Belanja</p>
          <p class="font-mono-price font-bold text-2xl text-primary">{{ formatRupiah(authStore.reseller.totalSales || 0) }}</p>
          <p class="font-body text-xs text-on-surface-variant mt-1">Akumulasi volume pembelian</p>
        </div>
        <div class="bg-surface-container-lowest border border-outline rounded-lg p-5 space-y-1 shadow-subtle">
          <p class="font-body text-xs text-on-surface-variant font-bold uppercase tracking-wider">Restock Terakhir</p>
          <p class="font-display font-bold text-lg text-primary">
            {{ authStore.reseller.lastRestockAt ? formatDate(authStore.reseller.lastRestockAt) : 'Belum Ada' }}
          </p>
          <p class="font-body text-xs text-on-surface-variant mt-1">Transaksi grosir terakhir Anda</p>
        </div>
      </div>

      <!-- Orders Section -->
      <div class="space-y-4">
        <h3 class="font-display font-bold text-lg text-primary">Riwayat Pesanan Grosir Anda</h3>

        <div v-if="isLoading" class="space-y-4">
          <div v-for="i in 3" :key="i" class="h-32 rounded-lg bg-surface-container-lowest border border-outline animate-pulse" />
        </div>

        <div v-else-if="orders.length === 0" class="border border-outline bg-surface-container-lowest rounded-lg p-12 text-center shadow-subtle">
          <div class="w-12 h-12 rounded-full bg-surface-container text-on-surface-variant/40 flex items-center justify-center mx-auto mb-3">
            <Package class="w-6 h-6" />
          </div>
          <h4 class="font-display font-bold text-base text-primary">Belum Ada Transaksi</h4>
          <p class="font-body text-xs text-on-surface-variant mt-1 max-w-sm mx-auto">
            Anda belum pernah melakukan pemesanan grosir. Tekan tombol di atas untuk mulai membuat pesanan grosir perdana Anda.
          </p>
        </div>

        <div v-else class="space-y-4">
          <div
            v-for="order in orders"
            :key="order.id"
            class="bg-surface-container-lowest border border-outline rounded-lg p-5 space-y-4 shadow-subtle card-hover-lift"
          >
            <!-- Card Header -->
            <div class="flex flex-wrap items-center justify-between gap-4 border-b border-outline pb-4">
              <div>
                <span class="font-body text-[11px] text-on-surface-variant">Nomor Pesanan</span>
                <h4 class="font-mono font-bold text-sm text-primary mt-0.5">#{{ order.orderNumber }}</h4>
              </div>
              <div>
                <span class="font-body text-[11px] text-on-surface-variant">Tanggal</span>
                <p class="font-body text-xs text-on-surface mt-0.5">{{ formatDate(order.createdAt) }}</p>
              </div>
              <div>
                <span class="font-body text-[11px] text-on-surface-variant text-right block">Total Tagihan</span>
                <p class="font-mono-price font-bold text-sm text-primary mt-0.5">{{ formatRupiah(order.totalAmount) }}</p>
              </div>
              <div class="flex items-center gap-2">
                <!-- Status Badge -->
                <StatusPill :status="order.status" />
                <span
                  class="px-2.5 py-0.5 rounded-full text-[10px] font-bold uppercase tracking-wide font-mono border"
                  :class="order.paymentStatus === 'paid' ? 'bg-success-subtle text-success border-success/30' : 'bg-warning-subtle text-warning border-warning/30'"
                >
                  {{ order.paymentStatus === 'paid' ? 'Lunas' : 'DP / Pending' }}
                </span>
              </div>
            </div>

            <!-- Items List -->
            <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
              <div class="space-y-3">
                <div v-for="item in order.items" :key="item.productId" class="flex gap-3 items-center">
                  <div class="w-12 h-12 rounded-md bg-surface-container-low border border-outline-variant overflow-hidden flex-shrink-0">
                    <img
                      v-if="item.image"
                      :src="item.image"
                      :alt="item.title"
                      class="w-full h-full object-cover"
                    />
                    <div v-else class="w-full h-full flex items-center justify-center text-[10px] text-on-surface-variant/40">
                      No Img
                    </div>
                  </div>
                  <div>
                    <h5 class="font-display font-bold text-xs text-primary line-clamp-1">{{ item.title }}</h5>
                    <p class="font-body text-[11px] text-on-surface-variant mt-0.5">
                      {{ item.colorName }} &bull; {{ item.qtyDozen }} Lusin ({{ item.qtyDozen * 12 }} Pcs) @{{ formatRupiah(item.pricePerDozen) }}/Lusin
                    </p>
                  </div>
                </div>
              </div>

              <!-- Shipping & Payment Actions -->
              <div class="flex flex-col justify-between items-end gap-4 p-4 rounded-lg bg-surface-container-low border border-outline text-xs">
                <div class="w-full space-y-1">
                  <div class="flex justify-between">
                    <span class="text-on-surface-variant">DP 50%:</span>
                    <span class="font-mono-price font-bold text-primary">{{ formatRupiah(order.dpAmount) }}</span>
                  </div>
                  <div class="flex justify-between">
                    <span class="text-on-surface-variant">Kurir Pengiriman:</span>
                    <span class="font-semibold text-on-surface">{{ order.courier?.name || 'J&T Express' }} ({{ order.courier?.service || 'REG' }})</span>
                  </div>
                  <div v-if="order.courier?.trackingNumber" class="flex justify-between">
                    <span class="text-on-surface-variant">Nomor Resi:</span>
                    <span class="text-primary font-bold font-mono">{{ order.courier.trackingNumber }}</span>
                  </div>
                </div>

                <div class="flex gap-2">
                  <a
                    :href="getWhatsAppLink(order)"
                    target="_blank"
                    rel="noopener noreferrer"
                    class="h-8 px-3.5 bg-surface-container-lowest hover:bg-surface-container border border-outline rounded-md text-success font-body text-xs font-bold transition-all flex items-center justify-center gap-1.5 shadow-subtle"
                  >
                    <BrandIcons name="whatsapp" size="xs" />
                    <span>Chat Admin</span>
                  </a>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </main>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useResellerAuthStore } from '~/stores/resellerAuth'
import { formatRupiah } from '~/utils/pricing'
import { LogOut, Plus, Package } from 'lucide-vue-next'
import StatusPill from '~/components/ui/StatusPill.vue'
import BrandIcons from '~/components/ui/BrandIcons.vue'

const authStore = useResellerAuthStore()
const router = useRouter()
const config = useRuntimeConfig()

const orders = ref<any[]>([])
const isLoading = ref(true)

// Verification: Redirect to login if not authenticated
onMounted(() => {
  if (!authStore.isAuthenticated) {
    router.push('/reseller/login')
  } else {
    fetchResellerOrders()
  }
})

// Resolve Discount percentage based on reseller's tier
const discountPct = computed(() => {
  const tier = authStore.reseller?.tier?.toLowerCase()
  if (tier === 'pro') return 25
  if (tier === 'pertumbuhan') return 15
  return 10 // Pemula/Standard default discount
})

async function fetchResellerOrders() {
  isLoading.value = true
  try {
    const data = await $fetch<any[]>(`${config.public.baseUrl}/api/reseller/orders`, {
      headers: {
        Authorization: `Bearer ${authStore.token}`,
      },
    })
    orders.value = data
  } catch (e) {
    console.error('Gagal mengambil riwayat pesanan:', e)
  } finally {
    isLoading.value = false
  }
}

function handleLogout() {
  authStore.logout()
  router.push('/reseller/login')
}

function formatDate(dateStr: string) {
  if (!dateStr) return '-'
  const d = new Date(dateStr)
  return d.toLocaleDateString('id-ID', {
    day: 'numeric',
    month: 'long',
    year: 'numeric',
  })
}

function getWhatsAppLink(order: any) {
  const number = config.public.whatsapp || '6281234567890'
  const text = encodeURIComponent(
    `Halo Admin Saputra Rajut,\nSaya ingin menanyakan update untuk pesanan grosir saya *#${order.orderNumber}* atas nama *${order.resellerName}*.\n\nTerima kasih!`
  )
  return `https://wa.me/${number}?text=${text}`
}
</script>

