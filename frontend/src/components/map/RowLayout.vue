<template>
  <div class="absolute top-4 left-4 bg-white rounded-lg shadow p-3 z-[1000] w-56">
    <div class="flex items-center justify-between mb-2">
      <p class="text-xs text-gray-500">Row Layout</p>
      <button @click="toggleLayout" :class="active ? 'bg-emerald-100' : ''"
        class="text-xs px-2 py-0.5 border rounded hover:bg-gray-50">
        {{ active ? 'Hide' : 'Show' }}
      </button>
    </div>
    <div v-if="loading" class="text-xs text-gray-400">Loading...</div>
    <div v-else-if="layout" class="space-y-1 text-xs">
      <div class="flex justify-between">
        <span class="text-gray-500">Direction:</span>
        <span class="font-medium">{{ layout.row_direction_degrees?.toFixed(0) }}°</span>
      </div>
      <div class="flex justify-between">
        <span class="text-gray-500">Row Spacing:</span>
        <span class="font-medium">{{ layout.row_spacing_m?.toFixed(1) }} m</span>
      </div>
      <div class="flex justify-between">
        <span class="text-gray-500">Total Rows:</span>
        <span class="font-medium">{{ layout.total_rows }}</span>
      </div>
      <div class="flex justify-between">
        <span class="text-gray-500">Headland:</span>
        <span class="font-medium">{{ layout.headland_width_m?.toFixed(1) }} m</span>
      </div>
      <div class="flex justify-between">
        <span class="text-gray-500">Plants:</span>
        <span class="font-medium">{{ layout.plants_total?.toLocaleString() }}</span>
      </div>
      <div v-if="layout.warnings?.length" class="mt-2 pt-2 border-t">
        <p v-for="w in layout.warnings" :key="w" class="text-yellow-600">{{ w }}</p>
      </div>
    </div>
    <div v-else-if="active && !layout" class="text-xs text-gray-400">
      No layout data
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import L from 'leaflet'
import axios from 'axios'

interface RowLayout {
  row_direction_degrees: number
  row_spacing_m: number
  plant_spacing_m: number
  headland_width_m: number
  total_rows: number
  row_length_m: number
  total_row_length_m: number
  headland_area_sqm: number
  net_plantable_area_sqm: number
  plants_total: number
  warnings: string[]
}

const props = defineProps<{
  map: L.Map | null
  projectId: string
  parcelId: string
}>()

const active = ref(false)
const loading = ref(false)
const layout = ref<RowLayout | null>(null)
const layoutLayer = ref<L.LayerGroup | null>(null)
const parcelCentroid = ref<[number, number] | null>(null)

async function fetchRowLayout() {
  if (!props.projectId || !props.parcelId) return
  loading.value = true
  try {
    const { data } = await axios.get(`/api/v1/projects/${props.projectId}/parcels/${props.parcelId}/row-layout`)
    layout.value = data
  } catch (e) {
    console.error('Failed to fetch row layout', e)
  } finally {
    loading.value = false
  }
}

async function toggleLayout() {
  active.value = !active.value
  if (active.value && !layout.value) {
    await fetchRowLayout()
  }
  if (active.value) {
    updateLayout()
  } else {
    removeLayout()
  }
}

function removeLayout() {
  if (layoutLayer.value && props.map) {
    props.map.removeLayer(layoutLayer.value)
    layoutLayer.value = null
  }
}

function updateLayout() {
  if (!props.map || !layout.value || !parcelCentroid.value) return

  removeLayout()
  layoutLayer.value = L.layerGroup()

  const centroid = parcelCentroid.value
  const direction = (layout.value.row_direction_degrees || 0) * Math.PI / 180
  const rowSpacing = layout.value.row_spacing_m || 3
  const rowLength = layout.value.row_length_m || 100
  const headlandWidth = layout.value.headland_width_m || 5
  const totalRows = layout.value.total_rows || 10

  const offsetX = Math.cos(direction) * rowSpacing
  const offsetY = Math.sin(direction) * rowSpacing

  for (let i = 0; i < totalRows; i++) {
    const startX = centroid[0] - (totalRows / 2) * offsetX + i * offsetX - rowLength / 2 * Math.cos(direction)
    const startY = centroid[1] - (totalRows / 2) * offsetY + i * offsetY - rowLength / 2 * Math.sin(direction)
    const endX = startX + rowLength * Math.cos(direction)
    const endY = startY + rowLength * Math.sin(direction)

    const rowLine = L.polyline([[startY, startX], [endY, endX]], {
      color: '#8b5cf6',
      weight: 2,
      opacity: 0.7,
    })
    rowLine.bindTooltip(`Row ${i + 1}: ${rowLength.toFixed(0)}m`, { className: 'row-tooltip' })
    layoutLayer.value?.addLayer(rowLine)
  }

  const halfWidth = (totalRows * rowSpacing) / 2
  const perpX = -Math.sin(direction) * halfWidth
  const perpY = Math.cos(direction) * halfWidth

  const headland1 = L.polyline([
    [centroid[1] - perpY - headlandWidth * Math.sin(direction), centroid[0] - perpX - headlandWidth * Math.cos(direction)],
    [centroid[1] - perpY + (totalRows * rowSpacing + headlandWidth) * Math.sin(direction), centroid[0] - perpX + (totalRows * rowSpacing + headlandWidth) * Math.cos(direction)],
  ], {
    color: '#f59e0b',
    weight: 3,
    opacity: 0.8,
    dashArray: '5, 5',
  })
  headland1.bindTooltip('Headland', { className: 'row-tooltip' })
  layoutLayer.value?.addLayer(headland1)

  const headland2 = L.polyline([
    [centroid[1] + perpY - headlandWidth * Math.sin(direction), centroid[0] + perpX - headlandWidth * Math.cos(direction)],
    [centroid[1] + perpY + (totalRows * rowSpacing + headlandWidth) * Math.sin(direction), centroid[0] + perpX + (totalRows * rowSpacing + headlandWidth) * Math.cos(direction)],
  ], {
    color: '#f59e0b',
    weight: 3,
    opacity: 0.8,
    dashArray: '5, 5',
  })
  headland2.bindTooltip('Headland', { className: 'row-tooltip' })
  layoutLayer.value?.addLayer(headland2)

  layoutLayer.value?.addTo(props.map)
}

function setParcelCentroid(coords: [number, number]) {
  parcelCentroid.value = coords
  if (active.value) {
    updateLayout()
  }
}

watch(() => props.map, () => {
  if (active.value && parcelCentroid.value) {
    updateLayout()
  }
})

watch(layout, () => {
  if (active.value && parcelCentroid.value) {
    updateLayout()
  }
})

defineExpose({ setParcelCentroid })
</script>

<style>
.row-tooltip {
  font-size: 10px;
  padding: 2px 6px;
}
</style>
