<template>
  <div class="w-full">
    <ClientOnly>
      <apexchart
        v-if="chartSeries.length > 0"
        :type="type"
        :height="height"
        :options="chartOptions"
        :series="chartSeries"
      />
      <div v-else class="h-64 flex items-center justify-center text-xs text-on-surface-variant bg-surface-container-low/40 rounded border border-dashed border-outline">
        Belum ada data grafik yang dapat ditampilkan.
      </div>
      <template #fallback>
        <div class="h-64 flex items-center justify-center text-xs text-on-surface-variant bg-surface-container-low animate-pulse rounded">
          Memuat visualisasi grafik omzet...
        </div>
      </template>
    </ClientOnly>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'

interface Props {
  type?: 'area' | 'bar' | 'line'
  height?: number | string
  categories?: string[]
  seriesData?: number[]
  seriesName?: string
  currency?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  type: 'area',
  height: 320,
  categories: () => ['Sen', 'Sel', 'Rab', 'Kam', 'Jum', 'Sab', 'Min'],
  seriesData: () => [0, 0, 0, 0, 0, 0, 0],
  seriesName: 'Omzet Penjualan',
  currency: true,
})

const chartSeries = computed(() => [
  {
    name: props.seriesName,
    data: props.seriesData,
  },
])

const chartOptions = computed(() => ({
  chart: {
    type: props.type,
    height: props.height,
    toolbar: { show: false },
    zoom: { enabled: false },
    fontFamily: 'Plus Jakarta Sans, sans-serif',
    background: 'transparent',
    animations: {
      enabled: true,
      easing: 'easeinout',
      speed: 800,
    },
  },
  colors: ['#C5A059'],
  fill: {
    type: props.type === 'area' ? 'gradient' : 'solid',
    gradient: {
      shadeIntensity: 1,
      opacityFrom: 0.45,
      opacityTo: 0.05,
      stops: [0, 90, 100],
      colorStops: [
        { offset: 0, color: '#C5A059', opacity: 0.4 },
        { offset: 100, color: '#C5A059', opacity: 0.02 },
      ],
    },
  },
  dataLabels: { enabled: false },
  stroke: {
    curve: 'smooth',
    width: 3,
    colors: ['#C5A059'],
  },
  grid: {
    borderColor: '#e8e5df',
    strokeDashArray: 4,
    xaxis: { lines: { show: false } },
    yaxis: { lines: { show: true } },
    padding: { top: 0, right: 10, bottom: 0, left: 10 },
  },
  xaxis: {
    categories: props.categories,
    labels: {
      style: {
        colors: '#5a544b',
        fontSize: '11px',
        fontFamily: 'JetBrains Mono, monospace',
      },
    },
    axisBorder: { show: false },
    axisTicks: { show: false },
  },
  yaxis: {
    labels: {
      style: {
        colors: '#5a544b',
        fontSize: '11px',
        fontFamily: 'JetBrains Mono, monospace',
      },
      formatter: (val: number) => {
        if (!props.currency) return `${val}`
        if (val >= 1000000) return `Rp ${(val / 1000000).toFixed(1)} jt`
        if (val >= 1000) return `Rp ${(val / 1000).toFixed(0)} rb`
        return `Rp ${val}`
      },
    },
  },
  tooltip: {
    theme: 'dark',
    y: {
      formatter: (val: number) => {
        if (!props.currency) return `${val} transaksi`
        return `Rp ${val.toLocaleString('id-ID')}`
      },
    },
    style: {
      fontSize: '12px',
      fontFamily: 'Plus Jakarta Sans, sans-serif',
    },
  },
  markers: {
    size: 4,
    colors: ['#121316'],
    strokeColors: '#C5A059',
    strokeWidth: 2,
    hover: { size: 6 },
  },
}))
</script>
