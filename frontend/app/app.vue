<template>
  <NuxtLayout>
    <NuxtPage />
  </NuxtLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, watch } from 'vue'
import { useSettingsStore } from '~/stores/settings'

const settingsStore = useSettingsStore()

const faviconHref = computed(() => {
  if (settingsStore.logoUrl && settingsStore.logoUrl.trim() !== '') {
    return settingsStore.logoUrl
  }
  return '/favicon.svg'
})

function updateDomFavicon(url: string) {
  if (typeof document === 'undefined') return
  const head = document.getElementsByTagName('head')[0]
  if (!head) return

  // Update or insert favicon links
  const rels = ['icon', 'shortcut icon', 'apple-touch-icon']
  rels.forEach(rel => {
    let link = document.querySelector(`link[rel="${rel}"]`) as HTMLLinkElement | null
    if (!link) {
      link = document.createElement('link')
      link.rel = rel
      head.appendChild(link)
    }
    link.href = url
  })
}

onMounted(async () => {
  await settingsStore.loadSettings()
  updateDomFavicon(faviconHref.value)
})

watch(faviconHref, (newUrl) => {
  updateDomFavicon(newUrl)
})

useHead(() => ({
  htmlAttrs: { lang: 'id' },
  titleTemplate: (titleChunk) => {
    const brand = settingsStore.name || 'Saputra Rajut'
    return titleChunk ? `${titleChunk} — ${brand}` : brand
  },
  link: [
    {
      rel: 'icon',
      href: faviconHref.value,
    },
    {
      rel: 'shortcut icon',
      href: faviconHref.value,
    },
    {
      rel: 'apple-touch-icon',
      href: faviconHref.value,
    },
  ],
}))
</script>
