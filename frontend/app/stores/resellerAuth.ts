import { defineStore } from 'pinia'

interface ResellerData {
  id: string
  name: string
  city: string
  province: string
  joinedAt: string
  tier: string
  badge: string
  totalSales: number
  lastRestockAt: string
  contactPerson: string
  contactWhatsapp: string
  status: string
  verified: boolean
}

export const useResellerAuthStore = defineStore('resellerAuth', {
  state: () => ({
    isAuthenticated: false,
    reseller: null as ResellerData | null,
    token: null as string | null,
  }),

  actions: {
    login(reseller: ResellerData, token: string) {
      this.isAuthenticated = true
      this.reseller = reseller
      this.token = token
    },

    logout() {
      this.isAuthenticated = false
      this.reseller = null
      this.token = null
    },
  },

  persist: {
    storage: typeof window !== 'undefined' ? localStorage : undefined,
    pick: ['isAuthenticated', 'reseller', 'token'],
  },
})
