<template>
  <div class="space-y-6 font-body">
    <!-- Header -->
    <div class="flex flex-col sm:flex-row sm:items-start justify-between gap-4 border-b border-outline pb-4">
      <div>
        <h1 class="font-display font-bold text-2xl sm:text-3xl text-primary">Pelanggan Grosir &amp; VIP</h1>
        <p class="text-xs sm:text-sm text-on-surface-variant mt-1">
          Daftar pelanggan yang terklasifikasi secara otomatis sebagai mitra grosir &amp; VIP berdasarkan akumulasi frekuensi dan volume pembelian.
        </p>
      </div>
      <div class="flex items-center gap-3">
        <NuxtLink
          to="/admin/orders"
          class="h-9 px-4 border border-outline rounded-md text-xs font-bold text-primary hover:bg-surface-container transition-colors flex items-center gap-2 flex-shrink-0"
        >
          <Package class="w-3.5 h-3.5" />
          <span>Lihat Pesanan Masuk</span>
        </NuxtLink>
      </div>
    </div>

    <!-- Tiers Summary Cards -->
    <div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
      <div class="bg-surface-container-lowest border border-outline rounded-lg p-4 shadow-subtle flex items-center gap-3.5">
        <div class="w-10 h-10 rounded-lg bg-secondary-subtle text-secondary flex items-center justify-center shrink-0 border border-secondary/20">
          <Crown class="w-5 h-5" />
        </div>
        <div>
          <p class="text-[11px] font-bold uppercase tracking-wider text-on-surface-variant">VIP &amp; Grosir Rutin</p>
          <p class="font-mono text-xl font-bold text-primary">{{ vipCount }} Pelanggan</p>
          <span class="text-[10px] text-secondary font-mono">Belanja &ge; Rp 2.500.000 / &ge; 3 order</span>
        </div>
      </div>

      <div class="bg-surface-container-lowest border border-outline rounded-lg p-4 shadow-subtle flex items-center gap-3.5">
        <div class="w-10 h-10 rounded-lg bg-primary-subtle text-primary flex items-center justify-center shrink-0 border border-primary/20">
          <Boxes class="w-5 h-5" />
        </div>
        <div>
          <p class="text-[11px] font-bold uppercase tracking-wider text-on-surface-variant">Grosir Aktif</p>
          <p class="font-mono text-xl font-bold text-on-surface">{{ wholesaleCount }} Pelanggan</p>
          <span class="text-[10px] text-on-surface-variant font-mono">Belanja &ge; Rp 800.000</span>
        </div>
      </div>

      <div class="bg-surface-container-lowest border border-outline rounded-lg p-4 shadow-subtle flex items-center gap-3.5">
        <div class="w-10 h-10 rounded-lg bg-surface-container text-on-surface-variant flex items-center justify-center shrink-0 border border-outline">
          <Users class="w-5 h-5" />
        </div>
        <div>
          <p class="text-[11px] font-bold uppercase tracking-wider text-on-surface-variant">Total Pelanggan Terdata</p>
          <p class="font-mono text-xl font-bold text-on-surface">{{ customers.length }} Pelanggan</p>
          <span class="text-[10px] text-on-surface-variant font-mono">Retail &amp; Grosir</span>
        </div>
      </div>
    </div>

    <!-- Filter & Customer Table -->
    <div class="bg-surface-container-lowest border border-outline rounded-lg p-5 shadow-subtle space-y-4">
      <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 border-b border-outline pb-3">
        <div class="flex items-center gap-2">
          <button
            type="button"
            :class="[
              'px-3 py-1.5 rounded text-xs font-bold transition-colors cursor-pointer',
              activeFilter === 'all' ? 'bg-primary text-on-primary' : 'bg-surface-container-low text-on-surface hover:bg-surface-container'
            ]"
            @click="activeFilter = 'all'"
          >
            Semua ({{ customers.length }})
          </button>
          <button
            type="button"
            :class="[
              'px-3 py-1.5 rounded text-xs font-bold transition-colors cursor-pointer',
              activeFilter === 'vip' ? 'bg-secondary text-on-secondary' : 'bg-surface-container-low text-on-surface hover:bg-surface-container'
            ]"
            @click="activeFilter = 'vip'"
          >
            VIP &amp; Grosir Rutin ({{ vipCount }})
          </button>
          <button
            type="button"
            :class="[
              'px-3 py-1.5 rounded text-xs font-bold transition-colors cursor-pointer',
              activeFilter === 'wholesale' ? 'bg-primary text-on-primary' : 'bg-surface-container-low text-on-surface hover:bg-surface-container'
            ]"
            @click="activeFilter = 'wholesale'"
          >
            Grosir Aktif ({{ wholesaleCount }})
          </button>
        </div>

        <div class="relative w-full sm:w-64">
          <Search class="w-3.5 h-3.5 text-on-surface-variant absolute left-3 top-1/2 -translate-y-1/2" />
          <input
            v-model="searchQuery"
            type="text"
            placeholder="Cari nama, kota, telepon..."
            class="input-field text-xs pl-8 bg-surface-container-low"
          />
        </div>
      </div>

      <div v-if="isLoading" class="space-y-3">
        <AppSkeleton v-for="i in 5" :key="i" height="48px" className="w-full rounded" />
      </div>

      <div v-else-if="filteredCustomers.length === 0" class="py-12 text-center text-xs text-on-surface-variant">
        <Users class="w-8 h-8 mx-auto text-on-surface-variant/40 mb-2" />
        <p class="font-medium">Tidak ada data pelanggan yang sesuai dengan filter.</p>
      </div>

      <div v-else class="overflow-x-auto">
        <table class="w-full text-left text-xs">
          <thead>
            <tr class="border-b border-outline-variant bg-surface-container-low text-[10px] font-bold uppercase tracking-wider text-on-surface-variant">
              <th class="p-3">Pelanggan</th>
              <th class="p-3">Klasifikasi Tier</th>
              <th class="p-3 text-center font-mono">Frekuensi Order</th>
              <th class="p-3 text-right font-mono">Total Pembelian</th>
              <th class="p-3 text-right">Hubungi</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-outline-variant/40">
            <tr v-for="c in filteredCustomers" :key="c.id" class="hover:bg-surface-container-low/50 transition-colors">
              <td class="p-3">
                <p class="font-bold text-on-surface text-sm">{{ c.name }}</p>
                <span class="text-[11px] text-on-surface-variant font-mono">{{ c.email }} &bull; {{ c.city || 'Kota -' }}</span>
              </td>
              <td class="p-3">
                <span
                  v-if="c.tier === 'VIP'"
                  class="px-2.5 py-1 rounded-full text-[10px] font-bold font-mono bg-secondary-subtle text-secondary border border-secondary/30 inline-flex items-center gap-1"
                >
                  <Crown class="w-3 h-3" />
                  <span>VIP &amp; Grosir Rutin</span>
                </span>
                <span
                  v-else-if="c.tier === 'Wholesale'"
                  class="px-2.5 py-1 rounded-full text-[10px] font-bold font-mono bg-primary-subtle text-primary border border-primary/30 inline-flex items-center gap-1"
                >
                  <Boxes class="w-3 h-3" />
                  <span>Grosir Aktif</span>
                </span>
                <span
                  v-else
                  class="px-2 py-0.5 rounded-full text-[10px] font-medium font-mono bg-surface-container text-on-surface-variant border border-outline inline-block"
                >
                  Retail Reguler
                </span>
              </td>
              <td class="p-3 text-center font-mono font-bold text-on-surface">
                {{ c.totalOrders || 0 }}x Transaksi
              </td>
              <td class="p-3 text-right font-mono-price font-bold text-primary text-sm">
                {{ formatRupiah(c.totalSpend || 0) }}
              </td>
              <td class="p-3 text-right">
                <a
                  v-if="c.phone"
                  :href="`https://wa.me/${c.phone.replace(/[^0-9]/g, '')}?text=Halo%20Kak%20${encodeURIComponent(c.name)},%20terima%20kasih%20telah%20menjadi%20pelanggan%20setia%20Saputra%20Rajut.`"
                  target="_blank"
                  rel="noopener noreferrer"
                  class="inline-flex items-center gap-1.5 px-3 py-1 bg-success-subtle text-success border border-success/30 rounded text-xs font-bold hover:bg-success/20 transition-colors"
                >
                  <BrandIcons name="whatsapp" size="sm" />
                  <span>Chat WA</span>
                </a>
                <span v-else class="text-on-surface-variant font-mono text-[11px]">-</span>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { fetchCustomers } from '~/services/api'
import { formatRupiah } from '~/utils/pricing'
import AppSkeleton from '~/components/ui/AppSkeleton.vue'
import BrandIcons from '~/components/ui/BrandIcons.vue'
import { Package, Search, Crown, Boxes, Users } from 'lucide-vue-next'

definePageMeta({ layout: 'admin' })

interface CustomerItem {
  id: string
  name: string
  email: string
  phone?: string
  city?: string
  totalOrders: number
  totalSpend: number
  tier: 'VIP' | 'Wholesale' | 'Retail'
}

const customers = ref<CustomerItem[]>([])
const isLoading = ref(true)
const searchQuery = ref('')
const activeFilter = ref<'all' | 'vip' | 'wholesale'>('all')

async function loadData() {
  isLoading.value = true
  try {
    const res = await fetchCustomers('', '', 1, 100)
    if (res && res.data) {
      customers.value = res.data.map((c: any) => {
        const orders = Number(c.totalOrders || c.ordersCount || 0)
        const spend = Number(c.totalSpend || c.total_spend || 0)
        let tier: 'VIP' | 'Wholesale' | 'Retail' = 'Retail'
        if (spend >= 2500000 || orders >= 3) {
          tier = 'VIP'
        } else if (spend >= 800000 || orders >= 1) {
          tier = 'Wholesale'
        }
        return {
          id: c.id,
          name: c.name || 'Pelanggan Rajut',
          email: c.email || '-',
          phone: c.phone || '',
          city: c.city || (c.addresses?.[0]?.city) || 'Bandung',
          totalOrders: orders,
          totalSpend: spend,
          tier,
        }
      })
    }
  } catch (e) {
    console.error('Failed to load customers:', e)
  } finally {
    isLoading.value = false
  }
}

onMounted(() => {
  loadData()
})

const vipCount = computed(() => customers.value.filter(c => c.tier === 'VIP').length)
const wholesaleCount = computed(() => customers.value.filter(c => c.tier === 'Wholesale').length)

const filteredCustomers = computed(() => {
  let list = customers.value
  if (activeFilter.value === 'vip') {
    list = list.filter(c => c.tier === 'VIP')
  } else if (activeFilter.value === 'wholesale') {
    list = list.filter(c => c.tier === 'Wholesale')
  }

  if (searchQuery.value.trim()) {
    const q = searchQuery.value.toLowerCase()
    list = list.filter(c =>
      c.name.toLowerCase().includes(q) ||
      c.email.toLowerCase().includes(q) ||
      (c.city && c.city.toLowerCase().includes(q)) ||
      (c.phone && c.phone.includes(q))
    )
  }

  return list
})

useHead({ title: 'Pelanggan Grosir & VIP — Admin Saputra Rajut' })
</script>
