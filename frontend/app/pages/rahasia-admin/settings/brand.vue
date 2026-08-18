<template>
  <div class="space-y-6">
    <!-- Header -->
    <div>
      <h1 class="font-display font-bold text-2xl sm:text-3xl text-primary">Pengaturan Merek</h1>
      <p class="font-body text-xs sm:text-sm text-on-surface-variant mt-1">Kelola identitas merek, logo toko, favicon web, dan konfigurasi komunikasi WhatsApp.</p>
    </div>

    <!-- Settings sub-nav -->
    <div class="flex gap-4 border-b border-outline pb-px">
      <NuxtLink
        to="/rahasia-admin/settings/brand"
        class="pb-3 px-1 font-body text-xs sm:text-sm font-bold text-primary border-b-2 border-primary -mb-px"
      >
        Merek &amp; WhatsApp
      </NuxtLink>
      <NuxtLink
        to="/rahasia-admin/settings/integrations"
        class="pb-3 px-1 font-body text-xs sm:text-sm text-on-surface-variant hover:text-primary transition-colors border-b-2 border-transparent -mb-px"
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

    <form @submit.prevent="handleSave" class="space-y-6">
      <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <!-- Profil Merek -->
        <div class="bg-surface-container-lowest border border-outline rounded-lg p-6 shadow-subtle">
          <div class="flex items-center justify-between mb-6">
            <div class="flex items-center gap-2">
              <Store class="w-4 h-4 text-primary" />
              <h2 class="font-display font-bold text-base text-primary">Profil Merek &amp; Logo</h2>
            </div>
          </div>

          <!-- Logo uploader -->
          <div class="mb-6 space-y-3">
            <label class="block font-body text-xs font-bold text-on-surface">Logo Merek &amp; Favicon Toko</label>
            <div class="flex items-start gap-5">
              <div class="relative flex-shrink-0">
                <div
                  class="w-24 h-24 rounded-lg border-2 border-dashed border-outline hover:border-primary flex items-center justify-center bg-surface-container-low overflow-hidden cursor-pointer transition-colors"
                  @click="triggerLogoUpload"
                  title="Klik untuk memilih file logo baru"
                >
                  <span v-if="!logoPreview" class="font-display font-bold text-2xl text-on-surface-variant">SR</span>
                  <img v-else :src="logoPreview" alt="Logo preview" class="w-full h-full object-contain p-1 bg-white" />
                </div>
                <input ref="logoInput" type="file" accept="image/png,image/jpeg,image/svg+xml,image/webp,image/x-icon" class="hidden" @change="handleLogoChange" />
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
                    v-if="logoPreview"
                    type="button"
                    @click="handleRemoveLogo"
                    class="h-8 px-3 border border-error/40 text-error rounded-md font-body text-xs font-semibold hover:bg-error-subtle transition-colors cursor-pointer"
                  >
                    Hapus Logo
                  </button>
                </div>
                <div>
                  <input
                    v-model="logoUrlInput"
                    type="url"
                    placeholder="Atau tempel URL gambar logo..."
                    class="input-field text-xs bg-surface-container-low"
                    @input="handleLogoUrlInput"
                  />
                </div>
                <p class="font-body text-[11px] text-on-surface-variant leading-tight">
                  Format PNG, SVG, JPG, WebP, ICO. Logo otomatis disinkronkan ke <strong>Favicon Browser Tab</strong>, <strong>Header</strong>, <strong>Footer</strong>, dan <strong>Sidebar Admin</strong> setelah disimpan.
                </p>
              </div>
            </div>
          </div>

          <!-- Fields -->
          <div class="space-y-4">
            <div>
              <label for="settings-brand-name" class="block font-body text-xs font-bold text-on-surface mb-1.5">Nama Merek</label>
              <input id="settings-brand-name" v-model="form.brandName" type="text" class="input-field bg-surface-container-low" />
            </div>

            <div>
              <label for="settings-tagline" class="block font-body text-xs font-bold text-on-surface mb-1.5">Tagline / Slogan</label>
              <input id="settings-tagline" v-model="form.tagline" type="text" class="input-field bg-surface-container-low" />
            </div>

            <div>
              <label for="settings-address" class="block font-body text-xs font-bold text-on-surface mb-1.5">Alamat Workshop / Gudang</label>
              <textarea id="settings-address" v-model="form.address" rows="3" class="input-field bg-surface-container-low h-auto py-2" />
            </div>
          </div>
        </div>

        <!-- WhatsApp & Komunikasi -->
        <div class="bg-surface-container-lowest border border-outline rounded-lg p-6 shadow-subtle space-y-4">
          <div class="flex items-center gap-2 mb-2">
            <Phone class="w-4 h-4 text-primary" />
            <h2 class="font-display font-bold text-base text-primary">WhatsApp &amp; Komunikasi CS</h2>
          </div>

          <div>
            <label for="settings-wa-number" class="block font-body text-xs font-bold text-on-surface mb-1.5">Nomor WhatsApp API (Format: 628...)</label>
            <input id="settings-wa-number" v-model="form.whatsappNumber" type="text" class="input-field font-mono bg-surface-container-low" placeholder="6281234567890" />
            <p class="font-body text-[11px] text-on-surface-variant mt-1">Digunakan untuk direct URL WhatsApp checkout &amp; integrasi pesan.</p>
          </div>

          <div>
            <label for="settings-wa-display" class="block font-body text-xs font-bold text-on-surface mb-1.5">Tampilan Nomor di Web</label>
            <input id="settings-wa-display" v-model="form.whatsappDisplay" type="text" class="input-field font-mono bg-surface-container-low" placeholder="+62 812-3456-7890" />
          </div>

          <div>
            <label for="settings-wa-greeting" class="block font-body text-xs font-bold text-on-surface mb-1.5">Pesan Pembuka Default (Greeting)</label>
            <textarea id="settings-wa-greeting" v-model="form.whatsappGreeting" rows="3" class="input-field bg-surface-container-low h-auto py-2" placeholder="Halo Saputra Rajut, saya ingin bertanya tentang produk..." />
          </div>
        </div>
      </div>

      <!-- Action Button -->
      <div class="flex justify-end">
        <AppButton type="submit" variant="primary" size="md" :loading="isSaving">
          <template #icon-left>
            <Save class="w-4 h-4 mr-1.5" />
          </template>
          Simpan Perubahan
        </AppButton>
      </div>
    </form>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { useSettingsStore } from '~/stores/settings'
import { useToast } from '~/composables/useToast'
import { Store, Phone, Save } from 'lucide-vue-next'

definePageMeta({ layout: 'admin' })

const settingsStore = useSettingsStore()
const toast = useToast()

const logoInput = ref<HTMLInputElement | null>(null)
const logoPreview = ref<string | null>(null)
const logoUrlInput = ref('')
const isSaving = ref(false)

const form = reactive({
  brandName: '',
  tagline: '',
  address: '',
  whatsappNumber: '',
  whatsappDisplay: '',
  whatsappGreeting: '',
})

onMounted(async () => {
  await settingsStore.loadSettings()
  form.brandName = settingsStore.name
  form.tagline = settingsStore.tagline
  form.address = settingsStore.address
  form.whatsappNumber = settingsStore.whatsappNumber
  form.whatsappDisplay = settingsStore.whatsappDisplay
  form.whatsappGreeting = settingsStore.whatsappGreeting
  if (settingsStore.logoUrl) {
    logoPreview.value = settingsStore.logoUrl
    if (settingsStore.logoUrl.startsWith('http')) {
      logoUrlInput.value = settingsStore.logoUrl
    }
  }
})

function triggerLogoUpload() {
  logoInput.value?.click()
}

function handleLogoChange(e: Event) {
  const target = e.target as HTMLInputElement
  const file = target.files?.[0]
  if (file) {
    const reader = new FileReader()
    reader.onload = (ev) => {
      logoPreview.value = ev.target?.result as string
      logoUrlInput.value = ''
    }
    reader.readAsDataURL(file)
    toast.success('Logo berhasil dipilih. Klik "Simpan Perubahan" untuk menerapkan ke seluruh antarmuka & Favicon.', 'Upload Logo')
  }
}

function handleLogoUrlInput() {
  if (logoUrlInput.value.trim()) {
    logoPreview.value = logoUrlInput.value.trim()
  }
}

function handleRemoveLogo() {
  logoPreview.value = null
  logoUrlInput.value = ''
  if (logoInput.value) {
    logoInput.value.value = ''
  }
  toast.info('Logo dihapus. Klik "Simpan Perubahan" untuk menerapkan logo teks standar.', 'Hapus Logo')
}

async function handleSave() {
  isSaving.value = true
  try {
    settingsStore.setProfile(form.brandName, form.tagline, form.address)
    settingsStore.setWhatsapp(form.whatsappNumber, form.whatsappDisplay, form.whatsappGreeting)
    settingsStore.setLogo(logoPreview.value || '')
    await settingsStore.saveToBackend()
    toast.success('Pengaturan merek, logo, dan favicon berhasil disimpan ke database!', 'Tersimpan')
  } catch (e) {
    toast.error('Gagal menyimpan pengaturan merek.', 'Error')
  } finally {
    isSaving.value = false
  }
}

useHead({ title: 'Pengaturan Merek — Admin Saputra Rajut' })
</script>
