<template>
  <div>
    <!-- Hero Section: Auto-playing Carousel (3-4 slides) -->
    <section
      class="relative bg-surface-container-high overflow-hidden min-h-[540px] md:min-h-[640px] flex items-center justify-center text-center px-4 group"
      @mouseenter="pauseHeroTimer"
      @mouseleave="resumeHeroTimer"
    >
      <!-- Slides list -->
      <div
        v-for="(slide, idx) in heroSlides"
        :key="idx"
        :class="[
          'absolute inset-0 h-full w-full flex items-center justify-center transition-opacity duration-1000 ease-in-out',
          currentSlide === idx ? 'opacity-100 z-10' : 'opacity-0 z-0 pointer-events-none'
        ]"
      >
        <!-- Background Image -->
        <NuxtImg
          :src="slide.image"
          :alt="slide.title"
          class="absolute inset-0 w-full h-full object-cover opacity-25 pointer-events-none"
        />
        <!-- Backdrop Gradient Overlay -->
        <div class="absolute inset-0 bg-gradient-to-t from-surface via-surface/85 to-surface/40 pointer-events-none" />

        <!-- Centered Foreground Text Content -->
        <div class="relative z-20 max-w-3xl mx-auto flex flex-col justify-center items-center text-center py-16 px-6 space-y-6 animate-fade-in">
          <span class="inline-block px-4 py-1.5 bg-primary/10 text-primary font-mono text-xs font-bold tracking-widest uppercase rounded-full border border-primary/20 shadow-subtle">
            {{ slide.eyebrow }}
          </span>
          <h1 class="font-display font-extrabold text-4xl sm:text-5xl md:text-6xl text-primary leading-tight text-center tracking-tight">
            {{ slide.title }}
          </h1>
          <p class="text-base sm:text-lg text-on-surface-variant max-w-xl mx-auto font-medium leading-relaxed text-center">
            {{ slide.subtitle }}
          </p>
          <div class="pt-4 flex flex-wrap items-center justify-center gap-4 z-30 pointer-events-auto">
            <AppButton :to="slide.ctaLink" variant="primary" size="lg" class="shadow-ambient">
              {{ slide.ctaText }}
            </AppButton>
            <AppButton to="/grosir" variant="outline" size="lg" class="shadow-subtle bg-surface/90">
              Paket Grosir &amp; Reseller
            </AppButton>
          </div>
        </div>
      </div>

      <!-- Arrow Controls (Desktop Hover) -->
      <button
        type="button"
        class="hidden md:flex absolute left-6 top-1/2 -translate-y-1/2 z-20 w-10 h-10 rounded-full bg-surface/80 border border-outline text-on-surface items-center justify-center shadow-subtle hover:bg-surface transition-all opacity-0 group-hover:opacity-100 cursor-pointer"
        aria-label="Slide sebelumnya"
        @click="prevSlide"
      >
        <ChevronLeft class="w-5 h-5" />
      </button>
      <button
        type="button"
        class="hidden md:flex absolute right-6 top-1/2 -translate-y-1/2 z-20 w-10 h-10 rounded-full bg-surface/80 border border-outline text-on-surface items-center justify-center shadow-subtle hover:bg-surface transition-all opacity-0 group-hover:opacity-100 cursor-pointer"
        aria-label="Slide selanjutnya"
        @click="nextSlide"
      >
        <ChevronRight class="w-5 h-5" />
      </button>

      <!-- Dot Indicators -->
      <div class="absolute bottom-6 inset-x-0 z-20 flex justify-center items-center gap-2">
        <button
          v-for="(_, idx) in heroSlides"
          :key="idx"
          type="button"
          :class="[
            'h-2.5 rounded-full transition-all duration-300 cursor-pointer',
            currentSlide === idx ? 'w-8 bg-primary' : 'w-2.5 bg-outline hover:bg-on-surface-variant'
          ]"
          :aria-label="`Go to slide ${idx + 1}`"
          @click="currentSlide = idx"
        />
      </div>
    </section>

    <!-- Running Marquee Scroll Ticker Banner -->
    <div class="bg-primary text-on-primary py-3 overflow-hidden border-y border-primary/20 shadow-subtle">
      <div class="animate-marquee whitespace-nowrap flex items-center gap-8 text-xs font-mono font-medium tracking-wider">
        <span>Benang Rajut Berkualitas Pilihan</span>
        <span class="text-primary-container font-bold">&bull;</span>
        <span>Garansi Retur 7 Hari Cacat Produksi</span>
        <span class="text-primary-container font-bold">&bull;</span>
        <span>Gratis Ongkir se-Indonesia Mulai Rp300.000</span>
        <span class="text-primary-container font-bold">&bull;</span>
        <span>Paket Grosir B2B &amp; Reseller Mix Model</span>
        <span class="text-primary-container font-bold">&bull;</span>
        <span>Workshop &amp; Perajin Pasirkoja Bandung</span>
        <span class="text-primary-container font-bold">&bull;</span>
        <span>Benang Rajut Berkualitas Pilihan</span>
        <span class="text-primary-container font-bold">&bull;</span>
        <span>Garansi Retur 7 Hari Cacat Produksi</span>
        <span class="text-primary-container font-bold">&bull;</span>
        <span>Gratis Ongkir se-Indonesia Mulai Rp300.000</span>
        <span class="text-primary-container font-bold">&bull;</span>
        <span>Paket Grosir B2B &amp; Reseller Mix Model</span>
        <span class="text-primary-container font-bold">&bull;</span>
        <span>Workshop &amp; Perajin Pasirkoja Bandung</span>
      </div>
    </div>

    <!-- Section 1: Kategori Pilihan -->
    <section class="py-16 md:py-24 max-w-[1280px] mx-auto px-4 md:px-8">
      <div class="text-center max-w-xl mx-auto mb-12">
        <h2 class="font-display font-bold text-3xl md:text-4xl text-primary mb-3">
          Kategori Pilihan
        </h2>
        <p class="text-sm md:text-base text-on-surface-variant">
          Jelajahi koleksi rajutan terpopuler kami yang dirancang untuk kenyamanan aktivitas harian Anda.
        </p>
      </div>

      <div class="grid grid-cols-2 md:grid-cols-4 gap-4 md:gap-6">
        <NuxtLink
          v-for="cat in categoryCards"
          :key="cat.slug"
          :to="`/katalog?kategori=${cat.slug}`"
          class="group relative aspect-[3/4] rounded-lg overflow-hidden bg-surface-container shadow-subtle card-hover-lift transition-all duration-300"
        >
          <NuxtImg
            :src="cat.image"
            :alt="cat.title"
            class="w-full h-full object-cover group-hover:scale-105 transition-transform duration-500"
          />
          <div class="absolute inset-0 bg-gradient-to-t from-black/75 via-black/20 to-transparent" />
          <div class="absolute bottom-4 left-4 right-4 text-white">
            <h3 class="font-display font-bold text-lg md:text-xl">{{ cat.title }}</h3>
            <span class="text-xs text-white/85 font-medium group-hover:underline inline-flex items-center gap-1 mt-0.5">
              Jelajahi Koleksi &rarr;
            </span>
          </div>
        </NuxtLink>
      </div>
    </section>

    <div class="stitch-divider" />

    <!-- Section 2: Featured Products Horizontal Snap Carousel -->
    <section class="py-16 max-w-[1280px] mx-auto px-4 md:px-8">
      <div class="flex items-end justify-between mb-8">
        <div>
          <span class="text-xs font-mono font-bold text-secondary uppercase tracking-widest">Favorit Pelanggan</span>
          <h2 class="font-display font-bold text-2xl md:text-3xl text-primary mt-1">Produk Unggulan</h2>
        </div>
        <div class="flex items-center gap-4">
          <div class="hidden sm:flex items-center gap-2">
            <button
              type="button"
              class="w-8 h-8 rounded-full border border-outline flex items-center justify-center text-on-surface hover:bg-surface-container transition-colors cursor-pointer"
              @click="scrollFeatured('left')"
            >
              <ChevronLeft class="w-4 h-4" />
            </button>
            <button
              type="button"
              class="w-8 h-8 rounded-full border border-outline flex items-center justify-center text-on-surface hover:bg-surface-container transition-colors cursor-pointer"
              @click="scrollFeatured('right')"
            >
              <ChevronRight class="w-4 h-4" />
            </button>
          </div>
          <NuxtLink to="/katalog" class="text-sm font-semibold text-primary hover:underline flex items-center gap-1">
            Lihat Semua Katalog &rarr;
          </NuxtLink>
        </div>
      </div>

      <!-- Scrollable Container -->
      <div class="relative">
        <div
          ref="featuredScrollRef"
          class="flex gap-6 overflow-x-auto snap-x snap-mandatory pb-4 scroll-smooth no-scrollbar"
        >
          <div
            v-for="prod in featuredProducts"
            :key="prod.id"
            class="min-w-[240px] sm:min-w-[280px] w-72 snap-start shrink-0"
          >
            <ProductCard :product="prod" @quick-add="handleQuickAdd" />
          </div>
        </div>
      </div>
    </section>

    <div class="stitch-divider" />

    <!-- Section 3: Cara Berbelanja -->
    <section class="py-16 md:py-24 max-w-[1280px] mx-auto px-4 md:px-8">
      <div class="text-center max-w-xl mx-auto mb-12">
        <h2 class="font-display font-bold text-3xl text-primary mb-3">
          Cara Berbelanja
        </h2>
        <p class="text-sm text-on-surface-variant">
          Pilih saluran pemesanan yang paling nyaman bagi Anda.
        </p>
      </div>

      <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
        <!-- Card 1: Website -->
        <div class="bg-surface-container-lowest border border-outline rounded-lg p-6 text-center space-y-4 shadow-subtle hover:shadow-ambient transition-all card-hover-lift">
          <div class="w-12 h-12 rounded-full bg-primary/10 text-primary mx-auto flex items-center justify-center">
            <ShoppingBag class="w-6 h-6" />
          </div>
          <h3 class="font-display font-bold text-lg text-on-surface">Website Resmi</h3>
          <p class="text-xs text-on-surface-variant leading-relaxed">
            Belanja langsung eceran maupun grosir secara praktis 24/7 dengan estimasi ongkir otomatis dan opsi checkout tamu.
          </p>
          <NuxtLink to="/katalog" class="text-xs font-bold text-primary hover:underline inline-block">
            Mulai Belanja &rarr;
          </NuxtLink>
        </div>

        <!-- Card 2: WhatsApp Admin -->
        <div class="bg-surface-container-lowest border border-outline rounded-lg p-6 text-center space-y-4 shadow-subtle hover:shadow-ambient transition-all card-hover-lift">
          <div class="w-12 h-12 rounded-full bg-success/10 text-success mx-auto flex items-center justify-center">
            <BrandIcons name="whatsapp" size="lg" />
          </div>
          <h3 class="font-display font-bold text-lg text-on-surface">WhatsApp Admin</h3>
          <p class="text-xs text-on-surface-variant leading-relaxed">
            Konsultasi stok, pemesanan kustom B2B, atau negosiasi grosir skala besar langsung dengan Customer Service kami.
          </p>
          <a href="https://wa.me/6281234567890" target="_blank" rel="noopener" class="text-xs font-bold text-success hover:underline inline-flex items-center gap-1.5">
            <BrandIcons name="whatsapp" size="sm" />
            <span>Chat CS Admin &rarr;</span>
          </a>
        </div>

        <!-- Card 3: Marketplace -->
        <div class="bg-surface-container-lowest border border-outline rounded-lg p-6 text-center space-y-4 shadow-subtle hover:shadow-ambient transition-all card-hover-lift">
          <div class="w-12 h-12 rounded-full bg-secondary/10 text-secondary mx-auto flex items-center justify-center">
            <BrandIcons name="shopee" size="lg" />
          </div>
          <h3 class="font-display font-bold text-lg text-on-surface">Official Marketplace</h3>
          <p class="text-xs text-on-surface-variant leading-relaxed">
            Tersedia di Shopee dan TikTok Shop untuk kenyamanan bertransaksi dengan garansi promo marketplace pilihan Anda.
          </p>
          <div class="flex items-center justify-center gap-4 text-xs font-bold text-primary">
            <a href="https://shopee.co.id" target="_blank" class="hover:underline inline-flex items-center gap-1 text-[#EE4D2D]">
              <BrandIcons name="shopee" size="sm" />
              <span>Shopee</span>
            </a>
            <span>•</span>
            <a href="https://tiktok.com" target="_blank" class="hover:underline inline-flex items-center gap-1 text-on-surface">
              <BrandIcons name="tiktok" size="sm" />
              <span>TikTok Shop</span>
            </a>
          </div>
        </div>
      </div>
    </section>

    <!-- Section 4: Peluang Usaha Grosir Banner -->
    <section class="bg-primary text-on-primary py-16 px-4 md:px-8">
      <div class="max-w-[1280px] mx-auto text-center space-y-6">
        <span class="inline-block text-xs font-mono font-bold uppercase tracking-widest text-on-primary-container">
          Mitra Reseller &amp; Distributor
        </span>
        <h2 class="font-display font-bold text-3xl md:text-4xl text-white max-w-2xl mx-auto">
          Peluang Usaha Grosir Rajutan Bersama Saputra Rajut
        </h2>
        <p class="text-sm md:text-base text-on-primary-container max-w-xl mx-auto leading-relaxed">
          Dapatkan diskon paket grosir bertingkat hingga 31% dengan kebebasan Mix &amp; Match model, warna, dan ukuran favorit toko Anda.
        </p>
        <div>
          <AppButton to="/grosir" variant="secondary" size="lg">
            Pelajari Paket Grosir &amp; Custom Builder
          </AppButton>
        </div>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import { fetchFeaturedProducts } from '~/services/api'
import { useCartStore } from '~/stores/cart'
import { useToast } from '~/composables/useToast'
import type { Product } from '~/types'
import BrandIcons from '~/components/ui/BrandIcons.vue'
import ProductCard from '~/components/product/ProductCard.vue'
import { ChevronLeft, ChevronRight, ShoppingBag } from 'lucide-vue-next'

const cartStore = useCartStore()
const toast = useToast()

const currentSlide = ref(0)
let timer: any = null
const featuredProducts = ref<Product[]>([])

const heroSlides = [
  {
    eyebrow: 'Workshop Rajut Bandung',
    title: 'Pakaian Rajut Nyaman untuk Sehari-hari',
    subtitle: 'Diproduksi langsung dengan benang berkualitas, kerapatan rajutan presisi, dan sentuhan rapi dari perajin berpengalaman di Pasirkoja Bandung.',
    image: 'https://images.unsplash.com/photo-1620799140188-3b2a02fd9a77?w=1600&q=80',
    ctaText: 'Lihat Katalog Produk',
    ctaLink: '/katalog',
  },
  {
    eyebrow: 'Koleksi Rajut Pilihan',
    title: 'Baju & Sweater Rajut Lembut Bernapas',
    subtitle: 'Tekstur halus dan tidak panas saat dipakai. Pilihan pas untuk aktivitas kasual, santai, maupun kebutuhan outfit harian Anda.',
    image: 'https://images.unsplash.com/photo-1578587018452-892bacefd3f2?w=1600&q=80',
    ctaText: 'Jelajahi Baju Rajut',
    ctaLink: '/katalog?kategori=baju',
  },
  {
    eyebrow: 'Peluang Usaha Reseller',
    title: 'Paket Grosir Rajutan Bebas Pilih Model',
    subtitle: 'Maksimalkan keuntungan usaha Anda dengan harga grosir bertingkat dan kemudahan memilih kombinasi warna serta ukuran.',
    image: 'https://images.unsplash.com/photo-1601924994987-69e26d50dc26?w=1600&q=80',
    ctaText: 'Pelajari Paket Grosir',
    ctaLink: '/grosir',
  },
  {
    eyebrow: 'Perajin Lokal Pasirkoja',
    title: 'Jaminan Kualitas & Garansi Retur 7 Hari',
    subtitle: 'Dikerjakan dengan ketelitian standar mutu konveksi rajut terbaik dan didukung garansi penggantian jika terdapat cacat produksi.',
    image: 'https://images.unsplash.com/photo-1434389677669-e08b4cac3105?w=1600&q=80',
    ctaText: 'Tentang Saputra Rajut',
    ctaLink: '/tentang-kami',
  },
]

function startHeroTimer() {
  if (typeof window !== 'undefined' && window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
    return
  }
  timer = setInterval(() => {
    currentSlide.value = (currentSlide.value + 1) % heroSlides.length
  }, 5500)
}

function pauseHeroTimer() {
  if (timer) clearInterval(timer)
}

function resumeHeroTimer() {
  startHeroTimer()
}

function nextSlide() {
  currentSlide.value = (currentSlide.value + 1) % heroSlides.length
}

function prevSlide() {
  currentSlide.value = (currentSlide.value - 1 + heroSlides.length) % heroSlides.length
}

onMounted(async () => {
  startHeroTimer()
  featuredProducts.value = await fetchFeaturedProducts()
})

onUnmounted(() => {
  if (timer) clearInterval(timer)
})

const categoryCards = [
  { title: 'Baju Rajut', slug: 'baju', image: 'https://images.unsplash.com/photo-1620799140188-3b2a02fd9a77?w=600&q=80' },
  { title: 'Celana Rajut', slug: 'celana', image: 'https://images.unsplash.com/photo-1519689680058-324335c77eba?w=600&q=80' },
  { title: 'Rok Rajut', slug: 'rok', image: 'https://images.unsplash.com/photo-1583496661160-fb5886a773c2?w=600&q=80' },
  { title: 'Cardigan', slug: 'aksesoris', image: 'https://images.unsplash.com/photo-1578587018452-892bacefd3f2?w=600&q=80' },
]

const featuredScrollRef = ref<HTMLElement | null>(null)

function scrollFeatured(dir: 'left' | 'right') {
  if (featuredScrollRef.value) {
    const amount = dir === 'left' ? -300 : 300
    featuredScrollRef.value.scrollBy({ left: amount, behavior: 'smooth' })
  }
}

function handleQuickAdd(prod: any) {
  cartStore.addItem(prod, prod.sizes?.[0] || 'M')
  toast.success(`"${prod.title}" ditambahkan ke keranjang!`, 'Berhasil')
}

useHead({
  title: 'Saputra Rajut — Kelembutan Alam, Dirajut untuk Anda',
  meta: [
    { name: 'description', content: 'Produsen pakaian dan kain rajut premium di Indonesia. Melayani pembelian eceran dan paket grosir reseller.' }
  ]
})
</script>
