<template>
  <div class="space-y-6 font-body">
    <!-- Header -->
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4 border-b border-outline pb-4">
      <div>
        <h1 class="font-display font-bold text-2xl sm:text-3xl text-primary">Pengaturan Toko Terpadu</h1>
        <p class="text-xs sm:text-sm text-on-surface-variant mt-1">
          Konfigurasi lengkap profil merek, kanal pembayaran Midtrans, kurir logistik, pengguna admin, dan template notifikasi.
        </p>
      </div>

      <AppButton variant="primary" size="md" :loading="isSaving" @click="saveAllSettings">
        <template #icon-left>
          <Save class="w-4 h-4 mr-1.5" />
        </template>
        Simpan Semua Pengaturan
      </AppButton>
    </div>

    <!-- Main Settings Container -->
    <div class="grid grid-cols-1 lg:grid-cols-12 gap-6 items-start">
      <!-- Left Tabs (3 Cols) -->
      <div class="lg:col-span-3 space-y-1 bg-surface-container-lowest border border-outline rounded-lg p-2 shadow-subtle">
        <button
          v-for="tab in settingTabs"
          :key="tab.id"
          type="button"
          :class="[
            'w-full flex items-center gap-2.5 px-3 py-2.5 rounded-md text-xs font-semibold text-left transition-colors cursor-pointer',
            activeTab === tab.id
              ? 'bg-primary text-on-primary font-bold shadow-subtle'
              : 'text-on-surface-variant hover:bg-surface-container hover:text-on-surface'
          ]"
          @click="activeTab = tab.id"
        >
          <component :is="tab.icon" class="w-4 h-4 flex-shrink-0" />
          <span>{{ tab.label }}</span>
        </button>
      </div>

      <!-- Right Tab Content (9 Cols) -->
      <div class="lg:col-span-9 bg-surface-container-lowest border border-outline rounded-lg p-6 shadow-subtle">
        <!-- TAB 1: BRANDING & VISUAL -->
        <div v-if="activeTab === 'branding'" class="space-y-6">
          <div class="flex items-center justify-between border-b border-outline-variant pb-3">
            <h2 class="font-display font-bold text-lg sm:text-xl text-primary">Branding &amp; Identitas Toko</h2>
          </div>

          <div class="space-y-5">
            <!-- Direct Click Logo -->
            <div>
              <label class="block text-xs font-bold text-on-surface mb-2">Logo Merek &amp; Favicon Browser (Klik untuk Ganti)</label>
              <div class="flex items-start gap-4 p-4 rounded-xl border border-outline bg-surface-container-low">
                <div
                  class="w-20 h-20 rounded-lg border-2 border-dashed border-primary/50 hover:border-secondary flex items-center justify-center bg-white overflow-hidden cursor-pointer transition-all shadow-subtle relative group shrink-0"
                  @click="triggerLogoUpload"
                  title="Klik untuk memilih file logo baru"
                >
                  <img v-if="branding.logoUrl" :src="branding.logoUrl" alt="Logo preview" class="w-full h-full object-contain p-1" />
                  <span v-else class="font-display font-bold text-2xl text-primary">SR</span>
                  <div class="absolute inset-0 bg-black/50 text-white flex flex-col items-center justify-center opacity-0 group-hover:opacity-100 transition-opacity text-[10px] font-bold">
                    <UploadCloud class="w-4 h-4 mb-0.5 text-secondary" />
                    <span>Ganti</span>
                  </div>
                </div>
                <input ref="logoInputRef" type="file" accept="image/*" class="hidden" @change="handleLogoChange" />

                <div class="flex-1 space-y-2 text-xs">
                  <div class="flex items-center gap-2">
                    <button
                      type="button"
                      :disabled="isUploadingLogo"
                      class="h-7 px-3 bg-primary text-on-primary rounded font-semibold hover:bg-primary/90 transition-colors flex items-center gap-1.5 cursor-pointer disabled:opacity-50"
                      @click="triggerLogoUpload"
                    >
                      <RefreshCw v-if="isUploadingLogo" class="w-3 h-3 animate-spin" />
                      <UploadCloud v-else class="w-3 h-3" />
                      <span>{{ isUploadingLogo ? 'Mengunggah...' : 'Pilih Foto Logo' }}</span>
                    </button>
                    <button
                      v-if="branding.logoUrl"
                      type="button"
                      class="h-7 px-2.5 border border-error/40 text-error rounded font-semibold hover:bg-error-subtle transition-colors cursor-pointer"
                      @click="branding.logoUrl = ''"
                    >
                      Hapus
                    </button>
                  </div>
                  <p class="text-[11px] text-on-surface-variant leading-relaxed">
                    Logo toko otomatis tersinkronisasi ke <strong>Favicon Tab Browser</strong>, <strong>Header</strong>, <strong>Footer</strong>, dan <strong>Sidebar Admin</strong>.
                  </p>
                </div>
              </div>
            </div>

            <!-- Accent Color -->
            <div class="p-4 bg-surface-container-low rounded-lg border border-outline space-y-2">
              <label class="block text-xs font-bold text-on-surface">Warna Aksen Utama Toko</label>
              <div class="flex items-center gap-3">
                <input
                  v-model="branding.accentColor"
                  type="color"
                  class="w-9 h-9 rounded border border-outline cursor-pointer bg-white p-0.5 shrink-0"
                />
                <input
                  v-model="branding.accentColor"
                  type="text"
                  class="input-field font-mono text-xs max-w-[140px] bg-surface-container-lowest"
                />
                <span class="text-xs font-semibold text-secondary">Artisanal Gold (#C5A059)</span>
              </div>
              <p class="text-[11px] text-on-surface-variant">
                Digunakan untuk tombol transaksi, badge diskon promo, dan elemen sorotan di seluruh etalase.
              </p>
            </div>
          </div>
        </div>

        <!-- TAB 2: INFO TOKO & CS -->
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
              <label class="input-label">Nomor WhatsApp CS (Format: 628...)</label>
              <input v-model="infoToko.whatsappNumber" type="text" class="input-field font-mono bg-surface-container-low" />
            </div>

            <div>
              <label class="input-label">Tampilan Nomor di Web</label>
              <input v-model="infoToko.whatsappDisplay" type="text" class="input-field font-mono bg-surface-container-low" />
            </div>

            <div class="sm:col-span-2">
              <label class="input-label">Alamat Workshop / Gudang Pengiriman *</label>
              <textarea v-model="infoToko.alamatPickup" rows="3" class="input-field bg-surface-container-low h-auto py-2" />
            </div>

            <div class="sm:col-span-2">
              <label class="input-label">Pesan Pembuka WhatsApp (Greeting)</label>
              <textarea v-model="infoToko.whatsappGreeting" rows="2" class="input-field bg-surface-container-low h-auto py-2 text-xs" />
            </div>

            <div>
              <label class="input-label">URL Toko Shopee Resmi</label>
              <input v-model="infoToko.shopeeStoreUrl" type="url" placeholder="https://shopee.co.id/saputrarajut" class="input-field font-mono bg-surface-container-low text-xs" />
            </div>

            <div>
              <label class="input-label">URL Toko TikTok Shop Resmi</label>
              <input v-model="infoToko.tiktokStoreUrl" type="url" placeholder="https://www.tiktok.com/@saputrarajut" class="input-field font-mono bg-surface-container-low text-xs" />
            </div>
          </div>
        </div>

        <!-- TAB 3: PEMBAYARAN -->
        <div v-else-if="activeTab === 'pembayaran'" class="space-y-6">
          <h2 class="font-display font-bold text-lg sm:text-xl text-primary border-b border-outline-variant pb-3">
            Payment Gateway &amp; Metode Pembayaran
          </h2>

          <div class="space-y-4">
            <div class="p-4 rounded-lg border border-outline bg-surface-container-low flex items-center justify-between gap-3">
              <div class="flex items-center gap-3">
                <div class="w-9 h-9 rounded-lg bg-surface-container-lowest flex items-center justify-center border border-outline text-primary">
                  <CreditCard class="w-5 h-5" />
                </div>
                <div>
                  <span class="font-bold text-sm text-on-surface">Payment Gateway: Midtrans</span>
                  <p class="text-xs text-on-surface-variant">Sistem verifikasi otomatis pembayaran 24 jam</p>
                </div>
              </div>
              <span class="px-2.5 py-0.5 rounded-full text-[10px] font-mono font-bold bg-success-subtle text-success border border-success/30">
                Terhubung
              </span>
            </div>

            <!-- Payment Channel Toggles -->
            <div class="space-y-2.5 pt-2">
              <h3 class="font-bold text-xs uppercase tracking-wider text-on-surface-variant">Kanal Pembayaran Aktif di Checkout</h3>
              
              <div v-for="method in paymentMethods" :key="method.id" class="p-3 bg-surface-container-low rounded-lg border border-outline flex items-center justify-between gap-4">
                <div class="flex items-center gap-3">
                  <div class="w-8 h-8 rounded bg-white border border-outline/60 flex items-center justify-center text-xs font-bold text-primary font-mono shrink-0">
                    {{ method.badge }}
                  </div>
                  <div>
                    <p class="font-bold text-xs text-on-surface">{{ method.name }}</p>
                    <span class="text-[10px] text-on-surface-variant font-mono">{{ method.desc }}</span>
                  </div>
                </div>
                <label class="relative inline-flex items-center cursor-pointer shrink-0">
                  <input type="checkbox" v-model="method.enabled" class="sr-only peer" />
                  <div class="w-9 h-5 bg-surface-container-high peer-focus:outline-none rounded-full peer peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-outline after:border after:rounded-full after:h-4 after:w-4 after:transition-all peer-checked:bg-primary"></div>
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
            <div class="p-4 rounded-lg border border-outline bg-surface-container-low flex items-center justify-between gap-3">
              <div class="flex items-center gap-3">
                <div class="w-9 h-9 rounded-lg bg-surface-container-lowest flex items-center justify-center border border-outline text-secondary">
                  <Truck class="w-5 h-5" />
                </div>
                <div>
                  <span class="font-bold text-sm text-on-surface">Ekspedisi &amp; Logistik Terpadu</span>
                  <p class="text-xs text-on-surface-variant">Kalkulasi ongkir otomatis &amp; cek resi real-time</p>
                </div>
              </div>
              <span class="px-2.5 py-0.5 rounded-full text-[10px] font-mono font-bold bg-success-subtle text-success border border-success/30">
                Terhubung (Biteship)
              </span>
            </div>

            <!-- Courier Options -->
            <div class="space-y-2.5 pt-2">
              <h3 class="font-bold text-xs uppercase tracking-wider text-on-surface-variant">Pilihan Ekspedisi di Checkout</h3>
              <div
                v-for="courier in couriers"
                :key="courier.id"
                class="p-3 bg-surface-container-low rounded-lg border border-outline flex items-center justify-between gap-3"
              >
                <div class="flex items-center gap-3 min-w-0">
                  <CourierBrandLogo :name="courier.id" container-class="w-16 h-8 shrink-0" />
                  <div class="min-w-0">
                    <p class="text-xs font-bold text-on-surface truncate">{{ courier.name }}</p>
                    <span class="text-[10px] text-on-surface-variant font-mono">{{ courier.desc }}</span>
                  </div>
                </div>
                <label class="relative inline-flex items-center cursor-pointer shrink-0">
                  <input type="checkbox" v-model="courier.enabled" class="sr-only peer" />
                  <div class="w-9 h-5 bg-surface-container-high peer-focus:outline-none rounded-full peer peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-outline after:border after:rounded-full after:h-4 after:w-4 after:transition-all peer-checked:bg-primary"></div>
                </label>
              </div>
            </div>
          </div>
        </div>

        <!-- TAB 5: PENGGUNA & PERAN -->
        <div v-else-if="activeTab === 'pengguna'" class="space-y-6">
          <div class="flex items-center justify-between border-b border-outline-variant pb-3">
            <div>
              <h2 class="font-display font-bold text-lg sm:text-xl text-primary">Pengguna &amp; Hak Akses Staf</h2>
              <p class="text-xs text-on-surface-variant">Manajemen akun staf internal toko</p>
            </div>
            <NuxtLink to="/admin/settings/users" class="text-xs font-bold text-secondary hover:underline">
              Kelola Pengguna Lengkap &rarr;
            </NuxtLink>
          </div>

          <table class="w-full text-left text-xs border border-outline rounded-lg overflow-hidden">
            <thead>
              <tr class="bg-surface-container-low text-on-surface font-bold uppercase border-b border-outline">
                <th class="p-3">Nama Staf</th>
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
          <div class="border-b border-outline-variant pb-3">
            <h2 class="font-display font-bold text-lg sm:text-xl text-primary">
              Alur Notifikasi WhatsApp &amp; Kebijakan Toko
            </h2>
            <p class="text-xs text-on-surface-variant mt-1">
              Panduan cara kerja notifikasi pesanan ke pembeli dan kustomisasi template pesan otomatis.
            </p>
          </div>

          <!-- Alur Notifikasi WhatsApp Explainer -->
          <div class="p-4 bg-secondary-subtle/30 border border-secondary/30 rounded-xl space-y-3">
            <div class="flex items-center gap-2 text-secondary font-bold text-xs uppercase tracking-wider">
              <MessageSquare class="w-4 h-4" />
              <span>Bagaimana Alur Notifikasi WhatsApp Bekerja?</span>
            </div>
            
            <div class="grid grid-cols-1 sm:grid-cols-2 gap-4 text-xs text-on-surface leading-relaxed">
              <div class="p-3 bg-white rounded-lg border border-outline space-y-1.5 shadow-subtle">
                <p class="font-bold text-primary">1. Notifikasi Instan 1-Klik (Rekomendasi Utama)</p>
                <p class="text-on-surface-variant text-[11px]">
                  Saat ada order baru atau resi dikirim, staf admin di halaman <strong>Detail Pesanan</strong> cukup klik tombol <strong>"Kirim Notifikasi WA"</strong>. Sistem langsung membuka WhatsApp dengan format template di bawah yang sudah otomatis terisi nomor order, nama pelanggan, daftar item, dan link resi.
                </p>
                <span class="text-[10px] text-success font-bold">&check; Aman 100% dari risiko nomor WhatsApp terblokir/banned</span>
              </div>

              <div class="p-3 bg-white rounded-lg border border-outline space-y-1.5 shadow-subtle">
                <p class="font-bold text-primary">2. Apakah Perlu Integrasi Baileys Bot?</p>
                <p class="text-on-surface-variant text-[11px]">
                  Integrasi bot otomatis Baileys <strong>tidak wajib</strong> untuk operasional toko harian. Menggunakan sistem direct WhatsApp click-to-chat jauh lebih stabil, gratis, dan tidak membutuhkan maintenance server bot yang sering logout saat QR kadaluwarsa.
                </p>
                <span class="text-[10px] text-secondary font-bold">&bull; Cocok untuk toko dengan skala ratusan paket/hari</span>
              </div>
            </div>
          </div>

          <div class="space-y-4">
            <div>
              <label class="input-label">Template Pesan WhatsApp Konfirmasi Order</label>
              <textarea v-model="notificationTemplate" rows="4" class="input-field bg-surface-container-low h-auto py-2 text-xs font-mono" />
              <span class="text-[10px] text-on-surface-variant mt-1 block">Variabel otomatis: {order_id}, {customer_name}, {total}, {resi}</span>
            </div>

            <div>
              <label class="input-label">Syarat &amp; Ketentuan &amp; Kebijakan Retur Produk</label>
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
import { uploadAdminFile } from '~/services/api'
import AppButton from '~/components/ui/AppButton.vue'
import CourierBrandLogo from '~/components/ui/CourierBrandLogo.vue'
import {
  Save,
  Palette,
  Store,
  CreditCard,
  Truck,
  Users,
  Bell,
  MessageSquare,
  UploadCloud,
  RefreshCw,
} from 'lucide-vue-next'

definePageMeta({ layout: 'admin' })

const toast = useToast()
const settingsStore = useSettingsStore()
const activeTab = ref('branding')
const isSaving = ref(false)
const isUploadingLogo = ref(false)
const logoInputRef = ref<HTMLInputElement | null>(null)

const settingTabs = [
  { id: 'branding', label: 'Branding & Visual', icon: Palette },
  { id: 'info-toko', label: 'Info Toko & CS', icon: Store },
  { id: 'pembayaran', label: 'Pembayaran & Gateway', icon: CreditCard },
  { id: 'pengiriman', label: 'Pengiriman & Ekspedisi', icon: Truck },
  { id: 'pengguna', label: 'Pengguna & Peran', icon: Users },
  { id: 'notifikasi', label: 'Notifikasi & Kebijakan', icon: Bell },
]

const branding = ref({
  accentColor: '#C5A059',
  logoUrl: '/logo.png',
})

const infoToko = ref({
  namaToko: 'Saputra Rajut',
  tagline: 'Knitwear Artisanal Berkualitas Tinggi Sejak 2020',
  whatsappNumber: '6281234567890',
  whatsappDisplay: '+62 812-3456-7890',
  alamatPickup: 'Komp. Industri Rajut Pasirkoja, Bandung, Jawa Barat',
  whatsappGreeting: 'Halo Saputra Rajut, saya ingin bertanya seputar produk rajut.',
  shopeeStoreUrl: 'https://shopee.co.id/saputrarajut',
  tiktokStoreUrl: 'https://www.tiktok.com/@saputrarajut',
})

const paymentMethods = ref([
  { id: 'bca_va', name: 'BCA Virtual Account', desc: 'Verifikasi instan otomatis', badge: 'BCA', enabled: true },
  { id: 'mandiri_bill', name: 'Mandiri Bill Payment', desc: 'Bayar via Livin by Mandiri', badge: 'MDR', enabled: true },
  { id: 'bni_va', name: 'BNI Virtual Account', desc: 'ATM, Mobile Banking BNI', badge: 'BNI', enabled: true },
  { id: 'bri_va', name: 'BRI Virtual Account (BRIVA)', desc: 'BRImo & ATM BRI', badge: 'BRI', enabled: true },
  { id: 'qris', name: 'QRIS (GoPay, ShopeePay, Dana, OVO)', desc: 'Scan QRIS semua e-wallet', badge: 'QRIS', enabled: true },
  { id: 'indomaret', name: 'Gerai Indomaret / Ceriamart', desc: 'Bayar tunai di minimarket', badge: 'INDO', enabled: true },
  { id: 'alfamart', name: 'Gerai Alfamart / Alfamidi', desc: 'Bayar tunai di minimarket', badge: 'ALFA', enabled: true },
  { id: 'credit_card', name: 'Kartu Kredit / Debit Online', desc: 'Visa & Mastercard 3D Secure', badge: 'CC', enabled: true },
])

const couriers = ref([
  { id: 'jne', name: 'JNE Express', desc: 'Reguler & YES', enabled: true },
  { id: 'jnt', name: 'J&T Express', desc: 'EZ Reguler Cepat', enabled: true },
  { id: 'sicepat', name: 'SiCepat Ekspres', desc: 'SiUntung & Halu', enabled: true },
  { id: 'pos', name: 'Pos Indonesia', desc: 'Pos Kilat Khusus', enabled: true },
  { id: 'gosend', name: 'GoSend Instant', desc: 'Pengiriman Instan Bandung & Sekitar', enabled: true },
  { id: 'anteraja', name: 'Anteraja', desc: 'Reguler & Next Day', enabled: true },
  { id: 'ninja', name: 'Ninja Xpress', desc: 'Pengiriman Standar', enabled: true },
  { id: 'lion', name: 'Lion Parcel', desc: 'REGPACK Maskapai', enabled: true },
  { id: 'idexpress', name: 'ID Express', desc: 'Reguler Hemat', enabled: true },
])

const staffMembers = ref([
  { name: 'Administrator Utama', email: 'admin@saputrarajut.id', role: 'Administrator' },
  { name: 'Staf Gudang Rajut', email: 'gudang@saputrarajut.id', role: 'Admin Gudang' },
  { name: 'Customer Service & Kasir', email: 'cs@saputrarajut.id', role: 'Kasir & CS' },
])

const notificationTemplate = ref(
  'Halo Kak {customer_name}, terima kasih telah berbelanja di Saputra Rajut! Pesanan Anda #{order_id} senilai {total} sedang kami proses untuk pengiriman. Lacak resi: {resi}'
)

const returnPolicy = ref(
  'Garansi retur 100% apabila produk yang diterima cacat jahitan, bolong, atau salah warna/ukuran. Konfirmasi wajib menyertakan video unboxing maksimal 2x24 jam sejak paket diterima.'
)

onMounted(async () => {
  await settingsStore.loadSettings()
  branding.value.accentColor = settingsStore.accentColor || '#C5A059'
  branding.value.logoUrl = settingsStore.logoUrl || '/logo.png'
  infoToko.value.namaToko = settingsStore.name || 'Saputra Rajut'
  infoToko.value.tagline = settingsStore.tagline || 'Knitwear Artisanal Berkualitas Tinggi Sejak 2020'
  infoToko.value.whatsappNumber = settingsStore.whatsappNumber || '6281234567890'
  infoToko.value.whatsappDisplay = settingsStore.whatsappDisplay || '+62 812-3456-7890'
  infoToko.value.alamatPickup = settingsStore.address || 'Komp. Industri Rajut Pasirkoja, Bandung, Jawa Barat'
  infoToko.value.whatsappGreeting = settingsStore.whatsappGreeting || 'Halo Saputra Rajut, saya ingin bertanya seputar produk rajut.'
  infoToko.value.shopeeStoreUrl = settingsStore.shopeeStoreUrl || 'https://shopee.co.id/saputrarajut'
  infoToko.value.tiktokStoreUrl = settingsStore.tiktokStoreUrl || 'https://www.tiktok.com/@saputrarajut'
})

function triggerLogoUpload() {
  logoInputRef.value?.click()
}

async function handleLogoChange(e: Event) {
  const target = e.target as HTMLInputElement
  const file = target.files?.[0]
  if (!file) return

  isUploadingLogo.value = true
  try {
    const res = await uploadAdminFile(file)
    if (res && res.url) {
      branding.value.logoUrl = res.url
      toast.success('Logo berhasil diunggah ke server!', 'Upload Selesai')
    } else {
      toast.error(res.error || 'Gagal mengunggah logo.', 'Upload Gagal')
    }
  } catch (err: any) {
    toast.error('Error saat upload logo: ' + (err.message || 'Error server'), 'Upload Gagal')
  } finally {
    isUploadingLogo.value = false
    if (target) target.value = ''
  }
}

async function saveAllSettings() {
  isSaving.value = true
  try {
    await settingsStore.saveSettings({
      brandName: infoToko.value.namaToko,
      tagline: infoToko.value.tagline,
      address: infoToko.value.alamatPickup,
      whatsappNumber: infoToko.value.whatsappNumber,
      whatsappDisplay: infoToko.value.whatsappDisplay,
      whatsappGreeting: infoToko.value.whatsappGreeting,
      shopeeStoreUrl: infoToko.value.shopeeStoreUrl,
      tiktokStoreUrl: infoToko.value.tiktokStoreUrl,
      accentColor: branding.value.accentColor,
      logoUrl: branding.value.logoUrl || '/logo.png',
    })
    toast.success('Semua konfigurasi toko berhasil disimpan ke database!', 'Pengaturan Disimpan')
  } catch (e) {
    toast.error('Gagal menyimpan pengaturan toko.', 'Error')
  } finally {
    isSaving.value = false
  }
}

useHead({ title: 'Pengaturan Toko — Admin Saputra Rajut' })
</script>
