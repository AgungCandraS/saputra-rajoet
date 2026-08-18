<template>
  <div class="bg-surface min-h-screen">
    <div class="max-w-[1280px] mx-auto px-4 md:px-8 py-12 md:py-16">
      <!-- Page header -->
      <div class="max-w-2xl mx-auto text-center mb-10">
        <nav class="flex items-center justify-center gap-2 font-body text-xs text-on-surface-variant mb-3" aria-label="Breadcrumb">
          <NuxtLink to="/" class="hover:text-primary transition-colors">Beranda</NuxtLink>
          <span aria-hidden="true">&rarr;</span>
          <span class="text-on-surface font-semibold">Lacak Pesanan</span>
        </nav>
        <h1 class="font-display font-bold text-3xl sm:text-4xl text-primary mb-3">Lacak Pesanan Anda</h1>
        <p class="font-body text-xs sm:text-sm text-on-surface-variant max-w-md mx-auto">
          Masukkan nomor invoice pesanan dan email atau nomor WhatsApp untuk memantau status pengiriman secara real-time.
        </p>
      </div>

      <!-- Search card -->
      <div class="max-w-lg mx-auto mb-10">
        <div class="bg-surface-container-lowest rounded-lg border border-outline p-6 shadow-subtle">
          <form @submit.prevent="handleSearch" class="space-y-4">
            <div>
              <label for="order-number" class="block font-body text-xs font-bold text-on-surface uppercase tracking-wider mb-1.5">Nomor Pesanan *</label>
              <input
                id="order-number"
                v-model="orderNumber"
                type="text"
                placeholder="Contoh: SR-2024-00142"
                class="input-field bg-surface-container-low font-mono uppercase"
                :class="{ 'border-error': searchError }"
              />
            </div>
            <div>
              <label for="email-wa" class="block font-body text-xs font-bold text-on-surface uppercase tracking-wider mb-1.5">Email atau WhatsApp *</label>
              <input
                id="email-wa"
                v-model="emailOrWa"
                type="text"
                placeholder="dewi@email.com atau 081234567890"
                class="input-field bg-surface-container-low"
                :class="{ 'border-error': searchError }"
              />
            </div>
            <AppButton variant="primary" full-width class="w-full" size="md" :loading="isLoading">
              <template #icon-left>
                <Search class="w-4 h-4 mr-1.5" />
              </template>
              Lacak Pesanan Sekarang
            </AppButton>

            <!-- Quick demo hint -->
            <p class="font-body text-[11px] text-on-surface-variant text-center pt-1">
              Demo: gunakan
              <button type="button" class="text-primary font-bold underline cursor-pointer" @click="fillDemo">SR-2024-00142 + dewi.rahayu@email.com</button>
            </p>
          </form>
        </div>
      </div>

      <!-- Error state -->
      <div v-if="searched && error && !isLoading" class="max-w-lg mx-auto mb-8 animate-fade-in">
        <div class="bg-error-subtle border border-error/30 text-error rounded-lg p-4 text-center text-xs sm:text-sm font-medium">
          {{ error }}
        </div>
      </div>

      <!-- Loading skeleton -->
      <div v-if="isLoading" class="max-w-2xl mx-auto space-y-4">
        <AppSkeleton height="120px" className="w-full rounded-lg" />
        <AppSkeleton height="180px" className="w-full rounded-lg" />
      </div>

      <!-- Results -->
      <div v-if="order && !isLoading" class="max-w-2xl mx-auto space-y-6 animate-fade-in">
        <!-- Order summary card -->
        <div class="bg-surface-container-lowest rounded-lg border border-outline p-6 shadow-subtle space-y-6">
          <div class="flex flex-col sm:flex-row sm:items-start justify-between gap-4 border-b border-outline-variant pb-4">
            <div>
              <p class="font-body text-xs text-on-surface-variant mb-0.5">Nomor Pesanan</p>
              <p class="font-display font-bold text-xl text-primary font-mono">{{ order.orderNumber }}</p>
              <p class="font-body text-xs text-on-surface-variant mt-1">Pemesan: <strong class="text-on-surface">{{ order.customerName }}</strong></p>
            </div>
            <StatusPill :status="order.status" />
          </div>

          <!-- Progress tracker -->
          <div class="relative pt-2 pb-4">
            <div class="flex justify-between items-start relative">
              <!-- Background line -->
              <div class="absolute top-4 left-4 right-4 h-0.5 bg-outline" aria-hidden="true" />
              <!-- Fill line -->
              <div
                class="absolute top-4 left-4 h-0.5 bg-primary transition-all duration-700 ease-out"
                :style="{ width: progressWidth }"
                aria-hidden="true"
              />

              <div
                v-for="(step, idx) in orderStatuses"
                :key="step.key"
                class="flex flex-col items-center gap-2 relative z-10"
                :style="{ width: '25%' }"
              >
                <div
                  class="w-8 h-8 rounded-full border-2 flex items-center justify-center transition-all duration-300 text-xs font-bold"
                  :class="isStepCompleted(idx)
                    ? 'bg-primary border-primary text-on-primary'
                    : isStepActive(idx)
                      ? 'bg-surface border-primary text-primary font-bold shadow-subtle'
                      : 'bg-surface-container-low border-outline text-on-surface-variant'"
                >
                  <Check v-if="isStepCompleted(idx)" class="w-4 h-4" />
                  <span v-else>{{ idx + 1 }}</span>
                </div>
                <span class="font-body text-[10px] sm:text-xs text-center font-medium" :class="isStepCompleted(idx) || isStepActive(idx) ? 'text-primary font-bold' : 'text-on-surface-variant'">
                  {{ step.label }}
                </span>
              </div>
            </div>
          </div>
        </div>

        <!-- Courier info -->
        <div class="bg-surface-container-lowest rounded-lg border border-outline p-5 shadow-subtle">
          <div class="grid grid-cols-1 sm:grid-cols-3 gap-4 text-xs">
            <div>
              <p class="text-on-surface-variant mb-1 font-semibold">Kurir Pengiriman</p>
              <div class="flex items-center gap-2">
                <CourierBrandLogo :name="order.courier" size="xs" />
                <span class="font-bold text-on-surface text-xs">{{ order.courier }}</span>
              </div>
            </div>
            <div>
              <p class="text-on-surface-variant mb-1 font-semibold">Nomor Resi</p>
              <p class="font-mono font-bold text-primary">{{ order.resiNumber }}</p>
            </div>
            <div>
              <p class="text-on-surface-variant mb-1 font-semibold">Estimasi Tiba</p>
              <p class="font-semibold text-on-surface">{{ order.estimatedArrival }}</p>
            </div>
          </div>
        </div>

        <!-- Status timeline -->
        <div class="bg-surface-container-lowest rounded-lg border border-outline p-6 shadow-subtle">
          <h2 class="font-display font-bold text-base text-primary mb-4 border-b border-outline-variant pb-2">Riwayat Pengiriman</h2>
          <div class="space-y-4">
            <div
              v-for="(history, idx) in [...order.statusHistory].reverse()"
              :key="idx"
              class="flex gap-3 text-xs"
            >
              <div class="flex flex-col items-center flex-shrink-0">
                <div
                  class="w-2.5 h-2.5 rounded-full mt-1 flex-shrink-0"
                  :class="idx === 0 ? 'bg-primary' : 'bg-outline'"
                />
                <div v-if="idx < order.statusHistory.length - 1" class="w-px flex-1 bg-outline mt-1 mb-1 min-h-[24px]" />
              </div>
              <div class="pb-2 min-w-0">
                <p class="font-bold text-on-surface capitalize">{{ history.status }}</p>
                <p class="text-on-surface-variant leading-relaxed mt-0.5">{{ history.note }}</p>
                <p class="text-[10px] text-on-surface-variant/70 font-mono mt-1">
                  {{ new Date(history.occurredAt).toLocaleDateString('id-ID', { day: 'numeric', month: 'short', year: 'numeric', hour: '2-digit', minute: '2-digit' }) }}
                </p>
              </div>
            </div>
          </div>
        </div>

        <!-- Order items -->
        <div class="bg-surface-container-lowest rounded-lg border border-outline p-6 shadow-subtle">
          <h2 class="font-display font-bold text-base text-primary mb-3 border-b border-outline-variant pb-2">Item dalam Pesanan</h2>
          <div class="divide-y divide-outline-variant/40">
            <div
              v-for="item in order.items"
              :key="`${item.productId}-${item.size}`"
              class="flex items-center justify-between py-3 text-xs"
            >
              <div>
                <p class="font-bold text-on-surface">{{ item.title }}</p>
                <p class="text-on-surface-variant font-mono text-[11px]">Ukuran: {{ item.size }} &times; {{ item.qty }} pcs</p>
              </div>
              <p class="font-mono-price font-bold text-primary text-sm">Rp {{ (item.price * item.qty).toLocaleString('id-ID') }}</p>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, nextTick } from 'vue'
import { useRoute } from 'vue-router'
import { useOrders } from '~/composables/useOrders'
import StatusPill from '~/components/ui/StatusPill.vue'
import AppSkeleton from '~/components/ui/AppSkeleton.vue'
import CourierBrandLogo from '~/components/ui/CourierBrandLogo.vue'
import { Search, Truck, Check } from 'lucide-vue-next'

useSeoMeta({
  title: 'Lacak Pesanan — Saputra Rajut',
  description: 'Lacak status pengiriman pesanan Anda di Saputra Rajut secara online dengan memasukkan nomor pesanan dan kontak.',
})

const route = useRoute()
const { order, isLoading, error, searched, orderStatuses, getStatusIndex, search } = useOrders()
const orderNumber = ref('')
const emailOrWa = ref('')
const searchError = ref(false)
const progressWidth = ref('0%')

onMounted(() => {
  if (route.query.orderNo) {
    orderNumber.value = route.query.orderNo as string
  }
  if (route.query.contact) {
    emailOrWa.value = route.query.contact as string
  }
  if (orderNumber.value && emailOrWa.value) {
    handleSearch()
  }
})

function fillDemo() {
  orderNumber.value = 'SR-2024-00142'
  emailOrWa.value = 'dewi.rahayu@email.com'
}

async function handleSearch() {
  if (!orderNumber.value || !emailOrWa.value) {
    searchError.value = true
    return
  }
  searchError.value = false
  await search(orderNumber.value, emailOrWa.value)

  if (order.value) {
    nextTick(() => {
      const idx = getStatusIndex(order.value!.status)
      const pct = idx === 0 ? 0 : idx === 1 ? 33 : idx === 2 ? 66 : 100
      setTimeout(() => {
        progressWidth.value = `${pct}%`
      }, 200)
    })
  }
}

function isStepCompleted(idx: number): boolean {
  if (!order.value) return false
  return idx < getStatusIndex(order.value.status)
}

function isStepActive(idx: number): boolean {
  if (!order.value) return false
  return idx === getStatusIndex(order.value.status)
}
</script>

<style scoped>
/* Scoped styles for lacak pesanan */
</style>
