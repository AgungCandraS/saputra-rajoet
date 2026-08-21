export interface ColorVariantItem {
  name: string
  hex?: string
  imageUrl?: string
}

export interface SizeChartRow {
  size: string
  panjangBaju: string
  lebarDada: string
  panjangLengan: string
  lingkarPinggul?: string
}

export interface ProductVariant {
  id?: number
  productId?: string
  warna: string
  colorHex?: string
  image?: string
  ukuran: string
  stock: number
  sku?: string
  priceOverride?: number
}

export interface ProductImage {
  id?: number
  productId?: string
  url: string
  sortOrder?: number
}

export interface Product {
  id: string
  title: string
  slug: string
  sku?: string
  price: number
  basePrice?: number
  originalPrice?: number
  images: string[]
  category: 'baju' | 'celana' | 'rok' | 'aksesoris' | string
  categoryLabel: string
  color: string
  colorHex: string
  colorVariants?: ColorVariantItem[]
  sizes: string[]
  sizeChart?: SizeChartRow[]
  gauge: string
  material?: string
  materialTags: string[]
  description: string
  careDetails: string
  shippingReturns: string
  shopeeUrl?: string
  tiktokUrl?: string
  isNew?: boolean
  isBestSeller?: boolean
  isActive?: boolean
  stock: number
  status?: 'aktif' | 'draf'
  variants?: ProductVariant[]
  productImages?: ProductImage[]
}

export interface VoucherData {
  id: string
  code: string
  type: 'persen' | 'nominal' | 'percentage' | 'percent' | 'fixed' | string
  value: number
  minSpend?: number
  maxDiscount?: number
  validUntil?: string
  validFrom?: string
  usageLimit?: number
  usedCount?: number
  targetScope?: string
  target?: string
  isActive?: boolean
  active?: boolean
}

export interface Category {
  id: string
  label: string
  slug: string
  count?: number
  image?: string
}

export interface CartItem {
  productId: string
  product: Product
  size: string
  qty: number
}

export interface WishlistItem {
  productId: string
  product: Product
}

// ─── ORDER TYPES ──────────────────────────────────────────────────────────────

export type OrderStatus = 'Baru' | 'Dibayar' | 'Diproses' | 'Dikirim' | 'Selesai' | 'Dibatalkan' | 'diterima' | 'diproses' | 'dikirim' | 'selesai'

export interface OrderStatusHistory {
  status: OrderStatus
  note: string
  occurredAt: string
}

export interface OrderItem {
  id?: number
  productId: string
  title: string
  image?: string
  colorName?: string
  colorHex?: string
  size: string
  qty: number
  price: number
  discountApplied?: number
  subtotal?: number
  isWholesale?: boolean
}

/** Retail order as stored in the public-facing tracking system */
export interface Order {
  id: string
  orderNumber: string
  customerId?: string
  orderType?: 'retail' | 'wholesale'
  source?: string
  customerName: string
  email: string
  whatsapp: string
  customerPhone?: string
  customerAddress?: string
  shippingAddress?: string
  customerCity?: string
  subtotal?: number
  discountAmount?: number
  voucherCode?: string
  shippingCost?: number
  total?: number
  totalAmount?: number
  status: OrderStatus
  paymentStatus?: string
  paymentMethod?: string
  courier: string
  courierService?: string
  resiNumber: string
  trackingNumber?: string
  estimatedArrival: string
  items: OrderItem[]
  statusHistory: OrderStatusHistory[]
  createdAt: string
  invoiceUrl?: string
  midtransOrderId?: string
  midtransTransactionId?: string
  transactionStatus?: string
  paymentDetails?: PaymentDetailsObject
  payment?: PaymentObject
  courierObj?: CourierObject
  biteshipOrderId?: string
  biteshipWaybillId?: string
  biteshipTrackingId?: string
  pickupStatus?: string
  shipmentError?: string
}

export interface BiteshipTrackingCheckpoint {
  service_type?: string
  status: string
  note: string
  updated_at: string
}

export interface BiteshipLiveOrderData {
  success?: boolean
  id?: string
  status?: string
  message?: string
  cancellation_reason?: string
  courier?: {
    company?: string
    name?: string
    type?: string
    tracking_id?: string
    waybill_id?: string
    link?: string
    driver_name?: string
    driver_phone?: string
    driver_photo_url?: string
    driver_plate_number?: string
    history?: BiteshipTrackingCheckpoint[]
  }
}

// ─── ADMIN-SPECIFIC ORDER & CUSTOMER TYPES ────────────────────────────────────

export interface PaymentDetailsObject {
  paymentType?: string
  bank?: string
  vaNumber?: string
  billKey?: string
  billerCode?: string
  qrString?: string
  qrUrl?: string
  deeplinkUrl?: string
  redirectUrl?: string
  cardToken?: string
  maskedCard?: string
  cstore?: string
  cstoreCode?: string
}

export type PaymentMethod = 'BCA' | 'BRI' | 'Mandiri' | 'BNI' | 'Permata' | 'Midtrans' | 'COD' | 'Transfer Manual' | string
export type PaymentStatus = 'lunas' | 'paid' | 'menunggu' | 'unpaid' | 'gagal' | 'failed' | 'refund'

export interface PaymentObject {
  method: PaymentMethod
  status: PaymentStatus
  transactionId: string
  paidAt?: string
}

export interface GatewayStatusResponse {
  paymentGateway: {
    provider: string
    connected: boolean
    isProduction: boolean
    statusDisplay: string
  }
  shippingGateway: {
    provider: string
    connected: boolean
    statusDisplay: string
  }
}

export type CourierName = 'J&T Express' | 'Sicepat' | 'JNE' | 'Pos Indonesia' | 'GoSend' | string
export type CourierService = 'REG' | 'HALU' | 'OKE' | 'YES' | 'Reguler' | 'Kilat Khusus' | 'Sameday' | string

export interface CourierObject {
  name: CourierName | string
  service: CourierService | string
  trackingNumber: string
  shippingCost: number
  originCity?: string
  destinationCity?: string
}

export interface AdminOrder extends Order {
  customerCity?: string
}

export interface CustomerAddress {
  id?: number
  customerId?: string
  addressLine?: string
  street?: string
  fullAddress?: string
  city: string
  province: string
  postalCode: string
  isPrimary?: boolean
}

export interface CustomerData {
  id: string
  name: string
  email: string
  phone: string
  customerType: 'retail' | 'reseller' | string
  type?: string
  city?: string
  province?: string
  address?: string
  addresses?: CustomerAddress[]
  totalOrders?: number
  totalSpent?: number
  totalSpend?: number
  createdAt: string
  joinedAt?: string
  avatarInitials?: string
  orders?: Order[]
  orderHistory?: {
    id?: string | number
    orderNumber: string
    date: string
    total: number
    status: OrderStatus | string
  }[]
}

export interface ShippingRate {
  id?: number
  origin: string
  destination: string
  weight: number
  courier: string
  service: string
  cost: number
  estimatedDays: string
}

// ─── WHOLESALE / RESELLER ORDER TYPES ────────────────────────────────────────

export type WholesaleOrderStatus = 'menunggu-dp' | 'diproduksi' | 'siap-kirim' | 'selesai'
export type ResellerTier = 'Standard' | 'Premium Partner' | 'Sustainable Focus' | string

export interface WholesaleOrderItem {
  productId: string
  title: string
  image?: string
  colorName?: string
  colorHex?: string
  color?: string
  qtyDozen?: number
  quantityDozen?: number
  pricePerDozen: number
  pricePerPcs?: number
  price?: number
  subtotal: number
}

export interface WholesaleOrder {
  id: string
  orderNumber: string
  resellerId: string
  resellerName: string
  resellerTier: ResellerTier
  resellerCity?: string
  contactPerson?: string
  contactWhatsapp?: string
  whatsapp?: string
  shippingAddress?: string
  status: WholesaleOrderStatus
  items: WholesaleOrderItem[]
  totalAmount: number
  totalQuantityDozen?: number
  shippingCost?: number
  resiNumber?: string
  dpAmount?: number
  dpPaid?: boolean
  dpPaidAt?: string
  pelunasanPaid?: boolean
  pelunasanPaidAt?: string
  readyAt?: string
  productionStartDate?: string
  productionDays?: number
  courier?: any
  moqCompliant?: boolean
  createdAt: string
}

export interface AdminReseller {
  id: string
  name: string
  city: string
  province?: string
  phone?: string
  totalSpend?: number
  joinedAt?: string
  tier: ResellerTier
  totalSales?: number
  lastRestockAt?: string
  contactPerson?: string
  whatsapp?: string
  avatar?: string
  tags?: string[]
  isPending?: boolean
}

export type Reseller = AdminReseller

export interface WholesaleTier {
  id: string
  name: string
  badge?: string
  minQty: number
  minQtyDozen?: number
  pricePerUnit?: number
  pricePerPiece?: string
  pricePerPcs?: number
  discountPct?: number
  discountVsRetailPercent?: number
  active?: boolean
  isActive?: boolean
  perks?: string[]
  description?: string
  isPopular?: boolean
}

export interface StoreSettings {
  storeName: string
  tagline: string
  address: string
  whatsappNumber: string
  whatsappDisplay: string
  whatsappGreeting?: string
  shopeeStoreUrl?: string
  tiktokStoreUrl?: string
  logoUrl?: string
  accentColor?: string
  bannerImages?: string[]
  couriers?: {
    icon: string
    name: string
    tier: string
    checked: boolean
  }[]
}

export interface ContactFormData {
  namaLengkap: string
  email: string
  subjek: string
  pesan: string
}

export interface PaginationMeta {
  total: number
  page: number
  limit: number
}

export interface ApiResponse<T> {
  data: T
  meta?: PaginationMeta
}

export interface ProductFilters {
  category?: string
  color?: string
  size?: string
  sort?: 'newest' | 'price-asc' | 'price-desc' | 'popular' | string
  page?: number
  limit?: number
  query?: string
  q?: string
  search?: string
}

export interface LoginResponse {
  token: string
  email: string
  name?: string
  role?: string
}

// ─── ADMIN DASHBOARD & ANALYTICS TYPES ────────────────────────────────────────

export interface AdminStatCard {
  label: string
  value: string
  trend: string
  trendUp: boolean
  type: 'sales' | 'orders' | 'resellers' | 'product'
}

export interface SalesChartPoint {
  label: string
  value: number
  isHighlight?: boolean
}

export interface SalesTimeSeriesPoint {
  day?: string
  value?: number
  percent?: number
  label?: string
  amount?: number
}

export interface TopProductRanked {
  id?: string
  name: string
  sold: number
  revenue: number
  image?: string
  category?: string
  contributionPct?: number
}

export interface AdminStatsRecentOrder {
  id: string
  orderNumber: string
  customerName: string
  customerCity?: string
  total: number
  status: OrderStatus | string
  createdAt: string
}

export interface AdminStatsData {
  totalSales: number
  newOrdersCount: number
  processingOrdersCount: number
  lowStockCount: number
  activeOrdersCount: number
  resellersCount: number
  growthPct: number
  recentOrders: AdminStatsRecentOrder[]
  chartData: { label: string; sales: number }[]
  topProducts: TopProductRanked[]
}

export interface AnalyticsOverview {
  totalPenjualan: number
  growthPct?: number
  jumlahOrderSelesai: number
  retailOrdersCount?: number
  wholesaleOrdersCount?: number
  rataRataNilaiOrder: number
  salesPoints?: SalesTimeSeriesPoint[]
  salesTimeSeries?: SalesTimeSeriesPoint[]
  rankedProducts?: TopProductRanked[]
  topProducts?: TopProductRanked[]
}
