import { defineStore } from 'pinia'
import type { CartItem, Product } from '~/types'
import { calculateItemPrice } from '~/utils/pricing'
import { validateVoucher, fetchShippingRates } from '~/services/api'

export interface WholesalePackageItem {
  id: string
  tierName: string
  targetQty: number
  pricePerPcs: number
  rows: {
    productId: string
    productTitle: string
    image?: string
    color: string
    size: string
    qty: number
  }[]
}

export const useCartStore = defineStore('cart', {
  state: () => ({
    items: [] as CartItem[],
    wholesalePackages: [] as WholesalePackageItem[],
    voucherCode: '',
    voucherDiscount: 0,
    shippingCost: 0,
    destinationCity: '',
    selectedCourier: 'J&T Express',
    isOpen: false,
  }),

  getters: {
    retailItemCount: (state) => state.items.reduce((sum, item) => sum + item.qty, 0),
    wholesaleItemCount: (state) =>
      state.wholesalePackages.reduce(
        (sum, pkg) => sum + pkg.rows.reduce((rSum, row) => rSum + row.qty, 0),
        0
      ),
    itemCount(): number {
      return this.retailItemCount + this.wholesaleItemCount
    },

    retailSubtotal: (state) =>
      state.items.reduce((sum, item) => sum + item.product.price * item.qty, 0),

    wholesaleSubtotal: (state) =>
      state.wholesalePackages.reduce(
        (sum, pkg) =>
          sum +
          pkg.rows.reduce((rSum, row) => rSum + row.qty * pkg.pricePerPcs, 0),
        0
      ),

    subtotal(): number {
      return this.retailSubtotal + this.wholesaleSubtotal
    },

    wholesaleDiscount(): number {
      let totalSavings = 0
      for (const item of this.items) {
        const pricing = calculateItemPrice(item.product.price, item.qty)
        if (pricing.isWholesale) {
          totalSavings += pricing.totalSavings
        }
      }
      return totalSavings
    },

    total(): number {
      const discountedSubtotal = Math.max(0, this.subtotal - this.voucherDiscount)
      return discountedSubtotal + this.shippingCost
    },

    isEmpty: (state) => state.items.length === 0 && state.wholesalePackages.length === 0,
  },

  actions: {
    addItem(product: Product, size: string, qty = 1, colorOverride?: string) {
      const color = colorOverride || product.color
      const existing = this.items.find(
        item => item.productId === product.id && item.size === size && item.product.color === color
      )
      if (existing) {
        existing.qty += qty
      } else {
        this.items.push({ productId: product.id, product: { ...product, color }, size, qty })
      }
      this.isOpen = true
    },

    removeItem(productId: string, size: string) {
      this.items = this.items.filter(
        item => !(item.productId === productId && item.size === size)
      )
    },

    updateQty(productId: string, size: string, qty: number) {
      const item = this.items.find(
        item => item.productId === productId && item.size === size
      )
      if (item) {
        if (qty <= 0) {
          this.removeItem(productId, size)
        } else {
          item.qty = qty
        }
      }
    },

    addWholesalePackage(pkg: WholesalePackageItem) {
      this.wholesalePackages.push(pkg)
      this.isOpen = true
    },

    removeWholesalePackage(packageId: string) {
      this.wholesalePackages = this.wholesalePackages.filter(p => p.id !== packageId)
    },

    async applyVoucher(code: string): Promise<{ success: boolean; message: string }> {
      const res = await validateVoucher(code, this.subtotal)
      if (res.valid) {
        this.voucherCode = res.code || code.toUpperCase()
        this.voucherDiscount = res.discountAmount || 0
        return { success: true, message: res.message }
      }
      return { success: false, message: res.message }
    },

    removeVoucher() {
      this.voucherCode = ''
      this.voucherDiscount = 0
    },

    async setShippingEstimate(city: string, courierName?: string) {
      this.destinationCity = city
      if (courierName) {
        this.selectedCourier = courierName
      }
      const rates = await fetchShippingRates(city)
      if (rates && rates.length > 0) {
        const match = rates.find(r => r.courier === this.selectedCourier) || rates[0]
        this.shippingCost = match ? match.cost : 15000
      } else {
        this.shippingCost = 15000
      }
    },

    clearCart() {
      this.items = []
      this.wholesalePackages = []
      this.voucherCode = ''
      this.voucherDiscount = 0
      this.shippingCost = 0
    },

    openCart() { this.isOpen = true },
    closeCart() { this.isOpen = false },
    toggleCart() { this.isOpen = !this.isOpen },
  },

  persist: {
    storage: typeof window !== 'undefined' ? localStorage : undefined,
    pick: ['items', 'wholesalePackages', 'voucherCode', 'voucherDiscount', 'destinationCity', 'shippingCost', 'selectedCourier'],
  },
})
