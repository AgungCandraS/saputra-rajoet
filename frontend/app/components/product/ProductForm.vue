<template>
  <form @submit.prevent="handleSubmit" class="space-y-6 font-body">
    <div class="grid grid-cols-1 lg:grid-cols-12 gap-6 items-start">
      <!-- ─── LEFT COLUMN: PRODUCT SPECS & DETAILS (8 COLS) ───────────────── -->
      <div class="lg:col-span-8 space-y-6">
        <!-- 1. Informasi Utama Produk -->
        <div class="bg-surface-container-lowest border border-outline rounded-lg p-6 space-y-5 shadow-subtle">
          <div class="flex items-center justify-between border-b border-outline pb-3">
            <div class="flex items-center gap-2">
              <Package class="w-4 h-4 text-primary" />
              <h2 class="font-display font-bold text-base text-primary">Informasi Utama Produk</h2>
            </div>
            <span class="text-[11px] font-mono text-on-surface-variant font-bold">* Wajib diisi</span>
          </div>

          <div class="space-y-4">
            <div>
              <label for="form-title" class="block font-body text-xs font-bold text-on-surface mb-1.5">
                Nama Produk *
              </label>
              <input
                id="form-title"
                v-model="formData.title"
                type="text"
                class="input-field bg-surface-container-low"
                :class="{ 'border-error ring-1 ring-error': errors.title }"
                placeholder="Contoh: Sweater Rajut Turtleneck Pasirkoja"
                @input="handleTitleChange"
              />
              <p v-if="errors.title" class="text-error text-xs mt-1 font-bold">{{ errors.title }}</p>
            </div>

            <div class="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 gap-4">
              <div>
                <label for="form-sku" class="block font-body text-xs font-bold text-on-surface mb-1.5">
                  Kode SKU / Artikel *
                </label>
                <input
                  id="form-sku"
                  v-model="formData.sku"
                  type="text"
                  class="input-field font-mono text-xs bg-surface-container-low uppercase"
                  placeholder="SR-SWT-001"
                />
              </div>

              <div>
                <label for="form-category" class="block font-body text-xs font-bold text-on-surface mb-1.5">
                  Kategori *
                </label>
                <select
                  id="form-category"
                  v-model="formData.category"
                  class="input-field bg-surface-container-low cursor-pointer"
                >
                  <option value="baju">Baju &amp; Sweater</option>
                  <option value="celana">Celana Rajut</option>
                  <option value="rok">Rok Rajut</option>
                  <option value="aksesoris">Cardigan &amp; Aksesoris</option>
                </select>
              </div>

              <div>
                <label for="form-gauge" class="block font-body text-xs font-bold text-on-surface mb-1.5">
                  Kerapatan (Gauge) *
                </label>
                <select
                  id="form-gauge"
                  v-model="formData.gauge"
                  class="input-field bg-surface-container-low cursor-pointer font-mono"
                >
                  <option value="7gg">7 Gauge (Tebal &amp; Bervolume)</option>
                  <option value="10gg">10 Gauge (Sedang)</option>
                  <option value="12gg">12 Gauge (Standar Halus)</option>
                  <option value="14gg">14 Gauge (Sangat Halus &amp; Ringan)</option>
                </select>
              </div>
            </div>

            <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <div>
                <label for="form-color" class="block font-body text-xs font-bold text-on-surface mb-1.5">
                  Warna Utama *
                </label>
                <div class="flex items-center gap-2">
                  <input
                    id="form-color"
                    v-model="formData.color"
                    type="text"
                    class="input-field bg-surface-container-low flex-1"
                    placeholder="Contoh: Hijau Pinus / Terracotta"
                  />
                  <input
                    v-model="formData.colorHex"
                    type="color"
                    class="w-10 h-10 rounded border border-outline cursor-pointer bg-white p-0.5 shrink-0"
                    title="Pilih kode warna swatch"
                  />
                </div>
              </div>

              <div>
                <label for="form-weight" class="block font-body text-xs font-bold text-on-surface mb-1.5">
                  Estimasi Berat Pengiriman (gram)
                </label>
                <input
                  id="form-weight"
                  v-model.number="formData.weight"
                  type="number"
                  min="50"
                  step="50"
                  class="input-field font-mono bg-surface-container-low"
                  placeholder="300"
                />
              </div>
            </div>

            <div>
              <label for="form-description" class="block font-body text-xs font-bold text-on-surface mb-1.5">
                Deskripsi Produk *
              </label>
              <textarea
                id="form-description"
                v-model="formData.description"
                rows="4"
                class="input-field bg-surface-container-low h-auto py-2.5 resize-none leading-relaxed"
                :class="{ 'border-error ring-1 ring-error': errors.description }"
                placeholder="Jelaskan karakteristik bahan, keunggulan rajutan, dan kenyamanan saat dikenakan..."
              />
              <p v-if="errors.description" class="text-error text-xs mt-1 font-bold">{{ errors.description }}</p>
            </div>
          </div>
        </div>

        <!-- 2. Harga & Stok Gudang -->
        <div class="bg-surface-container-lowest border border-outline rounded-lg p-6 space-y-5 shadow-subtle">
          <div class="flex items-center gap-2 border-b border-outline pb-3">
            <Coins class="w-4 h-4 text-primary" />
            <h2 class="font-display font-bold text-base text-primary">Harga &amp; Stok Gudang</h2>
          </div>

          <div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
            <div>
              <label for="form-price" class="block font-body text-xs font-bold text-on-surface mb-1.5">
                Harga Jual Eceran (Rp) *
              </label>
              <input
                id="form-price"
                v-model.number="formData.price"
                type="number"
                min="0"
                step="1000"
                class="input-field font-mono font-bold text-primary bg-surface-container-low"
                :class="{ 'border-error ring-1 ring-error': errors.price }"
                placeholder="125000"
              />
              <p v-if="errors.price" class="text-error text-xs mt-1 font-bold">{{ errors.price }}</p>
            </div>

            <div>
              <label for="form-original-price" class="block font-body text-xs font-bold text-on-surface mb-1.5">
                Harga Coret / Normal (Rp)
              </label>
              <input
                id="form-original-price"
                v-model.number="formData.originalPrice"
                type="number"
                min="0"
                step="1000"
                class="input-field font-mono bg-surface-container-low"
                placeholder="145000"
              />
              <span class="text-[10px] text-on-surface-variant mt-1 block">Opsional untuk promo diskon eceran</span>
            </div>

            <div>
              <label for="form-total-stock" class="block font-body text-xs font-bold text-on-surface mb-1.5">
                Total Stok Tersedia (pcs) *
              </label>
              <input
                id="form-total-stock"
                v-model.number="formData.stock"
                type="number"
                min="0"
                class="input-field font-mono font-bold bg-surface-container-low"
                placeholder="50"
              />
            </div>
          </div>
        </div>

        <!-- 3. Matriks Ukuran & Stok per Varian -->
        <div class="bg-surface-container-lowest border border-outline rounded-lg p-6 space-y-4 shadow-subtle">
          <div class="flex items-center justify-between border-b border-outline pb-3">
            <div class="flex items-center gap-2">
              <Layers class="w-4 h-4 text-primary" />
              <h2 class="font-display font-bold text-base text-primary">Pilihan Ukuran &amp; Stok Varian</h2>
            </div>
            <span class="text-xs text-on-surface-variant font-mono">Centang ukuran yang tersedia</span>
          </div>

          <div class="grid grid-cols-2 sm:grid-cols-5 gap-3">
            <div
              v-for="s in standardSizes"
              :key="s"
              :class="[
                'p-3 rounded-lg border transition-all text-center space-y-2',
                formData.sizes.includes(s)
                  ? 'border-primary bg-primary-subtle ring-1 ring-primary'
                  : 'border-outline bg-surface-container-low/50 opacity-70'
              ]"
            >
              <label class="flex items-center justify-center gap-2 cursor-pointer font-bold text-xs">
                <input
                  type="checkbox"
                  :value="s"
                  :checked="formData.sizes.includes(s)"
                  class="rounded text-primary"
                  @change="toggleSize(s)"
                />
                <span>Ukuran {{ s }}</span>
              </label>

              <div v-if="formData.sizes.includes(s)">
                <input
                  v-model.number="sizeStocks[s]"
                  type="number"
                  min="0"
                  placeholder="Stok"
                  class="w-full text-center py-1 text-xs font-mono font-bold rounded border border-outline bg-surface-container-lowest"
                  @input="recalculateTotalStock"
                />
              </div>
            </div>
          </div>
        </div>

        <!-- 4. Komposisi Bahan & Petunjuk Perawatan -->
        <div class="bg-surface-container-lowest border border-outline rounded-lg p-6 space-y-4 shadow-subtle">
          <div class="flex items-center gap-2 border-b border-outline pb-3">
            <Sparkles class="w-4 h-4 text-primary" />
            <h2 class="font-display font-bold text-base text-primary">Spesifikasi Material &amp; Perawatan</h2>
          </div>

          <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <div>
              <label for="form-material" class="block font-body text-xs font-bold text-on-surface mb-1.5">
                Komposisi Benang
              </label>
              <input
                id="form-material"
                v-model="formData.material"
                type="text"
                class="input-field bg-surface-container-low"
                placeholder="Contoh: 100% Katun Rajut Pilihan"
              />
            </div>

            <div>
              <label for="form-care" class="block font-body text-xs font-bold text-on-surface mb-1.5">
                Petunjuk Pencucian / Perawatan
              </label>
              <input
                id="form-care"
                v-model="formData.careDetails"
                type="text"
                class="input-field bg-surface-container-low"
                placeholder="Contoh: Cuci manual dengan air dingin, jemur mendatar"
              />
            </div>
          </div>
        </div>
      </div>

      <!-- ─── RIGHT COLUMN: MEDIA GALLERY & PUBLICATION (4 COLS) ──────────── -->
      <div class="lg:col-span-4 space-y-6">
        <!-- Foto Galeri Produk -->
        <div class="bg-surface-container-lowest border border-outline rounded-lg p-6 space-y-4 shadow-subtle">
          <div class="flex items-center justify-between border-b border-outline pb-3">
            <div class="flex items-center gap-2">
              <ImageIcon class="w-4 h-4 text-primary" />
              <h3 class="font-display font-bold text-base text-primary">Galeri Foto Produk</h3>
            </div>
            <span class="text-[11px] font-mono text-on-surface-variant font-bold">{{ formData.images.length }} Foto</span>
          </div>

          <!-- Add Photo Box -->
          <div class="space-y-2">
            <div class="flex gap-2">
              <input
                v-model="newImageUrl"
                type="url"
                placeholder="Tempel tautan URL gambar..."
                class="input-field text-xs bg-surface-container-low flex-1"
                @keyup.enter="handleAddImageUrl"
              />
              <AppButton type="button" variant="primary" size="sm" @click="handleAddImageUrl">
                + Tambah
              </AppButton>
            </div>

            <div class="flex items-center gap-2">
              <button
                type="button"
                class="w-full py-2 px-3 border border-dashed border-outline rounded-md text-xs font-semibold text-on-surface-variant hover:border-primary hover:text-primary hover:bg-surface-container transition-colors flex items-center justify-center gap-1.5 cursor-pointer"
                @click="triggerFileUpload"
              >
                <UploadCloud class="w-4 h-4" />
                <span>Pilih File dari Komputer</span>
              </button>
              <input ref="fileInputRef" type="file" accept="image/*" class="hidden" @change="handleFileSelected" />
            </div>
          </div>

          <!-- Thumbnail Grid Preview -->
          <div v-if="formData.images.length > 0" class="space-y-2.5 pt-2">
            <div
              v-for="(img, idx) in formData.images"
              :key="idx"
              class="flex items-center gap-3 p-2 bg-surface-container-low rounded-md border border-outline group"
            >
              <img :src="img" :alt="`Foto ${idx + 1}`" class="w-12 h-12 object-cover rounded bg-surface-container shrink-0 border border-outline/50" />
              <div class="flex-1 min-w-0">
                <span v-if="idx === 0" class="text-[10px] font-mono font-bold uppercase tracking-wider text-primary bg-primary-subtle px-1.5 py-0.5 rounded inline-block">
                  Foto Sampul Utama
                </span>
                <button
                  v-else
                  type="button"
                  class="text-[11px] text-primary hover:underline font-semibold block text-left truncate cursor-pointer"
                  @click="makeCoverImage(idx)"
                >
                  Jadikan Foto Sampul
                </button>
                <p class="text-[10px] text-on-surface-variant truncate font-mono mt-0.5">{{ img }}</p>
              </div>
              <button
                type="button"
                class="p-1.5 text-on-surface-variant hover:text-error hover:bg-error-subtle rounded transition-colors cursor-pointer"
                title="Hapus foto"
                @click="removeImage(idx)"
              >
                <Trash2 class="w-4 h-4" />
              </button>
            </div>
          </div>

          <div v-else class="py-8 text-center border-2 border-dashed border-outline-variant rounded-lg p-4 bg-surface-container-low/40">
            <ImageIcon class="w-8 h-8 mx-auto text-on-surface-variant/50 mb-2" />
            <p class="text-xs text-on-surface-variant">Belum ada foto produk yang diunggah.</p>
          </div>
        </div>

        <!-- Status Publikasi & Visibilitas -->
        <div class="bg-surface-container-lowest border border-outline rounded-lg p-6 space-y-4 shadow-subtle">
          <div class="flex items-center gap-2 border-b border-outline pb-3">
            <Eye class="w-4 h-4 text-primary" />
            <h3 class="font-display font-bold text-base text-primary">Status Publikasi</h3>
          </div>

          <div class="space-y-3">
            <label class="flex items-center justify-between p-3 rounded-md border border-outline bg-surface-container-low cursor-pointer hover:bg-surface-container">
              <div>
                <p class="text-xs font-bold text-on-surface">Status Katalog</p>
                <p class="text-[11px] text-on-surface-variant">{{ formData.isActive ? 'Aktif (Dapat dibeli di website)' : 'Draf (Disembunyikan dari katalog)' }}</p>
              </div>
              <input v-model="formData.isActive" type="checkbox" class="h-4 w-4 text-primary rounded" />
            </label>

            <label class="flex items-center justify-between p-3 rounded-md border border-outline bg-surface-container-low cursor-pointer hover:bg-surface-container">
              <div>
                <p class="text-xs font-bold text-on-surface">Koleksi Baru (New)</p>
                <p class="text-[11px] text-on-surface-variant">Tampilkan badge Baru di kartu produk</p>
              </div>
              <input v-model="formData.isNew" type="checkbox" class="h-4 w-4 text-primary rounded" />
            </label>

            <label class="flex items-center justify-between p-3 rounded-md border border-outline bg-surface-container-low cursor-pointer hover:bg-surface-container">
              <div>
                <p class="text-xs font-bold text-on-surface">Produk Terlaris (Best Seller)</p>
                <p class="text-[11px] text-on-surface-variant">Tampilkan di section produk unggulan beranda</p>
              </div>
              <input v-model="formData.isBestSeller" type="checkbox" class="h-4 w-4 text-primary rounded" />
            </label>
          </div>
        </div>

        <!-- Panduan Pengisian Ringkas -->
        <div class="bg-surface-container-low border border-outline rounded-lg p-5 space-y-2 text-xs text-on-surface-variant">
          <div class="flex items-center gap-1.5 font-bold text-primary">
            <CheckCircle2 class="w-4 h-4 text-primary" />
            <span>Tips Pengisian Produk Rajut:</span>
          </div>
          <ul class="list-disc list-inside space-y-1 text-[11px] leading-relaxed text-on-surface-variant">
            <li>Gunakan resolusi foto vertikal rasio 3:4 atau 1:1.</li>
            <li>Cantumkan kerapatan gauge (7gg / 12gg) agar pembeli memahami ketebalan rajutan.</li>
            <li>Pastikan stok per ukuran sesuai dengan stok fisik di gudang.</li>
          </ul>
        </div>
      </div>
    </div>

    <!-- ─── STICKY BOTTOM ACTION BAR ──────────────────────────────────────── -->
    <div class="sticky bottom-0 z-20 bg-surface/95 backdrop-blur-md border-t border-outline py-4 px-6 -mx-4 sm:-mx-8 flex items-center justify-between shadow-ambient rounded-b-lg">
      <AppButton type="button" variant="outline" size="md" @click="$emit('cancel')">
        Batal
      </AppButton>

      <div class="flex items-center gap-3">
        <AppButton type="submit" variant="primary" size="md" :loading="isSaving">
          <template #icon-left>
            <Save class="w-4 h-4 mr-1.5" />
          </template>
          {{ isEdit ? 'Simpan Perubahan Produk' : 'Terbitkan Produk Baru' }}
        </AppButton>
      </div>
    </div>
  </form>
</template>

<script setup lang="ts">
import { ref, reactive, watch, onMounted } from 'vue'
import { useToast } from '~/composables/useToast'
import type { Product } from '~/types'
import {
  Package,
  Coins,
  Layers,
  Sparkles,
  ImageIcon,
  UploadCloud,
  Trash2,
  Eye,
  CheckCircle2,
  Save,
} from 'lucide-vue-next'

const props = defineProps<{
  product?: Product | null
  isSaving?: boolean
}>()

const emit = defineEmits<{
  (e: 'submit', payload: any): void
  (e: 'cancel'): void
}>()

const toast = useToast()
const isEdit = ref(false)
const fileInputRef = ref<HTMLInputElement | null>(null)
const newImageUrl = ref('')

const standardSizes = ['S', 'M', 'L', 'XL', 'XXL']
const sizeStocks = reactive<Record<string, number>>({
  S: 10,
  M: 15,
  L: 15,
  XL: 10,
  XXL: 0,
})

const formData = reactive({
  title: '',
  sku: '',
  category: 'baju',
  gauge: '12gg',
  color: 'Terracotta',
  colorHex: '#A85226',
  weight: 300,
  description: '',
  price: 125000,
  originalPrice: 145000,
  stock: 50,
  sizes: ['S', 'M', 'L', 'XL'],
  material: '100% Katun Rajut Pilihan',
  careDetails: 'Cuci manual air dingin, jangan disikat, jemur mendatar',
  images: [
    'https://images.unsplash.com/photo-1620799140188-3b2a02fd9a77?w=800&q=80',
    'https://images.unsplash.com/photo-1578587018452-892bacefd3f2?w=800&q=80',
  ] as string[],
  isActive: true,
  isNew: true,
  isBestSeller: false,
})

const errors = reactive({
  title: '',
  description: '',
  price: '',
})

onMounted(() => {
  if (props.product) {
    isEdit.value = true
    const p = props.product
    formData.title = p.title || ''
    formData.sku = (p as any).sku || `SR-${(p.category || 'PROD').toUpperCase()}-${p.id.slice(0, 4)}`
    formData.category = p.category || 'baju'
    formData.gauge = p.gauge || '12gg'
    formData.color = p.color || 'Terracotta'
    formData.colorHex = p.colorHex || '#A85226'
    formData.description = p.description || ''
    formData.price = p.price || 0
    formData.originalPrice = p.originalPrice || 0
    formData.stock = p.stock || 0
    formData.sizes = Array.isArray(p.sizes) && p.sizes.length > 0 ? [...p.sizes] : ['S', 'M', 'L', 'XL']
    formData.material = p.material || '100% Katun Rajut Pilihan'
    formData.careDetails = p.careDetails || 'Cuci manual air dingin, jangan disikat, jemur mendatar'
    formData.images = Array.isArray(p.images) && p.images.length > 0 ? [...p.images] : []
    formData.isActive = p.isActive !== false
    formData.isNew = !!p.isNew
    formData.isBestSeller = !!p.isBestSeller

    // Distribute stock to sizes
    const perSize = Math.floor(formData.stock / Math.max(1, formData.sizes.length))
    formData.sizes.forEach((s) => {
      sizeStocks[s] = perSize
    })
  }
})

watch(() => props.product, (newVal) => {
  if (newVal) {
    isEdit.value = true
    formData.title = newVal.title
    formData.price = newVal.price
    formData.stock = newVal.stock
    formData.description = newVal.description
  }
})

function handleTitleChange() {
  if (formData.title.trim()) {
    errors.title = ''
    if (!isEdit.value && !formData.sku) {
      const code = formData.title.replace(/[^a-zA-Z0-9]/g, '').slice(0, 4).toUpperCase()
      formData.sku = `SR-${code}-${Math.floor(100 + Math.random() * 900)}`
    }
  }
}

function toggleSize(size: string) {
  const index = formData.sizes.indexOf(size)
  if (index > -1) {
    formData.sizes.splice(index, 1)
  } else {
    formData.sizes.push(size)
    if (!sizeStocks[size]) sizeStocks[size] = 10
  }
  recalculateTotalStock()
}

function recalculateTotalStock() {
  let total = 0
  formData.sizes.forEach((s) => {
    total += Number(sizeStocks[s]) || 0
  })
  formData.stock = total
}

function handleAddImageUrl() {
  if (newImageUrl.value.trim()) {
    formData.images.push(newImageUrl.value.trim())
    newImageUrl.value = ''
    toast.success('Foto berhasil ditambahkan ke galeri.', 'Galeri')
  }
}

function triggerFileUpload() {
  fileInputRef.value?.click()
}

function handleFileSelected(e: Event) {
  const target = e.target as HTMLInputElement
  const file = target.files?.[0]
  if (file) {
    const reader = new FileReader()
    reader.onload = (ev) => {
      if (ev.target?.result) {
        formData.images.push(ev.target.result as string)
        toast.success('Foto lokal berhasil diunggah ke form.', 'Galeri')
      }
    }
    reader.readAsDataURL(file)
  }
}

function removeImage(index: number) {
  formData.images.splice(index, 1)
}

function makeCoverImage(index: number) {
  const target = formData.images[index]
  if (target) {
    formData.images.splice(index, 1)
    formData.images.unshift(target)
    toast.info('Foto sampul utama berhasil diubah.', 'Galeri')
  }
}

function validate() {
  let isValid = true
  errors.title = ''
  errors.description = ''
  errors.price = ''

  if (!formData.title.trim()) {
    errors.title = 'Nama produk wajib diisi.'
    isValid = false
  }

  if (!formData.description.trim()) {
    errors.description = 'Deskripsi produk wajib diisi.'
    isValid = false
  }

  if (!formData.price || formData.price <= 0) {
    errors.price = 'Harga jual eceran harus lebih dari Rp 0.'
    isValid = false
  }

  if (formData.sizes.length === 0) {
    toast.error('Pilih minimal 1 ukuran varian produk.', 'Validasi Gagal')
    isValid = false
  }

  if (formData.images.length === 0) {
    toast.error('Tambahkan minimal 1 foto produk untuk katalog.', 'Validasi Gagal')
    isValid = false
  }

  return isValid
}

function handleSubmit() {
  if (!validate()) {
    return
  }

  const categoryLabels: Record<string, string> = {
    baju: 'Baju & Sweater Rajut',
    celana: 'Celana Rajut',
    rok: 'Rok Rajut',
    aksesoris: 'Cardigan & Aksesoris',
  }

  const payload = {
    ...formData,
    categoryLabel: categoryLabels[formData.category] || 'Baju & Sweater Rajut',
    tags: [formData.category, formData.gauge, formData.color.toLowerCase()],
  }

  emit('submit', payload)
}
</script>
