<template>
  <Teleport to="body">
    <Transition name="modal-fade">
      <div
        v-if="isOpen"
        class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/60 backdrop-blur-sm"
        @click.self="handleCancel"
        @keydown.esc="handleCancel"
      >
        <div class="bg-surface-container-lowest border border-outline rounded-2xl p-6 max-w-md w-full shadow-2xl space-y-5 animate-scale-up">
          <div class="flex items-start gap-3.5">
            <div
              :class="[
                'w-10 h-10 rounded-xl flex items-center justify-center shrink-0',
                variant === 'danger' ? 'bg-error-subtle text-error' : 'bg-secondary-subtle text-secondary'
              ]"
            >
              <AlertTriangle v-if="variant === 'danger'" class="w-5 h-5" />
              <Info v-else class="w-5 h-5" />
            </div>

            <div class="space-y-1 min-w-0 flex-1">
              <h3 class="font-display font-bold text-base text-primary leading-tight">
                {{ title }}
              </h3>
              <p class="text-xs text-on-surface-variant leading-relaxed">
                {{ message }}
              </p>
            </div>
          </div>

          <div class="flex items-center justify-end gap-2.5 pt-2 border-t border-outline-variant/60">
            <button
              type="button"
              class="px-4 py-2 rounded-lg border border-outline text-xs font-semibold text-on-surface hover:bg-surface-container transition-colors cursor-pointer"
              @click="handleCancel"
            >
              {{ cancelText }}
            </button>
            <button
              type="button"
              :class="[
                'px-4 py-2 rounded-lg text-xs font-bold text-white transition-all shadow-subtle cursor-pointer',
                variant === 'danger'
                  ? 'bg-error hover:bg-error/90'
                  : 'bg-primary hover:bg-primary/90'
              ]"
              @click="handleConfirm"
            >
              {{ confirmText }}
            </button>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { AlertTriangle, Info } from 'lucide-vue-next'

const isOpen = ref(false)
const title = ref('Konfirmasi Aksi')
const message = ref('Apakah Anda yakin ingin melanjutkan tindakan ini?')
const confirmText = ref('Ya, Lanjutkan')
const cancelText = ref('Batal')
const variant = ref<'danger' | 'primary'>('danger')

let resolvePromise: ((value: boolean) => void) | null = null

function show(opts: {
  title?: string
  message: string
  confirmText?: string
  cancelText?: string
  variant?: 'danger' | 'primary'
}): Promise<boolean> {
  title.value = opts.title || (opts.variant === 'danger' ? 'Konfirmasi Penghapusan' : 'Konfirmasi Tindakan')
  message.value = opts.message
  confirmText.value = opts.confirmText || (opts.variant === 'danger' ? 'Hapus Sekarang' : 'Lanjutkan')
  cancelText.value = opts.cancelText || 'Batal'
  variant.value = opts.variant || 'danger'
  isOpen.value = true

  return new Promise((resolve) => {
    resolvePromise = resolve
  })
}

function handleConfirm() {
  isOpen.value = false
  if (resolvePromise) resolvePromise(true)
}

function handleCancel() {
  isOpen.value = false
  if (resolvePromise) resolvePromise(false)
}

defineExpose({ show })
</script>

<style scoped>
.modal-fade-enter-active,
.modal-fade-leave-active {
  transition: opacity 200ms ease;
}
.modal-fade-enter-from,
.modal-fade-leave-to {
  opacity: 0;
}
.animate-scale-up {
  animation: scaleUp 200ms cubic-bezier(0.16, 1, 0.3, 1);
}
@keyframes scaleUp {
  from {
    opacity: 0;
    transform: scale(0.95);
  }
  to {
    opacity: 1;
    transform: scale(1);
  }
}
</style>
