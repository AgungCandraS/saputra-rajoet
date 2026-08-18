<template>
  <!-- Cart Overlay -->
  <Transition name="fade">
    <div
      v-if="isOpen"
      class="fixed inset-0 z-40 bg-black/40 backdrop-blur-xs"
      @click="closeCart()"
    />
  </Transition>

  <!-- Cart Drawer -->
  <Transition name="slide-right">
    <div
      v-if="isOpen"
      class="fixed top-0 right-0 bottom-0 z-50 w-full max-w-[420px] bg-surface flex flex-col shadow-ambient border-l border-outline"
      role="dialog"
      aria-label="Keranjang belanja"
      aria-modal="true"
    >
      <!-- Header -->
      <div class="flex items-center justify-between px-6 py-4 border-b border-outline bg-surface-container-lowest">
        <div>
          <h2 class="font-display font-bold text-lg text-primary">Keranjang Belanja</h2>
          <p class="font-body text-xs text-on-surface-variant mt-0.5">
            {{ itemCount }} produk siap diproses
          </p>
        </div>
        <button
          class="w-8 h-8 flex items-center justify-center rounded-md hover:bg-surface-container text-on-surface-variant hover:text-on-surface transition-colors cursor-pointer"
          aria-label="Tutup keranjang"
          @click="closeCart()"
        >
          <X class="w-4 h-4" />
        </button>
      </div>

      <!-- Items -->
      <div class="flex-1 overflow-y-auto px-6 py-4 space-y-3 bg-surface">
        <template v-if="isEmpty">
          <div class="flex flex-col items-center justify-center h-full text-center py-12">
            <div class="w-14 h-14 rounded-full bg-surface-container flex items-center justify-center mb-3 text-on-surface-variant/50">
              <ShoppingBag class="w-7 h-7" />
            </div>
            <p class="font-display font-bold text-base text-primary mb-1">Keranjang Kosong</p>
            <p class="font-body text-xs text-on-surface-variant mb-6 max-w-xs leading-relaxed">Temukan koleksi busana &amp; knitwear artisanal kami di katalog.</p>
            <AppButton variant="primary" size="sm" @click="closeCart(); $router.push('/katalog')">
              Jelajahi Katalog
            </AppButton>
          </div>
        </template>

        <template v-else>
          <div
            v-for="item in items"
            :key="`${item.productId}-${item.size}`"
            class="flex gap-3 p-3 bg-surface-container-lowest rounded-lg border border-outline shadow-subtle"
          >
            <NuxtImg
              :src="item.product.images?.[0] || ''"
              :alt="item.product.title"
              class="w-16 h-20 object-cover rounded-md flex-shrink-0 bg-surface-container-low border border-outline-variant"
              loading="lazy"
            />
            <div class="flex-1 min-w-0">
              <p class="font-display font-bold text-xs sm:text-sm text-primary leading-snug line-clamp-2">{{ item.product.title }}</p>
              <p class="font-body text-[11px] text-on-surface-variant mt-0.5">Ukuran: <strong class="text-on-surface">{{ item.size }}</strong></p>
              <p class="font-mono-price text-xs sm:text-sm font-bold text-primary mt-1">Rp {{ (item.product.price * item.qty).toLocaleString('id-ID') }}</p>
              <div class="flex items-center gap-2 mt-2">
                <div class="flex items-center border border-outline rounded-md bg-surface-container-low overflow-hidden">
                  <button
                    class="px-2 py-0.5 text-xs text-on-surface-variant hover:bg-surface-container font-bold cursor-pointer"
                    aria-label="Kurangi jumlah"
                    @click="updateQty(item.productId, item.size, item.qty - 1)"
                  >
                    -
                  </button>
                  <span class="px-2 py-0.5 font-mono text-xs font-bold text-on-surface">{{ item.qty }}</span>
                  <button
                    class="px-2 py-0.5 text-xs text-on-surface-variant hover:bg-surface-container font-bold cursor-pointer"
                    aria-label="Tambah jumlah"
                    @click="updateQty(item.productId, item.size, item.qty + 1)"
                  >
                    +
                  </button>
                </div>
                <button
                  class="ml-auto text-on-surface-variant hover:text-error transition-colors p-1 cursor-pointer"
                  aria-label="Hapus dari keranjang"
                  @click="removeItem(item.productId, item.size)"
                >
                  <Trash2 class="w-3.5 h-3.5" />
                </button>
              </div>
            </div>
          </div>
        </template>
      </div>

      <!-- Footer -->
      <div v-if="!isEmpty" class="px-6 py-4 border-t border-outline bg-surface-container-lowest space-y-3">
        <div class="flex justify-between items-center">
          <span class="font-body text-xs text-on-surface-variant font-bold uppercase tracking-wider">Total Subtotal</span>
          <span class="font-mono-price font-bold text-lg text-primary">Rp {{ total.toLocaleString('id-ID') }}</span>
        </div>
        <NuxtLink
          to="/cart"
          class="block w-full"
          @click="closeCart()"
        >
          <AppButton variant="primary" class="w-full" full-width size="md">
            <template #icon-right>
              <ArrowRight class="w-4 h-4 ml-1" />
            </template>
            Buka Keranjang &amp; Checkout
          </AppButton>
        </NuxtLink>

        <button
          type="button"
          class="w-full text-center font-body text-xs text-on-surface-variant hover:text-error transition-colors underline cursor-pointer"
          @click="clearCart()"
        >
          Kosongkan keranjang
        </button>
      </div>
    </div>
  </Transition>
</template>

<script setup lang="ts">
import { useCart } from '~/composables/useCart'
import { X, ShoppingBag, Trash2, ArrowRight } from 'lucide-vue-next'

const { items, itemCount, total, isEmpty, isOpen, removeItem, updateQty, clearCart, closeCart } = useCart()
</script>

<style scoped>
.fade-enter-active, .fade-leave-active {
  transition: opacity 0.25s ease;
}
.fade-enter-from, .fade-leave-to { opacity: 0; }

.slide-right-enter-active, .slide-right-leave-active {
  transition: transform 0.3s var(--ease-out-soft);
}
.slide-right-enter-from, .slide-right-leave-to {
  transform: translateX(100%);
}
</style>
