<template>
  <NuxtLink
    :to="to"
    class="flex items-center px-3 py-2.5 rounded-sm font-body text-body-md font-medium transition-colors duration-150"
    :class="isActive ? 'bg-surface-container text-on-surface font-semibold' : 'text-on-surface-variant hover:bg-surface-container-low hover:text-on-surface'"
    @click="emit('click')"
  >
    {{ label }}
  </NuxtLink>
</template>

<script setup lang="ts">
const props = defineProps<{ to: string; label: string }>()
const emit = defineEmits<{ click: [] }>()
const route = useRoute()
const isActive = computed(() =>
  props.to === '/' ? route.path === '/' : route.path.startsWith(props.to)
)
</script>
