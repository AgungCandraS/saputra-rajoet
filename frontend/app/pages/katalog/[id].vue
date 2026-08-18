<script setup lang="ts">
const route = useRoute()
navigateTo(`/produk/${route.params.id}`, { replace: true })
</script>

<template>
  <div class="py-12 text-center text-sm text-on-surface-variant">
    Mengalihkan ke halaman produk...
  </div>
</template>
