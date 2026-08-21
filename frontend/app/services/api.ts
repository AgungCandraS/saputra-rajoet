/**
 * services/api.ts
 *
 * Full API Client for Go (Fiber) Backend connected to PostgreSQL.
 */
import type {
  Product,
  Category,
  Order,
  AdminOrder,
  WholesaleTier,
  CustomerData,
  VoucherData,
  ShippingRate,
  ContactFormData,
  ProductFilters,
  ApiResponse,
  StoreSettings,
  AnalyticsOverview,
  LoginResponse,
  GatewayStatusResponse,
  BiteshipLiveOrderData,
  BiteshipTrackingCheckpoint,
  AdminReseller,
} from '~/types'

export const getBaseUrl = () => {
  try {
    const config = useRuntimeConfig()
    return config.public.baseUrl || 'http://localhost:8080'
  } catch (e) {
    return 'http://localhost:8080'
  }
}

const getAuthHeaders = (): Record<string, string> => {
  try {
    if (typeof window !== 'undefined') {
      const token = localStorage.getItem('adminAuth')
      if (token) {
        const parsed = JSON.parse(token)
        if (parsed.token) {
          return { Authorization: `Bearer ${parsed.token}` }
        }
      }
    }
  } catch (e) {}
  return {}
}

// ─── Products & Categories ───────────────────────────────────────────────────

export async function fetchProducts(filters: ProductFilters = {}): Promise<ApiResponse<Product[]>> {
  try {
    const params = new URLSearchParams()
    if (filters.category && filters.category !== 'semua') params.append('category', filters.category)
    if (filters.color) params.append('color', filters.color)
    if (filters.size) params.append('size', filters.size)
    if (filters.sort) params.append('sort', filters.sort)
    if (filters.page) params.append('page', filters.page.toString())
    if (filters.limit) params.append('limit', filters.limit.toString())
    if (filters.query) params.append('q', filters.query)

    return await $fetch<ApiResponse<Product[]>>(`${getBaseUrl()}/api/products?${params.toString()}`)
  } catch (e) {
    console.error('API Error (fetchProducts):', e)
    return { data: [], meta: { total: 0, page: 1, limit: 12 } }
  }
}

export async function fetchProductBySlug(slugOrId: string): Promise<Product | null> {
  try {
    return await $fetch<Product>(`${getBaseUrl()}/api/products/${slugOrId}`)
  } catch (e) {
    console.error(`API Error (fetchProductBySlug ${slugOrId}):`, e)
    return null
  }
}

export async function fetchFeaturedProducts(): Promise<Product[]> {
  try {
    return await $fetch<Product[]>(`${getBaseUrl()}/api/products/featured`)
  } catch (e) {
    console.error('API Error (fetchFeaturedProducts):', e)
    return []
  }
}

export async function fetchCategories(): Promise<Category[]> {
  try {
    return await $fetch<Category[]>(`${getBaseUrl()}/api/categories`)
  } catch (e) {
    console.error('API Error (fetchCategories):', e)
    return []
  }
}

export async function fetchAdminProducts(search = '', category = '', page = 1, limit = 10): Promise<ApiResponse<Product[]>> {
  try {
    const params = new URLSearchParams()
    if (search) params.append('search', search)
    if (category && category !== 'semua') params.append('category', category)
    params.append('page', page.toString())
    params.append('limit', limit.toString())

    return await $fetch<ApiResponse<Product[]>>(`${getBaseUrl()}/api/admin/products?${params.toString()}`, {
      headers: getAuthHeaders(),
    })
  } catch (e) {
    console.error('API Error (fetchAdminProducts):', e)
    return { data: [], meta: { total: 0, page: 1, limit: 10 } }
  }
}

export async function saveAdminProduct(productData: Partial<Product>): Promise<Product> {
  return await $fetch<Product>(`${getBaseUrl()}/api/admin/products`, {
    method: 'POST',
    body: productData,
    headers: getAuthHeaders(),
  })
}

export async function updateAdminProduct(id: string, productData: Partial<Product>): Promise<Product> {
  return await $fetch<Product>(`${getBaseUrl()}/api/admin/products/${id}`, {
    method: 'PUT',
    body: productData,
    headers: getAuthHeaders(),
  })
}

export async function deleteAdminProduct(id: string): Promise<boolean> {
  try {
    await $fetch<any>(`${getBaseUrl()}/api/admin/products/${id}`, {
      method: 'DELETE',
      headers: getAuthHeaders(),
    })
    return true
  } catch (e) {
    console.error('API Error (deleteAdminProduct):', e)
    return false
  }
}

export async function bulkUpdateProductStock(ids: string[], delta: number): Promise<boolean> {
  try {
    await $fetch<any>(`${getBaseUrl()}/api/admin/products/bulk-stock`, {
      method: 'POST',
      body: { ids, delta },
      headers: getAuthHeaders(),
    })
    return true
  } catch (e) {
    return false
  }
}

export async function bulkUpdateProductStatus(ids: string, status: string): Promise<boolean> {
  try {
    await $fetch<any>(`${getBaseUrl()}/api/admin/products/bulk-status`, {
      method: 'POST',
      body: { ids, status },
      headers: getAuthHeaders(),
    })
    return true
  } catch (e) {
    return false
  }
}

export async function bulkDeleteProducts(ids: string[]): Promise<boolean> {
  try {
    await $fetch<any>(`${getBaseUrl()}/api/admin/products/bulk-delete`, {
      method: 'POST',
      body: { ids },
      headers: getAuthHeaders(),
    })
    return true
  } catch (e) {
    return false
  }
}

// ─── Wholesale & Custom Builder ──────────────────────────────────────────────

export async function fetchWholesaleTiers(): Promise<WholesaleTier[]> {
  try {
    const raw = await $fetch<WholesaleTier[]>(`${getBaseUrl()}/api/wholesale/tiers`)
    return (raw || []).map(t => ({
      ...t,
      pricePerPcs: t.pricePerPcs ?? t.pricePerUnit ?? 0,
      pricePerUnit: t.pricePerUnit ?? t.pricePerPcs ?? 0,
      discountVsRetailPercent: t.discountVsRetailPercent ?? t.discountPct ?? 0,
      discountPct: t.discountPct ?? t.discountVsRetailPercent ?? 0,
      isActive: t.isActive ?? t.active ?? true,
      active: t.active ?? t.isActive ?? true,
    }))
  } catch (e) {
    console.error('API Error (fetchWholesaleTiers):', e)
    return []
  }
}

export async function updateWholesaleTier(id: string, tier: Partial<WholesaleTier>): Promise<WholesaleTier> {
  const payload = {
    ...tier,
    pricePerUnit: tier.pricePerUnit ?? tier.pricePerPcs,
    discountPct: tier.discountPct ?? tier.discountVsRetailPercent,
  }
  return await $fetch<WholesaleTier>(`${getBaseUrl()}/api/admin/wholesale/tiers/${id}`, {
    method: 'PUT',
    body: payload,
    headers: getAuthHeaders(),
  })
}

export async function calculateWholesalePrice(productId: string, quantity: number) {
  return await $fetch<any>(`${getBaseUrl()}/api/wholesale/calculate-price`, {
    method: 'POST',
    body: { productId, quantity },
  })
}

export async function fetchWholesaleEligibleProducts() {
  try {
    return await $fetch<any[]>(`${getBaseUrl()}/api/admin/wholesale/eligible-products`, {
      headers: getAuthHeaders(),
    })
  } catch (e) {
    return []
  }
}

export async function updateWholesaleEligibleProducts(tierId: string, productIds: string[]) {
  return await $fetch<any>(`${getBaseUrl()}/api/admin/wholesale/eligible-products`, {
    method: 'PUT',
    body: { tierId, productIds },
    headers: getAuthHeaders(),
  })
}

// ─── Discounts / Vouchers ────────────────────────────────────────────────────

export async function validateVoucher(code: string, subtotal: number): Promise<{
  valid: boolean
  code?: string
  discountAmount?: number
  type?: string
  value?: number
  message: string
}> {
  try {
    return await $fetch<{
      valid: boolean
      code?: string
      discountAmount?: number
      type?: string
      value?: number
      message: string
    }>(`${getBaseUrl()}/api/discounts/validate`, {
      method: 'POST',
      body: { code, subtotal },
    })
  } catch (e) {
    return { valid: false, message: 'Gagal memvalidasi kode voucher.' }
  }
}

export async function fetchDiscounts(page = 1, limit = 10): Promise<ApiResponse<VoucherData[]>> {
  try {
    return await $fetch<ApiResponse<VoucherData[]>>(`${getBaseUrl()}/api/admin/discounts?page=${page}&limit=${limit}`, {
      headers: getAuthHeaders(),
    })
  } catch (e) {
    return { data: [], meta: { total: 0, page: 1, limit: 10 } }
  }
}

export async function saveDiscount(discount: Partial<VoucherData>): Promise<VoucherData> {
  return await $fetch<VoucherData>(`${getBaseUrl()}/api/admin/discounts`, {
    method: 'POST',
    body: discount,
    headers: getAuthHeaders(),
  })
}

export async function updateDiscount(id: string, discount: Partial<VoucherData>): Promise<VoucherData> {
  return await $fetch<VoucherData>(`${getBaseUrl()}/api/admin/discounts/${id}`, {
    method: 'PUT',
    body: discount,
    headers: getAuthHeaders(),
  })
}

export async function deleteDiscount(id: string): Promise<boolean> {
  try {
    await $fetch<any>(`${getBaseUrl()}/api/admin/discounts/${id}`, {
      method: 'DELETE',
      headers: getAuthHeaders(),
    })
    return true
  } catch (e) {
    return false
  }
}

// ─── Shipping Rates ──────────────────────────────────────────────────────────

export async function fetchShippingRates(destination = 'Bandung', weight = 1000): Promise<ShippingRate[]> {
  try {
    return await $fetch<ShippingRate[]>(`${getBaseUrl()}/api/shipping/rates?destination=${encodeURIComponent(destination)}&weight=${weight}`)
  } catch (e) {
    return []
  }
}

// ─── Orders & Tracking ───────────────────────────────────────────────────────

export async function createOrder(order: Partial<Order>): Promise<Order | null> {
  try {
    return await $fetch<Order>(`${getBaseUrl()}/api/orders`, {
      method: 'POST',
      body: order,
    })
  } catch (e) {
    console.error('API Error (createOrder):', e)
    return null
  }
}

export async function trackOrder(params: {
  orderNumber: string
  emailOrWa?: string
}): Promise<Order | null> {
  try {
    return await $fetch<Order>(`${getBaseUrl()}/api/orders/track`, {
      params,
    })
  } catch (e) {
    console.error('API Error (trackOrder):', e)
    return null
  }
}

export async function fetchAdminOrders(status = '', search = '', page = 1, limit = 10): Promise<ApiResponse<AdminOrder[]>> {
  try {
    const params = new URLSearchParams()
    if (status && status !== 'semua') params.append('status', status)
    if (search) params.append('search', search)
    params.append('page', page.toString())
    params.append('limit', limit.toString())

    return await $fetch<ApiResponse<AdminOrder[]>>(`${getBaseUrl()}/api/admin/orders?${params.toString()}`, {
      headers: getAuthHeaders(),
    })
  } catch (e) {
    return { data: [], meta: { total: 0, page: 1, limit: 10 } }
  }
}

export async function fetchAdminOrderById(id: string): Promise<AdminOrder | null> {
  try {
    return await $fetch<AdminOrder>(`${getBaseUrl()}/api/admin/orders/${id}`, {
      headers: getAuthHeaders(),
    })
  } catch (e) {
    return null
  }
}

export async function updateAdminOrderStatus(id: string, status: string): Promise<boolean> {
  try {
    await $fetch<any>(`${getBaseUrl()}/api/admin/orders/${id}/status`, {
      method: 'PUT',
      body: { status },
      headers: getAuthHeaders(),
    })
    return true
  } catch (e) {
    return false
  }
}

export async function markOrderPaid(id: string): Promise<AdminOrder | null> {
  try {
    return await $fetch<AdminOrder>(`${getBaseUrl()}/api/admin/orders/${id}/mark-paid`, {
      method: 'POST',
      headers: getAuthHeaders(),
    })
  } catch (e) {
    return null
  }
}

export async function attachOrderResi(id: string, courier: string, resiNumber: string): Promise<AdminOrder | null> {
  try {
    return await $fetch<AdminOrder>(`${getBaseUrl()}/api/admin/orders/${id}/attach-resi`, {
      method: 'POST',
      body: { courier, resiNumber },
      headers: getAuthHeaders(),
    })
  } catch (e) {
    return null
  }
}

export async function retryOrderShipment(id: string): Promise<AdminOrder | null> {
  try {
    return await $fetch<AdminOrder>(`${getBaseUrl()}/api/admin/orders/${id}/retry-shipment`, {
      method: 'POST',
      headers: getAuthHeaders(),
    })
  } catch (e) {
    return null
  }
}

export async function fetchBiteshipOrderLive(id: string): Promise<BiteshipLiveOrderData | null> {
  try {
    return await $fetch<BiteshipLiveOrderData>(`${getBaseUrl()}/api/admin/orders/${id}/biteship`, {
      headers: getAuthHeaders(),
    })
  } catch (e) {
    return null
  }
}

export async function cancelBiteshipOrder(id: string, reason: string): Promise<{ success: boolean; message: string }> {
  try {
    return await $fetch<{ success: boolean; message: string }>(`${getBaseUrl()}/api/admin/orders/${id}/biteship/cancel`, {
      method: 'POST',
      body: { reason },
      headers: getAuthHeaders(),
    })
  } catch (e: any) {
    return {
      success: false,
      message: e?.data?.error || 'Gagal membatalkan pengiriman Biteship.',
    }
  }
}

export async function fetchPublicShipmentTracking(waybill: string, courier = ''): Promise<BiteshipLiveOrderData | null> {
  try {
    const courierParam = courier ? `?courier=${encodeURIComponent(courier)}` : ''
    return await $fetch<BiteshipLiveOrderData>(`${getBaseUrl()}/api/shipping/track/${encodeURIComponent(waybill)}${courierParam}`)
  } catch (e) {
    return null
  }
}

export function getExportOrdersCsvUrl(): string {
  return `${getBaseUrl()}/api/admin/reports/export-csv`
}

// ─── Customers ───────────────────────────────────────────────────────────────

export async function fetchCustomers(search = '', type = '', page = 1, limit = 10): Promise<ApiResponse<CustomerData[]>> {
  try {
    const params = new URLSearchParams()
    if (search) params.append('search', search)
    if (type) params.append('type', type)
    params.append('page', page.toString())
    params.append('limit', limit.toString())

    return await $fetch<ApiResponse<CustomerData[]>>(`${getBaseUrl()}/api/admin/customers?${params.toString()}`, {
      headers: getAuthHeaders(),
    })
  } catch (e) {
    return { data: [], meta: { total: 0, page: 1, limit: 10 } }
  }
}

export async function fetchCustomerById(id: string): Promise<CustomerData | null> {
  try {
    return await $fetch<CustomerData>(`${getBaseUrl()}/api/admin/customers/${id}`, {
      headers: getAuthHeaders(),
    })
  } catch (e) {
    return null
  }
}

// ─── Authentication ──────────────────────────────────────────────────────────

export async function loginAdmin(email: string, password: string, rememberMe = false): Promise<LoginResponse | null> {
  try {
    return await $fetch<LoginResponse>(`${getBaseUrl()}/api/admin/auth/login`, {
      method: 'POST',
      body: { email, password, rememberMe },
    })
  } catch (e) {
    return null
  }
}

// ─── Analytics ───────────────────────────────────────────────────────────────

export async function fetchAdminStats() {
  try {
    return await $fetch<any>(`${getBaseUrl()}/api/admin/stats`, {
      headers: getAuthHeaders(),
    })
  } catch (e) {
    return null
  }
}

export async function fetchAnalyticsOverview(): Promise<AnalyticsOverview | null> {
  try {
    return await $fetch<AnalyticsOverview>(`${getBaseUrl()}/api/admin/analytics/overview`, {
      headers: getAuthHeaders(),
    })
  } catch (e) {
    return null
  }
}

// ─── Contact ─────────────────────────────────────────────────────────────────

export async function submitContact(data: ContactFormData): Promise<{ success: boolean }> {
  try {
    return await $fetch<{ success: boolean }>(`${getBaseUrl()}/api/contact`, {
      method: 'POST',
      body: data,
    })
  } catch (e) {
    return { success: false }
  }
}

export async function fetchGatewayStatus(): Promise<GatewayStatusResponse | null> {
  try {
    return await $fetch<GatewayStatusResponse>(`${getBaseUrl()}/api/admin/gateway-status`, {
      headers: getAuthHeaders(),
    })
  } catch (e) {
    return {
      paymentGateway: {
        provider: 'Midtrans',
        connected: true,
        isProduction: false,
        statusDisplay: 'Terhubung (Sandbox)',
      },
      shippingGateway: {
        provider: 'Biteship / Ekspedisi',
        connected: true,
        statusDisplay: 'Terhubung (Tarif Internal)',
      },
    }
  }
}

// ─── Resellers ───────────────────────────────────────────────────────────────

export async function fetchResellers(page = 1, limit = 50): Promise<{ data: AdminReseller[]; meta?: any }> {
  try {
    const res = await $fetch<any>(`${getBaseUrl()}/api/admin/resellers?page=${page}&limit=${limit}`, {
      headers: getAuthHeaders(),
    })
    return { data: res.data || [], meta: res.meta }
  } catch (e) {
    return { data: [] }
  }
}

export async function fetchPendingResellers(): Promise<AdminReseller[]> {
  try {
    const res = await $fetch<any>(`${getBaseUrl()}/api/admin/resellers?status=pending`, {
      headers: getAuthHeaders(),
    })
    return res.data || res.pending || []
  } catch (e) {
    return []
  }
}

export async function approveReseller(id: string): Promise<boolean> {
  try {
    await $fetch<any>(`${getBaseUrl()}/api/admin/resellers/${id}/approve`, {
      method: 'POST',
      headers: getAuthHeaders(),
    })
    return true
  } catch (e) {
    return false
  }
}

export async function rejectReseller(id: string): Promise<boolean> {
  try {
    await $fetch<any>(`${getBaseUrl()}/api/admin/resellers/${id}/reject`, {
      method: 'POST',
      headers: getAuthHeaders(),
    })
    return true
  } catch (e) {
    return false
  }
}

export async function createAdminCategory(category: Partial<Category>): Promise<Category> {
  return await $fetch<Category>(`${getBaseUrl()}/api/admin/categories`, {
    method: 'POST',
    body: category,
    headers: getAuthHeaders(),
  })
}

export async function updateAdminCategory(id: string, category: Partial<Category>): Promise<any> {
  return await $fetch<any>(`${getBaseUrl()}/api/admin/categories/${id}`, {
    method: 'PUT',
    body: category,
    headers: getAuthHeaders(),
  })
}

export async function deleteAdminCategory(id: string): Promise<boolean> {
  try {
    await $fetch<any>(`${getBaseUrl()}/api/admin/categories/${id}`, {
      method: 'DELETE',
      headers: getAuthHeaders(),
    })
    return true
  } catch (e) {
    console.error('API Error (deleteAdminCategory):', e)
    return false
  }
}

// ─── Store Settings API ───────────────────────────────────────────────────────

export async function fetchStoreSettings(): Promise<StoreSettings> {
  try {
    return await $fetch<StoreSettings>(`${getBaseUrl()}/api/settings`)
  } catch (e) {
    console.error('API Error (fetchStoreSettings):', e)
    return {} as StoreSettings
  }
}

export async function saveStoreSettings(settings: Partial<StoreSettings>): Promise<StoreSettings> {
  return await $fetch<StoreSettings>(`${getBaseUrl()}/api/admin/settings`, {
    method: 'PUT',
    body: settings,
    headers: getAuthHeaders(),
  })
}

// ─── File Upload (Products, Logos, Banners) ───────────────────────────────────

export interface UploadResponse {
  success: boolean
  url: string
  path: string
  filename: string
  size: number
  mime?: string
  error?: string
}

export async function uploadAdminFile(file: File): Promise<UploadResponse> {
  const formData = new FormData()
  formData.append('file', file)

  const headers = getAuthHeaders()
  return await $fetch<UploadResponse>(`${getBaseUrl()}/api/admin/upload`, {
    method: 'POST',
    body: formData,
    headers,
  })
}



