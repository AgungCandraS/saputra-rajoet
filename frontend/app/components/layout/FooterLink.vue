<template>
  <NuxtLink :to="to" class="font-body text-sm text-white/70 hover:text-white transition-colors duration-150">
    {{ label }}
  </NuxtLink>
</template>

<script setup lang="ts">
defineProps<{ to: string; label: string }>()
</script>
