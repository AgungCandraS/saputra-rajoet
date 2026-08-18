<template>
  <div class="space-y-6">
    <!-- Header -->
    <div>
      <h1 class="font-display font-bold text-2xl sm:text-3xl text-primary">Integrasi Sistem &amp; Gateway</h1>
      <p class="font-body text-xs sm:text-sm text-on-surface-variant mt-1">Kelola status koneksi gateway pembayaran Midtrans dan ekspedisi logistik.</p>
    </div>

    <!-- Settings sub-nav -->
    <div class="flex gap-4 border-b border-outline pb-px">
      <NuxtLink
        to="/rahasia-admin/settings/brand"
        class="pb-3 px-1 font-body text-xs sm:text-sm text-on-surface-variant hover:text-primary transition-colors border-b-2 border-transparent -mb-px"
      >
        Merek &amp; WhatsApp
      </NuxtLink>
      <NuxtLink
        to="/rahasia-admin/settings/integrations"
        class="pb-3 px-1 font-body text-xs sm:text-sm font-bold text-primary border-b-2 border-primary -mb-px"
      >
        Integrasi
      </NuxtLink>
      <NuxtLink
        to="/rahasia-admin/settings"
        class="pb-3 px-1 font-body text-xs sm:text-sm text-on-surface-variant hover:text-primary transition-colors border-b-2 border-transparent -mb-px"
      >
        Semua Pengaturan &rarr;
      </NuxtLink>
    </div>

    <!-- Payment Gateway Card -->
    <div class="bg-surface-container-lowest border border-outline rounded-lg p-6 shadow-subtle space-y-4">
      <div class="flex items-center justify-between border-b border-outline-variant pb-3">
        <div class="flex items-center gap-2">
          <CreditCard class="w-4 h-4 text-primary" />
          <h2 class="font-display font-bold text-base text-primary">Payment Gateway (Midtrans Core API)</h2>
        </div>
        <span
          class="px-2.5 py-0.5 text-[10px] font-bold font-mono rounded-full border"
          :class="gatewayStatus?.paymentGateway?.connected ? 'bg-success-subtle text-success border-success/30' : 'bg-warning-subtle text-warning border-warning/30'"
        >
          {{ gatewayStatus?.paymentGateway?.connected ? (gatewayStatus.paymentGateway.isProduction ? 'Terhubung (Production)' : 'Terhubung (Sandbox)') : 'Belum Dikonfigurasi' }}
        </span>
      </div>

      <p class="text-xs text-on-surface-variant leading-relaxed">
        Integrasi Midtrans Core API aktif menangani Virtual Account otomatis (BCA, Mandiri, BNI, BRI, Permata), QRIS dynamic &amp; e-wallet (GoPay, ShopeePay), serta Kartu Kredit dengan 3D Secure. Kredensial server key dikelola via backend environment variable (<code class="font-mono text-primary font-bold">MIDTRANS_SERVER_KEY</code>).
      </p>

      <div class="flex items-center gap-2 flex-wrap pt-2">
        <PaymentBrandLogo name="bca" size="xs" />
        <PaymentBrandLogo name="mandiri" size="xs" />
        <PaymentBrandLogo name="bni" size="xs" />
        <PaymentBrandLogo name="bri" size="xs" />
        <PaymentBrandLogo name="permata" size="xs" />
        <PaymentBrandLogo name="qris" size="xs" />
        <PaymentBrandLogo name="gopay" size="xs" />
        <PaymentBrandLogo name="shopeepay" size="xs" />
        <PaymentBrandLogo name="visa" size="xs" />
        <PaymentBrandLogo name="mastercard" size="xs" />
      </div>
    </div>

    <!-- Shipping Gateway Card -->
    <div class="bg-surface-container-lowest border border-outline rounded-lg p-6 shadow-subtle space-y-4">
      <div class="flex items-center justify-between border-b border-outline-variant pb-3">
        <div class="flex items-center gap-2">
          <Truck class="w-4 h-4 text-secondary" />
          <h2 class="font-display font-bold text-base text-primary">Ekspedisi Logistik</h2>
        </div>
        <span class="px-2.5 py-0.5 text-[10px] font-bold font-mono rounded-full bg-success-subtle text-success border border-success/30">
          {{ gatewayStatus?.shippingGateway?.statusDisplay || 'Terhubung (Tarif Otomatis)' }}
        </span>
      </div>

      <p class="text-xs text-on-surface-variant leading-relaxed">
        Modul pengiriman real-time mendukung perhitungan ongkos kirim otomatis berdasarkan berat produk rajut, kota tujuan, dan kurir (J&amp;T, SiCepat, JNE, Pos Indonesia, GoSend, GrabExpress).
      </p>

      <div class="flex items-center gap-2 flex-wrap pt-2">
        <CourierBrandLogo name="j&t" size="xs" />
        <CourierBrandLogo name="sicepat" size="xs" />
        <CourierBrandLogo name="jne" size="xs" />
        <CourierBrandLogo name="pos" size="xs" />
        <CourierBrandLogo name="gosend" size="xs" />
        <CourierBrandLogo name="grab" size="xs" />
        <CourierBrandLogo name="anteraja" size="xs" />
        <CourierBrandLogo name="ninja" size="xs" />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { fetchGatewayStatus } from '~/services/api'
import type { GatewayStatusResponse } from '~/types'
import { CreditCard, Truck } from 'lucide-vue-next'
import PaymentBrandLogo from '~/components/ui/PaymentBrandLogo.vue'
import CourierBrandLogo from '~/components/ui/CourierBrandLogo.vue'

definePageMeta({ layout: 'admin' })

const gatewayStatus = ref<GatewayStatusResponse | null>(null)

onMounted(async () => {
  try {
    gatewayStatus.value = await fetchGatewayStatus()
  } catch (e) {}
})

useHead({ title: 'Pengaturan Integrasi — Admin Saputra Rajut' })
</script>
