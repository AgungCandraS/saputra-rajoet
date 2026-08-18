import { defineStore } from 'pinia'
import { fetchStoreSettings, saveStoreSettings } from '~/services/api'
import type { StoreSettings } from '~/types'

export interface CourierOption {
  icon: string
  name: string
  tier: string
  checked: boolean
}

export const useSettingsStore = defineStore('settings', {
  state: () => ({
    name: 'Saputra Rajut',
    tagline: 'Kriya Tekstil & Rajutan Artisanal Premium Indonesia',
    address: 'Jl. Tekstil Indah No. 12, Padasuka, Cibeunying Kidul, Bandung, Jawa Barat 40192',
    whatsappNumber: '6281234567890',
    whatsappDisplay: '+62 812-3456-7890',
    whatsappGreeting: 'Halo Saputra Rajut, saya tertarik memesan produk knitwear artisanal...',
    logoUrl: '',
    accentColor: '#1B3B2B',
    bannerImages: [] as string[],
    couriers: [
      { icon: 'pos', name: 'Pos Indonesia', tier: 'Standard', checked: true },
      { icon: 'jne', name: 'JNE Express', tier: 'Preferred', checked: true },
      { icon: 'gosend', name: 'GoSend', tier: 'Same Day', checked: false },
      { icon: 'jnt', name: 'J&T Express', tier: 'EZ Reguler', checked: true },
      { icon: 'sicepat', name: 'SiCepat', tier: 'Halu/Reguler', checked: true },
    ] as CourierOption[],
    isLoading: false,
  }),

  actions: {
    async loadSettings() {
      this.isLoading = true
      try {
        const s = await fetchStoreSettings()
        if (s) {
          this.name = s.storeName || this.name
          this.tagline = s.tagline || this.tagline
          this.address = s.address || this.address
          this.whatsappNumber = s.whatsappNumber || this.whatsappNumber
          this.whatsappDisplay = s.whatsappDisplay || this.whatsappDisplay
          this.whatsappGreeting = s.whatsappGreeting || this.whatsappGreeting
          this.logoUrl = s.logoUrl || this.logoUrl
          this.accentColor = s.accentColor || this.accentColor
          if (s.couriers && s.couriers.length > 0) {
            this.couriers = s.couriers
          }
        }
      } finally {
        this.isLoading = false
      }
    },

    async saveToBackend() {
      const payload: StoreSettings = {
        storeName: this.name,
        tagline: this.tagline,
        address: this.address,
        whatsappNumber: this.whatsappNumber,
        whatsappDisplay: this.whatsappDisplay,
        whatsappGreeting: this.whatsappGreeting,
        logoUrl: this.logoUrl,
        accentColor: this.accentColor,
        bannerImages: this.bannerImages,
        couriers: this.couriers,
      }
      return await saveStoreSettings(payload)
    },

    updateProfile(name: string, tagline: string, address: string) {
      this.name = name
      this.tagline = tagline
      this.address = address
      this.saveToBackend()
    },

    updateWhatsapp(number: string, display: string, greeting?: string) {
      this.whatsappNumber = number
      this.whatsappDisplay = display
      if (greeting !== undefined) {
        this.whatsappGreeting = greeting
      }
      this.saveToBackend()
    },

    updateLogo(url: string) {
      this.logoUrl = url
      this.saveToBackend()
    },

    addCourier(name: string) {
      this.couriers.push({
        icon: name.toLowerCase().replace(/[\s\-_]/g, ''),
        name,
        tier: 'Standard / Custom',
        checked: true,
      })
      this.saveToBackend()
    },

    toggleCourier(index: number) {
      if (this.couriers[index]) {
        this.couriers[index].checked = !this.couriers[index].checked
        this.saveToBackend()
      }
    },
  },

  persist: {
    storage: typeof window !== 'undefined' ? localStorage : undefined,
    pick: ['name', 'tagline', 'address', 'whatsappNumber', 'whatsappDisplay', 'whatsappGreeting', 'logoUrl', 'accentColor', 'couriers'],
  },
})
