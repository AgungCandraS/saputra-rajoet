<template>
  <div class="bg-surface min-h-screen">
    <!-- STORY HERO SPLIT -->
    <section class="py-12 md:py-20 max-w-[1280px] mx-auto px-4 md:px-8">
      <div class="grid grid-cols-1 lg:grid-cols-2 gap-12 items-center">
        <div>
          <div class="flex items-center gap-3 mb-4">
            <div class="stitch-divider w-12" />
            <span class="font-mono text-xs font-bold text-secondary uppercase tracking-widest">Tentang Kami</span>
          </div>
          <h1 class="font-display font-extrabold text-3xl sm:text-4xl md:text-5xl text-primary leading-tight tracking-tight mb-6">
            Merajut Kehangatan Tradisi dengan Sentuhan Modern
          </h1>
          <p class="font-body text-base md:text-lg text-on-surface-variant leading-relaxed mb-4">
            Saputra Rajut berdiri dari keyakinan sederhana: pakaian terbaik lahir dari ketelatenan tangan perajin, benang berkualitas tinggi, dan kepedulian terhadap kenyamanan pemakainya.
          </p>
          <p class="font-body text-sm md:text-base text-on-surface-variant leading-relaxed mb-6">
            Kami bermitra dengan puluhan perajin lokal di Jawa Barat yang telah mewarisi keahlian tenun rajut lintas generasi. Setiap lembar karya melewati kontrol kualitas teliti sebelum dikirimkan ke tangan Anda.
          </p>
          <div class="flex items-center gap-4 flex-wrap">
            <AppButton to="/katalog" variant="primary" size="md">
              Lihat Koleksi Rajut
            </AppButton>
            <AppButton to="/kontak" variant="outline" size="md">
              Hubungi Workshop
            </AppButton>
          </div>
        </div>

        <div class="relative rounded-lg overflow-hidden aspect-[4/3] sm:aspect-[4/5] shadow-ambient">
          <NuxtImg
            src="https://images.unsplash.com/photo-1604644401890-0bd678c83788?w=800&q=80"
            alt="Perajin Saputra Rajut"
            class="w-full h-full object-cover"
            loading="eager"
          />
          <div class="absolute inset-0 bg-gradient-to-t from-primary/40 to-transparent" />
        </div>
      </div>
    </section>

    <!-- ANATOMI KUALITAS -->
    <section class="py-16 bg-surface-container-low border-y border-outline">
      <div class="max-w-[1280px] mx-auto px-4 md:px-8">
        <div class="text-center max-w-xl mx-auto mb-12">
          <h2 class="font-display font-bold text-2xl md:text-3xl text-primary mb-3">Anatomi Kualitas Rajutan</h2>
          <p class="font-body text-sm text-on-surface-variant">Setiap detail dirancang dengan standar mutu tinggi agar awet dan nyaman dikenakan.</p>
        </div>

        <div class="grid grid-cols-1 lg:grid-cols-2 gap-8 mb-8">
          <!-- Image collage -->
          <div class="grid grid-cols-2 gap-4">
            <NuxtImg
              src="https://images.unsplash.com/photo-1591047139829-d91aecb6caea?w=500&q=80"
              alt="Proses merajut"
              class="w-full h-48 object-cover rounded-lg shadow-subtle"
              loading="lazy"
            />
            <NuxtImg
              src="https://images.unsplash.com/photo-1578587018452-892bacefd3f2?w=500&q=80"
              alt="Detail kain rajut"
              class="w-full h-48 object-cover rounded-lg shadow-subtle"
              loading="lazy"
            />
            <NuxtImg
              src="https://images.unsplash.com/photo-1601924994987-69e26d50dc26?w=800&q=80"
              alt="Material benang premium"
              class="w-full h-48 object-cover rounded-lg col-span-2 shadow-subtle"
              loading="lazy"
            />
          </div>

          <!-- Dark stat card -->
          <div class="bg-primary text-on-primary rounded-lg p-8 relative overflow-hidden shadow-ambient flex flex-col justify-between">
            <div class="relative z-10">
              <div class="flex items-center gap-2 mb-6">
                <span class="w-2.5 h-2.5 rounded-full bg-secondary" aria-hidden="true" />
                <span class="font-mono text-xs font-bold text-on-primary-container uppercase tracking-wider">Standar Produksi</span>
              </div>
              <div class="space-y-4">
                <div v-for="stat in qualityStats" :key="stat.label" class="border-b border-white/10 pb-3">
                  <p class="font-body text-xs text-white/70 mb-0.5">{{ stat.label }}</p>
                  <p class="font-display font-bold text-xl text-white">{{ stat.value }}</p>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- Two feature cards -->
        <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
          <div
            v-for="feature in features"
            :key="feature.title"
            class="rounded-lg overflow-hidden border border-outline bg-surface-container-lowest shadow-subtle card-hover-lift"
          >
            <div class="h-48 relative overflow-hidden">
              <NuxtImg
                :src="feature.image"
                :alt="feature.title"
                class="w-full h-full object-cover"
                loading="lazy"
              />
              <div class="absolute inset-0 bg-gradient-to-t from-black/60 to-transparent" />
            </div>
            <div class="p-6">
              <span class="inline-block px-2.5 py-0.5 rounded text-[11px] font-bold bg-secondary-subtle text-secondary border border-secondary/20 mb-3">
                {{ feature.tag }}
              </span>
              <h3 class="font-display font-bold text-lg text-primary mb-2">{{ feature.title }}</h3>
              <p class="font-body text-xs sm:text-sm text-on-surface-variant leading-relaxed">{{ feature.description }}</p>
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- CLOSING CTA BAND -->
    <section class="bg-primary text-on-primary py-16">
      <div class="max-w-[1280px] mx-auto px-4 md:px-8 text-center">
        <h2 class="font-display font-bold text-2xl sm:text-3xl text-white mb-3">
          Ingin Bermitra atau Berbelanja?
        </h2>
        <p class="font-body text-sm sm:text-base text-on-primary-container mb-8 max-w-xl mx-auto">
          Sebagai pembeli eceran, reseller toko, atau pemesanan kustom partai besar — kami siap melayani Anda.
        </p>
        <div class="flex flex-col sm:flex-row gap-3 justify-center">
          <AppButton variant="secondary" to="/kontak" size="lg">
            Hubungi Kami
          </AppButton>
          <AppButton variant="outline" to="/katalog" size="lg" class="bg-surface/90 text-primary border-transparent">
            Lihat Katalog
          </AppButton>
        </div>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
useSeoMeta({
  title: 'Tentang Kami — Saputra Rajut',
  description: 'Cerita di balik Saputra Rajut — produsen knitwear artisanal Indonesia. Bermitra dengan perajin lokal terpilih dan material benang pilihan.',
})

const qualityStats = [
  { label: 'Proses Produksi', value: 'Gauge 7 & 12 Presisi' },
  { label: 'Kontrol Kualitas', value: 'Inspeksi Jahitan 100%' },
  { label: 'Kualitas Benang', value: 'Benang Wol & Katun Grade A' },
  { label: 'Perajin Mitra', value: '28+ Perajin Terampil' },
  { label: 'Asal Workshop', value: 'Bandung, Jawa Barat' },
]

const features = [
  {
    title: 'Kriya Rajut Berkelanjutan',
    tag: 'Keberlanjutan',
    description: 'Kami mengutamakan efisiensi benang tanpa limbah kain potong berlebih, pewarnaan aman untuk kulit sensitif, dan kemasan ramah lingkungan.',
    image: 'https://images.unsplash.com/photo-1511401139252-f158d3209c17?w=600&q=80',
  },
  {
    title: 'Pemberdayaan Perajin Lokal',
    tag: 'Produksi Lokal',
    description: 'Setiap karya didukung keahlian tangan perajin lokal Indonesia. Kerja sama ini memastikan pelestarian keahlian tekstil rajut tradisional.',
    image: 'https://images.unsplash.com/photo-1512436991641-6745cdb1723f?w=600&q=80',
  },
]
</script>
