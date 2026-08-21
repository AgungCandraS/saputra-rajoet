<template>
  <div class="py-8 md:py-12 max-w-[1280px] mx-auto px-4 md:px-8 space-y-8">
    <div class="border-b border-outline pb-4 flex items-center justify-between">
      <div>
        <h1 class="font-display font-bold text-2xl sm:text-3xl text-primary">
          Keranjang Belanja
        </h1>
        <p class="text-xs sm:text-sm text-on-surface-variant mt-0.5">Periksa kembali item pesanan sebelum menuju pembayaran.</p>
      </div>
      <span v-if="!cartStore.isEmpty" class="text-xs font-mono font-bold text-primary bg-primary-subtle px-2.5 py-1 rounded-full border border-primary/20">
        {{ cartStore.itemCount }} produk
      </span>
    </div>

    <!-- Empty Cart State -->
    <div v-if="cartStore.isEmpty" class="py-16 text-center bg-surface-container-lowest rounded-lg border border-outline p-8 max-w-lg mx-auto space-y-4 shadow-subtle animate-fade-in">
      <div class="w-14 h-14 rounded-full bg-surface-container text-on-surface-variant/50 mx-auto flex items-center justify-center">
        <ShoppingBag class="w-7 h-7" />
      </div>
      <h2 class="font-display font-bold text-xl text-primary">Keranjang Belanja Anda Kosong</h2>
      <p class="text-xs text-on-surface-variant leading-relaxed max-w-xs mx-auto">
        Jelajahi berbagai pilihan busana dan kain rajut terbaik kami di katalog atau pilih paket grosir hemat.
      </p>
      <div class="pt-2 flex justify-center gap-3">
        <AppButton to="/katalog" variant="primary" size="md">Lihat Katalog</AppButton>
        <AppButton to="/grosir" variant="outline" size="md">Paket Grosir</AppButton>
      </div>
    </div>

    <!-- Filled Cart Layout -->
    <div v-else class="grid grid-cols-1 lg:grid-cols-3 gap-8">
      <!-- Left Column: Line Items -->
      <div class="lg:col-span-2 space-y-8">
        <!-- Group 1: Produk Retail -->
        <div v-if="cartStore.items.length > 0" class="space-y-4">
          <div class="flex items-center justify-between border-b border-outline pb-2">
            <h2 class="font-bold text-xs uppercase tracking-wider text-primary">1. Produk Retail (Eceran)</h2>
            <span class="text-xs text-on-surface-variant font-mono">{{ cartStore.items.length }} item</span>
          </div>

          <div class="space-y-3">
            <div
              v-for="item in cartStore.items"
              :key="`${item.productId}-${item.size}`"
              class="flex gap-4 p-4 bg-surface-container-lowest border border-outline rounded-lg items-center shadow-subtle card-hover-lift"
            >
              <NuxtImg :src="item.product.images?.[0] || ''" :alt="item.product.title" class="w-16 h-20 sm:w-20 sm:h-24 object-cover rounded-md bg-surface-container-low border border-outline-variant flex-shrink-0" />

              <div class="flex-1 min-w-0 space-y-1">
                <h3 class="font-display font-semibold text-sm sm:text-base text-primary truncate">{{ item.product.title }}</h3>
                <p class="text-xs text-on-surface-variant">
                  Warna: <strong class="text-on-surface">{{ item.product.color }}</strong> &bull; Ukuran: <strong class="text-on-surface">{{ item.size }}</strong>
                </p>
                <div class="flex items-center gap-2 pt-0.5">
                  <span class="font-mono-price text-sm text-primary font-bold">
                    {{ formatRupiah(item.product.price) }}
                  </span>
                  <span v-if="item.product.originalPrice" class="font-mono text-xs text-on-surface-variant line-through">
                    {{ formatRupiah(item.product.originalPrice) }}
                  </span>
                </div>
              </div>

              <!-- Quantity Stepper -->
              <div class="flex items-center border border-outline rounded-md bg-surface-container-low overflow-hidden">
                <button
                  type="button"
                  class="px-2.5 py-1 text-xs text-on-surface-variant hover:bg-surface-container font-bold min-h-[32px] cursor-pointer"
                  @click="updateQty(item, item.qty - 1)"
                >
                  -
                </button>
                <span class="px-2.5 py-1 font-mono text-xs font-bold">{{ item.qty }}</span>
                <button
                  type="button"
                  class="px-2.5 py-1 text-xs text-on-surface-variant hover:bg-surface-container font-bold min-h-[32px] cursor-pointer"
                  @click="updateQty(item, item.qty + 1)"
                >
                  +
                </button>
              </div>

              <!-- Subtotal Line & Remove -->
              <div class="text-right space-y-1 shrink-0">
                <div class="font-mono-price text-xs sm:text-sm text-primary font-bold">
                  {{ formatRupiah(item.product.price * item.qty) }}
                </div>
                <button
                  type="button"
                  class="text-[11px] text-error hover:underline font-semibold flex items-center gap-1 ml-auto cursor-pointer"
                  @click="removeItem(item)"
                >
                  <Trash2 class="w-3 h-3" />
                  <span>Hapus</span>
                </button>
              </div>
            </div>
          </div>
        </div>

        <!-- Group 2: Paket Grosir -->
        <div v-if="cartStore.wholesalePackages.length > 0" class="space-y-4">
          <div class="flex items-center justify-between border-b border-outline pb-2">
            <h2 class="font-bold text-xs uppercase tracking-wider text-secondary flex items-center gap-2">
              <span>2. Paket Grosir Custom</span>
              <span class="px-2 py-0.5 bg-secondary text-on-secondary text-[10px] font-mono font-bold rounded-full">GROSIR</span>
            </h2>
          </div>

          <div class="space-y-4">
            <div
              v-for="pkg in cartStore.wholesalePackages"
              :key="pkg.id"
              class="p-5 bg-surface-container-lowest border-2 border-secondary/30 rounded-lg space-y-4 shadow-subtle"
            >
              <div class="flex items-center justify-between border-b border-outline-variant pb-3">
                <div>
                  <span class="px-2.5 py-0.5 bg-secondary text-on-secondary text-[10px] font-mono font-bold uppercase rounded-full">
                    GROSIR BATCH
                  </span>
                  <h3 class="font-display font-bold text-base sm:text-lg text-primary mt-1">{{ pkg.tierName }}</h3>
                </div>
                <div class="text-right">
                  <span class="font-mono-price text-sm sm:text-base text-secondary font-bold">
                    {{ formatRupiah(pkg.rows.reduce((sum, r) => sum + r.qty * pkg.pricePerPcs, 0)) }}
                  </span>
                  <button
                    type="button"
                    class="block text-xs text-error hover:underline ml-auto mt-1 cursor-pointer font-semibold"
                    @click="removePackage(pkg)"
                  >
                    Hapus Paket
                  </button>
                </div>
              </div>

              <!-- Item rows inside package -->
              <div class="space-y-1.5 text-xs font-mono">
                <div
                  v-for="(r, rIdx) in pkg.rows"
                  :key="rIdx"
                  class="flex items-center justify-between py-1 border-b border-outline-variant/30 text-on-surface"
                >
                  <span>{{ r.productTitle }} ({{ r.color }}, {{ r.size }}) &times; {{ r.qty }} pcs</span>
                  <span class="font-bold text-primary">{{ formatRupiah(r.qty * pkg.pricePerPcs) }}</span>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- Voucher Input & Shipping Estimator -->
        <div class="grid grid-cols-1 md:grid-cols-2 gap-6 pt-4 border-t border-outline">
          <!-- Voucher Section -->
          <div class="bg-surface-container-low p-4 rounded-lg border border-outline space-y-3 shadow-subtle">
            <div class="flex items-center gap-1.5">
              <Ticket class="w-4 h-4 text-primary" />
              <label class="text-xs font-bold uppercase tracking-wider text-on-surface">Kupon / Voucher Diskon</label>
            </div>
            <div class="flex gap-2">
              <input
                v-model="voucherCodeInput"
                type="text"
                placeholder="Contoh: HEMAT10 / GROSIRSERU"
                class="input-field text-xs uppercase font-mono bg-surface-container-lowest flex-1"
              />
              <AppButton variant="primary" size="sm" @click="handleApplyVoucher">
                Gunakan
              </AppButton>
            </div>
            <p v-if="voucherMessage" :class="voucherSuccess ? 'text-success font-bold' : 'text-error font-bold'" class="text-xs">
              {{ voucherMessage }}
            </p>
          </div>

          <!-- Estimasi Ongkir Section -->
          <div class="bg-surface-container-low p-4 rounded-lg border border-outline space-y-3 shadow-subtle">
            <div class="flex items-center justify-between">
              <div class="flex items-center gap-1.5">
                <Truck class="w-4 h-4 text-primary" />
                <label class="text-xs font-bold uppercase tracking-wider text-on-surface">Estimasi Ongkir</label>
              </div>
              <span v-if="isEstimating" class="text-[10px] font-mono text-secondary animate-pulse font-bold">Menghitung...</span>
              <span v-else-if="selectedCity" class="text-[10px] font-mono text-success bg-success-subtle px-2 py-0.5 rounded border border-success/30 font-bold">Tarif Terhitung</span>
            </div>
            <select v-model="selectedCity" class="input-field text-xs bg-surface-container-lowest w-full min-h-[40px] cursor-pointer">
              <option value="">Pilih Kota Tujuan Pengiriman...</option>
              <option value="Bandung">Bandung (Jawa Barat)</option>
              <option value="Jakarta">DKI Jakarta</option>
              <option value="Surabaya">Surabaya (Jawa Timur)</option>
              <option value="Semarang">Semarang (Jawa Tengah)</option>
              <option value="Yogyakarta">DI Yogyakarta</option>
              <option value="Medan">Medan (Sumatera Utara)</option>
              <option value="Makassar">Makassar (Sulawesi Selatan)</option>
              <option value="Denpasar">Denpasar (Bali)</option>
              <option value="Palembang">Palembang (Sumatera Selatan)</option>
              <option value="Balikpapan">Balikpapan (Kalimantan Timur)</option>
            </select>
          </div>
        </div>
      </div>

      <!-- Right Sidebar: Ringkasan Pesanan Card -->
      <div class="space-y-6">
        <div class="bg-surface-container-lowest border border-outline rounded-lg p-6 shadow-ambient space-y-4 sticky top-24">
          <h2 class="font-display font-bold text-lg sm:text-xl text-primary border-b border-outline pb-3">
            Ringkasan Pesanan
          </h2>

          <div class="space-y-2.5 text-xs sm:text-sm">
            <div class="flex justify-between text-on-surface-variant">
              <span>Subtotal Produk:</span>
              <span class="font-mono-price text-on-surface font-bold">{{ formatRupiah(cartStore.subtotal) }}</span>
            </div>

            <div v-if="cartStore.wholesaleDiscount > 0" class="flex justify-between text-secondary font-bold">
              <span>Diskon Grosir:</span>
              <span class="font-mono-price font-bold">- {{ formatRupiah(cartStore.wholesaleDiscount) }}</span>
            </div>

            <div v-if="cartStore.voucherDiscount > 0" class="flex justify-between text-success font-bold">
              <span>Diskon Voucher ({{ cartStore.voucherCode }}):</span>
              <span class="font-mono-price font-bold">- {{ formatRupiah(cartStore.voucherDiscount) }}</span>
            </div>

            <div class="flex justify-between text-on-surface-variant">
              <span>Estimasi Ongkos Kirim:</span>
              <span class="font-mono-price text-on-surface font-bold">
                {{ cartStore.shippingCost > 0 ? formatRupiah(cartStore.shippingCost) : 'Pilih kota tujuan' }}
              </span>
            </div>

            <div class="pt-3 border-t border-outline flex justify-between items-baseline">
              <span class="font-bold text-sm sm:text-base text-primary">Total Pembayaran:</span>
              <span class="font-mono-price text-xl sm:text-2xl text-primary font-bold">
                {{ formatRupiah(cartStore.total) }}
              </span>
            </div>
          </div>

          <AppButton to="/checkout" variant="primary" size="lg" block @click="navigateTo('/checkout')">
            <template #icon-right>
              <ArrowRight class="w-4 h-4 ml-1.5" />
            </template>
            Lanjut ke Checkout
          </AppButton>

          <div class="text-[11px] text-center text-on-surface-variant font-medium bg-surface-container-low p-2.5 rounded-md border border-outline-variant flex items-center justify-center gap-1.5">
            <Lock class="w-3.5 h-3.5 text-primary" />
            <span>Checkout cepat &amp; aman sebagai tamu (Guest Checkout)</span>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { useCartStore } from '~/stores/cart'
import { useToast } from '~/composables/useToast'
import { formatRupiah } from '~/utils/pricing'
import { ShoppingBag, Trash2, Ticket, Truck, ArrowRight, Lock } from 'lucide-vue-next'

const cartStore = useCartStore()
const toast = useToast()

const voucherCodeInput = ref('')
const voucherMessage = ref('')
const voucherSuccess = ref(false)
const selectedCity = ref(cartStore.destinationCity || '')
const isEstimating = ref(false)

watch(selectedCity, async (newCity) => {
  if (!newCity) {
    cartStore.shippingCost = 0
    return
  }
  isEstimating.value = true
  try {
    await cartStore.setShippingEstimate(newCity)
    toast.success(`Estimasi ongkir ke ${newCity}: ${formatRupiah(cartStore.shippingCost)}`, 'Ongkir Otomatis')
  } catch (e) {
    console.error('Gagal hitung ongkir:', e)
  } finally {
    isEstimating.value = false
  }
})

function updateQty(item: any, newQty: number) {
  cartStore.updateQty(item.productId, item.size, newQty)
}

function removeItem(item: any) {
  cartStore.removeItem(item.productId, item.size)
  toast.info(`"${item.product.title}" dihapus dari keranjang.`, 'Keranjang')
}

function removePackage(pkg: any) {
  cartStore.removeWholesalePackage(pkg.id)
  toast.info(`"${pkg.tierName}" dihapus dari keranjang.`, 'Keranjang')
}

async function handleApplyVoucher() {
  if (!voucherCodeInput.value) return
  const res = await cartStore.applyVoucher(voucherCodeInput.value)
  voucherMessage.value = res.message
  voucherSuccess.value = res.success
  if (res.success) {
    toast.success(res.message, 'Diskon Dipasang')
  } else {
    toast.error(res.message, 'Gagal Dipasang')
  }
}

useHead({
  title: 'Keranjang Belanja — Saputra Rajut'
})
</script>
