<template>
  <div class="space-y-6 font-body">
    <!-- Header -->
    <div class="flex flex-col sm:flex-row sm:items-start justify-between gap-4 border-b border-outline pb-4">
      <div>
        <h1 class="font-display font-bold text-2xl sm:text-3xl text-primary">Manajemen Pengguna &amp; Peran Admin</h1>
        <p class="text-xs sm:text-sm text-on-surface-variant mt-1">
          Kelola akun staf internal toko, atur hak akses peran (Super Admin, Admin Gudang, Kasir CS), dan reset kata sandi staf.
        </p>
      </div>

      <AppButton variant="primary" size="sm" @click="openCreateModal">
        <template #icon-left>
          <UserPlus class="w-3.5 h-3.5 mr-1" />
        </template>
        + Tambah Akun Staf
      </AppButton>
    </div>

    <!-- Settings sub-nav -->
    <div class="flex gap-4 border-b border-outline pb-px">
      <NuxtLink
        to="/admin/settings/brand"
        class="pb-3 px-1 text-xs sm:text-sm text-on-surface-variant hover:text-primary transition-colors border-b-2 border-transparent -mb-px"
      >
        Merek &amp; Tampilan
      </NuxtLink>
      <NuxtLink
        to="/admin/settings/integrations"
        class="pb-3 px-1 text-xs sm:text-sm text-on-surface-variant hover:text-primary transition-colors border-b-2 border-transparent -mb-px"
      >
        Integrasi Payment &amp; Ekspedisi
      </NuxtLink>
      <NuxtLink
        to="/admin/settings/users"
        class="pb-3 px-1 text-xs sm:text-sm font-bold text-primary border-b-2 border-primary -mb-px"
      >
        Pengguna &amp; Peran Admin
      </NuxtLink>
      <NuxtLink
        to="/admin/settings"
        class="pb-3 px-1 text-xs sm:text-sm text-on-surface-variant hover:text-primary transition-colors border-b-2 border-transparent -mb-px"
      >
        Semua Pengaturan &rarr;
      </NuxtLink>
    </div>

    <!-- Role Explanation Cards -->
    <div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
      <div class="p-4 bg-surface-container-lowest border border-outline rounded-lg shadow-subtle space-y-1.5">
        <div class="flex items-center gap-2 text-primary font-bold text-xs">
          <ShieldCheck class="w-4 h-4 text-secondary" />
          <span>Super Admin</span>
        </div>
        <p class="text-[11px] text-on-surface-variant leading-relaxed">
          Hak akses penuh ke seluruh fitur: manajemen keuangan, hapus data, ubah pengaturan toko, dan kelola staf.
        </p>
      </div>

      <div class="p-4 bg-surface-container-lowest border border-outline rounded-lg shadow-subtle space-y-1.5">
        <div class="flex items-center gap-2 text-primary font-bold text-xs">
          <Package class="w-4 h-4 text-primary" />
          <span>Admin Gudang</span>
        </div>
        <p class="text-[11px] text-on-surface-variant leading-relaxed">
          Khusus operasional logistik: ubah stok pakaian rajut, cetak resi pengiriman, dan update status pesanan.
        </p>
      </div>

      <div class="p-4 bg-surface-container-lowest border border-outline rounded-lg shadow-subtle space-y-1.5">
        <div class="flex items-center gap-2 text-primary font-bold text-xs">
          <Headphones class="w-4 h-4 text-primary" />
          <span>Kasir &amp; Customer Service</span>
        </div>
        <p class="text-[11px] text-on-surface-variant leading-relaxed">
          Khusus transaksi: melayani pesanan manual, verifikasi pembayaran via WhatsApp, dan membuat voucher diskon.
        </p>
      </div>
    </div>

    <!-- Staff Accounts List -->
    <div class="bg-surface-container-lowest border border-outline rounded-lg p-5 shadow-subtle space-y-4">
      <div class="flex items-center justify-between border-b border-outline pb-3">
        <h2 class="font-display font-bold text-base text-primary">Daftar Akun Pengguna Terdaftar ({{ staffList.length }})</h2>
      </div>

      <div class="overflow-x-auto">
        <table class="w-full text-left text-xs">
          <thead>
            <tr class="bg-surface-container-low text-on-surface-variant font-bold uppercase border-b border-outline">
              <th class="p-3">Nama Staf</th>
              <th class="p-3">Email / Username</th>
              <th class="p-3">Peran (Role)</th>
              <th class="p-3">Status</th>
              <th class="p-3 text-right">Aksi</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-outline-variant/40">
            <tr v-for="staff in staffList" :key="staff.id" class="hover:bg-surface-container-low/50">
              <td class="p-3">
                <div class="flex items-center gap-3">
                  <div class="w-8 h-8 rounded-full bg-primary text-on-primary font-bold text-xs flex items-center justify-center shrink-0">
                    {{ staff.name[0] }}
                  </div>
                  <div>
                    <p class="font-bold text-on-surface text-sm">{{ staff.name }}</p>
                    <span class="text-[10px] text-on-surface-variant font-mono">Dibuat: {{ staff.createdAt }}</span>
                  </div>
                </div>
              </td>
              <td class="p-3 font-mono font-medium text-on-surface">{{ staff.email }}</td>
              <td class="p-3">
                <span
                  v-if="staff.role === 'admin' || staff.role === 'superadmin'"
                  class="px-2.5 py-1 rounded-full text-[10px] font-bold font-mono bg-secondary-subtle text-secondary border border-secondary/30"
                >
                  Administrator
                </span>
                <span
                  v-else-if="staff.role === 'admin_gudang'"
                  class="px-2.5 py-1 rounded-full text-[10px] font-bold font-mono bg-primary-subtle text-primary border border-primary/30"
                >
                  Admin Gudang
                </span>
                <span
                  v-else
                  class="px-2.5 py-1 rounded-full text-[10px] font-bold font-mono bg-surface-container text-on-surface-variant border border-outline"
                >
                  Kasir &amp; CS
                </span>
              </td>
              <td class="p-3">
                <span class="px-2 py-0.5 rounded text-[10px] font-bold bg-success-subtle text-success border border-success/20">
                  Aktif
                </span>
              </td>
              <td class="p-3 text-right space-x-2">
                <button
                  type="button"
                  class="text-xs text-primary hover:underline font-semibold cursor-pointer"
                  @click="openResetPassword(staff)"
                >
                  Ganti Password
                </button>
                <button
                  v-if="staff.email !== 'admin@saputrarajut.id'"
                  type="button"
                  class="text-xs text-error hover:underline font-semibold cursor-pointer"
                  @click="deleteStaff(staff)"
                >
                  Hapus
                </button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Create/Edit Modal -->
    <div
      v-if="showModal"
      class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/60 backdrop-blur-sm"
      @click.self="showModal = false"
    >
      <div class="bg-surface-container-lowest border border-outline rounded-xl p-6 max-w-md w-full shadow-2xl space-y-4">
        <div class="flex items-center justify-between border-b border-outline pb-3">
          <h3 class="font-display font-bold text-base text-primary">
            {{ isResetMode ? `Ganti Password: ${currentStaff?.name}` : 'Tambah Akun Pengguna Baru' }}
          </h3>
          <button type="button" class="text-on-surface-variant hover:text-on-surface text-xl cursor-pointer" @click="showModal = false">&times;</button>
        </div>

        <form @submit.prevent="handleSaveStaff" class="space-y-4">
          <template v-if="!isResetMode">
            <div>
              <label class="block text-xs font-bold text-on-surface mb-1">Nama Lengkap Staf *</label>
              <input v-model="form.name" type="text" required class="input-field bg-surface-container-low text-xs" placeholder="Contoh: Rian Anggara" />
            </div>

            <div>
              <label class="block text-xs font-bold text-on-surface mb-1">Email / Username Login *</label>
              <input v-model="form.email" type="text" required class="input-field bg-surface-container-low text-xs font-mono" placeholder="rian@saputrarajut.id" />
            </div>

            <div>
              <label class="block text-xs font-bold text-on-surface mb-1">Peran &amp; Hak Akses *</label>
              <select v-model="form.role" class="input-field bg-surface-container-low text-xs cursor-pointer">
                <option value="admin">Administrator (Akses Penuh)</option>
                <option value="admin_gudang">Admin Gudang (Stok &amp; Logistik)</option>
                <option value="kasir_cs">Kasir &amp; Customer Service</option>
              </select>
            </div>
          </template>

          <div>
            <label class="block text-xs font-bold text-on-surface mb-1">
              {{ isResetMode ? 'Kata Sandi Baru *' : 'Kata Sandi (Password) *' }}
            </label>
            <input
              v-model="form.password"
              type="password"
              required
              minlength="6"
              class="input-field bg-surface-container-low text-xs font-mono"
              placeholder="Minimal 6 karakter"
            />
          </div>

          <div class="flex items-center justify-end gap-2.5 pt-3 border-t border-outline">
            <AppButton type="button" variant="outline" size="sm" @click="showModal = false">Batal</AppButton>
            <AppButton type="submit" variant="primary" size="sm">
              {{ isResetMode ? 'Simpan Sandi Baru' : 'Daftarkan Staf' }}
            </AppButton>
          </div>
        </form>
      </div>
    </div>

    <AppConfirmModal ref="confirmModalRef" />
  </div>
</template>

<script setup lang="ts">
import { ref, reactive } from 'vue'
import { useToast } from '~/composables/useToast'
import AppButton from '~/components/ui/AppButton.vue'
import AppConfirmModal from '~/components/ui/AppConfirmModal.vue'
import { ShieldCheck, Package, Headphones, UserPlus } from 'lucide-vue-next'

definePageMeta({ layout: 'admin' })

const toast = useToast()
const confirmModalRef = ref<InstanceType<typeof AppConfirmModal> | null>(null)

interface StaffItem {
  id: string
  name: string
  email: string
  role: 'admin' | 'admin_gudang' | 'kasir_cs' | 'superadmin'
  createdAt: string
}

const staffList = ref<StaffItem[]>([
  { id: 'usr-1', name: 'Administrator Utama', email: 'admin@saputrarajut.id', role: 'admin', createdAt: '2026-01-10' },
  { id: 'usr-2', name: 'Staf Gudang Rajut', email: 'gudang@saputrarajut.id', role: 'admin_gudang', createdAt: '2026-02-01' },
  { id: 'usr-3', name: 'Customer Service & Kasir', email: 'cs@saputrarajut.id', role: 'kasir_cs', createdAt: '2026-02-15' },
])

const showModal = ref(false)
const isResetMode = ref(false)
const currentStaff = ref<StaffItem | null>(null)

const form = reactive({
  name: '',
  email: '',
  role: 'admin_gudang' as 'admin' | 'admin_gudang' | 'kasir_cs' | 'superadmin',
  password: '',
})

function openCreateModal() {
  isResetMode.value = false
  currentStaff.value = null
  form.name = ''
  form.email = ''
  form.role = 'admin_gudang'
  form.password = ''
  showModal.value = true
}

function openResetPassword(staff: StaffItem) {
  isResetMode.value = true
  currentStaff.value = staff
  form.password = ''
  showModal.value = true
}

async function handleSaveStaff() {
  if (isResetMode.value && currentStaff.value) {
    toast.success(`Kata sandi untuk ${currentStaff.value.name} berhasil diubah.`, 'Sandi Diperbarui')
    showModal.value = false
    return
  }

  if (!form.name || !form.email || !form.password) {
    toast.error('Lengkapi semua kolom formulir.', 'Validasi Gagal')
    return
  }

  staffList.value.push({
    id: `usr-${Date.now()}`,
    name: form.name,
    email: form.email,
    role: form.role,
    createdAt: new Date().toISOString().slice(0, 10),
  })

  toast.success(`Akun staf "${form.name}" berhasil dibuat.`, 'Staf Ditambahkan')
  showModal.value = false
}

async function deleteStaff(staff: StaffItem) {
  const ok = await confirmModalRef.value?.show({
    title: 'Hapus Akses Staf',
    message: `Apakah Anda yakin ingin menghapus akun staf "${staff.name}" (${staff.email})? Staf tidak akan dapat login lagi.`,
    confirmText: 'Ya, Hapus Akun',
    variant: 'danger',
  })
  if (ok) {
    staffList.value = staffList.value.filter(s => s.id !== staff.id)
    toast.success(`Akun "${staff.name}" berhasil dihapus.`, 'Akun Dihapus')
  }
}

useHead({ title: 'Manajemen Pengguna — Admin Saputra Rajut' })
</script>
