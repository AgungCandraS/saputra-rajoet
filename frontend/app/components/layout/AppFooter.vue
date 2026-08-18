<template>
  <footer class="bg-surface-container border-t border-outline text-on-surface pt-16 pb-8">
    <div class="max-w-[1280px] mx-auto px-4 md:px-8">
      <!-- Newsletter Section -->
      <div v-if="showNewsletter" class="bg-primary text-on-primary rounded-lg p-8 mb-16 shadow-ambient">
        <div class="grid grid-cols-1 md:grid-cols-2 gap-6 items-center">
          <div>
            <h3 class="font-display font-bold text-2xl text-white mb-2">
              Dapatkan Promo &amp; Info Koleksi Terbaru
            </h3>
            <p class="text-sm text-on-primary-container">
              Berlangganan kabar Saputra Rajut untuk info restock dan penawaran grosir eksklusif.
            </p>
          </div>
          <form class="flex gap-2" @submit.prevent="handleSubscribe">
            <input
              v-model="emailInput"
              type="email"
              placeholder="Masukkan email Anda..."
              required
              class="input-field bg-surface-container-lowest text-on-surface flex-1"
            />
            <AppButton variant="secondary" size="md" type="submit">
              Daftar
            </AppButton>
          </form>
        </div>
      </div>

      <!-- Footer Navigation Grid -->
      <div class="grid grid-cols-1 md:grid-cols-5 gap-8 pb-12">
        <!-- Brand Blurb -->
        <div class="md:col-span-2 space-y-3">
          <NuxtLink to="/" class="flex items-center gap-3 group">
            <div v-if="settingsStore.logoUrl" class="w-9 h-9 rounded-md overflow-hidden bg-white p-1 border border-outline shadow-2xs shrink-0">
              <img :src="settingsStore.logoUrl" alt="Logo Toko" class="w-full h-full object-contain" />
            </div>
            <span class="font-display font-extrabold text-2xl text-primary tracking-tight group-hover:text-primary/90 transition-colors">
              {{ settingsStore.name || 'Saputra Rajut' }}
            </span>
          </NuxtLink>
          <p class="text-sm text-on-surface-variant leading-relaxed max-w-sm">
            {{ settingsStore.tagline || 'Produsen pakaian rajut premium Indonesia. Menghadirkan kelembutan benang berkualitas tinggi dengan pengerjaan presisi untuk kebutuhan eceran dan reseller grosir.' }}
          </p>
          <div class="text-xs text-on-surface-variant space-y-1">
            <p><strong>Alamat Workshop:</strong> {{ settingsStore.address || 'Bandung, Jawa Barat' }}</p>
            <p><strong>Jam Operasional:</strong> Sen – Sab (08.00 – 17.00 WIB)</p>
          </div>
        </div>

        <!-- Column 1: Info Toko -->
        <div>
          <h4 class="font-bold text-xs uppercase tracking-wider text-on-surface mb-4">Info Toko</h4>
          <ul class="space-y-2.5 text-sm text-on-surface-variant">
            <li><NuxtLink to="/tentang-kami" class="hover:text-primary transition-colors">Tentang Kami</NuxtLink></li>
            <li><NuxtLink to="/katalog" class="hover:text-primary transition-colors">Katalog Produk</NuxtLink></li>
            <li><NuxtLink to="/grosir" class="hover:text-primary transition-colors">Paket Grosir</NuxtLink></li>
            <li><NuxtLink to="/lacak-pesanan" class="hover:text-primary transition-colors">Lacak Pesanan</NuxtLink></li>
          </ul>
        </div>

        <!-- Column 2: Marketplace -->
        <div>
          <h4 class="font-bold text-xs uppercase tracking-wider text-on-surface mb-4">Marketplace</h4>
          <ul class="space-y-2.5 text-sm text-on-surface-variant">
            <li><a href="https://shopee.co.id" target="_blank" rel="noopener" class="hover:text-primary transition-colors">Shopee Official Store</a></li>
            <li><a href="https://tiktok.com" target="_blank" rel="noopener" class="hover:text-primary transition-colors">TikTok Shop</a></li>
            <li><a href="https://tokopedia.com" target="_blank" rel="noopener" class="hover:text-primary transition-colors">Tokopedia Official</a></li>
          </ul>
        </div>

        <!-- Column 3: Bantuan & Kontak -->
        <div>
          <h4 class="font-bold text-xs uppercase tracking-wider text-on-surface mb-4">Bantuan &amp; Kontak</h4>
          <ul class="space-y-2.5 text-sm text-on-surface-variant">
            <li><NuxtLink to="/kontak" class="hover:text-primary transition-colors">Hubungi Kami</NuxtLink></li>
            <li><NuxtLink to="/kontak#faq" class="hover:text-primary transition-colors">Pertanyaan Umum (FAQ)</NuxtLink></li>
            <li>
              <a
                :href="`https://wa.me/${settingsStore.whatsappNumber || '6281234567890'}?text=${encodeURIComponent(settingsStore.whatsappGreeting || 'Halo Admin Saputra Rajut')}`"
                target="_blank"
                rel="noopener"
                class="hover:text-primary transition-colors"
              >
                WhatsApp CS Admin ({{ settingsStore.whatsappDisplay || '+62 812-3456-7890' }})
              </a>
            </li>
          </ul>
        </div>
      </div>

      <!-- Stitch Divider -->
      <div class="stitch-divider my-6" />

      <!-- Copyright & Bottom Line -->
      <div class="flex flex-col md:flex-row items-center justify-between gap-4 text-xs text-on-surface-variant">
        <p>© {{ new Date().getFullYear() }} {{ settingsStore.name || 'Saputra Rajut' }}. Hak Cipta Dilindungi.</p>
        <div class="flex gap-6">
          <NuxtLink to="/kontak" class="hover:underline">Syarat &amp; Ketentuan</NuxtLink>
          <NuxtLink to="/kontak" class="hover:underline">Kebijakan Privasi</NuxtLink>
          <NuxtLink to="/rahasia-admin" class="hover:underline text-primary font-medium">Portal Admin</NuxtLink>
        </div>
      </div>
    </div>
  </footer>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useSettingsStore } from '~/stores/settings'
import { useToast } from '~/composables/useToast'
import AppButton from '~/components/ui/AppButton.vue'

withDefaults(defineProps<{
  showNewsletter?: boolean
}>(), {
  showNewsletter: true
})

const settingsStore = useSettingsStore()
const emailInput = ref('')
const toast = useToast()

function handleSubscribe() {
  if (!emailInput.value) return
  toast.success('Terima kasih! Email Anda telah terdaftar untuk informasi promo terbaru.')
  emailInput.value = ''
}
</script>