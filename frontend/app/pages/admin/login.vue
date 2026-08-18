<template>
  <div class="min-h-screen bg-surface flex flex-col items-center justify-center p-4 sm:p-6 relative overflow-hidden font-body selection:bg-primary selection:text-white">
    <!-- Ambient Tactile Glow Accents -->
    <div class="absolute w-[500px] h-[500px] rounded-full bg-primary/8 blur-[120px] -top-32 -left-32 pointer-events-none" />
    <div class="absolute w-[450px] h-[450px] rounded-full bg-secondary/8 blur-[100px] -bottom-32 -right-32 pointer-events-none" />

    <!-- Top Link Back to Store -->
    <div class="absolute top-6 left-6 z-20">
      <NuxtLink
        to="/"
        class="inline-flex items-center gap-2 px-3 py-1.5 rounded-full border border-outline bg-surface-container-lowest/80 backdrop-blur-md text-xs font-semibold text-on-surface-variant hover:text-primary hover:border-primary transition-all shadow-2xs"
      >
        <ArrowLeft class="w-3.5 h-3.5" />
        <span>Kembali ke Website Toko</span>
      </NuxtLink>
    </div>

    <!-- Main Container -->
    <div class="w-full max-w-md relative z-10 space-y-6 animate-fade-in my-auto">
      <!-- Brand & Header -->
      <div class="text-center space-y-3">
        <div class="inline-flex items-center justify-center w-16 h-16 rounded-2xl bg-white border border-outline shadow-subtle p-2 mx-auto overflow-hidden group hover:scale-105 transition-transform">
          <img v-if="settingsStore.logoUrl" :src="settingsStore.logoUrl" alt="Logo Toko" class="w-full h-full object-contain" />
          <span v-else class="font-display font-black text-2xl text-primary tracking-tight">SR</span>
        </div>
        <div>
          <div class="inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full text-[10px] font-mono font-bold uppercase tracking-wider bg-primary-subtle text-primary border border-primary/20 mb-1.5">
            <span class="w-1.5 h-1.5 rounded-full bg-primary animate-pulse"></span>
            <span>Saputra Rajut ERP</span>
          </div>
          <h1 class="font-display font-extrabold text-2xl sm:text-3xl text-primary tracking-tight">
            Portal Masuk Staf Admin
          </h1>
          <p class="text-xs text-on-surface-variant mt-1 max-w-xs mx-auto">
            Masukkan email atau username terdaftar untuk mengelola katalog, pesanan, dan operasional toko.
          </p>
        </div>
      </div>

      <!-- Login Card -->
      <div class="bg-surface-container-lowest border border-outline rounded-2xl p-6 sm:p-8 shadow-ambient backdrop-blur-xl space-y-5">
        <!-- Quick Fill Credentials Helper -->
        <div class="p-3.5 rounded-xl bg-surface-container-low border border-outline-variant space-y-2">
          <div class="flex items-center justify-between">
            <div class="flex items-center gap-1.5 text-[11px] font-bold text-primary font-mono uppercase tracking-wide">
              <KeyRound class="w-3.5 h-3.5 text-primary" />
              <span>Akun Akses Terdaftar:</span>
            </div>
            <span class="text-[10px] font-mono text-on-surface-variant">Klik untuk isi otomatis</span>
          </div>

          <div class="grid grid-cols-1 sm:grid-cols-2 gap-2 text-xs">
            <button
              type="button"
              class="p-2 rounded-lg bg-surface-container-lowest border border-outline hover:border-primary text-left transition-all group cursor-pointer"
              @click="fillCredentials('admin@saputrarajut.id', 'admin123')"
            >
              <p class="font-bold text-[11px] text-on-surface group-hover:text-primary transition-colors truncate">1. Admin Utama</p>
              <p class="font-mono text-[10px] text-on-surface-variant truncate">admin@saputrarajut.id</p>
              <p class="font-mono text-[10px] text-primary/80 mt-0.5">PW: admin123</p>
            </button>

            <button
              type="button"
              class="p-2 rounded-lg bg-surface-container-lowest border border-outline hover:border-secondary text-left transition-all group cursor-pointer"
              @click="fillCredentials('superadmin@saputrarajut.id', 'SaputraRajut2026!')"
            >
              <p class="font-bold text-[11px] text-on-surface group-hover:text-secondary transition-colors truncate">2. Super Admin</p>
              <p class="font-mono text-[10px] text-on-surface-variant truncate">superadmin@saputrarajut.id</p>
              <p class="font-mono text-[10px] text-secondary/80 mt-0.5">PW: SaputraRajut2026!</p>
            </button>
          </div>
        </div>

        <form @submit.prevent="handleLogin" class="space-y-4" novalidate>
          <!-- Email / Username Input -->
          <div>
            <label for="admin-login-email" class="block font-body text-xs font-bold text-on-surface mb-1.5">
              Email atau Username Staf *
            </label>
            <div class="relative">
              <span class="absolute left-3.5 top-1/2 -translate-y-1/2 text-on-surface-variant pointer-events-none">
                <User class="w-4 h-4" />
              </span>
              <input
                id="admin-login-email"
                v-model="email"
                type="text"
                placeholder="admin@saputrarajut.id atau admin"
                autocomplete="username"
                class="input-field pl-10 bg-surface-container-low text-xs sm:text-sm font-medium"
                :class="{ 'border-error ring-1 ring-error': error }"
              />
            </div>
          </div>

          <!-- Password Input -->
          <div>
            <div class="flex items-center justify-between mb-1.5">
              <label for="admin-login-password" class="block font-body text-xs font-bold text-on-surface">
                Kata Sandi (Password) *
              </label>
              <button
                type="button"
                class="text-[11px] font-bold text-primary hover:underline cursor-pointer"
                @click="toast.info('Gunakan akun admin tertera atau hubungi Tim IT untuk reset akses.', 'Bantuan Akses')"
              >
                Lupa sandi?
              </button>
            </div>
            <div class="relative">
              <span class="absolute left-3.5 top-1/2 -translate-y-1/2 text-on-surface-variant pointer-events-none">
                <Lock class="w-4 h-4" />
              </span>
              <input
                id="admin-login-password"
                v-model="password"
                :type="showPassword ? 'text' : 'password'"
                placeholder="••••••••"
                autocomplete="current-password"
                class="input-field pl-10 pr-10 bg-surface-container-low text-xs sm:text-sm font-mono"
                :class="{ 'border-error ring-1 ring-error': error }"
              />
              <button
                type="button"
                @click="showPassword = !showPassword"
                class="absolute right-3.5 top-1/2 -translate-y-1/2 text-on-surface-variant hover:text-on-surface transition-colors cursor-pointer p-0.5"
                :aria-label="showPassword ? 'Sembunyikan kata sandi' : 'Tampilkan kata sandi'"
              >
                <EyeOff v-if="showPassword" class="w-4 h-4" />
                <Eye v-else class="w-4 h-4" />
              </button>
            </div>
          </div>

          <!-- Remember Me Checkbox -->
          <div class="flex items-center justify-between text-xs pt-1">
            <label class="flex items-center gap-2 cursor-pointer text-on-surface select-none">
              <input
                id="admin-login-remember"
                v-model="rememberMe"
                type="checkbox"
                class="rounded border-outline text-primary focus:ring-primary cursor-pointer w-4 h-4"
              />
              <span class="font-medium">Ingat sesi saya di perangkat ini</span>
            </label>
          </div>

          <!-- Error Alert Message -->
          <div v-if="error" class="p-3 bg-error-subtle border border-error/30 rounded-lg text-xs font-body text-error font-bold flex items-center gap-2 animate-fade-in">
            <AlertCircle class="w-4 h-4 shrink-0" />
            <span>{{ error }}</span>
          </div>

          <!-- Submit Button -->
          <AppButton
            id="admin-login-submit-btn"
            type="submit"
            variant="primary"
            block
            size="lg"
            :loading="isLoading"
            className="w-full shadow-subtle hover:shadow-ambient transition-all"
          >
            <template #icon-left>
              <LogIn class="w-4 h-4 mr-1.5" />
            </template>
            Masuk ke Panel Dashboard
          </AppButton>
        </form>
      </div>

      <!-- Security Trust Footer -->
      <div class="flex flex-col sm:flex-row items-center justify-center gap-3 text-center text-xs text-on-surface-variant/80">
        <div class="flex items-center gap-1.5">
          <ShieldCheck class="w-4 h-4 text-success" />
          <span>Sesi Terenkripsi JWT 256-Bit</span>
        </div>
        <span class="hidden sm:inline text-outline-variant">•</span>
        <div class="flex items-center gap-1.5">
          <Database class="w-3.5 h-3.5 text-primary" />
          <span>PostgreSQL Live Sync</span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useAdminAuthStore } from '~/stores/adminAuth'
import { useSettingsStore } from '~/stores/settings'
import { useToast } from '~/composables/useToast'
import AppButton from '~/components/ui/AppButton.vue'
import {
  User,
  Lock,
  Eye,
  EyeOff,
  ShieldCheck,
  KeyRound,
  LogIn,
  AlertCircle,
  Database,
  ArrowLeft,
} from 'lucide-vue-next'

definePageMeta({ layout: false })

useSeoMeta({
  title: 'Login Staf Admin — Saputra Rajut',
  robots: 'noindex,nofollow',
})

const auth = useAdminAuthStore()
const settingsStore = useSettingsStore()
const router = useRouter()
const toast = useToast()

const email = ref('')
const password = ref('')
const rememberMe = ref(true)
const showPassword = ref(false)
const isLoading = ref(false)
const error = ref('')

onMounted(async () => {
  if (auth.isAuthenticated) {
    router.replace('/admin')
  }
  await settingsStore.loadSettings()
})

function fillCredentials(fillEmail: string, fillPw: string) {
  email.value = fillEmail
  password.value = fillPw
  error.value = ''
  toast.info(`Kredensial '${fillEmail}' telah diisi.`, 'Isi Otomatis')
}

async function handleLogin() {
  error.value = ''

  if (!email.value.trim() || !password.value.trim()) {
    error.value = 'Email/username dan kata sandi wajib diisi.'
    return
  }

  if (password.value.length < 5) {
    error.value = 'Kata sandi minimal 5 karakter.'
    return
  }

  isLoading.value = true
  try {
    const success = await auth.loginWithCredentials(email.value.trim(), password.value, rememberMe.value)
    if (success) {
      toast.success('Selamat datang kembali di panel admin!', 'Login Berhasil')
      await router.push('/admin')
    } else {
      error.value = 'Email, username, atau kata sandi salah. Silakan coba kembali.'
    }
  } catch (e) {
    error.value = 'Gagal menghubungi server autentikasi. Pastikan backend aktif.'
  } finally {
    isLoading.value = false
  }
}
</script>
