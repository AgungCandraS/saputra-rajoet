<template>
  <div class="space-y-6">
    <!-- Header -->
    <div>
      <h1 class="font-display font-bold text-2xl sm:text-3xl text-primary">Pengaturan Integrasi</h1>
      <p class="font-body text-xs sm:text-sm text-on-surface-variant mt-1">Status koneksi payment gateway, logistik pengiriman, dan API pihak ketiga.</p>
    </div>

    <!-- Settings sub-nav -->
    <div class="flex gap-4 border-b border-outline pb-px">
      <NuxtLink
        to="/admin/settings/brand"
        class="pb-3 px-1 font-body text-xs sm:text-sm text-on-surface-variant hover:text-primary transition-colors border-b-2 border-transparent -mb-px"
      >
        Merek &amp; WhatsApp
      </NuxtLink>
      <NuxtLink
        to="/admin/settings/integrations"
        class="pb-3 px-1 font-body text-xs sm:text-sm font-bold text-primary border-b-2 border-primary -mb-px"
      >
        Integrasi
      </NuxtLink>
      <NuxtLink
        to="/admin/settings"
        class="pb-3 px-1 font-body text-xs sm:text-sm text-on-surface-variant hover:text-primary transition-colors border-b-2 border-transparent -mb-px"
      >
        Semua Pengaturan &rarr;
      </NuxtLink>
    </div>

    <!-- Integrations list -->
    <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
      <!-- Midtrans Gateway -->
      <div class="bg-surface-container-lowest border border-outline rounded-lg p-6 shadow-subtle space-y-4">
        <div class="flex items-center justify-between">
          <div class="flex items-center gap-3">
            <div class="w-10 h-10 rounded-lg bg-surface-container-low flex items-center justify-center border border-outline text-primary font-bold text-sm">
              <CreditCard class="w-5 h-5" />
            </div>
            <div>
              <p class="font-body font-bold text-sm text-on-surface">Midtrans Payment Gateway</p>
              <span class="font-body text-[11px] text-on-surface-variant">Core API (QRIS, VA, CC, E-Wallet)</span>
            </div>
          </div>
          <span class="px-2.5 py-0.5 rounded-full text-[10px] font-mono font-bold bg-success-subtle text-success border border-success/20">
            {{ gatewayStatus?.paymentGateway?.statusDisplay || 'Terhubung (Sandbox)' }}
          </span>
        </div>
        <p class="font-body text-xs text-on-surface-variant leading-relaxed">
          Kredensial server key dikelola via backend environment variable (<code class="font-mono text-primary font-bold">MIDTRANS_SERVER_KEY</code>). Webhook notifikasi pembayaran terhubung ke <code class="font-mono text-primary">/api/webhooks/midtrans</code>.
        </p>
      </div>

      <!-- Biteship Gateway -->
      <div class="bg-surface-container-lowest border border-outline rounded-lg p-6 shadow-subtle space-y-4">
        <div class="flex items-center justify-between">
          <div class="flex items-center gap-3">
            <div class="w-10 h-10 rounded-lg bg-surface-container-low flex items-center justify-center border border-outline text-secondary font-bold text-sm">
              <Truck class="w-5 h-5" />
            </div>
            <div>
              <p class="font-body font-bold text-sm text-on-surface">Biteship Logistics API</p>
              <span class="font-body text-[11px] text-on-surface-variant">Kalkulasi Ongkir &amp; Live Tracking Resi</span>
            </div>
          </div>
          <span class="px-2.5 py-0.5 rounded-full text-[10px] font-mono font-bold bg-success-subtle text-success border border-success/20">
            {{ gatewayStatus?.shippingGateway?.statusDisplay || 'Terhubung (Tarif Internal)' }}
          </span>
        </div>
        <p class="font-body text-xs text-on-surface-variant leading-relaxed">
          Kredensial logistik dikonfigurasi melalui backend environment variable (<code class="font-mono text-primary font-bold">BITESHIP_API_KEY</code>). Webhook checkpoint kurir aktif pada <code class="font-mono text-primary">/api/webhooks/biteship</code>.
        </p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { fetchGatewayStatus } from '~/services/api'
import type { GatewayStatusResponse } from '~/types'
import { CreditCard, Truck } from 'lucide-vue-next'

definePageMeta({ layout: 'admin' })

const gatewayStatus = ref<GatewayStatusResponse | null>(null)

onMounted(async () => {
  try {
    gatewayStatus.value = await fetchGatewayStatus()
  } catch (e) {}
})

useHead({ title: 'Integrasi — Admin Saputra Rajut' })
</script>
