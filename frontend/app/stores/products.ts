import { defineStore } from 'pinia'
import type { Product } from '~/types'
import { fetchProducts, saveAdminProduct, updateAdminProduct, deleteAdminProduct, bulkUpdateProductStock, bulkUpdateProductStatus, bulkDeleteProducts } from '~/services/api'

export const useProductStore = defineStore('productsStore', {
  state: () => ({
    products: [] as Product[],
    isLoading: false,
    total: 0,
  }),

  actions: {
    async fetchProducts(search = '', category = '') {
      this.isLoading = true
      try {
        const res = await fetchProducts({ query: search, category, limit: 100 })
        this.products = res.data
        this.total = res.meta?.total || res.data.length
      } catch (e) {
        console.error('Failed to fetch products in store:', e)
      } finally {
        this.isLoading = false
      }
    },

    async fetchProductById(id: string): Promise<Product | undefined> {
      const found = this.products.find(p => p.id === id)
      if (found) return found
      try {
        const res = await fetchProducts({ limit: 100 })
        this.products = res.data
        return this.products.find(p => p.id === id)
      } catch (e) {
        return undefined
      }
    },

    async addProduct(newProductData: Partial<Product>) {
      this.isLoading = true
      try {
        const created = await saveAdminProduct(newProductData)
        this.products.unshift(created)
        return created
      } finally {
        this.isLoading = false
      }
    },

    async createProduct(newProductData: Partial<Product>) {
      return this.addProduct(newProductData)
    },

    async updateProduct(id: string, updatedData: Partial<Product>) {
      this.isLoading = true
      try {
        const updated = await updateAdminProduct(id, updatedData)
        const idx = this.products.findIndex(p => p.id === id)
        if (idx !== -1) {
          this.products[idx] = updated
        }
        return updated
      } finally {
        this.isLoading = false
      }
    },

    async deleteProduct(id: string) {
      await deleteAdminProduct(id)
      this.products = this.products.filter(p => p.id !== id)
    },

    async bulkDelete(ids: string[]) {
      await bulkDeleteProducts(ids)
      this.products = this.products.filter(p => !ids.includes(p.id))
    },

    async bulkUpdateStock(ids: string[], deltaStock: number) {
      await bulkUpdateProductStock(ids, deltaStock)
      this.products = this.products.map(p => {
        if (ids.includes(p.id)) {
          return { ...p, stock: Math.max(0, p.stock + deltaStock) }
        }
        return p
      })
    },

    async bulkUpdateStatus(ids: string[], status: 'aktif' | 'draf') {
      await bulkUpdateProductStatus(ids.join(','), status)
      this.products = this.products.map(p => {
        if (ids.includes(p.id)) {
          return { ...p, status }
        }
        return p
      })
    },
  },
})
