<template>
  <nav
    v-if="totalPages > 1"
    class="flex items-center justify-between border-t border-outline-variant/60 px-4 py-3 sm:px-6 font-body"
    aria-label="Pagination"
  >
    <!-- Mobile Pagination Buttons -->
    <div class="flex flex-1 justify-between sm:hidden">
      <button
        @click="goToPage(currentPage - 1)"
        :disabled="currentPage === 1"
        class="relative inline-flex items-center rounded-xl border border-outline-variant bg-white px-4 py-2 text-xs font-semibold text-on-surface-variant hover:bg-surface-container-low transition-colors disabled:opacity-40 disabled:cursor-not-allowed"
      >
        Sebelumnya
      </button>
      <button
        @click="goToPage(currentPage + 1)"
        :disabled="currentPage === totalPages"
        class="relative ml-3 inline-flex items-center rounded-xl border border-outline-variant bg-white px-4 py-2 text-xs font-semibold text-on-surface-variant hover:bg-surface-container-low transition-colors disabled:opacity-40 disabled:cursor-not-allowed"
      >
        Selanjutnya
      </button>
    </div>

    <!-- Desktop Pagination Info + Numbers -->
    <div class="hidden sm:flex sm:flex-1 sm:items-center sm:justify-between">
      <div>
        <p class="text-xs text-on-surface-variant">
          Menampilkan
          <span class="font-bold">{{ startItem }}</span>
          sampai
          <span class="font-bold">{{ endItem }}</span>
          dari
          <span class="font-bold">{{ totalItems }}</span>
          hasil
        </p>
      </div>
      <div>
        <span class="isolate inline-flex -space-x-px rounded-xl shadow-sm border border-outline-variant bg-white overflow-hidden">
          <!-- Previous Button -->
          <button
            @click="goToPage(currentPage - 1)"
            :disabled="currentPage === 1"
            class="relative inline-flex items-center px-3 py-2 text-on-surface-variant hover:bg-surface-container-low transition-colors disabled:opacity-30 disabled:cursor-not-allowed border-r border-outline-variant"
            aria-label="Halaman sebelumnya"
          >
            <svg class="h-4 w-4" viewBox="0 0 16 16" fill="none"><path d="M10 13L5 8l5-5" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"/></svg>
          </button>

          <!-- Pages -->
          <template v-for="page in pagesArray" :key="page">
            <!-- Ellipsis -->
            <span
              v-if="page === -1"
              class="relative inline-flex items-center px-4 py-2 text-xs font-medium text-on-surface-variant/40 border-r border-outline-variant select-none"
            >
              ...
            </span>

            <!-- Active / Inactive page buttons -->
            <button
              v-else
              @click="goToPage(page)"
              :aria-current="currentPage === page ? 'page' : undefined"
              class="relative inline-flex items-center px-4 py-2 text-xs font-semibold border-r border-outline-variant last:border-0 transition-colors"
              :class="currentPage === page
                ? 'bg-primary text-white font-bold'
                : 'text-on-surface-variant hover:bg-surface-container-low'"
            >
              {{ page }}
            </button>
          </template>

          <!-- Next Button -->
          <button
            @click="goToPage(currentPage + 1)"
            :disabled="currentPage === totalPages"
            class="relative inline-flex items-center px-3 py-2 text-on-surface-variant hover:bg-surface-container-low transition-colors disabled:opacity-30 disabled:cursor-not-allowed"
            aria-label="Halaman selanjutnya"
          >
            <svg class="h-4 w-4" viewBox="0 0 16 16" fill="none"><path d="M6 3l5 5-5 5" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"/></svg>
          </button>
        </span>
      </div>
    </div>
  </nav>
</template>

<script setup lang="ts">
interface Props {
  currentPage: number
  totalItems: number
  itemsPerPage: number
  maxVisiblePages?: number
}

const props = withDefaults(defineProps<Props>(), {
  maxVisiblePages: 5,
})

const emit = defineEmits<{
  (e: 'update:currentPage', page: number): void
  (e: 'change', page: number): void
}>()

const totalPages = computed(() => {
  return Math.max(1, Math.ceil(props.totalItems / props.itemsPerPage))
})

const startItem = computed(() => {
  if (props.totalItems === 0) return 0
  return (props.currentPage - 1) * props.itemsPerPage + 1
})

const endItem = computed(() => {
  return Math.min(props.currentPage * props.itemsPerPage, props.totalItems)
})

const pagesArray = computed(() => {
  const current = props.currentPage
  const total = totalPages.value
  const maxVisible = props.maxVisiblePages

  if (total <= maxVisible) {
    return Array.from({ length: total }, (_, i) => i + 1)
  }

  // Handle pagination list with ellipses
  const pages: number[] = []
  const half = Math.floor(maxVisible / 2)
  let start = current - half
  let end = current + half

  if (start <= 1) {
    start = 1
    end = maxVisible
  } else if (end >= total) {
    end = total
    start = total - maxVisible + 1
  }

  // Always include page 1
  if (start > 1) {
    pages.push(1)
    if (start > 2) {
      pages.push(-1) // Ellipsis
    }
  }

  for (let i = start; i <= end; i++) {
    if (i > 1 && i < total) {
      pages.push(i)
    }
  }

  // Always include last page
  if (end < total) {
    if (end < total - 1) {
      pages.push(-1) // Ellipsis
    }
    pages.push(total)
  } else {
    pages.push(total)
  }

  // Ensure first page is in there if not added
  if (pages[0] !== 1) {
    pages.unshift(1)
  }

  return pages
})

function goToPage(page: number) {
  if (page >= 1 && page <= totalPages.value && page !== props.currentPage) {
    emit('update:currentPage', page)
    emit('change', page)
  }
}
</script>
