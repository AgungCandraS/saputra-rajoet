<template>
  <NuxtLink
    :to="to"
    class="font-body text-body-md font-medium text-on-surface-variant hover:text-on-surface transition-colors duration-150 relative py-1"
    :class="{ 'active-link': isActive }"
  >
    {{ label }}
  </NuxtLink>
</template>

<script setup lang="ts">
const props = defineProps<{ to: string; label: string }>()
const route = useRoute()
const isActive = computed(() =>
  props.to === '/' ? route.path === '/' : route.path.startsWith(props.to)
)
</script>

<style scoped>
.active-link {
  color: var(--color-primary);
  font-weight: 700;
}
.active-link::after {
  content: '';
  position: absolute;
  bottom: -2px;
  left: 0;
  right: 0;
  height: 2px;
  background-color: var(--color-primary);
  border-radius: 9999px;
}
</style>
