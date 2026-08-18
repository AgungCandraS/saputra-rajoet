<template>
  <div class="space-y-8">
    <!-- Header -->
    <div class="flex items-center justify-between border-b border-outline pb-4">
      <div>
        <h1 class="font-display font-bold text-2xl sm:text-3xl text-primary">Manajemen Pelanggan</h1>
        <p class="text-xs sm:text-sm text-on-surface-variant mt-1">Kelola data pembeli eceran dan daftar profil reseller terdaftar.</p>
      </div>
    </div>

    <!-- Search/Filter Controls -->
    <div class="bg-surface-container-lowest border border-outline rounded-lg p-4 flex flex-wrap items-center justify-between gap-4 shadow-subtle">
      <div class="flex items-center gap-3 flex-1">
        <div class="relative flex-1 max-w-sm">
          <Search class="w-4 h-4 text-on-surface-variant/70 absolute left-3 top-3" />
          <input
            v-model="searchQuery"
            type="text"
            placeholder="Cari nama, HP, email, kota..."
            class="input-field text-xs pl-9 bg-surface-container-low"
          />
        </div>

        <select v-model="typeFilter" class="input-field text-xs w-36 bg-surface-container-low cursor-pointer">
          <option value="">Semua Tipe</option>
          <option value="Retail">Retail</option>
          <option value="Reseller">Reseller</option>
        </select>
      </div>

      <span class="text-xs text-on-surface-variant font-mono">Total {{ total }} Pelanggan</span>
    </div>

    <!-- Main Grid (Left: Customer Table, Right: Selected Customer Detail Panel) -->
    <div class="grid grid-cols-1 lg:grid-cols-3 gap-8">
      <!-- Left Column: Customer Table & Skeleton Loader -->
      <div class="lg:col-span-2 space-y-4">
        <div class="bg-surface-container-lowest border border-outline rounded-lg shadow-subtle overflow-hidden space-y-4">
          <div v-if="isLoading" class="p-6 space-y-3">
            <AppSkeleton v-for="i in 6" :key="i" height="52px" className="w-full rounded" />
          </div>

          <div v-else-if="paginatedCustomers.length > 0" class="overflow-x-auto">
            <table class="w-full text-left text-xs">
              <thead>
                <tr class="bg-surface-container-low text-on-surface-variant font-bold uppercase border-b border-outline">
                  <th class="p-3.5">Pelanggan</th>
                  <th class="p-3.5">Kontak &amp; Kota</th>
                  <th class="p-3.5 text-center">Tipe</th>
                  <th class="p-3.5 text-center font-mono">Pesanan</th>
                  <th class="p-3.5 text-right font-mono">Total Belanja</th>
                  <th class="p-3.5 text-right">Aksi</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-outline-variant/40">
                <tr
                  v-for="cust in paginatedCustomers"
                  :key="cust.id"
                  :class="[
                    'hover:bg-surface-container-low/60 cursor-pointer transition-colors',
                    selectedCustomer?.id === cust.id ? 'bg-primary-subtle/40 font-medium' : ''
                  ]"
                  @click="selectedCustomer = cust"
                >
                  <td class="p-3.5">
                    <div class="flex items-center gap-2.5">
                      <div class="w-8 h-8 rounded-full bg-primary text-on-primary font-bold text-xs flex items-center justify-center flex-shrink-0">
                        {{ getAvatarInitials(cust.name) }}
                      </div>
                      <div class="min-w-0">
                        <p class="font-bold text-on-surface text-sm truncate">{{ cust.name }}</p>
                        <span class="text-[10px] text-on-surface-variant font-mono">Gabung: {{ getJoinedDate(cust.createdAt || cust.joinedAt) }}</span>
                      </div>
                    </div>
                  </td>
                  <td class="p-3.5">
                    <p class="text-on-surface font-mono">{{ cust.phone }}</p>
                    <span class="text-[10px] text-on-surface-variant font-mono">{{ cust.city || cust.addresses?.[0]?.city || '-' }}</span>
                  </td>
                  <td class="p-3.5 text-center">
                    <span
                      :class="[
                        'px-2 py-0.5 text-[10px] font-bold rounded-full border',
                        (cust.customerType === 'reseller' || cust.type === 'Reseller') ? 'bg-secondary-subtle text-secondary border-secondary/30' : 'bg-surface-container text-on-surface border-outline-variant'
                      ]"
                    >
                      {{ cust.customerType || cust.type || 'Retail' }}
                    </span>
                  </td>
                  <td class="p-3.5 font-mono font-bold text-on-surface text-center">{{ cust.totalOrders || 0 }} order</td>
                  <td class="p-3.5 text-right font-mono-price text-sm text-primary font-bold">{{ formatRupiah(cust.totalSpent || 0) }}</td>
                  <td class="p-3.5 text-right">
                    <button type="button" class="text-xs font-bold text-primary hover:underline cursor-pointer" @click="selectedCustomer = cust">
                      Detail &rarr;
                    </button>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>

          <!-- Empty State -->
          <div v-else class="p-12 text-center text-on-surface-variant space-y-2">
            <p class="font-display font-bold text-lg text-on-surface">Pelanggan Tidak Ditemukan</p>
            <p class="text-xs">Coba sesuaikan pencarian atau filter tipe pelanggan.</p>
          </div>

          <!-- Pagination -->
          <div v-if="totalPages > 1" class="p-4 border-t border-outline flex justify-center">
            <AppPagination
              :current-page="currentPage"
              :total-items="total"
              :items-per-page="itemsPerPage"
              @change="page => currentPage = page"
            />
          </div>
        </div>
      </div>

      <!-- Right Column: Selected Customer Detail Panel -->
      <div v-if="selectedCustomer" class="bg-surface-container-lowest border border-outline rounded-lg p-6 shadow-subtle space-y-6">
        <!-- Customer Profile Header -->
        <div class="flex items-center gap-4 border-b border-outline pb-4">
          <div class="w-12 h-12 rounded-full bg-primary text-on-primary font-bold text-lg flex items-center justify-center flex-shrink-0">
            {{ getAvatarInitials(selectedCustomer.name) }}
          </div>
          <div>
            <h2 class="font-bold text-base text-on-surface">{{ selectedCustomer.name }}</h2>
            <span class="text-xs text-on-surface-variant font-mono">{{ selectedCustomer.customerType || selectedCustomer.type || 'Retail' }}</span>
          </div>
        </div>

        <!-- Contact & Address Info -->
        <div class="space-y-3 text-xs">
          <div>
            <span class="text-on-surface-variant font-mono uppercase text-[10px]">Kontak</span>
            <p class="font-mono text-on-surface font-bold mt-0.5 flex items-center gap-1.5">
              <Phone class="w-3.5 h-3.5 text-primary" />
              <span>{{ selectedCustomer.phone }}</span>
            </p>
            <p class="text-on-surface-variant font-mono mt-0.5 flex items-center gap-1.5">
              <Mail class="w-3.5 h-3.5 text-on-surface-variant" />
              <span>{{ selectedCustomer.email }}</span>
            </p>
          </div>

          <div>
            <span class="text-on-surface-variant font-mono uppercase text-[10px]">Alamat Utama</span>
            <p class="text-on-surface leading-relaxed mt-0.5 flex items-start gap-1.5">
              <MapPin class="w-3.5 h-3.5 text-primary mt-0.5 flex-shrink-0" />
              <span>{{ getCustomerAddress(selectedCustomer) }}</span>
            </p>
          </div>
        </div>

        <!-- Riwayat Pesanan Timeline List -->
        <div class="border-t border-outline pt-4 space-y-3">
          <div class="flex items-center justify-between">
            <h3 class="font-bold text-xs uppercase tracking-wider text-on-surface">Riwayat Pesanan</h3>
            <span class="text-xs font-mono text-on-surface-variant">{{ getCustomerOrders(selectedCustomer).length }} Transaksi</span>
          </div>

          <div class="space-y-2">
            <div
              v-for="h in getCustomerOrders(selectedCustomer)"
              :key="h.id || h.orderNumber"
              class="p-3 bg-surface-container-low rounded-md border border-outline-variant/60 flex items-center justify-between text-xs"
            >
              <div>
                <span class="font-mono font-bold text-primary">{{ h.orderNumber }}</span>
                <span class="text-[10px] text-on-surface-variant block font-mono">{{ h.date || h.createdAt || '-' }}</span>
              </div>
              <div class="text-right">
                <span class="font-mono-price font-bold text-on-surface block text-xs">{{ formatRupiah(h.total || 0) }}</span>
                <StatusPill :status="h.status" />
              </div>
            </div>
          </div>

          <NuxtLink to="/rahasia-admin/orders" class="text-xs font-bold text-primary hover:underline block text-center pt-2">
            Lihat Semua Pesanan Toko &rarr;
          </NuxtLink>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted } from 'vue'
import { fetchCustomers } from '~/services/api'
import { formatRupiah } from '~/utils/pricing'
import AppSkeleton from '~/components/ui/AppSkeleton.vue'
import StatusPill from '~/components/ui/StatusPill.vue'
import AppPagination from '~/components/ui/AppPagination.vue'
import type { CustomerData } from '~/types'
import { Search, Phone, Mail, MapPin } from 'lucide-vue-next'

definePageMeta({ layout: 'admin' })

const customerList = ref<CustomerData[]>([])
const selectedCustomer = ref<CustomerData | null>(null)
const searchQuery = ref('')
const typeFilter = ref('')
const isLoading = ref(true)
const currentPage = ref(1)
const itemsPerPage = 10
const total = ref(0)

async function loadData() {
  isLoading.value = true
  try {
    const res = await fetchCustomers(searchQuery.value, typeFilter.value, currentPage.value, itemsPerPage)
    customerList.value = res.data
    total.value = res.meta?.total || res.data.length
    if (res.data.length > 0 && !selectedCustomer.value) {
      selectedCustomer.value = res.data[0] || null
    }
  } finally {
    isLoading.value = false
  }
}

onMounted(() => {
  loadData()
})

watch([searchQuery, typeFilter, currentPage], () => {
  loadData()
})

const paginatedCustomers = computed(() => customerList.value)
const totalPages = computed(() => Math.ceil(total.value / itemsPerPage))

function getAvatarInitials(name?: string): string {
  if (!name) return 'SR'
  const parts = name.trim().split(/\s+/)
  const first = parts[0]
  const second = parts[1]
  if (first && second && first[0] && second[0]) {
    return (first[0] + second[0]).toUpperCase()
  }
  return name.slice(0, 2).toUpperCase()
}

function getJoinedDate(dateStr?: string): string {
  if (!dateStr) return '-'
  try {
    const d = new Date(dateStr)
    return d.toLocaleDateString('id-ID', { day: 'numeric', month: 'short', year: 'numeric' })
  } catch {
    return dateStr
  }
}

function getCustomerAddress(cust?: CustomerData | null): string {
  if (!cust) return '-'
  if (cust.address) return cust.address
  if (cust.addresses && cust.addresses.length > 0) {
    const a = cust.addresses[0]
    if (a) {
      return [a.addressLine, a.city, a.province, a.postalCode].filter(Boolean).join(', ')
    }
  }
  return '-'
}

function getCustomerOrders(cust?: CustomerData | null): any[] {
  if (!cust) return []
  if (cust.orderHistory && cust.orderHistory.length > 0) return cust.orderHistory
  if (cust.orders && cust.orders.length > 0) {
    return cust.orders.map(o => ({
      id: o.id,
      orderNumber: o.orderNumber,
      date: getJoinedDate(o.createdAt),
      total: o.totalAmount || o.total || 0,
      status: o.status,
    }))
  }
  return []
}

useHead({ title: 'Admin Pelanggan — Saputra Rajut' })
</script>

