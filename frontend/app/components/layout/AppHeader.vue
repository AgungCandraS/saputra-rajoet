<template>
  <header class="sticky top-0 z-40 bg-surface/95 backdrop-blur-md border-b border-outline-variant/80 transition-all duration-200">
    <!-- Announcement Bar -->
    <div class="bg-primary text-on-primary py-1.5 px-4 text-center text-xs font-medium tracking-wide">
      <span>Gratis ongkir ke seluruh Indonesia untuk pesanan mulai <strong class="font-mono">Rp300.000</strong> &bull; Workshop Pasirkoja Bandung</span>
    </div>

    <!-- Main Navigation Bar -->
    <div class="max-w-[1280px] mx-auto px-4 md:px-8 h-16 flex items-center justify-between">
      <!-- Left: Mobile Menu Button & Brand Wordmark -->
      <div class="flex items-center gap-4">
        <button
          type="button"
          class="md:hidden p-2 text-on-surface hover:text-primary focus:outline-none cursor-pointer rounded-md hover:bg-surface-container transition-colors"
          aria-label="Buka Menu Navigasi"
          @click="isMobileMenuOpen = !isMobileMenuOpen"
        >
          <Menu v-if="!isMobileMenuOpen" class="w-5 h-5" />
          <X v-else class="w-5 h-5" />
        </button>

        <NuxtLink to="/" class="flex items-center gap-2.5 group">
          <div v-if="settingsStore.logoUrl" class="w-8 h-8 rounded-md overflow-hidden flex-shrink-0 border border-outline bg-white shadow-2xs">
            <img :src="settingsStore.logoUrl" alt="Logo Toko" class="w-full h-full object-contain" />
          </div>
          <span class="font-display font-extrabold text-xl md:text-2xl text-primary tracking-tight group-hover:text-primary/90 transition-colors">
            {{ settingsStore.name || 'Saputra Rajut' }}
          </span>
        </NuxtLink>
      </div>

      <!-- Center: Desktop Nav Links -->
      <nav class="hidden md:flex items-center gap-8">
        <NuxtLink
          v-for="link in navLinks"
          :key="link.path"
          :to="link.path"
          class="text-sm font-medium transition-colors hover:text-primary relative py-1 cursor-pointer"
          :class="[route.path === link.path ? 'text-primary font-bold after:absolute after:bottom-0 after:left-0 after:right-0 after:h-[2px] after:bg-primary after:rounded-full' : 'text-on-surface-variant']"
        >
          {{ link.label }}
        </NuxtLink>
      </nav>

      <!-- Right: Search & Cart Button -->
      <div class="flex items-center gap-2 sm:gap-3">
        <!-- Search Trigger -->
        <button
          type="button"
          class="p-2 text-on-surface hover:text-primary hover:bg-surface-container rounded-md transition-colors focus:outline-none cursor-pointer"
          :title="isSearchOpen ? 'Tutup Pencarian' : 'Cari Produk'"
          @click="isSearchOpen = !isSearchOpen"
        >
          <X v-if="isSearchOpen" class="w-5 h-5 text-secondary" />
          <Search v-else class="w-5 h-5" />
        </button>

        <!-- Cart Trigger Button -->
        <NuxtLink
          to="/cart"
          class="relative p-2 text-on-surface hover:text-primary hover:bg-surface-container rounded-md transition-colors flex items-center gap-1.5 focus:outline-none cursor-pointer"
          title="Keranjang Belanja"
        >
          <ShoppingBag class="w-5 h-5" />
          <span
            v-if="cartStore.itemCount > 0"
            class="absolute -top-1 -right-1 bg-secondary text-on-secondary text-[10px] font-mono font-bold w-4 h-4 rounded-full flex items-center justify-center shadow-subtle animate-fade-in"
          >
            {{ cartStore.itemCount }}
          </span>
        </NuxtLink>
      </div>
    </div>

    <!-- Search Modal / Bar -->
    <div v-if="isSearchOpen" class="bg-surface-container-low border-b border-outline p-4 animate-fade-in">
      <div class="max-w-[1280px] mx-auto flex items-center gap-3">
        <div class="relative flex-1">
          <input
            v-model="searchQuery"
            type="text"
            placeholder="Ketik nama baju, celana, rok, atau artikel rajut..."
            class="input-field bg-surface-container-lowest"
            @keyup.enter="handleSearch"
          />
        </div>
        <AppButton variant="primary" size="sm" @click="handleSearch">
          Cari Produk
        </AppButton>
        <button type="button" class="text-xs text-on-surface-variant hover:text-on-surface cursor-pointer p-2" @click="isSearchOpen = false">
          Batal
        </button>
      </div>
    </div>

    <!-- Mobile Drawer Navigation -->
    <Teleport to="body">
      <div
        v-if="isMobileMenuOpen"
        class="md:hidden fixed inset-0 z-[9999] bg-black/70 backdrop-blur-sm flex animate-fade-in"
        @click.self="isMobileMenuOpen = false"
      >
        <div class="w-4/5 max-w-xs bg-[#FBF9F4] h-full p-6 flex flex-col justify-between shadow-2xl border-r border-outline z-[10000]">
          <div class="space-y-6">
            <!-- Drawer Header -->
            <div class="flex items-center justify-between pb-3 border-b border-outline">
              <div class="flex items-center gap-2.5">
                <div v-if="settingsStore.logoUrl" class="w-7 h-7 rounded overflow-hidden border border-outline bg-white shadow-2xs shrink-0">
                  <img :src="settingsStore.logoUrl" alt="Logo Toko" class="w-full h-full object-contain" />
                </div>
                <span class="font-display font-bold text-xl text-primary">{{ settingsStore.name || 'Saputra Rajut' }}</span>
              </div>
              <button
                type="button"
                class="w-8 h-8 rounded-full bg-surface-container text-on-surface font-bold text-base flex items-center justify-center hover:bg-surface-container-high cursor-pointer"
                aria-label="Tutup menu"
                @click="isMobileMenuOpen = false"
              >
                <X class="w-4 h-4" />
              </button>
            </div>

            <!-- Links List -->
            <div class="space-y-1">
              <NuxtLink
                v-for="link in navLinks"
                :key="link.path"
                :to="link.path"
                :class="[
                  'flex items-center justify-between py-3 px-4 rounded-md text-sm font-semibold transition-all cursor-pointer',
                  route.path === link.path ? 'bg-primary text-on-primary font-bold shadow-subtle' : 'text-on-surface hover:bg-surface-container-low'
                ]"
                @click="isMobileMenuOpen = false"
              >
                <span>{{ link.label }}</span>
                <ArrowRight v-if="route.path === link.path" class="w-4 h-4" />
              </NuxtLink>
            </div>

            <!-- Quick Action Buttons inside Drawer -->
            <div class="pt-2 space-y-2">
              <AppButton to="/lacak-pesanan" variant="outline" size="sm" block @click="isMobileMenuOpen = false">
                <template #icon-left>
                  <Truck class="w-3.5 h-3.5 mr-1" />
                </template>
                Lacak Pesanan Saya
              </AppButton>
              <AppButton to="/cart" variant="primary" size="sm" block @click="isMobileMenuOpen = false">
                <template #icon-left>
                  <ShoppingBag class="w-3.5 h-3.5 mr-1" />
                </template>
                Keranjang ({{ cartStore.itemCount }} item)
              </AppButton>
            </div>
          </div>

          <!-- Drawer Footer -->
          <div class="pt-4 border-t border-outline space-y-2 text-xs">
            <p class="font-bold text-primary">Bantuan CS WhatsApp:</p>
            <a
              href="https://wa.me/6281234567890?text=Halo%20Admin%20Saputra%20Rajut,%20saya%20butuh%20bantuan."
              target="_blank"
              rel="noopener"
              class="inline-flex items-center gap-1.5 font-mono text-success font-bold hover:underline"
            >
              <span>+62 812-3456-7890 &rarr;</span>
            </a>
          </div>
        </div>
      </div>
    </Teleport>
  </header>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useCartStore } from '~/stores/cart'
import { useSettingsStore } from '~/stores/settings'
import { Search, ShoppingBag, Menu, X, Truck, ArrowRight } from 'lucide-vue-next'

const route = useRoute()
const router = useRouter()
const cartStore = useCartStore()
const settingsStore = useSettingsStore()

const isMobileMenuOpen = ref(false)
const isSearchOpen = ref(false)
const searchQuery = ref('')

const navLinks = [
  { label: 'Beranda', path: '/' },
  { label: 'Katalog', path: '/katalog' },
  { label: 'Paket Grosir', path: '/grosir' },
  { label: 'Tentang Kami', path: '/tentang-kami' },
  { label: 'Kontak', path: '/kontak' },
]

function handleSearch() {
  if (searchQuery.value.trim()) {
    router.push({ path: '/katalog', query: { q: searchQuery.value.trim() } })
    isSearchOpen.value = false
  }
}
</script>
