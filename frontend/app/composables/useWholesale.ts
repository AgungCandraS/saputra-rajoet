import { ref, computed } from 'vue'
import type { WholesaleTier, Product } from '~/types'
import { useResellerAuthStore } from '~/stores/resellerAuth'

interface BuilderSelection {
  productId: string
  product: Product
  qty: number
}

export function useWholesale() {
  const tiers = ref<WholesaleTier[]>([])
  const products = ref<Product[]>([])
  const isLoading = ref(false)
  const currentStep = ref<1 | 2 | 3>(1)
  const selectedTier = ref<WholesaleTier | null>(null)
  const selections = ref<BuilderSelection[]>([])
  const categoryFilter = ref<string>('semua')
  const isSubmitting = ref(false)
  const orderNumber = ref('')

  const authStore = useResellerAuthStore()

  const getBaseUrl = () => {
    try {
      const runtimeConfig = useRuntimeConfig()
      return runtimeConfig.public.baseUrl || 'http://localhost:8080'
    } catch (e) {
      return 'http://localhost:8080'
    }
  }

  async function loadTiers() {
    isLoading.value = true
    try {
      tiers.value = await $fetch<WholesaleTier[]>(`${getBaseUrl()}/api/wholesale/tiers`)
      // Load products for the builder step
      const prodRes = await $fetch<any>(`${getBaseUrl()}/api/products?limit=100`)
      products.value = prodRes.data || []
    } catch (e) {
      console.error('Failed to load wholesale tiers or products:', e)
    } finally {
      isLoading.value = false
    }
  }

  const availableProducts = computed(() => {
    if (categoryFilter.value === 'semua') return products.value
    return products.value.filter(p => p.category === categoryFilter.value)
  })

  const totalSelected = computed(() =>
    selections.value.reduce((sum, s) => sum + s.qty, 0)
  )

  const totalPrice = computed(() => {
    if (!selectedTier.value) return 0
    const retail = selections.value.reduce(
      (sum, s) => sum + s.product.price * s.qty, 0
    )
    
    // Tier discount only applies for logged in verified resellers.
    // Guest wholesale checkout gets retail pricing (100% price).
    if (authStore.isAuthenticated && authStore.reseller) {
      const discount = selectedTier.value.discountPct ?? selectedTier.value.discountVsRetailPercent ?? 0
      return retail * (1 - discount / 100)
    }
    return retail
  })

  function selectTier(tier: WholesaleTier) {
    selectedTier.value = tier
    currentStep.value = 2
  }

  function addProduct(product: Product) {
    const existing = selections.value.find(s => s.productId === product.id)
    if (existing) {
      existing.qty += 1
    } else {
      selections.value.push({ productId: product.id, product, qty: 1 })
    }
  }

  function updateQty(productId: string, qty: number) {
    const item = selections.value.find(s => s.productId === productId)
    if (item) {
      if (qty <= 0) {
        selections.value = selections.value.filter(s => s.productId !== productId)
      } else {
        item.qty = qty
      }
    }
  }

  function meetsMinQty(): boolean {
    if (!selectedTier.value) return false
    return totalSelected.value >= selectedTier.value.minQty
  }

  async function submitWholesaleOrder(contactInfo: { name: string; phone: string; city: string }) {
    isSubmitting.value = true
    try {
      const generatedOrderNum = 'GR-' + Math.floor(1000 + Math.random() * 9000)
      orderNumber.value = generatedOrderNum

      const orderPayload: any = {
        orderNumber: generatedOrderNum,
        resellerName: contactInfo.name,
        resellerTier: selectedTier.value?.name || 'Standard',
        resellerCity: contactInfo.city,
        contactPerson: contactInfo.name,
        contactWhatsapp: contactInfo.phone,
        status: 'menunggu-dp',
        totalAmount: totalPrice.value,
        dpAmount: Math.floor(totalPrice.value * 0.5),
        dpPaid: false,
        moqCompliant: meetsMinQty(),
        items: selections.value.map(s => ({
          productId: s.productId,
          title: s.product.title,
          image: s.product.images?.[0] || '',
          colorName: s.product.color || 'Default',
          colorHex: s.product.colorHex || '#000000',
          qtyDozen: Math.ceil(s.qty / 12),
          pricePerDozen: s.product.price * 12,
          subtotal: s.product.price * s.qty
        }))
      }

      if (authStore.isAuthenticated && authStore.reseller) {
        orderPayload.resellerId = authStore.reseller.id
        orderPayload.resellerTier = authStore.reseller.tier
      } else {
        orderPayload.resellerId = 'guest'
      }

      await $fetch(`${getBaseUrl()}/api/wholesale/orders`, {
        method: 'POST',
        body: orderPayload
      })

      currentStep.value = 3
    } catch (e) {
      console.error('Failed to submit wholesale order:', e)
    } finally {
      isSubmitting.value = false
    }
  }

  function goToCheckout() {
    currentStep.value = 3
  }

  function reset() {
    currentStep.value = 1
    selectedTier.value = null
    selections.value = []
    categoryFilter.value = 'semua'
    orderNumber.value = ''
  }

  return {
    tiers,
    products,
    isLoading,
    isSubmitting,
    orderNumber,
    currentStep,
    selectedTier,
    selections,
    categoryFilter,
    availableProducts,
    totalSelected,
    totalPrice,
    loadTiers,
    selectTier,
    addProduct,
    updateQty,
    meetsMinQty,
    goToCheckout,
    submitWholesaleOrder,
    reset,
  }
}
