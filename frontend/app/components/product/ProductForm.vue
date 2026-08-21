<template>
  <form @submit.prevent="handleSubmit" class="space-y-6 font-body">
    <div class="grid grid-cols-1 lg:grid-cols-12 gap-6 items-start">
      <!-- ─── LEFT COLUMN: PRODUCT SPECS & DETAILS (8 COLS) ───────────────── -->
      <div class="lg:col-span-8 space-y-6">
        <!-- 1. Informasi Utama Produk -->
        <div class="bg-surface-container-lowest border border-outline rounded-lg p-6 space-y-5 shadow-subtle">
          <div class="flex items-center justify-between border-b border-outline pb-3">
            <div class="flex items-center gap-2">
              <Package class="w-4 h-4 text-primary" />
              <h2 class="font-display font-bold text-base text-primary">Informasi Utama Produk</h2>
            </div>
            <span class="text-[11px] font-mono text-on-surface-variant font-bold">* Wajib diisi</span>
          </div>

          <div class="space-y-4">
            <div>
              <label for="form-title" class="block font-body text-xs font-bold text-on-surface mb-1.5">
                Nama Produk *
              </label>
              <input
                id="form-title"
                v-model="formData.title"
                type="text"
                class="input-field bg-surface-container-low"
                :class="{ 'border-error ring-1 ring-error': errors.title }"
                placeholder="Contoh: Sweater Rajut Turtleneck Wool Ivory"
                @input="handleTitleChange"
              />
              <p v-if="errors.title" class="text-error text-xs mt-1 font-bold">{{ errors.title }}</p>
            </div>

            <div class="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 gap-4">
              <div>
                <label for="form-sku" class="block font-body text-xs font-bold text-on-surface mb-1.5">
                  Kode SKU / Artikel *
                </label>
                <input
                  id="form-sku"
                  v-model="formData.sku"
                  type="text"
                  class="input-field font-mono text-xs bg-surface-container-low uppercase"
                  placeholder="Contoh: SR-SWT-001"
                />
              </div>

              <div>
                <label for="form-category" class="block font-body text-xs font-bold text-on-surface mb-1.5">
                  Kategori *
                </label>
                <select
                  id="form-category"
                  v-model="formData.category"
                  class="input-field bg-surface-container-low cursor-pointer"
                >
                  <option v-for="cat in availableCategories" :key="cat.slug" :value="cat.slug">
                    {{ cat.label }}
                  </option>
                </select>
              </div>

              <div>
                <label for="form-gauge" class="block font-body text-xs font-bold text-on-surface mb-1.5">
                  Kerapatan (Gauge) *
                </label>
                <select
                  id="form-gauge"
                  v-model="formData.gauge"
                  class="input-field bg-surface-container-low cursor-pointer font-mono"
                >
                  <option value="7gg">7 Gauge (Tebal &amp; Bervolume)</option>
                  <option value="10gg">10 Gauge (Sedang)</option>
                  <option value="12gg">12 Gauge (Standar Halus)</option>
                  <option value="14gg">14 Gauge (Sangat Halus &amp; Ringan)</option>
                </select>
              </div>
            </div>

            <div>
              <label for="form-weight" class="block font-body text-xs font-bold text-on-surface mb-1.5">
                Estimasi Berat Pengiriman (gram)
              </label>
              <input
                id="form-weight"
                v-model.number="formData.weight"
                type="number"
                min="50"
                step="50"
                class="input-field font-mono bg-surface-container-low max-w-xs"
                placeholder="300"
              />
            </div>

            <div>
              <label for="form-description" class="block font-body text-xs font-bold text-on-surface mb-1.5">
                Deskripsi Produk *
              </label>
              <textarea
                id="form-description"
                v-model="formData.description"
                rows="4"
                class="input-field bg-surface-container-low h-auto py-2.5 resize-none leading-relaxed"
                :class="{ 'border-error ring-1 ring-error': errors.description }"
                placeholder="Jelaskan karakteristik bahan, keunggulan rajutan, kerapatan benang, dan kenyamanan saat dikenakan..."
              />
              <p v-if="errors.description" class="text-error text-xs mt-1 font-bold">{{ errors.description }}</p>
            </div>
          </div>
        </div>

        <!-- 2. Varian Warna & Foto Khusus Warna (Tanpa Hex Color) -->
        <div class="bg-surface-container-lowest border border-outline rounded-lg p-6 space-y-5 shadow-subtle">
          <div class="flex items-center justify-between border-b border-outline pb-3">
            <div class="flex items-center gap-2">
              <Sparkles class="w-4 h-4 text-secondary" />
              <h2 class="font-display font-bold text-base text-primary">Varian Warna &amp; Foto Warna Produk</h2>
            </div>
            <button
              type="button"
              class="text-xs font-bold text-secondary hover:underline flex items-center gap-1 cursor-pointer"
              @click="addColorVariant"
            >
              + Tambah Varian Warna
            </button>
          </div>

          <p class="text-xs text-on-surface-variant">
            Tuliskan nama warna dan unggah foto asli khusus untuk tiap varian warna. Ketika pembeli mengklik warna di katalog/detail, foto produk akan otomatis berganti ke foto warna yang dipilih.
          </p>

          <div class="space-y-3">
            <div
              v-for="(cv, cvIdx) in formData.colorVariants"
              :key="cvIdx"
              class="p-4 bg-surface-container-low rounded-lg border border-outline space-y-3"
            >
              <div class="flex items-center justify-between gap-3">
                <div class="flex-1">
                  <label class="block text-[11px] font-bold text-on-surface mb-1">Nama Warna</label>
                  <input
                    v-model="cv.name"
                    type="text"
                    placeholder="Contoh: Hitam, Ivory, Terracotta, Cream, Navy..."
                    class="input-field text-xs bg-surface-container-lowest"
                  />
                </div>

                <button
                  type="button"
                  class="p-2 text-on-surface-variant hover:text-error hover:bg-error-subtle rounded transition-colors self-end cursor-pointer"
                  title="Hapus varian warna"
                  @click="removeColorVariant(cvIdx)"
                >
                  <Trash2 class="w-4 h-4" />
                </button>
              </div>

              <!-- Color Photo Direct Upload -->
              <div class="flex items-center gap-4 pt-2 border-t border-outline-variant/60">
                <div v-if="cv.imageUrl" class="relative group shrink-0">
                  <img
                    :src="cv.imageUrl"
                    :alt="cv.name"
                    class="w-14 h-14 object-cover rounded-md border border-outline bg-white"
                  />
                  <button
                    type="button"
                    class="absolute -top-1.5 -right-1.5 w-5 h-5 bg-error text-white rounded-full flex items-center justify-center text-xs opacity-0 group-hover:opacity-100 transition-opacity cursor-pointer shadow-subtle"
                    title="Hapus foto varian"
                    @click="cv.imageUrl = ''"
                  >
                    &times;
                  </button>
                </div>

                <div class="flex-1">
                  <div class="flex items-center gap-2">
                    <button
                      type="button"
                      :disabled="isUploadingColor === cvIdx"
                      class="py-1.5 px-3 rounded border border-dashed border-outline text-xs font-semibold text-primary hover:border-secondary hover:text-secondary hover:bg-secondary-subtle transition-colors flex items-center gap-1.5 cursor-pointer disabled:opacity-50"
                      @click="triggerColorUpload(cvIdx)"
                    >
                      <RefreshCw v-if="isUploadingColor === cvIdx" class="w-3.5 h-3.5 animate-spin text-secondary" />
                      <UploadCloud v-else class="w-3.5 h-3.5" />
                      <span>{{ isUploadingColor === cvIdx ? 'Mengunggah...' : (cv.imageUrl ? 'Ganti Foto Warna' : 'Unggah Foto Warna Ini') }}</span>
                    </button>
                    <input
                      :ref="(el) => setColorFileInputRef(el, cvIdx)"
                      type="file"
                      accept="image/*"
                      class="hidden"
                      @change="(e) => handleColorFileSelected(e, cvIdx)"
                    />
                    <span v-if="cv.imageUrl" class="text-[11px] font-mono text-success font-bold">&check; Foto Terpasang</span>
                  </div>
                </div>
              </div>
            </div>

            <div v-if="formData.colorVariants.length === 0" class="p-4 text-center border-2 border-dashed border-outline rounded-lg bg-surface-container-lowest text-xs text-on-surface-variant">
              Belum ada varian warna. Klik <strong>"+ Tambah Varian Warna"</strong> di atas.
            </div>
          </div>
        </div>

        <!-- 3. Harga & Total Stok -->
        <div class="bg-surface-container-lowest border border-outline rounded-lg p-6 space-y-5 shadow-subtle">
          <div class="flex items-center gap-2 border-b border-outline pb-3">
            <Coins class="w-4 h-4 text-primary" />
            <h2 class="font-display font-bold text-base text-primary">Harga &amp; Total Stok</h2>
          </div>

          <div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
            <div>
              <label for="form-price" class="block font-body text-xs font-bold text-on-surface mb-1.5">
                Harga Jual Eceran (Rp) *
              </label>
              <input
                id="form-price"
                v-model.number="formData.price"
                type="number"
                min="0"
                step="1000"
                class="input-field font-mono font-bold text-primary bg-surface-container-low"
                :class="{ 'border-error ring-1 ring-error': errors.price }"
                placeholder="Contoh: 125000"
              />
              <p v-if="errors.price" class="text-error text-xs mt-1 font-bold">{{ errors.price }}</p>
            </div>

            <div>
              <label for="form-original-price" class="block font-body text-xs font-bold text-on-surface mb-1.5">
                Harga Coret / Normal (Rp)
              </label>
              <input
                id="form-original-price"
                v-model.number="formData.originalPrice"
                type="number"
                min="0"
                step="1000"
                class="input-field font-mono bg-surface-container-low"
                placeholder="Contoh: 145000"
              />
              <span class="text-[10px] text-on-surface-variant mt-1 block">Opsional untuk promo diskon eceran</span>
            </div>

            <div>
              <label for="form-total-stock" class="block font-body text-xs font-bold text-on-surface mb-1.5">
                Total Stok Keseluruhan (pcs) *
              </label>
              <input
                id="form-total-stock"
                v-model.number="formData.stock"
                type="number"
                min="0"
                class="input-field font-mono font-bold bg-surface-container-low"
                placeholder="Contoh: 50"
              />
            </div>
          </div>
        </div>

        <!-- 4. Pilihan Ukuran (Bisa Di-Add & Di-Hapus) -->
        <div class="bg-surface-container-lowest border border-outline rounded-lg p-6 space-y-4 shadow-subtle">
          <div class="flex items-center justify-between border-b border-outline pb-3">
            <div class="flex items-center gap-2">
              <Layers class="w-4 h-4 text-primary" />
              <h2 class="font-display font-bold text-base text-primary">Kelola Ukuran &amp; Stok Varian</h2>
            </div>
            <span class="text-xs text-on-surface-variant font-mono">{{ activeSizesList.length }} Ukuran Tersedia</span>
          </div>

          <p class="text-xs text-on-surface-variant">
            Anda dapat menambah ukuran baru (misal: S, M, L, XL, XXL, All Size, Jumbo) dan menghapus ukuran yang tidak tersedia.
          </p>

          <!-- Active Sizes Grid with Stock & Delete Button -->
          <div v-if="activeSizesList.length > 0" class="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 gap-3">
            <div
              v-for="s in activeSizesList"
              :key="s"
              class="p-3 rounded-lg border border-secondary bg-secondary-subtle ring-1 ring-secondary/30 relative space-y-2"
            >
              <div class="flex items-center justify-between">
                <span class="font-bold text-xs text-primary">{{ s }}</span>
                <button
                  type="button"
                  class="w-5 h-5 rounded-full bg-surface-container text-error hover:bg-error hover:text-white flex items-center justify-center text-xs transition-colors cursor-pointer"
                  title="Hapus ukuran ini"
                  @click="removeSize(s)"
                >
                  &times;
                </button>
              </div>

              <div>
                <label class="block text-[10px] text-on-surface-variant font-medium mb-0.5">Stok (pcs):</label>
                <input
                  v-model.number="sizeStocks[s]"
                  type="number"
                  min="0"
                  placeholder="0"
                  class="w-full text-center py-1 text-xs font-mono font-bold rounded border border-outline bg-surface-container-lowest"
                  @input="recalculateTotalStock"
                />
              </div>
            </div>
          </div>

          <div v-else class="p-4 text-center border-2 border-dashed border-outline rounded-lg bg-surface-container-lowest text-xs text-on-surface-variant">
            Belum ada ukuran aktif. Tambahkan ukuran di bawah.
          </div>

          <!-- Add Size Input & Quick Presets -->
          <div class="pt-3 border-t border-outline-variant space-y-3">
            <div class="flex items-center gap-2 max-w-md">
              <input
                v-model="customSizeInput"
                type="text"
                placeholder="Ketik ukuran baru (misal: S, M, L, XL, All Size, Jumbo)..."
                class="input-field text-xs bg-surface-container-low flex-1"
                @keyup.enter="addCustomSize"
              />
              <AppButton type="button" variant="primary" size="sm" @click="addCustomSize">
                + Tambah Ukuran
              </AppButton>
            </div>

            <!-- Quick Preset Tags -->
            <div class="flex flex-wrap items-center gap-1.5">
              <span class="text-[11px] text-on-surface-variant font-medium mr-1">Pilihan Cepat:</span>
              <button
                v-for="preset in ['S', 'M', 'L', 'XL', 'XXL', 'All Size', 'Jumbo']"
                :key="preset"
                type="button"
                :disabled="activeSizesList.includes(preset)"
                class="px-2 py-0.5 rounded text-[11px] font-mono border transition-colors cursor-pointer disabled:opacity-40 disabled:cursor-not-allowed"
                :class="activeSizesList.includes(preset) ? 'bg-surface-container text-on-surface-variant border-outline' : 'bg-surface-container-lowest text-primary border-outline hover:border-primary'"
                @click="addPresetSize(preset)"
              >
                + {{ preset }}
              </button>
            </div>
          </div>
        </div>

        <!-- 5. Tabel Panduan Ukuran (Size Chart Guide) -->
        <div class="bg-surface-container-lowest border border-outline rounded-lg p-6 space-y-4 shadow-subtle">
          <div class="flex items-center justify-between border-b border-outline pb-3">
            <div class="flex items-center gap-2">
              <Ruler class="w-4 h-4 text-primary" />
              <h2 class="font-display font-bold text-base text-primary">Tabel Panduan Ukuran (Size Chart)</h2>
            </div>
            <div class="flex items-center gap-2">
              <button
                type="button"
                class="text-xs text-primary hover:underline font-semibold cursor-pointer"
                @click="populateDefaultSizeChart"
              >
                Template Standar
              </button>
              <button
                type="button"
                class="text-xs text-secondary hover:underline font-bold cursor-pointer"
                @click="addSizeChartRow"
              >
                + Baris Ukuran
              </button>
            </div>
          </div>

          <p class="text-xs text-on-surface-variant">
            Tabel ini akan ditampilkan di modal panduan ukuran halaman produk untuk memudahkan pembeli memilih ukuran yang pas.
          </p>

          <div v-if="formData.sizeChart.length > 0" class="overflow-x-auto">
            <table class="w-full text-left text-xs font-body">
              <thead>
                <tr class="bg-surface-container-low text-on-surface-variant uppercase font-bold border-b border-outline">
                  <th class="p-2.5">Ukuran</th>
                  <th class="p-2.5">Panjang Baju (cm)</th>
                  <th class="p-2.5">Lebar Dada (cm)</th>
                  <th class="p-2.5">Panjang Lengan (cm)</th>
                  <th class="p-2.5">Lingkar Pinggul (cm)</th>
                  <th class="p-2.5 text-center w-10">Aksi</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-outline-variant/40">
                <tr v-for="(row, rIdx) in formData.sizeChart" :key="rIdx">
                  <td class="p-2">
                    <input
                      v-model="row.size"
                      type="text"
                      class="input-field text-xs py-1 h-8 bg-surface-container-lowest font-bold text-primary"
                    />
                  </td>
                  <td class="p-2">
                    <input
                      v-model="row.panjangBaju"
                      type="text"
                      placeholder="Contoh: 68 cm"
                      class="input-field text-xs py-1 h-8 bg-surface-container-lowest"
                    />
                  </td>
                  <td class="p-2">
                    <input
                      v-model="row.lebarDada"
                      type="text"
                      placeholder="Contoh: 52 cm"
                      class="input-field text-xs py-1 h-8 bg-surface-container-lowest"
                    />
                  </td>
                  <td class="p-2">
                    <input
                      v-model="row.panjangLengan"
                      type="text"
                      placeholder="Contoh: 58 cm"
                      class="input-field text-xs py-1 h-8 bg-surface-container-lowest"
                    />
                  </td>
                  <td class="p-2">
                    <input
                      v-model="row.lingkarPinggul"
                      type="text"
                      placeholder="Opsional"
                      class="input-field text-xs py-1 h-8 bg-surface-container-lowest"
                    />
                  </td>
                  <td class="p-2 text-center">
                    <button
                      type="button"
                      class="p-1 text-on-surface-variant hover:text-error hover:bg-error-subtle rounded transition-colors cursor-pointer"
                      title="Hapus baris"
                      @click="removeSizeChartRow(rIdx)"
                    >
                      <Trash2 class="w-3.5 h-3.5" />
                    </button>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>

          <div v-else class="p-4 text-center text-xs text-on-surface-variant bg-surface-container-low/50 rounded border border-dashed border-outline">
            Belum ada tabel ukuran. Klik "Template Standar" untuk mengisi otomatis ukuran S–XXL.
          </div>
        </div>

        <!-- 6. Komposisi Bahan & Petunjuk Perawatan -->
        <div class="bg-surface-container-lowest border border-outline rounded-lg p-6 space-y-4 shadow-subtle">
          <div class="flex items-center gap-2 border-b border-outline pb-3">
            <Sparkles class="w-4 h-4 text-primary" />
            <h2 class="font-display font-bold text-base text-primary">Spesifikasi Material &amp; Perawatan</h2>
          </div>

          <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <div>
              <label for="form-material" class="block font-body text-xs font-bold text-on-surface mb-1.5">
                Komposisi Benang
              </label>
              <input
                id="form-material"
                v-model="formData.material"
                type="text"
                class="input-field bg-surface-container-low"
                placeholder="Contoh: 100% Benang Katun Rajut Pilihan"
              />
            </div>

            <div>
              <label for="form-care" class="block font-body text-xs font-bold text-on-surface mb-1.5">
                Petunjuk Pencucian / Perawatan
              </label>
              <input
                id="form-care"
                v-model="formData.careDetails"
                type="text"
                class="input-field bg-surface-container-low"
                placeholder="Contoh: Cuci manual air dingin, jangan disikat, jemur mendatar"
              />
            </div>
          </div>
        </div>
      </div>

      <!-- ─── RIGHT COLUMN: MEDIA GALLERY & PUBLICATION (4 COLS) ──────────── -->
      <div class="lg:col-span-4 space-y-6">
        <!-- Foto Galeri Produk (Hanya Upload Langsung dari Komputer) -->
        <div class="bg-surface-container-lowest border border-outline rounded-lg p-6 space-y-4 shadow-subtle">
          <div class="flex items-center justify-between border-b border-outline pb-3">
            <div class="flex items-center gap-2">
              <ImageIcon class="w-4 h-4 text-primary" />
              <h3 class="font-display font-bold text-base text-primary">Galeri Foto Produk</h3>
            </div>
            <span class="text-[11px] font-mono text-on-surface-variant font-bold">{{ formData.images.length }} Foto</span>
          </div>

          <!-- Direct Upload Button -->
          <div class="space-y-2">
            <button
              type="button"
              :disabled="isUploading"
              class="w-full py-3 px-4 border-2 border-dashed border-primary/40 rounded-lg text-xs font-bold text-primary hover:border-secondary hover:text-secondary hover:bg-secondary-subtle transition-all flex items-center justify-center gap-2 cursor-pointer disabled:opacity-50 shadow-subtle"
              @click="triggerFileUpload"
            >
              <RefreshCw v-if="isUploading" class="w-4 h-4 animate-spin text-secondary" />
              <UploadCloud v-else class="w-4 h-4" />
              <span>{{ isUploading ? 'Mengunggah Foto ke Server...' : 'Unggah Foto (Bisa Pilih Banyak)' }}</span>
            </button>
            <input ref="fileInputRef" type="file" accept="image/*" multiple class="hidden" @change="handleFileSelected" />
            <p class="text-[10px] text-on-surface-variant text-center">Format: JPG, PNG, WebP (Bisa pilih beberapa foto sekaligus)</p>
          </div>

          <!-- Thumbnail Grid Preview -->
          <div v-if="formData.images.length > 0" class="space-y-2.5 pt-2">
            <div
              v-for="(img, idx) in formData.images"
              :key="idx"
              class="flex items-center gap-3 p-2 bg-surface-container-low rounded-md border border-outline group"
            >
              <img :src="img" :alt="`Foto ${idx + 1}`" class="w-12 h-12 object-cover rounded bg-surface-container shrink-0 border border-outline/50" />
              <div class="flex-1 min-w-0">
                <span v-if="idx === 0" class="text-[10px] font-mono font-bold uppercase tracking-wider text-secondary bg-secondary-subtle px-1.5 py-0.5 rounded inline-block border border-secondary/30">
                  Foto Sampul Utama
                </span>
                <button
                  v-else
                  type="button"
                  class="text-[11px] text-primary hover:underline font-semibold block text-left truncate cursor-pointer"
                  @click="makeCoverImage(idx)"
                >
                  Jadikan Foto Sampul
                </button>
                <p class="text-[10px] text-on-surface-variant truncate font-mono mt-0.5">{{ img }}</p>
              </div>
              <button
                type="button"
                class="p-1.5 text-on-surface-variant hover:text-error hover:bg-error-subtle rounded transition-colors cursor-pointer"
                title="Hapus foto"
                @click="removeImage(idx)"
              >
                <Trash2 class="w-4 h-4" />
              </button>
            </div>
          </div>

          <div v-else class="py-8 text-center border-2 border-dashed border-outline-variant rounded-lg p-4 bg-surface-container-low/40">
            <ImageIcon class="w-8 h-8 mx-auto text-on-surface-variant/50 mb-2" />
            <p class="text-xs text-on-surface-variant font-medium">Belum ada foto produk yang diunggah.</p>
          </div>
        </div>

        <!-- Integrasi Marketplace (Shopee & TikTok Shop) -->
        <div class="bg-surface-container-lowest border border-outline rounded-lg p-6 space-y-4 shadow-subtle">
          <div class="flex items-center gap-2 border-b border-outline pb-3">
            <ExternalLink class="w-4 h-4 text-primary" />
            <h3 class="font-display font-bold text-base text-primary">Tautan Marketplace</h3>
          </div>
          <p class="text-[11px] text-on-surface-variant leading-relaxed">
            Atur link langsung produk ini di Shopee &amp; TikTok Shop (jika kosong, tombol belanja di halaman produk akan otomatis mengarah ke link toko di Pengaturan).
          </p>
          <div class="space-y-3">
            <div>
              <label class="input-label text-[11px] font-bold">Link Produk di Shopee</label>
              <input
                v-model="formData.shopeeUrl"
                type="url"
                placeholder="https://shopee.co.id/product/..."
                class="input-field text-xs bg-surface-container-low"
              />
            </div>
            <div>
              <label class="input-label text-[11px] font-bold">Link Produk di TikTok Shop</label>
              <input
                v-model="formData.tiktokUrl"
                type="url"
                placeholder="https://shop.tiktok.com/view/product/..."
                class="input-field text-xs bg-surface-container-low"
              />
            </div>
          </div>
        </div>

        <!-- Status Publikasi & Visibilitas -->
        <div class="bg-surface-container-lowest border border-outline rounded-lg p-6 space-y-4 shadow-subtle">
          <div class="flex items-center gap-2 border-b border-outline pb-3">
            <Eye class="w-4 h-4 text-primary" />
            <h3 class="font-display font-bold text-base text-primary">Status Publikasi</h3>
          </div>

          <div class="space-y-3 text-xs">
            <label class="flex items-center justify-between p-3 rounded-lg border border-outline bg-surface-container-low cursor-pointer hover:bg-surface-container">
              <div>
                <span class="font-bold block text-on-surface">Terbitkan ke Katalog</span>
                <span class="text-[11px] text-on-surface-variant">Produk dapat dilihat &amp; dibeli pelanggan</span>
              </div>
              <input
                v-model="formData.isActive"
                type="checkbox"
                class="w-4 h-4 text-primary rounded cursor-pointer"
              />
            </label>

            <label class="flex items-center justify-between p-3 rounded-lg border border-outline bg-surface-container-low cursor-pointer hover:bg-surface-container">
              <div>
                <span class="font-bold block text-on-surface">Tandai Koleksi Baru</span>
                <span class="text-[11px] text-on-surface-variant">Munculkan badge 'BARU' pada katalog</span>
              </div>
              <input
                v-model="formData.isNew"
                type="checkbox"
                class="w-4 h-4 text-primary rounded cursor-pointer"
              />
            </label>

            <label class="flex items-center justify-between p-3 rounded-lg border border-outline bg-surface-container-low cursor-pointer hover:bg-surface-container">
              <div>
                <span class="font-bold block text-on-surface">Tandai Paling Laris (Best Seller)</span>
                <span class="text-[11px] text-on-surface-variant">Prioritaskan di bagian Produk Unggulan</span>
              </div>
              <input
                v-model="formData.isBestSeller"
                type="checkbox"
                class="w-4 h-4 text-primary rounded cursor-pointer"
              />
            </label>
          </div>
        </div>

        <!-- Tombol Aksi Form -->
        <div class="space-y-3">
          <AppButton
            type="submit"
            variant="primary"
            size="lg"
            block
            :loading="isSaving"
            id="btn-save-product-submit"
          >
            <template #icon-left>
              <Save class="w-4 h-4 mr-1.5" />
            </template>
            {{ isEdit ? 'Simpan Perubahan Produk' : 'Terbitkan Produk Baru' }}
          </AppButton>

          <AppButton
            type="button"
            variant="outline"
            size="md"
            block
            @click="emit('cancel')"
          >
            Batal
          </AppButton>
        </div>
      </div>
    </div>
  </form>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted, watch } from 'vue'
import type { Product, ColorVariantItem, SizeChartRow, Category } from '~/types'
import { useToast } from '~/composables/useToast'
import { uploadAdminFile, fetchCategories } from '~/services/api'
import AppButton from '~/components/ui/AppButton.vue'
import {
  Package,
  Coins,
  Layers,
  Sparkles,
  ImageIcon,
  UploadCloud,
  Eye,
  Trash2,
  Save,
  RefreshCw,
  Ruler,
  ExternalLink,
} from 'lucide-vue-next'

interface Props {
  product?: Product | null
  isSaving?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  product: null,
  isSaving: false,
})

const emit = defineEmits<{
  (e: 'submit', payload: any): void
  (e: 'cancel'): void
}>()

const toast = useToast()
const isEdit = ref(false)
const isUploading = ref(false)
const isUploadingColor = ref<number | null>(null)
const fileInputRef = ref<HTMLInputElement | null>(null)
const colorFileInputRefs = ref<Record<number, HTMLInputElement>>({})
const customSizeInput = ref('')
const availableCategories = ref<Category[]>([
  { id: 'cat-1', label: 'Baju & Sweater', slug: 'baju' },
  { id: 'cat-2', label: 'Celana Rajut', slug: 'celana' },
  { id: 'cat-3', label: 'Rok Rajut', slug: 'rok' },
  { id: 'cat-4', label: 'Cardigan & Aksesoris', slug: 'aksesoris' },
])

const activeSizesList = ref<string[]>(['S', 'M', 'L', 'XL'])
const sizeStocks = reactive<Record<string, number>>({})

const formData = reactive({
  title: '',
  sku: '',
  category: 'baju',
  gauge: '12gg',
  color: '',
  colorHex: '#121316',
  colorVariants: [] as ColorVariantItem[],
  weight: 300,
  description: '',
  price: 0,
  originalPrice: 0,
  stock: 0,
  sizes: ['S', 'M', 'L', 'XL'] as string[],
  sizeChart: [] as SizeChartRow[],
  material: '',
  careDetails: '',
  shopeeUrl: '',
  tiktokUrl: '',
  images: [] as string[],
  isActive: true,
  isNew: true,
  isBestSeller: false,
})

const errors = reactive({
  title: '',
  description: '',
  price: '',
})

function setColorFileInputRef(el: any, idx: number) {
  if (el) {
    colorFileInputRefs.value[idx] = el
  }
}

onMounted(async () => {
  try {
    const cats = await fetchCategories()
    if (cats && cats.length > 0) {
      availableCategories.value = cats
    }
  } catch (e) {}

  if (props.product) {
    isEdit.value = true
    const p = props.product
    formData.title = p.title || ''
    formData.sku = (p as any).sku || `SR-${(p.category || 'PROD').toUpperCase()}-${p.id.slice(0, 4)}`
    formData.category = p.category || 'baju'
    formData.gauge = p.gauge || '12gg'
    formData.color = p.color || ''
    formData.colorHex = p.colorHex || '#121316'
    formData.colorVariants = Array.isArray((p as any).colorVariants) && (p as any).colorVariants.length > 0
      ? [...(p as any).colorVariants]
      : (p.color ? [{ name: p.color, imageUrl: p.images?.[0] || '' }] : [])
    formData.description = p.description || ''
    formData.price = p.price || (p as any).basePrice || 0
    formData.originalPrice = p.originalPrice || 0
    formData.stock = p.stock || 0
    activeSizesList.value = Array.isArray(p.sizes) && p.sizes.length > 0 ? [...p.sizes] : ['S', 'M', 'L', 'XL']
    formData.sizes = [...activeSizesList.value]
    formData.sizeChart = Array.isArray((p as any).sizeChart) ? [...(p as any).sizeChart] : []
    formData.material = p.material || ''
    formData.careDetails = p.careDetails || ''
    formData.shopeeUrl = p.shopeeUrl || ''
    formData.tiktokUrl = p.tiktokUrl || ''
    formData.images = Array.isArray(p.images) && p.images.length > 0 ? [...p.images] : []
    formData.isActive = p.isActive !== false
    formData.isNew = !!p.isNew
    formData.isBestSeller = !!p.isBestSeller

    // Distribute stock to sizes
    const perSize = Math.floor(formData.stock / Math.max(1, activeSizesList.value.length))
    activeSizesList.value.forEach((s) => {
      sizeStocks[s] = perSize
    })
  } else {
    // Default initial color variant & size chart
    formData.colorVariants = [
      { name: 'Hitam', imageUrl: '' }
    ]
    activeSizesList.value.forEach((s) => {
      sizeStocks[s] = 10
    })
    recalculateTotalStock()
    populateDefaultSizeChart()
  }
})

watch(() => props.product, (newVal) => {
  if (newVal) {
    isEdit.value = true
    formData.title = newVal.title
    formData.price = newVal.price || (newVal as any).basePrice || 0
    formData.originalPrice = newVal.originalPrice || 0
    formData.stock = newVal.stock
    formData.description = newVal.description || ''
    formData.images = Array.isArray(newVal.images) ? [...newVal.images] : []
    if ((newVal as any).colorVariants) formData.colorVariants = [...(newVal as any).colorVariants]
    if ((newVal as any).sizeChart) formData.sizeChart = [...(newVal as any).sizeChart]
  }
})

function handleTitleChange() {
  if (formData.title.trim()) {
    errors.title = ''
    if (!isEdit.value && !formData.sku) {
      const code = formData.title.replace(/[^a-zA-Z0-9]/g, '').slice(0, 4).toUpperCase()
      formData.sku = `SR-${code}-${Math.floor(100 + Math.random() * 900)}`
    }
  }
}

function addColorVariant() {
  formData.colorVariants.push({
    name: '',
    imageUrl: '',
  })
}

function removeColorVariant(idx: number) {
  formData.colorVariants.splice(idx, 1)
}

function triggerColorUpload(idx: number) {
  colorFileInputRefs.value[idx]?.click()
}

async function handleColorFileSelected(e: Event, idx: number) {
  const target = e.target as HTMLInputElement
  const file = target.files?.[0]
  if (!file) return

  isUploadingColor.value = idx
  try {
    const res = await uploadAdminFile(file)
    if (res && res.url) {
      if (formData.colorVariants[idx]) {
        formData.colorVariants[idx]!.imageUrl = res.url
      }
      // Also add to gallery if not present
      if (!formData.images.includes(res.url)) {
        formData.images.push(res.url)
      }
      toast.success('Foto varian warna berhasil diunggah!', 'Upload Selesai')
    } else {
      toast.error(res.error || 'Gagal mengunggah foto warna.', 'Upload Gagal')
    }
  } catch (err: any) {
    toast.error('Terjadi kesalahan saat mengunggah: ' + (err.message || 'Error server'), 'Upload Gagal')
  } finally {
    isUploadingColor.value = null
    if (target) target.value = ''
  }
}

function addCustomSize() {
  const size = customSizeInput.value.trim()
  if (size) {
    if (!activeSizesList.value.includes(size)) {
      activeSizesList.value.push(size)
      sizeStocks[size] = 10
      formData.sizes = [...activeSizesList.value]
      recalculateTotalStock()
      toast.success(`Ukuran '${size}' ditambahkan.`, 'Ukuran')
    }
    customSizeInput.value = ''
  }
}

function addPresetSize(size: string) {
  if (!activeSizesList.value.includes(size)) {
    activeSizesList.value.push(size)
    sizeStocks[size] = 10
    formData.sizes = [...activeSizesList.value]
    recalculateTotalStock()
    toast.success(`Ukuran '${size}' ditambahkan.`, 'Ukuran')
  }
}

function removeSize(size: string) {
  const index = activeSizesList.value.indexOf(size)
  if (index > -1) {
    activeSizesList.value.splice(index, 1)
    delete sizeStocks[size]
    formData.sizes = [...activeSizesList.value]
    recalculateTotalStock()
    toast.info(`Ukuran '${size}' dihapus.`, 'Ukuran')
  }
}

function recalculateTotalStock() {
  let total = 0
  activeSizesList.value.forEach((s) => {
    total += Number(sizeStocks[s]) || 0
  })
  formData.stock = total
}

function addSizeChartRow() {
  formData.sizeChart.push({
    size: 'M',
    panjangBaju: '68 cm',
    lebarDada: '52 cm',
    panjangLengan: '58 cm',
    lingkarPinggul: '50 cm',
  })
}

function removeSizeChartRow(idx: number) {
  formData.sizeChart.splice(idx, 1)
}

function populateDefaultSizeChart() {
  formData.sizeChart = [
    { size: 'S', panjangBaju: '66 cm', lebarDada: '50 cm', panjangLengan: '56 cm', lingkarPinggul: '48 cm' },
    { size: 'M', panjangBaju: '68 cm', lebarDada: '52 cm', panjangLengan: '58 cm', lingkarPinggul: '50 cm' },
    { size: 'L', panjangBaju: '70 cm', lebarDada: '54 cm', panjangLengan: '60 cm', lingkarPinggul: '52 cm' },
    { size: 'XL', panjangBaju: '72 cm', lebarDada: '56 cm', panjangLengan: '62 cm', lingkarPinggul: '54 cm' },
    { size: 'XXL', panjangBaju: '74 cm', lebarDada: '58 cm', panjangLengan: '64 cm', lingkarPinggul: '56 cm' },
    { size: 'All Size', panjangBaju: '70 cm (elastis)', lebarDada: '54 cm (elastis)', panjangLengan: '60 cm', lingkarPinggul: '52 cm' },
  ]
  toast.info('Template panduan ukuran standar berhasil dimuat.', 'Panduan Ukuran')
}

function triggerFileUpload() {
  fileInputRef.value?.click()
}

async function handleFileSelected(e: Event) {
  const target = e.target as HTMLInputElement
  const files = target.files ? Array.from(target.files) : []
  if (files.length === 0) return

  isUploading.value = true
  let successCount = 0
  try {
    for (const file of files) {
      try {
        const res = await uploadAdminFile(file)
        if (res && res.url) {
          formData.images.push(res.url)
          successCount++
        }
      } catch (err) {
        console.error('Failed to upload a file:', err)
      }
    }
    if (successCount > 0) {
      toast.success(`${successCount} foto produk berhasil diunggah!`, 'Upload Selesai')
    } else {
      toast.error('Gagal mengunggah foto.', 'Upload Gagal')
    }
  } catch (err: any) {
    toast.error('Terjadi kesalahan saat mengunggah foto: ' + (err.message || 'Error server'), 'Upload Gagal')
  } finally {
    isUploading.value = false
    if (target) target.value = ''
  }
}

function removeImage(idx: number) {
  formData.images.splice(idx, 1)
  toast.info('Foto dihapus dari galeri.', 'Galeri')
}

function makeCoverImage(idx: number) {
  const item = formData.images.splice(idx, 1)[0]
  if (item) {
    formData.images.unshift(item)
    toast.success('Foto sampul utama berhasil diubah.', 'Sampul Produk')
  }
}

function validate() {
  let valid = true
  errors.title = ''
  errors.description = ''
  errors.price = ''

  if (!formData.title.trim()) {
    errors.title = 'Nama produk wajib diisi.'
    valid = false
  }

  if (!formData.description.trim()) {
    errors.description = 'Deskripsi produk wajib diisi.'
    valid = false
  }

  if (!formData.price || formData.price <= 0) {
    errors.price = 'Harga jual harus lebih dari Rp 0.'
    valid = false
  }

  return valid
}

function handleSubmit() {
  if (!validate()) {
    toast.error('Mohon lengkapi semua bidang bertanda wajib (*).', 'Form Belum Lengkap')
    return
  }

  // Sync primary color from first variant if available
  const primaryColor = formData.colorVariants[0]?.name || formData.color || 'Default'
  formData.sizes = [...activeSizesList.value]

  const payload = {
    ...formData,
    color: primaryColor,
    sizes: [...activeSizesList.value],
    sizeStocks: { ...sizeStocks },
  }

  emit('submit', payload)
}
</script>
