<template>
  <div class="bg-surface min-h-screen">
    <main class="max-w-[1280px] mx-auto px-4 md:px-8 py-8 md:py-12 space-y-8">
      <div class="border-b border-outline pb-6">
        <nav class="flex items-center gap-2 font-body text-xs text-on-surface-variant mb-4" aria-label="Breadcrumb">
          <NuxtLink to="/" class="hover:text-primary transition-colors">Beranda</NuxtLink>
          <span aria-hidden="true">&rarr;</span>
          <span class="text-on-surface font-bold">Wishlist Produk</span>
        </nav>
        <div class="flex items-end justify-between flex-wrap gap-4">
          <div>
            <h1 class="font-display font-extrabold text-2xl sm:text-3xl text-primary mb-1">Wishlist Tersimpan</h1>
            <p class="font-body text-xs sm:text-sm text-on-surface-variant max-w-2xl">
              Simpan model rajutan favoritmu di sini. Kapan pun siap berbelanja, langsung pindahkan ke keranjang.
            </p>
          </div>
          <button
            v-if="items.length > 0"
            type="button"
            class="font-body text-xs font-bold text-error hover:underline flex items-center gap-1.5 cursor-pointer bg-error-subtle px-3 py-1.5 rounded-md border border-error/20"
            @click="clearWishlist"
          >
            <Trash2 class="w-3.5 h-3.5" />
            <span>Kosongkan Wishlist</span>
          </button>
        </div>
      </div>

      <template v-if="items.length > 0">
        <div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-4 gap-4 sm:gap-6">
          <ProductCard
            v-for="item in items"
            :key="item.productId"
            :product="item.product"
          />
        </div>
      </template>

      <div v-else class="text-center py-20 bg-surface-container-lowest border border-outline rounded-lg p-8 max-w-md mx-auto shadow-subtle animate-fade-in">
        <div class="w-14 h-14 rounded-full bg-surface-container text-on-surface-variant/50 mx-auto flex items-center justify-center mb-3">
          <Heart class="w-7 h-7" />
        </div>
        <h3 class="font-display font-bold text-lg text-primary mb-2">Wishlist Masih Kosong</h3>
        <p class="font-body text-xs text-on-surface-variant mb-6 leading-relaxed">Belum ada produk rajutan yang kamu simpan. Jelajahi katalog dan temukan model favoritmu.</p>
        <AppButton variant="primary" to="/katalog">
          <template #icon-left>
            <ShoppingBag class="w-4 h-4 mr-1" />
          </template>
          Lihat Katalog Produk
        </AppButton>
      </div>
    </main>
  </div>
</template>

<script setup lang="ts">
import { useWishlist } from '~/composables/useWishlist'
import { Heart, Trash2, ShoppingBag } from 'lucide-vue-next'
import { useToast } from '~/composables/useToast'

useSeoMeta({
  title: 'Wishlist — Saputra Rajut',
  description: 'Kelola produk rajut favoritmu di wishlist Saputra Rajut.',
})

const { items, clear } = useWishlist()
const toast = useToast()

function clearWishlist() {
  clear()
  toast.info('Seluruh item di wishlist telah dibersihkan.', 'Wishlist')
}
</script>

