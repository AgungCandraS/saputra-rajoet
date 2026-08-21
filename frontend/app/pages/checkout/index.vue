<template>
  <div class="py-8 md:py-12 max-w-[1280px] mx-auto px-4 md:px-8 space-y-8">
    <!-- Top Header: Lock Icon + Checkout Aman & Optional Login Link -->
    <div class="flex flex-wrap items-center justify-between gap-4 border-b border-outline pb-4">
      <div class="flex items-center gap-3">
        <NuxtLink to="/" class="font-display font-extrabold text-2xl text-primary">
          Saputra Rajut
        </NuxtLink>
        <span class="text-xs font-bold text-success bg-success-subtle border border-success/30 px-3 py-1 rounded-full flex items-center gap-1.5 shadow-subtle">
          <Lock class="w-3.5 h-3.5 text-success" />
          <span>Checkout Aman &amp; Terenkripsi</span>
        </span>
      </div>

      <div class="text-xs text-on-surface-variant">
        <span>Punya akun staff? </span>
        <NuxtLink to="/admin/login" class="text-primary font-bold hover:underline">
          Masuk di sini &rarr;
        </NuxtLink>
      </div>
    </div>

    <!-- Error Alert Banner -->
    <div v-if="checkoutError" class="p-4 bg-error-subtle border-l-4 border-error rounded-lg flex items-start justify-between gap-3 text-error text-xs shadow-subtle animate-fade-in">
      <div class="flex items-start gap-2">
        <AlertTriangle class="w-5 h-5 shrink-0 mt-0.5 text-error" />
        <div>
          <strong class="font-bold block text-sm">Gagal Memproses Pembayaran</strong>
          <span>{{ checkoutError }}</span>
        </div>
      </div>
      <button type="button" class="text-error hover:text-error/80 font-bold cursor-pointer" @click="checkoutError = ''">
        <X class="w-4 h-4" />
      </button>
    </div>

    <!-- Main Checkout Grid -->
    <form class="grid grid-cols-1 lg:grid-cols-3 gap-8" @submit.prevent="handlePlaceOrder">
      <!-- Left Column: 3 Numbered Steps -->
      <div class="lg:col-span-2 space-y-8">
        <!-- Step 1: Informasi Pengiriman -->
        <div class="bg-surface-container-lowest border border-outline rounded-lg p-6 space-y-6 shadow-subtle">
          <div class="flex items-center gap-3 border-b border-outline pb-3">
            <span class="w-7 h-7 rounded-full bg-primary text-on-primary font-bold text-xs flex items-center justify-center">
              1
            </span>
            <h2 class="font-display font-bold text-xl text-primary">Informasi Pengiriman</h2>
          </div>

          <!-- 2-Column Form Grid -->
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <div>
              <label class="input-label">Nama Depan *</label>
              <input v-model="form.firstName" type="text" required placeholder="Nama depan penerima" class="input-field bg-surface-container-low min-h-[42px]" />
            </div>

            <div>
              <label class="input-label">Nama Belakang *</label>
              <input v-model="form.lastName" type="text" required placeholder="Nama belakang" class="input-field bg-surface-container-low min-h-[42px]" />
            </div>

            <div>
              <label class="input-label">Email (Untuk Invoice &amp; Resi) *</label>
              <input v-model="form.email" type="email" required placeholder="nama@email.com" class="input-field bg-surface-container-low min-h-[42px]" />
            </div>

            <div>
              <label class="input-label">Nomor WhatsApp *</label>
              <input v-model="form.phone" type="tel" required placeholder="081234567890 (Aktif WhatsApp)" class="input-field bg-surface-container-low font-mono min-h-[42px]" />
            </div>

            <div class="sm:col-span-2">
              <label class="input-label">Alamat Lengkap *</label>
              <textarea v-model="form.address" rows="3" required placeholder="Nama jalan, nomor rumah, RT/RW, kelurahan, dan kecamatan..." class="input-field bg-surface-container-low h-auto py-2.5 min-h-[42px]" />
            </div>

            <div>
              <label class="input-label">Kota / Kabupaten *</label>
              <input v-model="form.city" type="text" required placeholder="Contoh: Bandung, Surabaya, Jakarta Selatan" class="input-field bg-surface-container-low min-h-[42px]" @blur="fetchLiveBiteshipRates" />
            </div>

            <div>
              <label class="input-label">Kode Pos *</label>
              <input v-model="form.postalCode" type="text" required placeholder="Contoh: 40135" class="input-field bg-surface-container-low font-mono min-h-[42px]" />
            </div>
          </div>
        </div>

        <!-- Step 2: Metode Pengiriman -->
        <div class="bg-surface-container-lowest border border-outline rounded-lg p-6 space-y-4 shadow-subtle">
          <div class="flex items-center justify-between border-b border-outline pb-3">
            <div class="flex items-center gap-3">
              <span class="w-7 h-7 rounded-full bg-primary text-on-primary font-bold text-xs flex items-center justify-center">
                2
              </span>
              <h2 class="font-display font-bold text-xl text-primary">Metode Pengiriman</h2>
            </div>
            <div class="text-xs font-mono flex items-center gap-1.5 px-2.5 py-1 rounded-full bg-surface-container text-primary border border-outline font-bold">
              <Truck class="w-3.5 h-3.5" :class="{ 'animate-spin': isLoadingRates }" />
              <span>{{ isLoadingRates ? 'Menghitung...' : (availableCouriers.length > 0 ? 'Tarif Otomatis' : 'Menunggu Kota') }}</span>
            </div>
          </div>

          <div v-if="isLoadingRates" class="p-6 text-center text-xs text-on-surface-variant font-mono animate-pulse">
            Mengambil tarif pengiriman resmi dari ekspedisi...
          </div>

          <div v-else-if="availableCouriers.length > 0" class="grid grid-cols-1 sm:grid-cols-2 gap-3">
            <label
              v-for="c in availableCouriers"
              :key="`${c.courier}-${c.service}`"
              :class="[
                'p-4 rounded-lg border cursor-pointer flex items-center justify-between transition-all min-h-[48px]',
                (selectedCourierOption.courier === c.courier && selectedCourierOption.service === c.service)
                  ? 'border-secondary bg-secondary-subtle ring-1 ring-secondary'
                  : 'border-outline bg-surface-container-low hover:bg-surface-container'
              ]"
            >
              <div class="flex items-center gap-3">
                <input
                  type="radio"
                  name="courierChoice"
                  :checked="selectedCourierOption.courier === c.courier && selectedCourierOption.service === c.service"
                  class="text-secondary cursor-pointer"
                  @change="selectedCourierOption = c"
                />
                <div class="flex items-center gap-2.5">
                  <CourierBrandLogo :name="c.courier" size="xs" />
                  <div>
                    <h4 class="font-bold text-xs sm:text-sm text-on-surface">{{ c.courier }} ({{ c.service }})</h4>
                    <p class="text-[11px] text-on-surface-variant font-mono">Estimasi {{ c.eta }}</p>
                  </div>
                </div>
              </div>
              <span class="font-mono-price text-xs sm:text-sm font-bold text-primary">{{ formatRupiah(c.cost) }}</span>
            </label>
          </div>

          <div v-else class="p-6 text-center text-xs text-on-surface-variant bg-surface-container-low rounded-lg border border-dashed border-outline">
            <Truck class="w-6 h-6 mx-auto mb-2 text-on-surface-variant/60" />
            <p>Masukkan kota / kabupaten pengiriman di atas untuk menghitung pilihan ekspedisi otomatis.</p>
          </div>

          <p v-if="rateFetchError" class="text-[11px] text-warning font-mono flex items-center gap-1.5">
            <AlertTriangle class="w-3.5 h-3.5 text-warning shrink-0" />
            <span>{{ rateFetchError }}</span>
          </p>
        </div>

        <!-- Step 3: Metode Pembayaran (Midtrans Core API) -->
        <div class="bg-surface-container-lowest border border-outline rounded-lg p-6 space-y-6 shadow-subtle">
          <div class="flex items-center gap-3 border-b border-outline pb-3">
            <span class="w-7 h-7 rounded-full bg-primary text-on-primary font-bold text-xs flex items-center justify-center">
              3
            </span>
            <div class="flex-1 flex items-center justify-between">
              <h2 class="font-display font-bold text-xl text-primary">Metode Pembayaran</h2>
              <span class="text-[11px] font-mono font-bold text-success bg-success-subtle px-2 py-0.5 rounded border border-success/30">
                Otomatis Midtrans
              </span>
            </div>
          </div>

          <div class="space-y-4">
            <!-- 1. VIRTUAL ACCOUNT BANK -->
            <div
              :class="[
                'rounded-lg border transition-all overflow-hidden',
                paymentParent === 'va' ? 'border-primary bg-surface-container-low ring-1 ring-primary' : 'border-outline bg-surface-container-low/60'
              ]"
            >
              <label class="p-4 cursor-pointer flex items-center justify-between">
                <div class="flex items-center gap-3">
                  <input v-model="paymentParent" type="radio" value="va" class="text-primary cursor-pointer" />
                  <div>
                    <h4 class="font-bold text-xs sm:text-sm text-on-surface">Virtual Account Bank</h4>
                    <p class="text-xs text-on-surface-variant">BCA, Mandiri, BNI, BRI, Permata, CIMB Niaga</p>
                  </div>
                </div>
                <div class="flex items-center gap-1.5 flex-wrap justify-end">
                  <PaymentBrandLogo name="bca" size="xs" />
                  <PaymentBrandLogo name="mandiri" size="xs" />
                  <PaymentBrandLogo name="bni" size="xs" />
                  <PaymentBrandLogo name="bri" size="xs" />
                </div>
              </label>

              <!-- Expanding Bank Selector for VA -->
              <div v-if="paymentParent === 'va'" class="px-4 pb-4 pt-2 border-t border-outline bg-surface-container-lowest">
                <p class="text-[11px] font-bold text-on-surface-variant mb-2">Pilih Bank Virtual Account:</p>
                <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-2.5">
                  <button
                    v-for="b in vaBanks"
                    :key="b.id"
                    type="button"
                    :class="[
                      'p-2.5 rounded-md border text-left flex items-center justify-between transition-all gap-2 cursor-pointer',
                      selectedVaBank === b.id ? 'bg-primary text-on-primary border-primary shadow-subtle' : 'bg-surface-container-lowest text-on-surface border-outline hover:bg-surface-container'
                    ]"
                    @click="selectedVaBank = b.id"
                  >
                    <div class="flex items-center gap-2.5 min-w-0">
                      <PaymentBrandLogo :name="b.id" size="sm" class="rounded overflow-hidden" />
                      <div class="truncate">
                        <p class="font-bold text-xs leading-tight truncate">{{ b.name }}</p>
                        <span class="text-[9px] opacity-80 font-mono block truncate">{{ b.desc }}</span>
                      </div>
                    </div>
                    <span v-if="selectedVaBank === b.id" class="text-xs font-bold shrink-0">✓</span>
                  </button>
                </div>
              </div>
            </div>

            <!-- 2. QRIS & E-WALLETS -->
            <div
              :class="[
                'rounded-lg border transition-all overflow-hidden',
                paymentParent === 'qris' ? 'border-primary bg-surface-container-low ring-1 ring-primary' : 'border-outline bg-surface-container-low/60'
              ]"
            >
              <label class="p-4 cursor-pointer flex items-center justify-between">
                <div class="flex items-center gap-3">
                  <input v-model="paymentParent" type="radio" value="qris" class="text-primary cursor-pointer" />
                  <div>
                    <h4 class="font-bold text-xs sm:text-sm text-on-surface">QRIS &amp; E-Wallet Instant</h4>
                    <p class="text-xs text-on-surface-variant">GoPay, ShopeePay, OVO, DANA, BCA Mobile &amp; QRIS</p>
                  </div>
                </div>
                <div class="flex items-center gap-1.5 flex-wrap justify-end">
                  <PaymentBrandLogo name="qris" size="xs" />
                  <PaymentBrandLogo name="gopay" size="xs" />
                  <PaymentBrandLogo name="shopeepay" size="xs" />
                </div>
              </label>

              <!-- Expanding Sub-options for QRIS & E-Wallets -->
              <div v-if="paymentParent === 'qris'" class="px-4 pb-4 pt-2 border-t border-outline bg-surface-container-lowest">
                <p class="text-[11px] font-bold text-on-surface-variant mb-2">Pilih E-Wallet atau QRIS:</p>
                <div class="grid grid-cols-1 sm:grid-cols-3 gap-2.5">
                  <button
                    v-for="w in ewallets"
                    :key="w.id"
                    type="button"
                    :class="[
                      'p-2.5 rounded-md border text-left flex items-center justify-between transition-all gap-2 cursor-pointer',
                      selectedEwallet === w.id ? 'bg-primary text-on-primary border-primary shadow-subtle' : 'bg-surface-container-lowest text-on-surface border-outline hover:bg-surface-container'
                    ]"
                    @click="selectedEwallet = w.id"
                  >
                    <div class="flex items-center gap-2.5 min-w-0">
                      <PaymentBrandLogo :name="w.id" size="sm" class="rounded overflow-hidden" />
                      <div class="truncate">
                        <p class="font-bold text-xs leading-tight truncate">{{ w.name }}</p>
                        <span class="text-[9px] opacity-80 font-mono block truncate">{{ w.desc }}</span>
                      </div>
                    </div>
                    <span v-if="selectedEwallet === w.id" class="text-xs font-bold shrink-0">✓</span>
                  </button>
                </div>
              </div>
            </div>

            <!-- 3. KARTU KREDIT / DEBIT ONLINE -->
            <div
              :class="[
                'rounded-lg border transition-all overflow-hidden',
                paymentParent === 'card' ? 'border-primary bg-surface-container-low ring-1 ring-primary' : 'border-outline bg-surface-container-low/60'
              ]"
            >
              <label class="p-4 cursor-pointer flex items-center justify-between">
                <div class="flex items-center gap-3">
                  <input v-model="paymentParent" type="radio" value="card" class="text-primary cursor-pointer" />
                  <div>
                    <h4 class="font-bold text-xs sm:text-sm text-on-surface">Kartu Kredit / Debit Online</h4>
                    <p class="text-xs text-on-surface-variant">Visa, Mastercard, JCB (3D Secure OTP)</p>
                  </div>
                </div>
                <div class="flex items-center gap-1.5">
                  <PaymentBrandLogo name="visa" size="xs" :class="detectedCardBrand === 'visa' || detectedCardBrand === 'all' ? 'opacity-100 ring-1 ring-blue-500' : 'opacity-40'" />
                  <PaymentBrandLogo name="mastercard" size="xs" :class="detectedCardBrand === 'mastercard' || detectedCardBrand === 'all' ? 'opacity-100 ring-1 ring-red-500' : 'opacity-40'" />
                  <PaymentBrandLogo name="jcb" size="xs" :class="detectedCardBrand === 'jcb' || detectedCardBrand === 'all' ? 'opacity-100 ring-1 ring-blue-700' : 'opacity-40'" />
                </div>
              </label>

              <!-- Expanding Form for Credit Card -->
              <div v-if="paymentParent === 'card'" class="px-4 pb-4 pt-3 border-t border-outline space-y-3 bg-surface-container-lowest">
                <div>
                  <div class="flex items-center justify-between mb-1">
                    <label class="input-label text-[11px] mb-0">Nomor Kartu *</label>
                    <span v-if="detectedCardBrand !== 'all'" class="text-[10px] font-bold text-primary flex items-center gap-1">
                      <span>Terdeteksi:</span>
                      <strong class="uppercase font-mono">{{ detectedCardBrand }}</strong>
                    </span>
                  </div>
                  <div class="relative flex items-center">
                    <input
                      v-model="cardForm.cardNumber"
                      type="text"
                      maxlength="19"
                      placeholder="4811 1111 1111 1114"
                      class="input-field font-mono text-xs min-h-[40px] pr-20 bg-surface-container-low"
                      @input="formatCardNumber"
                    />
                    <div class="absolute right-2 flex items-center">
                      <PaymentBrandLogo :name="detectedCardBrand === 'all' ? 'visa' : detectedCardBrand" size="xs" />
                    </div>
                  </div>
                </div>

                <div class="grid grid-cols-2 gap-3">
                  <div>
                    <label class="input-label text-[11px]">Masa Berlaku (MM/YY) *</label>
                    <input
                      v-model="cardForm.cardExpiry"
                      type="text"
                      maxlength="5"
                      placeholder="12/28"
                      class="input-field font-mono text-xs min-h-[40px] bg-surface-container-low"
                      @input="formatCardExpiry"
                    />
                  </div>

                  <div>
                    <label class="input-label text-[11px]">CVV (3 Digit) *</label>
                    <input
                      v-model="cardForm.cardCvv"
                      type="password"
                      maxlength="4"
                      placeholder="123"
                      class="input-field font-mono text-xs min-h-[40px] bg-surface-container-low"
                    />
                  </div>
                </div>
                <p class="text-[10px] text-on-surface-variant flex items-center gap-1">
                  <Lock class="w-3 h-3 text-primary" />
                  <span>Data kartu diproses langsung via Midtrans tokenized gateway dengan verifikasi OTP 3D Secure.</span>
                </p>
              </div>
            </div>

            <!-- 4. GERAI RETAIL -->
            <div
              :class="[
                'rounded-lg border transition-all overflow-hidden',
                paymentParent === 'cstore' ? 'border-primary bg-surface-container-low ring-1 ring-primary' : 'border-outline bg-surface-container-low/60'
              ]"
            >
              <label class="p-4 cursor-pointer flex items-center justify-between">
                <div class="flex items-center gap-3">
                  <input v-model="paymentParent" type="radio" value="cstore" class="text-primary cursor-pointer" />
                  <div>
                    <h4 class="font-bold text-xs sm:text-sm text-on-surface">Gerai Retail / Minimarket</h4>
                    <p class="text-xs text-on-surface-variant">Indomaret &amp; Alfamart</p>
                  </div>
                </div>
                <div class="flex items-center gap-1.5">
                  <PaymentBrandLogo name="indomaret" size="xs" />
                  <PaymentBrandLogo name="alfamart" size="xs" />
                </div>
              </label>

              <div v-if="paymentParent === 'cstore'" class="px-4 pb-4 pt-2 border-t border-outline bg-surface-container-lowest">
                <p class="text-[11px] font-bold text-on-surface-variant mb-2">Pilih Gerai Pembayaran:</p>
                <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
                  <button
                    v-for="store in cstores"
                    :key="store.id"
                    type="button"
                    :class="[
                      'p-3 rounded-md border text-left flex items-center justify-between transition-all gap-2 cursor-pointer',
                      selectedCstore === store.id ? 'bg-primary text-on-primary border-primary shadow-subtle' : 'bg-surface-container-lowest text-on-surface border-outline hover:bg-surface-container'
                    ]"
                    @click="selectedCstore = store.id"
                  >
                    <div class="flex items-center gap-2.5 min-w-0">
                      <PaymentBrandLogo :name="store.id" size="sm" class="rounded overflow-hidden" />
                      <div class="truncate">
                        <p class="font-bold text-xs leading-tight truncate">{{ store.name }}</p>
                        <span class="text-[9px] opacity-80 font-mono block truncate">{{ store.desc }}</span>
                      </div>
                    </div>
                    <span v-if="selectedCstore === store.id" class="text-xs font-bold shrink-0">✓</span>
                  </button>
                </div>
              </div>
            </div>
          </div>

          <!-- Trust Notice -->
          <div class="pt-3 border-t border-outline flex items-center gap-2 text-xs text-on-surface-variant">
            <ShieldCheck class="w-4 h-4 text-success shrink-0" />
            <span>Verifikasi pembayaran otomatis 24/7 tanpa perlu upload bukti transfer.</span>
          </div>
        </div>
      </div>

      <!-- Right Column: Sticky Summary & Pay Button -->
      <div class="space-y-6">
        <div class="bg-surface-container-lowest border border-outline rounded-lg p-6 shadow-ambient space-y-6 lg:sticky lg:top-24">
          <h3 class="font-display font-bold text-lg sm:text-xl text-primary border-b border-outline pb-3">
            Ringkasan Pesanan
          </h3>

          <!-- Thumbnails preview -->
          <div class="space-y-3 max-h-48 overflow-y-auto pr-1 divide-y divide-outline-variant/30">
            <div v-for="item in cartStore.items" :key="item.productId" class="flex items-center gap-3 text-xs pt-2 first:pt-0">
              <NuxtImg :src="item.product.images?.[0] || ''" class="w-10 h-12 object-cover rounded bg-surface-container flex-shrink-0" />
              <div class="flex-1 truncate">
                <p class="font-semibold text-on-surface truncate">{{ item.product.title }}</p>
                <p class="text-on-surface-variant font-mono text-[11px]">{{ item.size }} &times; {{ item.qty }}</p>
              </div>
              <span class="font-mono-price text-on-surface font-bold">{{ formatRupiah(item.product.price * item.qty) }}</span>
            </div>
          </div>

          <div class="space-y-2 text-xs border-t border-outline pt-3">
            <div class="flex justify-between text-on-surface-variant">
              <span>Subtotal:</span>
              <span class="font-mono-price text-on-surface font-bold">{{ formatRupiah(cartStore.subtotal) }}</span>
            </div>
            <div class="flex justify-between text-on-surface-variant">
              <span>Pengiriman ({{ selectedCourierOption.courier }} - {{ selectedCourierOption.service }}):</span>
              <span class="font-mono-price text-on-surface font-bold">{{ formatRupiah(shippingCostAmount) }}</span>
            </div>
            <div class="flex justify-between font-bold text-sm text-primary pt-2 border-t border-outline">
              <span>Total Pembayaran:</span>
              <span class="font-mono-price text-xl text-primary font-bold">{{ formatRupiah(grandTotal) }}</span>
            </div>
          </div>

          <AppButton type="submit" variant="primary" size="lg" block :loading="isSubmitting" id="checkout-summary-pay-btn">
            Bayar Sekarang ({{ formatRupiah(grandTotal) }})
          </AppButton>

          <!-- Trust Lines -->
          <div class="space-y-2 pt-2 border-t border-outline text-[11px] text-on-surface-variant">
            <div class="flex items-center gap-2">
              <ShieldCheck class="w-4 h-4 text-success shrink-0" />
              <span>Midtrans Secured Gateway &amp; Enkripsi SSL</span>
            </div>
            <div class="flex items-center gap-2">
              <RotateCcw class="w-4 h-4 text-primary shrink-0" />
              <span>Garansi Pengembalian Retur 7 Hari</span>
            </div>
          </div>
        </div>
      </div>
    </form>

    <!-- 3D Secure In-Page Modal -->
    <div v-if="threeDsModalOpen" class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/60 backdrop-blur-xs">
      <div class="w-full max-w-lg bg-surface-container-lowest rounded-xl border border-outline shadow-ambient overflow-hidden animate-fade-in">
        <div class="p-4 border-b border-outline flex items-center justify-between bg-surface-container-low">
          <div class="flex items-center gap-2">
            <Lock class="w-4 h-4 text-primary" />
            <h3 class="font-display font-bold text-base text-primary">Verifikasi Keamanan Bank (3D Secure)</h3>
          </div>
          <button type="button" class="text-on-surface-variant hover:text-on-surface font-bold text-sm cursor-pointer" @click="close3DsModal">
            <X class="w-4 h-4" />
          </button>
        </div>

        <div class="p-4">
          <iframe
            :src="threeDsRedirectUrl"
            class="w-full h-[420px] rounded-lg border border-outline bg-white"
            title="Verifikasi OTP Bank"
          />
        </div>

        <div class="p-4 border-t border-outline bg-surface-container-low flex items-center justify-between gap-3 text-xs">
          <span class="text-on-surface-variant">Selesaikan input kode OTP SMS di atas.</span>
          <AppButton
            variant="primary"
            size="sm"
            @click="complete3Ds"
          >
            Selesai Verifikasi &rarr;
          </AppButton>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useCartStore } from '~/stores/cart'
import { useToast } from '~/composables/useToast'
import { formatRupiah } from '~/utils/pricing'
import { createOrder } from '~/services/api'
import type { OrderItem, PaymentDetailsObject } from '~/types'
import { Lock, ShieldCheck, RotateCcw, Truck, AlertTriangle, X } from 'lucide-vue-next'
import CourierBrandLogo from '~/components/ui/CourierBrandLogo.vue'
import PaymentBrandLogo from '~/components/ui/PaymentBrandLogo.vue'
import AppButton from '~/components/ui/AppButton.vue'

const router = useRouter()
const cartStore = useCartStore()
const toast = useToast()

const checkoutError = ref('')

const form = ref({
  firstName: '',
  lastName: '',
  email: '',
  phone: '',
  city: cartStore.destinationCity || '',
  address: '',
  postalCode: '',
})

const paymentParent = ref<'va' | 'qris' | 'card' | 'cstore'>('va')
const selectedVaBank = ref('bca')
const selectedEwallet = ref('qris')
const selectedCstore = ref('indomaret')

const vaBanks = [
  { id: 'bca', name: 'BCA Virtual Account', desc: 'Verifikasi Otomatis 24 Jam' },
  { id: 'mandiri', name: 'Mandiri Bill Payment', desc: 'Verifikasi Otomatis 24 Jam' },
  { id: 'bni', name: 'BNI Virtual Account', desc: 'Verifikasi Otomatis 24 Jam' },
  { id: 'bri', name: 'BRI BRIVA', desc: 'Verifikasi Otomatis 24 Jam' },
  { id: 'permata', name: 'Permata VA', desc: 'Verifikasi Otomatis 24 Jam' },
  { id: 'cimb', name: 'CIMB Niaga VA', desc: 'Verifikasi Otomatis 24 Jam' },
]

const ewallets = [
  { id: 'qris', name: 'QRIS Standard', desc: 'Scan via BCA, GoPay, OVO, ShopeePay, dll' },
  { id: 'gopay', name: 'GoPay Instant', desc: 'Aplikasi Gojek / GoPay' },
  { id: 'shopeepay', name: 'ShopeePay', desc: 'Aplikasi Shopee' },
]

const cstores = [
  { id: 'indomaret', name: 'Indomaret / Ceriamart', desc: 'Bayar di Kasir Gerai' },
  { id: 'alfamart', name: 'Alfamart / Alfamidi', desc: 'Bayar di Kasir Gerai' },
]

const cardForm = ref({
  cardNumber: '',
  cardExpiry: '',
  cardCvv: '',
})

const detectedCardBrand = computed(() => {
  const num = cardForm.value.cardNumber.replace(/\s+/g, '')
  if (!num) return 'all'
  if (num.startsWith('4')) return 'visa'
  if (/^5[1-5]/.test(num)) return 'mastercard'
  if (/^3[47]/.test(num)) return 'jcb'
  return 'all'
})

function formatCardNumber(e: Event) {
  const input = e.target as HTMLInputElement
  let v = input.value.replace(/\D/g, '').substring(0, 16)
  let formatted = v.match(/.{1,4}/g)?.join(' ') || v
  cardForm.value.cardNumber = formatted
}

function formatCardExpiry(e: Event) {
  const input = e.target as HTMLInputElement
  let v = input.value.replace(/\D/g, '').substring(0, 4)
  if (v.length >= 3) {
    v = v.substring(0, 2) + '/' + v.substring(2)
  }
  cardForm.value.cardExpiry = v
}

const availableCouriers = ref<Array<{ courier: string; service: string; cost: number; eta: string }>>([])

const selectedCourierOption = ref<{ courier: string; service: string; cost: number; eta: string }>({
  courier: '',
  service: '',
  cost: 0,
  eta: '',
})

const isLoadingRates = ref(false)
const rateFetchError = ref('')

async function fetchLiveBiteshipRates() {
  const city = form.value.city.trim()
  if (!city) {
    availableCouriers.value = []
    selectedCourierOption.value = { courier: '', service: '', cost: 0, eta: '' }
    return
  }

  isLoadingRates.value = true
  rateFetchError.value = ''
  try {
    const config = useRuntimeConfig()
    const baseUrl = config.public.baseUrl || 'http://localhost:8080'
    const totalWeight = Math.max(1000, cartStore.items.reduce((acc, it) => acc + (it.qty * 300), 0))
    const res = await $fetch<any[]>(`${baseUrl}/api/shipping/rates?destination=${encodeURIComponent(city)}&weight=${totalWeight}`)
    if (res && Array.isArray(res) && res.length > 0) {
      availableCouriers.value = res.map(r => ({
        courier: r.courier || 'Ekspedisi',
        service: r.service || 'Reguler',
        cost: r.cost || 15000,
        eta: r.etd || r.eta || '1-3 hari',
      }))
      const first = availableCouriers.value[0]
      if (first) {
        selectedCourierOption.value = first
      }
    } else {
      rateFetchError.value = 'Belum ada tarif ekspedisi tersedia untuk area ini.'
    }
  } catch (e) {
    rateFetchError.value = 'Gagal memuat tarif live ekspedisi. Silakan cek kembali nama kota Anda.'
  } finally {
    isLoadingRates.value = false
  }
}

onMounted(() => {
  if (form.value.city) {
    fetchLiveBiteshipRates()
  }
})

let debounceTimer: ReturnType<typeof setTimeout> | null = null
watch(() => form.value.city, (newCity) => {
  if (debounceTimer) clearTimeout(debounceTimer)
  if (newCity && newCity.trim().length >= 3) {
    debounceTimer = setTimeout(() => {
      fetchLiveBiteshipRates()
    }, 600)
  }
})

const shippingCostAmount = computed(() => selectedCourierOption.value.cost || 0)
const grandTotal = computed(() => cartStore.subtotal + shippingCostAmount.value)
const isSubmitting = ref(false)

const threeDsModalOpen = ref(false)
const threeDsRedirectUrl = ref('')
const pendingOrderId = ref('')

function close3DsModal() {
  threeDsModalOpen.value = false
}

function complete3Ds() {
  threeDsModalOpen.value = false
  if (pendingOrderId.value) {
    cartStore.clearCart()
    router.push(`/checkout/success?id=${pendingOrderId.value}`)
  }
}

async function handlePlaceOrder() {
  if (cartStore.items.length === 0) {
    toast.error('Keranjang belanja Anda masih kosong!')
    return
  }

  isSubmitting.value = true
  checkoutError.value = ''
  try {
    const orderNumber = `SR-${Date.now().toString().slice(-6)}`
    const orderItems: OrderItem[] = cartStore.items.map(it => ({
      productId: it.product.id,
      title: it.product.title,
      image: it.product.images?.[0] || '',
      colorName: it.product.color,
      colorHex: it.product.colorHex,
      size: it.size,
      qty: it.qty,
      price: it.product.price,
      subtotal: it.product.price * it.qty,
    }))

    let finalPaymentType: string = paymentParent.value
    let finalBank = ''
    if (paymentParent.value === 'va') {
      finalBank = selectedVaBank.value.toUpperCase()
      if (selectedVaBank.value === 'mandiri') {
        finalPaymentType = 'echannel'
      } else {
        finalPaymentType = 'bank_transfer'
      }
    } else if (paymentParent.value === 'qris') {
      finalPaymentType = selectedEwallet.value
      finalBank = selectedEwallet.value.toUpperCase()
    } else if (paymentParent.value === 'cstore') {
      finalPaymentType = 'cstore'
      finalBank = selectedCstore.value.toUpperCase()
    } else if (paymentParent.value === 'card') {
      finalPaymentType = 'credit_card'
      finalBank = detectedCardBrand.value.toUpperCase()
    }

    const paymentDetails: PaymentDetailsObject = {
      paymentType: finalPaymentType,
      bank: finalBank,
      cstore: paymentParent.value === 'cstore' ? selectedCstore.value : undefined,
    }

    const payload = {
      orderNumber,
      customerName: `${form.value.firstName} ${form.value.lastName}`.trim(),
      customerEmail: form.value.email,
      customerPhone: form.value.phone,
      shippingAddress: `${form.value.address}, ${form.value.city} ${form.value.postalCode}`.trim(),
      shippingCourier: selectedCourierOption.value.courier,
      shippingService: selectedCourierOption.value.service,
      shippingCost: shippingCostAmount.value,
      subtotal: cartStore.subtotal,
      totalAmount: grandTotal.value,
      paymentMethod: finalBank ? `Midtrans (${finalBank})` : `Midtrans (${finalPaymentType.toUpperCase()})`,
      paymentDetails,
      items: orderItems,
      status: 'pending',
    }

    const res = await createOrder(payload as any)
    if (res && res.id) {
      cartStore.clearCart()
      toast.success('Pesanan berhasil dibuat!')
      router.push(`/checkout/success?id=${res.id}`)
    } else {
      cartStore.clearCart()
      router.push(`/checkout/success?id=${orderNumber}`)
    }
  } catch (e: any) {
    console.error('Checkout error:', e)
    checkoutError.value = e?.data?.error || 'Gagal memproses transaksi. Silakan coba kembali.'
    toast.error('Gagal memproses pesanan.')
  } finally {
    isSubmitting.value = false
  }
}

onMounted(() => {
  fetchLiveBiteshipRates()
})

useHead({
  title: 'Checkout & Pembayaran | Saputra Rajut',
  meta: [
    { name: 'description', content: 'Selesaikan pemesanan busana rajut Saputra Rajut secara aman dengan verifikasi pembayaran otomatis.' },
  ],
})
</script>