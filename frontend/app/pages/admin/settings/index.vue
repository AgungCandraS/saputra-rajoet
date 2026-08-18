<template>
  <div class="space-y-8">
    <!-- Header -->
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4 border-b border-outline pb-4">
      <div>
        <h1 class="font-display font-bold text-2xl sm:text-3xl text-primary">Pengaturan Toko</h1>
        <p class="text-xs sm:text-sm text-on-surface-variant mt-1">Konfigurasi branding, logo, favicon, kontak toko, payment gateway, ekspedisi, dan staff admin.</p>
      </div>

      <AppButton variant="primary" size="md" :loading="isSaving" @click="saveSettings">
        <template #icon-left>
          <Save class="w-4 h-4 mr-1.5" />
        </template>
        Simpan Pengaturan
      </AppButton>
    </div>

    <!-- Main Layout: Sub-Navigation Left + Active Tab Form Right -->
    <div class="grid grid-cols-1 md:grid-cols-4 gap-8">
      <!-- Left Sub-Navigation Tabs -->
      <div class="space-y-1 bg-surface-container-lowest border border-outline rounded-lg p-2.5 shadow-subtle h-fit">
        <button
          v-for="tab in settingTabs"
          :key="tab.id"
          type="button"
          :class="[
            'w-full text-left px-3.5 py-2.5 rounded-md text-xs font-semibold transition-all flex items-center justify-between cursor-pointer',
            activeTab === tab.id ? 'bg-primary text-on-primary font-bold shadow-subtle' : 'text-on-surface-variant hover:bg-surface-container hover:text-on-surface'
          ]"
          @click="activeTab = tab.id"
        >
          <div class="flex items-center gap-2">
            <component :is="tab.icon" class="w-4 h-4" />
            <span>{{ tab.label }}</span>
          </div>
          <span v-if="activeTab === tab.id" class="text-xs font-bold">&rarr;</span>
        </button>
      </div>

      <!-- Right Active Tab Form Container -->
      <div class="md:col-span-3 bg-surface-container-lowest border border-outline rounded-lg p-6 shadow-subtle">
        <!-- TAB 1: BRANDING -->
        <div v-if="activeTab === 'branding'" class="space-y-6">
          <h2 class="font-display font-bold text-lg sm:text-xl text-primary border-b border-outline-variant pb-3">
            Branding, Logo &amp; Favicon Toko
          </h2>

          <div class="space-y-6">
            <!-- Logo Uploader -->
            <div>
              <label class="input-label">Logo Merek &amp; Favicon Browser</label>
              <div class="flex items-start gap-5">
                <div class="relative flex-shrink-0">
                  <div
                    class="w-24 h-24 rounded-lg border-2 border-dashed border-outline hover:border-primary flex items-center justify-center bg-surface-container-low overflow-hidden cursor-pointer transition-colors"
                    @click="triggerLogoUpload"
                    title="Klik untuk memilih file logo baru"
                  >
                    <span v-if="!branding.logoUrl" class="font-display font-bold text-2xl text-on-surface-variant">SR</span>
                    <img v-else :src="branding.logoUrl" alt="Logo preview" class="w-full h-full object-contain p-1 bg-white" />
                  </div>
                  <input ref="logoInputRef" type="file" accept="image/png,image/jpeg,image/svg+xml,image/webp,image/x-icon" class="hidden" @change="handleLogoChange" />
                </div>
                <div class="flex-1 space-y-2">
                  <div class="flex flex-wrap gap-2">
                    <button
                      type="button"
                      @click="triggerLogoUpload"
                      class="h-8 px-3.5 border border-outline rounded-md font-body text-xs font-semibold text-on-surface hover:bg-surface-container hover:border-primary transition-colors cursor-pointer"
                    >
                      Pilih File Gambar
                    </button>
                    <button
                      v-if="branding.logoUrl"
                      type="button"
                      @click="handleRemoveLogo"
                      class="h-8 px-3 border border-error/40 text-error rounded-md font-body text-xs font-semibold hover:bg-error-subtle transition-colors cursor-pointer"
                    >
                      Hapus Logo
                    </button>
                  </div>
                  <div>
                    <input
                      v-model="branding.logoUrlInput"
                      type="url"
                      placeholder="Atau tempel URL gambar logo..."
                      class="input-field text-xs bg-surface-container-low"
                      @input="handleLogoUrlInput"
                    />
                  </div>
                  <p class="font-body text-[11px] text-on-surface-variant leading-tight">
                    Format PNG, SVG, JPG, WebP. Logo otomatis disinkronkan ke <strong>Favicon Browser Tab</strong>, <strong>Header</strong>, <strong>Footer</strong>, dan <strong>Sidebar Admin</strong> setelah disimpan.
                  </p>
                </div>
              </div>
            </div>

            <div>
              <label class="input-label">Warna Aksen Utama</label>
              <div class="flex items-center gap-3">
                <input v-model="branding.accentColor" type="color" class="w-10 h-10 rounded border border-outline cursor-pointer bg-white p-0.5" />
                <input v-model="branding.accentColor" type="text" class="input-field w-36 font-mono uppercase text-xs bg-surface-container-low" />
              </div>
            </div>

            <div>
              <label class="input-label">Gambar Banner Hero Homepage</label>
              <div class="border border-outline rounded-lg p-4 text-center bg-surface-container-low">
                <img :src="branding.bannerImage || 'https://images.unsplash.com/photo-1620799140188-3b2a02fd9a77?w=600&q=80'" class="h-28 mx-auto rounded-md object-cover mb-2 border border-outline" />
                <div class="flex items-center justify-center gap-2">
                  <input v-model="branding.bannerImage" type="url" placeholder="URL Banner Hero..." class="input-field text-xs max-w-sm bg-surface-container-lowest" />
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- TAB 2: INFO TOKO -->
        <div v-else-if="activeTab === 'info-toko'" class="space-y-6">
          <h2 class="font-display font-bold text-lg sm:text-xl text-primary border-b border-outline-variant pb-3">
            Informasi Toko &amp; Kontak CS
          </h2>

          <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <div>
              <label class="input-label">Nama Toko *</label>
              <input v-model="infoToko.namaToko" type="text" class="input-field bg-surface-container-low" />
            </div>

            <div>
              <label class="input-label">Tagline Toko</label>
              <input v-model="infoToko.tagline" type="text" class="input-field bg-surface-container-low" />
            </div>

            <div>
              <label class="input-label">Nomor WhatsApp API (Format: 628...)</label>
              <input v-model="infoToko.whatsappNumber" type="text" class="input-field font-mono bg-surface-container-low" />
            </div>

            <div>
              <label class="input-label">Tampilan Nomor di Web</label>
              <input v-model="infoToko.whatsappDisplay" type="text" class="input-field font-mono bg-surface-container-low" />
            </div>

            <div class="sm:col-span-2">
              <label class="input-label">Alamat Workshop &amp; Pickup *</label>
              <textarea v-model="infoToko.alamatPickup" rows="3" class="input-field bg-surface-container-low h-auto py-2" />
            </div>

            <div class="sm:col-span-2">
              <label class="input-label">Pesan Pembuka WhatsApp (Greeting)</label>
              <textarea v-model="infoToko.whatsappGreeting" rows="2" class="input-field bg-surface-container-low h-auto py-2 text-xs" />
            </div>
          </div>
        </div>

        <!-- TAB 3: PEMBAYARAN -->
        <div v-else-if="activeTab === 'pembayaran'" class="space-y-6">
          <h2 class="font-display font-bold text-lg sm:text-xl text-primary border-b border-outline-variant pb-3">
            Payment Gateway &amp; Metode Pembayaran
          </h2>

          <div class="space-y-4">
            <!-- Gateway Connection Status -->
            <div class="p-4 rounded-lg border border-outline bg-surface-container-low flex flex-col sm:flex-row sm:items-center justify-between gap-3">
              <div class="flex items-center gap-3">
                <div class="w-10 h-10 rounded-lg bg-surface-container-lowest flex items-center justify-center border border-outline text-primary">
                  <CreditCard class="w-5 h-5" />
                </div>
                <div>
                  <div class="flex items-center gap-2">
                    <span class="font-bold text-sm text-on-surface">Payment Gateway: Midtrans</span>
                    <span
                      class="px-2.5 py-0.5 text-[10px] font-bold font-mono rounded-full border"
                      :class="gatewayStatus?.paymentGateway?.connected ? 'bg-success-subtle text-success border-success/30' : 'bg-warning-subtle text-warning border-warning/30'"
                    >
                      {{ gatewayStatus?.paymentGateway?.connected ? (gatewayStatus.paymentGateway.isProduction ? 'Terhubung (Production)' : 'Terhubung (Sandbox)') : 'Belum Dikonfigurasi' }}
                    </span>
                  </div>
                  <p class="text-xs text-on-surface-variant mt-0.5">
                    Kredensial server key dikelola via backend environment variable (<code class="font-mono text-primary font-bold">MIDTRANS_SERVER_KEY</code>).
                  </p>
                </div>
              </div>
            </div>

            <!-- Payment Channel Toggles -->
            <div class="space-y-3 pt-2">
              <h3 class="font-bold text-xs uppercase tracking-wider text-on-surface-variant">Kanal Pembayaran Aktif di Checkout</h3>
              
              <div v-for="method in paymentMethods" :key="method.id" class="p-4 bg-surface-container-low rounded-lg border border-outline flex items-center justify-between gap-4">
                <div class="flex items-center gap-3">
                  <div class="flex items-center gap-1.5 flex-wrap">
                    <template v-if="method.id === 'va'">
                      <PaymentBrandLogo name="bca" size="xs" />
                      <PaymentBrandLogo name="mandiri" size="xs" />
                      <PaymentBrandLogo name="bni" size="xs" />
                      <PaymentBrandLogo name="bri" size="xs" />
                    </template>
                    <template v-else-if="method.id === 'qris'">
                      <PaymentBrandLogo name="qris" size="xs" />
                      <PaymentBrandLogo name="gopay" size="xs" />
                      <PaymentBrandLogo name="shopeepay" size="xs" />
                    </template>
                    <template v-else-if="method.id === 'card'">
                      <PaymentBrandLogo name="visa" size="xs" />
                      <PaymentBrandLogo name="mastercard" size="xs" />
                    </template>
                    <div v-else class="w-8 h-6 rounded bg-surface-container flex items-center justify-center text-xs font-bold text-primary">
                      <MessageSquare class="w-3.5 h-3.5 text-primary" />
                    </div>
                  </div>
                  <div>
                    <p class="font-bold text-sm text-on-surface">{{ method.name }}</p>
                    <p class="text-xs text-on-surface-variant font-mono">{{ method.desc }}</p>
                  </div>
                </div>
                <label class="relative inline-flex items-center cursor-pointer shrink-0">
                  <input type="checkbox" v-model="method.enabled" class="sr-only peer" />
                  <div class="w-9 h-5 bg-surface-container-highest peer-focus:outline-none rounded-full peer peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-outline after:border after:rounded-full after:h-4 after:w-4 after:transition-all peer-checked:bg-primary"></div>
                </label>
              </div>
            </div>
          </div>
        </div>

        <!-- TAB 4: PENGIRIMAN -->
        <div v-else-if="activeTab === 'pengiriman'" class="space-y-6">
          <h2 class="font-display font-bold text-lg sm:text-xl text-primary border-b border-outline-variant pb-3">
            Kurir &amp; Integrasi Ekspedisi
          </h2>

          <div class="space-y-4">
            <div class="p-4 rounded-lg border border-outline bg-surface-container-low flex flex-col sm:flex-row sm:items-center justify-between gap-3">
              <div class="flex items-center gap-3">
                <div class="w-10 h-10 rounded-lg bg-surface-container-lowest flex items-center justify-center border border-outline text-secondary">
                  <Truck class="w-5 h-5" />
                </div>
                <div>
                  <div class="flex items-center gap-2">
                    <span class="font-bold text-sm text-on-surface">Ekspedisi &amp; Logistik</span>
                    <span class="px-2.5 py-0.5 text-[10px] font-bold font-mono rounded-full bg-success-subtle text-success border border-success/30">
                      {{ gatewayStatus?.shippingGateway?.statusDisplay || 'Terhubung (Tarif Otomatis)' }}
                    </span>
                  </div>
                  <p class="text-xs text-on-surface-variant mt-0.5">
                    Kredensial logistik dikonfigurasi melalui backend environment variable.
                  </p>
                </div>
              </div>
            </div>

            <!-- Courier Options -->
            <div class="space-y-3 pt-2">
              <h3 class="font-bold text-xs uppercase tracking-wider text-on-surface-variant">Pilihan Ekspedisi di Checkout</h3>
              <label v-for="courier in couriers" :key="courier.name" class="p-3.5 bg-surface-container-low rounded-lg border border-outline flex items-center justify-between cursor-pointer hover:border-primary transition-colors">
                <span class="font-bold text-xs text-on-surface">{{ courier.name }}</span>
                <input type="checkbox" v-model="courier.enabled" class="rounded text-primary cursor-pointer" />
              </label>
            </div>
          </div>
        </div>

        <!-- TAB 5: PENGGUNA & PERAN -->
        <div v-else-if="activeTab === 'pengguna'" class="space-y-6">
          <div class="flex items-center justify-between border-b border-outline-variant pb-3">
            <h2 class="font-display font-bold text-lg sm:text-xl text-primary">
              Pengguna &amp; Hak Akses Staff
            </h2>
            <AppButton variant="primary" size="sm" @click="addStaff">
              + Tambah Staff Admin
            </AppButton>
          </div>

          <table class="w-full text-left text-xs border border-outline rounded-lg overflow-hidden">
            <thead>
              <tr class="bg-surface-container-low text-on-surface font-bold uppercase border-b border-outline">
                <th class="p-3">Nama Staff</th>
                <th class="p-3">Email</th>
                <th class="p-3">Peran (Role)</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-outline-variant/40">
              <tr v-for="staff in staffMembers" :key="staff.email">
                <td class="p-3 font-bold text-on-surface">{{ staff.name }}</td>
                <td class="p-3 font-mono text-on-surface-variant">{{ staff.email }}</td>
                <td class="p-3 font-bold text-primary">{{ staff.role }}</td>
              </tr>
            </tbody>
          </table>
        </div>

        <!-- TAB 6: NOTIFIKASI & KEBIJAKAN -->
        <div v-else class="space-y-6">
          <h2 class="font-display font-bold text-lg sm:text-xl text-primary border-b border-outline-variant pb-3">
            Template Notifikasi &amp; Kebijakan Toko
          </h2>

          <div class="space-y-4">
            <div>
              <label class="input-label">Template Pesan WhatsApp Konfirmasi Order</label>
              <textarea v-model="notificationTemplate" rows="3" class="input-field bg-surface-container-low h-auto py-2 text-xs font-mono" />
            </div>

            <div>
              <label class="input-label">Syarat &amp; Ketentuan &amp; Kebijakan Retur</label>
              <textarea v-model="returnPolicy" rows="4" class="input-field bg-surface-container-low h-auto py-2 text-xs" />
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useSettingsStore } from '~/stores/settings'
import { useToast } from '~/composables/useToast'
import { fetchGatewayStatus } from '~/services/api'
import type { GatewayStatusResponse } from '~/types'
import { Save, Palette, Store, CreditCard, Truck, Users, Bell, MessageSquare } from 'lucide-vue-next'
import PaymentBrandLogo from '~/components/ui/PaymentBrandLogo.vue'

definePageMeta({ layout: 'admin' })

const toast = useToast()
const settingsStore = useSettingsStore()
const activeTab = ref('branding')
const isSaving = ref(false)
const logoInputRef = ref<HTMLInputElement | null>(null)

const gatewayStatus = ref<GatewayStatusResponse | null>(null)

const settingTabs = [
  { id: 'branding', label: 'Branding & Visual', icon: Palette },
  { id: 'info-toko', label: 'Info Toko & CS', icon: Store },
  { id: 'pembayaran', label: 'Pembayaran & Gateway', icon: CreditCard },
  { id: 'pengiriman', label: 'Pengiriman & Ekspedisi', icon: Truck },
  { id: 'pengguna', label: 'Pengguna & Peran', icon: Users },
  { id: 'notifikasi', label: 'Notifikasi & Kebijakan', icon: Bell },
]

const branding = ref({
  accentColor: '#163428',
  logoUrl: '',
  logoUrlInput: '',
  bannerImage: '',
})

const infoToko = ref({
  namaToko: 'Saputra Rajut',
  tagline: 'Kriya Tekstil & Rajutan Artisanal Premium Indonesia',
  whatsappNumber: '6281234567890',
  whatsappDisplay: '+62 812-3456-7890',
  whatsappGreeting: 'Halo Saputra Rajut, saya tertarik memesan produk knitwear artisanal...',
  alamatPickup: 'Jl. Terusan Pasirkoja No. 120, Kota Bandung, Jawa Barat 40241',
  jamOperasional: 'Senin – Sabtu (08.00 – 17.00 WIB)',
})

const paymentMethods = ref([
  { id: 'va', name: 'Virtual Account (BCA/Mandiri/BRI/BNI/Permata)', desc: 'Midtrans Core API Auto Verification', enabled: true },
  { id: 'qris', name: 'QRIS & E-Wallet Instant (GoPay/ShopeePay)', desc: 'Scan QRIS & Mobile App Deeplink', enabled: true },
  { id: 'card', name: 'Kartu Kredit / Debit Online (Visa/Mastercard)', desc: 'Client-side Tokenization & 3D Secure OTP', enabled: true },
  { id: 'manual', name: 'Transfer Manual WA', desc: 'Verifikasi bukti transfer manual via admin CS', enabled: true },
])

const couriers = ref([
  { name: 'J&T Express Reguler', enabled: true },
  { name: 'Sicepat Halu / REG', enabled: true },
  { name: 'JNE Reguler / YES', enabled: true },
  { name: 'Pos Indonesia', enabled: false },
])

const staffMembers = ref([
  { name: 'Saputra Administrator', email: 'admin@saputrarajut.id', role: 'Super Admin' },
  { name: 'Master Admin', email: 'superadmin@saputrarajut.id', role: 'Super Admin' },
  { name: 'CS Wholesales', email: 'cs@saputrarajut.id', role: 'CS & Orders' },
])

const notificationTemplate = ref('Halo {{nama}}, pesanan Anda {{order_id}} sebesar {{total}} telah kami terima...')
const returnPolicy = ref('Pengembalian diterima dalam 7 hari sejak barang diterima jika terdapat cacat produksi...')

onMounted(async () => {
  await settingsStore.loadSettings()
  branding.value.accentColor = settingsStore.accentColor || '#163428'
  branding.value.logoUrl = settingsStore.logoUrl || ''
  if (settingsStore.logoUrl && settingsStore.logoUrl.startsWith('http')) {
    branding.value.logoUrlInput = settingsStore.logoUrl
  }
  if (settingsStore.bannerImages && settingsStore.bannerImages.length > 0) {
    branding.value.bannerImage = settingsStore.bannerImages[0] || ''
  }

  infoToko.value.namaToko = settingsStore.name
  infoToko.value.tagline = settingsStore.tagline
  infoToko.value.whatsappNumber = settingsStore.whatsappNumber
  infoToko.value.whatsappDisplay = settingsStore.whatsappDisplay
  infoToko.value.whatsappGreeting = settingsStore.whatsappGreeting
  infoToko.value.alamatPickup = settingsStore.address

  try {
    gatewayStatus.value = await fetchGatewayStatus()
  } catch (e) {}
})

function triggerLogoUpload() {
  logoInputRef.value?.click()
}

function handleLogoChange(e: Event) {
  const target = e.target as HTMLInputElement
  const file = target.files?.[0]
  if (file) {
    const reader = new FileReader()
    reader.onload = (ev) => {
      branding.value.logoUrl = ev.target?.result as string
      branding.value.logoUrlInput = ''
      toast.success('Logo baru dipilih. Klik "Simpan Pengaturan" untuk menerapkan ke seluruh web & favicon.', 'Upload Logo')
    }
    reader.readAsDataURL(file)
  }
}

function handleLogoUrlInput() {
  if (branding.value.logoUrlInput.trim()) {
    branding.value.logoUrl = branding.value.logoUrlInput.trim()
  }
}

function handleRemoveLogo() {
  branding.value.logoUrl = ''
  branding.value.logoUrlInput = ''
  if (logoInputRef.value) {
    logoInputRef.value.value = ''
  }
  toast.info('Logo dihapus. Klik "Simpan Pengaturan" untuk menerapkan logo standar.', 'Hapus Logo')
}

function addStaff() {
  const name = prompt('Masukkan nama staff admin baru:')
  if (name) {
    staffMembers.value.push({
      name,
      email: `${name.toLowerCase().replace(/\s+/g, '')}@saputrarajut.id`,
      role: 'Staff Operational',
    })
    toast.success(`Staff '${name}' berhasil ditambahkan.`, 'Staff Baru')
  }
}

async function saveSettings() {
  isSaving.value = true
  try {
    settingsStore.setProfile(infoToko.value.namaToko, infoToko.value.tagline, infoToko.value.alamatPickup)
    settingsStore.setWhatsapp(infoToko.value.whatsappNumber, infoToko.value.whatsappDisplay, infoToko.value.whatsappGreeting)
    settingsStore.setLogo(branding.value.logoUrl)
    settingsStore.setAccentColor(branding.value.accentColor)
    if (branding.value.bannerImage) {
      settingsStore.bannerImages = [branding.value.bannerImage]
    }
    await settingsStore.saveToBackend()
    toast.success('Pengaturan toko, logo, dan favicon berhasil diperbarui di database PostgreSQL!', 'Pengaturan Disimpan')
  } catch (e) {
    toast.error('Gagal menyimpan pengaturan toko.', 'Error')
  } finally {
    isSaving.value = false
  }
}

useHead({ title: 'Admin Pengaturan — Saputra Rajut' })
</script>
