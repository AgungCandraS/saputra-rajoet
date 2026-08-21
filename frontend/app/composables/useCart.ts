import { useCartStore } from '~/stores/cart'
import type { Product } from '~/types'

export function useCart() {
  const store = useCartStore()
  const config = useRuntimeConfig()

  const selectedSize = ref<string>('')

  function addToCart(product: Product, size?: string, qty = 1, color?: string) {
    const sizeToAdd = size ?? selectedSize.value
    if (!sizeToAdd) return false
    store.addItem(product, sizeToAdd, qty, color)
    return true
  }

  function buildWhatsAppUrl(product: Product, size?: string): string {
    const sizeToUse = size ?? selectedSize.value
    const number = config.public.whatsappNumber
    const msg = encodeURIComponent(
      `Halo Saputra Rajut! 👋\n\nSaya ingin memesan:\n*${product.title}*\nUkuran: ${sizeToUse || '-'}\nHarga: Rp ${product.price.toLocaleString('id-ID')}\n\nMohon konfirmasinya, terima kasih! 🙏`
    )
    return `https://wa.me/${number}?text=${msg}`
  }

  function buildCartWhatsAppUrl(): string {
    const number = config.public.whatsappNumber
    const items = store.items
      .map(item => `• ${item.product.title} (${item.size}) x${item.qty} — Rp ${(item.product.price * item.qty).toLocaleString('id-ID')}`)
      .join('\n')
    const msg = encodeURIComponent(
      `Halo Saputra Rajut! 👋\n\nSaya ingin memesan:\n${items}\n\nTotal: Rp ${store.total.toLocaleString('id-ID')}\n\nMohon konfirmasinya, terima kasih! 🙏`
    )
    return `https://wa.me/${number}?text=${msg}`
  }

  return {
    store,
    items: computed(() => store.items),
    itemCount: computed(() => store.itemCount),
    total: computed(() => store.total),
    isEmpty: computed(() => store.isEmpty),
    isOpen: computed(() => store.isOpen),
    selectedSize,
    addToCart,
    removeItem: store.removeItem.bind(store),
    updateQty: store.updateQty.bind(store),
    clearCart: store.clearCart.bind(store),
    openCart: store.openCart.bind(store),
    closeCart: store.closeCart.bind(store),
    toggleCart: store.toggleCart.bind(store),
    buildWhatsAppUrl,
    buildCartWhatsAppUrl,
  }
}
