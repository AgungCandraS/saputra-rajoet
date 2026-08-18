import type { WholesaleTier } from '~/types'

export type { WholesaleTier }

export const DEFAULT_WHOLESALE_TIERS: WholesaleTier[] = [
  {
    id: 'tier-12',
    name: '1 Lusin (12 pcs)',
    minQty: 12,
    minQtyDozen: 1,
    pricePerPcs: 78000,
    pricePerUnit: 78000,
    pricePerPiece: 'Rp 78.000',
    discountPct: 18,
    discountVsRetailPercent: 18,
    isPopular: false,
    active: true,
    isActive: true,
    description: 'Cocok untuk toko kecil & pemula',
    perks: ['Bebas Mix & Match semua model produk', 'Bebas pilih warna & ukuran per pcs', 'Prioritas produksi 3–5 hari kerja'],
  },
  {
    id: 'tier-24',
    name: '2 Lusin (24 pcs)',
    minQty: 24,
    minQtyDozen: 2,
    pricePerPcs: 72000,
    pricePerUnit: 72000,
    pricePerPiece: 'Rp 72.000',
    discountPct: 24,
    discountVsRetailPercent: 24,
    isPopular: true,
    active: true,
    isActive: true,
    description: 'Paling laris untuk reseller aktif',
    perks: ['Bebas Mix & Match semua model produk', 'Bebas pilih warna & ukuran per pcs', 'Prioritas QC & Packing', 'Gratis Label Hangtag'],
  },
  {
    id: 'tier-36',
    name: '3 Lusin (36 pcs)',
    minQty: 36,
    minQtyDozen: 3,
    pricePerPcs: 65000,
    pricePerUnit: 65000,
    pricePerPiece: 'Rp 65.000',
    discountPct: 31,
    discountVsRetailPercent: 31,
    isPopular: false,
    active: true,
    isActive: true,
    description: 'Keuntungan maksimal untuk distributor',
    perks: ['Harga Pabrik Langsung', 'Free Ongkir Jawa & Bali', 'Custom Tag Brand Sendiri', 'Dukungan Retur Cacat 100%'],
  },
]

export interface PricingResult {
  unitPrice: number
  retailUnitPrice: number
  isWholesale: boolean
  tierLabel: string
  totalPrice: number
  totalSavings: number
}

/**
 * Calculates item pricing based on quantity and wholesale breakpoints.
 */
export function calculateItemPrice(baseRetailPrice: number, qty: number, wholesalePriceOverride?: number): PricingResult {
  if (qty >= 24) {
    const unitPrice = wholesalePriceOverride ? Math.min(wholesalePriceOverride, 72000) : Math.round(baseRetailPrice * 0.76)
    return {
      unitPrice,
      retailUnitPrice: baseRetailPrice,
      isWholesale: true,
      tierLabel: 'Grosir (24+ pcs)',
      totalPrice: unitPrice * qty,
      totalSavings: (baseRetailPrice - unitPrice) * qty,
    }
  }

  if (qty >= 6) {
    const unitPrice = wholesalePriceOverride || Math.round(baseRetailPrice * 0.82)
    return {
      unitPrice,
      retailUnitPrice: baseRetailPrice,
      isWholesale: true,
      tierLabel: 'Grosir (6+ pcs)',
      totalPrice: unitPrice * qty,
      totalSavings: (baseRetailPrice - unitPrice) * qty,
    }
  }

  return {
    unitPrice: baseRetailPrice,
    retailUnitPrice: baseRetailPrice,
    isWholesale: false,
    tierLabel: 'Eceran (1–5 pcs)',
    totalPrice: baseRetailPrice * qty,
    totalSavings: 0,
  }
}

/**
 * Gets wholesale unit price based on package tier or total quantity.
 */
export function getWholesaleUnitPriceForTier(tier: WholesaleTier, productRetailPrice: number): number {
  const price = tier.pricePerPcs ?? tier.pricePerUnit ?? 0
  if (price > 0) {
    return price
  }
  const discount = tier.discountVsRetailPercent ?? tier.discountPct ?? 0
  const discountFactor = (100 - discount) / 100
  return Math.round(productRetailPrice * discountFactor)
}

/**
 * Formats IDR currency in JetBrains Mono font context.
 */
export function formatRupiah(amount: number): string {
  return new Intl.NumberFormat('id-ID', {
    style: 'currency',
    currency: 'IDR',
    maximumFractionDigits: 0,
  }).format(amount)
}

