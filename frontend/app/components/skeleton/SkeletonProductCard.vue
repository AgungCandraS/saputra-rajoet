<template>
  <div class="flex flex-col rounded-lg overflow-hidden border border-outline-variant/60 bg-surface-container-lowest" aria-hidden="true">
    <!-- Image -->
    <div class="aspect-[4/5] skeleton" />
    <!-- Content -->
    <div class="p-4 space-y-3">
      <div class="skeleton h-3 w-2/3 rounded" />
      <div class="skeleton h-4 w-full rounded" />
      <div class="skeleton h-4 w-5/6 rounded" />
      <div class="flex gap-1.5">
        <div class="skeleton h-5 w-16 rounded-full" />
        <div class="skeleton h-5 w-20 rounded-full" />
      </div>
      <div class="skeleton h-5 w-1/3 rounded mt-1" />
    </div>
  </div>
</template>
