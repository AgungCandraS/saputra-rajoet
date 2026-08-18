<template>
  <div class="min-h-screen bg-surface flex flex-col items-center justify-center px-4 relative overflow-hidden">
    <!-- Ambient glow -->
    <div class="absolute w-[400px] h-[400px] rounded-full bg-primary/10 blur-[100px] -top-20 -left-20" />
    <div class="absolute w-[300px] h-[300px] rounded-full bg-secondary/10 blur-[80px] -bottom-20 -right-20" />

    <!-- Brand -->
    <div class="text-center mb-8 relative z-10">
      <div class="w-14 h-14 rounded-xl bg-primary text-on-primary flex items-center justify-center mx-auto mb-3 shadow-subtle font-display font-extrabold text-xl overflow-hidden border border-outline/50 bg-white">
        <img v-if="settingsStore.logoUrl" :src="settingsStore.logoUrl" alt="Logo" class="w-full h-full object-contain p-1" />
        <span v-else class="text-primary font-bold">SR</span>
      </div>
      <h1 class="font-display font-extrabold text-3xl text-primary tracking-tight">{{ settingsStore.name || 'Saputra Rajut' }}</h1>
      <p class="font-body text-xs text-on-surface-variant mt-1">Akses Portal Manajemen &amp; Administrasi Staf</p>
    </div>

    <!-- Login Card -->
    <div class="w-full max-w-sm bg-surface-container-lowest border border-outline rounded-xl p-8 shadow-ambient relative z-10 space-y-6">
      <form @submit.prevent="handleLogin" class="space-y-4" novalidate>
        <!-- Email -->
        <div>
          <label for="login-email" class="input-label">Email Staf *</label>
          <div class="relative">
            <span class="absolute left-3.5 top-1/2 -translate-y-1/2 text-on-surface-variant">
              <Mail class="w-4 h-4" />
            </span>
            <input
              id="login-email"
              v-model="email"
              type="email"
              placeholder="admin@saputrarajut.com"
              autocomplete="email"
              class="input-field pl-10 bg-surface-container-low"
              :class="{ 'border-error': error }"
            />
          </div>
        </div>

        <!-- Password -->
        <div>
          <label for="login-password" class="input-label">Kata Sandi *</label>
          <div class="relative">
            <span class="absolute left-3.5 top-1/2 -translate-y-1/2 text-on-surface-variant">
              <Lock class="w-4 h-4" />
            </span>
            <input
              id="login-password"
              v-model="password"
              :type="showPassword ? 'text' : 'password'"
              placeholder="••••••••"
              autocomplete="current-password"
              class="input-field pl-10 pr-10 bg-surface-container-low"
              :class="{ 'border-error': error }"
            />
            <button
              type="button"
              @click="showPassword = !showPassword"
              class="absolute right-3.5 top-1/2 -translate-y-1/2 text-on-surface-variant hover:text-on-surface transition-colors cursor-pointer"
              :aria-label="showPassword ? 'Sembunyikan kata sandi' : 'Tampilkan kata sandi'"
            >
              <EyeOff v-if="showPassword" class="w-4 h-4" />
              <Eye v-else class="w-4 h-4" />
            </button>
          </div>
        </div>

        <!-- Remember me + forgot -->
        <div class="flex items-center justify-between text-xs pt-1">
          <label class="flex items-center gap-2 cursor-pointer text-on-surface-variant">
            <input
              id="login-remember"
              v-model="rememberMe"
              type="checkbox"
              class="rounded border-outline text-primary focus:ring-primary cursor-pointer"
            />
            <span>Ingat saya</span>
          </label>
          <button type="button" class="font-bold text-primary hover:underline cursor-pointer" @click="toast.info('Hubungi Administrator IT untuk reset kredensial akun staf.', 'Bantuan Login')">
            Lupa sandi?
          </button>
        </div>

        <!-- Error message -->
        <div v-if="error" class="p-3 bg-error-subtle border border-error/30 rounded-lg text-xs font-body text-error font-bold">
          {{ error }}
        </div>

        <!-- Submit -->
        <AppButton
          id="login-submit-btn"
          type="submit"
          variant="primary"
          block
          size="lg"
          :loading="isLoading"
        >
          Masuk ke Dashboard
        </AppButton>
      </form>
    </div>

    <!-- Footer -->
    <div class="mt-8 flex items-center gap-2 text-xs font-body text-on-surface-variant/70 relative z-10">
      <ShieldCheck class="w-4 h-4 text-success" />
      <span>Sistem Internal Terenkripsi &amp; Terlindungi</span>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useAdminAuthStore } from '~/stores/adminAuth'
import { useSettingsStore } from '~/stores/settings'
import { useToast } from '~/composables/useToast'
import { Mail, Lock, Eye, EyeOff, ShieldCheck } from 'lucide-vue-next'

definePageMeta({ layout: false })

useSeoMeta({
  title: 'Login Staf Admin — Saputra Rajut',
  robots: 'noindex,nofollow',
})

const auth = useAdminAuthStore()
const settingsStore = useSettingsStore()
const router = useRouter()
const toast = useToast()

onMounted(async () => {
  if (auth.isAuthenticated) {
    router.replace('/rahasia-admin')
  }
  await settingsStore.loadSettings()
})

const email = ref('')
const password = ref('')
const rememberMe = ref(false)
const showPassword = ref(false)
const isLoading = ref(false)
const error = ref('')

const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/

async function handleLogin() {
  error.value = ''

  if (!email.value.trim() || !password.value.trim()) {
    error.value = 'Email dan kata sandi wajib diisi.'
    return
  }

  if (!emailRegex.test(email.value.trim())) {
    error.value = 'Format alamat email tidak valid.'
    return
  }

  if (password.value.length < 6) {
    error.value = 'Kata sandi minimal 6 karakter.'
    return
  }

  isLoading.value = true
  try {
    const success = await auth.loginWithCredentials(email.value.trim(), password.value, rememberMe.value)
    if (success) {
      toast.success('Selamat datang kembali di panel admin!', 'Login Berhasil')
      await router.push('/rahasia-admin')
    } else {
      error.value = 'Email atau kata sandi salah. Periksa kembali dan coba lagi.'
    }
  } catch (e) {
    error.value = 'Gagal menghubungi server autentikasi.'
  } finally {
    isLoading.value = false
  }
}
</script>
