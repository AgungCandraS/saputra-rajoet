<template>
  <Teleport to="body">
    <Transition name="palette-fade">
      <div
        v-if="isOpen"
        class="fixed inset-0 z-50 flex items-start justify-center pt-16 sm:pt-24 px-4 bg-black/60 backdrop-blur-sm"
        @click.self="close"
        @keydown.esc="close"
      >
        <div
          class="w-full max-w-xl bg-surface-container-lowest border border-outline rounded-xl shadow-2xl overflow-hidden flex flex-col max-h-[80vh] transition-all transform scale-100"
          @keydown="handleKeydown"
        >
          <!-- Search Header Input -->
          <div class="flex items-center px-4 py-3.5 border-b border-outline gap-3 bg-surface-container-low">
            <Search class="w-4 h-4 text-primary flex-shrink-0" />
            <input
              ref="searchInputRef"
              v-model="query"
              type="text"
              placeholder="Cari menu, halaman, aksi cepat, atau ketik nama produk/SKU..."
              class="w-full bg-transparent font-body text-sm text-on-surface placeholder:text-on-surface-variant/60 focus:outline-none"
              @keydown.down.prevent="selectNext"
              @keydown.up.prevent="selectPrev"
              @keydown.enter.prevent="executeSelected"
            />
            <kbd class="hidden sm:inline-flex items-center px-2 py-0.5 text-[10px] font-mono font-bold text-on-surface-variant bg-surface-container border border-outline-variant rounded">
              ESC
            </kbd>
          </div>

          <!-- Results Scroll Area -->
          <div class="overflow-y-auto p-2 divide-y divide-outline-variant/30 space-y-2">
            <!-- Product Live Search Results -->
            <div v-if="filteredProducts.length > 0">
              <p class="px-3 pt-2 pb-1 text-[11px] font-bold uppercase tracking-wider text-secondary font-mono flex items-center justify-between">
                <span>Katalog Produk ({{ filteredProducts.length }})</span>
                <span class="text-[10px] lowercase text-on-surface-variant">klik untuk edit</span>
              </p>
              <div class="space-y-0.5">
                <button
                  v-for="(prod, pIdx) in filteredProducts"
                  :key="prod.id"
                  type="button"
                  :class="[
                    'w-full flex items-center justify-between px-3 py-2 rounded-md text-xs font-medium text-left transition-colors cursor-pointer',
                    selectedIndex === pIdx
                      ? 'bg-primary text-on-primary font-semibold'
                      : 'text-on-surface hover:bg-surface-container'
                  ]"
                  @mouseenter="selectedIndex = pIdx"
                  @click="goTo(`/admin/products/${prod.id}/edit`)"
                >
                  <div class="flex items-center gap-2.5 min-w-0">
                    <img
                      v-if="prod.images && prod.images.length > 0"
                      :src="prod.images[0]"
                      class="w-7 h-7 object-cover rounded bg-surface-container shrink-0 border border-outline-variant"
                    />
                    <Package v-else class="w-4 h-4 text-primary shrink-0" />
                    <div class="min-w-0">
                      <p class="truncate font-semibold">{{ prod.title }}</p>
                      <span class="text-[10px] opacity-80 font-mono">{{ prod.sku || 'SKU: -' }} &bull; Rp {{ (prod.price || 0).toLocaleString('id-ID') }}</span>
                    </div>
                  </div>
                  <span class="text-[10px] font-mono opacity-80 bg-white/10 px-1.5 py-0.5 rounded shrink-0">Stok: {{ prod.stock }}</span>
                </button>
              </div>
            </div>

            <!-- Navigation Results -->
            <div v-if="filteredPages.length > 0">
              <p class="px-3 pt-2 pb-1 text-[11px] font-bold uppercase tracking-wider text-on-surface-variant font-body">
                Navigasi Halaman
              </p>
              <div class="space-y-0.5">
                <button
                  v-for="(item, idx) in filteredPages"
                  :key="item.path"
                  type="button"
                  :class="[
                    'w-full flex items-center justify-between px-3 py-2 rounded-md text-xs font-medium text-left transition-colors cursor-pointer',
                    selectedIndex === (filteredProducts.length + idx)
                      ? 'bg-primary text-on-primary font-semibold'
                      : 'text-on-surface hover:bg-surface-container'
                  ]"
                  @mouseenter="selectedIndex = (filteredProducts.length + idx)"
                  @click="goTo(item.path)"
                >
                  <div class="flex items-center gap-2.5">
                    <component :is="item.icon" class="w-4 h-4 flex-shrink-0" />
                    <span>{{ item.title }}</span>
                  </div>
                  <span class="text-[10px] opacity-70 font-mono">{{ item.path }}</span>
                </button>
              </div>
            </div>

            <!-- Quick Actions -->
            <div v-if="filteredActions.length > 0">
              <p class="px-3 pt-2 pb-1 text-[11px] font-bold uppercase tracking-wider text-on-surface-variant font-body">
                Aksi Cepat
              </p>
              <div class="space-y-0.5">
                <button
                  v-for="(action, aIdx) in filteredActions"
                  :key="action.title"
                  type="button"
                  :class="[
                    'w-full flex items-center justify-between px-3 py-2 rounded-md text-xs font-medium text-left transition-colors cursor-pointer',
                    selectedIndex === (filteredProducts.length + filteredPages.length + aIdx)
                      ? 'bg-primary text-on-primary font-semibold'
                      : 'text-on-surface hover:bg-surface-container'
                  ]"
                  @mouseenter="selectedIndex = (filteredProducts.length + filteredPages.length + aIdx)"
                  @click="runAction(action)"
                >
                  <div class="flex items-center gap-2.5">
                    <component :is="action.icon" class="w-4 h-4 text-secondary flex-shrink-0" />
                    <span>{{ action.title }}</span>
                  </div>
                  <span class="text-[10px] opacity-70 font-mono">{{ action.shortcut || 'Aksi' }}</span>
                </button>
              </div>
            </div>

            <!-- Empty State -->
            <div v-if="allItems.length === 0" class="py-8 text-center text-xs text-on-surface-variant">
              <p class="font-medium">Tidak ada hasil yang cocok dengan "{{ query }}"</p>
              <p class="text-[11px] text-on-surface-variant/70 mt-1">Coba cari "Pesanan", "Produk", "Grosir", "Diskon", atau nama pakaian rajut.</p>
            </div>
          </div>

          <!-- Footer Shortcut Legend -->
          <div class="px-4 py-2.5 bg-surface-container-low border-t border-outline flex items-center justify-between text-[11px] text-on-surface-variant font-mono">
            <div class="flex items-center gap-3">
              <span class="inline-flex items-center gap-1">
                <kbd class="px-1.5 py-0.5 bg-surface border border-outline rounded">↑</kbd>
                <kbd class="px-1.5 py-0.5 bg-surface border border-outline rounded">↓</kbd> Navigasi
              </span>
              <span class="inline-flex items-center gap-1">
                <kbd class="px-1.5 py-0.5 bg-surface border border-outline rounded">↵</kbd> Buka
              </span>
            </div>
            <span class="text-secondary font-bold">Saputra Rajut Command</span>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { ref, computed, watch, nextTick, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { fetchProducts } from '~/services/api'
import type { Product } from '~/types'
import {
  Search,
  LayoutDashboard,
  ShoppingBag,
  Package,
  Boxes,
  TicketPercent,
  Users,
  BarChart3,
  Settings,
  Store,
  PlusCircle,
  Tag,
  Users2
} from 'lucide-vue-next'

const props = defineProps<{
  modelValue?: boolean
}>()

const emit = defineEmits(['update:modelValue', 'close'])

const router = useRouter()
const internalOpen = ref(false)
const query = ref('')
const searchInputRef = ref<HTMLInputElement | null>(null)
const selectedIndex = ref(0)
const liveProducts = ref<Product[]>([])

const isOpen = computed({
  get: () => props.modelValue !== undefined ? props.modelValue : internalOpen.value,
  set: (val) => {
    internalOpen.value = val
    emit('update:modelValue', val)
    if (!val) emit('close')
  }
})

const adminPages = [
  { title: 'Dashboard Utama', path: '/admin', icon: LayoutDashboard },
  { title: 'Manajemen Pesanan', path: '/admin/orders', icon: ShoppingBag },
  { title: 'Katalog Produk & Stok', path: '/admin/products', icon: Package },
  { title: 'Paket Grosir & Tiering', path: '/admin/grosir', icon: Boxes },
  { title: 'Diskon & Voucher Promo', path: '/admin/promotions', icon: TicketPercent },
  { title: 'Data Pelanggan & Profil', path: '/admin/customers', icon: Users },
  { title: 'Laporan & Analitik Omzet', path: '/admin/analytics', icon: BarChart3 },
  { title: 'Pelanggan Grosir & VIP', path: '/admin/resellers', icon: Users2 },
  { title: 'Pengaturan Toko & Ekspedisi', path: '/admin/settings', icon: Settings },
]

const adminActions = [
  { title: 'Tambah Produk Baru', path: '/admin/products/new', icon: PlusCircle, shortcut: 'P' },
  { title: 'Buat Promo / Kupon Baru', path: '/admin/promotions', icon: Tag, shortcut: 'D' },
  { title: 'Buka Storefront Toko', path: '/', icon: Store, shortcut: 'S' },
]

const filteredProducts = computed(() => {
  if (!query.value.trim()) return []
  const q = query.value.toLowerCase()
  return liveProducts.value.filter(p =>
    (p.title && p.title.toLowerCase().includes(q)) ||
    ((p as any).sku && (p as any).sku.toLowerCase().includes(q)) ||
    (p.category && p.category.toLowerCase().includes(q))
  ).slice(0, 5)
})

const filteredPages = computed(() => {
  if (!query.value.trim()) return adminPages
  const q = query.value.toLowerCase()
  return adminPages.filter(p => p.title.toLowerCase().includes(q) || p.path.toLowerCase().includes(q))
})

const filteredActions = computed(() => {
  if (!query.value.trim()) return adminActions
  const q = query.value.toLowerCase()
  return adminActions.filter(a => a.title.toLowerCase().includes(q) || a.path.toLowerCase().includes(q))
})

const allItems = computed(() => [
  ...filteredProducts.value.map(p => ({ title: p.title, path: `/admin/products/${p.id}/edit` })),
  ...filteredPages.value,
  ...filteredActions.value
])

let searchDebounce: ReturnType<typeof setTimeout> | null = null
watch(query, (val) => {
  selectedIndex.value = 0
  if (searchDebounce) clearTimeout(searchDebounce)
  if (val.trim().length >= 2) {
    searchDebounce = setTimeout(async () => {
      try {
        const res = await fetchProducts({ q: val.trim(), limit: 10 })
        if (res && res.data) {
          liveProducts.value = res.data
        }
      } catch (e) {}
    }, 250)
  } else {
    liveProducts.value = []
  }
})

watch(isOpen, (val) => {
  if (val) {
    query.value = ''
    selectedIndex.value = 0
    liveProducts.value = []
    nextTick(() => {
      searchInputRef.value?.focus()
    })
  }
})

function open() {
  isOpen.value = true
}

function close() {
  isOpen.value = false
}

function selectNext() {
  if (allItems.value.length === 0) return
  selectedIndex.value = (selectedIndex.value + 1) % allItems.value.length
}

function selectPrev() {
  if (allItems.value.length === 0) return
  selectedIndex.value = (selectedIndex.value - 1 + allItems.value.length) % allItems.value.length
}

function executeSelected() {
  const item = allItems.value[selectedIndex.value]
  if (item) {
    goTo(item.path)
  }
}

function goTo(path: string) {
  close()
  router.push(path)
}

function runAction(action: { path: string }) {
  close()
  router.push(action.path)
}

function handleKeydown(e: KeyboardEvent) {
  if (e.key === 'Escape') {
    close()
  }
}

function onGlobalKeydown(e: KeyboardEvent) {
  if ((e.metaKey || e.ctrlKey) && (e.key === 'k' || e.key === 'K')) {
    e.preventDefault()
    isOpen.value = !isOpen.value
  }
}

onMounted(() => {
  window.addEventListener('keydown', onGlobalKeydown)
})

onUnmounted(() => {
  window.removeEventListener('keydown', onGlobalKeydown)
})

defineExpose({
  open: () => { isOpen.value = true },
  close: () => { isOpen.value = false },
  toggle: () => { isOpen.value = !isOpen.value }
})
</script>

<style scoped>
.palette-fade-enter-active,
.palette-fade-leave-active {
  transition: opacity 180ms ease, transform 180ms ease;
}

.palette-fade-enter-from,
.palette-fade-leave-to {
  opacity: 0;
  transform: scale(0.98);
}
</style>
