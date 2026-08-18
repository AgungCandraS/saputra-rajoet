<template>
  <NuxtLink
    v-if="to"
    :to="to"
    :class="[
      'inline-flex items-center justify-center font-medium cursor-pointer transition-all duration-200 rounded-md focus:outline-none focus:ring-2 focus:ring-primary focus:ring-offset-2 text-center select-none',
      sizeClasses[size],
      variantClasses[variant],
      block ? 'w-full' : '',
    ]"
    @click="$emit('click', $event)"
  >
    <slot name="icon-left" />
    <span><slot /></span>
    <slot name="icon-right" />
  </NuxtLink>

  <button
    v-else
    :type="type"
    :disabled="disabled || loading"
    :class="[
      'inline-flex items-center justify-center font-medium cursor-pointer transition-all duration-200 rounded-md focus:outline-none focus:ring-2 focus:ring-primary focus:ring-offset-2 disabled:opacity-50 disabled:cursor-not-allowed text-center select-none active:scale-[0.98]',
      sizeClasses[size],
      variantClasses[variant],
      block ? 'w-full' : '',
    ]"
    @click="$emit('click', $event)"
  >
    <svg
      v-if="loading"
      class="animate-spin -ml-1 mr-2 h-4 w-4 text-current flex-shrink-0"
      fill="none"
      viewBox="0 0 24 24"
    >
      <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4" />
      <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z" />
    </svg>

    <slot name="icon-left" />
    <span><slot /></span>
    <slot name="icon-right" />
  </button>
</template>

<script setup lang="ts">
interface Props {
  variant?: 'primary' | 'secondary' | 'outline' | 'ghost' | 'whatsapp' | 'danger'
  size?: 'sm' | 'md' | 'lg'
  type?: 'button' | 'submit' | 'reset'
  to?: string
  disabled?: boolean
  loading?: boolean
  block?: boolean
}

withDefaults(defineProps<Props>(), {
  variant: 'primary',
  size: 'md',
  type: 'button',
  to: undefined,
  disabled: false,
  loading: false,
  block: false,
})

defineEmits(['click'])

const sizeClasses = {
  sm: 'px-3 py-1.5 text-xs font-semibold tracking-wider uppercase gap-1.5',
  md: 'px-5 py-2.5 text-sm font-medium gap-2',
  lg: 'px-6 py-3 text-base font-semibold gap-2.5',
}

const variantClasses = {
  primary: 'bg-primary text-on-primary hover:bg-primary-container shadow-subtle hover:shadow-ambient',
  secondary: 'bg-secondary text-on-secondary hover:bg-secondary-container shadow-subtle',
  outline: 'border border-outline text-on-surface bg-surface-container-lowest hover:bg-surface-container-low hover:border-primary/40',
  ghost: 'bg-transparent text-on-surface hover:bg-surface-container hover:text-primary',
  whatsapp: 'bg-[#25D366] text-white hover:bg-[#1EBE5D] font-semibold shadow-subtle',
  danger: 'bg-error text-on-error hover:bg-error/90 shadow-subtle',
}
</script>
