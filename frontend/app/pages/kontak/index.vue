<template>
  <div class="bg-surface min-h-screen">
    <div class="max-w-[1280px] mx-auto px-4 md:px-8 py-12 md:py-16 space-y-12">
      <!-- Page header -->
      <div>
        <nav class="flex items-center gap-2 font-body text-xs text-on-surface-variant mb-3" aria-label="Breadcrumb">
          <NuxtLink to="/" class="hover:text-primary transition-colors">Beranda</NuxtLink>
          <span aria-hidden="true">&rarr;</span>
          <span class="text-on-surface font-semibold">Kontak</span>
        </nav>
        <h1 class="font-display font-bold text-3xl sm:text-4xl text-primary">Hubungi Kami</h1>
        <p class="font-body text-sm sm:text-base text-on-surface-variant mt-2 max-w-xl">
          Kami siap membantu konsultasi produk rajut, order grosir, atau pertanyaan pengiriman.
        </p>
      </div>

      <div class="grid grid-cols-1 lg:grid-cols-12 gap-8">
        <!-- === LEFT: CONTACT FORM === -->
        <div class="lg:col-span-7">
          <div class="bg-surface-container-lowest rounded-lg border border-outline p-6 md:p-8 shadow-subtle">
            <h2 class="font-display font-bold text-xl text-primary mb-6">Kirim Pesan</h2>

            <!-- Success State -->
            <div v-if="submitSuccess" class="py-10 text-center space-y-4">
              <div class="w-14 h-14 bg-success-subtle text-success rounded-full flex items-center justify-center mx-auto border border-success/30">
                <CheckCircle2 class="w-7 h-7" />
              </div>
              <h3 class="font-display font-bold text-lg text-primary">Pesan Berhasil Terkirim!</h3>
              <p class="text-xs sm:text-sm text-on-surface-variant max-w-md mx-auto">
                Terima kasih telah menghubungi Saputra Rajut. Tim Customer Service kami akan membalas via email atau WhatsApp secepatnya.
              </p>
              <AppButton variant="primary" size="sm" @click="resetForm">
                Kirim Pesan Lain
              </AppButton>
            </div>

            <!-- Form -->
            <form v-else @submit.prevent="handleSubmit" class="space-y-4">
              <!-- Nama -->
              <div>
                <label for="nama" class="block font-body text-xs font-bold text-on-surface uppercase tracking-wider mb-1.5">Nama Lengkap *</label>
                <input
                  id="nama"
                  v-model="form.namaLengkap"
                  type="text"
                  placeholder="Contoh: Dewi Rahayu"
                  class="input-field bg-surface-container-low"
                  :class="errors.namaLengkap ? 'border-error' : ''"
                />
                <p v-if="errors.namaLengkap" class="font-body text-xs text-error mt-1">{{ errors.namaLengkap }}</p>
              </div>

              <!-- Email -->
              <div>
                <label for="email" class="block font-body text-xs font-bold text-on-surface uppercase tracking-wider mb-1.5">Email *</label>
                <input
                  id="email"
                  v-model="form.email"
                  type="email"
                  placeholder="dewi@email.com"
                  class="input-field bg-surface-container-low"
                  :class="errors.email ? 'border-error' : ''"
                />
                <p v-if="errors.email" class="font-body text-xs text-error mt-1">{{ errors.email }}</p>
              </div>

              <!-- Subjek -->
              <div>
                <label for="subjek" class="block font-body text-xs font-bold text-on-surface uppercase tracking-wider mb-1.5">Subjek *</label>
                <select
                  id="subjek"
                  v-model="form.subjek"
                  class="input-field bg-surface-container-low cursor-pointer"
                  :class="errors.subjek ? 'border-error' : ''"
                >
                  <option value="">Pilih subjek...</option>
                  <option value="Pertanyaan Produk">Pertanyaan Produk</option>
                  <option value="Pemesanan & Pembayaran">Pemesanan &amp; Pembayaran</option>
                  <option value="Pengiriman & Retur">Pengiriman &amp; Retur</option>
                  <option value="Kerjasama Grosir">Kerjasama Grosir &amp; Reseller</option>
                  <option value="Kritik & Saran">Kritik &amp; Saran</option>
                  <option value="Lainnya">Lainnya</option>
                </select>
                <p v-if="errors.subjek" class="font-body text-xs text-error mt-1">{{ errors.subjek }}</p>
              </div>

              <!-- Pesan -->
              <div>
                <label for="pesan" class="block font-body text-xs font-bold text-on-surface uppercase tracking-wider mb-1.5">Pesan *</label>
                <textarea
                  id="pesan"
                  v-model="form.pesan"
                  rows="4"
                  placeholder="Tuliskan pertanyaan atau kebutuhan Anda di sini..."
                  class="input-field bg-surface-container-low h-auto py-2.5"
                  :class="errors.pesan ? 'border-error' : ''"
                />
                <p v-if="errors.pesan" class="font-body text-xs text-error mt-1">{{ errors.pesan }}</p>
              </div>

              <div class="pt-2">
                <AppButton type="submit" variant="primary" size="md" :loading="isSubmitting">
                  <template #icon-left>
                    <Send class="w-4 h-4 mr-1.5" />
                  </template>
                  Kirim Pesan
                </AppButton>
              </div>
            </form>
          </div>
        </div>

        <!-- === RIGHT: CONTACT INFO & MAP === -->
        <div class="lg:col-span-5 space-y-6">
          <div class="bg-surface-container-lowest rounded-lg border border-outline p-6 md:p-8 shadow-subtle space-y-6">
            <h2 class="font-display font-bold text-xl text-primary">Informasi Kontak</h2>

            <div class="space-y-4 text-xs sm:text-sm">
              <div class="flex items-start gap-3">
                <MapPin class="w-4 h-4 text-primary shrink-0 mt-1" />
                <div>
                  <p class="font-bold text-on-surface">Workshop &amp; Gudang</p>
                  <p class="text-on-surface-variant leading-relaxed">Jl. Terusan Pasirkoja No. 142, Sukahaji, Kec. Babakan Ciparay, Kota Bandung, Jawa Barat 40221</p>
                </div>
              </div>

              <div class="stitch-divider" />

              <div class="flex items-start gap-3">
                <Phone class="w-4 h-4 text-primary shrink-0 mt-1" />
                <div>
                  <p class="font-bold text-on-surface">WhatsApp CS</p>
                  <a href="https://wa.me/6281234567890" target="_blank" class="text-success font-bold font-mono hover:underline">+62 812-3456-7890</a>
                  <p class="text-[11px] text-on-surface-variant mt-0.5">Respon cepat setiap hari kerja</p>
                </div>
              </div>

              <div class="stitch-divider" />

              <div class="flex items-start gap-3">
                <Clock class="w-4 h-4 text-primary shrink-0 mt-1" />
                <div>
                  <p class="font-bold text-on-surface">Jam Operasional</p>
                  <p class="text-on-surface-variant">Senin – Sabtu: 08.00 – 17.00 WIB</p>
                </div>
              </div>

              <div class="stitch-divider" />

              <div class="flex items-start gap-3">
                <Mail class="w-4 h-4 text-primary shrink-0 mt-1" />
                <div>
                  <p class="font-bold text-on-surface">Email</p>
                  <a href="mailto:halo@saputrarajut.id" class="text-primary font-bold hover:underline font-mono">halo@saputrarajut.id</a>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- FAQ Accordion Section -->
      <div id="faq" class="pt-8 border-t border-outline space-y-6">
        <div class="text-center max-w-xl mx-auto mb-8">
          <span class="text-xs font-mono font-bold text-secondary uppercase tracking-widest">Pusat Bantuan</span>
          <h2 class="font-display font-bold text-2xl md:text-3xl text-primary mt-1">Pertanyaan Umum (FAQ)</h2>
        </div>

        <div class="max-w-3xl mx-auto space-y-3">
          <div
            v-for="(faq, idx) in faqs"
            :key="idx"
            class="border border-outline rounded-lg bg-surface-container-lowest shadow-subtle overflow-hidden"
          >
            <button
              type="button"
              class="w-full p-4 text-left flex items-center justify-between gap-4 font-bold text-xs sm:text-sm text-primary hover:bg-surface-container-low transition-colors cursor-pointer"
              @click="toggleFaq(idx)"
            >
              <span>{{ faq.q }}</span>
              <ChevronDown
                class="w-4 h-4 text-on-surface-variant transition-transform duration-200 shrink-0"
                :class="openFaqs.includes(idx) ? 'rotate-180' : ''"
              />
            </button>
            <div v-show="openFaqs.includes(idx)" class="px-4 pb-4 text-xs sm:text-sm text-on-surface-variant leading-relaxed border-t border-outline-variant pt-3 bg-surface-container-low/40">
              {{ faq.a }}
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive } from 'vue'
import { submitContact } from '~/services/api'
import { Mail, Phone, MapPin, Clock, Send, CheckCircle2, ChevronDown } from 'lucide-vue-next'

useSeoMeta({
  title: 'Kontak — Saputra Rajut',
  description: 'Hubungi Saputra Rajut via form, WhatsApp, atau kunjungi workshop kami di Bandung. Kami siap membantu pertanyaan seputar produk, pemesanan, dan kerjasama.',
})

const form = reactive({
  namaLengkap: '',
  email: '',
  subjek: '',
  pesan: '',
})

const errors = reactive({
  namaLengkap: '',
  email: '',
  subjek: '',
  pesan: '',
})

const isSubmitting = ref(false)
const submitSuccess = ref(false)
const openFaqs = ref<number[]>([0])

const faqs = [
  {
    q: 'Apakah bisa beli eceran satuan tanpa minimal order?',
    a: 'Tentu bisa! Semua produk di katalog dapat dibeli satuan (eceran) tanpa batasan minimum pemesanan.'
  },
  {
    q: 'Bagaimana cara mendapatkan harga grosir / reseller?',
    a: 'Harga grosir otomatis aktif pada halaman Paket Grosir ketika Anda memesan dalam jumlah lusin atau nominal tertentu dengan diskon bertingkat hingga 31%.'
  },
  {
    q: 'Berapa lama estimasi pengiriman pesanan?',
    a: 'Untuk produk ready-stock, pesanan dikirim dalam 1x24 jam kerja via ekspedisi J&T, SiCepat, atau JNE dengan estimasi 1-3 hari kerja untuk Pulau Jawa.'
  },
  {
    q: 'Apakah ada garansi retur bila produk cacat?',
    a: 'Kami memberikan garansi retur dan penggantian 100% dalam waktu 7 hari sejak produk diterima jika terdapat cacat produksi pada rajutan.'
  }
]

function toggleFaq(idx: number) {
  if (openFaqs.value.includes(idx)) {
    openFaqs.value = openFaqs.value.filter(i => i !== idx)
  } else {
    openFaqs.value.push(idx)
  }
}

function validate(): boolean {
  let valid = true
  errors.namaLengkap = ''
  errors.email = ''
  errors.subjek = ''
  errors.pesan = ''

  if (!form.namaLengkap.trim() || form.namaLengkap.length < 2) {
    errors.namaLengkap = 'Nama lengkap diperlukan (min. 2 karakter).'
    valid = false
  }
  const emailRe = /^[^\s@]+@[^\s@]+\.[^\s@]+$/
  if (!form.email.trim() || !emailRe.test(form.email)) {
    errors.email = 'Alamat email tidak valid.'
    valid = false
  }
  if (!form.subjek) {
    errors.subjek = 'Pilih subjek pesan.'
    valid = false
  }
  if (!form.pesan.trim() || form.pesan.length < 10) {
    errors.pesan = 'Pesan terlalu pendek (min. 10 karakter).'
    valid = false
  }
  return valid
}

async function handleSubmit() {
  if (!validate()) return
  isSubmitting.value = true
  try {
    await submitContact(form)
    submitSuccess.value = true
  } finally {
    isSubmitting.value = false
  }
}

function resetForm() {
  form.namaLengkap = ''
  form.email = ''
  form.subjek = ''
  form.pesan = ''
  submitSuccess.value = false
}
</script>
