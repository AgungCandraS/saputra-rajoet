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
                  <td class="p-3.5 text-right font-mono-price font-bold text-primary">
                    {{ formatRupiah(cust.totalSpent || cust.totalSpend || 0) }}
                  </td>
                  <td class="p-3.5 text-right" @click.stop="selectedCustomer = cust">
                    <button type="button" class="text-xs text-primary font-bold hover:underline cursor-pointer">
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
            <p class="text-xs">Coba sesuaikan kata kunci pencarian nama atau nomor kontak pembeli.</p>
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

      <!-- Right Column: Detail Panel for Selected Customer -->
      <div class="space-y-6">
        <div v-if="selectedCustomer" class="bg-surface-container-lowest border border-outline rounded-lg p-6 shadow-subtle space-y-5 animate-fade-in">
          <div class="flex items-center gap-3 border-b border-outline pb-4">
            <div class="w-12 h-12 rounded-full bg-primary text-on-primary font-display font-bold text-lg flex items-center justify-center shadow-subtle">
              {{ getAvatarInitials(selectedCustomer.name) }}
            </div>
            <div>
              <h2 class="font-display font-bold text-base text-primary">{{ selectedCustomer.name }}</h2>
              <span class="text-xs text-on-surface-variant font-mono">{{ selectedCustomer.customerType || selectedCustomer.type || 'Pelanggan Retail' }}</span>
            </div>
          </div>

          <div class="space-y-3 text-xs">
            <div>
              <span class="text-on-surface-variant uppercase font-mono text-[10px]">Nomor WhatsApp</span>
              <p class="font-mono font-bold text-on-surface mt-0.5">{{ selectedCustomer.phone }}</p>
            </div>

            <div>
              <span class="text-on-surface-variant uppercase font-mono text-[10px]">Alamat Email</span>
              <p class="font-mono text-on-surface mt-0.5">{{ selectedCustomer.email || '-' }}</p>
            </div>

            <div>
              <span class="text-on-surface-variant uppercase font-mono text-[10px]">Kota / Domisili</span>
              <p class="text-on-surface font-semibold mt-0.5">{{ selectedCustomer.city || selectedCustomer.addresses?.[0]?.city || '-' }}</p>
            </div>

            <div>
              <span class="text-on-surface-variant uppercase font-mono text-[10px]">Alamat Pengiriman Utama</span>
              <p class="text-on-surface leading-relaxed mt-0.5 bg-surface-container-low p-2.5 rounded border border-outline-variant">
                {{ selectedCustomer.addresses?.[0]?.fullAddress || selectedCustomer.addresses?.[0]?.street || 'Alamat sesuai data transaksi pesanan.' }}
              </p>
            </div>
          </div>

          <div class="pt-3 border-t border-outline flex justify-between items-center font-mono">
            <div>
              <span class="text-[10px] text-on-surface-variant uppercase block">Total Transaksi</span>
              <span class="font-bold text-sm text-on-surface">{{ selectedCustomer.totalOrders || 0 }} Kali Belanja</span>
            </div>
            <div class="text-right">
              <span class="text-[10px] text-on-surface-variant uppercase block">Akumulasi Belanja</span>
              <span class="font-mono-price font-bold text-base text-primary">{{ formatRupiah(selectedCustomer.totalSpent || selectedCustomer.totalSpend || 0) }}</span>
            </div>
          </div>

          <NuxtLink to="/admin/orders" class="text-xs font-bold text-primary hover:underline block text-center pt-2">
            Lihat Histori Pesanan Pelanggan Ini &rarr;
          </NuxtLink>
        </div>

        <div v-else class="bg-surface-container-lowest border border-outline rounded-lg p-8 text-center text-on-surface-variant shadow-subtle space-y-2">
          <User class="w-8 h-8 mx-auto text-on-surface-variant/50 mb-1" />
          <p class="font-bold text-xs text-on-surface">Pilih Pelanggan</p>
          <p class="text-[11px]">Klik salah satu baris di tabel sebelah kiri untuk melihat ringkasan profil lengkap.</p>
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
import AppPagination from '~/components/ui/AppPagination.vue'
import type { CustomerData } from '~/types'
import { Search, User } from 'lucide-vue-next'

definePageMeta({ layout: 'admin' })

const customers = ref<CustomerData[]>([])
const selectedCustomer = ref<CustomerData | null>(null)
const isLoading = ref(true)
const total = ref(0)
const searchQuery = ref('')
const typeFilter = ref('')
const currentPage = ref(1)
const itemsPerPage = 10

async function loadCustomerData() {
  isLoading.value = true
  try {
    const res = await fetchCustomers(searchQuery.value, typeFilter.value, currentPage.value, itemsPerPage)
    customers.value = res.data || []
    total.value = res.meta?.total || customers.value.length
    if (customers.value.length > 0 && !selectedCustomer.value) {
      selectedCustomer.value = customers.value[0] || null
    }
  } catch (e) {
    console.error('Failed to load customers:', e)
  } finally {
    isLoading.value = false
  }
}

onMounted(() => {
  loadCustomerData()
})

watch([searchQuery, typeFilter, currentPage], () => {
  loadCustomerData()
})

const paginatedCustomers = computed(() => customers.value)
const totalPages = computed(() => Math.ceil(total.value / itemsPerPage) || 1)

function getAvatarInitials(name?: string) {
  if (!name) return 'SR'
  const parts = name.trim().split(' ')
  if (parts.length >= 2 && parts[0] && parts[1]) {
    return ((parts[0][0] || '') + (parts[1][0] || '')).toUpperCase()
  }
  return name.slice(0, 2).toUpperCase()
}

function getJoinedDate(dateStr?: string | Date) {
  if (!dateStr) return '-'
  try {
    return new Date(dateStr).toLocaleDateString('id-ID', { month: 'short', year: 'numeric' })
  } catch {
    return String(dateStr)
  }
}

useHead({ title: 'Admin Pelanggan — Saputra Rajut' })
</script>
