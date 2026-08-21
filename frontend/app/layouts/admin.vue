<template>
  <div class="min-h-screen flex bg-surface-container-low text-on-surface font-body">
    <!-- ─── DESKTOP LEFT SIDEBAR ──────────────────────────────────────── -->
    <aside class="hidden lg:flex w-64 bg-surface-container border-r border-outline flex-col justify-between fixed top-0 bottom-0 left-0 z-30">
      <div>
        <!-- Sidebar Brand Header -->
        <div class="p-5 border-b border-outline-variant">
          <div class="flex items-center gap-3">
            <div class="w-9 h-9 rounded-md bg-primary text-on-primary font-display font-black text-sm flex items-center justify-center shadow-subtle flex-shrink-0 overflow-hidden border border-outline-variant/50">
              <img v-if="settingsStore.logoUrl" :src="settingsStore.logoUrl" alt="Logo Toko" class="w-full h-full object-contain p-0.5 bg-white" />
              <span v-else>SR</span>
            </div>
            <div class="min-w-0">
              <NuxtLink to="/admin" class="font-display font-bold text-base text-primary block leading-tight truncate">
                {{ settingsStore.name || 'Saputra Rajut' }}
              </NuxtLink>
              <span class="text-[10px] font-bold uppercase tracking-wider text-on-surface-variant bg-surface-container-high px-2 py-0.5 rounded mt-0.5 inline-block">
                Panel Admin
              </span>
            </div>
          </div>
        </div>

        <!-- Navigation Menu -->
        <nav class="p-3 space-y-1 overflow-y-auto max-h-[calc(100vh-160px)]">
          <NuxtLink
            v-for="item in adminNavItems"
            :key="item.path"
            :to="item.path"
            class="flex items-center justify-between px-3 py-2 rounded-md text-xs font-semibold transition-all duration-150 group"
            :class="[
              isPathActive(item.path)
                ? 'bg-primary text-on-primary shadow-subtle'
                : 'text-on-surface-variant hover:bg-surface-container-high hover:text-on-surface'
            ]"
          >
            <div class="flex items-center gap-2.5">
              <component
                :is="item.icon"
                class="w-4 h-4 flex-shrink-0"
                :class="isPathActive(item.path) ? 'text-on-primary' : 'text-on-surface-variant group-hover:text-primary'"
              />
              <span>{{ item.label }}</span>
            </div>
            <span
              v-if="item.badge"
              class="px-1.5 py-0.2 rounded text-[10px] font-mono font-bold"
              :class="isPathActive(item.path) ? 'bg-white/20 text-white' : 'bg-secondary-subtle text-secondary'"
            >
              {{ item.badge }}
            </span>
          </NuxtLink>
        </nav>
      </div>

      <!-- Bottom Pinned Profile & Actions -->
      <div class="p-3 border-t border-outline-variant bg-surface-container-high/60 space-y-2">
        <div class="flex items-center justify-between px-2">
          <div class="flex items-center gap-2.5 min-w-0">
            <div class="w-8 h-8 rounded-full bg-primary text-on-primary font-bold text-xs flex items-center justify-center flex-shrink-0">
              AD
            </div>
            <div class="text-xs truncate">
              <p class="font-bold text-on-surface leading-tight truncate">Admin Toko</p>
              <p class="text-on-surface-variant text-[10px] font-mono truncate">admin@saputrarajut.id</p>
            </div>
          </div>

          <NuxtLink
            to="/"
            target="_blank"
            class="p-1.5 text-on-surface-variant hover:text-primary rounded hover:bg-surface-container transition-colors"
            title="Lihat Toko (Storefront)"
          >
            <Store class="w-4 h-4" />
          </NuxtLink>
        </div>

        <button
          type="button"
          class="w-full flex items-center justify-center gap-2 py-1.5 text-[11px] font-semibold text-error/80 hover:text-error hover:bg-error-subtle/60 rounded transition-colors cursor-pointer"
          @click="handleLogout"
        >
          <LogOut class="w-3.5 h-3.5" />
          <span>Keluar Sesi</span>
        </button>
      </div>
    </aside>

    <!-- ─── MAIN CONTENT WRAPPER ──────────────────────────────────────── -->
    <div class="flex-1 lg:ml-64 min-w-0 flex flex-col min-h-screen">
      <!-- Top Bar -->
      <header class="bg-surface-container-lowest border-b border-outline h-14 px-4 sm:px-6 flex items-center justify-between sticky top-0 z-20 shadow-2xs">
        <!-- Left: Mobile Burger & Quick Command Palette Trigger -->
        <div class="flex items-center gap-3 flex-1">
          <button
            type="button"
            class="lg:hidden p-1.5 text-on-surface-variant hover:text-on-surface hover:bg-surface-container rounded-md cursor-pointer"
            aria-label="Buka Menu Sidebar"
            @click="isMobileMenuOpen = true"
          >
            <Menu class="w-5 h-5" />
          </button>

          <!-- Command Palette Trigger Button -->
          <button
            type="button"
            class="flex items-center gap-2.5 h-8 px-3 rounded-md bg-surface-container-low border border-outline hover:border-primary/40 text-on-surface-variant hover:text-on-surface text-xs transition-all w-60 sm:w-80 cursor-pointer text-left"
            @click="isCommandPaletteOpen = true"
          >
            <Search class="w-3.5 h-3.5 flex-shrink-0 text-on-surface-variant" />
            <span class="truncate">Cari atau aksi cepat...</span>
            <kbd class="ml-auto hidden sm:inline-flex items-center px-1.5 py-0.5 text-[10px] font-mono font-semibold text-on-surface-variant bg-surface-container border border-outline-variant rounded">
              ⌘K
            </kbd>
          </button>
        </div>

        <!-- Right: Actions & Live Store Link -->
        <div class="flex items-center gap-2 sm:gap-3">
          <NuxtLink
            to="/"
            target="_blank"
            class="hidden sm:inline-flex items-center gap-1.5 px-3 py-1.5 rounded-md border border-outline text-xs font-semibold text-on-surface hover:bg-surface-container transition-colors"
          >
            <Store class="w-3.5 h-3.5 text-primary" />
            <span>Kunjungi Toko</span>
            <ExternalLink class="w-3 h-3 opacity-60" />
          </NuxtLink>

          <!-- Notification Bell -->
          <button
            type="button"
            class="p-2 text-on-surface-variant hover:text-primary hover:bg-surface-container rounded-md relative cursor-pointer transition-colors"
            title="Notifikasi Toko"
            @click="toast.info('Tidak ada notifikasi sistem baru.', 'Notifikasi')"
          >
            <Bell class="w-4 h-4" />
            <span class="w-2 h-2 rounded-full bg-secondary absolute top-1.5 right-1.5" />
          </button>
        </div>
      </header>

      <!-- Main Admin Page Body -->
      <main class="p-4 sm:p-6 lg:p-8 flex-1 max-w-7xl w-full mx-auto">
        <slot />
      </main>
    </div>

    <!-- ─── MOBILE DRAWER OVERLAY ─────────────────────────────────────── -->
    <Transition name="fade">
      <div
        v-if="isMobileMenuOpen"
        class="fixed inset-0 bg-on-surface/40 backdrop-blur-xs z-40 lg:hidden"
        @click="isMobileMenuOpen = false"
      />
    </Transition>

    <Transition name="slide">
      <aside
        v-if="isMobileMenuOpen"
        class="fixed inset-y-0 left-0 w-64 bg-surface-container z-50 border-r border-outline lg:hidden flex flex-col justify-between shadow-elevated"
      >
        <div>
          <!-- Mobile Brand Header -->
          <div class="h-14 px-5 flex items-center justify-between border-b border-outline-variant">
            <div class="flex items-center gap-2.5">
              <div class="w-7 h-7 rounded bg-primary text-on-primary font-display font-bold text-xs flex items-center justify-center overflow-hidden border border-outline-variant/50">
                <img v-if="settingsStore.logoUrl" :src="settingsStore.logoUrl" alt="Logo Toko" class="w-full h-full object-contain p-0.5 bg-white" />
                <span v-else>SR</span>
              </div>
              <span class="font-display font-bold text-sm text-primary">{{ settingsStore.name || 'Saputra Rajut' }}</span>
            </div>
            <button
              type="button"
              class="p-1 text-on-surface-variant hover:text-on-surface rounded cursor-pointer"
              @click="isMobileMenuOpen = false"
            >
              <X class="w-5 h-5" />
            </button>
          </div>

          <!-- Mobile Nav Links -->
          <nav class="p-3 space-y-1 overflow-y-auto max-h-[calc(100vh-140px)]">
            <NuxtLink
              v-for="item in adminNavItems"
              :key="item.path"
              :to="item.path"
              class="flex items-center justify-between px-3 py-2 rounded-md text-xs font-semibold transition-colors"
              :class="[
                isPathActive(item.path)
                  ? 'bg-primary text-on-primary'
                  : 'text-on-surface-variant hover:bg-surface-container-high'
              ]"
              @click="isMobileMenuOpen = false"
            >
              <div class="flex items-center gap-2.5">
                <component :is="item.icon" class="w-4 h-4 flex-shrink-0" />
                <span>{{ item.label }}</span>
              </div>
            </NuxtLink>
          </nav>
        </div>

        <!-- Mobile Bottom Logout -->
        <div class="p-4 border-t border-outline-variant bg-surface-container-high/60">
          <button
            type="button"
            class="w-full py-2 text-center text-xs font-semibold text-error bg-error-subtle/80 border border-error/30 rounded-md hover:bg-error-subtle transition-colors cursor-pointer"
            @click="handleLogout"
          >
            Keluar Sesi
          </button>
        </div>
      </aside>
    </Transition>

    <!-- Global Command Palette Modal -->
    <AdminCommandPalette v-model="isCommandPaletteOpen" />
    <AppToast />
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useToast } from '~/composables/useToast'
import { useAdminAuthStore } from '~/stores/adminAuth'
import { useSettingsStore } from '~/stores/settings'
import AdminCommandPalette from '~/components/ui/AdminCommandPalette.vue'
import AppToast from '~/components/ui/AppToast.vue'
import {
  LayoutDashboard,
  ShoppingBag,
  Package,
  FolderTree,
  Boxes,
  TicketPercent,
  Users,
  BarChart3,
  Settings,
  Users2,
  Store,
  Menu,
  X,
  Search,
  Bell,
  LogOut,
  ExternalLink,
} from 'lucide-vue-next'

const route = useRoute()
const router = useRouter()
const toast = useToast()
const auth = useAdminAuthStore()
const settingsStore = useSettingsStore()

const isMobileMenuOpen = ref(false)
const isCommandPaletteOpen = ref(false)

function onGlobalKeydown(e: KeyboardEvent) {
  if ((e.ctrlKey || e.metaKey) && (e.key === 'k' || e.key === 'K' || e.code === 'KeyK')) {
    e.preventDefault()
    e.stopPropagation()
    isCommandPaletteOpen.value = !isCommandPaletteOpen.value
  }
}

onMounted(() => {
  window.addEventListener('keydown', onGlobalKeydown)
})

onUnmounted(() => {
  window.removeEventListener('keydown', onGlobalKeydown)
})

function isPathActive(path: string) {
  if (path === '/admin') {
    return route.path === '/admin' || route.path === '/admin/'
  }
  return route.path.startsWith(path)
}

const adminNavItems = [
  { label: 'Dashboard', path: '/admin', icon: LayoutDashboard },
  { label: 'Pesanan', path: '/admin/orders', icon: ShoppingBag, badge: 'Live' },
  { label: 'Produk & Stok', path: '/admin/products', icon: Package },
  { label: 'Kategori Produk', path: '/admin/categories', icon: FolderTree },
  { label: 'Paket Grosir', path: '/admin/grosir', icon: Boxes },
  { label: 'Diskon & Promo', path: '/admin/promotions', icon: TicketPercent },
  { label: 'Pelanggan', path: '/admin/customers', icon: Users },
  { label: 'Laporan & Omzet', path: '/admin/analytics', icon: BarChart3 },
  { label: 'Pelanggan Grosir & VIP', path: '/admin/resellers', icon: Users2 },
  { label: 'Pengaturan Toko', path: '/admin/settings', icon: Settings },
]

function handleLogout() {
  auth.logout()
  router.push('/admin/login')
}
</script>

<style scoped>
.fade-enter-active, .fade-leave-active { transition: opacity 0.2s ease; }
.fade-enter-from, .fade-leave-to { opacity: 0; }

.slide-enter-active, .slide-leave-active { transition: transform 0.25s cubic-bezier(0.16, 1, 0.3, 1); }
.slide-enter-from, .slide-leave-to { transform: translateX(-100%); }
</style>
