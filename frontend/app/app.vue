<template>
  <NuxtLayout>
    <NuxtPage />
  </NuxtLayout>
</template>

<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useSettingsStore } from '~/stores/settings'

const settingsStore = useSettingsStore()

onMounted(async () => {
  await settingsStore.loadSettings()
})

const faviconHref = computed(() => {
  return settingsStore.logoUrl && settingsStore.logoUrl.trim() !== ''
    ? settingsStore.logoUrl
    : '/favicon.svg'
})

useHead({
  htmlAttrs: { lang: 'id' },
  titleTemplate: (titleChunk) => {
    const brand = settingsStore.name || 'Saputra Rajut'
    return titleChunk ? `${titleChunk} — ${brand}` : brand
  },
  link: [
    {
      rel: 'icon',
      href: faviconHref,
    },
    {
      rel: 'apple-touch-icon',
      href: faviconHref,
    },
  ],
})
</script>
