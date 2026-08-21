<template>
  <div class="bg-surface min-h-screen font-body">
    <div class="max-w-[1280px] mx-auto px-4 md:px-8 py-12 md:py-16 space-y-12">
      <!-- Page header with smooth fade-in -->
      <div class="space-y-3 animate-fade-in">
        <nav class="flex items-center gap-2 text-xs text-on-surface-variant mb-1" aria-label="Breadcrumb">
          <NuxtLink to="/" class="hover:text-primary transition-colors">Beranda</NuxtLink>
          <span aria-hidden="true">&rarr;</span>
          <span class="text-on-surface font-semibold">Kontak &amp; Lokasi</span>
        </nav>
        <h1 class="font-display font-extrabold text-3xl sm:text-4xl text-primary">Hubungi Kami &amp; Lokasi Workshop</h1>
        <p class="text-sm sm:text-base text-on-surface-variant max-w-2xl leading-relaxed">
          Kami siap melayani konsultasi pesanan rajut, kemitraan grosir, pembuatan sampel rajut custom, maupun panduan pengiriman ke seluruh Indonesia.
        </p>
      </div>

      <div class="grid grid-cols-1 lg:grid-cols-12 gap-8 items-start">
        <!-- === LEFT: CONTACT FORM (7 COLS) === -->
        <div class="lg:col-span-7 space-y-6">
          <div class="bg-surface-container-lowest rounded-xl border border-outline p-6 md:p-8 shadow-subtle space-y-6">
            <div>
              <h2 class="font-display font-bold text-xl text-primary">Kirim Pesan Langsung</h2>
              <p class="text-xs text-on-surface-variant mt-1">Isi formulir di bawah ini dan tim Customer Service kami akan membalas dalam waktu maksimal 1x24 jam.</p>
            </div>

            <!-- Success State -->
            <div v-if="submitSuccess" class="py-10 text-center space-y-4 animate-fade-in">
              <div class="w-14 h-14 bg-success-subtle text-success rounded-full flex items-center justify-center mx-auto border border-success/30">
                <CheckCircle2 class="w-7 h-7" />
              </div>
              <h3 class="font-display font-bold text-lg text-primary">Pesan Berhasil Terkirim!</h3>
              <p class="text-xs sm:text-sm text-on-surface-variant max-w-md mx-auto">
                Terima kasih telah menghubungi Saputra Rajut. Tim Customer Service kami akan segera menghubungi Anda.
              </p>
              <AppButton variant="primary" size="sm" @click="resetForm">
                Kirim Pesan Lain
              </AppButton>
            </div>

            <!-- Form -->
            <form v-else @submit.prevent="handleSubmit" class="space-y-4">
              <!-- Nama -->
              <div>
                <label for="nama" class="block text-xs font-bold text-on-surface uppercase tracking-wider mb-1.5">Nama Lengkap *</label>
                <input
                  id="nama"
                  v-model="form.namaLengkap"
                  type="text"
                  placeholder="Contoh: Dewi Rahayu"
                  class="input-field bg-surface-container-low"
                  :class="errors.namaLengkap ? 'border-error ring-1 ring-error' : ''"
                />
                <p v-if="errors.namaLengkap" class="text-xs text-error mt-1 font-bold">{{ errors.namaLengkap }}</p>
              </div>

              <!-- Email -->
              <div>
                <label for="email" class="block text-xs font-bold text-on-surface uppercase tracking-wider mb-1.5">Email *</label>
                <input
                  id="email"
                  v-model="form.email"
                  type="email"
                  placeholder="dewi@email.com"
                  class="input-field bg-surface-container-low"
                  :class="errors.email ? 'border-error ring-1 ring-error' : ''"
                />
                <p v-if="errors.email" class="text-xs text-error mt-1 font-bold">{{ errors.email }}</p>
              </div>

              <!-- Subjek -->
              <div>
                <label for="subjek" class="block text-xs font-bold text-on-surface uppercase tracking-wider mb-1.5">Subjek / Topik *</label>
                <select
                  id="subjek"
                  v-model="form.subjek"
                  class="input-field bg-surface-container-low cursor-pointer"
                  :class="errors.subjek ? 'border-error ring-1 ring-error' : ''"
                >
                  <option value="">Pilih subjek keperluan...</option>
                  <option value="Pertanyaan Produk">Pertanyaan Karakteristik Produk Rajut</option>
                  <option value="Pemesanan & Pembayaran">Pemesanan &amp; Verifikasi Pembayaran</option>
                  <option value="Pengiriman & Retur">Pengiriman &amp; Klaim Garansi Retur</option>
                  <option value="Kerjasama Grosir">Pemesanan Paket Grosir &amp; Lusinan</option>
                  <option value="Kritik & Saran">Kritik, Masukan &amp; Saran</option>
                  <option value="Lainnya">Keperluan Lainnya</option>
                </select>
                <p v-if="errors.subjek" class="text-xs text-error mt-1 font-bold">{{ errors.subjek }}</p>
              </div>

              <!-- Pesan -->
              <div>
                <label for="pesan" class="block text-xs font-bold text-on-surface uppercase tracking-wider mb-1.5">Isi Pesan *</label>
                <textarea
                  id="pesan"
                  v-model="form.pesan"
                  rows="4"
                  placeholder="Tuliskan detail pertanyaan atau kebutuhan pakaian rajut Anda di sini..."
                  class="input-field bg-surface-container-low h-auto py-2.5 resize-none leading-relaxed"
                  :class="errors.pesan ? 'border-error ring-1 ring-error' : ''"
                />
                <p v-if="errors.pesan" class="text-xs text-error mt-1 font-bold">{{ errors.pesan }}</p>
              </div>

              <div class="pt-2">
                <AppButton type="submit" variant="primary" size="md" :loading="isSubmitting">
                  <template #icon-left>
                    <Send class="w-4 h-4 mr-1.5" />
                  </template>
                  Kirim Pesan Sekarang
                </AppButton>
              </div>
            </form>
          </div>
        </div>

        <!-- === RIGHT: CONTACT INFO & GOOGLE MAPS (5 COLS) === -->
        <div class="lg:col-span-5 space-y-6">
          <div class="bg-surface-container-lowest rounded-xl border border-outline p-6 md:p-8 shadow-subtle space-y-6">
            <h2 class="font-display font-bold text-xl text-primary">Informasi Kontak Toko</h2>

            <div class="space-y-4 text-xs sm:text-sm">
              <div class="flex items-start gap-3">
                <MapPin class="w-4 h-4 text-primary shrink-0 mt-1" />
                <div>
                  <p class="font-bold text-on-surface">Workshop &amp; Gudang Rajut</p>
                  <p class="text-on-surface-variant leading-relaxed">
                    Jl. Terusan Pasirkoja No. 142, Sukahaji, Kec. Babakan Ciparay, Kota Bandung, Jawa Barat 40221
                  </p>
                </div>
              </div>

              <div class="border-t border-outline-variant/60" />

              <div class="flex items-start gap-3">
                <Phone class="w-4 h-4 text-primary shrink-0 mt-1" />
                <div>
                  <p class="font-bold text-on-surface">WhatsApp Customer Service</p>
                  <a href="https://wa.me/6281234567890" target="_blank" rel="noopener noreferrer" class="text-success font-bold font-mono hover:underline">
                    +62 812-3456-7890
                  </a>
                  <p class="text-[11px] text-on-surface-variant mt-0.5">Respon cepat chat setiap hari kerja</p>
                </div>
              </div>

              <div class="border-t border-outline-variant/60" />

              <div class="flex items-start gap-3">
                <Clock class="w-4 h-4 text-primary shrink-0 mt-1" />
                <div>
                  <p class="font-bold text-on-surface">Jam Operasional Gudang</p>
                  <p class="text-on-surface-variant">Senin – Sabtu: 08.00 – 17.00 WIB</p>
                  <p class="text-[11px] text-on-surface-variant">Minggu &amp; Hari Libur Nasional: Tutup</p>
                </div>
              </div>

              <div class="border-t border-outline-variant/60" />

              <div class="flex items-start gap-3">
                <Mail class="w-4 h-4 text-primary shrink-0 mt-1" />
                <div>
                  <p class="font-bold text-on-surface">Email Korespondensi</p>
                  <a href="mailto:halo@saputrarajut.id" class="text-primary font-bold hover:underline font-mono">
                    halo@saputrarajut.id
                  </a>
                </div>
              </div>
            </div>
          </div>

          <!-- Interactive Google Maps Iframe -->
          <div class="bg-surface-container-lowest rounded-xl border border-outline overflow-hidden shadow-subtle space-y-3 p-4">
            <div class="flex items-center justify-between">
              <div class="flex items-center gap-2">
                <Navigation class="w-4 h-4 text-primary" />
                <h3 class="font-display font-bold text-sm text-primary">Petunjuk Arah Google Maps</h3>
              </div>
              <a
                href="https://maps.google.com/?q=Pasirkoja+Bandung"
                target="_blank"
                rel="noopener noreferrer"
                class="text-[11px] font-bold text-secondary hover:underline flex items-center gap-1"
              >
                <span>Buka di Aplikasi</span>
                <ExternalLink class="w-3 h-3" />
              </a>
            </div>

            <div class="w-full h-64 rounded-lg overflow-hidden border border-outline relative bg-surface-container">
              <iframe
                title="Peta Lokasi Saputra Rajut Bandung"
                src="https://www.google.com/maps/embed?pb=!1m18!1m12!1m3!1d15843.088607147775!2d107.5794611!3d-6.9248981!2m3!1f0!2f0!3f0!3m2!1i1024!2i768!4f13.1!3m3!1m2!1s0x2e68e617d3d750fb%3A0x2db42838ecf84820!2sPasirkoja%2C%20Bandung%2C%20West%20Java!5e0!3m2!1sen!2sid!4v1700000000000!5m2!1sen!2sid"
                class="w-full h-full border-0"
                loading="lazy"
                referrerpolicy="no-referrer-when-downgrade"
                allowfullscreen
              ></iframe>
            </div>
          </div>
        </div>
      </div>

      <!-- FAQ Section -->
      <div id="faq" class="pt-8 border-t border-outline space-y-6">
        <div class="text-center max-w-xl mx-auto mb-6">
          <span class="text-xs font-mono font-bold text-secondary uppercase tracking-widest">Pusat Bantuan</span>
          <h2 class="font-display font-bold text-2xl md:text-3xl text-primary mt-1">Pertanyaan yang Sering Diajukan</h2>
        </div>

        <div class="max-w-3xl mx-auto space-y-3">
          <div
            v-for="(faq, idx) in faqs"
            :key="idx"
            class="border border-outline rounded-xl bg-surface-container-lowest shadow-subtle overflow-hidden transition-all"
          >
            <button
              type="button"
              class="w-full p-4 text-left flex items-center justify-between gap-4 font-bold text-xs sm:text-sm text-primary hover:bg-surface-container-low transition-colors cursor-pointer"
              @click="toggleFaq(idx)"
            >
              <span>{{ faq.q }}</span>
              <ChevronDown
                class="w-4 h-4 text-on-surface-variant transition-transform duration-200 shrink-0"
                :class="openFaqs.includes(idx) ? 'rotate-180 text-secondary' : ''"
              />
            </button>
            <div v-show="openFaqs.includes(idx)" class="px-4 pb-4 text-xs sm:text-sm text-on-surface-variant leading-relaxed border-t border-outline-variant/60 pt-3 bg-surface-container-low/40">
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
import { useToast } from '~/composables/useToast'
import AppButton from '~/components/ui/AppButton.vue'
import {
  Mail,
  Phone,
  MapPin,
  Clock,
  Send,
  CheckCircle2,
  ChevronDown,
  Navigation,
  ExternalLink,
} from 'lucide-vue-next'

const toast = useToast()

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
    q: 'Apakah bisa memesan rajutan grosir dengan model campur (mix)?',
    a: 'Bisa! Melalui menu Paket Grosir, Anda bebas mencampur berbagai model sweater, rok, atau celana rajut dan memilih ukuran yang Anda butuhkan asalkan memenuhi kuota minimum paket (1 lusin, 2 lusin, atau 3 lusin).',
  },
  {
    q: 'Berapa lama proses pengerjaan dan pengiriman pesanan?',
    a: 'Untuk produk ready stock di katalog, pesanan akan dipacking dan diserahkan ke kurir dalam 1x24 jam kerja dari gudang kami di Bandung. Estimasi pengiriman reguler berkisar 1-3 hari kerja tergantung kota tujuan.',
  },
  {
    q: 'Bagaimana jika produk yang diterima tidak sesuai atau ada cacat rajutan?',
    a: 'Saputra Rajut memberikan garansi retur/tukar 100% tanpa biaya tambahan apabila terdapat cacat jahitan benang atau salah kirim. Cukup hubungi CS kami dengan melampirkan video unboxing paket.',
  },
  {
    q: 'Apakah ada fasilitas harga khusus untuk reseller tetap?',
    a: 'Ya! Pelanggan yang telah berbelanja secara berkala dalam jumlah besar akan otomatis terdaftar dalam tier pelanggan VIP Grosir dengan potongan harga langsung di keranjang belanja.',
  },
]

function toggleFaq(idx: number) {
  const index = openFaqs.value.indexOf(idx)
  if (index > -1) {
    openFaqs.value.splice(index, 1)
  } else {
    openFaqs.value.push(idx)
  }
}

function validate() {
  let valid = true
  errors.namaLengkap = ''
  errors.email = ''
  errors.subjek = ''
  errors.pesan = ''

  if (!form.namaLengkap.trim()) {
    errors.namaLengkap = 'Nama lengkap wajib diisi.'
    valid = false
  }

  if (!form.email.trim() || !form.email.includes('@')) {
    errors.email = 'Alamat email valid wajib diisi.'
    valid = false
  }

  if (!form.subjek) {
    errors.subjek = 'Pilih salah satu subjek pertanyaan.'
    valid = false
  }

  if (!form.pesan.trim() || form.pesan.trim().length < 10) {
    errors.pesan = 'Isi pesan minimal 10 karakter.'
    valid = false
  }

  return valid
}

async function handleSubmit() {
  if (!validate()) return

  isSubmitting.value = true
  try {
    const res = await submitContact({
      namaLengkap: form.namaLengkap,
      email: form.email,
      subjek: form.subjek,
      pesan: form.pesan,
    })
    if (res?.success) {
      submitSuccess.value = true
      toast.success('Pesan Anda berhasil terkirim ke Customer Service!', 'Pesan Terkirim')
    } else {
      toast.error('Gagal mengirim pesan. Silakan coba kembali.', 'Gagal')
    }
  } catch (err: any) {
    toast.error('Terjadi gangguan jaringan: ' + (err.message || 'Error'), 'Gagal')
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

useSeoMeta({
  title: 'Kontak & Lokasi Workshop — Saputra Rajut Bandung',
  description: 'Hubungi Customer Service Saputra Rajut untuk konsultasi pakaian rajut, pemesanan paket lusinan grosir, dan alamat workshop di Bandung.',
})
</script>
