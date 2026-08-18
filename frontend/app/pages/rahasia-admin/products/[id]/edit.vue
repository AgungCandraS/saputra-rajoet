<template>
  <div class="space-y-6 max-w-7xl mx-auto font-body">
    <!-- Header -->
    <div class="flex items-center justify-between border-b border-outline pb-4">
      <div>
        <NuxtLink to="/rahasia-admin/products" class="text-xs font-semibold text-primary hover:underline inline-flex items-center gap-1 mb-1.5 cursor-pointer">
          <ArrowLeft class="w-3.5 h-3.5" />
          <span>Kembali ke Katalog Produk</span>
        </NuxtLink>
        <h1 class="font-display font-bold text-2xl sm:text-3xl text-primary">Edit Produk</h1>
        <p class="text-xs text-on-surface-variant mt-1">Perbarui rincian spesifikasi, harga, foto, dan persediaan produk.</p>
      </div>
    </div>

    <!-- Loading State -->
    <div v-if="isLoading" class="py-16 text-center">
      <div class="w-8 h-8 border-2 border-primary border-t-transparent rounded-full animate-spin mx-auto mb-3" />
      <p class="text-xs text-on-surface-variant font-mono">Memuat data produk...</p>
    </div>

    <!-- Not Found State -->
    <div v-else-if="!product" class="py-16 text-center bg-surface-container-lowest rounded-lg border border-outline p-8 shadow-subtle max-w-md mx-auto">
      <p class="font-display font-bold text-xl text-on-surface">Produk Tidak Ditemukan</p>
      <p class="text-xs text-on-surface-variant mt-1 mb-4">Produk ini mungkin telah dihapus atau ID tidak valid.</p>
      <NuxtLink to="/rahasia-admin/products" class="text-xs text-primary font-bold hover:underline">
        &larr; Kembali ke Katalog Produk
      </NuxtLink>
    </div>

    <!-- Master Product Form -->
    <ProductForm
      v-else
      :product="product"
      :is-saving="isSaving"
      @submit="handleUpdate"
      @cancel="router.push('/rahasia-admin/products')"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useProductStore } from '~/stores/products'
import { fetchProductBySlug } from '~/services/api'
import { useToast } from '~/composables/useToast'
import ProductForm from '~/components/product/ProductForm.vue'
import type { Product } from '~/types'
import { ArrowLeft } from 'lucide-vue-next'

definePageMeta({ layout: 'admin' })

const route = useRoute()
const router = useRouter()
const productStore = useProductStore()
const toast = useToast()

const productId = String(route.params.id)
const product = ref<Product | null>(null)
const isLoading = ref(true)
const isSaving = ref(false)

onMounted(async () => {
  try {
    let p = productStore.products.find((item) => item.id === productId || item.slug === productId)
    if (!p) {
      p = (await fetchProductBySlug(productId)) || undefined
    }
    if (p) {
      product.value = p
    }
  } catch (e) {
    toast.error('Gagal mengambil data produk.', 'Error')
  } finally {
    isLoading.value = false
  }
})

async function handleUpdate(payload: any) {
  if (!product.value) return
  isSaving.value = true

  try {
    await productStore.updateProduct(product.value.id, payload)
    toast.success(`Produk "${payload.title}" berhasil diperbarui!`, 'Perubahan Disimpan')
    router.push('/rahasia-admin/products')
  } catch (e) {
    toast.error('Gagal memperbarui produk di database.', 'Error')
  } finally {
    isSaving.value = false
  }
}

useHead({ title: 'Edit Produk — Admin Saputra Rajut' })
</script>
