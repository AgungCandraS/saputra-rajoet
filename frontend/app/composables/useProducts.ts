import { fetchProducts, fetchFeaturedProducts, fetchCategories, fetchProductBySlug } from '~/services/api'
import type { Product, Category, ProductFilters } from '~/types'

export function useProducts() {
  const products = ref<Product[]>([])
  const featuredProducts = ref<Product[]>([])
  const categories = ref<Category[]>([])
  const total = ref(0)
  const isLoading = ref(false)
  const error = ref<string | null>(null)

  const filters = ref<ProductFilters>({
    category: 'semua',
    sort: 'newest',
    page: 1,
    limit: 6,
  })

  async function loadProducts(newFilters?: Partial<ProductFilters>) {
    if (newFilters) {
      Object.assign(filters.value, newFilters)
    }
    isLoading.value = true
    error.value = null
    try {
      const response = await fetchProducts(filters.value)
      products.value = response.data
      total.value = response.meta?.total ?? response.data.length
    } catch (e) {
      error.value = 'Gagal memuat produk.'
    } finally {
      isLoading.value = false
    }
  }

  async function loadMore() {
    const nextPage = (filters.value.page ?? 1) + 1
    isLoading.value = true
    try {
      const response = await fetchProducts({ ...filters.value, page: nextPage })
      products.value.push(...response.data)
      filters.value.page = nextPage
      total.value = response.meta?.total ?? products.value.length
    } finally {
      isLoading.value = false
    }
  }

  async function loadFeatured() {
    isLoading.value = true
    try {
      featuredProducts.value = await fetchFeaturedProducts()
    } catch (e) {
      console.error('Failed to load featured products', e)
    } finally {
      isLoading.value = false
    }
  }

  async function loadCategories() {
    try {
      categories.value = await fetchCategories()
    } catch (e) {
      console.error('Failed to load categories', e)
    }
  }

  const hasMore = computed(() => products.value.length < total.value)

  return {
    products,
    featuredProducts,
    categories,
    total,
    isLoading,
    error,
    filters,
    hasMore,
    loadProducts,
    loadMore,
    loadFeatured,
    loadCategories,
  }
}

export function useProduct(slugOrId: string) {
  const product = ref<Product | null>(null)
  const isLoading = ref(true)
  const error = ref<string | null>(null)

  async function load() {
    isLoading.value = true
    error.value = null
    try {
      product.value = await fetchProductBySlug(slugOrId)
      if (!product.value) error.value = 'Produk tidak ditemukan.'
    } catch (e) {
      error.value = 'Gagal memuat produk.'
    } finally {
      isLoading.value = false
    }
  }

  return { product, isLoading, error, load }
}
