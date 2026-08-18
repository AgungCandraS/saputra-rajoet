<template>
  <Teleport to="body">
    <Transition name="palette-fade">
      <div
        v-if="isOpen"
        class="fixed inset-0 z-50 flex items-start justify-center pt-16 sm:pt-24 px-4 bg-on-surface/40 backdrop-blur-sm"
        @click.self="close"
        @keydown.esc="close"
      >
        <div
          class="w-full max-w-xl bg-surface-container-lowest border border-outline rounded-xl shadow-elevated overflow-hidden flex flex-col max-h-[80vh] transition-all transform scale-100"
          @keydown="handleKeydown"
        >
          <!-- Search Header Input -->
          <div class="flex items-center px-4 py-3 border-b border-outline-variant gap-3 bg-surface-container-low/40">
            <Search class="w-4 h-4 text-on-surface-variant flex-shrink-0" />
            <input
              ref="searchInputRef"
              v-model="query"
              type="text"
              placeholder="Ketik tujuan halaman, aksi cepat, atau kata kunci..."
              class="w-full bg-transparent font-body text-sm text-on-surface placeholder:text-on-surface-variant/60 focus:outline-none"
              @keydown.down.prevent="selectNext"
              @keydown.up.prevent="selectPrev"
              @keydown.enter.prevent="executeSelected"
            />
            <kbd class="hidden sm:inline-flex items-center px-1.5 py-0.5 text-[10px] font-mono font-semibold text-on-surface-variant bg-surface-container border border-outline-variant rounded">
              ESC
            </kbd>
          </div>

          <!-- Results Scroll Area -->
          <div class="overflow-y-auto p-2 divide-y divide-outline-variant/30 space-y-2">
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
                    selectedIndex === idx
                      ? 'bg-primary text-on-primary font-semibold'
                      : 'text-on-surface hover:bg-surface-container'
                  ]"
                  @mouseenter="selectedIndex = idx"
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
                    selectedIndex === (filteredPages.length + aIdx)
                      ? 'bg-primary text-on-primary font-semibold'
                      : 'text-on-surface hover:bg-surface-container'
                  ]"
                  @mouseenter="selectedIndex = filteredPages.length + aIdx"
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
            <div v-if="filteredPages.length === 0 && filteredActions.length === 0" class="py-8 text-center text-xs text-on-surface-variant">
              <p class="font-medium">Tidak ada hasil yang cocok dengan "{{ query }}"</p>
              <p class="text-[11px] text-on-surface-variant/70 mt-1">Coba cari "Pesanan", "Produk", "Grosir", atau "Diskon".</p>
            </div>
          </div>

          <!-- Footer Shortcut Legend -->
          <div class="px-4 py-2 bg-surface-container-low border-t border-outline-variant flex items-center justify-between text-[11px] text-on-surface-variant font-mono">
            <div class="flex items-center gap-3">
              <span class="inline-flex items-center gap-1">
                <kbd class="px-1 py-0.5 bg-surface border border-outline-variant rounded">↑</kbd>
                <kbd class="px-1 py-0.5 bg-surface border border-outline-variant rounded">↓</kbd> Navigasi
              </span>
              <span class="inline-flex items-center gap-1">
                <kbd class="px-1 py-0.5 bg-surface border border-outline-variant rounded">↵</kbd> Buka
              </span>
            </div>
            <span class="text-secondary font-semibold">Saputra Rajut Admin</span>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { ref, computed, watch, nextTick, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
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
  Truck,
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

const isOpen = computed({
  get: () => props.modelValue !== undefined ? props.modelValue : internalOpen.value,
  set: (val) => {
    internalOpen.value = val
    emit('update:modelValue', val)
    if (!val) emit('close')
  }
})

const adminPages = [
  { title: 'Dashboard Utama', path: '/rahasia-admin', icon: LayoutDashboard },
  { title: 'Manajemen Pesanan', path: '/rahasia-admin/orders', icon: ShoppingBag },
  { title: 'Katalog Produk & Stok', path: '/rahasia-admin/products', icon: Package },
  { title: 'Paket Grosir & Tiering', path: '/rahasia-admin/grosir', icon: Boxes },
  { title: 'Diskon & Voucher Promo', path: '/rahasia-admin/promotions', icon: TicketPercent },
  { title: 'Data Pelanggan & Profil', path: '/rahasia-admin/customers', icon: Users },
  { title: 'Laporan & Analitik Omzet', path: '/rahasia-admin/analytics', icon: BarChart3 },
  { title: 'Pengaturan Toko & Ekspedisi', path: '/rahasia-admin/settings', icon: Settings },
  { title: 'Jaringan Mitra Reseller', path: '/rahasia-admin/resellers', icon: Users2 },
]

const adminActions = [
  { title: 'Tambah Produk Baru', path: '/rahasia-admin/products/new', icon: PlusCircle, shortcut: 'P' },
  { title: 'Buat Promo / Kupon Baru', path: '/rahasia-admin/promotions', icon: Tag, shortcut: 'D' },
  { title: 'Buka Storefront Toko', path: '/', icon: Store, shortcut: 'S' },
]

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

const allItems = computed(() => [...filteredPages.value, ...filteredActions.value])

watch(query, () => {
  selectedIndex.value = 0
})

watch(isOpen, (val) => {
  if (val) {
    query.value = ''
    selectedIndex.value = 0
    nextTick(() => {
      searchInputRef.value?.focus()
    })
  }
})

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
