<template>
  <div class="relative min-h-screen bg-surface flex items-center justify-center p-4">
    <!-- Subtle Background Ambient -->
    <div class="absolute w-[400px] h-[400px] rounded-full bg-primary/10 blur-[100px] -top-20 -left-20" />
    <div class="absolute w-[300px] h-[300px] rounded-full bg-secondary/10 blur-[80px] -bottom-20 -right-20" />

    <div class="relative z-10 w-full max-w-md bg-surface-container-lowest border border-outline rounded-xl p-8 shadow-ambient space-y-6">
      <!-- Logo / Branding -->
      <div class="text-center">
        <div class="w-14 h-14 rounded-xl bg-primary text-on-primary flex items-center justify-center mx-auto mb-3 shadow-subtle font-display font-extrabold text-xl overflow-hidden border border-outline/50 bg-white">
          <img v-if="settingsStore.logoUrl" :src="settingsStore.logoUrl" alt="Logo" class="w-full h-full object-contain p-1" />
          <span v-else class="text-primary font-bold">SR</span>
        </div>
        <h1 class="font-display font-bold text-2xl text-primary">Portal Reseller</h1>
        <p class="font-body text-xs text-on-surface-variant mt-1">Masuk ke dashboard reseller eksklusif {{ settingsStore.name || 'Saputra Rajut' }}.</p>
      </div>

      <!-- Step 1: Input Phone Number -->
      <form v-if="step === 1" @submit.prevent="handleRequestOtp" class="space-y-4">
        <div>
          <label for="phone" class="input-label">Nomor WhatsApp *</label>
          <div class="relative">
            <span class="absolute left-3.5 top-1/2 -translate-y-1/2 text-on-surface-variant font-mono text-xs font-bold">+62</span>
            <input
              id="phone"
              v-model="phone"
              type="tel"
              required
              class="input-field pl-12 font-mono text-xs bg-surface-container-low"
              placeholder="8123456789"
              :disabled="isLoading"
            />
          </div>
          <p class="font-body text-[11px] text-on-surface-variant mt-1.5 leading-relaxed">
            Gunakan nomor WhatsApp yang telah disetujui oleh admin Saputra Rajut.
          </p>
        </div>

        <AppButton
          type="submit"
          variant="primary"
          block
          :loading="isLoading"
        >
          Kirim Kode OTP WhatsApp
        </AppButton>

        <p v-if="errorMessage" class="text-error font-body text-xs text-center mt-2 font-bold">{{ errorMessage }}</p>

        <div class="text-center pt-2">
          <NuxtLink to="/grosir" class="font-body text-xs text-primary hover:underline font-semibold">
            &larr; Kembali ke Informasi Grosir
          </NuxtLink>
        </div>
      </form>

      <!-- Step 2: Input OTP -->
      <form v-else @submit.prevent="handleVerifyOtp" class="space-y-4">
        <div class="text-center">
          <p class="font-body text-xs text-on-surface-variant">Kode OTP dikirim ke <strong class="text-primary font-mono">+62 {{ phone }}</strong></p>
        </div>

        <div>
          <label for="otp" class="input-label text-center">Kode OTP (6 Digit)</label>
          <input
            id="otp"
            v-model="otp"
            type="text"
            required
            maxlength="6"
            class="input-field text-center font-mono text-xl tracking-widest bg-surface-container-low"
            placeholder="••••••"
            :disabled="isLoading"
          />
        </div>

        <AppButton
          type="submit"
          variant="primary"
          block
          :loading="isLoading"
        >
          Verifikasi OTP &amp; Masuk
        </AppButton>

        <!-- Dev Hint Notification -->
        <div class="p-3 bg-surface-container-low border border-outline rounded-lg text-center">
          <p class="font-body text-[11px] text-warning leading-relaxed font-mono">
            <strong>[DEV-MODE HINT]</strong> Kode OTP default: <code class="bg-surface-container px-1.5 py-0.5 rounded font-bold text-primary">123456</code>.
          </p>
        </div>

        <div class="flex items-center justify-between text-xs font-body pt-2">
          <button type="button" @click="step = 1" class="text-on-surface-variant hover:text-primary transition-colors cursor-pointer" :disabled="isLoading">
            &larr; Ganti Nomor
          </button>
          <button type="button" @click="handleRequestOtp" class="text-primary font-bold hover:underline cursor-pointer" :disabled="isLoading">
            Kirim Ulang OTP
          </button>
        </div>

        <p v-if="errorMessage" class="text-error font-body text-xs text-center mt-2 font-bold">{{ errorMessage }}</p>
      </form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useResellerAuthStore } from '~/stores/resellerAuth'
import { useSettingsStore } from '~/stores/settings'
import { useToast } from '~/composables/useToast'

definePageMeta({
  layout: false,
})

useSeoMeta({
  title: 'Reseller Login — Saputra Rajut',
  robots: 'noindex,nofollow',
})

const router = useRouter()
const authStore = useResellerAuthStore()
const settingsStore = useSettingsStore()
const toast = useToast()
const config = useRuntimeConfig()

const step = ref<1 | 2>(1)
const phone = ref('')
const otp = ref('')
const isLoading = ref(false)
const errorMessage = ref<string | null>(null)

// Redirect if already logged in
onMounted(async () => {
  if (authStore.isAuthenticated) {
    router.push('/reseller/dashboard')
  }
  await settingsStore.loadSettings()
})

async function handleRequestOtp() {
  errorMessage.value = null
  const cleanedPhone = phone.value.replace(/[^0-9]/g, '')

  if (!cleanedPhone || cleanedPhone.length < 8 || cleanedPhone.length > 13) {
    errorMessage.value = 'Masukkan nomor WhatsApp valid (minimal 8-13 digit).'
    return
  }

  isLoading.value = true
  try {
    const formattedPhone = cleanedPhone.startsWith('0') ? cleanedPhone : '0' + cleanedPhone
    await $fetch(`${config.public.baseUrl}/api/reseller/auth/request-otp`, {
      method: 'POST',
      body: { phone: formattedPhone },
    })
    step.value = 2
    toast.success(`Kode OTP berhasil dikirim ke +62 ${phone.value}`, 'OTP Terkirim')
  } catch (e: any) {
    console.error('Failed to request OTP:', e)
    errorMessage.value = e.data?.error || 'Gagal mengirim OTP. Pastikan nomor WhatsApp terdaftar dan aktif.'
  } finally {
    isLoading.value = false
  }
}

async function handleVerifyOtp() {
  errorMessage.value = null
  if (!otp.value || otp.value.length < 6) {
    errorMessage.value = 'Kode OTP harus berupa 6 digit angka.'
    return
  }

  isLoading.value = true
  try {
    const cleanedPhone = phone.value.replace(/[^0-9]/g, '')
    const formattedPhone = cleanedPhone.startsWith('0') ? cleanedPhone : '0' + cleanedPhone
    const res = await $fetch<any>(`${config.public.baseUrl}/api/reseller/auth/verify-otp`, {
      method: 'POST',
      body: { phone: formattedPhone, otp: otp.value },
    })
    authStore.login(res.reseller, res.token)
    toast.success('Selamat datang di portal reseller!', 'Verifikasi Berhasil')
    await router.push('/reseller/dashboard')
  } catch (e: any) {
    console.error('Failed to verify OTP:', e)
    errorMessage.value = e.data?.error || 'Kode OTP salah atau telah kedaluwarsa.'
  } finally {
    isLoading.value = false
  }
}
</script>

