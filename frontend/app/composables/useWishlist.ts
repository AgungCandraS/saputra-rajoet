import { useWishlistStore } from '~/stores/wishlist'
import type { Product } from '~/types'

export function useWishlist() {
  const store = useWishlistStore()

  function isInWishlist(productId: string): boolean {
    return store.isInWishlist(productId)
  }

  function toggleWishlist(product: Product) {
    store.toggle(product)
  }

  return {
    items: computed(() => store.items),
    itemCount: computed(() => store.itemCount),
    isInWishlist,
    toggleWishlist,
    remove: store.remove.bind(store),
    clear: store.clear.bind(store),
  }
}
