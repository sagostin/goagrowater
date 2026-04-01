<template>
  <div class="absolute top-4 left-4 bg-white rounded-lg shadow p-3 z-[1000]">
    <div class="flex items-center justify-between mb-2">
      <p class="text-xs text-gray-500">Compaction Risk</p>
      <button @click="toggleHeatmap" :class="active ? 'bg-emerald-100' : ''"
        class="text-xs px-2 py-0.5 border rounded hover:bg-gray-50">
        {{ active ? 'Hide' : 'Show' }}
      </button>
    </div>
    <div v-if="risks.length > 0" class="space-y-1">
      <div v-for="risk in risks" :key="risk.zone_id"
        class="flex items-center gap-2 text-xs">
        <span :class="riskColor(risk.risk_level)" class="w-3 h-3 rounded-full"></span>
        <span class="truncate">{{ risk.equipment.name }}</span>
        <span :class="riskTextColor(risk.risk_level)" class="font-medium capitalize">
          {{ risk.risk_level }}
        </span>
      </div>
    </div>
    <p v-else-if="active && !loading" class="text-xs text-gray-400">
      No equipment data
    </p>
    <p v-if="loading" class="text-xs text-gray-400">Loading...</p>
  </div>
</template>

<script setup lang="ts">
import { ref, watch, onMounted } from 'vue'
import L from 'leaflet'
import axios from 'axios'

interface CompactionRisk {
  zone_id: string
  equipment: { name: string }
  pass_count: number
  ground_pressure_kpa: number
  soil_compaction_risk: string
  risk_level: string
}

const props = defineProps<{
  map: L.Map | null
  projectId: string
  parcelId: string
}>()

const active = ref(false)
const loading = ref(false)
const risks = ref<CompactionRisk[]>([])
const heatmapLayer = ref<L.LayerGroup | null>(null)

async function fetchCompactionRisk() {
  if (!props.projectId || !props.parcelId) return
  loading.value = true
  try {
    const { data } = await axios.get(`/api/v1/projects/${props.projectId}/parcels/${props.parcelId}/compaction`)
    risks.value = data.risks || []
  } catch (e) {
    console.error('Failed to fetch compaction risk', e)
  } finally {
    loading.value = false
  }
}

function riskColor(level: string): string {
  switch (level) {
    case 'critical': return 'bg-red-600'
    case 'high': return 'bg-orange-500'
    case 'medium': return 'bg-yellow-400'
    default: return 'bg-green-400'
  }
}

function riskTextColor(level: string): string {
  switch (level) {
    case 'critical': return 'text-red-600'
    case 'high': return 'text-orange-500'
    case 'medium': return 'text-yellow-600'
    default: return 'text-green-600'
  }
}

function getRiskOpacity(level: string): number {
  switch (level) {
    case 'critical': return 0.6
    case 'high': return 0.5
    case 'medium': return 0.4
    default: return 0.3
  }
}

async function toggleHeatmap() {
  active.value = !active.value
  if (active.value && risks.value.length === 0) {
    await fetchCompactionRisk()
  }
  updateHeatmap()
}

function updateHeatmap() {
  if (!props.map) return

  if (heatmapLayer.value) {
    props.map.removeLayer(heatmapLayer.value)
    heatmapLayer.value = null
  }

  if (!active.value || risks.value.length === 0) return

  heatmapLayer.value = L.layerGroup()

  risks.value.forEach((risk) => {
    if (!props.map) return

    const circle = L.circle([49.28, -119.5], {
      radius: 200,
      fillColor: getRiskColor(risk.risk_level),
      fillOpacity: getRiskOpacity(risk.risk_level),
      color: getRiskColor(risk.risk_level),
      weight: 1,
      opacity: 0.8,
    })

    circle.bindTooltip(`
      <strong>${risk.equipment.name}</strong><br>
      Risk: ${risk.risk_level}<br>
      Ground Pressure: ${risk.ground_pressure_kpa} kPa<br>
      Passes: ${risk.pass_count}
    `, { className: 'compact-tooltip' })

    heatmapLayer.value?.addLayer(circle)
  })

  heatmapLayer.value?.addTo(props.map)
}

function getRiskColor(level: string): string {
  switch (level) {
    case 'critical': return '#dc2626'
    case 'high': return '#f97316'
    case 'medium': return '#eab308'
    default: return '#22c55e'
  }
}

watch(() => props.map, () => {
  if (active.value) {
    updateHeatmap()
  }
})

watch(risks, () => {
  if (active.value) {
    updateHeatmap()
  }
})
</script>

<style>
.compact-tooltip {
  font-size: 11px;
  padding: 4px 8px;
}
</style>
