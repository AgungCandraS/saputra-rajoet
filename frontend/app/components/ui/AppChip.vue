<template>
  <span
    class="inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full font-body font-semibold text-xs border"
    :class="variantClasses"
  >
    <slot />
  </span>
</template>

<script setup lang="ts">
import { computed } from 'vue'

interface Props {
  variant?: 'sage' | 'indigo' | 'henna' | 'neutral' | 'success' | 'warning' | 'error'
}

const props = withDefaults(defineProps<Props>(), { variant: 'neutral' })

const variantClasses = computed(() => ({
  sage: 'bg-success-subtle text-success border-success/30',
  indigo: 'bg-primary-subtle text-primary border-primary/30',
  henna: 'bg-secondary-subtle text-secondary border-secondary/30',
  neutral: 'bg-surface-container text-on-surface-variant border-outline-variant',
  success: 'bg-success-subtle text-success border-success/30',
  warning: 'bg-warning-subtle text-warning border-warning/30',
  error: 'bg-error-subtle text-error border-error/30',
}[props.variant] || 'bg-surface-container text-on-surface-variant border-outline-variant'))
</script>

