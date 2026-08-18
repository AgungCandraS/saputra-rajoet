// https://nuxt.com/docs/api/configuration/nuxt-config
export default defineNuxtConfig({
  compatibilityDate: '2025-07-01',
  devtools: { enabled: true },
  ssr: true,

  experimental: {
    appManifest: false,
  },

  components: [
    {
      path: '~/components',
      pathPrefix: false,
    },
  ],

  modules: [
    '@nuxtjs/tailwindcss',
    '@pinia/nuxt',
    'pinia-plugin-persistedstate',
    '@nuxt/image',
    '@nuxt/fonts',
  ],

  fonts: {
    families: [
      { name: 'Playfair Display', provider: 'google', weights: [600, 700] },
      { name: 'Hanken Grotesk', provider: 'google', weights: [400, 500, 600, 700] },
      { name: 'JetBrains Mono', provider: 'google', weights: [500, 600] },
    ],
    defaults: {
      preload: true,
    },
  },

  image: {
    domains: ['images.unsplash.com'],
    quality: 80,
    format: ['webp', 'jpeg'],
  },

  css: ['~/assets/css/main.css'],

  runtimeConfig: {
    public: {
      baseUrl: process.env.NUXT_PUBLIC_BASE_URL || 'http://localhost:8080',
      whatsappNumber: process.env.NUXT_PUBLIC_WHATSAPP || '6281234567890',
      whatsappDisplay: process.env.NUXT_PUBLIC_WHATSAPP_DISPLAY || '+62 812-3456-7890',
      midtransClientKey: process.env.NUXT_PUBLIC_MIDTRANS_CLIENT_KEY || '',
      midtransIsProduction: process.env.NUXT_PUBLIC_MIDTRANS_IS_PRODUCTION === 'true',
    },
  },

  app: {
    head: {
      htmlAttrs: { lang: 'id' },
      charset: 'utf-8',
      viewport: 'width=device-width, initial-scale=1',
      titleTemplate: '%s — Saputra Rajut',
      meta: [
        { name: 'theme-color', content: '#fbf9f4' },
        { name: 'author', content: 'Saputra Rajut' },
      ],
      link: [
        { rel: 'icon', type: 'image/svg+xml', href: '/favicon.svg' },
      ],
    },
    pageTransition: { name: 'page', mode: 'out-in' },
    layoutTransition: { name: 'layout', mode: 'out-in' },
  },

  tailwindcss: {
    configPath: '~/tailwind.config.ts',
    exposeConfig: false,
  },
})
