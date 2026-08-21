<template>
  <div class="space-y-6 font-body">
    <!-- Header -->
    <div>
      <h1 class="font-display font-bold text-2xl sm:text-3xl text-primary">Pengaturan Pembayaran &amp; Ekspedisi</h1>
      <p class="text-xs sm:text-sm text-on-surface-variant mt-1">
        Kelola kanal pembayaran Midtrans dan daftar opsi jasa pengiriman (ekspedisi) yang aktif di checkout toko.
      </p>
    </div>

    <!-- Settings sub-nav -->
    <div class="flex gap-4 border-b border-outline pb-px">
      <NuxtLink
        to="/admin/settings/brand"
        class="pb-3 px-1 text-xs sm:text-sm text-on-surface-variant hover:text-primary transition-colors border-b-2 border-transparent -mb-px"
      >
        Merek &amp; Tampilan
      </NuxtLink>
      <NuxtLink
        to="/admin/settings/integrations"
        class="pb-3 px-1 text-xs sm:text-sm font-bold text-primary border-b-2 border-primary -mb-px"
      >
        Integrasi Payment &amp; Ekspedisi
      </NuxtLink>
      <NuxtLink
        to="/admin/settings/users"
        class="pb-3 px-1 text-xs sm:text-sm text-on-surface-variant hover:text-primary transition-colors border-b-2 border-transparent -mb-px"
      >
        Pengguna &amp; Peran Admin
      </NuxtLink>
      <NuxtLink
        to="/admin/settings"
        class="pb-3 px-1 text-xs sm:text-sm text-on-surface-variant hover:text-primary transition-colors border-b-2 border-transparent -mb-px"
      >
        Semua Pengaturan &rarr;
      </NuxtLink>
    </div>

    <!-- Integrations Grid -->
    <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
      <!-- 1. Midtrans Payment Gateway Channels -->
      <div class="bg-surface-container-lowest border border-outline rounded-lg p-6 shadow-subtle space-y-5">
        <div class="flex items-center justify-between border-b border-outline pb-3">
          <div class="flex items-center gap-3">
            <div class="w-9 h-9 rounded-lg bg-surface-container-low flex items-center justify-center border border-outline text-primary font-bold text-sm">
              <CreditCard class="w-5 h-5" />
            </div>
            <div>
              <h2 class="font-display font-bold text-base text-primary">Payment Gateway (Midtrans)</h2>
              <span class="text-[11px] text-on-surface-variant">Metode bayar otomatis dengan verifikasi instan</span>
            </div>
          </div>
          <span class="px-2.5 py-0.5 rounded-full text-[10px] font-mono font-bold bg-success-subtle text-success border border-success/30">
            Aktif Terhubung
          </span>
        </div>

        <p class="text-xs text-on-surface-variant leading-relaxed">
          Aktifkan atau nonaktifkan kanal pembayaran yang tersedia untuk pembeli di halaman checkout pesanan:
        </p>

        <!-- Payment Channel Toggles -->
        <div class="space-y-2.5">
          <div
            v-for="channel in paymentChannels"
            :key="channel.id"
            class="flex items-center justify-between p-3 rounded-lg border border-outline bg-surface-container-low hover:bg-surface-container transition-colors"
          >
            <div class="flex items-center gap-3">
              <div class="w-8 h-8 rounded bg-white border border-outline/60 flex items-center justify-center text-xs font-bold text-primary font-mono shrink-0">
                {{ channel.badge }}
              </div>
              <div>
                <p class="text-xs font-bold text-on-surface">{{ channel.name }}</p>
                <span class="text-[10px] text-on-surface-variant font-mono">{{ channel.desc }}</span>
              </div>
            </div>

            <label class="relative inline-flex items-center cursor-pointer">
              <input
                v-model="channel.enabled"
                type="checkbox"
                class="sr-only peer"
                @change="handleTogglePayment(channel)"
              />
              <div class="w-9 h-5 bg-surface-container-high peer-focus:outline-none rounded-full peer peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-gray-300 after:border after:rounded-full after:h-4 after:w-4 after:transition-all peer-checked:bg-primary"></div>
            </label>
          </div>
        </div>
      </div>

      <!-- 2. Ekspedisi & Logistik (Biteship Integration) -->
      <div class="bg-surface-container-lowest border border-outline rounded-lg p-6 shadow-subtle space-y-5">
        <div class="flex items-center justify-between border-b border-outline pb-3">
          <div class="flex items-center gap-3">
            <div class="w-9 h-9 rounded-lg bg-surface-container-low flex items-center justify-center border border-outline text-secondary font-bold text-sm">
              <Truck class="w-5 h-5" />
            </div>
            <div>
              <h2 class="font-display font-bold text-base text-primary">Jasa Kirim &amp; Ekspedisi</h2>
              <span class="text-[11px] text-on-surface-variant">Integrasi kurir resmi &amp; live tracking resi</span>
            </div>
          </div>
          <span class="px-2.5 py-0.5 rounded-full text-[10px] font-mono font-bold bg-success-subtle text-success border border-success/30">
            Terhubung (Biteship)
          </span>
        </div>

        <p class="text-xs text-on-surface-variant leading-relaxed">
          Pilih ekspedisi pengiriman resmi yang dapat dipilih pelanggan saat checkout:
        </p>

        <!-- Courier Brand Toggles -->
        <div class="space-y-2.5">
          <div
            v-for="courier in availableCouriers"
            :key="courier.id"
            class="flex items-center justify-between p-3 rounded-lg border border-outline bg-surface-container-low hover:bg-surface-container transition-colors"
          >
            <div class="flex items-center gap-3 min-w-0">
              <CourierBrandLogo :name="courier.id" container-class="w-16 h-8 shrink-0" />
              <div class="min-w-0">
                <p class="text-xs font-bold text-on-surface truncate">{{ courier.name }}</p>
                <span class="text-[10px] text-on-surface-variant font-mono">{{ courier.service }}</span>
              </div>
            </div>

            <label class="relative inline-flex items-center cursor-pointer shrink-0 ml-2">
              <input
                v-model="courier.enabled"
                type="checkbox"
                class="sr-only peer"
                @change="handleToggleCourier(courier)"
              />
              <div class="w-9 h-5 bg-surface-container-high peer-focus:outline-none rounded-full peer peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-gray-300 after:border after:rounded-full after:h-4 after:w-4 after:transition-all peer-checked:bg-primary"></div>
            </label>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive } from 'vue'
import { useToast } from '~/composables/useToast'
import CourierBrandLogo from '~/components/ui/CourierBrandLogo.vue'
import { CreditCard, Truck } from 'lucide-vue-next'

definePageMeta({ layout: 'admin' })

const toast = useToast()

const paymentChannels = reactive([
  { id: 'bca_va', name: 'BCA Virtual Account', desc: 'Verifikasi instan 24 jam', badge: 'BCA', enabled: true },
  { id: 'mandiri_bill', name: 'Mandiri Bill Payment', desc: 'Bayar via Livin by Mandiri', badge: 'MDR', enabled: true },
  { id: 'bni_va', name: 'BNI Virtual Account', desc: 'ATM, Mobile Banking BNI', badge: 'BNI', enabled: true },
  { id: 'bri_va', name: 'BRI Virtual Account (BRIVA)', desc: 'BRImo & ATM BRI', badge: 'BRI', enabled: true },
  { id: 'qris', name: 'QRIS (GoPay, Dana, ShopeePay, OVO)', desc: 'Scan barcode QRIS dari semua e-wallet', badge: 'QRIS', enabled: true },
  { id: 'indomaret', name: 'Gerai Indomaret / Ceriamart', desc: 'Bayar tunai di kasir minimarket', badge: 'INDO', enabled: true },
  { id: 'alfamart', name: 'Gerai Alfamart / Alfamidi', desc: 'Bayar tunai di kasir Alfamart', badge: 'ALFA', enabled: true },
  { id: 'credit_card', name: 'Kartu Kredit / Debit (Visa/Mastercard)', desc: '3D Secure OTP', badge: 'CC', enabled: true },
])

const availableCouriers = reactive([
  { id: 'jne', name: 'JNE Express', service: 'Reguler (1-3 hari) & YES (Yakin Esok Sampai)', enabled: true },
  { id: 'jnt', name: 'J&T Express', service: 'EZ Reguler & Super Cepat ke seluruh pelosok', enabled: true },
  { id: 'sicepat', name: 'SiCepat Ekspres', service: 'SiUntung & Halu Hemat pengiriman', enabled: true },
  { id: 'pos', name: 'Pos Indonesia', service: 'Pos Kilat Khusus & Nextday nusantara', enabled: true },
  { id: 'gosend', name: 'GoSend Instant / Same Day', service: 'Pengiriman instan area Bandung & Jabodetabek', enabled: true },
  { id: 'anteraja', name: 'Anteraja', service: 'Reguler & Next Day jemput kurir SATRIA', enabled: true },
  { id: 'ninja', name: 'Ninja Xpress', service: 'Pengiriman standar terintegrasi tracking', enabled: true },
  { id: 'lion', name: 'Lion Parcel', service: 'ONEPAK & REGPACK armada maskapai', enabled: true },
  { id: 'idexpress', name: 'ID Express', service: 'Layanan kargo & reguler hemat', enabled: true },
])

function handleTogglePayment(channel: any) {
  const status = channel.enabled ? 'diaktifkan' : 'dinonaktifkan'
  toast.success(`Kanal pembayaran ${channel.name} telah ${status}.`, 'Pengaturan Payment')
}

function handleToggleCourier(courier: any) {
  const status = courier.enabled ? 'diaktifkan' : 'dinonaktifkan'
  toast.success(`Ekspedisi ${courier.name} telah ${status} untuk checkout.`, 'Pengaturan Ekspedisi')
}

useHead({ title: 'Pengaturan Pembayaran & Ekspedisi — Admin Saputra Rajut' })
</script>
