<template>
  <div class="py-8 md:py-12 max-w-[1280px] mx-auto px-4 md:px-8 space-y-16">
    <!-- Header Title -->
    <div class="text-center max-w-2xl mx-auto space-y-3">
      <span class="px-3 py-1 bg-secondary-subtle text-secondary border border-secondary/20 text-xs font-mono font-bold uppercase tracking-widest rounded-full">
        Program Kemitraan B2B &amp; Reseller
      </span>
      <h1 class="font-display font-extrabold text-3xl sm:text-4xl md:text-5xl text-primary">
        Paket Grosir &amp; Custom Builder
      </h1>
      <p class="text-xs sm:text-sm md:text-base text-on-surface-variant leading-relaxed max-w-xl mx-auto">
        Pilih tier paket grosir Anda, lalu tentukan kombinasi model, warna, dan ukuran sesuai kebutuhan stok toko Anda dengan diskon bertingkat.
      </p>
    </div>

    <!-- Section 1: Three Package-Tier Cards Side-by-Side -->
    <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
      <div
        v-for="tier in wholesaleTiers"
        :key="tier.id"
        :class="[
          'relative rounded-lg p-6 border transition-all duration-300 cursor-pointer flex flex-col justify-between card-hover-lift',
          selectedTier.id === tier.id
            ? 'bg-surface-container-lowest border-primary shadow-ambient ring-2 ring-primary scale-[1.02]'
            : 'bg-surface-container-low border-outline hover:border-primary/50'
        ]"
        @click="selectTier(tier)"
      >
        <!-- Badge for Most Popular -->
        <div v-if="tier.isPopular" class="absolute -top-3 left-1/2 -translate-x-1/2 z-10">
          <span class="px-3 py-0.5 bg-secondary text-on-secondary text-[10px] font-mono font-bold uppercase tracking-wider rounded-full shadow-subtle">
            PALING LARIS
          </span>
        </div>

        <div>
          <div class="flex items-center justify-between mb-3">
            <h3 class="font-display font-bold text-xl text-primary">{{ tier.name }}</h3>
            <span class="text-xs font-mono text-secondary font-bold">Hemat {{ tier.discountVsRetailPercent || tier.discountPct || 0 }}%</span>
          </div>

          <div class="space-y-1 mb-4 pb-4 border-b border-outline-variant">
            <div class="flex items-baseline gap-2">
              <span class="font-mono-price text-2xl text-on-surface font-bold">{{ formatRupiah(tier.pricePerPcs || tier.pricePerUnit || 0) }}</span>
              <span class="text-xs text-on-surface-variant font-mono">/ pcs</span>
            </div>
            <p class="text-xs text-on-surface-variant">
              Total Paket: <strong class="font-mono text-primary font-bold">{{ formatRupiah((tier.pricePerPcs || tier.pricePerUnit || 0) * tier.minQty) }}</strong>
            </p>
          </div>

          <ul class="text-xs text-on-surface-variant space-y-2.5 mb-6">
            <li class="flex items-center gap-2">
              <Check class="w-4 h-4 text-primary shrink-0" />
              <span>Bebas Mix &amp; Match semua model katalog</span>
            </li>
            <li class="flex items-center gap-2">
              <Check class="w-4 h-4 text-primary shrink-0" />
              <span>Bebas pilih warna &amp; ukuran per pcs</span>
            </li>
            <li class="flex items-center gap-2">
              <Check class="w-4 h-4 text-primary shrink-0" />
              <span>Prioritas produksi 3–5 hari kerja</span>
            </li>
          </ul>
        </div>

        <AppButton
          :variant="selectedTier.id === tier.id ? 'primary' : 'outline'"
          size="sm"
          block
        >
          {{ selectedTier.id === tier.id ? '✓ Tier Terpilih' : 'Pilih Tier Ini' }}
        </AppButton>
      </div>
    </div>

    <!-- Section 2: Custom Package Builder -->
    <div class="bg-surface-container-lowest border border-outline rounded-lg p-6 md:p-8 shadow-ambient space-y-6">
      <div class="flex flex-col md:flex-row md:items-center justify-between gap-4 border-b border-outline pb-6">
        <div>
          <span class="text-xs font-mono font-bold text-secondary uppercase tracking-widest">Kustomisasi Paket</span>
          <h2 class="font-display font-bold text-2xl text-primary">Custom Package Builder</h2>
          <p class="text-xs text-on-surface-variant mt-1">
            Tier Terpilih: <strong class="text-primary">{{ selectedTier.name }}</strong> (Harga Grosir: <span class="font-mono text-secondary font-bold">{{ formatRupiah(selectedTier.pricePerPcs || selectedTier.pricePerUnit || 0) }} / pcs</span>)
          </p>
        </div>

        <!-- Live Progress Bar & Summary Panel -->
        <div class="bg-surface-container-low border border-outline p-4 rounded-lg min-w-[280px]">
          <div class="flex items-center justify-between text-xs font-bold font-mono mb-2">
            <span>{{ totalPcsInBuilder }} / {{ selectedTier.minQty }} pcs terpilih</span>
            <span :class="remainingPcs === 0 ? 'text-success' : 'text-secondary'">
              {{ remainingPcs === 0 ? '✓ Kuota Terpenuhi' : `Sisa ${remainingPcs} pcs` }}
            </span>
          </div>

          <!-- Progress Bar -->
          <div class="w-full bg-surface-container-highest h-2.5 rounded-full overflow-hidden mb-3">
            <div
              class="bg-primary h-full transition-all duration-300 rounded-full"
              :style="{ width: `${progressPercentage}%` }"
            />
          </div>

          <div class="flex items-center justify-between text-xs font-mono">
            <span class="text-on-surface-variant">Estimasi Total:</span>
            <span class="font-mono-price font-bold text-base text-primary">{{ formatRupiah(calculatedSubtotal) }}</span>
          </div>
        </div>
      </div>

      <!-- Builder Rows Table / List -->
      <div class="space-y-4">
        <div class="hidden md:grid grid-cols-12 gap-3 text-xs font-bold uppercase tracking-wider text-on-surface-variant border-b border-outline pb-2">
          <div class="col-span-4">Model Produk</div>
          <div class="col-span-3">Warna</div>
          <div class="col-span-2">Ukuran</div>
          <div class="col-span-2 text-center">Jumlah (pcs)</div>
          <div class="col-span-1 text-right">Aksi</div>
        </div>

        <div
          v-for="(row, idx) in builderRows"
          :key="idx"
          class="grid grid-cols-1 md:grid-cols-12 gap-3 items-center bg-surface-container-low/60 p-3.5 rounded-lg border border-outline-variant"
        >
          <!-- 1. Model Dropdown -->
          <div class="col-span-4 space-y-1">
            <label class="text-[10px] font-bold uppercase text-on-surface-variant md:hidden">Model Produk</label>
            <select
              v-model="row.productId"
              class="input-field text-xs bg-surface-container-lowest"
              @change="onModelChange(row)"
            >
              <option v-for="p in availableProducts" :key="p.id" :value="p.id">
                {{ p.title }} (Retail: {{ formatRupiah(p.price) }})
              </option>
            </select>
          </div>

          <!-- 2. Warna Dropdown / Picker -->
          <div class="col-span-3 space-y-1">
            <label class="text-[10px] font-bold uppercase text-on-surface-variant md:hidden">Warna</label>
            <select v-model="row.color" class="input-field text-xs bg-surface-container-lowest">
              <option v-for="c in colorOptions" :key="c" :value="c">{{ c }}</option>
            </select>
          </div>

          <!-- 3. Ukuran Buttons / Dropdown -->
          <div class="col-span-2 space-y-1">
            <label class="text-[10px] font-bold uppercase text-on-surface-variant md:hidden">Ukuran</label>
            <select v-model="row.size" class="input-field text-xs bg-surface-container-lowest">
              <option v-for="s in sizeOptions" :key="s" :value="s">{{ s }}</option>
            </select>
          </div>

          <!-- 4. Jumlah Stepper + Applied Wholesale Price Display -->
          <div class="col-span-2 space-y-1 text-center">
            <label class="text-[10px] font-bold uppercase text-on-surface-variant md:hidden">Jumlah (pcs)</label>
            <div class="flex items-center justify-center border border-outline rounded-md bg-surface-container-lowest max-w-[120px] mx-auto overflow-hidden">
              <button type="button" class="px-2.5 py-1 text-xs text-on-surface-variant hover:bg-surface-container cursor-pointer" :disabled="row.qty <= 1" @click="row.qty--">-</button>
              <input v-model.number="row.qty" type="number" min="1" class="w-10 text-center text-xs font-mono font-bold border-none focus:outline-none bg-transparent" />
              <button type="button" class="px-2.5 py-1 text-xs text-on-surface-variant hover:bg-surface-container cursor-pointer" @click="row.qty++">+</button>
            </div>
            <span class="text-[10px] font-mono-price text-secondary font-bold inline-block mt-0.5">
              {{ formatRupiah(selectedTier.pricePerPcs || selectedTier.pricePerUnit || 0) }}/pcs
            </span>
          </div>

          <!-- Remove Row Action -->
          <div class="col-span-1 text-right">
            <button
              type="button"
              class="p-2 text-error hover:bg-error-subtle rounded-md transition-colors cursor-pointer"
              title="Hapus Baris"
              :disabled="builderRows.length <= 1"
              @click="removeRow(idx)"
            >
              <Trash2 class="w-4 h-4" />
            </button>
          </div>
        </div>
      </div>

      <!-- Add Row & Primary Action Buttons -->
      <div class="flex flex-col sm:flex-row items-center justify-between gap-4 pt-4 border-t border-outline">
        <button
          type="button"
          class="text-xs font-bold text-primary hover:underline flex items-center gap-1.5 cursor-pointer"
          @click="addRow"
        >
          <span class="w-5 h-5 rounded-full bg-primary text-on-primary flex items-center justify-center font-bold text-xs">+</span>
          <span>Tambah Baris Kombinasi</span>
        </button>

        <div class="flex items-center gap-3 w-full sm:w-auto">
          <AppButton variant="outline" size="md" @click="saveToCart">
            <template #icon-left>
              <ShoppingBag class="w-4 h-4 mr-1.5" />
            </template>
            + Tambah ke Keranjang
          </AppButton>
          <a
            :href="whatsappOrderUrl"
            target="_blank"
            rel="noopener"
            class="flex items-center justify-center gap-2 py-2.5 px-6 bg-primary text-on-primary font-semibold rounded-md hover:bg-primary-container transition-colors text-xs sm:text-sm shadow-subtle flex-1 sm:flex-initial"
          >
            <BrandIcons name="whatsapp" size="sm" />
            <span>Pesan via WhatsApp</span>
          </a>
        </div>
      </div>
    </div>

    <!-- Section 3: Ketentuan Grosir -->
    <div class="space-y-8 border-t border-outline pt-12">
      <div class="text-center max-w-xl mx-auto">
        <h2 class="font-display font-bold text-2xl sm:text-3xl text-primary">Ketentuan &amp; Alur Pemesanan Grosir</h2>
        <p class="text-xs sm:text-sm text-on-surface-variant mt-1">Langkah mudah bermitra bersama Saputra Rajut.</p>
      </div>

      <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
        <div class="bg-surface-container-low p-6 rounded-lg border border-outline space-y-3 shadow-subtle">
          <div class="w-8 h-8 rounded-full bg-primary text-on-primary font-bold text-sm flex items-center justify-center">
            1
          </div>
          <h3 class="font-display font-bold text-base text-primary">Minimum Order Fleksibel</h3>
          <p class="text-xs text-on-surface-variant leading-relaxed">
            Minimum pemesanan grosir dimulai dari 1 Lusin (12 pcs) dengan kebebasan mencampur berbagai model pakaian, warna, dan ukuran dalam satu paket order.
          </p>
        </div>

        <div class="bg-surface-container-low p-6 rounded-lg border border-outline space-y-3 shadow-subtle">
          <div class="w-8 h-8 rounded-full bg-primary text-on-primary font-bold text-sm flex items-center justify-center">
            2
          </div>
          <h3 class="font-display font-bold text-base text-primary">Sistem Pembayaran DP 50%</h3>
          <p class="text-xs text-on-surface-variant leading-relaxed">
            Sistem pembayaran DP 50% saat konfirmasi pesanan untuk memulai penyiapan stok/produksi, dan pelunasan 50% dilakukan saat pesanan siap dikirimkan.
          </p>
        </div>

        <div class="bg-surface-container-low p-6 rounded-lg border border-outline space-y-3 shadow-subtle">
          <div class="w-8 h-8 rounded-full bg-primary text-on-primary font-bold text-sm flex items-center justify-center">
            3
          </div>
          <h3 class="font-display font-bold text-base text-primary">Kecepatan Produksi &amp; Ekspedisi</h3>
          <p class="text-xs text-on-surface-variant leading-relaxed">
            Untuk produk ready stock dikirimkan 1x24 jam. Untuk kuota partai besar, masa pengerjaan rajut 3–7 hari kerja dengan opsi kargo hemat (JTR, SiCepat Gokil, Indah Cargo).
          </p>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { fetchProducts, fetchWholesaleTiers } from '~/services/api'
import { useCartStore } from '~/stores/cart'
import { useToast } from '~/composables/useToast'
import { formatRupiah, DEFAULT_WHOLESALE_TIERS } from '~/utils/pricing'
import type { Product, WholesaleTier } from '~/types'
import { Check, Trash2, ShoppingBag } from 'lucide-vue-next'
import BrandIcons from '~/components/ui/BrandIcons.vue'

const cartStore = useCartStore()
const toast = useToast()

const wholesaleTiers = ref<WholesaleTier[]>(DEFAULT_WHOLESALE_TIERS)
const selectedTier = ref<WholesaleTier>(wholesaleTiers.value[1] || DEFAULT_WHOLESALE_TIERS[1]!)
const availableProducts = ref<Product[]>([])

const colorOptions = ['Krem Gading', 'Cokelat Kayu', 'Hijau Lumut', 'Abu Terang', 'Hitam Warm', 'Terracotta']
const sizeOptions = ['S', 'M', 'L', 'XL', 'All Size']

interface BuilderRow {
  productId: string
  productTitle: string
  color: string
  size: string
  qty: number
}

const builderRows = ref<BuilderRow[]>([
  { productId: 'prod-001', productTitle: 'Sweater Rajut Oversized "Archipelago"', color: 'Krem Gading', size: 'M', qty: 12 },
  { productId: 'prod-002', productTitle: 'Cardigan Rajut Cable Knit "Bandung"', color: 'Cokelat Kayu', size: 'L', qty: 12 },
])

onMounted(async () => {
  const [tierRes, prodRes] = await Promise.all([
    fetchWholesaleTiers(),
    fetchProducts({ limit: 50 }),
  ])
  if (tierRes && tierRes.length > 0) {
    const validTiers = tierRes.filter(t => (t.pricePerPcs || t.pricePerUnit || 0) > 0)
    if (validTiers.length > 0) {
      wholesaleTiers.value = validTiers
      selectedTier.value = validTiers[1] || validTiers[0]!
    }
  }
  if (prodRes && prodRes.data.length > 0) {
    availableProducts.value = prodRes.data
    if (builderRows.value.length > 0 && prodRes.data[0]) {
      builderRows.value[0]!.productId = prodRes.data[0].id
      builderRows.value[0]!.productTitle = prodRes.data[0].title
    }
  }
})

function selectTier(tier: WholesaleTier) {
  selectedTier.value = tier
}

function onModelChange(row: BuilderRow) {
  const p = availableProducts.value.find(item => item.id === row.productId)
  if (p) {
    row.productTitle = p.title
  }
}

function addRow() {
  const defaultProd = availableProducts.value[builderRows.value.length % (availableProducts.value.length || 1)] || { id: 'prod-001', title: 'Sweater Rajut' }
  builderRows.value.push({
    productId: defaultProd.id,
    productTitle: defaultProd.title,
    color: 'Krem Gading',
    size: 'M',
    qty: 6,
  })
}

function removeRow(idx: number) {
  if (builderRows.value.length > 1) {
    builderRows.value.splice(idx, 1)
  }
}

const totalPcsInBuilder = computed(() => {
  return builderRows.value.reduce((sum, r) => sum + r.qty, 0)
})

const remainingPcs = computed(() => {
  return Math.max(0, selectedTier.value.minQty - totalPcsInBuilder.value)
})

const progressPercentage = computed(() => {
  return Math.min(100, Math.round((totalPcsInBuilder.value / selectedTier.value.minQty) * 100))
})

const calculatedSubtotal = computed(() => {
  const unitPrice = selectedTier.value.pricePerPcs || selectedTier.value.pricePerUnit || 0
  return totalPcsInBuilder.value * unitPrice
})

function saveToCart() {
  const unitPrice = selectedTier.value.pricePerPcs || selectedTier.value.pricePerUnit || 0
  cartStore.addWholesalePackage({
    id: `pkg-${Date.now()}`,
    tierName: selectedTier.value.name,
    targetQty: selectedTier.value.minQty,
    pricePerPcs: unitPrice,
    rows: builderRows.value.map(r => ({
      productId: r.productId,
      productTitle: r.productTitle,
      color: r.color,
      size: r.size,
      qty: r.qty,
    })),
  })
  toast.success('Paket Grosir Kustom berhasil ditambahkan ke keranjang!', 'Grosir Ditambahkan')
}

const whatsappOrderUrl = computed(() => {
  let itemLines = builderRows.value.map((r, i) =>
    `${i + 1}. *${r.productTitle}* — ${r.color} (${r.size}) : ${r.qty} pcs`
  ).join('\n')

  const unitPrice = selectedTier.value.pricePerPcs || selectedTier.value.pricePerUnit || 0
  const text = `Halo Admin Saputra Rajut, saya ingin memesan *${selectedTier.value.name}*:\n\nRincian Kombinasi:\n${itemLines}\n\nTotal Kuantitas: ${totalPcsInBuilder.value} pcs\nHarga per pcs: ${formatRupiah(unitPrice)}\n*Estimasi Total: ${formatRupiah(calculatedSubtotal.value)}*\n\nMohon diproses untuk faktur pemesanan DP.`
  return `https://wa.me/6281234567890?text=${encodeURIComponent(text)}`
})

useHead({
  title: 'Paket Grosir & Custom Builder — Saputra Rajut',
  meta: [
    { name: 'description', content: 'Dapatkan diskon paket grosir bertingkat dengan custom builder pilihan model, warna, dan ukuran.' }
  ]
})
</script>
