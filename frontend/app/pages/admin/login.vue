<template>
  <div class="min-h-screen w-full bg-surface text-on-surface flex flex-col lg:flex-row font-body selection:bg-secondary selection:text-primary overflow-x-hidden">
    <!-- ========================================================================= -->
    <!-- LEFT SIDE: ATMOSPHERIC ARTISANAL BRAND SHOWCASE (Deep Obsidian & Gold)   -->
    <!-- ========================================================================= -->
    <div class="relative lg:w-1/2 xl:w-7/12 bg-primary text-white flex flex-col justify-between p-8 sm:p-12 lg:p-16 overflow-hidden border-b lg:border-b-0 lg:border-r border-outline-variant/20">
      <!-- Ambient Radial Backlight & The Gauge Grid Lattice Motif -->
      <div class="absolute inset-0 bg-[linear-gradient(to_right,#ffffff08_1px,transparent_1px),linear-gradient(to_bottom,#ffffff08_1px,transparent_1px)] bg-[size:32px_32px] opacity-30 pointer-events-none" />
      <div class="absolute -top-32 -left-32 w-96 h-96 bg-secondary/15 rounded-full blur-3xl pointer-events-none" />
      <div class="absolute -bottom-32 -right-32 w-96 h-96 bg-secondary/10 rounded-full blur-3xl pointer-events-none" />

      <!-- Top Brand Header -->
      <div class="relative z-10 flex items-center justify-between">
        <div class="flex items-center gap-3.5">
          <div class="w-11 h-11 rounded-xl bg-white p-1 shadow-subtle border border-secondary/40 flex items-center justify-center overflow-hidden shrink-0">
            <img
              v-if="settingsStore.logoUrl"
              :src="settingsStore.logoUrl"
              alt="Saputra Rajut"
              class="w-full h-full object-contain"
            />
            <span v-else class="font-display font-black text-lg text-primary">SR</span>
          </div>
          <div>
            <h2 class="font-display font-bold text-base text-white tracking-wide leading-tight">
              {{ settingsStore.name || 'Saputra Rajut' }}
            </h2>
            <p class="font-mono text-[10px] text-secondary tracking-wider uppercase font-semibold">
              Atelier & Production ERP
            </p>
          </div>
        </div>

        <NuxtLink
          to="/"
          class="hidden sm:inline-flex items-center gap-2 px-3 py-1.5 rounded-full bg-white/10 hover:bg-white/15 border border-white/15 hover:border-secondary/50 text-xs text-white transition-all font-medium backdrop-blur-md"
        >
          <ArrowLeft class="w-3.5 h-3.5" />
          <span>Ke Website Toko</span>
        </NuxtLink>
      </div>

      <!-- Center Narrative & Identity -->
      <div class="relative z-10 my-10 lg:my-auto max-w-lg space-y-6">
        <div class="inline-flex items-center gap-2 px-3 py-1 rounded-full bg-secondary/15 border border-secondary/30 text-secondary text-xs font-mono font-medium">
          <Sparkles class="w-3.5 h-3.5" />
          <span>Panel Kontrol Terpusat</span>
        </div>

        <h1 class="font-display font-extrabold text-3xl sm:text-4xl xl:text-5xl text-white tracking-tight leading-[1.15]">
          Presisi Kriya Tekstil & Kontrol Operasional
        </h1>

        <p class="text-sm sm:text-base text-white/75 font-normal leading-relaxed">
          Kelola stok benang dan pakaian rajut, atur pesanan grosir & eceran, konfigurasikan voucher promo, serta pantau transaksi pembayaran secara real-time.
        </p>

        <!-- Feature Pillars -->
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3.5 pt-2">
          <div class="p-3.5 rounded-xl bg-white/[0.04] border border-white/10 backdrop-blur-sm space-y-1">
            <div class="flex items-center gap-2 text-xs font-bold text-white">
              <Database class="w-4 h-4 text-secondary" />
              <span>PostgreSQL Architecture</span>
            </div>
            <p class="text-[11px] text-white/60 leading-normal">
              Katalog, pesanan, dan profil tersimpan permanen di database.
            </p>
          </div>

          <div class="p-3.5 rounded-xl bg-white/[0.04] border border-white/10 backdrop-blur-sm space-y-1">
            <div class="flex items-center gap-2 text-xs font-bold text-white">
              <ShieldCheck class="w-4 h-4 text-secondary" />
              <span>Bcrypt & JWT Protected</span>
            </div>
            <p class="text-[11px] text-white/60 leading-normal">
              Sesi terenkripsi dengan pembatasan masa aktif terverifikasi.
            </p>
          </div>
        </div>
      </div>

      <!-- Bottom System Status Indicators -->
      <div class="relative z-10 pt-6 border-t border-white/10 flex flex-wrap items-center justify-between gap-4 text-xs font-mono text-white/60">
        <div class="flex items-center gap-2">
          <span class="relative flex h-2 w-2">
            <span class="animate-ping absolute inline-flex h-full w-full rounded-full bg-emerald-400 opacity-75"></span>
            <span class="relative inline-flex rounded-full h-2 w-2 bg-emerald-500"></span>
          </span>
          <span>Database Server: Online</span>
        </div>
        <div>
          <span>Saputra Rajut ERP v2.4</span>
        </div>
      </div>
    </div>

    <!-- ========================================================================= -->
    <!-- RIGHT SIDE: WARM FIBER TERMINAL FORM (Surface Wool White)                -->
    <!-- ========================================================================= -->
    <div class="relative lg:w-1/2 xl:w-5/12 bg-surface flex flex-col justify-between p-6 sm:p-10 lg:p-12 xl:p-16">
      <!-- Mobile Back Link -->
      <div class="sm:hidden mb-6 flex justify-between items-center">
        <NuxtLink
          to="/"
          class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-full bg-surface-container border border-outline text-xs text-on-surface font-medium"
        >
          <ArrowLeft class="w-3.5 h-3.5" />
          <span>Website Toko</span>
        </NuxtLink>
        <span class="font-mono text-[10px] text-primary uppercase tracking-wider font-bold">Akses Internal</span>
      </div>

      <!-- Auth Form Container -->
      <div class="w-full max-w-md mx-auto my-auto space-y-7">
        <!-- Form Header -->
        <div class="space-y-1.5">
          <div class="inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded text-[10px] font-mono font-bold uppercase tracking-wider bg-secondary-subtle text-primary border border-secondary/30">
            <span>Otoritas Khusus Staf</span>
          </div>
          <h2 class="font-display font-extrabold text-2xl sm:text-3xl text-primary tracking-tight">
            Masuk ke Sistem
          </h2>
          <p class="text-xs sm:text-sm text-on-surface-variant">
            Masukkan akun administrator terdaftar di database untuk mengelola toko.
          </p>
        </div>

        <!-- Form Element -->
        <form @submit.prevent="handleLogin" class="space-y-4" novalidate>
          <!-- Email / Username Input Field -->
          <div class="space-y-1.5">
            <label for="admin-email" class="block font-body text-xs font-bold text-on-surface">
              Email atau Username Staf <span class="text-error">*</span>
            </label>
            <div class="relative group">
              <span class="absolute left-3.5 top-1/2 -translate-y-1/2 text-on-surface-variant group-focus-within:text-primary transition-colors pointer-events-none">
                <User class="w-4 h-4" />
              </span>
              <input
                id="admin-email"
                v-model="email"
                type="text"
                autocomplete="username"
                placeholder="nama@saputrarajut.id atau admin"
                class="w-full bg-white text-on-surface placeholder-on-surface-variant/40 text-xs sm:text-sm font-medium rounded-xl pl-10 pr-4 py-3 border border-outline focus:border-secondary focus:ring-1 focus:ring-secondary transition-all outline-none shadow-2xs"
                :class="{ 'border-error ring-1 ring-error': error }"
              />
            </div>
          </div>

          <!-- Password Input Field -->
          <div class="space-y-1.5">
            <div class="flex items-center justify-between">
              <label for="admin-password" class="block font-body text-xs font-bold text-on-surface">
                Kata Sandi <span class="text-error">*</span>
              </label>
              <button
                type="button"
                class="text-[11px] font-semibold text-primary hover:text-secondary transition-colors hover:underline cursor-pointer"
                @click="showForgotModal = true"
              >
                Lupa sandi?
              </button>
            </div>
            <div class="relative group">
              <span class="absolute left-3.5 top-1/2 -translate-y-1/2 text-on-surface-variant group-focus-within:text-primary transition-colors pointer-events-none">
                <Lock class="w-4 h-4" />
              </span>
              <input
                id="admin-password"
                v-model="password"
                :type="showPassword ? 'text' : 'password'"
                autocomplete="current-password"
                placeholder="••••••••••••"
                class="w-full bg-white text-on-surface placeholder-on-surface-variant/40 text-xs sm:text-sm font-mono rounded-xl pl-10 pr-11 py-3 border border-outline focus:border-secondary focus:ring-1 focus:ring-secondary transition-all outline-none shadow-2xs"
                :class="{ 'border-error ring-1 ring-error': error }"
              />
              <button
                type="button"
                @click="showPassword = !showPassword"
                class="absolute right-3.5 top-1/2 -translate-y-1/2 text-on-surface-variant hover:text-primary transition-colors cursor-pointer p-1"
                :aria-label="showPassword ? 'Sembunyikan sandi' : 'Tampilkan sandi'"
              >
                <EyeOff v-if="showPassword" class="w-4 h-4" />
                <Eye v-else class="w-4 h-4" />
              </button>
            </div>
          </div>

          <!-- Remember Me Options -->
          <div class="flex items-center justify-between text-xs pt-0.5">
            <label class="flex items-center gap-2.5 cursor-pointer text-on-surface select-none group">
              <input
                id="admin-remember-me"
                v-model="rememberMe"
                type="checkbox"
                class="w-4 h-4 rounded border-outline text-primary focus:ring-secondary cursor-pointer"
              />
              <span class="group-hover:text-primary transition-colors text-xs font-medium">
                Ingat sesi ini di perangkat ini
              </span>
            </label>
            <span class="font-mono text-[10px] text-on-surface-variant">
              {{ rememberMe ? 'Aktif 7 Hari' : 'Standar (8 Jam)' }}
            </span>
          </div>

          <!-- Error Alert Banner -->
          <Transition
            enter-active-class="transition duration-200 ease-out"
            enter-from-class="opacity-0 -translate-y-2 scale-95"
            enter-to-class="opacity-100 translate-y-0 scale-100"
            leave-active-class="transition duration-150 ease-in"
            leave-from-class="opacity-100 translate-y-0 scale-100"
            leave-to-class="opacity-0 -translate-y-2 scale-95"
          >
            <div
              v-if="error"
              class="p-3.5 rounded-xl bg-error-subtle border border-error/30 text-error text-xs flex items-start gap-2.5 shadow-sm"
            >
              <AlertTriangle class="w-4 h-4 text-error shrink-0 mt-0.5" />
              <div class="flex-1">
                <p class="font-bold text-error">Gagal Masuk</p>
                <p class="text-error/90 text-[11px] mt-0.5">{{ error }}</p>
              </div>
              <button
                type="button"
                @click="error = ''"
                class="text-error hover:opacity-70 cursor-pointer text-xs"
              >
                ✕
              </button>
            </div>
          </Transition>

          <!-- Submit Button -->
          <button
            id="btn-admin-submit-login"
            type="submit"
            :disabled="isLoading"
            class="w-full relative py-3.5 px-6 rounded-xl font-display font-bold text-sm text-white bg-primary hover:bg-primary/90 active:scale-[0.99] transition-all shadow-subtle hover:shadow-ambient disabled:opacity-60 disabled:cursor-not-allowed cursor-pointer flex items-center justify-center gap-2 overflow-hidden"
          >
            <span v-if="isLoading" class="w-4 h-4 border-2 border-white border-t-transparent rounded-full animate-spin"></span>
            <span v-else class="flex items-center gap-2">
              <span>Masuk ke Dashboard</span>
              <ArrowRight class="w-4 h-4" />
            </span>
          </button>
        </form>
      </div>

      <!-- Bottom Security Notice -->
      <div class="pt-8 text-center text-[11px] text-on-surface-variant/80 font-mono space-y-0.5">
        <p>Saputra Rajut ERP Management • Terotentikasi Database PostgreSQL</p>
        <p class="text-[10px] text-on-surface-variant/60">Akses terbatas untuk staf dan pengelola toko resmi.</p>
      </div>
    </div>

    <!-- ========================================================================= -->
    <!-- MODAL: BANTUAN LUPA KATA SANDI -->
    <!-- ========================================================================= -->
    <Teleport to="body">
      <div
        v-if="showForgotModal"
        class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-primary/70 backdrop-blur-sm animate-fade-in"
      >
        <div class="bg-surface-container-lowest border border-outline rounded-2xl max-w-md w-full p-6 text-on-surface space-y-4 shadow-ambient">
          <div class="w-10 h-10 rounded-xl bg-secondary-subtle border border-secondary/30 text-secondary flex items-center justify-center">
            <Lock class="w-5 h-5" />
          </div>
          <div>
            <h3 class="font-display font-bold text-lg text-primary">Reset Akses Administrator</h3>
            <p class="text-xs text-on-surface-variant mt-1 leading-relaxed">
              Demi keamanan operasional, pemulihan kata sandi dilakukan secara terverifikasi melalui Super Administrator atau database internal.
            </p>
          </div>
          <div class="p-3.5 rounded-xl bg-surface-container-low border border-outline space-y-2 text-xs">
            <p class="font-semibold text-primary">Kontak Bantuan Akses:</p>
            <p class="text-on-surface font-mono">WhatsApp: {{ settingsStore.whatsappDisplay || '+62 812-3456-7890' }}</p>
            <p class="text-on-surface font-mono">Email: master@saputrarajut.id</p>
          </div>
          <div class="flex justify-end pt-2">
            <button
              type="button"
              @click="showForgotModal = false"
              class="px-4 py-2 rounded-xl bg-primary text-white hover:bg-primary/90 text-xs font-bold transition-colors cursor-pointer"
            >
              Tutup
            </button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useAdminAuthStore } from '~/stores/adminAuth'
import { useSettingsStore } from '~/stores/settings'
import { useToast } from '~/composables/useToast'
import {
  User,
  Lock,
  Eye,
  EyeOff,
  ShieldCheck,
  Database,
  ArrowLeft,
  ArrowRight,
  Sparkles,
  AlertTriangle,
} from 'lucide-vue-next'

definePageMeta({ layout: false })

useSeoMeta({
  title: 'Portal Masuk Staf — Saputra Rajut ERP',
  robots: 'noindex,nofollow',
})

const auth = useAdminAuthStore()
const settingsStore = useSettingsStore()
const router = useRouter()
const route = useRoute()
const toast = useToast()

const email = ref('')
const password = ref('')
const rememberMe = ref(false)
const showPassword = ref(false)
const isLoading = ref(false)
const error = ref('')
const showForgotModal = ref(false)

onMounted(async () => {
  if (auth.checkSessionValidity()) {
    router.replace('/admin')
  }
  await settingsStore.loadSettings()
})

async function handleLogin() {
  error.value = ''

  const cleanEmail = email.value.trim()
  const cleanPw = password.value.trim()

  if (!cleanEmail || !cleanPw) {
    error.value = 'Email/username dan kata sandi wajib diisi.'
    return
  }

  isLoading.value = true

  try {
    const success = await auth.loginWithCredentials(cleanEmail, cleanPw, rememberMe.value)
    if (success) {
      toast.success('Autentikasi berhasil. Selamat datang di panel admin.', 'Akses Diterima')
      const target = (route.query.redirect as string) || '/admin'
      await router.replace(target)
    } else {
      error.value = 'Email atau kata sandi tidak cocok dengan data staf terdaftar di database.'
    }
  } catch (err: any) {
    error.value = err?.data?.error || err?.message || 'Terjadi kesalahan sistem saat menghubungi server.'
  } finally {
    isLoading.value = false
  }
}
</script>
