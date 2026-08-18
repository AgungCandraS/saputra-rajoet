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
      <h1 class="font-display font-bold text-2xl sm:text-3xl text-primary">Tambah Produk Rajut Baru</h1>
      <p class="font-body text-xs sm:text-sm text-on-surface-variant mt-1">
        Lengkapi formulir spesifikasi pakaian rajut, penentuan harga, dan inventori gudang.
      </p>
    </div>

    <!-- Product Form -->
    <ProductForm
      :is-saving="isSaving"
      @submit="handleCreateProduct"
      @cancel="router.push('/admin/products')"
    />
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useProductStore } from '~/stores/products'
import { useToast } from '~/composables/useToast'
import ProductForm from '~/components/product/ProductForm.vue'
import { ArrowLeft } from 'lucide-vue-next'

definePageMeta({
  layout: 'admin'
})

const router = useRouter()
const productStore = useProductStore()
const toast = useToast()
const isSaving = ref(false)

async function handleCreateProduct(payload: any) {
  isSaving.value = true
  try {
    const newProd = await productStore.createProduct(payload)
    if (newProd) {
      toast.success(`Produk "${payload.title}" berhasil diterbitkan ke katalog database!`, 'Produk Dibuat')
      router.push('/admin/products')
    } else {
      toast.error('Gagal menyimpan produk baru ke database.', 'Error')
    }
  } catch (e) {
    toast.error('Terjadi kesalahan saat menyimpan produk.', 'Error')
  } finally {
    isSaving.value = false
  }
}

useHead({
  title: 'Tambah Produk Baru — Admin Saputra Rajut'
})
</script>
