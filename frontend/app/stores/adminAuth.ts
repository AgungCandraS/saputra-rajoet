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
    expiresAt: null as number | null,
  }),

  actions: {
    checkSessionValidity(): boolean {
      if (!this.isAuthenticated || !this.token) {
        this.logout()
        return false
      }
      if (this.expiresAt && Date.now() > this.expiresAt) {
        this.logout()
        return false
      }
      return true
    },

    async loginWithCredentials(email: string, password: string, rememberMe = false): Promise<boolean> {
      const res = await loginAdmin(email, password, rememberMe)
      if (res && res.token) {
        this.isAuthenticated = true
        this.email = res.email
        this.token = res.token
        this.name = res.name || 'Administrator'
        this.role = res.role || 'admin'
        this.rememberMe = rememberMe
        this.expiresAt = (res as any).expiresAt || (Date.now() + (rememberMe ? 7 * 24 : 8) * 3600 * 1000)
        return true
      }
      return false
    },

    login(data: LoginResponse & { expiresAt?: number }, rememberMe: boolean) {
      this.isAuthenticated = true
      this.email = data.email
      this.token = data.token
      this.name = data.name || 'Administrator'
      this.role = data.role || 'admin'
      this.rememberMe = rememberMe
      this.expiresAt = data.expiresAt || (Date.now() + (rememberMe ? 7 * 24 : 8) * 3600 * 1000)
    },

    logout() {
      this.isAuthenticated = false
      this.email = null
      this.token = null
      this.name = null
      this.role = null
      this.rememberMe = false
      this.expiresAt = null
    },
  },

  persist: {
    storage: typeof window !== 'undefined' ? localStorage : undefined,
    pick: ['isAuthenticated', 'email', 'token', 'name', 'role', 'rememberMe', 'expiresAt'],
  },
})
