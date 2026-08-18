<script setup lang="ts">
import { useRoute } from 'vue-router'

const route = useRoute()
const slug = Array.isArray(route.params.slug) ? route.params.slug.join('/') : (route.params.slug || '')
const target = slug ? `/admin/${slug}` : '/admin'

await navigateTo(target, { redirectCode: 301, replace: true })
</script>

<template>
  <div class="p-8 text-center text-sm font-mono">
    Mengalihkan ke {{ target }}...
  </div>
</template>
