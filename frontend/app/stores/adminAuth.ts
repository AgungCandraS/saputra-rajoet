import { defineStore } from 'pinia'
import type { LoginResponse } from '~/types'
import { loginAdmin } from '~/services/api'

export const useAdminAuthStore = defineStore('adminAuth', {
  state: () => ({
    isAuthenticated: false,
    email: null as string | null,
    token: null as string | null,
    name: null as string | null,
    role: null as string | null,
    rememberMe: false,
  }),

  actions: {
    async loginWithCredentials(email: string, password: string, rememberMe = false): Promise<boolean> {
      const res = await loginAdmin(email, password, rememberMe)
      if (res && res.token) {
        this.isAuthenticated = true
        this.email = res.email
        this.token = res.token
        this.name = res.name || 'Administrator'
        this.role = res.role || 'admin'
        this.rememberMe = rememberMe
        return true
      }
      return false
    },

    login(data: LoginResponse, rememberMe: boolean) {
      this.isAuthenticated = true
      this.email = data.email
      this.token = data.token
      this.name = data.name || 'Administrator'
      this.role = data.role || 'admin'
      this.rememberMe = rememberMe
    },

    logout() {
      this.isAuthenticated = false
      this.email = null
      this.token = null
      this.name = null
      this.role = null
      this.rememberMe = false
    },
  },

  persist: {
    storage: typeof window !== 'undefined' ? localStorage : undefined,
    pick: ['isAuthenticated', 'email', 'token', 'name', 'role', 'rememberMe'],
  },
})
