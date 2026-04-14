<template>
  <div class="bg-white rounded-lg shadow p-6">
    <h2 class="text-lg font-semibold mb-4">Export</h2>
    <div class="space-y-2">
      <button @click="exportPDF" class="w-full border rounded px-4 py-2 text-sm hover:bg-gray-50 flex items-center justify-between">
        <span>PDF Report</span>
        <span class="text-gray-400">→</span>
      </button>
      <button @click="exportCSV" class="w-full border rounded px-4 py-2 text-sm hover:bg-gray-50 flex items-center justify-between">
        <span>Material List (CSV)</span>
        <span class="text-gray-400">→</span>
      </button>
      <button @click="exportGeoJSON" class="w-full border rounded px-4 py-2 text-sm hover:bg-gray-50 flex items-center justify-between">
        <span>GeoJSON</span>
        <span class="text-gray-400">→</span>
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
const props = defineProps<{
  projectId: string
  parcelId?: string
}>()

const emit = defineEmits<{
  (e: 'export-pdf'): void
  (e: 'export-csv'): void
  (e: 'export-geojson'): void
}>()

function exportPDF() {
  emit('export-pdf')
  if (props.parcelId) {
    window.open(`/api/v1/projects/${props.projectId}/design/${props.parcelId}/export-pdf`, '_blank')
  }
}

function exportCSV() {
  emit('export-csv')
  if (props.parcelId) {
    window.open(`/api/v1/projects/${props.projectId}/design/${props.parcelId}/export-csv`, '_blank')
  }
}

function exportGeoJSON() {
  emit('export-geojson')
  if (props.projectId) {
    window.open(`/api/v1/projects/${props.projectId}/parcels/export-geojson`, '_blank')
  }
}
</script>