<template>
  <div class="space-y-6 font-body">
    <!-- Header -->
    <div>
      <h1 class="font-display font-bold text-2xl sm:text-3xl text-primary">Pengaturan Merek &amp; Tampilan</h1>
      <p class="text-xs sm:text-sm text-on-surface-variant mt-1">
        Kelola identitas merek, unggah logo toko langsung dari perangkat, favicon web, warna aksen, dan konfigurasi WhatsApp CS.
      </p>
    </div>

    <!-- Settings sub-nav -->
    <div class="flex gap-4 border-b border-outline pb-px">
      <NuxtLink
        to="/admin/settings/brand"
        class="pb-3 px-1 text-xs sm:text-sm font-bold text-primary border-b-2 border-primary -mb-px"
      >
        Merek &amp; Tampilan
      </NuxtLink>
      <NuxtLink
        to="/admin/settings/integrations"
        class="pb-3 px-1 text-xs sm:text-sm text-on-surface-variant hover:text-primary transition-colors border-b-2 border-transparent -mb-px"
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

    <form @submit.prevent="handleSave" class="space-y-6">
      <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <!-- Profil Merek & Logo -->
        <div class="bg-surface-container-lowest border border-outline rounded-lg p-6 shadow-subtle space-y-6">
          <div class="flex items-center gap-2 border-b border-outline pb-3">
            <Store class="w-4 h-4 text-primary" />
            <h2 class="font-display font-bold text-base text-primary">Profil Merek &amp; Logo Toko</h2>
          </div>

          <!-- Direct Click Logo Uploader -->
          <div class="space-y-3">
            <label class="block text-xs font-bold text-on-surface">
              Logo Toko &amp; Favicon Browser (Klik Foto untuk Ganti)
            </label>
            <div class="flex items-start gap-4 p-4 rounded-xl border border-outline bg-surface-container-low">
              <div
                class="w-24 h-24 rounded-lg border-2 border-dashed border-primary/50 hover:border-secondary flex items-center justify-center bg-white overflow-hidden cursor-pointer transition-all shadow-subtle relative group shrink-0"
                @click="triggerLogoUpload"
                title="Klik untuk memilih file logo baru"
              >
                <img v-if="logoPreview" :src="logoPreview" alt="Logo preview" class="w-full h-full object-contain p-1" />
                <span v-else class="font-display font-bold text-2xl text-primary">SR</span>
                
                <div class="absolute inset-0 bg-black/50 text-white flex flex-col items-center justify-center opacity-0 group-hover:opacity-100 transition-opacity text-[10px] font-bold">
                  <UploadCloud class="w-5 h-5 mb-1 text-secondary" />
                  <span>Ganti Logo</span>
                </div>
              </div>
              <input ref="logoInput" type="file" accept="image/png,image/jpeg,image/svg+xml,image/webp,image/x-icon" class="hidden" @change="handleLogoChange" />

              <div class="flex-1 space-y-2 text-xs">
                <div class="flex items-center gap-2">
                  <button
                    type="button"
                    :disabled="isUploadingLogo"
                    class="h-8 px-3.5 bg-primary text-on-primary rounded-md font-semibold hover:bg-primary/90 transition-colors flex items-center gap-1.5 cursor-pointer disabled:opacity-50 shadow-subtle"
                    @click="triggerLogoUpload"
                  >
                    <RefreshCw v-if="isUploadingLogo" class="w-3.5 h-3.5 animate-spin" />
                    <UploadCloud v-else class="w-3.5 h-3.5" />
                    <span>{{ isUploadingLogo ? 'Mengunggah...' : 'Pilih Foto Logo' }}</span>
                  </button>
                  <button
                    v-if="logoPreview"
                    type="button"
                    class="h-8 px-3 border border-error/40 text-error rounded-md font-semibold hover:bg-error-subtle transition-colors cursor-pointer"
                    @click="handleRemoveLogo"
                  >
                    Hapus
                  </button>
                </div>
                <p class="text-[11px] text-on-surface-variant leading-relaxed">
                  Cukup klik foto logo di samping untuk memilih file dari galeri/komputer. Logo otomatis terpasang pada <strong>Favicon Tab Browser</strong>, <strong>Header Utama</strong>, dan <strong>Faktur Pesanan</strong>.
                </p>
              </div>
            </div>
          </div>

          <!-- Fields -->
          <div class="space-y-4">
            <div>
              <label for="settings-brand-name" class="block text-xs font-bold text-on-surface mb-1.5">Nama Merek</label>
              <input id="settings-brand-name" v-model="form.brandName" type="text" class="input-field bg-surface-container-low" />
            </div>

            <div>
              <label for="settings-tagline" class="block text-xs font-bold text-on-surface mb-1.5">Tagline / Slogan</label>
              <input id="settings-tagline" v-model="form.tagline" type="text" class="input-field bg-surface-container-low" />
            </div>

            <div>
              <label for="settings-address" class="block text-xs font-bold text-on-surface mb-1.5">Alamat Workshop / Gudang</label>
              <textarea id="settings-address" v-model="form.address" rows="3" class="input-field bg-surface-container-low h-auto py-2" />
            </div>
          </div>
        </div>

        <!-- Warna Aksen & WhatsApp -->
        <div class="space-y-6">
          <!-- Warna Aksen Toko -->
          <div class="bg-surface-container-lowest border border-outline rounded-lg p-6 shadow-subtle space-y-4">
            <div class="flex items-center gap-2 border-b border-outline pb-3">
              <Sparkles class="w-4 h-4 text-secondary" />
              <h2 class="font-display font-bold text-base text-primary">Warna Aksen Utama Toko</h2>
            </div>

            <p class="text-xs text-on-surface-variant leading-relaxed">
              <strong>Fungsi Warna Aksen:</strong> Warna aksen digunakan di seluruh website untuk menonjolkan tombol checkout, badge diskon promo, badge "Paling Laris", bintang ulasan, serta elemen visual penting agar toko terlihat mewah dan konsisten.
            </p>

            <div class="p-4 bg-surface-container-low rounded-lg border border-outline space-y-3">
              <div class="flex items-center gap-3">
                <input
                  v-model="form.accentColor"
                  type="color"
                  class="w-10 h-10 rounded border border-outline cursor-pointer bg-white p-0.5 shrink-0"
                />
                <input
                  v-model="form.accentColor"
                  type="text"
                  class="input-field font-mono text-xs max-w-[140px] bg-surface-container-lowest"
                />
                <span class="text-xs font-semibold text-secondary">Artisanal Gold (Rekomendasi Merek)</span>
              </div>

              <!-- Mini preview of accent in UI -->
              <div class="pt-3 border-t border-outline-variant flex items-center gap-3 text-xs">
                <span class="text-[11px] font-bold text-on-surface-variant">Pratinjau:</span>
                <span
                  class="px-3 py-1 rounded text-xs font-bold text-white shadow-subtle"
                  :style="{ backgroundColor: form.accentColor || '#C5A059' }"
                >
                  Tombol Beli Sekarang
                </span>
                <span
                  class="px-2 py-0.5 rounded text-[10px] font-mono font-bold"
                  :style="{ color: form.accentColor || '#C5A059', backgroundColor: (form.accentColor || '#C5A059') + '20' }"
                >
                  Diskon 25%
                </span>
              </div>
            </div>
          </div>

          <!-- WhatsApp & Komunikasi -->
          <div class="bg-surface-container-lowest border border-outline rounded-lg p-6 shadow-subtle space-y-4">
            <div class="flex items-center gap-2 border-b border-outline pb-3">
              <Phone class="w-4 h-4 text-primary" />
              <h2 class="font-display font-bold text-base text-primary">WhatsApp &amp; Komunikasi CS</h2>
            </div>

            <div>
              <label for="settings-wa-number" class="block text-xs font-bold text-on-surface mb-1.5">Nomor WhatsApp CS (Format: 628...)</label>
              <input id="settings-wa-number" v-model="form.whatsappNumber" type="text" class="input-field font-mono bg-surface-container-low" placeholder="6281234567890" />
            </div>

            <div>
              <label for="settings-wa-display" class="block text-xs font-bold text-on-surface mb-1.5">Tampilan Nomor di Web</label>
              <input id="settings-wa-display" v-model="form.whatsappDisplay" type="text" class="input-field font-mono bg-surface-container-low" placeholder="+62 812-3456-7890" />
            </div>

            <div>
              <label for="settings-wa-greeting" class="block text-xs font-bold text-on-surface mb-1.5">Pesan Pembuka Default (Greeting)</label>
              <textarea id="settings-wa-greeting" v-model="form.whatsappGreeting" rows="2" class="input-field bg-surface-container-low h-auto py-2" placeholder="Halo Saputra Rajut, saya ingin bertanya tentang produk..." />
            </div>
          </div>

          <!-- Marketplace Store Links -->
          <div class="bg-surface-container-lowest border border-outline rounded-lg p-6 shadow-subtle space-y-4">
            <div class="flex items-center gap-2 border-b border-outline pb-3">
              <ShoppingBag class="w-4 h-4 text-primary" />
              <h2 class="font-display font-bold text-base text-primary">Tautan Toko Marketplace Resmi</h2>
            </div>
            <p class="text-xs text-on-surface-variant leading-relaxed">
              Tautan toko ini digunakan sebagai tujuan redirect tombol "Beli di Shopee" dan "Beli di TikTok Shop" pada halaman detail produk jika produk bersangkutan tidak memiliki tautan produk spesifik.
            </p>

            <div>
              <label for="settings-shopee-url" class="block text-xs font-bold text-on-surface mb-1.5">URL Toko Shopee</label>
              <input id="settings-shopee-url" v-model="form.shopeeStoreUrl" type="url" class="input-field font-mono bg-surface-container-low text-xs" placeholder="https://shopee.co.id/saputrarajut" />
            </div>

            <div>
              <label for="settings-tiktok-url" class="block text-xs font-bold text-on-surface mb-1.5">URL Akun / Toko TikTok Shop</label>
              <input id="settings-tiktok-url" v-model="form.tiktokStoreUrl" type="url" class="input-field font-mono bg-surface-container-low text-xs" placeholder="https://www.tiktok.com/@saputrarajut" />
            </div>
          </div>
        </div>
      </div>

      <!-- Action Button -->
      <div class="flex justify-end">
        <AppButton type="submit" variant="primary" size="md" :loading="isSaving">
          <template #icon-left>
            <Save class="w-4 h-4 mr-1.5" />
          </template>
          Simpan Profil Merek
        </AppButton>
      </div>
    </form>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { useSettingsStore } from '~/stores/settings'
import { useToast } from '~/composables/useToast'
import { uploadAdminFile } from '~/services/api'
import AppButton from '~/components/ui/AppButton.vue'
import { Store, Phone, Save, UploadCloud, RefreshCw, Sparkles, ShoppingBag } from 'lucide-vue-next'

definePageMeta({ layout: 'admin' })

const settingsStore = useSettingsStore()
const toast = useToast()

const isSaving = ref(false)
const isUploadingLogo = ref(false)
const logoInput = ref<HTMLInputElement | null>(null)
const logoPreview = ref('')

const form = reactive({
  brandName: '',
  tagline: '',
  address: '',
  whatsappNumber: '',
  whatsappDisplay: '',
  whatsappGreeting: '',
  shopeeStoreUrl: '',
  tiktokStoreUrl: '',
  accentColor: '#C5A059',
  logoUrl: '',
})

onMounted(async () => {
  await settingsStore.loadSettings()
  form.brandName = settingsStore.name || 'Saputra Rajut'
  form.tagline = settingsStore.tagline || 'Knitwear Artisanal Berkualitas Tinggi Sejak 2020'
  form.address = settingsStore.address || 'Komp. Industri Rajut Pasirkoja, Bandung, Jawa Barat'
  form.whatsappNumber = settingsStore.whatsappNumber || '6281234567890'
  form.whatsappDisplay = settingsStore.whatsappDisplay || '+62 812-3456-7890'
  form.whatsappGreeting = settingsStore.whatsappGreeting || 'Halo Saputra Rajut, saya ingin memesan pakaian rajut.'
  form.shopeeStoreUrl = settingsStore.shopeeStoreUrl || 'https://shopee.co.id/saputrarajut'
  form.tiktokStoreUrl = settingsStore.tiktokStoreUrl || 'https://www.tiktok.com/@saputrarajut'
  form.accentColor = settingsStore.accentColor || '#C5A059'
  form.logoUrl = settingsStore.logoUrl || '/logo.png'
  logoPreview.value = form.logoUrl
})

function triggerLogoUpload() {
  logoInput.value?.click()
}

async function handleLogoChange(e: Event) {
  const target = e.target as HTMLInputElement
  const file = target.files?.[0]
  if (!file) return

  isUploadingLogo.value = true
  try {
    const res = await uploadAdminFile(file)
    if (res && res.url) {
      form.logoUrl = res.url
      logoPreview.value = res.url
      toast.success('Logo berhasil diunggah ke server! Klik "Simpan Profil Merek" untuk menerapkan.', 'Upload Selesai')
    } else {
      toast.error(res.error || 'Gagal mengunggah file logo.', 'Upload Gagal')
    }
  } catch (err: any) {
    toast.error('Terjadi kesalahan saat mengunggah: ' + (err.message || 'Error server'), 'Upload Gagal')
  } finally {
    isUploadingLogo.value = false
    if (target) target.value = ''
  }
}

function handleRemoveLogo() {
  form.logoUrl = ''
  logoPreview.value = ''
  toast.info('Logo dihapus. Klik Simpan untuk menyimpan perubahan.', 'Logo')
}

async function handleSave() {
  isSaving.value = true
  try {
    await settingsStore.saveSettings({
      brandName: form.brandName,
      tagline: form.tagline,
      address: form.address,
      whatsappNumber: form.whatsappNumber,
      whatsappDisplay: form.whatsappDisplay,
      whatsappGreeting: form.whatsappGreeting,
      shopeeStoreUrl: form.shopeeStoreUrl,
      tiktokStoreUrl: form.tiktokStoreUrl,
      accentColor: form.accentColor,
      logoUrl: form.logoUrl,
    })
    toast.success('Profil merek, kontak, dan tautan toko berhasil disimpan ke database!', 'Pengaturan Disimpan')
  } catch (e) {
    toast.error('Gagal menyimpan profil merek.', 'Error')
  } finally {
    isSaving.value = false
  }
}

useHead({ title: 'Pengaturan Merek — Admin Saputra Rajut' })
</script>
