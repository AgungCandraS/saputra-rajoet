<template>
  <div class="space-y-6 max-w-5xl mx-auto">
    <!-- Header -->
    <div>
      <div class="flex items-center gap-2 mb-1">
        <NuxtLink to="/admin/products" class="text-xs font-semibold text-primary hover:underline inline-flex items-center gap-1 mb-1.5 cursor-pointer">
          <ArrowLeft class="w-3.5 h-3.5" />
          <span>Kembali ke Katalog Produk</span>
        </NuxtLink>
      </div>
      <h1 class="font-display font-bold text-2xl sm:text-3xl text-primary">Edit Produk Rajut</h1>
      <p class="font-body text-xs sm:text-sm text-on-surface-variant mt-1">
        Perbarui detail harga, ketersediaan varian warna/ukuran, atau status katalog produk.
      </p>
    </div>

    <!-- Loading Skeleton -->
    <div v-if="isLoading" class="p-8 space-y-4">
      <AppSkeleton v-for="i in 5" :key="i" height="52px" className="w-full rounded-lg" />
    </div>

    <div v-else-if="!product" class="p-12 text-center bg-surface-container-lowest border border-outline rounded-lg space-y-3">
      <p class="text-sm font-bold text-on-surface">Produk tidak ditemukan di database gudang.</p>
      <NuxtLink to="/admin/products" class="text-xs text-primary font-bold hover:underline">
        &larr; Kembali ke Daftar Katalog
      </NuxtLink>
    </div>

    <!-- Product Form -->
    <ProductForm
      v-else
      :product="product"
      :is-saving="isSaving"
      @submit="handleUpdateProduct"
      @cancel="router.push('/admin/products')"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useProductStore } from '~/stores/products'
import { useToast } from '~/composables/useToast'
import type { Product } from '~/types'
import ProductForm from '~/components/product/ProductForm.vue'
import AppSkeleton from '~/components/ui/AppSkeleton.vue'
import { ArrowLeft } from 'lucide-vue-next'

definePageMeta({
  layout: 'admin'
})

const route = useRoute()
const router = useRouter()
const productStore = useProductStore()
const toast = useToast()

const product = ref<Product | null>(null)
const isLoading = ref(true)
const isSaving = ref(false)

const productId = String(route.params.id)

onMounted(async () => {
  isLoading.value = true
  try {
    const found = await productStore.fetchProductById(productId)
    if (found) {
      product.value = found
    }
  } catch (e) {
    console.error('Failed to load product detail:', e)
  } finally {
    isLoading.value = false
  }
})

async function handleUpdateProduct(payload: any) {
  isSaving.value = true
  try {
    const updated = await productStore.updateProduct(productId, payload)
    if (updated) {
      toast.success(`Perubahan produk "${payload.title}" berhasil disimpan ke database!`, 'Produk Diperbarui')
      router.push('/admin/products')
    } else {
      toast.error('Gagal memperbarui data produk.', 'Error')
    }
  } catch (e) {
    toast.error('Terjadi kesalahan saat memperbarui produk.', 'Error')
  } finally {
    isSaving.value = false
  }
}

useHead({
  title: 'Edit Produk — Admin Saputra Rajut'
})
</script>
