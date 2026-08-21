<template>
  <div class="space-y-6 font-body">
    <!-- Header -->
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4 border-b border-outline pb-4">
      <div>
        <h1 class="font-display font-bold text-2xl sm:text-3xl text-primary">Kelola Kategori Produk</h1>
        <p class="text-xs sm:text-sm text-on-surface-variant mt-1">
          Tambah, edit, atau hapus kategori rajut untuk pengelompokan produk pada katalog dan navigasi storefront.
        </p>
      </div>

      <AppButton variant="primary" size="md" @click="openCreateModal">
        <template #icon-left>
          <Plus class="w-4 h-4 mr-1.5" />
        </template>
        + Tambah Kategori Baru
      </AppButton>
    </div>

    <!-- Search & Filter Bar -->
    <div class="bg-surface-container-lowest border border-outline rounded-lg p-4 flex flex-wrap items-center justify-between gap-4 shadow-subtle">
      <div class="relative w-72">
        <input
          v-model="searchQuery"
          type="text"
          placeholder="Cari nama kategori..."
          class="input-field text-xs bg-surface-container-low"
        />
      </div>
      <span class="text-xs font-mono text-on-surface-variant">
        Total: <strong>{{ filteredCategories.length }}</strong> kategori aktif
      </span>
    </div>

    <!-- Categories Grid / Table -->
    <div class="bg-surface-container-lowest border border-outline rounded-lg overflow-hidden shadow-subtle">
      <!-- Loading State -->
      <div v-if="isLoading" class="p-12 text-center text-on-surface-variant text-xs space-y-2">
        <RefreshCw class="w-6 h-6 animate-spin mx-auto text-primary" />
        <p>Memuat data kategori...</p>
      </div>

      <!-- Empty State -->
      <div v-else-if="filteredCategories.length === 0" class="p-12 text-center space-y-3">
        <div class="w-12 h-12 rounded-full bg-surface-container text-on-surface-variant flex items-center justify-center mx-auto">
          <FolderTree class="w-6 h-6" />
        </div>
        <p class="text-sm font-bold text-primary">Belum ada kategori</p>
        <p class="text-xs text-on-surface-variant max-w-sm mx-auto">
          Klik tombol "+ Tambah Kategori Baru" untuk membuat kategori produk pertama Anda.
        </p>
      </div>

      <!-- Categories Table -->
      <div v-else class="overflow-x-auto">
        <table class="w-full text-left text-xs">
          <thead class="bg-surface-container-low border-b border-outline text-on-surface-variant uppercase tracking-wider font-mono">
            <tr>
              <th class="p-3.5 font-bold">Kategori</th>
              <th class="p-3.5 font-bold">Slug URL</th>
              <th class="p-3.5 font-bold text-center">Jumlah Produk</th>
              <th class="p-3.5 font-bold text-right">Aksi</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-outline-variant">
            <tr
              v-for="cat in filteredCategories"
              :key="cat.id || cat.slug"
              class="hover:bg-surface-container-low/50 transition-colors"
            >
              <!-- Info & Image -->
              <td class="p-3.5">
                <div class="flex items-center gap-3">
                  <div class="w-10 h-10 rounded-md bg-surface-container border border-outline overflow-hidden flex items-center justify-center shrink-0">
                    <img
                      v-if="cat.image"
                      :src="cat.image"
                      :alt="cat.label"
                      class="w-full h-full object-cover"
                    />
                    <FolderTree v-else class="w-4 h-4 text-on-surface-variant/50" />
                  </div>
                  <div>
                    <span class="font-bold text-sm text-primary block">{{ cat.label }}</span>
                    <span class="text-[11px] text-on-surface-variant font-mono">ID: {{ cat.id || '-' }}</span>
                  </div>
                </div>
              </td>

              <!-- Slug -->
              <td class="p-3.5 font-mono text-secondary font-semibold">
                /katalog?category={{ cat.slug }}
              </td>

              <!-- Count -->
              <td class="p-3.5 text-center">
                <span class="inline-flex items-center px-2 py-0.5 rounded-full text-xs font-mono font-bold bg-surface-container text-primary border border-outline">
                  {{ cat.count ?? 0 }} Produk
                </span>
              </td>

              <!-- Actions -->
              <td class="p-3.5 text-right">
                <div class="flex items-center justify-end gap-2">
                  <button
                    type="button"
                    class="p-1.5 text-on-surface-variant hover:text-primary hover:bg-surface-container rounded transition-colors cursor-pointer"
                    title="Edit Kategori"
                    @click="openEditModal(cat)"
                  >
                    <Edit class="w-4 h-4" />
                  </button>
                  <button
                    type="button"
                    class="p-1.5 text-error/80 hover:text-error hover:bg-error-subtle rounded transition-colors cursor-pointer"
                    title="Hapus Kategori"
                    @click="confirmDelete(cat)"
                  >
                    <Trash2 class="w-4 h-4" />
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Modal Form (Create / Edit Category) -->
    <Teleport to="body">
      <div
        v-if="isModalOpen"
        class="fixed inset-0 z-50 bg-black/60 backdrop-blur-sm flex items-center justify-center p-4 animate-fade-in"
        @click.self="isModalOpen = false"
      >
        <div class="bg-surface-container-lowest border border-outline rounded-xl max-w-md w-full p-6 shadow-2xl space-y-5">
          <div class="flex items-center justify-between border-b border-outline pb-3">
            <h3 class="font-display font-bold text-lg text-primary">
              {{ editingCat ? 'Edit Kategori Produk' : 'Tambah Kategori Baru' }}
            </h3>
            <button
              type="button"
              class="w-7 h-7 rounded-full bg-surface-container text-on-surface-variant hover:text-on-surface flex items-center justify-center cursor-pointer"
              @click="isModalOpen = false"
            >
              &times;
            </button>
          </div>

          <form @submit.prevent="handleSaveCategory" class="space-y-4 text-xs">
            <!-- Nama Kategori -->
            <div>
              <label class="block font-bold text-on-surface uppercase tracking-wider mb-1.5">
                Nama Kategori *
              </label>
              <input
                v-model="modalForm.label"
                type="text"
                placeholder="Contoh: Baju & Sweater, Rok Rajut, Cardigan..."
                class="input-field bg-surface-container-low"
                required
                @input="autoGenerateSlug"
              />
            </div>

            <!-- Slug URL -->
            <div>
              <label class="block font-bold text-on-surface uppercase tracking-wider mb-1.5">
                Slug URL *
              </label>
              <input
                v-model="modalForm.slug"
                type="text"
                placeholder="contoh: baju, rok-rajut, cardigan"
                class="input-field font-mono bg-surface-container-low"
                required
              />
            </div>

            <!-- Foto Kategori (Direct Upload) -->
            <div>
              <label class="block font-bold text-on-surface uppercase tracking-wider mb-1.5">
                Foto Sampul Kategori (Opsional)
              </label>
              <div class="flex items-center gap-3 p-3 rounded-lg border border-outline bg-surface-container-low">
                <div class="w-14 h-14 rounded bg-white border border-outline flex items-center justify-center overflow-hidden shrink-0">
                  <img v-if="modalForm.image" :src="modalForm.image" alt="Preview" class="w-full h-full object-cover" />
                  <FolderTree v-else class="w-5 h-5 text-on-surface-variant/40" />
                </div>
                <div class="flex-1 space-y-1.5">
                  <input ref="catImageInput" type="file" accept="image/*" class="hidden" @change="handleCatImageUpload" />
                  <button
                    type="button"
                    :disabled="isUploadingImg"
                    class="h-7 px-3 bg-primary text-on-primary rounded font-semibold hover:bg-primary/90 transition-colors flex items-center gap-1.5 cursor-pointer disabled:opacity-50"
                    @click="catImageInput?.click()"
                  >
                    <RefreshCw v-if="isUploadingImg" class="w-3 h-3 animate-spin" />
                    <UploadCloud v-else class="w-3 h-3" />
                    <span>{{ isUploadingImg ? 'Mengunggah...' : 'Pilih Foto' }}</span>
                  </button>
                  <button
                    v-if="modalForm.image"
                    type="button"
                    class="text-[11px] text-error hover:underline block"
                    @click="modalForm.image = ''"
                  >
                    Hapus foto
                  </button>
                </div>
              </div>
            </div>

            <!-- Modal Footer -->
            <div class="flex items-center justify-end gap-2 pt-3 border-t border-outline">
              <AppButton variant="outline" size="sm" type="button" @click="isModalOpen = false">
                Batal
              </AppButton>
              <AppButton variant="primary" size="sm" type="submit" :loading="isSaving">
                {{ editingCat ? 'Perbarui Kategori' : 'Simpan Kategori' }}
              </AppButton>
            </div>
          </form>
        </div>
      </div>
    </Teleport>

    <!-- Custom Confirmation Modal -->
    <AppConfirmModal
      :show="showDeleteModal"
      title="Hapus Kategori Produk"
      :message="`Apakah Anda yakin ingin menghapus kategori '${catToDelete?.label}'? Produk yang terkait dengan kategori ini tidak akan terhapus namun kategori akan dilepas.`"
      confirm-text="Ya, Hapus Kategori"
      :danger="true"
      @confirm="executeDelete"
      @cancel="showDeleteModal = false"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import type { Category } from '~/types'
import { fetchCategories, createAdminCategory, updateAdminCategory, deleteAdminCategory, uploadAdminFile } from '~/services/api'
import { useToast } from '~/composables/useToast'
import AppButton from '~/components/ui/AppButton.vue'
import AppConfirmModal from '~/components/ui/AppConfirmModal.vue'
import { FolderTree, Plus, Edit, Trash2, RefreshCw, UploadCloud } from 'lucide-vue-next'

definePageMeta({ layout: 'admin' })

const toast = useToast()
const categories = ref<Category[]>([])
const isLoading = ref(true)
const isSaving = ref(false)
const isUploadingImg = ref(false)
const searchQuery = ref('')

const isModalOpen = ref(false)
const editingCat = ref<Category | null>(null)
const catImageInput = ref<HTMLInputElement | null>(null)

const modalForm = reactive({
  label: '',
  slug: '',
  image: '',
})

const showDeleteModal = ref(false)
const catToDelete = ref<Category | null>(null)

const filteredCategories = computed(() => {
  if (!searchQuery.value.trim()) return categories.value
  const q = searchQuery.value.toLowerCase()
  return categories.value.filter(
    c => c.label.toLowerCase().includes(q) || c.slug.toLowerCase().includes(q)
  )
})

async function loadData() {
  isLoading.value = true
  try {
    categories.value = await fetchCategories()
  } catch (e) {
    toast.error('Gagal memuat daftar kategori.', 'Error')
  } finally {
    isLoading.value = false
  }
}

onMounted(() => {
  loadData()
})

function openCreateModal() {
  editingCat.value = null
  modalForm.label = ''
  modalForm.slug = ''
  modalForm.image = ''
  isModalOpen.value = true
}

function openEditModal(cat: Category) {
  editingCat.value = cat
  modalForm.label = cat.label
  modalForm.slug = cat.slug
  modalForm.image = cat.image || ''
  isModalOpen.value = true
}

function autoGenerateSlug() {
  if (!editingCat.value) {
    modalForm.slug = modalForm.label
      .toLowerCase()
      .trim()
      .replace(/[^\w\s-]/g, '')
      .replace(/[\s_-]+/g, '-')
      .replace(/^-+|-+$/g, '')
  }
}

async function handleCatImageUpload(e: Event) {
  const target = e.target as HTMLInputElement
  const file = target.files?.[0]
  if (!file) return

  isUploadingImg.value = true
  try {
    const res = await uploadAdminFile(file)
    if (res && res.url) {
      modalForm.image = res.url
      toast.success('Foto kategori berhasil diunggah!', 'Sukses')
    } else {
      toast.error('Gagal mengunggah foto kategori.', 'Upload Gagal')
    }
  } catch (err: any) {
    toast.error('Terjadi kesalahan saat upload foto: ' + (err.message || 'Error'), 'Gagal')
  } finally {
    isUploadingImg.value = false
    if (target) target.value = ''
  }
}

async function handleSaveCategory() {
  if (!modalForm.label.trim() || !modalForm.slug.trim()) {
    toast.error('Nama label dan slug wajib diisi.', 'Validasi')
    return
  }

  isSaving.value = true
  try {
    if (editingCat.value) {
      await updateAdminCategory(editingCat.value.id || editingCat.value.slug, {
        label: modalForm.label.trim(),
        slug: modalForm.slug.trim(),
        image: modalForm.image,
      })
      toast.success(`Kategori "${modalForm.label}" berhasil diperbarui!`, 'Berhasil')
    } else {
      await createAdminCategory({
        label: modalForm.label.trim(),
        slug: modalForm.slug.trim(),
        image: modalForm.image,
      })
      toast.success(`Kategori baru "${modalForm.label}" berhasil ditambahkan!`, 'Berhasil')
    }
    isModalOpen.value = false
    await loadData()
  } catch (e: any) {
    toast.error(e.message || 'Gagal menyimpan kategori.', 'Error')
  } finally {
    isSaving.value = false
  }
}

function confirmDelete(cat: Category) {
  catToDelete.value = cat
  showDeleteModal.value = true
}

async function executeDelete() {
  if (!catToDelete.value) return
  showDeleteModal.value = false

  try {
    const ok = await deleteAdminCategory(catToDelete.value.id || catToDelete.value.slug)
    if (ok) {
      toast.success(`Kategori "${catToDelete.value.label}" berhasil dihapus.`, 'Dihapus')
      await loadData()
    } else {
      toast.error('Gagal menghapus kategori.', 'Error')
    }
  } catch (e) {
    toast.error('Terjadi kesalahan saat menghapus kategori.', 'Error')
  }
}

useHead({ title: 'Kelola Kategori Produk — Admin Saputra Rajut' })
</script>
