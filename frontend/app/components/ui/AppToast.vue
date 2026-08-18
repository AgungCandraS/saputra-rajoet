<template>
  <Teleport to="body">
    <div class="fixed bottom-6 right-6 z-50 flex flex-col gap-2 max-w-sm w-full pointer-events-none px-4 sm:px-0">
      <TransitionGroup name="toast">
        <div
          v-for="t in toasts"
          :key="t.id"
          :class="[
            'pointer-events-auto p-4 rounded-lg border shadow-ambient-lg flex items-start gap-3 transition-all duration-300 bg-surface-container-lowest',
            t.type === 'success' ? 'border-success/30 text-success' : '',
            t.type === 'error' ? 'border-error/30 text-error' : '',
            t.type === 'warning' ? 'border-warning/30 text-warning' : '',
            t.type === 'info' ? 'border-info/30 text-info' : ''
          ]"
        >
          <div class="shrink-0 mt-0.5">
            <CheckCircle2 v-if="t.type === 'success'" class="w-5 h-5 text-success" />
            <AlertCircle v-else-if="t.type === 'error'" class="w-5 h-5 text-error" />
            <AlertTriangle v-else-if="t.type === 'warning'" class="w-5 h-5 text-warning" />
            <Info v-else class="w-5 h-5 text-info" />
          </div>

          <div class="flex-1 text-xs">
            <h4 v-if="t.title" class="font-bold text-sm text-on-surface mb-0.5">{{ t.title }}</h4>
            <p class="font-body text-on-surface-variant leading-relaxed">{{ t.message }}</p>
          </div>

          <button
            type="button"
            class="text-on-surface-variant hover:text-on-surface p-1 rounded hover:bg-surface-container transition-colors cursor-pointer"
            aria-label="Tutup notifikasi"
            @click="removeToast(t.id)"
          >
            <X class="w-4 h-4" />
          </button>
        </div>
      </TransitionGroup>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { useToast } from '~/composables/useToast'
import { CheckCircle2, AlertCircle, AlertTriangle, Info, X } from 'lucide-vue-next'

const { toasts, removeToast } = useToast()
</script>

<style scoped>
.toast-enter-active,
.toast-leave-active {
  transition: all 250ms cubic-bezier(0.16, 1, 0.3, 1);
}
.toast-enter-from {
  opacity: 0;
  transform: translateY(12px) scale(0.96);
}
.toast-leave-to {
  opacity: 0;
  transform: translateX(100%) scale(0.96);
}
</style>

