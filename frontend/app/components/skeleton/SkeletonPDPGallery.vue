<template>
  <div class="grid grid-cols-1 lg:grid-cols-[480px_1fr] gap-8" aria-hidden="true">
    <!-- Main image -->
    <div class="space-y-3">
      <div class="skeleton aspect-[3/4] rounded-lg w-full" />
      <div class="flex gap-2">
        <div v-for="i in 3" :key="i" class="skeleton w-20 h-24 rounded-md flex-shrink-0" />
      </div>
    </div>
    <!-- Info -->
    <div class="space-y-4 pt-2">
      <div class="skeleton h-3 w-40 rounded" />
      <div class="skeleton h-9 w-full rounded" />
      <div class="skeleton h-9 w-3/4 rounded" />
      <div class="skeleton h-7 w-28 rounded mt-2" />
      <div class="flex gap-2 mt-3">
        <div class="skeleton h-6 w-24 rounded-full" />
        <div class="skeleton h-6 w-20 rounded-full" />
      </div>
      <div class="skeleton h-14 w-full rounded-sm mt-4" />
      <div class="skeleton h-12 w-full rounded-sm" />
    </div>
  </div>
</template>
