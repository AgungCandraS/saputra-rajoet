<template>
  <div class="space-y-4" aria-hidden="true">
    <div v-for="i in count" :key="i" class="flex gap-4">
      <div class="flex flex-col items-center gap-2 flex-shrink-0">
        <div class="w-8 h-8 rounded-full skeleton" />
        <div v-if="i < count" class="w-0.5 h-12 skeleton rounded" />
      </div>
      <div class="flex-1 pb-4 space-y-2">
        <div class="skeleton h-4 w-40 rounded" />
        <div class="skeleton h-3 w-full rounded" />
        <div class="skeleton h-3 w-3/4 rounded" />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
withDefaults(defineProps<{ count?: number }>(), { count: 4 })
</script>
