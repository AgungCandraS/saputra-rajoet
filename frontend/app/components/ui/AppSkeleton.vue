<template>
  <div
    :class="[
      'animate-pulse bg-surface-container-high rounded-[4px]',
      className
    ]"
    :style="{ width, height }"
  />
</template>

<script setup lang="ts">
defineProps<{
  className?: string
  width?: string
  height?: string
}>()
</script>
