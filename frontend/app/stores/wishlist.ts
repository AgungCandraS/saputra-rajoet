import { defineStore } from 'pinia'
import type { WishlistItem, Product } from '~/types'

export const useWishlistStore = defineStore('wishlist', {
  state: () => ({
    items: [] as WishlistItem[],
  }),

  getters: {
    itemCount: (state) => state.items.length,
    isInWishlist: (state) => (productId: string) =>
      state.items.some(item => item.productId === productId),
  },

  actions: {
    toggle(product: Product) {
      const index = this.items.findIndex(item => item.productId === product.id)
      if (index >= 0) {
        this.items.splice(index, 1)
      } else {
        this.items.push({ productId: product.id, product })
      }
    },
    remove(productId: string) {
      this.items = this.items.filter(item => item.productId !== productId)
    },
    clear() {
      this.items = []
    },
  },

  persist: {
    storage: typeof window !== 'undefined' ? localStorage : undefined,
    pick: ['items'],
  },
})
