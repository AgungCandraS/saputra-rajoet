<template>
  <div class="space-y-6 max-w-7xl mx-auto font-body">
    <!-- Header -->
    <div class="flex items-center justify-between border-b border-outline pb-4">
      <div>
        <NuxtLink to="/rahasia-admin/products" class="text-xs font-semibold text-primary hover:underline inline-flex items-center gap-1 mb-1.5 cursor-pointer">
          <ArrowLeft class="w-3.5 h-3.5" />
          <span>Kembali ke Katalog Produk</span>
        </NuxtLink>
        <h1 class="font-display font-bold text-2xl sm:text-3xl text-primary">Tambah Produk Baru</h1>
        <p class="text-xs text-on-surface-variant mt-1">Tambahkan koleksi pakaian dan kain rajutan baru ke dalam katalog toko.</p>
      </div>
    </div>

    <!-- Master Product Form -->
    <ProductForm
      :is-saving="isSaving"
      @submit="handleCreate"
      @cancel="router.push('/rahasia-admin/products')"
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

definePageMeta({ layout: 'admin' })

const router = useRouter()
const productStore = useProductStore()
const toast = useToast()
const isSaving = ref(false)

async function handleCreate(payload: any) {
  isSaving.value = true
  try {
    const newId = `prod-${Date.now()}`
    const slug = payload.title.toLowerCase().replace(/[^a-z0-9]+/g, '-').replace(/(^-|-$)/g, '')
    
    await productStore.addProduct({
      id: newId,
      slug,
      ...payload,
    })

    toast.success(`Produk "${payload.title}" berhasil ditambahkan ke katalog!`, 'Produk Diterbitkan')
    router.push('/rahasia-admin/products')
  } catch (e) {
    toast.error('Gagal menambahkan produk baru ke database.', 'Error')
  } finally {
    isSaving.value = false
  }
}

useHead({ title: 'Tambah Produk Baru — Admin Saputra Rajut' })
</script>
