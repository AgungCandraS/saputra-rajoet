import type { Product } from '~/types'
import { fetchAdminProducts, fetchProductBySlug, saveAdminProduct, updateAdminProduct, deleteAdminProduct } from '~/services/api'

interface ProductFilters {
  search?: string
  category?: string
  page?: number
  limit?: number
}

export function useAdminProducts() {
  const products = ref<Product[]>([])
  const total = ref(0)
  const isLoading = ref(false)
  const isSaving = ref(false)

  async function loadProducts(filters: ProductFilters = {}) {
    isLoading.value = true
    try {
      const res = await fetchAdminProducts(
        filters.search || '',
        filters.category || '',
        filters.page || 1,
        filters.limit || 10
      )
      products.value = res.data || []
      total.value = res.meta?.total ?? res.data.length
    } catch (e) {
      console.error('Failed to load admin products:', e)
    } finally {
      isLoading.value = false
    }
  }

  async function getProductById(id: string): Promise<Product | undefined> {
    try {
      const p = await fetchProductBySlug(id)
      return p || undefined
    } catch (e) {
      console.error(`Failed to get product ${id}:`, e)
      return undefined
    }
  }

  async function saveProduct(data: Partial<Product>, id?: string): Promise<Product> {
    isSaving.value = true
    try {
      if (id) {
        return await updateAdminProduct(id, data)
      }
      return await saveAdminProduct(data)
    } finally {
      isSaving.value = false
    }
  }

  async function deleteProduct(id: string): Promise<void> {
    await deleteAdminProduct(id)
    products.value = products.value.filter(p => p.id !== id)
  }

  return { products, total, isLoading, isSaving, loadProducts, getProductById, saveProduct, deleteProduct }
}
